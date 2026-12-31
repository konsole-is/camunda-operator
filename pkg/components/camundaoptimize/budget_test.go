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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
)

// builtBudgets returns the names of the budgets that the operator applies for
// in, and the budgets that take the place of one.
func builtBudgets(t *testing.T, in Input) ([]string, []disruptionbudget.Yield) {
	t.Helper()

	budgets, err := Budgets(in)
	require.NoError(t, err)
	applied, err := budgets.Preview()
	require.NoError(t, err)
	var names []string
	for _, obj := range applied {
		names = append(names, obj.GetName())
	}

	return names, budgets.Yields
}

func TestOnlyAWebappWithTwoReplicasHasABudget(t *testing.T) {
	in := fixtureMinimal(t)
	names, _ := builtBudgets(t, in)
	assert.Empty(t, names)

	in.Optimize.Spec.Webapp = &v1.WorkloadSpec{Replicas: new(int32(2))}
	in.Optimize.Spec.Importer = &v1.WorkloadSpec{PodDisruptionBudget: &v1.PodDisruptionBudgetSpec{Enabled: new(true)}}
	names, _ = builtBudgets(t, in)
	assert.Equal(t, []string{WorkloadName(in.Optimize, ComponentWebapp)}, names)

	in.Optimize.Spec.Webapp.PodDisruptionBudget = &v1.PodDisruptionBudgetSpec{Enabled: new(false)}
	names, _ = builtBudgets(t, in)
	assert.Empty(t, names)
}

func TestABudgetOfTheUserTakesThePlaceOfTheOneOfTheWebapp(t *testing.T) {
	in := fixtureRealistic(t)
	in.OtherBudgets = []policyv1.PodDisruptionBudget{{
		ObjectMeta: metav1.ObjectMeta{Name: "mine", Namespace: fixtureNamespace},
		Spec: policyv1.PodDisruptionBudgetSpec{
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"team": "platform"}},
		},
	}}

	names, yields := builtBudgets(t, in)
	assert.Empty(t, names)
	assert.Equal(
		t,
		[]disruptionbudget.Yield{{
			Workload:    WorkloadName(in.Optimize, ComponentWebapp),
			Budget:      "mine",
			SelectsPods: true,
		}},
		yields,
	)
}
