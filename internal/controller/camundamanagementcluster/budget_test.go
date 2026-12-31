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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	eventsv1 "k8s.io/api/events/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/sourcehawk/operator-component-framework/pkg/component"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/disruptionbudgets"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
)

var _ = Describe("PodDisruptionBudgets of a CamundaManagementCluster", func() {
	It("steps back for a budget of the user and returns when it goes", func() {
		s := newScenario(func(f *fixture) { f.mc.Spec.Identity.Replicas = new(int32(2)) })
		key := client.ObjectKey{Namespace: s.namespace, Name: components.IdentityName(s.mc)}
		expectOwn := func() *policyv1.PodDisruptionBudget {
			GinkgoHelper()
			var budget policyv1.PodDisruptionBudget
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, &budget)).To(Succeed())
				g.Expect(metav1.IsControlledBy(&budget, s.mc)).To(BeTrue())
			}, timeout, interval).Should(Succeed())
			return &budget
		}
		own := expectOwn()

		By("deleting its own budget once another one selects the same pods")
		mine := &policyv1.PodDisruptionBudget{
			ObjectMeta: metav1.ObjectMeta{Namespace: s.namespace, Name: "mine"},
			Spec: policyv1.PodDisruptionBudgetSpec{
				MaxUnavailable: new(intstr.FromInt32(1)),
				Selector:       own.Spec.Selector,
			},
		}
		Expect(k8sClient.Create(ctx, mine)).To(Succeed())
		Eventually(func() bool {
			return apierrors.IsNotFound(k8sClient.Get(ctx, key, &policyv1.PodDisruptionBudget{}))
		}, timeout, interval).Should(BeTrue())

		By("naming the other budget in an event")
		Eventually(func(g Gomega) {
			var events eventsv1.EventList
			g.Expect(k8sClient.List(ctx, &events, client.InNamespace(s.namespace))).To(Succeed())
			g.Expect(events.Items).To(ContainElement(And(
				HaveField("Reason", disruptionbudgets.EventReasonSkipped),
				HaveField("Regarding.Name", s.mc.Name),
				HaveField("Related.Name", "mine"),
			)))
		}, timeout, interval).Should(Succeed())

		By("creating its own again when the other one is deleted")
		Expect(k8sClient.Delete(ctx, mine)).To(Succeed())
		expectOwn()
	})

	// A plane that never ran yet waits for each prerequisite: Management
	// Identity starts after the Keycloak.
	It("starts the plane when the API server refuses the budgets", func() {
		s := newScenario(withManagedKeycloak, func(f *fixture) {
			f.mc.Spec.IdentityProvider.Keycloak.Replicas = new(int32(2))
			refuseBudgets(f.mc.Namespace, "false")
		})

		identity := client.ObjectKey{Namespace: s.namespace, Name: components.IdentityName(s.mc)}
		Eventually(func(g Gomega) {
			stampKeycloakReady(g, keycloakKey(s))
			stampDeploymentReady(g, identity)

			for _, workload := range []string{v1.ConditionKeycloakReady, v1.ConditionIdentityReady} {
				g.Expect(conditionOf(g, s.mc, workload).Status).To(Equal(metav1.ConditionTrue), workload)
			}
			g.Expect(readManagementCluster(g, s.mc).Status.Versions).To(Equal(&v1.ManagementVersions{
				Identity: s.mc.Spec.Identity.Version,
				Keycloak: s.mc.Spec.IdentityProvider.Keycloak.Version,
			}))
		}, timeout, interval).Should(Succeed())

		By("naming the refused budget in the status")
		for _, reported := range []string{v1.ConditionDisruptionBudgetsReady, v1.ConditionReady} {
			condition := conditionOf(Default, s.mc, reported)
			Expect(condition.Status).To(Equal(metav1.ConditionFalse), reported)
			Expect(condition.Reason).To(Equal(string(component.Error)), reported)
			Expect(condition.Message).To(ContainSubstring(components.KeycloakName(s.mc)), reported)
		}
	})

	It("creates the other budgets when the API server refuses one", func() {
		s := newScenario(withManagedKeycloak, func(f *fixture) {
			f.mc.Spec.IdentityProvider.Keycloak.Replicas = new(int32(2))
			f.mc.Spec.Identity.Replicas = new(int32(2))
			// A policy can also ask each budget for a selector, so a create
			// that leaves the fields to a later apply fails.
			refuseBudgets(
				f.mc.Namespace,
				"has(object.spec.selector) && object.metadata.name != '"+components.KeycloakName(f.mc)+"'",
			)
		})

		identity := client.ObjectKey{Namespace: s.namespace, Name: components.IdentityName(s.mc)}
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, identity, &policyv1.PodDisruptionBudget{})).To(Succeed())

			condition := conditionOf(g, s.mc, v1.ConditionDisruptionBudgetsReady)
			g.Expect(condition.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(condition.Message).To(ContainSubstring(components.KeycloakName(s.mc)))
		}, timeout, interval).Should(Succeed())
	})
})

// refuseBudgets makes the API server refuse each create and update of a
// PodDisruptionBudget in namespace for which the CEL expression allowed is
// false, and waits until it does. The expression must refuse a budget called
// probe that has no spec. The policy goes away with the spec.
func refuseBudgets(namespace, allowed string) {
	GinkgoHelper()

	refuseWrites(
		"refuse-budgets-"+namespace,
		admissionregistrationv1.Rule{
			APIGroups:   []string{"policy"},
			APIVersions: []string{"v1"},
			Resources:   []string{"poddisruptionbudgets"},
		},
		"object.metadata.namespace != '"+namespace+"' || ("+allowed+")",
		&policyv1.PodDisruptionBudget{ObjectMeta: metav1.ObjectMeta{Name: "probe", Namespace: namespace}},
	)
}
