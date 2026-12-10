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

package clusterstorage_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

// elasticsearch is the engine that a resolve of a SearchConfig on
// Elasticsearch sets.
var elasticsearch, _ = searchengine.For(v1.SearchEngineElasticsearch)

// onSearch is the storage of a search contract named "search" in namespace.
func onSearch(namespace, endpoint string) *clusterstorage.Storage {
	return &clusterstorage.Storage{
		Ref: clusterstorage.Ref{
			Kind:   clusterstorage.KindSearch,
			Key:    types.NamespacedName{Namespace: namespace, Name: "search"},
			Object: &v1.SearchConfig{},
		},
		Search: &v1.SearchConfigSpec{Engine: v1.SearchEngineElasticsearch, Endpoint: endpoint},
		Engine: elasticsearch,
	}
}

// onDatabase is the storage of a database contract in namespace, on the
// database "camunda" of host at port 5432.
func onDatabase(namespace, host string) *clusterstorage.Storage {
	return &clusterstorage.Storage{
		Ref: clusterstorage.Ref{
			Kind: clusterstorage.KindDatabase,
			Key:  types.NamespacedName{Namespace: namespace, Name: "storage"},
		},
		Database: &clusterstorage.Database{Host: host, Port: 5432, DatabaseName: "camunda"},
	}
}

func TestClaimKey(t *testing.T) {
	cases := map[string]struct {
		storage *clusterstorage.Storage
		key     string
		noKey   bool
	}{
		"elasticsearch with an explicit port": {
			storage: onSearch("", "https://es.data.svc:9200"),
			key:     "elasticsearch|https://es.data.svc:9200",
		},
		"elasticsearch fills the default port, lowercases, and drops the trailing slash": {
			storage: onSearch("", "HTTPS://ES.Example.COM/"),
			key:     "elasticsearch|https://es.example.com:443",
		},
		"a bare service name takes the namespace of the contract": {
			storage: onSearch("data", "https://es:9200"),
			key:     "elasticsearch|https://es.data.svc:9200",
		},
		"a qualified name keeps its namespace": {
			storage: onSearch("apps", "https://es.data.svc:9200"),
			key:     "elasticsearch|https://es.data.svc:9200",
		},
		"an IP literal takes no namespace": {
			storage: onSearch("data", "https://10.0.0.7:9200"),
			key:     "elasticsearch|https://10.0.0.7:9200",
		},
		"a database bare host takes the namespace of the contract": {
			storage: onDatabase("data", "pg-rw"),
			key:     "rdbms|pg-rw.data.svc:5432/camunda",
		},
		"elasticsearch renders the port as a number": {
			storage: onSearch("", "https://es:09200"),
			key:     "elasticsearch|https://es:9200",
		},
		"elasticsearch drops every trailing slash": {
			storage: onSearch("", "https://es.example.com///"),
			key:     "elasticsearch|https://es.example.com:443",
		},
		// An HTTP client reaches one server through either spelling of an
		// internationalized host, so both must give one key.
		"elasticsearch folds an internationalized host": {
			storage: onSearch("", "https://BÜCHER.example:9200"),
			key:     "elasticsearch|https://xn--bcher-kva.example:9200",
		},
		"elasticsearch keeps the punycode of that host": {
			storage: onSearch("", "https://xn--bcher-kva.example:9200"),
			key:     "elasticsearch|https://xn--bcher-kva.example:9200",
		},
		// One IP address has many spellings, an IPv6 literal most of all. Each
		// would otherwise take a claim of its own on one backend.
		"elasticsearch folds a long IPv6 spelling": {
			storage: onSearch("", "https://[0:0:0:0:0:0:0:1]:9200"),
			key:     "elasticsearch|https://[::1]:9200",
		},
		"elasticsearch leaves an IPv4 literal alone": {
			storage: onSearch("", "https://10.0.0.1:9200"),
			key:     "elasticsearch|https://10.0.0.1:9200",
		},
		"elasticsearch keeps the brackets of an IPv6 host": {
			storage: onSearch("", "https://[::1]:9200"),
			key:     "elasticsearch|https://[::1]:9200",
		},
		// A trailing dot is the DNS root. It names the same host, so it must not
		// give a second key.
		"elasticsearch drops the DNS root dot of the host": {
			storage: onSearch("", "https://ES.data.svc.cluster.local.:9200"),
			key:     "elasticsearch|https://es.data.svc.cluster.local:9200",
		},
		// DatabaseServerConfig.Host takes an IPv6 literal with or without the
		// brackets of a URL authority, and both reach one server.
		"a database folds a bracketed IPv6 host": {
			storage: onDatabase("", "[::1]"),
			key:     "rdbms|[::1]:5432/camunda",
		},
		"a database folds a bare IPv6 host": {
			storage: onDatabase("", "::1"),
			key:     "rdbms|[::1]:5432/camunda",
		},
		"a database folds a long IPv6 spelling": {
			storage: onDatabase("", "0:0:0:0:0:0:0:1"),
			key:     "rdbms|[::1]:5432/camunda",
		},
		"a database drops the DNS root dot of the host": {
			storage: onDatabase("", "PG.data.svc."),
			key:     "rdbms|pg.data.svc:5432/camunda",
		},
		// Optimize connects to the host and the port of the endpoint and drops
		// the path, so two paths on one host and port are one Elasticsearch.
		"elasticsearch drops a path prefix": {
			storage: onSearch("", "http://proxy:8080/es/"),
			key:     "elasticsearch|http://proxy:8080",
		},
		"elasticsearch drops another path prefix on the same address": {
			storage: onSearch("", "http://proxy:8080/analytics"),
			key:     "elasticsearch|http://proxy:8080",
		},
		"a database": {
			storage: onDatabase("", "PG.data.svc"),
			key:     "rdbms|pg.data.svc:5432/camunda",
		},
		"an endpoint that is no URL": {
			storage: onSearch("", "://bad"),
			noKey:   true,
		},
		"an endpoint whose port is not a number": {
			storage: onSearch("", "https://es.data.svc:http"),
			noKey:   true,
		},
		"a kind without its block": {
			storage: &clusterstorage.Storage{Ref: clusterstorage.Ref{Kind: clusterstorage.KindDatabase}},
			noKey:   true,
		},
		"an unknown kind": {
			storage: &clusterstorage.Storage{Ref: clusterstorage.Ref{Kind: clusterstorage.Kind("mongodb")}},
			noKey:   true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			key, failure := tc.storage.ClaimKey()
			if tc.noKey {
				require.NotNil(t, failure)
				assert.Equal(t, clusterstorage.CauseNoAddress, failure.Cause)
				assert.Empty(t, key)

				return
			}
			require.Nil(t, failure)
			assert.Equal(t, tc.key, key)
		})
	}
}

