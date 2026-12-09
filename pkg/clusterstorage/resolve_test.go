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
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
)

const namespace = "apps"

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	return scheme
}

func newReader(t *testing.T, objects ...client.Object) client.Reader {
	t.Helper()

	return fake.NewClientBuilder().WithScheme(newScheme(t)).WithObjects(objects...).Build()
}

func clusterOn(storage *v1.ClusterStorage) *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders"},
		Spec:       v1.CamundaClusterSpec{Storage: storage},
	}
}

func searchCluster() *v1.CamundaCluster {
	return clusterOn(&v1.ClusterStorage{Search: "orders-search"})
}

func databaseCluster() *v1.CamundaCluster {
	return clusterOn(&v1.ClusterStorage{Database: "orders-db"})
}

func searchContract() *v1.SearchConfig {
	return &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-search"},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "https://orders-es-http.orders.svc:9200",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name: "orders-es-user", UsernameKey: "username", PasswordKey: "password",
			},
		},
	}
}

// unknownEngineContract is searchContract with an engine that the operator
// does not support. The API server refuses it, and a fake client does not.
func unknownEngineContract() *v1.SearchConfig {
	contract := searchContract()
	contract.Spec.Engine = "other"

	return contract
}

var databaseCredentials = v1.LocalCredentialsSecretRef{
	Name: "orders-db-user", UsernameKey: "username", PasswordKey: "password",
}

func databaseConfig() *v1.DatabaseConfig {
	return &v1.DatabaseConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-db"},
		Spec: v1.DatabaseConfigSpec{
			ServerRef:            "orders-pg",
			DatabaseName:         "camunda",
			CredentialsSecretRef: databaseCredentials,
		},
	}
}

func databaseServer() *v1.DatabaseServerConfig {
	return &v1.DatabaseServerConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-pg"},
		Spec: v1.DatabaseServerConfigSpec{
			Engine: v1.DatabaseEnginePostgres,
			Host:   "orders-pg-rw.apps.svc",
			Port:   5432,
		},
	}
}

func names(objects []client.Object) []string {
	out := make([]string, 0, len(objects))
	for _, obj := range objects {
		out = append(out, obj.GetName())
	}

	return out
}

func TestResolveSearchContract(t *testing.T) {
	reader := newReader(t, searchContract())

	storage, failure, err := clusterstorage.Resolve(context.Background(), reader, searchCluster())

	require.NoError(t, err)
	require.Nil(t, failure)
	assert.Equal(t, clusterstorage.KindSearch, storage.Kind)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-search"}, storage.Key)
	assert.Equal(t, "SearchConfig", storage.ObjectKind())
	require.NotNil(t, storage.Search)
	assert.Equal(t, v1.SearchEngineElasticsearch, storage.Search.Engine)
	assert.Equal(t, "https://orders-es-http.orders.svc:9200", storage.Search.Endpoint)
	assert.Equal(t, v1.SearchEngineElasticsearch, storage.Engine.Name)
	assert.Equal(t, "elasticsearch", storage.CamundaType())
	assert.Nil(t, storage.Database)
	assert.Equal(t, []string{"orders-search"}, names(storage.ReadObjects()))
}

func TestResolveDatabaseContract(t *testing.T) {
	reader := newReader(t, databaseConfig(), databaseServer())

	storage, failure, err := clusterstorage.Resolve(context.Background(), reader, databaseCluster())

	require.NoError(t, err)
	require.Nil(t, failure)
	assert.Equal(t, clusterstorage.KindDatabase, storage.Kind)
	assert.Equal(t, "DatabaseConfig", storage.ObjectKind())
	assert.Nil(t, storage.Search)
	assert.Zero(t, storage.Engine)
	assert.Equal(t, "rdbms", storage.CamundaType())
	assert.Equal(
		t, &clusterstorage.Database{
			Server:       types.NamespacedName{Namespace: namespace, Name: "orders-pg"},
			Host:         "orders-pg-rw.apps.svc",
			Port:         5432,
			DatabaseName: "camunda",
			Credentials:  databaseCredentials,
		}, storage.Database,
	)
	assert.Equal(t, []string{"orders-db", "orders-pg"}, names(storage.ReadObjects()))
	assert.Equal(t, "orders-db", storage.Read.DatabaseConfig.Name)
	assert.Equal(t, "orders-pg", storage.Read.DatabaseServerConfig.Name)
}

