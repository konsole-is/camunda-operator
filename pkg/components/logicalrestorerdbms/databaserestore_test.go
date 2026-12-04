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

package logicalrestorerdbms

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

func TestBuildDatabaseRestoreReadsTheDatabaseBackupIntoTheDatabaseOfTheTarget(t *testing.T) {
	child := BuildDatabaseRestore(DatabaseRestoreInput{
		Restore: sourceRestore(), Cluster: targetCluster(), DatabaseBackup: "nightly-1",
	})

	assert.Equal(t, "restore-1", child.Name)
	assert.Equal(t, "apps", child.Namespace)
	assert.Equal(t, "orders-db", child.Spec.DatabaseConfigRef)
	assert.Equal(t, v1.DatabaseRestoreSource{BackupRef: &v1.LogicalBackupRef{Name: "nightly-1"}}, child.Spec.Source)
	assert.Equal(t, "orders-sa", child.Spec.ServiceAccountName)
	assert.Equal(
		t, map[string]string{
			labels.LogicalRestoreRDBMSKey: "restore-1",
			labels.ClusterKey:             "orders",
			labels.ComponentKey:           ComponentName,
			labels.ManagedByKey:           labels.ManagedBy,
		}, child.Labels,
	)
	assert.Nil(t, child.Spec.Pod)
	assert.Empty(t, child.Spec.PostgresImage)
}

func TestBuildDatabaseRestoreTakesTheClusterBlockAndTheAccountLabels(t *testing.T) {
	clusterDump := &v1.BackupDumpSpec{
		PostgresImage: "mirror.example/postgres:17.4",
		DumpPodSpec: v1.DumpPodSpec{
			ActiveDeadlineSeconds: new(int64(3600)),
			ExtraEnv:              []corev1.EnvVar{{Name: "PGSSLMODE", Value: "require"}},
			PodLabels:             map[string]string{"team": "orders"},
		},
	}

	child := BuildDatabaseRestore(DatabaseRestoreInput{
		Restore:          sourceRestore(),
		Cluster:          targetCluster(),
		DatabaseBackup:   "nightly-1",
		ClusterDump:      clusterDump,
		AccountPodLabels: map[string]string{"azure.workload.identity/use": "true"},
	})

	assert.Equal(t, "mirror.example/postgres:17.4", child.Spec.PostgresImage)
	require.NotNil(t, child.Spec.Pod)
	assert.Equal(t, new(int64(3600)), child.Spec.Pod.ActiveDeadlineSeconds)
	assert.Equal(t, clusterDump.ExtraEnv, child.Spec.Pod.ExtraEnv)
	assert.Equal(
		t,
		map[string]string{"team": "orders", "azure.workload.identity/use": "true"},
		child.Spec.Pod.PodLabels,
	)
	assert.Equal(t, map[string]string{"team": "orders"}, clusterDump.PodLabels, "the input stays as it was")
}

// sourceRestore is the restore apps/restore-1 into the cluster orders.
func sourceRestore() *v1.LogicalRestoreRDBMS {
	return &v1.LogicalRestoreRDBMS{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "restore-1", UID: "restore-uid"},
		Spec: v1.LogicalRestoreRDBMSSpec{
			BackupRef:        v1.LogicalBackupRef{Name: "nightly-1"},
			TargetClusterRef: v1.ClusterRef{Name: "orders"},
		},
	}
}

// targetCluster is the cluster apps/orders on the DatabaseConfig orders-db,
// whose pods run under orders-sa.
func targetCluster() *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders"},
		Spec:       v1.CamundaClusterSpec{Storage: &v1.ClusterStorage{Database: "orders-db"}},
		Status:     v1.CamundaClusterStatus{ServiceAccountName: "orders-sa"},
	}
}
