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
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/accounthash"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

// nodeTemplate waits until the ECK resource of server has a pod template that
// satisfies match, and returns that template.
func nodeTemplate(server *v1.SearchServer, match func(Gomega, *corev1.PodTemplateSpec)) corev1.PodTemplateSpec {
	GinkgoHelper()

	var template corev1.PodTemplateSpec
	fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
		g.Expect(es.Spec.NodeSets).NotTo(BeEmpty())
		template = es.Spec.NodeSets[0].PodTemplate
		match(g, &template)
	})

	return template
}

// expectAccount waits until the ServiceAccount at key exists and carries a
// controller owner reference to server.
func expectAccount(key client.ObjectKey, server *v1.SearchServer) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var account corev1.ServiceAccount
		g.Expect(k8sClient.Get(ctx, key, &account)).To(Succeed())
		controller := metav1.GetControllerOf(&account)
		g.Expect(controller).NotTo(BeNil())
		g.Expect(controller.Name).To(Equal(server.Name))
	}, timeout, interval).Should(Succeed())
}

var _ = Describe("SearchServer ServiceAccount", func() {
	It("runs the pods under <name>-es, or under identity.serviceAccountName", func() {
		derived := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})
		named := serverInNewNamespace(eck.ShippedClass, func(spec *v1.SearchServerSpec) {
			spec.Identity = &v1.ServerIdentity{ServiceAccountName: "search-identity"}
		})

		nodeTemplate(derived, func(g Gomega, template *corev1.PodTemplateSpec) {
			g.Expect(template.Spec.ServiceAccountName).To(Equal(derived.Name + "-es"))
		})
		expectAccount(client.ObjectKey{Namespace: derived.Namespace, Name: derived.Name + "-es"}, derived)

		nodeTemplate(named, func(g Gomega, template *corev1.PodTemplateSpec) {
			g.Expect(template.Spec.ServiceAccountName).To(Equal("search-identity"))
		})
		expectAccount(client.ObjectKey{Namespace: named.Namespace, Name: "search-identity"}, named)
	})

	// Workload identity reads the annotations of the account when a pod
	// starts, so ECK must restart the nodes when they change.
	It("rolls the nodes when the account annotations change, and only then", func() {
		server, settings := serverOnSettings(providersv1.ECKSettingsSpec{})
		updateServer(server, func(s *v1.SearchServer) {
			s.Spec.Identity = &v1.ServerIdentity{
				ServiceAccountAnnotations: map[string]string{
					v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/old",
				},
			}
		})
		first := nodeTemplate(server, func(g Gomega, template *corev1.PodTemplateSpec) {
			g.Expect(template.Annotations).To(HaveKey(accounthash.Annotation))
		})
		hash := first.Annotations[accounthash.Annotation]

		updateServer(server, func(s *v1.SearchServer) {
			s.Spec.Identity.ServiceAccountAnnotations[v1.IRSARoleARNAnnotation] = "arn:aws:iam::123456789012:role/new"
		})
		changed := nodeTemplate(server, func(g Gomega, template *corev1.PodTemplateSpec) {
			g.Expect(template.Annotations).To(HaveKey(accounthash.Annotation))
			g.Expect(template.Annotations[accounthash.Annotation]).NotTo(Equal(hash))
		})

		// The new label proves that the operator applied the edit.
		updateSettings(settings, func(s *providersv1.ECKSettings) {
			s.Spec.PodLabels = map[string]string{"team": "platform"}
		})
		labeled := nodeTemplate(server, func(g Gomega, template *corev1.PodTemplateSpec) {
			g.Expect(template.Labels).To(HaveKeyWithValue("team", "platform"))
		})
		Expect(labeled.Annotations).To(Equal(changed.Annotations))
	})

	// A cloud binding names the ServiceAccount, so pods that run under the
	// account of another owner present an identity that is not theirs.
	It("writes no ECK resource under a ServiceAccount that another owner controls", func() {
		namespace := newNamespace()
		holder := newServer(namespace, "holder", eck.ShippedClass)
		createServer(holder)
		fetchElasticsearch(holder, anyElasticsearch)

		occupant := &corev1.ServiceAccount{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "search-es",
				Namespace: namespace,
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: v1.GroupVersion.String(),
					Kind:       "SearchServer",
					Name:       holder.Name,
					UID:        latestServer(Default, holder).UID,
					Controller: new(true),
				}},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		server := newServer(namespace, "search", eck.ShippedClass)
		createServer(server)

		blocked := expectConditionReason(
			server, v1.ConditionElasticsearchReady, metav1.ConditionFalse, string(component.GuardBlocked),
		)
		Expect(blocked.Message).To(ContainSubstring("SearchServer holder"))

		Consistently(func() bool {
			return apierrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &esv1.Elasticsearch{}))
		}, 3*time.Second, interval).Should(BeTrue())

		By("deleting the account of the other owner")
		Expect(k8sClient.Delete(ctx, occupant)).To(Succeed())

		fetchElasticsearch(server, anyElasticsearch)
		Eventually(func(g Gomega) {
			ready := meta.FindStatusCondition(latestServer(g, server).Status.Conditions, v1.ConditionElasticsearchReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).NotTo(Equal(string(component.GuardBlocked)))
		}, timeout, interval).Should(Succeed())
	})
})