func TestResolveFailures(t *testing.T) {
	cases := map[string]struct {
		cluster *v1.CamundaCluster
		objects []client.Object
		cause   clusterstorage.Cause
		object  string
		key     string
		message string
	}{
		"no storage field": {
			cluster: clusterOn(nil),
			cause:   clusterstorage.CauseNoReference,
			object:  "CamundaCluster",
			key:     "orders",
			message: "CamundaCluster apps/orders names no storage contract in spec.storage",
		},
		"a storage field with no name": {
			cluster: clusterOn(&v1.ClusterStorage{}),
			cause:   clusterstorage.CauseNoReference,
			object:  "CamundaCluster",
			key:     "orders",
			message: "CamundaCluster apps/orders names no storage contract in spec.storage",
		},
		"a missing SearchConfig": {
			cluster: searchCluster(),
			cause:   clusterstorage.CauseNotFound,
			object:  "SearchConfig",
			key:     "orders-search",
			message: "SearchConfig apps/orders-search does not exist",
		},
		"a SearchConfig of an unknown engine": {
			cluster: searchCluster(),
			objects: []client.Object{unknownEngineContract()},
			cause:   clusterstorage.CauseUnknownEngine,
			object:  "SearchConfig",
			key:     "orders-search",
			message: `SearchConfig apps/orders-search names the unknown search engine "other"`,
		},
		"a missing DatabaseConfig": {
			cluster: databaseCluster(),
			objects: []client.Object{databaseServer()},
			cause:   clusterstorage.CauseNotFound,
			object:  "DatabaseConfig",
			key:     "orders-db",
			message: "DatabaseConfig apps/orders-db does not exist",
		},
		"a missing DatabaseServerConfig": {
			cluster: databaseCluster(),
			objects: []client.Object{databaseConfig()},
			cause:   clusterstorage.CauseNotFound,
			object:  "DatabaseServerConfig",
			key:     "orders-pg",
			message: "DatabaseServerConfig apps/orders-pg does not exist",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			storage, failure, err := clusterstorage.Resolve(
				context.Background(), newReader(t, tc.objects...), tc.cluster,
			)

			require.NoError(t, err)
			assert.Nil(t, storage)
			require.NotNil(t, failure)
			assert.Equal(t, tc.cause, failure.Cause)
			assert.Equal(t, tc.object, failure.Object)
			assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: tc.key}, failure.Key)
			assert.Equal(t, tc.message, failure.Message)
		})
	}
}

// A failed read of the API server is no state that the user corrects, so it
// comes back as an error and never as a failure.
func TestResolveReturnsTransientErrors(t *testing.T) {
	reader := fake.NewClientBuilder().
		WithScheme(newScheme(t)).
		WithObjects(databaseConfig(), databaseServer()).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(
				ctx context.Context,
				c client.WithWatch,
				key client.ObjectKey,
				obj client.Object,
				opts ...client.GetOption,
			) error {
				if _, ok := obj.(*v1.DatabaseServerConfig); ok {
					return errors.New("boom")
				}

				return c.Get(ctx, key, obj, opts...)
			},
		}).
		Build()

	storage, failure, err := clusterstorage.Resolve(context.Background(), reader, databaseCluster())

	assert.Nil(t, storage)
	assert.Nil(t, failure)
	require.ErrorContains(t, err, "boom")
	assert.ErrorContains(t, err, "DatabaseServerConfig apps/orders-pg")
}

// Lookup reads the contract that the cluster names and nothing behind it, so
// a broken chain does not stop a caller that only needs the kind.
func TestLookupReadsOnlyTheNamedContract(t *testing.T) {
	reader := &countingReader{Reader: newReader(t, databaseConfig())}

	ref, failure, err := clusterstorage.Lookup(context.Background(), reader, databaseCluster())

	require.NoError(t, err)
	assert.Nil(t, failure)
	assert.Equal(t, clusterstorage.KindDatabase, ref.Kind)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-db"}, ref.Key)
	assert.Equal(t, "DatabaseConfig", ref.ObjectKind())
	assert.Equal(t, map[string]int{"DatabaseConfig": 1}, reader.gets)
}

func TestLookupReportsAMissingSearchConfig(t *testing.T) {
	_, failure, err := clusterstorage.Lookup(context.Background(), newReader(t), searchCluster())

	require.NoError(t, err)
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseNotFound, failure.Cause)
	assert.Equal(t, "SearchConfig", failure.Object)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-search"}, failure.Key)
}

