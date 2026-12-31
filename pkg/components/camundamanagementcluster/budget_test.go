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

package camundamanagementcluster

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
)

// appliedBudgets returns the budgets that the deployed components of in
// apply, by name.
func appliedBudgets(t *testing.T, in Input) (map[string]*policyv1.PodDisruptionBudget, []disruptionbudget.Yield) {
	t.Helper()

	built, err := Build(in)
	require.NoError(t, err)
	budgets := map[string]*policyv1.PodDisruptionBudget{}
	for _, comp := range built.Ready {
		objects, err := comp.Preview()
		require.NoError(t, err)
		for _, obj := range objects {
			if budget, ok := obj.(*policyv1.PodDisruptionBudget); ok {
				budgets[budget.Name] = budget
			}
		}
	}

	return budgets, built.BudgetYields
}

// scaledPlane runs every workload that a plane with Web Modeler can have, with
// two replicas each.
func scaledPlane(t *testing.T) Input {
	t.Helper()

	in := fixtureKeycloakRealistic(t, true)
	two := v1.WorkloadSpec{Replicas: new(int32(2))}
	in.Cluster.Spec.Identity.WorkloadSpec = two
	in.Cluster.Spec.Console.WorkloadSpec = two
	in.Cluster.Spec.WebModeler.Restapi = two.DeepCopy()
	in.Cluster.Spec.WebModeler.Websockets = two.DeepCopy()

	return in
}

func TestEachWorkloadWithTwoReplicasHasABudget(t *testing.T) {
	in := scaledPlane(t)

	budgets, yields := appliedBudgets(t, in)

	assert.Empty(t, yields)
	assert.Len(t, budgets, 5)
	for name, comp := range map[string]string{
		IdentityName(in.Cluster):             ComponentIdentity,
		ConsoleName(in.Cluster):              ComponentConsole,
		KeycloakName(in.Cluster):             ComponentKeycloak,
		WebModelerRestapiName(in.Cluster):    ComponentWebModelerRestapi,
		WebModelerWebsocketsName(in.Cluster): ComponentWebModelerWebsockets,
	} {
		require.Contains(t, budgets, name)
		assert.Subset(t, budgets[name].Spec.Selector.MatchLabels, discoveryLabels(in, comp), name)
	}
}

// The pods of a realm import carry every label of the server pods but another
// app. Kubernetes allows no eviction for a budget that selects the pod of a Job.
func TestTheBudgetOfTheKeycloakLeavesOutTheRealmImports(t *testing.T) {
	in := scaledPlane(t)

	budgets, _ := appliedBudgets(t, in)

	require.Contains(t, budgets, KeycloakName(in.Cluster))
	selector, err := metav1.LabelSelectorAsSelector(budgets[KeycloakName(in.Cluster)].Spec.Selector)
	require.NoError(t, err)
	server := keycloakPodLabels(in)
	assert.True(t, selector.Matches(k8slabels.Set(server)))
	server["app"] = "keycloak-realm-import"
	assert.False(t, selector.Matches(k8slabels.Set(server)))
}

func TestAPlaneWithOneReplicaOfEachWorkloadHasNoBudget(t *testing.T) {
	budgets, _ := appliedBudgets(t, fixtureConsoleMinimal(t))

	assert.Empty(t, budgets)
}

func TestTheKeycloakBlockSetsTheBudgetOfTheKeycloak(t *testing.T) {
	in := scaledPlane(t)
	keycloak := in.Cluster.Spec.IdentityProvider.Keycloak
	keycloak.Replicas = new(int32(4))
	keycloak.PodDisruptionBudget = &v1.PodDisruptionBudgetSpec{MaxUnavailable: new(int32(2))}

	budgets, _ := appliedBudgets(t, in)

	require.Contains(t, budgets, KeycloakName(in.Cluster))
	assert.Equal(t, int32(2), budgets[KeycloakName(in.Cluster)].Spec.MaxUnavailable.IntVal)

	keycloak.PodDisruptionBudget.Enabled = new(false)
	budgets, _ = appliedBudgets(t, in)
	assert.NotContains(t, budgets, KeycloakName(in.Cluster))
}

