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

package eckclass

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	eventsv1 "k8s.io/api/events/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

var _ = Describe("ECK class controller", func() {
	It("accepts a class whose settings exist", func() {
		settings := newSettings()
		create(settings)
		class := newClass(settings.Name)
		create(class)

		latest := expectAccepted(class, metav1.ConditionTrue, v1.ReasonAccepted, "")
		Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation))
	})

	It("accepts a class without parametersRef", func() {
		class := newClass("")
		class.Spec.ParametersRef = nil
		create(class)

		expectAccepted(class, metav1.ConditionTrue, v1.ReasonAccepted, "")
	})

	It("does not accept a class whose settings are missing, and accepts it once they exist", func() {
		settings := newSettings()
		class := newClass(settings.Name)
		create(class)

		expectAccepted(
			class, metav1.ConditionFalse, v1.ReasonInvalidParameters,
			`ECKSettings "`+settings.Name+`" not found`,
		)

		create(settings)

		expectAccepted(class, metav1.ConditionTrue, v1.ReasonAccepted, "")
	})

	It("does not accept a class whose parametersRef names another kind", func() {
		class := newClass("default")
		class.Spec.ParametersRef.Kind = "ConfigMap"
		create(class)

		expectAccepted(class, metav1.ConditionFalse, v1.ReasonInvalidParameters, "ConfigMap")
	})

	It("does not accept a class with an offer that requests a negative amount", func() {
		settings := newSettings()
		create(settings)
		class := newClass(settings.Name)
		class.Spec.Sizes = []v1.ServerSizeOffer{{
			Name: "small",
			Size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: quantity("-1")},
			}},
		}}
		create(class)

		expectAccepted(
			class, metav1.ConditionFalse, v1.ReasonInvalidSizes,
			`Size offer "small": the CPU request -1 is negative.`,
		)
	})

	It("records the new generation after a spec change", func() {
		settings := newSettings()
		create(settings)
		class := newClass(settings.Name)
		create(class)
		expectAccepted(class, metav1.ConditionTrue, v1.ReasonAccepted, "")

		original := class.DeepCopy()
		class.Spec.Sizes = []v1.ServerSizeOffer{{
			Name: "medium",
			Size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: quantity("1"), Memory: quantity("4Gi")},
			}},
		}}
		Expect(k8sClient.Patch(ctx, class, client.MergeFrom(original))).To(Succeed())

		Eventually(func(g Gomega) {
			var latest v1.SearchServerClass
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(class), &latest)).To(Succeed())
			g.Expect(latest.Generation).To(BeNumerically(">", int64(1)))
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation))
		}, timeout, interval).Should(Succeed())
	})

	It("leaves a class of another controller without status and without an event", func() {
		class := newClass("default")
		class.Spec.Controller = "example.com/other"
		create(class)

		Consistently(func(g Gomega) {
			var latest v1.SearchServerClass
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(class), &latest)).To(Succeed())
			g.Expect(latest.Status.Conditions).To(BeEmpty())
			g.Expect(latest.Status.ObservedGeneration).To(BeZero())

			var events eventsv1.EventList
			g.Expect(k8sClient.List(ctx, &events)).To(Succeed())
			for _, event := range events.Items {
				g.Expect(event.Regarding.Name).NotTo(Equal(class.Name))
			}
		}, 3*time.Second, interval).Should(Succeed())
	})
})
