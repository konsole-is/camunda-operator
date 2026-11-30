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

package backupschedule

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
)

// A schedule reads only the contract that its cluster names, to choose the
// backup kind. A broken chain behind that contract is for the backup and the
// cluster to report, so the schedule stays healthy.
func TestResolveStaysHealthyOnABrokenDatabaseChain(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))

	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders"},
		Spec: v1.CamundaClusterSpec{
			Storage:          &v1.ClusterStorage{Database: "orders-db"},
			BackupStorageRef: "orders-bucket",
		},
	}
	contract := &v1.DatabaseConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-db"},
		Spec:       v1.DatabaseConfigSpec{ServerRef: "missing-pg", DatabaseName: "camunda"},
	}
	schedule := &v1.BackupSchedule{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "nightly"},
		Spec:       v1.BackupScheduleSpec{ClusterRef: v1.ClusterRef{Name: "orders"}},
	}
	reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(cluster, contract).Build()
	r := &BackupScheduleReconciler{APIReader: reader}

	res, failure, err := r.resolve(context.Background(), schedule)

	require.NoError(t, err)
	assert.Nil(t, failure)
	require.NotNil(t, res)
	assert.Equal(t, clusterstorage.KindDatabase, res.kind)
}

// The schedule reads the contract that its cluster names, so a DatabaseConfig
// that is gone is a reference that the user corrects.
func TestResolveReportsAGoneDatabaseConfig(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))

	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders"},
		Spec: v1.CamundaClusterSpec{
			Storage:          &v1.ClusterStorage{Database: "orders-db"},
			BackupStorageRef: "orders-bucket",
		},
	}
	schedule := &v1.BackupSchedule{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "nightly"},
		Spec:       v1.BackupScheduleSpec{ClusterRef: v1.ClusterRef{Name: "orders"}},
	}
	reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(cluster).Build()
	r := &BackupScheduleReconciler{APIReader: reader}

	res, failure, err := r.resolve(context.Background(), schedule)

	require.NoError(t, err)
	assert.Nil(t, res)
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Equal(t, "DatabaseConfig apps/orders-db does not exist", failure.Message)
}
