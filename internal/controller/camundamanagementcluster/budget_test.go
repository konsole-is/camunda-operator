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
	"context"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	eventsv1 "k8s.io/api/events/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/sourcehawk/operator-component-framework/pkg/component"

	"github.com/konsole-is/camunda-operator/internal/disruptionbudgets"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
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

	It("counts the workload as applied when only its budget is refused", func() {
		mc := newManagementCluster("default", "database")
		mc.UID = "applier"
		budget, err := disruptionbudget.Build(disruptionbudget.Workload{
			Namespace: mc.Namespace,
			Name:      "refused",
			Runs:      true,
			Replicas:  2,
		}, nil)
		Expect(err).NotTo(HaveOccurred())
		comp, err := component.NewComponentBuilder().
			WithName("refused").
			WithConditionType("RefusedReady").
			WithResource(budget.Resource, budget.Options...).
			Build()
		Expect(err).NotTo(HaveOccurred())

		rec := component.ReconcileContext{
			Client: disruptionbudgets.NewApplyClient(&hookedClient{
				Client: k8sClient,
				beforeWrite: func() error {
					return errors.New("admission webhook denied the request")
				},
			}),
			Scheme:    k8sClient.Scheme(),
			APIReader: k8sClient,
			Owner:     mc,
		}
		failed, err := reconcileComponents(ctx, rec, []*component.Component{comp})
		Expect(err).To(MatchError(ContainSubstring("admission webhook denied the request")))
		Expect(failed).To(BeEmpty())
	})
})

// hookedClient calls beforeWrite before each create and each patch. An error of
// it takes the place of the write.
type hookedClient struct {
	client.Client
	beforeWrite func() error
}

func (c *hookedClient) Create(ctx context.Context, obj client.Object, opts ...client.CreateOption) error {
	if err := c.beforeWrite(); err != nil {
		return err
	}

	return c.Client.Create(ctx, obj, opts...)
}

func (c *hookedClient) Patch(
	ctx context.Context,
	obj client.Object,
	patch client.Patch,
	opts ...client.PatchOption,
) error {
	if err := c.beforeWrite(); err != nil {
		return err
	}

	return c.Client.Patch(ctx, obj, patch, opts...)
}
