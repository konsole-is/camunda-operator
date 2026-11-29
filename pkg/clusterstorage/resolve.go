/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package clusterstorage

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// Resolve reads the contract that cluster names and the chain behind it,
// with one read of each object. A state that the user corrects comes back
// as a *Failure: CauseNoReference, CauseNotFound for any object of the
// chain, or CauseNoAddress for a contract without the block of its type.
// An error is a transient read or a contract of an unknown type. A caller
// that decides a destructive step passes the uncached API reader.
func Resolve(ctx context.Context, reader client.Reader, cluster *v1.CamundaCluster) (*Storage, *Failure, error) {
	ref, failure, err := Lookup(ctx, reader, cluster)
	if failure != nil || err != nil {
		return nil, failure, err
	}

	return ref.Resolve(ctx, reader)
}

// Lookup reads only the contract that cluster names. A broken chain behind
// the contract does not fail it. Its failures are CauseNoReference and
// CauseNotFound for the contract. An error is a transient read or a contract
// of an unknown type.
func Lookup(ctx context.Context, reader client.Reader, cluster *v1.CamundaCluster) (Ref, *Failure, error) {
	// A Get with an empty name is an invalid request, not a NotFound, so an
	// unset reference would loop as a transient error.
	if cluster.Spec.StorageRef == "" {
		return Ref{}, &Failure{
			Cause:   CauseNoReference,
			Object:  "CamundaCluster",
			Key:     client.ObjectKeyFromObject(cluster),
			Message: fmt.Sprintf("CamundaCluster %s/%s has no spec.storageRef", cluster.Namespace, cluster.Name),
		}, nil
	}

	return readContract(ctx, reader, types.NamespacedName{Namespace: cluster.Namespace, Name: cluster.Spec.StorageRef})
}

// ResolveContract is Resolve from the name of a contract, with no cluster.
// A contract that is not of kind returns CauseWrongKind before anything
// behind it is read. Its other failures are CauseNotFound and CauseNoAddress,
// and its errors are those of Resolve.
func ResolveContract(
	ctx context.Context,
	reader client.Reader,
	kind Kind,
	key types.NamespacedName,
) (*Storage, *Failure, error) {
	ref, failure, err := readContract(ctx, reader, key)
	if failure != nil || err != nil {
		return nil, failure, err
	}
	if failure := ref.Require(kind); failure != nil {
		return nil, failure, nil
	}

	return ref.Resolve(ctx, reader)
}

func readContract(ctx context.Context, reader client.Reader, key types.NamespacedName) (Ref, *Failure, error) {
	var contract v1.SecondaryStorageConfig
	if failure, err := get(ctx, reader, key, &contract); failure != nil || err != nil {
		return Ref{}, failure, err
	}

	ref := Ref{Key: key, Object: &contract}
	switch contract.Spec.Type {
	case v1.SecondaryStorageTypeElasticsearch:
		ref.Kind = KindSearch
	case v1.SecondaryStorageTypeRDBMS:
		ref.Kind = KindDatabase
	default:
		return Ref{}, nil, fmt.Errorf("%s %q has unsupported type %q", ref.ObjectKind(), key, contract.Spec.Type)
	}

	return ref, nil, nil
}

// Resolve reads the chain behind the contract of r, not the contract again.
// It checks no kind, so a caller that needs one kind calls Require first. A
// state that the user corrects comes back as a *Failure: CauseNotFound for an
// object of the chain, or CauseNoAddress for a contract without the block of
// its kind. An error is a transient read, or a Ref that no read returned.
func (r Ref) Resolve(ctx context.Context, reader client.Reader) (*Storage, *Failure, error) {
	contract, ok := r.Object.(*v1.SecondaryStorageConfig)
	if !ok {
		return nil, nil, fmt.Errorf("the storage reference %s holds no contract that a read returned", r.Key)
	}
	storage := &Storage{Ref: r}

	if r.Kind == KindSearch {
		if contract.Spec.Elasticsearch == nil {
			return nil, r.noBlock(contract.Spec.Type), nil
		}
		storage.Search = contract.Spec.Elasticsearch.DeepCopy()

		return storage, nil, nil
	}

	if contract.Spec.RDBMS == nil {
		return nil, r.noBlock(contract.Spec.Type), nil
	}

	var config v1.DatabaseConfig
	configKey := types.NamespacedName{Namespace: r.Key.Namespace, Name: contract.Spec.RDBMS.DatabaseConfigRef}
	if failure, err := get(ctx, reader, configKey, &config); failure != nil || err != nil {
		return nil, failure, err
	}

	var server v1.DatabaseServerConfig
	serverKey := types.NamespacedName{Namespace: configKey.Namespace, Name: config.Spec.ServerRef}
	if failure, err := get(ctx, reader, serverKey, &server); failure != nil || err != nil {
		return nil, failure, err
	}

	storage.Database = &Database{
		Server:       serverKey,
		Host:         server.Spec.Host,
		Port:         server.Spec.Port,
		DatabaseName: config.Spec.DatabaseName,
		Credentials:  config.Spec.CredentialsSecretRef,
	}
	storage.Read = Objects{DatabaseConfig: &config, DatabaseServerConfig: &server}

	return storage, nil, nil
}

func (r Ref) noBlock(storageType v1.SecondaryStorageType) *Failure {
	return &Failure{
		Cause:   CauseNoAddress,
		Object:  r.ObjectKind(),
		Key:     r.Key,
		Message: fmt.Sprintf("%s %q has type %s and no %s block", r.ObjectKind(), r.Key, storageType, storageType),
	}
}

// get reads the object at key. A missing object is a CauseNotFound failure,
// and any other error is a transient read.
func get(ctx context.Context, reader client.Reader, key types.NamespacedName, obj client.Object) (*Failure, error) {
	if err := reader.Get(ctx, key, obj); err != nil {
		kind := kindOf(obj)
		if apierrors.IsNotFound(err) {
			return &Failure{
				Cause:   CauseNotFound,
				Object:  kind,
				Key:     key,
				Message: fmt.Sprintf("%s %s does not exist", kind, key),
			}, nil
		}

		return nil, fmt.Errorf("reading %s %s: %w", kind, key, err)
	}

	return nil, nil
}
