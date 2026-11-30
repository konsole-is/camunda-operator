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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
)

// clusterNamespace is where the fixtures put the cluster and its storage
// contract.
const clusterNamespace = "my-ns"

// cluster builds a CamundaCluster on the SearchConfig of search that passes
// every pre-check, so each test can break exactly one thing.
func cluster() *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "my-cluster", Namespace: clusterNamespace},
		Spec: v1.CamundaClusterSpec{
			Storage:          &v1.ClusterStorage{Search: "my-storage"},
			BackupStorageRef: "my-bucket",
		},
	}
}

// onDatabase moves c onto the DatabaseConfig of databaseConfig.
func onDatabase(c *v1.CamundaCluster) *v1.CamundaCluster {
	c.Spec.Storage = &v1.ClusterStorage{Database: "my-database"}

	return c
}

func search() *v1.SearchConfig {
	return &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "my-storage", Namespace: clusterNamespace},
		Spec:       v1.SearchConfigSpec{Engine: v1.SearchEngineElasticsearch},
	}
}

// databaseConfig is the DatabaseConfig of onDatabase. Its server does not
// exist.
func databaseConfig() *v1.DatabaseConfig {
	return &v1.DatabaseConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "my-database", Namespace: clusterNamespace},
		Spec:       v1.DatabaseConfigSpec{ServerRef: "missing-pg", DatabaseName: "camunda"},
	}
}

func bucket() *v1.ObjectStorageConfig {
	return bucketIn(clusterNamespace)
}

func bucketIn(namespace string) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{ObjectMeta: metav1.ObjectMeta{Name: "my-bucket", Namespace: namespace}}
}

func newReader(t *testing.T, objects ...client.Object) client.Reader {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))

	return fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
}

// request builds a pre-check request for an Elasticsearch-backed backup in
// the cluster namespace, with no other backup running.
func request(reader client.Reader) logicalbackup.PreCheckRequest {
	return logicalbackup.PreCheckRequest{
		Reader:    reader,
		Ref:       v1.ClusterRef{Name: "my-cluster"},
		Namespace: clusterNamespace,
		Kind:      clusterstorage.KindSearch,
		Consumer:  "an Elasticsearch backup",
		InProgress: func(context.Context) (string, error) {
			return "", nil
		},
	}
}

// A Get with an empty name errors as an invalid request, not a NotFound, so
// without its own guard an unset spec.storage loops forever as transient.
func TestPreCheckRejectsAClusterWithoutStorage(t *testing.T) {
	broken := cluster()
	broken.Spec.Storage = nil

	_, err := logicalbackup.PreCheck(context.Background(), request(newReader(t, broken, bucket())))

	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Contains(t, failure.Message, "spec.storage")
}

func TestPreCheckPasses(t *testing.T) {
	reader := newReader(t, cluster(), search(), bucket())

	result, err := logicalbackup.PreCheck(context.Background(), request(reader))

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "my-cluster", result.Cluster.Name)
	assert.Equal(t, "my-storage", result.Storage.Key.Name)
	assert.Equal(t, "my-bucket", result.Bucket.Name)
}

// A ClusterRef never crosses namespaces: the cluster and its storage
// contract are read from the namespace of the backup, and a same-named cluster
// elsewhere is never picked up.
func TestPreCheckReadsTheClusterFromTheBackupNamespace(t *testing.T) {
	elsewhere := cluster()
	elsewhere.Namespace = "elsewhere"
	reader := newReader(t, cluster(), elsewhere, search(), bucket())

	req := request(reader)
	req.Namespace = clusterNamespace
	result, err := logicalbackup.PreCheck(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, clusterNamespace, result.Cluster.Namespace)
	assert.Equal(t, clusterNamespace, result.Storage.Key.Namespace)

	req.Namespace = "backups-ns"
	_, err = logicalbackup.PreCheck(context.Background(), req)
	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Contains(t, failure.Message, "backups-ns/my-cluster")
}

