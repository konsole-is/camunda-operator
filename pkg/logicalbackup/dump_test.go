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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
)

func TestHeldDump(t *testing.T) {
	backup := &v1.LogicalBackupRDBMS{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "nightly", UID: "backup-uid"},
		Status:     v1.LogicalBackupRDBMSStatus{DatabaseBackup: "nightly"},
	}
	owned := func(phase v1.DatabaseBackupPhase) *v1.DatabaseBackup {
		return &v1.DatabaseBackup{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: "apps", Name: "nightly", UID: "dump-uid",
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: v1.GroupVersion.String(), Kind: "LogicalBackupRDBMS",
					Name: "nightly", UID: "backup-uid", Controller: new(true),
				}},
			},
			Status: v1.DatabaseBackupStatus{Phase: phase},
		}
	}
	deleting := owned(v1.DatabaseBackupCompleted)
	deleting.DeletionTimestamp = new(metav1.Now())
	deleting.Finalizers = []string{"test.camunda.io/hold"}
	foreign := owned(v1.DatabaseBackupCompleted)
	foreign.OwnerReferences = nil

	tests := []struct {
		name   string
		source *v1.LogicalBackupRDBMS
		dump   *v1.DatabaseBackup
		lost   string
	}{
		{
			name: "a Completed DatabaseBackup that the backup controls holds the dump",
			dump: owned(v1.DatabaseBackupCompleted),
		},
		{
			name:   "a backup that names no DatabaseBackup holds no dump",
			source: &v1.LogicalBackupRDBMS{ObjectMeta: backup.ObjectMeta},
			lost:   "names no DatabaseBackup",
		},
		{name: "a missing DatabaseBackup holds no dump", lost: "is gone"},
		{name: "a DatabaseBackup that the backup does not control holds no dump", dump: foreign, lost: "is gone"},
		{name: "a DatabaseBackup in deletion holds no dump", dump: deleting, lost: "in deletion"},
		{name: "a running DatabaseBackup holds no dump yet", dump: owned(v1.DatabaseBackupRunning), lost: `"Running"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			require.NoError(t, v1.AddToScheme(scheme))
			objects := []client.Object{}
			if tt.dump != nil {
				objects = append(objects, tt.dump)
			}
			reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
			source := backup
			if tt.source != nil {
				source = tt.source
			}

			dump, lost, err := logicalbackup.HeldDump(context.Background(), reader, source)

			require.NoError(t, err)
			if tt.lost == "" {
				assert.Empty(t, lost)
				require.NotNil(t, dump)
				assert.Equal(t, "dump-uid", string(dump.UID))

				return
			}
			assert.Nil(t, dump)
			assert.Contains(t, lost, tt.lost)
		})
	}
}
