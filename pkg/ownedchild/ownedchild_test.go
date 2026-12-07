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

package ownedchild_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
)

const (
	namespace = "camunda"
	uidLabel  = "camunda.io/database-restore-uid"
)

func parent() *v1.LogicalRestoreRDBMS {
	return &v1.LogicalRestoreRDBMS{
		ObjectMeta: metav1.ObjectMeta{Name: "restore", Namespace: namespace, UID: "uid-parent"},
	}
}

// child returns the DatabaseRestore of the name of the parent in phase. owned
// makes the parent its controller.
func child(phase v1.DatabaseRestorePhase, owned bool) *v1.DatabaseRestore {
	c := &v1.DatabaseRestore{
		ObjectMeta: metav1.ObjectMeta{Name: "restore", Namespace: namespace, UID: "uid-child"},
		Status:     v1.DatabaseRestoreStatus{Phase: phase},
	}
	if owned {
		p := parent()
		c.OwnerReferences = []metav1.OwnerReference{{
			APIVersion: v1.GroupVersion.String(), Kind: "LogicalRestoreRDBMS", Name: p.Name, UID: p.UID,
			Controller: new(true),
		}}
	}

	return c
}

func newClient(t *testing.T, objects ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objects...).
		WithStatusSubresource(&batchv1.Job{}).
		Build()
}

func exists(t *testing.T, c client.Client) bool {
	t.Helper()
	err := c.Get(t.Context(), client.ObjectKeyFromObject(parent()), &v1.DatabaseRestore{})
	if apierrors.IsNotFound(err) {
		return false
	}
	require.NoError(t, err)

	return true
}

func TestReadReportsWhetherTheParentControlsTheChild(t *testing.T) {
	missing, controlled, err := ownedchild.Read[v1.DatabaseRestore](t.Context(), newClient(t), parent())
	require.NoError(t, err)
	assert.Nil(t, missing)
	assert.False(t, controlled)

	foreign, controlled, err := ownedchild.Read[v1.DatabaseRestore](
		t.Context(), newClient(t, child(v1.DatabaseRestoreRestoring, false)), parent(),
	)
	require.NoError(t, err)
	require.NotNil(t, foreign)
	assert.False(t, controlled)

	owned, controlled, err := ownedchild.Read[v1.DatabaseRestore](
		t.Context(), newClient(t, child(v1.DatabaseRestoreRestoring, true)), parent(),
	)
	require.NoError(t, err)
	require.NotNil(t, owned)
	assert.True(t, controlled)
}

func TestDeleteLeavesAForeignChild(t *testing.T) {
	c := newClient(t, child(v1.DatabaseRestoreRestoring, false))

	gone, waiting, err := ownedchild.Delete[v1.DatabaseRestore](t.Context(), c, c, parent())
	require.NoError(t, err)
	assert.True(t, gone, "a foreign child counts as gone")
	assert.False(t, waiting)
	assert.True(t, exists(t, c))
}

func TestDeleteDeletesTheOwnedChild(t *testing.T) {
	c := newClient(t, child(v1.DatabaseRestoreRestoring, true))

	gone, _, err := ownedchild.Delete[v1.DatabaseRestore](t.Context(), c, c, parent())
	require.NoError(t, err)
	assert.False(t, gone, "the child counts until a later look finds it gone")
	assert.False(t, exists(t, c))

	gone, _, err = ownedchild.Delete[v1.DatabaseRestore](t.Context(), c, c, parent())
	require.NoError(t, err)
	assert.True(t, gone)
}

func TestSettledDeletesAChildThatHasNotEnded(t *testing.T) {
	c := newClient(t, child(v1.DatabaseRestoreRestoring, true))

	settled, err := ownedchild.Settled[v1.DatabaseRestore](t.Context(), c, c, parent(), uidLabel)
	require.NoError(t, err)
	assert.False(t, settled)
	assert.False(t, exists(t, c))
}

func TestSettledWaitsForTheJobOfAnEndedChild(t *testing.T) {
	job := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{
		Name: "restore-pg-restore", Namespace: namespace, Labels: map[string]string{uidLabel: "uid-child"},
	}}
	c := newClient(t, child(v1.DatabaseRestoreFailed, true), job)

	settled, err := ownedchild.Settled[v1.DatabaseRestore](t.Context(), c, c, parent(), uidLabel)
	require.NoError(t, err)
	assert.False(t, settled, "an unfinished Job can start a pod")
	assert.True(t, exists(t, c), "an ended child stays")

	job.Status.Conditions = []batchv1.JobCondition{{Type: batchv1.JobFailed, Status: corev1.ConditionTrue}}
	require.NoError(t, c.Status().Update(t.Context(), job))

	settled, err = ownedchild.Settled[v1.DatabaseRestore](t.Context(), c, c, parent(), uidLabel)
	require.NoError(t, err)
	assert.True(t, settled)
}

func TestSettledIgnoresAForeignChild(t *testing.T) {
	c := newClient(t, child(v1.DatabaseRestoreRestoring, false))

	settled, err := ownedchild.Settled[v1.DatabaseRestore](t.Context(), c, c, parent(), uidLabel)
	require.NoError(t, err)
	assert.True(t, settled)
	assert.True(t, exists(t, c))
}
