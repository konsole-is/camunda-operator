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

package searchconfig

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/esadmin/esadmintest"
)

// reachedDefault is the Ready message of a contract whose server runs 9.4.10,
// the version of the fake that BeforeEach starts.
const reachedDefault = "Reached the server. It runs Elasticsearch 9.4.10"

// newSearchNamespace creates a uniquely named Namespace for one spec and
// registers its deletion.
func newSearchNamespace() string {
	GinkgoHelper()
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "search-ns-" + utilrand.String(8)},
	}
	Expect(k8sClient.Create(ctx, ns)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, ns) })
	return ns.Name
}

// createSearchConfig creates search and registers its deletion.
func createSearchConfig(search *v1.SearchConfig) {
	GinkgoHelper()
	Expect(k8sClient.Create(ctx, search)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, search) })
}

// expectSearchReady polls until the Ready condition of search matches the
// given status, reason, and message.
func expectSearchReady(search *v1.SearchConfig, status metav1.ConditionStatus, reason, message string) {
	GinkgoHelper()
	expectSearchReadyMatching(search, status, reason, Equal(message))
}

// expectSearchReadyMatching polls until the Ready condition of search has the
// given status and reason and a message that message matches.
func expectSearchReadyMatching(
	search *v1.SearchConfig,
	status metav1.ConditionStatus,
	reason string,
	message types.GomegaMatcher,
) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.SearchConfig
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(search), &latest)).To(Succeed())
		ready := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionReady)
		g.Expect(ready).NotTo(BeNil())
		g.Expect(ready.Status).To(Equal(status))
		g.Expect(ready.Reason).To(Equal(reason))
		g.Expect(ready.Message).To(message)
	}, timeout, interval).Should(Succeed())
}

// expectServerVersion polls until search records a probe of its current
// endpoint that reported version.
func expectServerVersion(search *v1.SearchConfig, version string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.SearchConfig
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(search), &latest)).To(Succeed())
		g.Expect(latest.Status.ServerVersion).To(Equal(version))
		g.Expect(latest.Status.ProbedEndpoint).To(Equal(latest.Spec.Endpoint))
		g.Expect(latest.ProbedForCurrentSpec()).To(BeTrue())
	}, timeout, interval).Should(Succeed())
}

// newElasticsearch starts a fake Elasticsearch over plain HTTP that reports
// version, and registers its shutdown.
func newElasticsearch(version string) *esadmintest.Server {
	GinkgoHelper()
	server := esadmintest.New()
	server.SetVersion(version)
	DeferCleanup(server.Close)
	return server
}

