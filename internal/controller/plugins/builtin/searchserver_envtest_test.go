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

package builtin

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	fleetv1alpha1 "github.com/konsole-is/camunda-operator/api/fleet/v1alpha1"
	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/plugins/builtin/adapter"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
)

// The suite runs no SearchServer controller, so a spec writes the
// SearchConfig and the Ready condition of the server itself.
var _ = Describe("Built-in search-server requests", func() {
	It("goes to OutputsReady when the SearchConfig exists, then to Ready with the server", func() {
		claim := "ss-" + utilrand.String(6)
		request := newSearchServerRequest(
			claim,
			`{"class":"eck","releaseRef":"camunda","storageSize":"30Gi","instances":1,`+
				`"size":{"resources":{"requests":{"cpu":"1"}}},"overrides":{"instances":3}}`,
			pluginsv1alpha1.DeletionPolicyDelete,
			func(r *pluginsv1alpha1.PluginRequest) {
				r.Spec.Inputs = map[string]string{
					pluginstartup.OutputServiceAccountAnnotations: `{"eks.amazonaws.com/role-arn":"arn:aws:iam::1:role/es"}`,
					pluginstartup.OutputObjectStorageConfig:       "orders-backup",
					pluginstartup.OutputStorageClassName:          "encrypted",
				}
			},
		)
		name := claim + "-search"

		var server v1.SearchServer
		Eventually(func(g Gomega) {
			g.Expect(ownedObject(g, &server, name, liveRequest(g, request))).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		Expect(server.Labels).
			To(HaveKeyWithValue(pluginsv1alpha1.LabelRegistration, pluginstartup.RegistrationSearchServer))
		Expect(server.Labels).To(HaveKeyWithValue(pluginsv1alpha1.LabelRequest, request.Name))
		Expect(server.Spec.Class).To(Equal("eck"))
		Expect(server.Spec.Engine).To(Equal(v1.SearchEngineElasticsearch))
		Expect(server.Spec.ReleaseRef).To(Equal("camunda"))
		Expect(server.Spec.SearchConfig).To(Equal(name))
		Expect(server.Spec.Instances).To(HaveValue(Equal(int32(3))))
		Expect(server.Spec.Size).NotTo(BeNil())
		Expect(server.Spec.Size.Resources.Requests.CPU.String()).To(Equal("1"))
		Expect(server.Spec.Storage).NotTo(BeNil())
		Expect(server.Spec.Storage.Size.String()).To(Equal("30Gi"))
		Expect(server.Spec.Storage.ClassName).To(HaveValue(Equal("encrypted")))
		Expect(server.Spec.BackupStorage).To(Equal(&v1.ServerBackupStorage{ObjectStorageRef: "orders-backup"}))
		Expect(server.Spec.Identity).NotTo(BeNil())
		Expect(server.Spec.Identity.ServiceAccountName).To(Equal(name + "-es"))
		Expect(server.Spec.Identity.ServiceAccountAnnotations).
			To(HaveKeyWithValue("eks.amazonaws.com/role-arn", "arn:aws:iam::1:role/es"))
		expectCondition(request, pluginsv1alpha1.ConditionOutputsReady, metav1.ConditionFalse, "Blocked")

		createContract(newSearchConfigNamed(name))

		live := expectCondition(request, pluginsv1alpha1.ConditionOutputsReady, metav1.ConditionTrue, v1.ReasonHealthy)
		Expect(meta.IsStatusConditionTrue(live.Status.Conditions, v1.ConditionReady)).To(BeFalse())
		Expect(live.Status.Outputs).To(Equal(map[string]string{
			pluginstartup.OutputStorage: `{"search":"` + name + `"}`,
		}))

		setBackingReady(&v1.SearchServer{}, name)

		live = expectCondition(request, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)
		Expect(live.Status.Resources).To(Equal([]pluginsv1alpha1.ResourceRef{{
			Kind: adapter.KindSearchServer, Name: name, OnOrphan: pluginsv1alpha1.OnOrphanKept,
		}}))
		Expect(live.Status.PodSelector.MatchLabels).To(Equal(map[string]string{"camunda.io/search-server": name}))
	})

	It("keeps a larger storage size and warns about the smaller one", func() {
		claim := "ss-" + utilrand.String(6)
		request := newSearchServerRequest(
			claim,
			`{"class":"eck","releaseRef":"camunda","storageSize":"10Gi","overrides":{"storageSize":"20Gi"}}`,
			pluginsv1alpha1.DeletionPolicyDelete,
		)
		name := claim + "-search"
		Eventually(func(g Gomega) {
			g.Expect(searchServerStorageSize(g, name)).To(Equal("20Gi"))
		}, timeout, interval).Should(Succeed())

		Eventually(func() error {
			var fresh pluginsv1alpha1.PluginRequest
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(request), &fresh); err != nil {
				return err
			}
			fresh.Spec.Parameters = &apiextensionsv1.JSON{
				Raw: []byte(
					`{"class":"eck","releaseRef":"camunda","storageSize":"10Gi","overrides":{"storageSize":"10Gi"}}`,
				),
			}
			return k8sClient.Update(ctx, &fresh)
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			live := liveRequest(g, request)
			ready := meta.FindStatusCondition(live.Status.Conditions, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.ObservedGeneration).To(Equal(live.Generation))
			g.Expect(live.Status.Summary).To(ContainElement(pluginsv1alpha1.SummaryItem{
				Label:    "Storage size",
				Value:    "Storage size 10Gi is smaller than 20Gi, kept 20Gi",
				Severity: pluginsv1alpha1.SeverityWarning,
			}))
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(searchServerStorageSize(g, name)).To(Equal("20Gi"))
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("deletes the server with the Delete policy", func() {
		claim := "ss-" + utilrand.String(6)
		request := newSearchServerRequest(
			claim,
			`{"class":"eck","releaseRef":"camunda"}`,
			pluginsv1alpha1.DeletionPolicyDelete,
		)
		server := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Name: claim + "-search", Namespace: "default"}}
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &v1.SearchServer{})).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, request)).To(Succeed())

		expectGone(request)
		expectGone(server)
	})

	It("keeps the server without the owner reference with the Orphan policy", func() {
		claim := "ss-" + utilrand.String(6)
		request := newSearchServerRequest(
			claim,
			`{"class":"eck","releaseRef":"camunda"}`,
			pluginsv1alpha1.DeletionPolicyOrphan,
		)
		name := claim + "-search"
		DeferCleanup(func() {
			_ = k8sClient.Delete(ctx, &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"}})
		})
		var owner *pluginsv1alpha1.PluginRequest
		Eventually(func(g Gomega) {
			owner = liveRequest(g, request)
			g.Expect(ownedObject(g, &v1.SearchServer{}, name, owner)).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, request)).To(Succeed())

		expectGone(request)
		var server v1.SearchServer
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: name, Namespace: "default"}, &server)).To(Succeed())
		for _, ref := range server.OwnerReferences {
			Expect(ref.UID).NotTo(Equal(owner.UID))
		}
		Expect(server.Labels).
			To(HaveKeyWithValue(pluginsv1alpha1.LabelRegistration, pluginstartup.RegistrationSearchServer))
		Expect(server.Labels).To(HaveKeyWithValue(pluginsv1alpha1.LabelRequest, request.Name))
		Expect(server.Spec.SearchConfig).To(Equal(name))
	})

	It("finishes the deletion when a server of that name has another controller", func() {
		claim := "ss-" + utilrand.String(6)
		name := claim + "-search"
		holder := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "holder-" + claim, Namespace: "default"}}
		createContract(holder)
		foreign := &v1.SearchServer{
			ObjectMeta: metav1.ObjectMeta{
				Name:      name,
				Namespace: "default",
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: "v1", Kind: "ConfigMap", Name: holder.Name, UID: holder.UID, Controller: new(true),
				}},
			},
			Spec: v1.SearchServerSpec{Class: "eck", Engine: v1.SearchEngineElasticsearch, SearchConfig: name},
		}
		createContract(foreign)
		request := newSearchServerRequest(
			claim,
			`{"class":"eck","releaseRef":"camunda"}`,
			pluginsv1alpha1.DeletionPolicyDelete,
		)
		Eventually(func(g Gomega) {
			live := liveRequest(g, request)
			g.Expect(live.Finalizers).To(ContainElement(pluginsv1alpha1.FinalizerCleanup))
			g.Expect(meta.FindStatusCondition(live.Status.Conditions, v1.ConditionReady)).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, request)).To(Succeed())

		expectGone(request)
		server := &v1.SearchServer{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(foreign), server)).To(Succeed())
		Expect(metav1.IsControlledBy(server, holder)).To(BeTrue())
	})
})

// newSearchServerRequest creates a search-server request of claim with
// params and policy. Each edit changes the request before it is created.
func newSearchServerRequest(
	claim, params string,
	policy pluginsv1alpha1.DeletionPolicy,
	edits ...func(*pluginsv1alpha1.PluginRequest),
) *pluginsv1alpha1.PluginRequest {
	GinkgoHelper()
	claimEdit := func(r *pluginsv1alpha1.PluginRequest) {
		r.Spec.ClaimRef.Name = claim
		r.Labels[fleetv1alpha1.LabelClaim] = claim
	}
	return newRequest(pluginstartup.RegistrationSearchServer, params, policy, append(edits, claimEdit)...)
}

// searchServerStorageSize returns spec.storage.size of the SearchServer name
// in default.
func searchServerStorageSize(g Gomega, name string) string {
	var server v1.SearchServer
	g.Expect(k8sClient.Get(ctx, client.ObjectKey{Name: name, Namespace: "default"}, &server)).To(Succeed())
	g.Expect(server.Spec.Storage).NotTo(BeNil())
	return server.Spec.Storage.Size.String()
}