// Ref.Resolve reads the chain behind the contract that Lookup read and not
// the contract again, so Lookup and Ref.Resolve make the reads of Resolve.
func TestRefResolveReadsOnlyTheChain(t *testing.T) {
	cases := map[string]struct {
		cluster *v1.CamundaCluster
		chain   map[string]int
	}{
		"a search engine": {cluster: searchCluster(), chain: map[string]int{}},
		"a database": {
			cluster: databaseCluster(),
			chain:   map[string]int{"DatabaseServerConfig": 1},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			reader := &countingReader{
				Reader: newReader(t, searchContract(), databaseConfig(), databaseServer()),
			}
			ref, failure, err := clusterstorage.Lookup(context.Background(), reader, tc.cluster)
			require.NoError(t, err)
			require.Nil(t, failure)
			reader.gets = map[string]int{}

			_, failure, err = ref.Resolve(context.Background(), reader)

			require.NoError(t, err)
			require.Nil(t, failure)
			assert.Equal(t, tc.chain, reader.gets)
		})
	}
}

// A Ref that no read returned holds no contract to resolve from.
func TestRefResolveRefusesARefThatNoReadReturned(t *testing.T) {
	_, failure, err := clusterstorage.Ref{Kind: clusterstorage.KindSearch}.Resolve(context.Background(), newReader(t))

	assert.Nil(t, failure)
	assert.Error(t, err)
}

func TestLookupFailures(t *testing.T) {
	cases := map[string]struct {
		cluster *v1.CamundaCluster
		cause   clusterstorage.Cause
	}{
		"no storage field":   {cluster: clusterOn(nil), cause: clusterstorage.CauseNoReference},
		"a missing contract": {cluster: databaseCluster(), cause: clusterstorage.CauseNotFound},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, failure, err := clusterstorage.Lookup(context.Background(), newReader(t), tc.cluster)

			require.NoError(t, err)
			require.NotNil(t, failure)
			assert.Equal(t, tc.cause, failure.Cause)
		})
	}
}

// ResolveContract reads the kind that the caller names, so a DatabaseConfig
// with the name of a SearchConfig does not stand in for it.
func TestResolveContractReadsOnlyTheNamedKind(t *testing.T) {
	sameName := databaseConfig()
	sameName.Name = "orders-search"
	reader := newReader(t, sameName)
	key := types.NamespacedName{Namespace: namespace, Name: "orders-search"}

	storage, failure, err := clusterstorage.ResolveContract(
		context.Background(), reader, clusterstorage.KindSearch, key,
	)

	require.NoError(t, err)
	assert.Nil(t, storage)
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseNotFound, failure.Cause)
	assert.Equal(t, "SearchConfig", failure.Object)
	assert.Equal(t, key, failure.Key)
}

func TestResolveContractReadsTheChain(t *testing.T) {
	reader := newReader(t, databaseConfig(), databaseServer())
	key := types.NamespacedName{Namespace: namespace, Name: "orders-db"}

	storage, failure, err := clusterstorage.ResolveContract(
		context.Background(), reader, clusterstorage.KindDatabase, key,
	)

	require.NoError(t, err)
	require.Nil(t, failure)
	assert.Equal(t, key, storage.Key)
	assert.Equal(t, "camunda", storage.Database.DatabaseName)
	assert.Equal(t, []string{"orders-db", "orders-pg"}, names(storage.ReadObjects()))
}

func TestResolveContractReportsAnUnknownEngine(t *testing.T) {
	key := types.NamespacedName{Namespace: namespace, Name: "orders-search"}

	storage, failure, err := clusterstorage.ResolveContract(
		context.Background(), newReader(t, unknownEngineContract()), clusterstorage.KindSearch, key,
	)

	require.NoError(t, err)
	assert.Nil(t, storage)
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseUnknownEngine, failure.Cause)
	assert.Equal(t, key, failure.Key)
}

func TestResolveContractReportsAMissingContract(t *testing.T) {
	key := types.NamespacedName{Namespace: namespace, Name: "orders-search"}

	_, failure, err := clusterstorage.ResolveContract(
		context.Background(), newReader(t), clusterstorage.KindSearch, key,
	)

	require.NoError(t, err)
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseNotFound, failure.Cause)
	assert.Equal(t, "SearchConfig apps/orders-search does not exist", failure.Message)
}

