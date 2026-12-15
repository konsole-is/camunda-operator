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
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

// serverOnRelease creates a server of the shipped class that references
// release and sets the version called version, which is empty for none.
func serverOnRelease(release, version string) *v1.SearchServer {
	GinkgoHelper()

	return serverInNewNamespace(eck.ShippedClass, func(spec *v1.SearchServerSpec) {
		spec.ReleaseRef = release
		spec.Version = version
	})
}

// expectVersion waits until the ECK resource of server runs version and
// status.version reports it.
func expectVersion(server *v1.SearchServer, version string) {
	GinkgoHelper()

	fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
		g.Expect(es.Spec.Version).To(Equal(version))
	})
	Eventually(func(g Gomega) {
		g.Expect(latestServer(g, server).Status.Version).To(Equal(version))
	}, timeout, interval).Should(Succeed())
}

var _ = Describe("SearchServer version", func() {
	It("runs the version of the release when the server sets none", func() {
		release := newRelease("9.2.4")
		server := serverOnRelease(release.Name, "")

		expectVersion(server, "9.2.4")
	})

	It("runs its own version over the one the release names", func() {
		release := newRelease("9.2.4")
		server := serverOnRelease(release.Name, "9.2.5")

		expectVersion(server, "9.2.5")
	})

	It("names the release and the engine when neither gives a version", func() {
		release := newRelease("")
		server := serverOnRelease(release.Name, "")

		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(ready.Message).To(ContainSubstring(release.Name))
		Expect(ready.Message).To(ContainSubstring(string(v1.SearchEngineElasticsearch)))
	})

	It("enforces the version floor on its own version and on the release version", func() {
		own := serverOnRelease("", versionBelowFloor)
		ready := expectConditionReason(own, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonUnsupportedVersion)
		Expect(ready.Message).To(ContainSubstring(versionBelowFloor))

		release := newRelease("9.1.0")
		fromRelease := serverOnRelease(release.Name, "")
		ready = expectConditionReason(
			fromRelease, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonUnsupportedVersion,
		)
		Expect(ready.Message).To(ContainSubstring("9.1.0"))
	})

	It("reports InvalidReference for a dangling releaseRef, applies nothing, and leaves status.version empty", func() {
		dangling := "missing-" + utilrand.String(8)
		server := serverOnRelease(dangling, "")

		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(ready.Message).To(Equal(`CamundaRelease "` + dangling + `" not found`))
		Consistently(func(g Gomega) {
			g.Expect(latestServer(g, server).Status.Version).To(BeEmpty())

			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &esv1.Elasticsearch{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "an ECK resource was built")

			key := client.ObjectKey{Namespace: server.Namespace, Name: eck.UserSecretName(server)}
			err = k8sClient.Get(ctx, key, &corev1.Secret{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "a user Secret was written")
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("flows a release edit to its servers", func() {
		release := newRelease("9.2.4")
		server := serverOnRelease(release.Name, "")
		expectVersion(server, "9.2.4")

		Eventually(func(g Gomega) {
			var latest v1.CamundaRelease
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(release), &latest)).To(Succeed())
			latest.Spec.SearchServer.Versions[0].Version = "9.2.5"
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		expectVersion(server, "9.2.5")
	})
})