// The migration of Hub removes the workloads of Web Modeler for a time. Their
// budgets go with them.
func TestAHeldWebModelerHasNoBudget(t *testing.T) {
	in := scaledPlane(t)
	in.HubPhase = HubPhaseQuiesce

	budgets, _ := appliedBudgets(t, in)

	assert.NotContains(t, budgets, WebModelerRestapiName(in.Cluster))
	assert.NotContains(t, budgets, WebModelerWebsocketsName(in.Cluster))
}

func TestABudgetOfTheUserTakesThePlaceOfEachOneThatItOverlaps(t *testing.T) {
	in := scaledPlane(t)
	in.OtherBudgets = []policyv1.PodDisruptionBudget{{
		ObjectMeta: metav1.ObjectMeta{Name: "mine", Namespace: in.Cluster.Namespace},
		Spec:       policyv1.PodDisruptionBudgetSpec{Selector: &metav1.LabelSelector{}},
	}}

	budgets, yields := appliedBudgets(t, in)

	assert.Empty(t, budgets)
	workloads := make([]string, 0, len(yields))
	for _, yield := range yields {
		assert.Equal(t, "mine", yield.Budget)
		workloads = append(workloads, yield.Workload)
	}
	assert.ElementsMatch(
		t,
		[]string{
			IdentityName(in.Cluster),
			ConsoleName(in.Cluster),
			KeycloakName(in.Cluster),
			WebModelerRestapiName(in.Cluster),
			WebModelerWebsocketsName(in.Cluster),
		},
		workloads,
	)
}

// The pod that migrates the database of Hub has labels of its own. A user can
// protect that pod with a budget on them.
func TestABudgetOnTheHubMigrationPodTakesThePlaceOfTheOneOfTheOperator(t *testing.T) {
	in := fixtureHubRealistic(t)
	in.Cluster.Spec.Hub.Restapi.Replicas = new(int32(2))
	in.OtherBudgets = []policyv1.PodDisruptionBudget{{
		ObjectMeta: metav1.ObjectMeta{Name: "mine", Namespace: in.Cluster.Namespace},
		Spec: policyv1.PodDisruptionBudgetSpec{
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{HubMigrationLabel: "true"}},
		},
	}}
	name := HubRestapiName(in.Cluster)

	budgets, _ := appliedBudgets(t, in)
	assert.Contains(t, budgets, name, "no pod migrates")

	in.HubPhase = HubPhaseMigrate
	budgets, yields := appliedBudgets(t, in)
	assert.NotContains(t, budgets, name)
	assert.Equal(t, []disruptionbudget.Yield{{Workload: name, Budget: "mine", SelectsPods: true}}, yields)
}

// The Keycloak Operator adds labels of its own to the pods, and a user finds
// those on the pods as well.
func TestABudgetOnTheLabelsOfTheKeycloakOperatorTakesThePlaceOfTheOneOfTheKeycloak(t *testing.T) {
	in := scaledPlane(t)
	name := KeycloakName(in.Cluster)

	for key, value := range map[string]string{
		"app":                          "keycloak",
		"app.kubernetes.io/managed-by": "keycloak-operator",
		"app.kubernetes.io/instance":   name,
		"app.kubernetes.io/component":  "server",
	} {
		t.Run(key, func(t *testing.T) {
			in.OtherBudgets = []policyv1.PodDisruptionBudget{{
				ObjectMeta: metav1.ObjectMeta{Name: "mine", Namespace: in.Cluster.Namespace},
				Spec: policyv1.PodDisruptionBudgetSpec{
					Selector: &metav1.LabelSelector{MatchLabels: map[string]string{key: value}},
				},
			}}

			budgets, yields := appliedBudgets(t, in)

			assert.NotContains(t, budgets, name)
			assert.Contains(t, budgets, IdentityName(in.Cluster))
			assert.Equal(t, []disruptionbudget.Yield{{Workload: name, Budget: "mine", SelectsPods: true}}, yields)
		})
	}
}
