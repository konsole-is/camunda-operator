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

package disruptionbudget

import (
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func brokers() Workload {
	selector := map[string]string{"camunda.io/cluster": "demo", "camunda.io/component": "zeebe"}

	return Workload{
		Namespace: "ns",
		Name:      "demo-zeebe",
		Labels:    map[string]string{"app.kubernetes.io/managed-by": "camunda-operator"},
		Selector:  selector,
		PodLabels: map[string]string{
			"camunda.io/cluster": "demo", "camunda.io/component": "zeebe", "team": "payments",
		},
		Runs:     true,
		Replicas: 3,
	}
}

func otherBudget(name string, selector *metav1.LabelSelector) policyv1.PodDisruptionBudget {
	return policyv1.PodDisruptionBudget{
		ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: name},
		Spec:       policyv1.PodDisruptionBudgetSpec{Selector: selector},
	}
}

func object(t *testing.T, w Workload) *policyv1.PodDisruptionBudget {
	t.Helper()

	budgets, err := Build([]Workload{w}, nil)
	require.NoError(t, err)
	applied, err := budgets.Component.Preview()
	require.NoError(t, err)
	require.Len(t, applied, 1)

	return applied[0].(*policyv1.PodDisruptionBudget)
}

func TestTheBudgetAllowsOneUnavailablePodByDefault(t *testing.T) {
	got := object(t, brokers())

	assert.Equal(t, "ns", got.Namespace)
	assert.Equal(t, "demo-zeebe", got.Name)
	assert.Equal(t, brokers().Labels, got.Labels)
	assert.Equal(
		t,
		policyv1.PodDisruptionBudgetSpec{
			MaxUnavailable:             new(intstr.FromInt32(1)),
			Selector:                   &metav1.LabelSelector{MatchLabels: brokers().Selector},
			UnhealthyPodEvictionPolicy: new(policyv1.AlwaysAllow),
		},
		got.Spec,
	)
}

func TestTheBudgetTakesMaxUnavailableOfTheSpec(t *testing.T) {
	w := brokers()
	w.Spec = &v1.PodDisruptionBudgetSpec{MaxUnavailable: new(int32(2))}

	assert.Equal(t, intstr.FromInt32(2), *object(t, w).Spec.MaxUnavailable)
}

// omits reports whether the component of w applies no budget.
func omits(t *testing.T, w Workload, others []policyv1.PodDisruptionBudget) bool {
	t.Helper()

	budgets, err := Build([]Workload{w}, others)
	require.NoError(t, err)
	applied, err := budgets.Component.Preview()
	require.NoError(t, err)

	return len(applied) == 0
}

func TestOnlyAWorkloadThatCanSparePodsHasABudget(t *testing.T) {
	cases := map[string]struct {
		change func(*Workload)
		omits  bool
	}{
		"three replicas": {change: func(*Workload) {}},
		"two replicas":   {change: func(w *Workload) { w.Replicas = 2 }},
		"one replica":    {change: func(w *Workload) { w.Replicas = 1 }, omits: true},
		"zero replicas":  {change: func(w *Workload) { w.Replicas = 0 }, omits: true},
		"does not run":   {change: func(w *Workload) { w.Runs = false }, omits: true},
		"empty spec":     {change: func(w *Workload) { w.Spec = &v1.PodDisruptionBudgetSpec{} }},
		"enabled":        {change: func(w *Workload) { w.Spec = &v1.PodDisruptionBudgetSpec{Enabled: new(true)} }},
		"turned off": {
			change: func(w *Workload) { w.Spec = &v1.PodDisruptionBudgetSpec{Enabled: new(false)} },
			omits:  true,
		},
		"off with a value": {change: func(w *Workload) {
			w.Spec = &v1.PodDisruptionBudgetSpec{Enabled: new(false), MaxUnavailable: new(int32(2))}
		}, omits: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			w := brokers()
			tc.change(&w)

			assert.Equal(t, tc.omits, omits(t, w, nil))
		})
	}
}

