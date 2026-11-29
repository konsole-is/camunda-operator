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

func clusterOn(storageRef string) *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders"},
		Spec:       v1.CamundaClusterSpec{StorageRef: storageRef},
	}
}

func searchContract() *v1.SecondaryStorageConfig {
	return &v1.SecondaryStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-search"},
		Spec: v1.SecondaryStorageConfigSpec{
			Type: v1.SecondaryStorageTypeElasticsearch,
			Elasticsearch: &v1.ElasticsearchStorage{
				Endpoint: "https://orders-es-http.orders.svc:9200",
				CredentialsSecretRef: v1.LocalCredentialsSecretRef{
					Name: "orders-es-user", UsernameKey: "username", PasswordKey: "password",
				},
			},
		},
	}
}

func databaseContract() *v1.SecondaryStorageConfig {
	return &v1.SecondaryStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-storage"},
		Spec: v1.SecondaryStorageConfigSpec{
			Type:  v1.SecondaryStorageTypeRDBMS,
			RDBMS: &v1.RDBMSStorage{DatabaseConfigRef: "orders-db"},
		},
	}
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

	storage, failure, err := clusterstorage.Resolve(context.Background(), reader, clusterOn("orders-search"))

	require.NoError(t, err)
	require.Nil(t, failure)
	assert.Equal(t, clusterstorage.KindSearch, storage.Kind)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-search"}, storage.Key)
	require.NotNil(t, storage.Search)
	assert.Equal(t, "https://orders-es-http.orders.svc:9200", storage.Search.Endpoint)
	assert.Nil(t, storage.Database)
	assert.Equal(t, []string{"orders-search"}, names(storage.ReadObjects()))
}

func TestResolveDatabaseContract(t *testing.T) {
	reader := newReader(t, databaseContract(), databaseConfig(), databaseServer())

	storage, failure, err := clusterstorage.Resolve(context.Background(), reader, clusterOn("orders-storage"))

	require.NoError(t, err)
	require.Nil(t, failure)
	assert.Equal(t, clusterstorage.KindDatabase, storage.Kind)
	assert.Nil(t, storage.Search)
	assert.Equal(
		t, &clusterstorage.Database{
			Server:       types.NamespacedName{Namespace: namespace, Name: "orders-pg"},
			Host:         "orders-pg-rw.apps.svc",
			Port:         5432,
			DatabaseName: "camunda",
			Credentials:  databaseCredentials,
		}, storage.Database,
	)
	assert.Equal(t, []string{"orders-storage", "orders-db", "orders-pg"}, names(storage.ReadObjects()))
	assert.Equal(t, "orders-db", storage.Read.DatabaseConfig.Name)
	assert.Equal(t, "orders-pg", storage.Read.DatabaseServerConfig.Name)
}

func TestResolveFailures(t *testing.T) {
	noBlock := databaseContract()
	noBlock.Spec.RDBMS = nil

	cases := map[string]struct {
		cluster *v1.CamundaCluster
		objects []client.Object
		cause   clusterstorage.Cause
		object  string
		key     string
		message string
	}{
		"no storage reference": {
			cluster: clusterOn(""),
			cause:   clusterstorage.CauseNoReference,
			object:  "CamundaCluster",
			key:     "orders",
			message: "CamundaCluster apps/orders has no spec.storageRef",
		},
		"a missing contract": {
			cluster: clusterOn("orders-storage"),
			cause:   clusterstorage.CauseNotFound,
			object:  "SecondaryStorageConfig",
			key:     "orders-storage",
			message: "SecondaryStorageConfig apps/orders-storage does not exist",
		},
		"a missing DatabaseConfig": {
			cluster: clusterOn("orders-storage"),
			objects: []client.Object{databaseContract(), databaseServer()},
			cause:   clusterstorage.CauseNotFound,
			object:  "DatabaseConfig",
			key:     "orders-db",
			message: "DatabaseConfig apps/orders-db does not exist",
		},
		"a missing DatabaseServerConfig": {
			cluster: clusterOn("orders-storage"),
			objects: []client.Object{databaseContract(), databaseConfig()},
			cause:   clusterstorage.CauseNotFound,
			object:  "DatabaseServerConfig",
			key:     "orders-pg",
			message: "DatabaseServerConfig apps/orders-pg does not exist",
		},
		"a contract without the block of its type": {
			cluster: clusterOn("orders-storage"),
			objects: []client.Object{noBlock},
			cause:   clusterstorage.CauseNoAddress,
			object:  "SecondaryStorageConfig",
			key:     "orders-storage",
			message: `SecondaryStorageConfig "apps/orders-storage" has type rdbms and no rdbms block`,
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
		WithObjects(databaseContract(), databaseConfig(), databaseServer()).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(
				ctx context.Context,
				c client.WithWatch,
				key client.ObjectKey,
				obj client.Object,
				opts ...client.GetOption,
			) error {
				if _, ok := obj.(*v1.DatabaseConfig); ok {
					return errors.New("boom")
				}

				return c.Get(ctx, key, obj, opts...)
			},
		}).
		Build()

	storage, failure, err := clusterstorage.Resolve(context.Background(), reader, clusterOn("orders-storage"))

	assert.Nil(t, storage)
	assert.Nil(t, failure)
	require.ErrorContains(t, err, "boom")
	assert.ErrorContains(t, err, "DatabaseConfig apps/orders-db")
}

