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
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

// Resolve reads the contract that cluster names and the chain behind it,
// with one read of each object. A state that the user corrects comes back
// as a *Failure: CauseNoReference, CauseNotFound for any object of the
// chain, or CauseUnknownEngine. An error is a transient read. A caller that
// decides a destructive step passes the uncached API reader.
func Resolve(ctx context.Context, reader client.Reader, cluster *v1.CamundaCluster) (*Storage, *Failure, error) {
	ref, failure, err := Lookup(ctx, reader, cluster)
	if failure != nil || err != nil {
		return nil, failure, err
	}

	return ref.Resolve(ctx, reader)
}

// Lookup reads only the contract that cluster names in spec.storage: the
// SearchConfig or the DatabaseConfig. A broken chain behind the contract
// does not fail it. Its failures are CauseNoReference and CauseNotFound for
// the contract. An error is a transient read.
func Lookup(ctx context.Context, reader client.Reader, cluster *v1.CamundaCluster) (Ref, *Failure, error) {
	kind, name := named(cluster.Spec.Storage)
	// A Get with an empty name is an invalid request, not a NotFound, so an
	// unset reference would loop as a transient error.
	if name == "" {
		return Ref{}, &Failure{
			Cause:  CauseNoReference,
			Object: "CamundaCluster",
			Key:    client.ObjectKeyFromObject(cluster),
			Message: fmt.Sprintf(
				"CamundaCluster %s/%s names no storage contract in spec.storage",
				cluster.Namespace,
				cluster.Name,
			),
		}, nil
	}

	return readContract(ctx, reader, kind, types.NamespacedName{Namespace: cluster.Namespace, Name: name})
}

// named returns the kind and the name of the contract that storage names, or
// an empty name when it names none.
func named(storage *v1.ClusterStorage) (Kind, string) {
	switch {
	case storage == nil:
		return "", ""
	case storage.Search != "":
		return KindSearch, storage.Search
	default:
		return KindDatabase, storage.Database
	}
}

// ResolveContract is Resolve from the name of a contract of kind, with no
// cluster: a SearchConfig for KindSearch, a DatabaseConfig for KindDatabase.
// Its failures are CauseNotFound for any object of the chain and
// CauseUnknownEngine. An error is a transient read, or a kind that is neither
// KindSearch nor KindDatabase.
func ResolveContract(
	ctx context.Context,
	reader client.Reader,
	kind Kind,
	key types.NamespacedName,
) (*Storage, *Failure, error) {
	ref, failure, err := readContract(ctx, reader, kind, key)
	if failure != nil || err != nil {
		return nil, failure, err
	}

	return ref.Resolve(ctx, reader)
}

func readContract(
	ctx context.Context,
	reader client.Reader,
	kind Kind,
	key types.NamespacedName,
) (Ref, *Failure, error) {
	var contract client.Object
	switch kind {
	case KindSearch:
		contract = &v1.SearchConfig{}
	case KindDatabase:
		contract = &v1.DatabaseConfig{}
	default:
		return Ref{}, nil, fmt.Errorf("the storage contract %s has the unknown kind %q", key, kind)
	}

	if failure, err := get(ctx, reader, key, contract); failure != nil || err != nil {
		return Ref{}, failure, err
	}

	return Ref{Kind: kind, Key: key, Object: contract}, nil, nil
}

// Resolve reads the chain behind the contract of r, not the contract again.
// It checks no kind. A state that the user corrects comes back as a
// *Failure: CauseNotFound for an object of the chain, or CauseUnknownEngine
// for a SearchConfig. An error is a transient read, or a Ref that no read
// returned.
func (r Ref) Resolve(ctx context.Context, reader client.Reader) (*Storage, *Failure, error) {
	storage := &Storage{Ref: r}

	switch contract := r.Object.(type) {
	case *v1.SearchConfig:
		engine, err := searchengine.For(contract.Spec.Engine)
		if err != nil {
			return nil, &Failure{
				Cause:  CauseUnknownEngine,
				Object: kindOf(contract),
				Key:    r.Key,
				Message: fmt.Sprintf(
					"%s %s names the unknown search engine %q",
					kindOf(contract),
					r.Key,
					contract.Spec.Engine,
				),
			}, nil
		}

		storage.Search = contract.Spec.DeepCopy()
		storage.Engine = engine

		return storage, nil, nil
	case *v1.DatabaseConfig:
		var server v1.DatabaseServerConfig
		serverKey := types.NamespacedName{Namespace: r.Key.Namespace, Name: contract.Spec.ServerRef}
		if failure, err := get(ctx, reader, serverKey, &server); failure != nil || err != nil {
			return nil, failure, err
		}

		storage.Database = &Database{
			Server:       serverKey,
			Host:         server.Spec.Host,
			Port:         server.Spec.Port,
			DatabaseName: contract.Spec.DatabaseName,
			Credentials:  contract.Spec.CredentialsSecretRef,
		}
		storage.Read = Objects{DatabaseConfig: contract, DatabaseServerConfig: &server}

		return storage, nil, nil
	default:
		return nil, nil, fmt.Errorf("the storage reference %s holds no contract that a read returned", r.Key)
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
