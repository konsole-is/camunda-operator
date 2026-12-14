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
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

// heldBy returns the owner references of an object that the SearchServer
// called holder controls. No server of that name exists, and envtest runs no
// garbage collector, so the object stays until a spec deletes it.
func heldBy(holder string) []metav1.OwnerReference {
	return []metav1.OwnerReference{{
		APIVersion: v1.GroupVersion.String(),
		Kind:       "SearchServer",
		Name:       holder,
		UID:        types.UID(utilrand.String(16)),
		Controller: new(true),
	}}
}

// expectUntouched checks that obj keeps its resourceVersion, so nothing wrote
// it. fresh receives each read.
func expectUntouched(obj, fresh client.Object) {
	GinkgoHelper()

	Consistently(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), fresh)).To(Succeed())
		g.Expect(fresh.GetResourceVersion()).To(Equal(obj.GetResourceVersion()))
	}, 3*time.Second, interval).Should(Succeed())
}

// expectReasonCleared waits until the condition of server carries a reason
// other than reason.
func expectReasonCleared(server *v1.SearchServer, conditionType, reason string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		condition := meta.FindStatusCondition(latestServer(g, server).Status.Conditions, conditionType)
		g.Expect(condition).NotTo(BeNil())
		g.Expect(condition.Reason).NotTo(Equal(reason))
	}, timeout, interval).Should(Succeed())
}

// Two owners can name one object: two servers can name one SearchConfig, a
// person can write the SearchConfig that a server names, and an
// ElasticsearchCluster uses the name of a server for its ECK resource. The
// server reports the holder and writes nothing until the holder lets go.
var _ = Describe("SearchServer objects of another owner", func() {
	It("writes no SearchConfig that another owner controls, and takes the name once it is free", func() {
		namespace := newNamespace()
		occupant := &v1.SearchConfig{
			ObjectMeta: metav1.ObjectMeta{
				Name:            "shared-search",
				Namespace:       namespace,
				OwnerReferences: heldBy("holder"),
			},
			Spec: v1.SearchConfigSpec{
				Engine:   v1.SearchEngineElasticsearch,
				Endpoint: "https://holder-es-http." + namespace + ".svc:9200",
				CredentialsSecretRef: v1.LocalCredentialsSecretRef{
					Name:        "holder-es-user",
					UsernameKey: eck.UsernameKey,
					PasswordKey: eck.PasswordKey,
				},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		server := newServer(namespace, "search", eck.ShippedClass)
		server.Spec.SearchConfig = occupant.Name
		createServer(server)

		taken := expectConditionReason(
			server, v1.ConditionStorageContractReady, metav1.ConditionFalse, v1.ReasonContractTaken,
		)
		Expect(taken.Message).To(Equal(eck.ContractTakenMessage(occupant.Name, &occupant.OwnerReferences[0])))
		expectUntouched(occupant, &v1.SearchConfig{})

		By("deleting the SearchConfig of the other owner")
		Expect(k8sClient.Delete(ctx, occupant)).To(Succeed())

		Eventually(func(g Gomega) {
			var contract v1.SearchConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(occupant), &contract)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&contract, latestServer(g, server))).To(BeTrue())
			g.Expect(contract.Spec.Endpoint).To(Equal(eck.HTTPEndpoint(server)))
		}, timeout, interval).Should(Succeed())
		expectReasonCleared(server, v1.ConditionStorageContractReady, v1.ReasonContractTaken)
	})

	// A SearchConfig that a person wrote names a search engine that the
	// operator does not run. Taking it over rewrites that endpoint and those
	// credentials for every cluster that reads it, and the owner reference
	// that the apply leaves behind takes the contract with the server.
	It("writes no SearchConfig that a person wrote, and takes the name once it is free", func() {
		namespace := newNamespace()
		external := &v1.SearchConfig{
			ObjectMeta: metav1.ObjectMeta{Name: "external-search", Namespace: namespace},
			Spec: v1.SearchConfigSpec{
				Engine:   v1.SearchEngineElasticsearch,
				Endpoint: "https://search.example.com:9200",
				CredentialsSecretRef: v1.LocalCredentialsSecretRef{
					Name:        "external-search-user",
					UsernameKey: eck.UsernameKey,
					PasswordKey: eck.PasswordKey,
				},
			},
		}
		Expect(k8sClient.Create(ctx, external)).To(Succeed())

		server := newServer(namespace, "search", eck.ShippedClass)
		server.Spec.SearchConfig = external.Name
		createServer(server)

		taken := expectConditionReason(
			server, v1.ConditionStorageContractReady, metav1.ConditionFalse, v1.ReasonContractTaken,
		)
		Expect(taken.Message).To(Equal(eck.ContractTakenMessage(external.Name, nil)))
		expectUntouched(external, &v1.SearchConfig{})

		By("deleting the SearchConfig that the person wrote")
		Expect(k8sClient.Delete(ctx, external)).To(Succeed())

		Eventually(func(g Gomega) {
			var contract v1.SearchConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(external), &contract)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&contract, latestServer(g, server))).To(BeTrue())
			g.Expect(contract.Spec.Endpoint).To(Equal(eck.HTTPEndpoint(server)))
		}, timeout, interval).Should(Succeed())
		expectReasonCleared(server, v1.ConditionStorageContractReady, v1.ReasonContractTaken)
	})

	It("writes no ECK resource that another owner controls, and takes the name once it is free", func() {
		namespace := newNamespace()
		occupant := &esv1.Elasticsearch{
			ObjectMeta: metav1.ObjectMeta{
				Name:            "search",
				Namespace:       namespace,
				OwnerReferences: heldBy("holder"),
			},
			Spec: esv1.ElasticsearchSpec{
				Version:  serverVersion,
				NodeSets: []esv1.NodeSet{{Name: "default", Count: 1}},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		server := newServer(namespace, occupant.Name, eck.ShippedClass)
		createServer(server)

		blocked := expectConditionReason(
			server, v1.ConditionElasticsearchReady, metav1.ConditionFalse, string(component.GuardBlocked),
		)
		Expect(blocked.Message).To(ContainSubstring("SearchServer holder"))
		expectUntouched(occupant, &esv1.Elasticsearch{})

		By("deleting the ECK resource of the other owner")
		Expect(k8sClient.Delete(ctx, occupant)).To(Succeed())

		fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(metav1.IsControlledBy(es, latestServer(g, server))).To(BeTrue())
		})
		expectReasonCleared(server, v1.ConditionElasticsearchReady, string(component.GuardBlocked))
	})
})
