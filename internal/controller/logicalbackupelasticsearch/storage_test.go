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

// storageWorld is cluster apps/orders on the storage that storage names, a
// backup of it pinned to the SearchConfig apps/orders-search, and the
// contracts given.
func storageWorld(
	t *testing.T,
	storage *v1.ClusterStorage,
	contracts ...client.Object,
) (*Reconciler, *countingReader, *v1.CamundaCluster, *v1.LogicalBackupElasticsearch) {
	t.Helper()

	s := runtime.NewScheme()
	require.NoError(t, scheme.AddToScheme(s))
	require.NoError(t, v1.AddToScheme(s))

	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders"},
		Spec:       v1.CamundaClusterSpec{Storage: storage},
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
				SearchConfig: "orders-search",
				Endpoint:     "https://orders-es-http.apps.svc:9200",
			},
		},
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(contracts...).Build()
	reader := &countingReader{Reader: c}

	return &Reconciler{Client: c, APIReader: reader, EventRecorder: events.NewFakeRecorder(16)}, reader, cluster, backup
}

// onSearch is the storage field that names the SearchConfig apps/<name>.
func onSearch(name string) *v1.ClusterStorage {
	return &v1.ClusterStorage{Search: name}
}

// searchConfig is the SearchConfig apps/<name> at the endpoint that the backup
// of storageWorld pins.
func searchConfig(name string) *v1.SearchConfig {
	return searchConfigAt(name, "https://orders-es-http.apps.svc:9200")
}

func searchConfigAt(name, endpoint string) *v1.SearchConfig {
	return &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: name},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: endpoint,
		},
	}
}

// unknownEngine is searchConfig with an engine that the API server refuses
// and a fake client does not.
func unknownEngine(name string) *v1.SearchConfig {
	contract := searchConfig(name)
	contract.Spec.Engine = "other"

	return contract
}

// A running step fails on a destination that moved, and the failure says how
// it moved: to another contract, or to another endpoint of the pinned one.
func TestDestinationNamesTheMoveOfTheStorage(t *testing.T) {
	cases := map[string]struct {
		storage   *v1.ClusterStorage
		contracts []client.Object
		reason    string
		reads     map[string]int
	}{
		"the SearchConfig points at another endpoint": {
			storage:   onSearch("orders-search"),
			contracts: []client.Object{searchConfigAt("orders-search", "https://other-es-http.apps.svc:9200")},
			reason:    `the Elasticsearch endpoint of "orders-search" changed from "https://orders-es-http.apps.svc:9200" mid-run`,
			reads:     map[string]int{"SearchConfig": 1},
		},
		"the cluster names another SearchConfig": {
			storage:   onSearch("other-search"),
			contracts: []client.Object{searchConfig("other-search")},
			reason:    `the storage contract of the cluster changed from "orders-search" to "other-search" mid-run`,
			reads:     map[string]int{"SearchConfig": 1},
		},
		"the cluster moved to a relational database": {
			storage: &v1.ClusterStorage{Database: "orders-db"},
			reason:  `the storage contract of the cluster changed from SearchConfig "orders-search" to DatabaseConfig "orders-db" mid-run`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r, reader, cluster, backup := storageWorld(t, tc.storage, tc.contracts...)
			part := &v1.BackupPart{}

			storage, _, err := r.destination(context.Background(), backup, cluster, "SnapshotRecords", part)

			require.NoError(t, err)
			assert.Nil(t, storage)
			assert.Equal(t, v1.BackupPartFailed, part.State)
			assert.Contains(t, part.FailureReason, tc.reason)
			assert.Equal(t, tc.reads, reader.gets)
		})
	}
}

// A running step fails on a SearchConfig of an engine that the operator does
// not support, and the failure names the engine.
func TestDestinationNamesAnUnknownEngine(t *testing.T) {
	r, _, cluster, backup := storageWorld(t, onSearch("orders-search"), unknownEngine("orders-search"))
	part := &v1.BackupPart{}

	storage, _, err := r.destination(context.Background(), backup, cluster, "SnapshotRecords", part)

	require.NoError(t, err)
	assert.Nil(t, storage)
	assert.Equal(t, v1.BackupPartFailed, part.State)
	assert.Contains(t, part.FailureReason, `SearchConfig apps/orders-search names the unknown search engine "other"`)
}

// The sweep of a deleted cluster does not delete through a pinned
// SearchConfig that points at another endpoint, and says so.
func TestSweepPinnedSnapshotsRefusesAPinnedSearchConfigThatMoved(t *testing.T) {
	r, reader, _, backup := storageWorld(
		t, onSearch("orders-search"), searchConfigAt("orders-search", "https://other-es-http.apps.svc:9200"),
	)

	err := r.sweepPinnedSnapshots(context.Background(), backup)

	assert.ErrorContains(t, err, `the Elasticsearch endpoint of "orders-search" changed from`)
	assert.Equal(t, map[string]int{"SearchConfig": 1}, reader.gets)
}

// A backup that never started deletes nothing, so a cluster on a relational
// database releases its finalizer, with the reason in the event, and nothing
// of its storage is read.
func TestFinalizerReleasesAnUnpinnedBackupOfAClusterOnADatabase(t *testing.T) {
	r, reader, cluster, backup := storageWorld(t, &v1.ClusterStorage{Database: "orders-db"})
	backup.Status.Storage = nil
	recorder := r.EventRecorder.(*events.FakeRecorder)

	es, released, err := r.finalizerElasticsearch(context.Background(), backup, cluster)

	require.NoError(t, err)
	assert.Nil(t, es)
	assert.True(t, released)
	require.Len(t, recorder.Events, 1)
	assert.Contains(t, <-recorder.Events, "DatabaseConfig apps/orders-db is not a search contract")
	assert.Empty(t, reader.gets)
}

// The storage of a running step and the pinned storage of the finalizer each
// read the SearchConfig once.
func TestStorageReadsTheSearchConfigOnce(t *testing.T) {
	r, reader, cluster, backup := storageWorld(t, onSearch("orders-search"), searchConfig("orders-search"))

	_, err := r.resolveStorage(context.Background(), cluster)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"SearchConfig": 1}, reader.gets)

	reader.gets = nil
	_, err = r.resolvePinned(context.Background(), backup)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"SearchConfig": 1}, reader.gets)
}

// The finalizer of a started backup and a running step see one value for the
// SearchConfig that both name.
func TestResolvePinnedMatchesResolveStorage(t *testing.T) {
	r, _, cluster, backup := storageWorld(t, onSearch("orders-search"), searchConfig("orders-search"))

	fromCluster, err := r.resolveStorage(context.Background(), cluster)
	require.NoError(t, err)
	fromPin, err := r.resolvePinned(context.Background(), backup)
	require.NoError(t, err)

	assert.Equal(t, fromCluster, fromPin)
	require.NotNil(t, fromPin.Search)
	assert.Equal(t, "https://orders-es-http.apps.svc:9200", fromPin.Search.Endpoint)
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
