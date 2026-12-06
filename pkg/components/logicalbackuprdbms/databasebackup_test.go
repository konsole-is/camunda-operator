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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

func TestBuildDatabaseBackupNamesTheDatabaseAndBucketOfTheBackup(t *testing.T) {
	backup := sourceBackup(nil)
	backup.Labels = map[string]string{labels.BackupScheduleKey: "nightly"}

	child := BuildDatabaseBackup(DatabaseBackupInput{Backup: backup, Cluster: sourceCluster()})

	assert.Equal(t, "nightly-1", child.Name)
	assert.Equal(t, "apps", child.Namespace)
	assert.Equal(t, "orders-db", child.Spec.DatabaseConfigRef)
	assert.Equal(t, "orders-bucket", child.Spec.StorageRef)
	assert.Equal(t, "orders-sa", child.Spec.ServiceAccountName)
	assert.Equal(
		t, map[string]string{
			labels.LogicalBackupRDBMSKey: "nightly-1",
			labels.ClusterKey:            "orders",
			labels.ComponentKey:          ComponentName,
			labels.ManagedByKey:          labels.ManagedBy,
		}, child.Labels, "a BackupSchedule counts only its own backups, so the schedule label stays off",
	)
}

func TestBuildDatabaseBackupTakesTheClusterBlockWithItsEnvironment(t *testing.T) {
	clusterDump := &v1.BackupDumpSpec{
		PostgresImage: "mirror.example/postgres:17.4",
		DumpPodSpec: v1.DumpPodSpec{
			ActiveDeadlineSeconds: new(int64(3600)),
			ExtraEnv:              []corev1.EnvVar{{Name: "PGSSLMODE", Value: "require"}},
			PodLabels:             map[string]string{"team": "orders"},
		},
	}

	child := BuildDatabaseBackup(DatabaseBackupInput{
		Backup:           sourceBackup(nil),
		Cluster:          sourceCluster(),
		ClusterDump:      clusterDump,
		AccountPodLabels: map[string]string{"azure.workload.identity/use": "true"},
	})

	assert.Equal(t, "mirror.example/postgres:17.4", child.Spec.PostgresImage)
	require.NotNil(t, child.Spec.Pod)
	assert.Equal(t, new(int64(3600)), child.Spec.Pod.ActiveDeadlineSeconds)
	assert.Equal(t, clusterDump.ExtraEnv, child.Spec.Pod.ExtraEnv, "the env of the cluster reaches every container")
	assert.Nil(t, child.Spec.DumpEnv)
	assert.Equal(
		t,
		map[string]string{"team": "orders", "azure.workload.identity/use": "true"},
		child.Spec.Pod.PodLabels,
	)
	assert.Equal(t, map[string]string{"team": "orders"}, clusterDump.PodLabels, "the input stays as it was")
}

func TestBuildDatabaseBackupReplacesTheClusterBlockWithTheBackupBlock(t *testing.T) {
	own := &v1.DumpPodSpec{
		PodAnnotations: map[string]string{"sidecar.istio.io/inject": "false"},
		ExtraEnv:       []corev1.EnvVar{{Name: "AWS_ENDPOINT_URL", Value: "http://elsewhere.example"}},
		ExtraEnvFrom: []corev1.EnvFromSource{{Prefix: "MY_", ConfigMapRef: &corev1.ConfigMapEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{Name: "extras"},
		}}},
	}

	child := BuildDatabaseBackup(DatabaseBackupInput{
		Backup:  sourceBackup(own),
		Cluster: sourceCluster(),
		ClusterDump: &v1.BackupDumpSpec{
			PostgresImage: "mirror.example/postgres:17.4",
			DumpPodSpec:   v1.DumpPodSpec{PodLabels: map[string]string{"team": "orders"}},
		},
	})

	assert.Equal(
		t,
		"mirror.example/postgres:17.4",
		child.Spec.PostgresImage,
		"the image stays the choice of the cluster",
	)
	require.NotNil(t, child.Spec.Pod)
	assert.Equal(t, own.PodAnnotations, child.Spec.Pod.PodAnnotations)
	assert.Empty(t, child.Spec.Pod.PodLabels, "the two blocks never merge")
	assert.Empty(t, child.Spec.Pod.ExtraEnv, "the env of a backup never reaches the upload container")
	assert.Empty(t, child.Spec.Pod.ExtraEnvFrom)
	assert.Equal(t, &v1.DumpEnvSpec{ExtraEnv: own.ExtraEnv, ExtraEnvFrom: own.ExtraEnvFrom}, child.Spec.DumpEnv)
	assert.Len(t, own.ExtraEnv, 1, "the spec of the backup stays as it was")
}

func TestBuildDatabaseBackupWithoutABlockLeavesThePodToTheDefaults(t *testing.T) {
	child := BuildDatabaseBackup(DatabaseBackupInput{Backup: sourceBackup(nil), Cluster: sourceCluster()})

	assert.Nil(t, child.Spec.Pod)
	assert.Nil(t, child.Spec.DumpEnv)
	assert.Empty(t, child.Spec.PostgresImage)
}

// sourceBackup is the started backup apps/nightly-1 of the cluster orders,
// with dump as its spec.dump.
func sourceBackup(dump *v1.DumpPodSpec) *v1.LogicalBackupRDBMS {
	return &v1.LogicalBackupRDBMS{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "nightly-1", UID: "backup-uid"},
		Spec:       v1.LogicalBackupRDBMSSpec{ClusterRef: v1.ClusterRef{Name: "orders"}, Dump: dump},
		Status:     v1.LogicalBackupRDBMSStatus{BucketRef: "orders-bucket"},
	}
}

// sourceCluster is the cluster apps/orders on the DatabaseConfig orders-db,
// whose pods run under orders-sa.
func sourceCluster() *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders"},
		Spec:       v1.CamundaClusterSpec{Storage: &v1.ClusterStorage{Database: "orders-db"}},
		Status:     v1.CamundaClusterStatus{ServiceAccountName: "orders-sa"},
	}
}
