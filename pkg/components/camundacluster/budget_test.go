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

package camundacluster

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
)

// builtBudgets returns the budget that each process of in applies, by
// component, and the budget that each process yields to.
func builtBudgets(t *testing.T, in Input) (
	map[string]*policyv1.PodDisruptionBudget,
	map[string]*disruptionbudget.Yield,
) {
	t.Helper()

	comps, err := Build(in)
	require.NoError(t, err)
	budgets := map[string]*policyv1.PodDisruptionBudget{}
	yields := map[string]*disruptionbudget.Yield{}
	for _, pc := range comps {
		if pc.BudgetYield != nil {
			yields[pc.Process.Component] = pc.BudgetYield
		}
		if !pc.Process.Enabled {
			continue
		}
		for _, obj := range previewObjects(t, pc.Component) {
			if budget, ok := obj.(*policyv1.PodDisruptionBudget); ok {
				budgets[pc.Process.Component] = budget
			}
		}
	}

	return budgets, yields
}

func TestEachProcessWithTwoReplicasHasABudgetForItsPods(t *testing.T) {
	in := fixtureDefault(t)

	budgets, _ := builtBudgets(t, in)

	comps, err := Build(in)
	require.NoError(t, err)
	for _, pc := range comps {
		budget := budgets[pc.Process.Component]
		if !pc.Process.Enabled || pc.Process.Replicas < 2 {
			assert.Nil(t, budget, pc.Process.Component)
			continue
		}
		require.NotNil(t, budget, pc.Process.Component)
		selector, err := metav1.LabelSelectorAsSelector(budget.Spec.Selector)
		require.NoError(t, err)
		template := previewedPodTemplate(t, previewObjects(t, pc.Component))
		assert.True(t, selector.Matches(labels.Set(template.Labels)), pc.Process.Component)
	}
	assert.Contains(t, budgets, ComponentZeebe)
	assert.Contains(t, budgets, ComponentConnectors)
}

func TestASuspendedClusterKeepsItsBudgets(t *testing.T) {
	in := fixtureDefault(t)
	in.Effective.Suspend = true

	budgets, _ := builtBudgets(t, in)

	assert.Contains(t, budgets, ComponentZeebe)
}

func TestAProcessTakesTheBudgetSettingsOfItsBlock(t *testing.T) {
	in := fixtureDefault(t)
	in.Effective.Zeebe.PodDisruptionBudget = &v1.PodDisruptionBudgetSpec{MaxUnavailable: new(int32(2))}
	in.Effective.Connectors.PodDisruptionBudget = &v1.PodDisruptionBudgetSpec{Enabled: new(false)}

	budgets, _ := builtBudgets(t, in)

	require.Contains(t, budgets, ComponentZeebe)
	assert.Equal(t, int32(2), budgets[ComponentZeebe].Spec.MaxUnavailable.IntVal)
	assert.NotContains(t, budgets, ComponentConnectors)
}

// The pods carry labels that the operator adds and labels of the user, on the
// cluster and on the process. A budget of the user can select any of them.
func TestABudgetOfTheUserTakesThePlaceOfTheOneOfTheProcess(t *testing.T) {
	in := fixtureDefault(t)
	in.Effective.Zeebe.PodLabels = map[string]string{"tier": "broker"}

	for name, selector := range map[string]map[string]string{
		"a label of the operator": {"camunda.io/component": ComponentZeebe},
		"a label of the process":  {"tier": "broker"},
		"two layers of labels":    {"team": "platform", "tier": "broker"},
	} {
		t.Run(name, func(t *testing.T) {
			in := in
			in.OtherBudgets = []policyv1.PodDisruptionBudget{{
				ObjectMeta: metav1.ObjectMeta{Name: "mine", Namespace: in.Cluster.Namespace},
				Spec: policyv1.PodDisruptionBudgetSpec{
					Selector: &metav1.LabelSelector{MatchLabels: selector},
				},
			}}

			budgets, yields := builtBudgets(t, in)

			assert.NotContains(t, budgets, ComponentZeebe)
			assert.Contains(t, budgets, ComponentConnectors)
			assert.Equal(
				t,
				map[string]*disruptionbudget.Yield{
					ComponentZeebe: {
						Workload:    WorkloadName(in.Cluster, ComponentZeebe),
						Budget:      "mine",
						SelectsPods: true,
					},
				},
				yields,
			)
		})
	}
}
