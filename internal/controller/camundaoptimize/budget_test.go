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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	eventsv1 "k8s.io/api/events/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/disruptionbudgets"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundaoptimize"
)

var _ = Describe("PodDisruptionBudgets of a CamundaOptimize", func() {
	It("steps back for a budget of the user and returns when it goes", func() {
		s := newScenario("8.9.4")
		Eventually(func(g Gomega) {
			var latest v1.CamundaOptimize
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(s.optimize), &latest)).To(Succeed())
			latest.Spec.Webapp = &v1.WorkloadSpec{Replicas: new(int32(2))}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		key := client.ObjectKey{
			Namespace: s.namespace,
			Name:      components.WorkloadName(s.optimize, components.ComponentWebapp),
		}
		expectOwn := func() *policyv1.PodDisruptionBudget {
			GinkgoHelper()
			var budget policyv1.PodDisruptionBudget
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, &budget)).To(Succeed())
				g.Expect(metav1.IsControlledBy(&budget, s.optimize)).To(BeTrue())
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
				HaveField("Regarding.Name", s.optimize.Name),
				HaveField("Related.Name", "mine"),
			)))
		}, timeout, interval).Should(Succeed())

		By("creating its own again when the other one is deleted")
		Expect(k8sClient.Delete(ctx, mine)).To(Succeed())
		expectOwn()
	})
})
