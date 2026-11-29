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

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// contractKind is the kind of the contract that a cluster names.
const contractKind = "SecondaryStorageConfig"

// The values of CAMUNDA_DATA_SECONDARYSTORAGE_TYPE, which also start the claim
// key and the contract string.
const (
	camundaTypeElasticsearch = "elasticsearch"
	camundaTypeRDBMS         = "rdbms"
)

// Kind is the kind of the storage of a cluster.
type Kind string

const (
	// KindSearch is a search engine.
	KindSearch Kind = "search"
	// KindDatabase is a relational database.
	KindDatabase Kind = "database"
)

// Noun returns "a search engine" or "a relational database", for messages.
func (k Kind) Noun() string {
	if k == KindSearch {
		return "a search engine"
	}

	return "a relational database"
}

// CamundaType returns "elasticsearch" for KindSearch and "rdbms" for
// KindDatabase: the value of CAMUNDA_DATA_SECONDARYSTORAGE_TYPE and the
// prefix of the claim key. Any other kind returns the empty string.
func (k Kind) CamundaType() string {
	switch k {
	case KindSearch:
		return camundaTypeElasticsearch
	case KindDatabase:
		return camundaTypeRDBMS
	default:
		return ""
	}
}

// Ref names the storage contract of a cluster.
type Ref struct {
	// Kind is the kind of the contract.
	Kind Kind
	// Key is the contract that the cluster names, in the namespace of the
	// cluster.
	Key types.NamespacedName
}

// Require returns nil when r is of kind, and a CauseWrongKind failure that
// names the contract otherwise.
func (r Ref) Require(kind Kind) *Failure {
	if r.Kind == kind {
		return nil
	}

	return &Failure{
		Cause:  CauseWrongKind,
		Object: contractKind,
		Key:    r.Key,
		Want:   kind,
		Got:    r.Kind,
		Message: fmt.Sprintf(
			"%s %s describes %s, not %s", contractKind, r.Key, r.Kind.Noun(), kind.Noun(),
		),
	}
}

// RequireSearch is Require(KindSearch).
func (r Ref) RequireSearch() *Failure {
	return r.Require(KindSearch)
}

// RequireDatabase is Require(KindDatabase).
func (r Ref) RequireDatabase() *Failure {
	return r.Require(KindDatabase)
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

// Objects are the objects that a read returned.
type Objects struct {
	// Named is the contract that the cluster names.
	Named client.Object
	// DatabaseConfig is set for KindDatabase.
	DatabaseConfig *v1.DatabaseConfig
	// DatabaseServerConfig is set for KindDatabase.
	DatabaseServerConfig *v1.DatabaseServerConfig
}

// All returns each object that the read returned once, in the order of the
// read: the named contract first.
func (o Objects) All() []client.Object {
	var all []client.Object
	if o.Named != nil {
		all = append(all, o.Named)
	}
	if o.DatabaseConfig != nil {
		all = append(all, o.DatabaseConfig)
	}
	if o.DatabaseServerConfig != nil {
		all = append(all, o.DatabaseServerConfig)
	}

	return all
}

// Storage is the resolved storage of a cluster.
type Storage struct {
	Ref
	// Search is set for KindSearch.
	Search *v1.ElasticsearchStorage
	// Database is set for KindDatabase.
	Database *Database
	// Read holds the objects that the read returned. A caller takes a UID, a
	// generation, or the backup credentials from them.
	Read Objects
}
