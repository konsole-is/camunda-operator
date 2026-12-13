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
	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

const (
	// schemaTestNamespace hosts the throwaway objects that the admission
	// specs create.
	schemaTestNamespace = "default"
	// notAResourceName is a value that the resource-name rules of the
	// schemas must reject.
	notAResourceName = "Not_A_Name"
	// serverVersion is a version above the floor of every supported Camunda
	// minor.
	serverVersion = "9.2.4"
	// versionBelowFloor is a version below the floor of every supported
	// Camunda minor.
	versionBelowFloor = "8.18.0"
)

// serverSize is the size of the servers of the specs.
func serverSize() *v1.ServerSize {
	return &v1.ServerSize{Resources: &v1.ServerResources{
		Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
	}}
}

// newNamespace creates a uniquely named namespace and returns its name.
func newNamespace() string {
	GinkgoHelper()

	namespace := "ss-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	})).To(Succeed())

	return namespace
}

// newServer returns a server called name of the class class in namespace,
// with its own version, the size and storage that the class eck reads, and a
// SearchConfig of its own name.
func newServer(namespace, name, class string) *v1.SearchServer {
	return &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec: v1.SearchServerSpec{
			Class:        class,
			Engine:       v1.SearchEngineElasticsearch,
			Version:      serverVersion,
			Size:         serverSize(),
			Storage:      &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			SearchConfig: name + "-search",
		},
	}
}

// serverInNewNamespace creates a namespace and a server called search of the
// class class in it, and returns the server. mutate changes the spec before
// the create.
func serverInNewNamespace(class string, mutate func(*v1.SearchServerSpec)) *v1.SearchServer {
	GinkgoHelper()

	server := newServer(newNamespace(), "search", class)
	mutate(&server.Spec)
	createServer(server)

	return server
}

// createServer creates server and deletes it when the spec ends.
func createServer(server *v1.SearchServer) {
	GinkgoHelper()

	Expect(k8sClient.Create(ctx, server)).To(Succeed())
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, server))).To(Succeed())
	})
}

// newSettings creates uniquely named ECKSettings with spec, registers their
// deletion, and returns them.
func newSettings(spec providersv1.ECKSettingsSpec) *providersv1.ECKSettings {
	GinkgoHelper()

	settings := &providersv1.ECKSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "ecks-" + utilrand.String(8)},
		Spec:       spec,
	}
	Expect(k8sClient.Create(ctx, settings)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })

	return settings
}

// classOf creates a class of the ECK controller that points to the settings
// called settings, registers its deletion, and returns it.
func classOf(settings string) *v1.SearchServerClass {
	GinkgoHelper()

	class := &v1.SearchServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "eckc-" + utilrand.String(8)},
		Spec: v1.SearchServerClassSpec{
			Controller: eck.ControllerName,
			ParametersRef: &v1.ClassParametersRef{
				Group: providersv1.GroupVersion.Group,
				Kind:  eck.SettingsKind,
				Name:  settings,
			},
		},
	}
	Expect(k8sClient.Create(ctx, class)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, class) })

	return class
}

// serverOnSettings creates settings with spec, a class that points to them,
// and a server of that class in a new namespace. It returns the server and
// the settings.
func serverOnSettings(spec providersv1.ECKSettingsSpec) (*v1.SearchServer, *providersv1.ECKSettings) {
	GinkgoHelper()

	settings := newSettings(spec)
	server := serverInNewNamespace(classOf(settings.Name).Name, func(*v1.SearchServerSpec) {})

	return server, settings
}

// newRelease creates a uniquely named CamundaRelease and registers its
// deletion. A non-empty version is the entry of the engine elasticsearch.
func newRelease(version string) *v1.CamundaRelease {
	GinkgoHelper()

	release := &v1.CamundaRelease{
		ObjectMeta: metav1.ObjectMeta{Name: "ssr-" + utilrand.String(8)},
		Spec:       v1.CamundaReleaseSpec{Version: "8.9.18"},
	}
	if version != "" {
		release.Spec.SearchServer = &v1.ReleaseSearchServerSpec{
			Versions: []v1.ReleaseSearchServerVersion{{Engine: v1.SearchEngineElasticsearch, Version: version}},
		}
	}
	Expect(k8sClient.Create(ctx, release)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, release) })

	return release
}

