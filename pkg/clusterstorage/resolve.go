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
// An error is a transient read. A caller that decides a destructive step
// passes the uncached API reader.
func Resolve(ctx context.Context, reader client.Reader, cluster *v1.CamundaCluster) (*Storage, *Failure, error) {
	ref, contract, failure, err := lookup(ctx, reader, cluster)
	if failure != nil || err != nil {
		return nil, failure, err
	}

	return resolveChain(ctx, reader, ref, contract)
}

// Lookup reads only the contract that cluster names and returns its kind.
// A broken chain behind the contract does not fail it. Its failures are
// CauseNoReference and CauseNotFound for the contract, and an error is a
// transient read.
func Lookup(ctx context.Context, reader client.Reader, cluster *v1.CamundaCluster) (Ref, *Failure, error) {
	ref, _, failure, err := lookup(ctx, reader, cluster)

	return ref, failure, err
}

func lookup(
	ctx context.Context,
	reader client.Reader,
	cluster *v1.CamundaCluster,
) (Ref, *v1.SecondaryStorageConfig, *Failure, error) {
	// A Get with an empty name is an invalid request, not a NotFound, so an
	// unset reference would loop as a transient error.
	if cluster.Spec.StorageRef == "" {
		return Ref{}, nil, &Failure{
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
// behind it is read. The other failures and the errors are those of Resolve.
func ResolveContract(
	ctx context.Context,
	reader client.Reader,
	kind Kind,
	key types.NamespacedName,
) (*Storage, *Failure, error) {
	ref, contract, failure, err := readContract(ctx, reader, key)
	if failure != nil || err != nil {
		return nil, failure, err
	}
	if failure := ref.Require(kind); failure != nil {
		return nil, failure, nil
	}

	return resolveChain(ctx, reader, ref, contract)
}

func readContract(
	ctx context.Context,
	reader client.Reader,
	key types.NamespacedName,
) (Ref, *v1.SecondaryStorageConfig, *Failure, error) {
	var contract v1.SecondaryStorageConfig
	if failure, err := get(ctx, reader, contractKind, key, &contract); failure != nil || err != nil {
		return Ref{}, nil, failure, err
	}

	ref := Ref{Key: key}
	switch contract.Spec.Type {
	case v1.SecondaryStorageTypeElasticsearch:
		ref.Kind = KindSearch
	case v1.SecondaryStorageTypeRDBMS:
		ref.Kind = KindDatabase
	default:
		return Ref{}, nil, nil, fmt.Errorf("%s %q has unsupported type %q", contractKind, key, contract.Spec.Type)
	}

	return ref, &contract, nil, nil
}

func resolveChain(
	ctx context.Context,
	reader client.Reader,
	ref Ref,
	contract *v1.SecondaryStorageConfig,
) (*Storage, *Failure, error) {
	storage := &Storage{Ref: ref, Read: Objects{Named: contract}}

	if ref.Kind == KindSearch {
		if contract.Spec.Elasticsearch == nil {
			return nil, noBlock(ref.Key, contract.Spec.Type), nil
		}
		storage.Search = contract.Spec.Elasticsearch.DeepCopy()

		return storage, nil, nil
	}

	if contract.Spec.RDBMS == nil {
		return nil, noBlock(ref.Key, contract.Spec.Type), nil
	}

	var config v1.DatabaseConfig
	configKey := types.NamespacedName{Namespace: ref.Key.Namespace, Name: contract.Spec.RDBMS.DatabaseConfigRef}
	if failure, err := get(ctx, reader, "DatabaseConfig", configKey, &config); failure != nil || err != nil {
		return nil, failure, err
	}

	var server v1.DatabaseServerConfig
	serverKey := types.NamespacedName{Namespace: configKey.Namespace, Name: config.Spec.ServerRef}
	if failure, err := get(ctx, reader, "DatabaseServerConfig", serverKey, &server); failure != nil || err != nil {
		return nil, failure, err
	}

	storage.Database = &Database{
		Server:       serverKey,
		Host:         server.Spec.Host,
		Port:         server.Spec.Port,
		DatabaseName: config.Spec.DatabaseName,
		Credentials:  config.Spec.CredentialsSecretRef,
	}
	storage.Read.DatabaseConfig = &config
	storage.Read.DatabaseServerConfig = &server

	return storage, nil, nil
}

func noBlock(key types.NamespacedName, storageType v1.SecondaryStorageType) *Failure {
	return &Failure{
		Cause:   CauseNoAddress,
		Object:  contractKind,
		Key:     key,
		Message: fmt.Sprintf("%s %q has type %s and no %s block", contractKind, key, storageType, storageType),
	}
}

// get reads the object of kind at key. A missing object is a CauseNotFound
// failure, and any other error is a transient read.
func get(
	ctx context.Context,
	reader client.Reader,
	kind string,
	key types.NamespacedName,
	obj client.Object,
) (*Failure, error) {
	if err := reader.Get(ctx, key, obj); err != nil {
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
