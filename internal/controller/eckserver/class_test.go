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

package eckserver

import (
	"errors"
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// eventsAbout returns the events in the namespace of server that name it.
func eventsAbout(g Gomega, server *v1.SearchServer) []corev1.Event {
	var recorded corev1.EventList
	g.Expect(k8sClient.List(ctx, &recorded, client.InNamespace(server.Namespace))).To(Succeed())

	var about []corev1.Event
	for _, event := range recorded.Items {
		if event.InvolvedObject.Kind == "SearchServer" && event.InvolvedObject.Name == server.Name {
			about = append(about, event)
		}
	}

	return about
}

// expectNodeCount waits until the ECK resource of server asks for count nodes.
func expectNodeCount(server *v1.SearchServer, count int32) {
	GinkgoHelper()

	fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
		g.Expect(es.Spec.NodeSets).To(HaveLen(1))
		g.Expect(es.Spec.NodeSets[0].Count).To(Equal(count))
	})
}

// newSettingsNamed creates empty ECKSettings called name and registers their
// deletion.
func newSettingsNamed(name string) {
	GinkgoHelper()

	settings := &providersv1.ECKSettings{ObjectMeta: metav1.ObjectMeta{Name: name}}
	Expect(k8sClient.Create(ctx, settings)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })
}

