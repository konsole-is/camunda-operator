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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
)

// The dump resolves the whole database chain before it checks what the chain
// holds, so a chain that ends at a missing server reports that reference
// first, also when the database names no backup user.
func TestResolveDumpReportsAMissingServerBeforeAMissingBackupUser(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))

	contract := &v1.SecondaryStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-storage"},
		Spec: v1.SecondaryStorageConfigSpec{
			Type:  v1.SecondaryStorageTypeRDBMS,
			RDBMS: &v1.RDBMSStorage{DatabaseConfigRef: "orders-db"},
		},
	}
	database := &v1.DatabaseConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-db"},
		Spec: v1.DatabaseConfigSpec{
			ServerRef:    "orders-pg",
			DatabaseName: "camunda",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name: "orders-db-user", UsernameKey: "username", PasswordKey: "password",
			},
		},
	}
	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders"},
		Spec:       v1.CamundaClusterSpec{StorageRef: "orders-storage"},
	}
	reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(contract, database).Build()
	r := &LogicalBackupRDBMSReconciler{APIReader: reader}
	ref, unresolved, err := clusterstorage.Lookup(context.Background(), reader, cluster)
	require.NoError(t, err)
	require.Nil(t, unresolved)
	precheck := &logicalbackup.PreCheckResult{Cluster: cluster, Storage: ref}

	res, failure, err := r.resolveDump(context.Background(), &v1.LogicalBackupRDBMS{}, precheck)

	require.NoError(t, err)
	assert.Nil(t, res)
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Contains(t, failure.Message, "DatabaseServerConfig apps/orders-pg")
}
