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
	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

var _ = Describe("PodDisruptionBudgets of a CamundaCluster", func() {
	// newReplicatedCluster returns a cluster with two brokers and two gateways,
	// so both get a budget. It is not created.
	newReplicatedCluster := func() *v1.CamundaCluster {
		GinkgoHelper()
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Zeebe = &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{Replicas: new(int32(2))}}
		cluster.Spec.Gateway = &v1.GatewaySpec{WorkloadSpec: v1.WorkloadSpec{Replicas: new(int32(2))}}
		return cluster
	}

	budgetKey := func(cluster *v1.CamundaCluster, component string) client.ObjectKey {
		return client.ObjectKey{
			Namespace: cluster.Namespace,
			Name:      components.WorkloadName(cluster, component),
		}
	}

	expectOwnBudget := func(cluster *v1.CamundaCluster, component string) {
		GinkgoHelper()
		Eventually(func(g Gomega) {
			var budget policyv1.PodDisruptionBudget
			g.Expect(k8sClient.Get(ctx, budgetKey(cluster, component), &budget)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&budget, cluster)).To(BeTrue())
		}, timeout, interval).Should(Succeed())
	}

	// userBudget is a budget that nobody controls, for the pods of one process.
	userBudget := func(cluster *v1.CamundaCluster, name, component string) *policyv1.PodDisruptionBudget {
		return &policyv1.PodDisruptionBudget{
			ObjectMeta: metav1.ObjectMeta{Namespace: cluster.Namespace, Name: name},
			Spec: policyv1.PodDisruptionBudgetSpec{
				MaxUnavailable: new(intstr.FromInt32(1)),
				Selector: &metav1.LabelSelector{
					MatchLabels: labels.Discovery(labels.Cluster(cluster.Name), component),
				},
			},
		}
	}

	It("steps back for a budget of the user and returns when it goes", func() {
		cluster := newReplicatedCluster()
		createCluster(cluster)
		expectOwnBudget(cluster, components.ComponentZeebe)
		expectOwnBudget(cluster, components.ComponentGateway)

		By("deleting its own budget once another one selects the brokers")
		mine := userBudget(cluster, "mine", components.ComponentZeebe)
		Expect(k8sClient.Create(ctx, mine)).To(Succeed())
		Eventually(func() bool {
			var budget policyv1.PodDisruptionBudget
			return apierrors.IsNotFound(k8sClient.Get(ctx, budgetKey(cluster, components.ComponentZeebe), &budget))
		}, timeout, interval).Should(BeTrue())
		expectOwnBudget(cluster, components.ComponentGateway)

		By("naming the other budget in an event")
		Eventually(func(g Gomega) {
			var events eventsv1.EventList
			g.Expect(k8sClient.List(ctx, &events, client.InNamespace(cluster.Namespace))).To(Succeed())
			g.Expect(events.Items).To(ContainElement(And(
				HaveField("Reason", disruptionbudgets.EventReasonSkipped),
				HaveField("Regarding.Name", cluster.Name),
				HaveField("Related.Name", "mine"),
				HaveField("Note", ContainSubstring(`PodDisruptionBudget "mine" selects its pods`)),
			)))
		}, timeout, interval).Should(Succeed())

		By("creating its own again when the other one is deleted")
		Expect(k8sClient.Delete(ctx, mine)).To(Succeed())
		expectOwnBudget(cluster, components.ComponentZeebe)
	})

	It("does not take over a budget that has the name of a workload", func() {
		cluster := newReplicatedCluster()
		mine := userBudget(cluster, budgetKey(cluster, components.ComponentZeebe).Name, "something-else")
		Expect(k8sClient.Create(ctx, mine)).To(Succeed())
		createCluster(cluster)

		// The gateway is applied after the brokers, so its budget shows that
		// the reconcile passed the budget of the brokers.
		expectOwnBudget(cluster, components.ComponentGateway)

		var kept policyv1.PodDisruptionBudget
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(mine), &kept)).To(Succeed())
		Expect(kept.UID).To(Equal(mine.UID))
		Expect(kept.OwnerReferences).To(BeEmpty())
		Expect(kept.Spec).To(Equal(mine.Spec))
	})
})