// updateServer applies mutate to the latest revision of server.
func updateServer(server *v1.SearchServer, mutate func(*v1.SearchServer)) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.SearchServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		mutate(&latest)
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// updateSettings applies mutate to the latest revision of settings.
func updateSettings(settings *providersv1.ECKSettings, mutate func(*providersv1.ECKSettings)) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest providersv1.ECKSettings
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(settings), &latest)).To(Succeed())
		mutate(&latest)
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// latestServer reads the reconciled server.
func latestServer(g Gomega, server *v1.SearchServer) *v1.SearchServer {
	var latest v1.SearchServer
	g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())

	return &latest
}

// conditionOf reads one condition of the reconciled server.
func conditionOf(server *v1.SearchServer, conditionType string) *metav1.Condition {
	GinkgoHelper()

	return meta.FindStatusCondition(latestServer(Default, server).Status.Conditions, conditionType)
}

// expectConditionReason waits until the condition of server carries the
// given status and reason, and returns it.
func expectConditionReason(
	server *v1.SearchServer,
	conditionType string,
	status metav1.ConditionStatus,
	reason string,
) *metav1.Condition {
	GinkgoHelper()

	var condition *metav1.Condition
	Eventually(func(g Gomega) {
		condition = meta.FindStatusCondition(latestServer(g, server).Status.Conditions, conditionType)
		g.Expect(condition).NotTo(BeNil(), conditionType)
		g.Expect(condition.Status).To(Equal(status), conditionType+": "+condition.Message)
		g.Expect(condition.Reason).To(Equal(reason), conditionType+": "+condition.Message)
	}, timeout, interval).Should(Succeed())

	return condition
}

// expectObservedGeneration waits until the status of server reports its
// current generation, so a reconcile has read the latest spec.
func expectObservedGeneration(server *v1.SearchServer) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		latest := latestServer(g, server)
		g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation))
	}, timeout, interval).Should(Succeed())
}

// fetchElasticsearch waits until the ECK resource of server satisfies match,
// and returns it.
func fetchElasticsearch(server *v1.SearchServer, match func(Gomega, *esv1.Elasticsearch)) *esv1.Elasticsearch {
	GinkgoHelper()

	var es esv1.Elasticsearch
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &es)).To(Succeed())
		match(g, &es)
	}, timeout, interval).Should(Succeed())

	return &es
}

// anyElasticsearch matches every ECK resource.
func anyElasticsearch(Gomega, *esv1.Elasticsearch) {}

// updateECKStatus writes the status of the ECK resource of server, stamped
// with its current generation so the wrapper trusts it. envtest runs no ECK
// operator, so the specs drive its health this way.
func updateECKStatus(server *v1.SearchServer, mutate func(*esv1.Elasticsearch)) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var es esv1.Elasticsearch
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &es)).To(Succeed())
		es.Status.ObservedGeneration = es.Generation
		mutate(&es)
		g.Expect(k8sClient.Status().Update(ctx, &es)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// makeHealthy reports green health and one ready node on the ECK resource of
// server.
func makeHealthy(server *v1.SearchServer) {
	GinkgoHelper()

	updateECKStatus(server, func(es *esv1.Elasticsearch) {
		es.Status.Health = esv1.ElasticsearchGreenHealth
		es.Status.AvailableNodes = 1
	})
}

// expectControlledBy asserts that obj carries a controller owner reference to
// server.
func expectControlledBy(obj client.Object, server *v1.SearchServer) {
	GinkgoHelper()

	controller := metav1.GetControllerOf(obj)
	Expect(controller).NotTo(BeNil())
	Expect(controller.Kind).To(Equal("SearchServer"))
	Expect(controller.Name).To(Equal(server.Name))
}