func TestTheBudgetYieldsToAnotherBudget(t *testing.T) {
	exists := []metav1.LabelSelectorRequirement{{Key: "team", Operator: metav1.LabelSelectorOpExists}}
	invalid := []metav1.LabelSelectorRequirement{{Key: "team", Operator: "Unknown"}}

	cases := map[string]struct {
		other policyv1.PodDisruptionBudget
		want  *Yield
	}{
		"it selects the discovery labels": {
			other: otherBudget("mine", &metav1.LabelSelector{MatchLabels: brokers().Selector}),
			want:  &Yield{Workload: "demo-zeebe", Budget: "mine", SelectsPods: true},
		},
		"it selects a pod label of the user": {
			other: otherBudget("mine", &metav1.LabelSelector{MatchLabels: map[string]string{"team": "payments"}}),
			want:  &Yield{Workload: "demo-zeebe", Budget: "mine", SelectsPods: true},
		},
		"it selects by an expression": {
			other: otherBudget("mine", &metav1.LabelSelector{MatchExpressions: exists}),
			want:  &Yield{Workload: "demo-zeebe", Budget: "mine", SelectsPods: true},
		},
		"it selects every pod of the namespace": {
			other: otherBudget("mine", &metav1.LabelSelector{}),
			want:  &Yield{Workload: "demo-zeebe", Budget: "mine", SelectsPods: true},
		},
		"it has the name of the workload": {
			other: otherBudget("demo-zeebe", &metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}}),
			want:  &Yield{Workload: "demo-zeebe", Budget: "demo-zeebe"},
		},
		"it selects other pods": {
			other: otherBudget("mine", &metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}}),
		},
		"it has no selector": {
			other: otherBudget("mine", nil),
		},
		"it has a selector that Kubernetes cannot read": {
			other: otherBudget("mine", &metav1.LabelSelector{MatchExpressions: invalid}),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			others := []policyv1.PodDisruptionBudget{tc.other}
			budgets, err := Build([]Workload{brokers()}, others)
			require.NoError(t, err)

			var want []Yield
			if tc.want != nil {
				want = []Yield{*tc.want}
			}
			assert.Equal(t, want, budgets.Yields)
			assert.Equal(t, tc.want != nil, omits(t, brokers(), others))
		})
	}
}

func TestABudgetOfAnotherNamespaceDoesNotCount(t *testing.T) {
	other := otherBudget("demo-zeebe", &metav1.LabelSelector{})
	other.Namespace = "elsewhere"

	assert.Nil(t, yieldFor(brokers(), []policyv1.PodDisruptionBudget{other}))
}

func TestAWorkloadWithoutABudgetYieldsToNone(t *testing.T) {
	w := brokers()
	w.Replicas = 1

	assert.Nil(t, yieldFor(w, []policyv1.PodDisruptionBudget{otherBudget("mine", &metav1.LabelSelector{})}))
}

// ocf deletes an object that names the owner in any owner reference. A user can
// put such a reference on their own budget, so that the budget goes with the
// cluster.
func TestABudgetOfTheUserThatNamesTheOwnerStays(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	for name, replicas := range map[string]int32{"in place of its own": 3, "without one of its own": 1} {
		t.Run(name, func(t *testing.T) {
			owner := &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: "demo", UID: "uid"}}
			mine := otherBudget("demo-zeebe", &metav1.LabelSelector{MatchLabels: brokers().Selector})
			mine.OwnerReferences = []metav1.OwnerReference{{
				APIVersion: v1.SchemeGroupVersion.String(), Kind: "CamundaCluster", Name: owner.Name, UID: owner.UID,
			}}
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(&mine).Build()
			w := brokers()
			w.Replicas = replicas

			budgets, err := Build([]Workload{w}, []policyv1.PodDisruptionBudget{mine})
			require.NoError(t, err)
			require.NoError(t, budgets.Component.Reconcile(t.Context(), component.ReconcileContext{
				Client: c, APIReader: c, Scheme: scheme, EventRecorder: events.NewFakeRecorder(1), Owner: owner,
			}))

			assert.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(&mine), &policyv1.PodDisruptionBudget{}))
		})
	}
}