// Lookup reads the contract that the cluster names and nothing behind it, so
// a broken chain does not stop a caller that only needs the kind.
func TestLookupReadsOnlyTheNamedContract(t *testing.T) {
	reader := &countingReader{Reader: newReader(t, databaseContract())}

	ref, failure, err := clusterstorage.Lookup(context.Background(), reader, clusterOn("orders-storage"))

	require.NoError(t, err)
	assert.Nil(t, failure)
	assert.Equal(t, clusterstorage.KindDatabase, ref.Kind)
	assert.Equal(t, types.NamespacedName{Namespace: namespace, Name: "orders-storage"}, ref.Key)
	assert.Equal(t, "SecondaryStorageConfig", ref.ObjectKind())
	assert.Equal(t, map[string]int{"SecondaryStorageConfig": 1}, reader.gets)
}

// Ref.Resolve reads the chain behind the contract that Lookup read and not
// the contract again, so Lookup and Ref.Resolve make the reads of Resolve.
func TestRefResolveReadsOnlyTheChain(t *testing.T) {
	cases := map[string]struct {
		storageRef string
		chain      map[string]int
	}{
		"a search engine": {storageRef: "orders-search", chain: map[string]int{}},
		"a database": {
			storageRef: "orders-storage",
			chain:      map[string]int{"DatabaseConfig": 1, "DatabaseServerConfig": 1},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			reader := &countingReader{
				Reader: newReader(t, searchContract(), databaseContract(), databaseConfig(), databaseServer()),
			}
			ref, failure, err := clusterstorage.Lookup(context.Background(), reader, clusterOn(tc.storageRef))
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
		"no storage reference": {cluster: clusterOn(""), cause: clusterstorage.CauseNoReference},
		"a missing contract":   {cluster: clusterOn("orders-storage"), cause: clusterstorage.CauseNotFound},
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

// ResolveContract reports the wrong kind before it reads the chain, so a
// contract of the other kind reads the same whether its chain is whole or not.
func TestResolveContractChecksTheKindFirst(t *testing.T) {
	reader := newReader(t, databaseContract())
	key := types.NamespacedName{Namespace: namespace, Name: "orders-storage"}

	storage, failure, err := clusterstorage.ResolveContract(
		context.Background(), reader, clusterstorage.KindSearch, key,
	)

	require.NoError(t, err)
	assert.Nil(t, storage)
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseWrongKind, failure.Cause)
	assert.Equal(t, clusterstorage.KindSearch, failure.Want)
	assert.Equal(t, clusterstorage.KindDatabase, failure.Got)
	assert.Equal(t, "SecondaryStorageConfig", failure.Object)
	assert.Equal(t, key, failure.Key)
	assert.Equal(
		t,
		"SecondaryStorageConfig apps/orders-storage describes a relational database, not a search engine",
		failure.Message,
	)
}

func TestResolveContractReadsTheChain(t *testing.T) {
	reader := newReader(t, databaseContract(), databaseConfig(), databaseServer())
	key := types.NamespacedName{Namespace: namespace, Name: "orders-storage"}

	storage, failure, err := clusterstorage.ResolveContract(
		context.Background(), reader, clusterstorage.KindDatabase, key,
	)

	require.NoError(t, err)
	require.Nil(t, failure)
	assert.Equal(t, key, storage.Key)
	assert.Equal(t, "camunda", storage.Database.DatabaseName)
	assert.Equal(t, []string{"orders-storage", "orders-db", "orders-pg"}, names(storage.ReadObjects()))
}

func TestResolveContractReportsAMissingContract(t *testing.T) {
	key := types.NamespacedName{Namespace: namespace, Name: "orders-search"}

	_, failure, err := clusterstorage.ResolveContract(
		context.Background(), newReader(t), clusterstorage.KindSearch, key,
	)

	require.NoError(t, err)
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseNotFound, failure.Cause)
	assert.Equal(t, "SecondaryStorageConfig apps/orders-search does not exist", failure.Message)
}

func TestRequire(t *testing.T) {
	search := clusterstorage.Ref{Kind: clusterstorage.KindSearch}

	assert.Nil(t, search.Require(clusterstorage.KindSearch))

	failure := search.Require(clusterstorage.KindDatabase)
	require.NotNil(t, failure)
	assert.Equal(t, clusterstorage.CauseWrongKind, failure.Cause)
	assert.Equal(t, clusterstorage.KindDatabase, failure.Want)
	assert.Equal(t, clusterstorage.KindSearch, failure.Got)
}

func TestKindNoun(t *testing.T) {
	assert.Equal(t, "a search engine", clusterstorage.KindSearch.Noun())
	assert.Equal(t, "a relational database", clusterstorage.KindDatabase.Noun())
	assert.Equal(t, `storage of the unknown kind ""`, clusterstorage.Kind("").Noun())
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
