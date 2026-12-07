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
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// expectOptimize polls until the stored CamundaOptimize satisfies match.
func expectOptimize(optimize *v1.CamundaOptimize, match func(Gomega, *v1.CamundaOptimize)) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.CamundaOptimize
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(optimize), &latest)).To(Succeed())
		match(g, &latest)
	}, timeout, interval).Should(Succeed())
}

// readyReason returns the reason of Ready, or "" when Ready is not set.
func readyReason(o *v1.CamundaOptimize) string {
	if ready := meta.FindStatusCondition(o.Status.Conditions, v1.ConditionReady); ready != nil {
		return ready.Reason
	}
	return ""
}

var _ = Describe("CamundaOptimize endpoints", func() {
	It("publishes the route of the webapp on a new Optimize", func() {
		s := newScenario("8.9.4")

		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(latest.Status.Endpoints).To(Equal([]v1.Endpoint{{
				Name:       "optimize",
				Service:    s.optimize.Name + "-webapp",
				Port:       8090,
				PathPrefix: "/",
				Protocol:   v1.EndpointProtocolHTTP,
			}}))
		})
	})

	// The route describes the Service, and the Service stays while the pods
	// are at zero. A route kept through a suspension answers again on resume
	// without a new hostname or certificate.
	It("keeps its route while its cluster is suspended", func() {
		s := newScenario("8.9.4")
		var before []v1.Endpoint
		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(latest.Status.Endpoints).NotTo(BeEmpty())
			before = latest.Status.Endpoints
		})

		setClusterSuspend(s.cluster, true)

		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(readyReason(latest)).To(Equal(string(component.Suspended)), "the suspension reached the status")
			g.Expect(latest.Status.Endpoints).To(Equal(before))
		})
	})

	It("keeps its route while its cluster is suspended and a check of its own fails", func() {
		s := newScenario("8.9.4")
		var before []v1.Endpoint
		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(latest.Status.Endpoints).NotTo(BeEmpty())
			before = latest.Status.Endpoints
		})

		Expect(k8sClient.Delete(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
			Name:      s.auth.Spec.ClientSecretRef.Name,
			Namespace: s.auth.Spec.ClientSecretRef.Namespace,
		}})).To(Succeed())
		setClusterSuspend(s.cluster, true)

		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			ready := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonMissingSecret))
			g.Expect(ready.Message).To(ContainSubstring("scaled to zero"), "the suspension reached the status")
			g.Expect(latest.Status.Endpoints).To(Equal(before))
		})
	})

	// A management plane shows the version and the URL of the Optimize, and
	// links it only while it runs with the contract of the plane, so the
	// status names what runs, not a spec that a failed check never deployed.
	It("keeps the version, the URL, and the contract of the last deployment while a check fails", func() {
		s := newScenario("8.9.4")
		var deployed v1.CamundaOptimize
		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(latest.Status.Version).To(Equal("8.9.4"))
			g.Expect(latest.Status.ExternalURL).To(Equal(latest.Spec.ExternalURL))
			g.Expect(latest.Status.ManagementAuthRef).To(Equal(s.auth.Name))
			deployed = *latest
		})

		Expect(retry.RetryOnConflict(retry.DefaultRetry, func() error {
			var latest v1.CamundaOptimize
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(s.optimize), &latest); err != nil {
				return err
			}
			latest.Spec.Version = "8.10.13"
			latest.Spec.ExternalURL = "https://next.example.com"
			latest.Spec.ManagementAuthRef = "next-plane"
			return k8sClient.Update(ctx, &latest)
		})).To(Succeed())

		expectNotReady(s.optimize, v1.ReasonVersionMismatch)
		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation), "the check read the new spec")
			g.Expect(latest.Status.Version).To(Equal("8.9.4"))
			g.Expect(latest.Status.ExternalURL).To(Equal(deployed.Status.ExternalURL))
			g.Expect(latest.Status.ManagementAuthRef).To(Equal(s.auth.Name))
		})
	})

	// No webapp Service exists before the first render, so there is nothing to
	// route to.
	It("publishes no route while its first check fails", func() {
		s := newScenario("8.10.13")

		expectNotReady(s.optimize, v1.ReasonVersionMismatch)
		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(latest.Status.Endpoints).To(BeEmpty())
		})
	})

	// A released instance deletes its Services, so a kept route would send
	// traffic to nothing.
	It("drops its route when its cluster is deleted", func() {
		s := newScenario("8.9.4")
		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(latest.Status.Endpoints).NotTo(BeEmpty())
		})

		Expect(k8sClient.Delete(ctx, s.cluster)).To(Succeed())

		expectOptimize(s.optimize, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(readyReason(latest)).To(Equal(v1.ReasonInvalidReference))
			g.Expect(latest.Status.Endpoints).To(BeEmpty())
			g.Expect(latest.Status.Version).To(BeEmpty(), "nothing runs the version any more")
			g.Expect(latest.Status.ExternalURL).To(BeEmpty())
			g.Expect(latest.Status.ManagementAuthRef).To(BeEmpty())
		})
	})

	It("publishes no route on an Optimize that another one parks", func() {
		_, second := newAttachedPair("8.9.4")

		expectNotReady(second, v1.ReasonClusterAlreadyAttached)
		expectOptimize(second, func(g Gomega, latest *v1.CamundaOptimize) {
			g.Expect(latest.Status.Endpoints).To(BeEmpty())
		})
	})
})
