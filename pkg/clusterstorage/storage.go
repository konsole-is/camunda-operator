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
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

const (
	// camundaTypeRDBMS is the value of CAMUNDA_DATA_SECONDARYSTORAGE_TYPE for
	// a database, which also starts its claim key and its contract string.
	camundaTypeRDBMS = "rdbms"
	// searchClaimPrefix starts the claim key and the contract string of a
	// search storage. It names the storage kind, not the Camunda type.
	searchClaimPrefix = "search"
)

// scheme names the kind of an object that a typed read returned, whose
// TypeMeta is empty.
var scheme = runtime.NewScheme()

func init() {
	utilruntime.Must(v1.AddToScheme(scheme))
}

// Kind is the kind of the storage of a cluster. Its value is the field of
// spec.storage that names a contract of the kind.
type Kind string

const (
	// KindSearch is a search engine.
	KindSearch Kind = "search"
	// KindDatabase is a relational database.
	KindDatabase Kind = "database"
)

// Noun returns "a search engine" or "a relational database", for messages.
func (k Kind) Noun() string {
	switch k {
	case KindSearch:
		return "a search engine"
	case KindDatabase:
		return "a relational database"
	default:
		return fmt.Sprintf("storage of the unknown kind %q", string(k))
	}
}

// Ref names the storage contract of a cluster.
type Ref struct {
	// Kind is the kind of the contract.
	Kind Kind
	// Key is the contract, in the namespace of the cluster.
	Key types.NamespacedName
	// Object is the contract as the read returned it.
	Object client.Object
}

// ObjectKind returns the API kind of the contract, "SearchConfig" or
// "DatabaseConfig", or "storage contract" for a Ref of no known kind.
func (r Ref) ObjectKind() string {
	switch {
	case r.Object != nil:
		return kindOf(r.Object)
	case r.Kind == KindSearch:
		return "SearchConfig"
	case r.Kind == KindDatabase:
		return "DatabaseConfig"
	default:
		return "storage contract"
	}
}

// Require returns a CauseWrongKind failure when cluster names a contract of
// another kind than kind in spec.storage, and nil otherwise, also when it
// names none. consumer names the caller in the message, such as "Optimize" or
// "a relational backup". It reads nothing, so a caller that works on one kind
// calls it before Lookup or Resolve.
func Require(cluster *v1.CamundaCluster, kind Kind, consumer string) *Failure {
	got, name := named(cluster.Spec.Storage)
	if name == "" || got == kind {
		return nil
	}

	ref := Ref{Kind: got, Key: types.NamespacedName{Namespace: cluster.Namespace, Name: name}}

	return &Failure{
		Cause:  CauseWrongKind,
		Object: ref.ObjectKind(),
		Key:    ref.Key,
		Want:   kind,
		Got:    got,
		Message: fmt.Sprintf(
			"CamundaCluster %s/%s names the %s %s in spec.storage.%s, and %s needs %s",
			cluster.Namespace,
			cluster.Name,
			ref.ObjectKind(),
			name,
			got,
			consumer,
			kind.Noun(),
		),
	}
}

// Database is the DatabaseConfig and DatabaseServerConfig chain of a
// relational database, flattened to what the JDBC URL and the credentials
// need.
type Database struct {
	// Server is the DatabaseServerConfig of the chain.
	Server types.NamespacedName
	// Host and Port come from the DatabaseServerConfig.
	Host string
	Port int32
	// DatabaseName is the databaseName of the DatabaseConfig.
	DatabaseName string
	// Credentials is the credentialsSecretRef of the DatabaseConfig.
	Credentials v1.LocalCredentialsSecretRef
}

// Objects are the DatabaseConfig of a database contract and the
// DatabaseServerConfig behind it, as the read returned them.
type Objects struct {
	DatabaseConfig       *v1.DatabaseConfig
	DatabaseServerConfig *v1.DatabaseServerConfig
}

// Storage is the resolved storage of a cluster.
type Storage struct {
	Ref
	// Search is set for KindSearch.
	Search *v1.SearchConfigSpec
	// Engine is the engine of Search. It is zero for KindDatabase.
	Engine searchengine.Engine
	// Database is set for KindDatabase.
	Database *Database
	// Read is the database contract and the chain behind it, for the fields
	// that Database leaves out.
	Read Objects
}

// NewSearchStorage returns the storage of the SearchConfig cfg, with a copy of
// its spec and its engine. An engine that the operator does not support
// returns a CauseUnknownEngine failure.
func NewSearchStorage(cfg *v1.SearchConfig) (*Storage, *Failure) {
	key := client.ObjectKeyFromObject(cfg)

	engine, err := searchengine.For(cfg.Spec.Engine)
	if err != nil {
		return nil, &Failure{
			Cause:   CauseUnknownEngine,
			Object:  kindOf(cfg),
			Key:     key,
			Message: fmt.Sprintf("%s %s names the unknown search engine %q", kindOf(cfg), key, cfg.Spec.Engine),
		}
	}

	return &Storage{
		Ref:    Ref{Kind: KindSearch, Key: key, Object: cfg},
		Search: cfg.Spec.DeepCopy(),
		Engine: engine,
	}, nil
}

// CamundaType returns the value of CAMUNDA_DATA_SECONDARYSTORAGE_TYPE: the
// Camunda type of Engine for KindSearch, and "rdbms" for KindDatabase. Any
// other kind returns the empty string.
func (s Storage) CamundaType() string {
	switch s.Kind {
	case KindSearch:
		return s.Engine.CamundaType
	case KindDatabase:
		return camundaTypeRDBMS
	default:
		return ""
	}
}

// SearchSpec returns Search when s is of KindSearch, and nil otherwise.
func (s Storage) SearchSpec() *v1.SearchConfigSpec {
	if s.Kind != KindSearch {
		return nil
	}

	return s.Search
}

// DatabaseChain returns Database when s is of KindDatabase, and nil otherwise.
func (s Storage) DatabaseChain() *Database {
	if s.Kind != KindDatabase {
		return nil
	}

	return s.Database
}

// ReadObjects returns the objects that the reads of s returned, each once:
// the contract first, then the chain behind it.
func (s Storage) ReadObjects() []client.Object {
	var all []client.Object
	if s.Object != nil {
		all = append(all, s.Object)
	}
	if s.Read.DatabaseConfig != nil && client.Object(s.Read.DatabaseConfig) != s.Object {
		all = append(all, s.Read.DatabaseConfig)
	}
	if s.Read.DatabaseServerConfig != nil {
		all = append(all, s.Read.DatabaseServerConfig)
	}

	return all
}

// kindOf returns the API kind of obj, or its Go type when the scheme does not
// know it.
func kindOf(obj client.Object) string {
	gvk, err := apiutil.GVKForObject(obj, scheme)
	if err != nil {
		return fmt.Sprintf("%T", obj)
	}

	return gvk.Kind
}
