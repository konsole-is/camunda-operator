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
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// A failed backup is not looked at again, so a waiting child that the
// backup could not delete must keep the backup running for another try.
func TestTrackChildKeepsTheBackupRunningWhileItCannotDeleteAWaitingChild(t *testing.T) {
	backup, child := pastGraceBackup(), waitingChild()
	refused := errors.New("the API server refused the delete")
	c := fake.NewClientBuilder().WithScheme(testScheme(t)).WithObjects(child).WithInterceptorFuncs(interceptor.Funcs{
		Delete: func(context.Context, client.WithWatch, client.Object, ...client.DeleteOption) error {
			return refused
		},
	}).Build()
	r := &LogicalBackupRDBMSReconciler{Client: c, APIReader: c, opts: Options{MidRunGrace: time.Minute}}

	_, err := r.trackChild(context.Background(), backup, child)

	require.ErrorIs(t, err, refused)
	assert.False(t, backup.Terminal(), "the backup fails only after its waiting child is gone")
}

func TestTrackChildDeletesAWaitingChildBeforeTheBackupFails(t *testing.T) {
	backup, child := pastGraceBackup(), waitingChild()
	c := fake.NewClientBuilder().WithScheme(testScheme(t)).WithObjects(child).Build()
	r := &LogicalBackupRDBMSReconciler{
		Client: c, APIReader: c, EventRecorder: events.NewFakeRecorder(10), opts: Options{MidRunGrace: time.Minute},
	}

	_, err := r.trackChild(context.Background(), backup, child)

	require.NoError(t, err)
	assert.Equal(t, v1.LogicalBackupFailed, backup.Status.Phase)
	assert.Error(t, c.Get(context.Background(), client.ObjectKeyFromObject(child), &v1.DatabaseBackup{}))
}

// pastGraceBackup is a backup in the step Dumping whose failure clock ran out.
func pastGraceBackup() *v1.LogicalBackupRDBMS {
	stale := metav1.NewTime(time.Now().Add(-time.Hour))

	return &v1.LogicalBackupRDBMS{
		ObjectMeta: metav1.ObjectMeta{Namespace: "camunda", Name: "nightly", UID: "backup-uid"},
		Status: v1.LogicalBackupRDBMSStatus{
			Phase: v1.LogicalBackupRunning, Step: v1.StepDumping, FirstFailedAt: &stale,
		},
	}
}

// waitingChild is the DatabaseBackup of pastGraceBackup, Pending with reason
// MissingSecret.
func waitingChild() *v1.DatabaseBackup {
	child := &v1.DatabaseBackup{
		ObjectMeta: metav1.ObjectMeta{Namespace: "camunda", Name: "nightly", UID: "child-uid"},
		Status:     v1.DatabaseBackupStatus{Phase: v1.DatabaseBackupPending},
	}
	meta.SetStatusCondition(&child.Status.Conditions, metav1.Condition{
		Type: v1.ConditionReady, Status: metav1.ConditionFalse, Reason: v1.ReasonMissingSecret, Message: "no user",
	})

	return child
}