var _ = Describe("SearchConfig controller", func() {
	var (
		search *v1.SearchConfig
		secret *corev1.Secret
	)

	BeforeEach(func() {
		namespace := newSearchNamespace()
		search = newSearchConfig()
		search.Namespace = namespace
		search.Spec.Endpoint = newElasticsearch("9.4.10").URL()
		secret = &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: search.Spec.CredentialsSecretRef.Name, Namespace: namespace},
			Data:       map[string][]byte{"username": []byte("u"), "password": []byte("p")},
		}
	})

	It("reports the version of a server that it reaches", func() {
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		createSearchConfig(search)

		expectSearchReady(search, metav1.ConditionTrue, v1.ReasonHealthy, reachedDefault)
		expectServerVersion(search, "9.4.10")
	})

	It("reaches a TLS server through the CA Secret", func() {
		server := esadmintest.NewTLS()
		DeferCleanup(server.Close)
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		Expect(k8sClient.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "es-ca", Namespace: secret.Namespace},
			Data:       map[string][]byte{"ca.crt": server.CertificatePEM()},
		})).To(Succeed())
		search.Spec.Endpoint = server.URL()
		search.Spec.CASecretRef = &v1.LocalSecretKeyRef{Name: "es-ca", Key: "ca.crt"}
		createSearchConfig(search)

		expectSearchReady(
			search, metav1.ConditionTrue, v1.ReasonHealthy,
			"Reached the server. It runs Elasticsearch "+esadmintest.DefaultVersion,
		)
		expectServerVersion(search, esadmintest.DefaultVersion)
	})

	It("reports ConnectionFailed and no version for a server that does not answer", func() {
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		search.Spec.Endpoint = "http://127.0.0.1:1"
		createSearchConfig(search)

		expectSearchReadyMatching(
			search, metav1.ConditionFalse, v1.ReasonConnectionFailed,
			HavePrefix("Connecting to http://127.0.0.1:1: cannot reach Elasticsearch"),
		)
		var latest v1.SearchConfig
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(search), &latest)).To(Succeed())
		Expect(latest.Status.ServerVersion).To(BeEmpty())
		Expect(latest.ProbedForCurrentSpec()).To(BeFalse())
	})

	It("probes the new server when the endpoint changes", func() {
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		createSearchConfig(search)
		expectServerVersion(search, "9.4.10")

		moved := newElasticsearch("9.2.8")
		Eventually(func(g Gomega) {
			var latest v1.SearchConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(search), &latest)).To(Succeed())
			latest.Spec.Endpoint = moved.URL()
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		expectServerVersion(search, "9.2.8")
	})

	It("reports MissingSecret while the credentials Secret does not exist", func() {
		createSearchConfig(search)

		expectSearchReady(
			search, metav1.ConditionFalse, v1.ReasonMissingSecret,
			fmt.Sprintf("Secret %s/%s not found", secret.Namespace, secret.Name),
		)
	})

	It("reports MissingSecret for a CA Secret without its key", func() {
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		Expect(k8sClient.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "es-ca", Namespace: secret.Namespace},
			Data:       map[string][]byte{"tls.crt": []byte("pem")},
		})).To(Succeed())
		search.Spec.Endpoint = "https://orders-es-http.orders.svc:9200"
		search.Spec.CASecretRef = &v1.LocalSecretKeyRef{Name: "es-ca", Key: "ca.crt"}
		createSearchConfig(search)

		expectSearchReady(
			search, metav1.ConditionFalse, v1.ReasonMissingSecret,
			fmt.Sprintf(`Secret %s/es-ca is missing key "ca.crt"`, secret.Namespace),
		)
	})

	It("flips to Healthy when the credentials Secret is created", func() {
		createSearchConfig(search)
		expectSearchReady(
			search, metav1.ConditionFalse, v1.ReasonMissingSecret,
			fmt.Sprintf("Secret %s/%s not found", secret.Namespace, secret.Name),
		)

		Expect(k8sClient.Create(ctx, secret)).To(Succeed())

		expectSearchReady(search, metav1.ConditionTrue, v1.ReasonHealthy, reachedDefault)
	})

	It("flips back to MissingSecret when the credentials Secret is deleted", func() {
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		createSearchConfig(search)
		expectSearchReady(search, metav1.ConditionTrue, v1.ReasonHealthy, reachedDefault)

		Expect(k8sClient.Delete(ctx, secret)).To(Succeed())

		expectSearchReady(
			search, metav1.ConditionFalse, v1.ReasonMissingSecret,
			fmt.Sprintf("Secret %s/%s not found", secret.Namespace, secret.Name),
		)
	})

	It("re-stamps observedGeneration after a spec update", func() {
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		createSearchConfig(search)
		expectSearchReady(search, metav1.ConditionTrue, v1.ReasonHealthy, reachedDefault)

		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(search), search)).To(Succeed())
		search.Spec.NodeCount = new(int32(3))
		Expect(k8sClient.Update(ctx, search)).To(Succeed())

		Eventually(func(g Gomega) {
			var updated v1.SearchConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(search), &updated)).To(Succeed())
			g.Expect(updated.Generation).To(BeNumerically(">", int64(1)))
			g.Expect(updated.Status.ObservedGeneration).To(Equal(updated.Generation))
		}, timeout, interval).Should(Succeed())
	})
})
