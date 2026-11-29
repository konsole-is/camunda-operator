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

package logicalbackup_test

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

// The pre-check of a backup reads the contract that the cluster names and
// nothing behind it, for each kind of storage.
func TestPreCheckReadsOnlyTheNamedContract(t *testing.T) {
	for storageRef, kind := range map[string]clusterstorage.Kind{
		"orders-search":  clusterstorage.KindSearch,
		"orders-storage": clusterstorage.KindDatabase,
	} {
		t.Run(storageRef, func(t *testing.T) {
			reader := storageReader(t, clusterOn(storageRef), &v1.ObjectStorageConfig{
				ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-bucket"},
			})

			_, err := logicalbackup.PreCheck(context.Background(), logicalbackup.PreCheckRequest{
				Reader:     reader,
				Ref:        v1.ClusterRef{Name: "orders"},
				Namespace:  "apps",
				Kind:       kind,
				InProgress: func(context.Context) (string, error) { return "", nil },
			})

			require.NoError(t, err)
			assert.Equal(t, searchReads, reader.gets)
		})
	}
}

// storageObjects are the storage contracts of namespace apps: the search
// contract orders-search, and the database contract orders-storage with its
// DatabaseConfig orders-db and its DatabaseServerConfig orders-pg.
func storageObjects() []client.Object {
	credentials := v1.LocalCredentialsSecretRef{Name: "orders-user", UsernameKey: "username", PasswordKey: "password"}

	return []client.Object{
		&v1.SecondaryStorageConfig{
			ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-search"},
			Spec: v1.SecondaryStorageConfigSpec{
				Type: v1.SecondaryStorageTypeElasticsearch,
				Elasticsearch: &v1.ElasticsearchStorage{
					Endpoint:             "https://orders-es-http.apps.svc:9200",
					CredentialsSecretRef: credentials,
				},
			},
		},
		&v1.SecondaryStorageConfig{
			ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-storage"},
			Spec: v1.SecondaryStorageConfigSpec{
				Type:  v1.SecondaryStorageTypeRDBMS,
				RDBMS: &v1.RDBMSStorage{DatabaseConfigRef: "orders-db"},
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
	case *v1.SecondaryStorageConfig, *v1.DatabaseConfig, *v1.DatabaseServerConfig:
		if r.gets == nil {
			r.gets = map[string]int{}
		}
		r.gets[reflect.TypeOf(obj).Elem().Name()]++
	}

	return r.Reader.Get(ctx, key, obj, opts...)
}

// clusterOn is the CamundaCluster apps/orders on the contract storageRef.
func clusterOn(storageRef string) *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders", UID: "orders-uid"},
		Spec: v1.CamundaClusterSpec{
			Version:           "8.9.4",
			PlatformConfigRef: "platform",
			StorageRef:        storageRef,
			BackupStorageRef:  "orders-bucket",
		},
	}
}

// The reads of the storage as each one was before the storage of a cluster
// moved into one package.
var (
	searchReads = map[string]int{"SecondaryStorageConfig": 1}
)
