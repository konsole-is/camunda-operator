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

package camundaoptimize

import (
	"errors"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundaoptimize"
)

// TestReconcileHarnessRenders covers the harness itself: a Reconcile passes the
// whole pre-check and renders both workloads.
func TestReconcileHarnessRenders(t *testing.T) {
	h := newReconcileHarness(t)

	require.NoError(t, h.reconcile(t))

	for _, key := range h.workloadKeys() {
		assert.Equal(t, int32(1), h.replicas(t, key), key.Name)
	}
	ready := meta.FindStatusCondition(h.latest(t).Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.Equal(t, metav1.ConditionFalse, ready.Status, "no workload reports a ready pod yet")
}

// discoveryFailingMapper fails every mapping with err.
type discoveryFailingMapper struct {
	meta.RESTMapper
	err error
}

func (m discoveryFailingMapper) RESTMapping(schema.GroupKind, ...string) (*meta.RESTMapping, error) {
	return nil, m.err
}

// A failed discovery is not an absent ServiceMonitor kind. Read as one, it
// renders the workloads without their ServiceMonitors for one reconcile.
func TestReconcileReturnsADiscoveryErrorAndRendersNothing(t *testing.T) {
	h := newReconcileHarness(t)
	discovery := errors.New("discovery failed")
	h.reconciler.restMapper = discoveryFailingMapper{err: discovery}

	assert.ErrorIs(t, h.reconcile(t), discovery)

	for _, key := range h.workloadKeys() {
		var deployment appsv1.Deployment
		err := h.client.Get(t.Context(), key, &deployment)
		assert.True(t, apierrors.IsNotFound(err), "%s: %v", key.Name, err)
	}
}

// TestReconcileReportsTheDrainOfASuspension covers a suspension that reports
// Suspending while the pods of the workloads are still up, and Suspended once
// they are gone. The event marks the transition once, however many passes the
// drain takes.
func TestReconcileReportsTheDrainOfASuspension(t *testing.T) {
	h := newReconcileHarness(t)
	h.start(t)

	h.setClusterSuspend(t, true)
	require.NoError(t, h.reconcile(t))

	for _, key := range h.workloadKeys() {
		assert.Equal(t, int32(0), h.replicas(t, key), key.Name)
	}
	h.expectWorkloads(t, string(component.Suspending))
	ready := meta.FindStatusCondition(h.latest(t).Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.Equal(t, metav1.ConditionFalse, ready.Status, "the pods are still up")
	assert.Equal(t, string(component.Suspending), ready.Reason)

	require.NoError(t, h.reconcile(t), "a second pass over the same drain")
	h.observe(t, 0)
	require.NoError(t, h.reconcile(t))

	h.expectWorkloads(t, string(component.Suspended))
	ready = meta.FindStatusCondition(h.latest(t).Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.Equal(t, metav1.ConditionTrue, ready.Status, "a suspension is the desired state")
	assert.Equal(t, string(component.Suspended), ready.Reason)
	assert.Equal(t, map[string]int{eventReasonClusterSuspended: 1}, h.suspensionEvents())
}

// TestReconcileRecordsOneResumeWhenAnApplyFails covers a resume pass on which
// one component apply fails. That pass records the resume, and the pass that
// retries the apply does not record it again.
func TestReconcileRecordsOneResumeWhenAnApplyFails(t *testing.T) {
	h := newReconcileHarness(t)
	h.start(t)
	h.setClusterSuspend(t, true)
	require.NoError(t, h.reconcile(t))
	h.observe(t, 0)
	require.NoError(t, h.reconcile(t))
	h.events()

	h.setClusterSuspend(t, false)
	webapp := h.workloadKey(components.ComponentWebapp).Name
	h.failApply = func(obj client.Object) error {
		if obj.GetName() == webapp {
			return errors.New("admission webhook denied the request")
		}

		return nil
	}
	require.Error(t, h.reconcile(t), "the rejected apply is returned, so the reconcile retries")

	h.failApply = nil
	require.NoError(t, h.reconcile(t))
	h.observe(t, 1)
	require.NoError(t, h.reconcile(t))

	for _, key := range h.workloadKeys() {
		assert.Equal(t, int32(1), h.replicas(t, key), key.Name)
	}
	assert.Equal(t, map[string]int{eventReasonClusterResumed: 1}, h.suspensionEvents())
}

// TestReconcileKeepsTheDeployedVersionAndURLWhenAnApplyFails covers a change
// of spec.version and spec.externalUrl that the API server refuses. The old
// Deployment keeps running, so the status keeps the old values until an apply
// of the change succeeds.
func TestReconcileKeepsTheDeployedVersionAndURLWhenAnApplyFails(t *testing.T) {
	h := newReconcileHarness(t)
	h.start(t)
	deployed := h.latest(t).Status
	require.Equal(t, "8.9.4", deployed.Version)

	optimize := h.latest(t)
	optimize.Spec.Version = "8.9.5"
	optimize.Spec.ExternalURL = "https://next.example.com"
	require.NoError(t, h.client.Update(t.Context(), optimize))
	webapp := h.workloadKey(components.ComponentWebapp).Name
	h.failApply = func(obj client.Object) error {
		if obj.GetName() == webapp {
			return errors.New("admission webhook denied the request")
		}

		return nil
	}
	require.Error(t, h.reconcile(t))

	refused := h.latest(t).Status
	assert.Equal(t, deployed.Version, refused.Version)
	assert.Equal(t, deployed.ExternalURL, refused.ExternalURL)

	h.failApply = nil
	require.NoError(t, h.reconcile(t))

	applied := h.latest(t).Status
	assert.Equal(t, "8.9.5", applied.Version)
	assert.Equal(t, "https://next.example.com", applied.ExternalURL)
}

// The API server can refuse a write of the webapp budget and accept the
// Deployment. The status then names what the Deployment runs, and only the
// condition of the budgets reports the failure next to Ready.
func TestReconcileFollowsTheWebappWhenOnlyItsBudgetIsRefused(t *testing.T) {
	refuse := func(obj client.Object) error {
		if _, ok := obj.(*policyv1.PodDisruptionBudget); ok {
			return errors.New("admission webhook denied the request")
		}

		return nil
	}
	tests := []struct {
		name          string
		before, after int32
		refuse        func(h *reconcileHarness)
	}{
		{"create", 1, 2, func(h *reconcileHarness) { h.failCreate = refuse }},
		{"apply", 2, 3, func(h *reconcileHarness) { h.failApply = refuse }},
		{"delete", 2, 1, func(h *reconcileHarness) { h.failDelete = refuse }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newReconcileHarness(t)
			h.start(t)
			optimize := h.latest(t)
			optimize.Spec.Webapp = &v1.WorkloadSpec{Replicas: new(tt.before)}
			require.NoError(t, h.client.Update(t.Context(), optimize))
			require.NoError(t, h.reconcile(t))

			optimize = h.latest(t)
			optimize.Spec.Version = "8.9.5"
			optimize.Spec.ExternalURL = "https://next.example.com"
			optimize.Spec.Webapp.Replicas = new(tt.after)
			require.NoError(t, h.client.Update(t.Context(), optimize))
			tt.refuse(h)
			require.ErrorContains(t, h.reconcile(t), "admission webhook denied the request")

			status := h.latest(t).Status
			assert.Equal(t, "8.9.5", status.Version)
			assert.Equal(t, "https://next.example.com", status.ExternalURL)
			for _, failed := range []string{v1.ConditionDisruptionBudgetsReady, v1.ConditionReady} {
				assert.False(t, meta.IsStatusConditionTrue(status.Conditions, failed), failed)
			}
			webapp := meta.FindStatusCondition(status.Conditions, v1.ConditionWebappReady)
			require.NotNil(t, webapp)
			assert.NotEqual(t, string(component.Error), webapp.Reason)
		})
	}
}

// TestReconcileKeepsTheWebappWhenItsServiceApplyFails covers a change whose
// webapp Service the API server refuses. The webapp Deployment goes after its
// Service, so it keeps running the old version, and so does the status.
func TestReconcileKeepsTheWebappWhenItsServiceApplyFails(t *testing.T) {
	h := newReconcileHarness(t)
	h.start(t)
	key := h.workloadKey(components.ComponentWebapp)
	var before appsv1.Deployment
	require.NoError(t, h.client.Get(t.Context(), key, &before))

	optimize := h.latest(t)
	optimize.Spec.Version = "8.9.5"
	optimize.Spec.ExternalURL = "https://next.example.com"
	require.NoError(t, h.client.Update(t.Context(), optimize))
	h.failApply = func(obj client.Object) error {
		if _, ok := obj.(*corev1.Service); ok && obj.GetName() == key.Name {
			return errors.New("admission webhook denied the request")
		}

		return nil
	}
	require.Error(t, h.reconcile(t))

	var after appsv1.Deployment
	require.NoError(t, h.client.Get(t.Context(), key, &after))
	assert.Equal(t, before.Spec.Template.Spec.Containers[0].Image, after.Spec.Template.Spec.Containers[0].Image)
	published := h.latest(t).Status
	assert.Equal(t, "8.9.4", published.Version)
	assert.Empty(t, published.ExternalURL)
}

// TestReconcilePublishesTheWebappWhenOnlyTheImporterApplyFails covers a
// change that the API server accepts for the webapp and refuses for the
// importer. The webapp serves the new URL, so the status names it.
func TestReconcilePublishesTheWebappWhenOnlyTheImporterApplyFails(t *testing.T) {
	h := newReconcileHarness(t)
	h.start(t)

	optimize := h.latest(t)
	optimize.Spec.Version = "8.9.5"
	optimize.Spec.ExternalURL = "https://next.example.com"
	require.NoError(t, h.client.Update(t.Context(), optimize))
	importer := h.workloadKey(components.ComponentImporter).Name
	h.failApply = func(obj client.Object) error {
		if obj.GetName() == importer {
			return errors.New("admission webhook denied the request")
		}

		return nil
	}
	require.Error(t, h.reconcile(t))

	published := h.latest(t).Status
	assert.Equal(t, "8.9.5", published.Version)
	assert.Equal(t, "https://next.example.com", published.ExternalURL)
}

// TestReconcileRecordsOneSuspensionWhenTheFlushConflicts covers a status
// conflict on the failure path, which loses the status write of that pass. The
// suspension is recorded once over the two passes.
func TestReconcileRecordsOneSuspensionWhenTheFlushConflicts(t *testing.T) {
	h := newReconcileHarness(t)
	h.start(t)

	require.NoError(t, h.client.Delete(t.Context(), &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
		Name: "mac-client", Namespace: h.optimize.Namespace,
	}}))
	h.setClusterSuspend(t, true)
	conflicts := 1
	h.failStatusUpdate = func(obj client.Object) error {
		if conflicts == 0 {
			return nil
		}
		conflicts--

		return apierrors.NewConflict(
			v1.GroupVersion.WithResource("camundaoptimizes").GroupResource(),
			obj.GetName(),
			errors.New("the object has been modified"),
		)
	}
	require.NoError(t, h.reconcile(t), "a conflict is not a reconcile error")
	assert.Empty(t, h.suspensionEvents(), "a pass whose status write was lost records no event")
	require.NoError(t, h.reconcile(t))

	for _, key := range h.workloadKeys() {
		assert.Equal(t, int32(0), h.replicas(t, key), key.Name)
	}
	ready := meta.FindStatusCondition(h.latest(t).Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.Equal(t, v1.ReasonMissingSecret, ready.Reason)
	assert.Equal(t, map[string]int{eventReasonClusterSuspended: 1}, h.suspensionEvents())
}