var _ = Describe("SearchServer class", func() {
	It("leaves a server of another class alone", func() {
		other := &v1.SearchServerClass{
			ObjectMeta: metav1.ObjectMeta{Name: "other-" + utilrand.String(8)},
			Spec:       v1.SearchServerClassSpec{Controller: "example.com/other"},
		}
		Expect(k8sClient.Create(ctx, other)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, other) })

		namespace := newNamespace()
		foreign := newServer(namespace, "foreign", other.Name)
		createServer(foreign)
		anchor := newServer(namespace, "anchor", eck.ShippedClass)
		createServer(anchor)

		By("waiting for a served server of the same namespace to turn Ready")
		fetchElasticsearch(anchor, anyElasticsearch)
		makeHealthy(anchor)
		expectConditionReason(anchor, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)
		Eventually(func(g Gomega) {
			g.Expect(eventsAbout(g, anchor)).NotTo(BeEmpty())
			g.Expect(series.recorded(client.ObjectKeyFromObject(anchor))).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		Consistently(func(g Gomega) {
			g.Expect(latestServer(g, foreign).Status).To(Equal(v1.SearchServerStatus{}), "the server got a status")
			g.Expect(eventsAbout(g, foreign)).To(BeEmpty(), "an event names the server")
			g.Expect(series.recorded(client.ObjectKeyFromObject(foreign))).To(BeFalse(), "a metrics series names it")

			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(foreign), &esv1.Elasticsearch{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "an ECK resource was built")

			key := client.ObjectKey{Namespace: namespace, Name: foreign.Spec.SearchConfig}
			err = k8sClient.Get(ctx, key, &v1.SearchConfig{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "a SearchConfig was published")
		}, 3*time.Second, interval).Should(Succeed())
	})

	// The running workloads do not change while the class is not accepted.
	It(
		"reports ClassNotAccepted while the settings of the class are missing, and keeps the ECK resource as it was",
		func() {
			server, settings := serverOnSettings(providersv1.ECKSettingsSpec{})
			expectNodeCount(server, 1)

			By("deleting the settings and asking for a second instance")
			Expect(k8sClient.Delete(ctx, settings)).To(Succeed())
			ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonClassNotAccepted)
			Expect(ready.Message).To(HavePrefix(`SearchServerClass "` + server.Spec.Class + `" is not accepted: `))
			Expect(ready.Message).To(ContainSubstring(settings.Name))

			updateServer(server, func(s *v1.SearchServer) { s.Spec.Instances = new(int32(2)) })
			expectObservedGeneration(server)
			Consistently(func(g Gomega) {
				var es esv1.Elasticsearch
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &es)).To(Succeed())
				g.Expect(es.Spec.NodeSets[0].Count).To(Equal(int32(1)))
			}, 2*time.Second, interval).Should(Succeed())

			By("creating the settings again")
			newSettingsNamed(settings.Name)

			expectNodeCount(server, 2)
			Eventually(func(g Gomega) {
				ready := conditionOf(server, v1.ConditionReady)
				g.Expect(ready).NotTo(BeNil())
				g.Expect(ready.Reason).NotTo(Equal(v1.ReasonClassNotAccepted))
			}, timeout, interval).Should(Succeed())
		},
	)

	It("serves a server once its class exists", func() {
		settings := newSettings(providersv1.ECKSettingsSpec{})
		className := "eckc-" + utilrand.String(8)
		server := serverInNewNamespace(className, func(*v1.SearchServerSpec) {})

		Consistently(func(g Gomega) {
			g.Expect(latestServer(g, server).Status).To(
				Equal(v1.SearchServerStatus{}), "a server without a class got a status",
			)
		}, 2*time.Second, interval).Should(Succeed())

		By("creating the class")
		class := &v1.SearchServerClass{
			ObjectMeta: metav1.ObjectMeta{Name: className},
			Spec: v1.SearchServerClassSpec{
				Controller: eck.ControllerName,
				ParametersRef: &v1.ClassParametersRef{
					Group: providersv1.GroupVersion.Group,
					Kind:  eck.SettingsKind,
					Name:  settings.Name,
				},
			},
		}
		Expect(k8sClient.Create(ctx, class)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, class) })

		expectNodeCount(server, 1)
	})

	It("keeps serving the servers of a class that is being deleted", func() {
		const holder = "example.com/hold"
		server, _ := serverOnSettings(providersv1.ECKSettingsSpec{})
		expectNodeCount(server, 1)

		By("deleting the class while a finalizer holds it")
		var class v1.SearchServerClass
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: server.Spec.Class}, &class)).To(Succeed())
		original := class.DeepCopy()
		class.Finalizers = append(class.Finalizers, holder)
		Expect(k8sClient.Patch(ctx, &class, client.MergeFrom(original))).To(Succeed())
		DeferCleanup(func() {
			var latest v1.SearchServerClass
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(&class), &latest); err != nil {
				return
			}
			held := latest.DeepCopy()
			latest.Finalizers = nil
			_ = k8sClient.Patch(ctx, &latest, client.MergeFrom(held))
		})
		Expect(k8sClient.Delete(ctx, &class)).To(Succeed())

		By("asking for a second instance")
		updateServer(server, func(s *v1.SearchServer) { s.Spec.Instances = new(int32(2)) })

		expectNodeCount(server, 2)
	})

	// A server never reads the size offers of its class.
	It("keeps serving a server whose class holds an invalid size offer", func() {
		server, _ := serverOnSettings(providersv1.ECKSettingsSpec{})
		expectNodeCount(server, 1)

		By("giving the class an offer whose limit is less than its request")
		var class v1.SearchServerClass
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: server.Spec.Class}, &class)).To(Succeed())
		original := class.DeepCopy()
		class.Spec.Sizes = []v1.ServerSizeOffer{{
			Name: "small",
			Size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("2Gi"))},
				Limits:   &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
			}},
		}}
		Expect(k8sClient.Patch(ctx, &class, client.MergeFrom(original))).To(Succeed())

		_, err := eck.AcceptClass(ctx, k8sClient, eck.ClassOf(&class))
		var refused *conditions.PreCheckFailure
		Expect(errors.As(err, &refused)).To(BeTrue(), "the class accepts the invalid offer")
		Expect(refused.Reason).To(Equal(v1.ReasonInvalidSizes))

		By("asking for a second instance")
		updateServer(server, func(s *v1.SearchServer) { s.Spec.Instances = new(int32(2)) })

		expectNodeCount(server, 2)
		Consistently(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).NotTo(Equal(v1.ReasonClassNotAccepted))
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("reports SizeFormMissing for a server with only size.instanceClass", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(spec *v1.SearchServerSpec) {
			spec.Size = &v1.ServerSize{InstanceClass: "search.m5.large"}
		})

		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonSizeFormMissing)
		Expect(ready.Message).To(ContainSubstring("size.resources"))
	})

	It("reports StorageSizeMissing and builds nothing", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(spec *v1.SearchServerSpec) {
			spec.Storage = nil
		})

		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonStorageSizeMissing)
		Expect(ready.Message).To(ContainSubstring("spec.storage.size"))
		Consistently(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &esv1.Elasticsearch{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "an ECK resource was built")

			key := client.ObjectKey{Namespace: server.Namespace, Name: server.Spec.SearchConfig}
			err = k8sClient.Get(ctx, key, &v1.SearchConfig{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "a SearchConfig was published")

			key = client.ObjectKey{Namespace: server.Namespace, Name: eck.UserSecretName(server)}
			err = k8sClient.Get(ctx, key, &corev1.Secret{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "a user Secret was written")
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("lists the fields it ignores", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(spec *v1.SearchServerSpec) {
			spec.Size.InstanceClass = "search.m5.large"
			spec.Storage.Encryption = &v1.ServerStorageEncryption{KeyRef: "arn:aws:kms:eu-west-1:1:key/search"}
		})

		Eventually(func(g Gomega) {
			g.Expect(latestServer(g, server).Status.IgnoredFields).To(
				Equal([]string{"size.instanceClass", "storage.encryption"}),
			)
		}, timeout, interval).Should(Succeed())
	})
})
