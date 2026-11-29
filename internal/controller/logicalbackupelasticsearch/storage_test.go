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

package logicalbackupelasticsearch

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// storageWorld is cluster apps/orders on the search contract that storageRef
// names, a backup of it pinned to the search contract apps/orders-search, and
// the contracts given.
func storageWorld(
	t *testing.T,
	storageRef string,
	contracts ...client.Object,
) (*Reconciler, *countingReader, *v1.CamundaCluster, *v1.LogicalBackupElasticsearch) {
	t.Helper()

	s := runtime.NewScheme()
	require.NoError(t, scheme.AddToScheme(s))
	require.NoError(t, v1.AddToScheme(s))

	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders"},
		Spec:       v1.CamundaClusterSpec{StorageRef: storageRef},
		Status: v1.CamundaClusterStatus{
			Management: &v1.ManagementBinding{BackupRepository: "orders-backups"},
		},
	}
	backup := &v1.LogicalBackupElasticsearch{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "nightly"},
		Spec:       v1.LogicalBackupElasticsearchSpec{ClusterRef: v1.ClusterRef{Name: "orders"}},
		Status: v1.LogicalBackupElasticsearchStatus{
			Repository: "orders-backups",
			Storage: &v1.PinnedStorage{
				SecondaryStorageConfig: "orders-search",
				Endpoint:               "https://orders-es-http.apps.svc:9200",
			},
		},
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(contracts...).Build()
	reader := &countingReader{Reader: c}

	return &Reconciler{Client: c, APIReader: reader, EventRecorder: events.NewFakeRecorder(16)}, reader, cluster, backup
}

func searchContract(name string) *v1.SecondaryStorageConfig {
	return &v1.SecondaryStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: name},
		Spec: v1.SecondaryStorageConfigSpec{
			Type:          v1.SecondaryStorageTypeElasticsearch,
			Elasticsearch: &v1.ElasticsearchStorage{Endpoint: "https://orders-es-http.apps.svc:9200"},
		},
	}
}

// databaseContract is apps/orders-search after an edit that made it a
// relational contract.
func databaseContract() *v1.SecondaryStorageConfig {
	return &v1.SecondaryStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-search"},
		Spec: v1.SecondaryStorageConfigSpec{
			Type:  v1.SecondaryStorageTypeRDBMS,
			RDBMS: &v1.RDBMSStorage{DatabaseConfigRef: "orders-db"},
		},
	}
}

// A running step fails on a destination that moved, and the failure says how
// it moved: to another contract, or to a contract that an edit made
// relational.
func TestDestinationNamesTheMoveOfTheStorage(t *testing.T) {
	cases := map[string]struct {
		storageRef string
		contracts  []client.Object
		reason     string
	}{
		"the contract now describes a relational database": {
			storageRef: "orders-search",
			contracts:  []client.Object{databaseContract()},
			reason:     `the Elasticsearch endpoint of "orders-search" changed from "https://orders-es-http.apps.svc:9200" mid-run`,
		},
		"the cluster names another contract": {
			storageRef: "other-search",
			contracts:  []client.Object{searchContract("other-search")},
			reason:     `the storage contract of the cluster changed from "orders-search" to "other-search" mid-run`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r, reader, cluster, backup := storageWorld(t, tc.storageRef, tc.contracts...)
			part := &v1.BackupPart{}

			storage, _, err := r.destination(context.Background(), backup, cluster, "SnapshotRecords", part)

			require.NoError(t, err)
			assert.Nil(t, storage)
			assert.Equal(t, v1.BackupPartFailed, part.State)
			assert.Contains(t, part.FailureReason, tc.reason)
			assert.Equal(t, map[string]int{"SecondaryStorageConfig": 1}, reader.gets)
		})
	}
}

// The sweep of a deleted cluster does not delete through a pinned contract
// that an edit made relational, and says so.
func TestSweepPinnedSnapshotsRefusesAPinnedContractOfAnotherKind(t *testing.T) {
	r, reader, _, backup := storageWorld(t, "orders-search", databaseContract())

	err := r.sweepPinnedSnapshots(context.Background(), backup)

	assert.ErrorContains(t, err, `the Elasticsearch endpoint of "orders-search" changed from`)
	assert.Equal(t, map[string]int{"SecondaryStorageConfig": 1}, reader.gets)
}

// A backup that never started deletes nothing, so a contract with no
// elasticsearch block releases its finalizer, with the reason in the event.
func TestFinalizerReleasesAnUnpinnedBackupOnAContractWithNoElasticsearchBlock(t *testing.T) {
	r, reader, cluster, backup := storageWorld(t, "orders-search", databaseContract())
	backup.Status.Storage = nil
	recorder := r.EventRecorder.(*events.FakeRecorder)

	es, released, err := r.finalizerElasticsearch(context.Background(), backup, cluster)

	require.NoError(t, err)
	assert.Nil(t, es)
	assert.True(t, released)
	require.Len(t, recorder.Events, 1)
	assert.Contains(t, <-recorder.Events, "SecondaryStorageConfig apps/orders-search has no elasticsearch block")
	assert.Equal(t, map[string]int{"SecondaryStorageConfig": 1}, reader.gets)
}

// The storage of a running step and the pinned storage of the finalizer each
// read the search contract once.
func TestStorageReadsTheSearchContractOnce(t *testing.T) {
	r, reader, cluster, backup := storageWorld(t, "orders-search", searchContract("orders-search"))

	_, err := r.resolveStorage(context.Background(), cluster)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"SecondaryStorageConfig": 1}, reader.gets)

	reader.gets = nil
	_, err = r.resolvePinned(context.Background(), backup)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"SecondaryStorageConfig": 1}, reader.gets)
}

// The finalizer of a started backup and a running step see one value for a
// contract with no elasticsearch block.
func TestResolvePinnedMatchesResolveStorageForAContractWithNoElasticsearchBlock(t *testing.T) {
	r, _, cluster, backup := storageWorld(t, "orders-search", databaseContract())

	fromCluster, err := r.resolveStorage(context.Background(), cluster)
	require.NoError(t, err)
	fromPin, err := r.resolvePinned(context.Background(), backup)
	require.NoError(t, err)

	assert.Equal(t, fromCluster, fromPin)
	assert.Nil(t, fromPin.Search)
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
