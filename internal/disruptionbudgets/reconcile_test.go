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

package disruptionbudgets

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/sourcehawk/operator-component-framework/pkg/component"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
)

// reconcile reconciles the budgets of three workloads for owner. The API
// server holds existing, and refuses the create of a budget called refused.
func reconcile(
	t *testing.T,
	owner *v1.CamundaCluster,
	replicas int32,
	refused string,
	existing ...client.Object,
) (client.Client, error) {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	// ocf reads the scope of both kinds before it sets an owner reference.
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(policyv1.SchemeGroupVersion.WithKind("PodDisruptionBudget"), meta.RESTScopeNamespace)
	mapper.Add(v1.SchemeGroupVersion.WithKind("CamundaCluster"), meta.RESTScopeNamespace)
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithRESTMapper(mapper).
		WithObjects(existing...).
		WithInterceptorFuncs(interceptor.Funcs{
			Create: func(
				ctx context.Context,
				c client.WithWatch,
				obj client.Object,
				opts ...client.CreateOption,
			) error {
				if obj.GetName() == refused {
					return errors.New("the policy refused " + refused)
				}

				return c.Create(ctx, obj, opts...)
			},
		}).
		Build()

	var workloads []disruptionbudget.Workload
	for _, name := range []string{"demo-zeebe", "demo-gateway", "demo-connectors"} {
		workloads = append(workloads, disruptionbudget.Workload{
			Namespace: "ns",
			Name:      name,
			Selector:  map[string]string{"app": name},
			PodLabels: map[string]string{"app": name},
			Runs:      true,
			Replicas:  replicas,
		})
	}
	budgets, err := disruptionbudget.Build(workloads, nil)
	require.NoError(t, err)

	return c, Reconcile(
		t.Context(),
		component.ReconcileContext{
			Client:        c,
			APIReader:     c,
			Scheme:        scheme,
			EventRecorder: events.NewFakeRecorder(10),
			Owner:         owner,
		},
		budgets,
	)
}

func budgetNames(t *testing.T, c client.Client) []string {
	t.Helper()

	var budgets policyv1.PodDisruptionBudgetList
	require.NoError(t, c.List(t.Context(), &budgets))
	names := make([]string, 0, len(budgets.Items))
	for _, budget := range budgets.Items {
		names = append(names, budget.Name)
	}

	return names
}

func TestReconcileReportsTheBudgetsInOneCondition(t *testing.T) {
	owner := cluster("uid")

	c, err := reconcile(t, owner, 2, "")

	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"demo-zeebe", "demo-gateway", "demo-connectors"}, budgetNames(t, c))
	require.Len(t, owner.Status.Conditions, 1)
	assert.True(t, meta.IsStatusConditionTrue(owner.Status.Conditions, v1.ConditionDisruptionBudgetsReady))
}

func TestARefusedBudgetDoesNotStopTheOthers(t *testing.T) {
	for _, refused := range []string{"demo-zeebe", "demo-gateway", "demo-connectors"} {
		t.Run(refused, func(t *testing.T) {
			owner := cluster("uid")
			failedAt := metav1.NewTime(time.Now().Add(-time.Hour).Truncate(time.Second))
			owner.Status.Conditions = []metav1.Condition{{
				Type:               v1.ConditionDisruptionBudgetsReady,
				Status:             metav1.ConditionFalse,
				Reason:             string(component.Error),
				LastTransitionTime: failedAt,
			}}

			c, err := reconcile(t, owner, 2, refused)

			require.ErrorContains(t, err, "the policy refused "+refused)
			names := budgetNames(t, c)
			assert.Len(t, names, 2)
			assert.NotContains(t, names, refused)
			failed := meta.FindStatusCondition(owner.Status.Conditions, v1.ConditionDisruptionBudgetsReady)
			require.NotNil(t, failed)
			assert.Equal(t, metav1.ConditionFalse, failed.Status)
			assert.Equal(t, string(component.Error), failed.Reason)
			assert.Contains(t, failed.Message, refused)
			assert.Equal(t, failedAt, failed.LastTransitionTime, "it failed before too")
		})
	}
}

// A user can name the cluster in an owner reference of their own budget, so
// that the budget goes with the cluster. ocf deletes an object with any
// reference to the owner.
func TestReconcileLeavesABudgetThatOnlyNamesTheOwner(t *testing.T) {
	owner := cluster("uid")
	reference := metav1.OwnerReference{
		APIVersion: v1.SchemeGroupVersion.String(), Kind: "CamundaCluster", Name: owner.Name, UID: owner.UID,
	}
	mine := &policyv1.PodDisruptionBudget{ObjectMeta: metav1.ObjectMeta{
		Namespace: "ns", Name: "demo-zeebe", OwnerReferences: []metav1.OwnerReference{reference},
	}}
	reference.Controller = new(true)
	own := &policyv1.PodDisruptionBudget{ObjectMeta: metav1.ObjectMeta{
		Namespace: "ns", Name: "demo-gateway", OwnerReferences: []metav1.OwnerReference{reference},
	}}

	t.Run("without a budget of its own", func(t *testing.T) {
		c, err := reconcile(t, owner, 1, "", mine.DeepCopy(), own.DeepCopy())

		require.NoError(t, err)
		assert.Equal(t, []string{"demo-zeebe"}, budgetNames(t, c), "only its own goes")
	})

	t.Run("with a budget of its own", func(t *testing.T) {
		c, err := reconcile(t, owner, 2, "", mine.DeepCopy(), own.DeepCopy())

		require.ErrorContains(t, err, "the operator did not create this PodDisruptionBudget")
		var kept policyv1.PodDisruptionBudget
		require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(mine), &kept))
		assert.Equal(t, mine.OwnerReferences, kept.OwnerReferences)
		assert.Equal(t, mine.Spec, kept.Spec)
	})
}