// Require decides from spec.storage alone, so it takes no reader.
func TestRequire(t *testing.T) {
	assert.Nil(t, clusterstorage.Require(searchCluster(), clusterstorage.KindSearch, "Optimize"))
	assert.Nil(t, clusterstorage.Require(clusterOn(nil), clusterstorage.KindSearch, "Optimize"))
	assert.Nil(t, clusterstorage.Require(clusterOn(&v1.ClusterStorage{}), clusterstorage.KindDatabase, "Optimize"))

	failure := clusterstorage.Require(searchCluster(), clusterstorage.KindDatabase, "a relational backup")
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseWrongKind, failure.Cause)
	assert.Equal(t, clusterstorage.KindDatabase, failure.Want)
	assert.Equal(t, clusterstorage.KindSearch, failure.Got)
	assert.Equal(t, "SearchConfig", failure.Object)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-search"}, failure.Key)
	assert.Equal(
		t,
		"CamundaCluster apps/orders names the SearchConfig orders-search in spec.storage.search, "+
			"and a relational backup needs a relational database",
		failure.Message,
	)

	failure = clusterstorage.Require(databaseCluster(), clusterstorage.KindSearch, "Optimize")
	require.NotNil(t, failure)
	assert.Equal(t, "DatabaseConfig", failure.Object)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-db"}, failure.Key)
	assert.Equal(
		t,
		"CamundaCluster apps/orders names the DatabaseConfig orders-db in spec.storage.database, "+
			"and Optimize needs a search engine",
		failure.Message,
	)
}

func TestObjectKindOfARefWithoutAnObject(t *testing.T) {
	assert.Equal(t, "SearchConfig", clusterstorage.Ref{Kind: clusterstorage.KindSearch}.ObjectKind())
	assert.Equal(t, "DatabaseConfig", clusterstorage.Ref{Kind: clusterstorage.KindDatabase}.ObjectKind())
	assert.Equal(t, "storage contract", clusterstorage.Ref{}.ObjectKind())
}

func TestKindNoun(t *testing.T) {
	assert.Equal(t, "a search engine", clusterstorage.KindSearch.Noun())
	assert.Equal(t, "a relational database", clusterstorage.KindDatabase.Noun())
	assert.Equal(t, `storage of the unknown kind ""`, clusterstorage.Kind("").Noun())
}

func TestStorageReturnsTheBlockOfItsKindOnly(t *testing.T) {
	search := &v1.SearchConfigSpec{Endpoint: "https://orders-es-http.apps.svc:9200"}
	database := &clusterstorage.Database{DatabaseName: "camunda"}

	onSearch := clusterstorage.Storage{Ref: clusterstorage.Ref{Kind: clusterstorage.KindSearch}, Search: search}
	assert.Same(t, search, onSearch.SearchSpec())
	assert.Nil(t, onSearch.DatabaseChain())

	onDatabase := clusterstorage.Storage{Ref: clusterstorage.Ref{Kind: clusterstorage.KindDatabase}, Database: database}
	assert.Same(t, database, onDatabase.DatabaseChain())
	assert.Nil(t, onDatabase.SearchSpec())

	mixed := clusterstorage.Storage{Ref: clusterstorage.Ref{Kind: clusterstorage.KindDatabase}, Search: search}
	assert.Nil(t, mixed.SearchSpec(), "a block of the other kind is not returned")
	assert.Nil(t, mixed.DatabaseChain(), "a kind with no block returns nil")
}

func TestNewSearchStorage(t *testing.T) {
	contract := searchContract()

	storage, failure := clusterstorage.NewSearchStorage(contract)

	require.Nil(t, failure)
	assert.Equal(t, clusterstorage.KindSearch, storage.Kind)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-search"}, storage.Key)
	assert.Same(t, contract, storage.Object)
	assert.Equal(t, &contract.Spec, storage.Search)
	assert.NotSame(t, &contract.Spec, storage.Search, "the storage holds a copy of the spec")
	assert.Equal(t, v1.SearchEngineElasticsearch, storage.Engine.Name)
	assert.Equal(t, "elasticsearch", storage.CamundaType())
}

func TestNewSearchStorageRefusesAnUnknownEngine(t *testing.T) {
	storage, failure := clusterstorage.NewSearchStorage(unknownEngineContract())

	assert.Nil(t, storage)
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseUnknownEngine, failure.Cause)
	assert.Equal(t, "SearchConfig", failure.Object)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-search"}, failure.Key)
	assert.Equal(t, `SearchConfig apps/orders-search names the unknown search engine "other"`, failure.Message)
}

// countingReader counts the Gets that pass through it, by the Go type name of
// the object, which is its kind.
type countingReader struct {
	client.Reader
	gets map[string]int
}

func (r *countingReader) Get(
	ctx context.Context,
	key client.ObjectKey,
	obj client.Object,
	opts ...client.GetOption,
) error {
	if r.gets == nil {
		r.gets = map[string]int{}
	}
	r.gets[reflect.TypeOf(obj).Elem().Name()]++

	return r.Reader.Get(ctx, key, obj, opts...)
}
