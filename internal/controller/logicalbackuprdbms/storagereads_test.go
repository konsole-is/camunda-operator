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

package logicalbackuprdbms

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
)

// The pre-check reads the contract, so the dump reads only the chain behind
// it. Admission and the running step each read every object once.
func TestResolveDumpReadsOnlyTheChain(t *testing.T) {
	reader := storageReader(t)
	cluster := clusterOn(&v1.ClusterStorage{Database: "orders-db"})
	ref, failure, err := clusterstorage.Lookup(context.Background(), reader, cluster)
	require.NoError(t, err)
	require.Nil(t, failure)
	reader.gets = nil
	r := &LogicalBackupRDBMSReconciler{APIReader: reader}

	_, _, _ = r.resolveDump(context.Background(), &v1.LogicalBackupRDBMS{}, &logicalbackup.PreCheckResult{
		Cluster: cluster,
		Storage: ref,
	})

	assert.Equal(t, chainReads, reader.gets)
}

// The running step refuses a cluster that names a search engine before it
// reads any storage contract.
func TestResolveRunningRefusesASearchClusterBeforeAnyRead(t *testing.T) {
	reader := storageReader(t, clusterOn(&v1.ClusterStorage{Search: "orders-search"}))
	r := &LogicalBackupRDBMSReconciler{APIReader: reader}
	backup := &v1.LogicalBackupRDBMS{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "nightly"},
		Spec:       v1.LogicalBackupRDBMSSpec{ClusterRef: v1.ClusterRef{Name: "orders"}},
	}

	_, failure, err := r.resolveRunning(context.Background(), backup)

	require.NoError(t, err)
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Equal(
		t,
		"CamundaCluster apps/orders names the SearchConfig orders-search in spec.storage.search, "+
			"and a relational backup needs a relational database",
		failure.Message,
	)
	assert.Empty(t, reader.gets)
}

// storageObjects are the storage contracts of namespace apps: the
// SearchConfig orders-search, and the DatabaseConfig orders-db with its
// DatabaseServerConfig orders-pg.
func storageObjects() []client.Object {
	credentials := v1.LocalCredentialsSecretRef{Name: "orders-user", UsernameKey: "username", PasswordKey: "password"}

	return []client.Object{
		&v1.SearchConfig{
			ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-search"},
			Spec: v1.SearchConfigSpec{
				Engine:               v1.SearchEngineElasticsearch,
				Endpoint:             "https://orders-es-http.apps.svc:9200",
				CredentialsSecretRef: credentials,
			},
		},
		&v1.DatabaseConfig{
			ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-db"},
			Spec: v1.DatabaseConfigSpec{
				ServerRef: "orders-pg", DatabaseName: "camunda", CredentialsSecretRef: credentials,
			},
		},
		&v1.DatabaseServerConfig{
			ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-pg"},
			Spec:       v1.DatabaseServerConfigSpec{Host: "orders-pg-rw.apps.svc", Port: 5432},
		},
	}
}

// storageReader is a fake reader over storageObjects and objects that counts
// the Gets of the storage kinds.
func storageReader(t *testing.T, objects ...client.Object) *countingReader {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(append(storageObjects(), objects...)...).Build()

	return &countingReader{Reader: c}
}

// countingReader counts the Gets of the storage kinds that pass through it,
// by the Go type name of the object, which is its kind.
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
	switch obj.(type) {
	case *v1.SearchConfig, *v1.DatabaseConfig, *v1.DatabaseServerConfig:
		if r.gets == nil {
			r.gets = map[string]int{}
		}
		r.gets[reflect.TypeOf(obj).Elem().Name()]++
	}

	return r.Reader.Get(ctx, key, obj, opts...)
}

// clusterOn is the CamundaCluster apps/orders on storage.
func clusterOn(storage *v1.ClusterStorage) *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders", UID: "orders-uid"},
		Spec: v1.CamundaClusterSpec{
			Version:           "8.9.4",
			PlatformConfigRef: "platform",
			Storage:           storage,
			BackupStorageRef:  "orders-bucket",
		},
	}
}

var (
	chainReads = map[string]int{"DatabaseServerConfig": 1}
)