// The failure of a claim key names the contract, so a user knows which object
// to correct.
func TestClaimKeyFailureNamesTheContract(t *testing.T) {
	_, failure := onSearch("apps", "://bad").ClaimKey()

	require.NotNil(t, failure)
	assert.Equal(t, "SearchConfig", failure.Object)
	assert.Equal(t, types.NamespacedName{Namespace: "apps", Name: "search"}, failure.Key)
	assert.Contains(t, failure.Message, `SearchConfig "apps/search": parsing the search endpoint "://bad"`)
}

func TestContractOfADatabase(t *testing.T) {
	database := func(host string) *clusterstorage.Storage {
		storage := onDatabase("apps", host)
		storage.Database.Server = types.NamespacedName{Namespace: "apps", Name: "pg"}

		return storage
	}

	assert.Equal(t, "rdbms|apps/pg/camunda", database("old").Contract())
	assert.Equal(t, database("old").Contract(), database("new").Contract(), "a move of the address keeps the contract")
	assert.Empty(t, onDatabase("apps", "pg").Contract(), "a chain that names no server has no contract")
}

func TestContractOfASearchEngine(t *testing.T) {
	assert.Equal(t, "elasticsearch|apps/search", onSearch("apps", "https://es:9200").Contract())
	assert.Equal(
		t,
		onSearch("apps", "https://es:9200").Contract(),
		onSearch("apps", "https://moved-es:9200").Contract(),
		"a move of the endpoint keeps the contract",
	)
	unnamed := onSearch("apps", "https://es:9200")
	unnamed.Key.Name = ""
	assert.Empty(t, unnamed.Contract(), "a chain that names no contract has no contract string")
}

func TestDatabaseContractMatchesContract(t *testing.T) {
	storage := onDatabase("apps", "pg")
	storage.Database.Server = types.NamespacedName{Namespace: "data", Name: "pg"}

	assert.Equal(t, storage.Contract(), clusterstorage.DatabaseContract(storage.Database.Server, "camunda"))
}

// A caller that holds the pinned parts of a database and no storage value
// derives the key that a resolved value gives.
func TestDatabaseClaimKeyMatchesClaimKey(t *testing.T) {
	for _, host := range []string{"[fd00::1]", "Orders-PG.apps.svc", "orders-pg"} {
		t.Run(host, func(t *testing.T) {
			want, failure := onDatabase("apps", host).ClaimKey()
			require.Nil(t, failure)

			assert.Equal(t, want, clusterstorage.DatabaseClaimKey("apps", host, 5432, "camunda"))
		})
	}
}

func TestClaimLeaseNameIsThePrefixAndTheHashOfTheKey(t *testing.T) {
	name := clusterstorage.ClaimLeaseName("rdbms|pg.ns.svc:5432/camunda")

	assert.True(t, strings.HasPrefix(name, "camunda-storage-"), name)
	assert.Len(t, name, len("camunda-storage-")+40)
	assert.NotEqual(t, name, clusterstorage.ClaimLeaseName("rdbms|pg.ns.svc:5432/other"))
	assert.Equal(t, "camunda-storage-", clusterstorage.ClaimLeasePrefix)
}

// The claim key of a search storage keeps its prefix whatever the engine
// reports as its Camunda type.
func TestSearchClaimKeyPrefixIsNotTheCamundaType(t *testing.T) {
	storage := onSearch("", "https://es.data.svc:9200")
	storage.Engine.CamundaType = "other"

	key, failure := storage.ClaimKey()

	require.Nil(t, failure)
	assert.True(t, strings.HasPrefix(key, "elasticsearch|"), key)
	assert.True(t, strings.HasPrefix(storage.Contract(), "elasticsearch|"), storage.Contract())
}

func TestCamundaType(t *testing.T) {
	assert.Equal(t, "elasticsearch", onSearch("", "https://es.data.svc:9200").CamundaType())
	assert.Equal(t, "rdbms", onDatabase("", "pg").CamundaType())
	assert.Empty(t, clusterstorage.Storage{}.CamundaType(), "a value with no storage names no type")
}