func TestPreCheckFailures(t *testing.T) {
	tests := []struct {
		name    string
		objects []client.Object
		mutate  func(*logicalbackup.PreCheckRequest)
		reason  string
		waiting bool
		message string
	}{
		{
			name:    "the cluster does not exist",
			objects: []client.Object{search(), bucket()},
			reason:  v1.ReasonInvalidReference,
			message: "my-ns/my-cluster",
		},
		{
			name: "the cluster has no backup storage",
			objects: func() []client.Object {
				c := cluster()
				c.Spec.BackupStorageRef = ""
				return []client.Object{c, search(), bucket()}
			}(),
			reason:  v1.ReasonInvalidReference,
			message: "backupStorageRef",
		},
		{
			name: "the cluster is suspended",
			objects: func() []client.Object {
				c := cluster()
				c.Spec.Suspend = true
				return []client.Object{c, search(), bucket()}
			}(),
			reason:  v1.ReasonClusterSuspended,
			waiting: true,
			message: "suspended",
		},
		{
			name: "another cluster holds the backend of the cluster",
			objects: func() []client.Object {
				c := cluster()
				c.Status.Conditions = []metav1.Condition{{
					Type:               v1.ConditionReady,
					Status:             metav1.ConditionFalse,
					Reason:             v1.ReasonStorageAlreadyAttached,
					LastTransitionTime: metav1.Now(),
				}}
				return []client.Object{c, search(), bucket()}
			}(),
			reason:  v1.ReasonClusterSuspended,
			waiting: true,
			message: "suspended",
		},
		{
			name: "the cluster waits for a storage handover",
			objects: func() []client.Object {
				c := cluster()
				c.Status.Conditions = []metav1.Condition{{
					Type:               v1.ConditionReady,
					Status:             metav1.ConditionFalse,
					Reason:             v1.ReasonWaitingForHandover,
					LastTransitionTime: metav1.Now(),
				}}
				return []client.Object{c, search(), bucket()}
			}(),
			reason:  v1.ReasonClusterSuspended,
			waiting: true,
			message: "suspended",
		},
		{
			name:    "the SearchConfig does not exist",
			objects: []client.Object{cluster(), bucket()},
			reason:  v1.ReasonInvalidReference,
			message: "my-ns/my-storage",
		},
		{
			name:    "the storage type does not match the backup kind",
			objects: []client.Object{onDatabase(cluster()), databaseConfig(), bucket()},
			reason:  v1.ReasonStorageTypeMismatch,
			message: "CamundaCluster my-ns/my-cluster names the DatabaseConfig my-database in " +
				"spec.storage.database, and an Elasticsearch backup needs a search engine",
		},
		{
			name:    "the bucket does not exist",
			objects: []client.Object{cluster(), search()},
			reason:  v1.ReasonInvalidReference,
			message: "my-bucket",
		},
		{
			name: "the bucket exists only in another namespace",
			objects: []client.Object{
				cluster(), search(), bucketIn("other-ns"),
			},
			reason:  v1.ReasonInvalidReference,
			message: "my-ns/my-bucket",
		},
		{
			name:    "another backup of the cluster runs",
			objects: []client.Object{cluster(), search(), bucket()},
			mutate: func(req *logicalbackup.PreCheckRequest) {
				req.InProgress = func(context.Context) (string, error) {
					return "my-cluster-1748937221", nil
				}
			},
			reason:  v1.ReasonBackupInProgress,
			waiting: true,
			message: "my-cluster-1748937221",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := request(newReader(t, tt.objects...))
			if tt.mutate != nil {
				tt.mutate(&req)
			}

			result, err := logicalbackup.PreCheck(context.Background(), req)

			assert.Nil(t, result)
			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, tt.reason, failure.Reason)
			assert.Contains(t, failure.Message, tt.message)
			assert.Equal(t, tt.waiting, logicalbackup.Waiting(err))
		})
	}
}

// A backup kind reads only the contract that the cluster names. A cluster on
// the other kind of storage reports that kind, also when the chain behind its
// contract is broken.
func TestPreCheckReportsTheWrongKindBeforeTheChain(t *testing.T) {
	// request asks for an Elasticsearch backup, and the server of the
	// DatabaseConfig does not exist.
	_, err := logicalbackup.PreCheck(
		context.Background(),
		request(newReader(t, onDatabase(cluster()), databaseConfig(), bucket())),
	)

	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, v1.ReasonStorageTypeMismatch, failure.Reason)
}

// The Ready condition of the cluster carries InvalidReference from a check of
// its own that failed. Every resource this pre-check reads is present, so what
// it proves is that it does not turn that reason into ClusterSuspended: a
// cluster on a failed check keeps its workloads, so it is not suspended.
//
// Each backup kind gates on its own after this. LogicalBackupRDBMS also
// requires the cluster to run the spec it declares.
func TestPreCheckDoesNotReportClusterSuspendedForAFailedReferenceCheck(t *testing.T) {
	c := cluster()
	c.Status.Conditions = []metav1.Condition{{
		Type:               v1.ConditionReady,
		Status:             metav1.ConditionFalse,
		Reason:             v1.ReasonInvalidReference,
		LastTransitionTime: metav1.Now(),
	}}

	result, err := logicalbackup.PreCheck(
		context.Background(),
		request(newReader(t, c, search(), bucket())),
	)

	require.NoError(t, err)
	assert.NotNil(t, result)
}

// A failure to read the API server is transient, not a state of the backup:
// it must not surface as a condition reason.
func TestPreCheckPropagatesTransientErrors(t *testing.T) {
	req := request(newReader(t, cluster(), search(), bucket()))
	req.InProgress = func(context.Context) (string, error) {
		return "", errors.New("listing backups: connection refused")
	}

	result, err := logicalbackup.PreCheck(context.Background(), req)

	assert.Nil(t, result)
	require.Error(t, err)
	var failure *conditions.PreCheckFailure
	assert.NotErrorAs(t, err, &failure)
	assert.False(t, logicalbackup.Waiting(err))
}
