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
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

// reasons are the reasons that a condition can carry at one point of a spec.
type reasons []string

// converging are the reasons of an ECK resource that ECK has not observed.
// The first reconcile sees Creating and a later one sees Updating, and envtest
// runs no ECK, so either one is valid.
var converging = reasons{string(component.AliveCreating), string(component.AliveUpdating)}

// fetchSearchConfig waits until the SearchConfig of server exists, and
// returns it.
func fetchSearchConfig(server *v1.SearchServer) *v1.SearchConfig {
	GinkgoHelper()

	var contract v1.SearchConfig
	key := client.ObjectKey{Namespace: server.Namespace, Name: server.Spec.SearchConfig}
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, key, &contract)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	return &contract
}

// expectReady waits until Ready of server carries the given status, one of
// the reasons called reason, and the message called message.
func expectReady(server *v1.SearchServer, status metav1.ConditionStatus, reason reasons, message string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		ready := meta.FindStatusCondition(latestServer(g, server).Status.Conditions, v1.ConditionReady)
		g.Expect(ready).NotTo(BeNil())
		g.Expect(ready.Status).To(Equal(status))
		g.Expect(ready.Reason).To(BeElementOf(reason))
		g.Expect(ready.Message).To(Equal(message))
	}, timeout, interval).Should(Succeed())
}

var _ = Describe("SearchServer controller", func() {
	It("publishes the ECK resource, the user Secret, and the SearchConfig", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})

		es := fetchElasticsearch(server, anyElasticsearch)
		Expect(es.Spec.Version).To(Equal(serverVersion))
		Expect(es.Spec.Auth.FileRealm).To(HaveLen(1))
		Expect(es.Spec.Auth.FileRealm[0].SecretName).To(Equal(server.Name + "-es-user"))
		Expect(es.Spec.NodeSets).To(HaveLen(1))
		Expect(es.Spec.NodeSets[0].Count).To(Equal(int32(1)), "instances defaults to 1")
		Expect(es.Spec.NodeSets[0].PodTemplate.Labels).To(HaveKeyWithValue(labels.SearchServerKey, server.Name))
		Expect(es.Spec.NodeSets[0].VolumeClaimTemplates).To(HaveLen(1))
		claim := es.Spec.NodeSets[0].VolumeClaimTemplates[0]
		Expect(claim.Name).To(Equal(eck.DataVolumeClaimName))
		Expect(claim.Spec.Resources.Requests[corev1.ResourceStorage]).To(Equal(resource.MustParse("1Gi")))
		expectControlledBy(es, server)

		var secret corev1.Secret
		Eventually(func(g Gomega) {
			key := client.ObjectKey{Namespace: server.Namespace, Name: server.Name + "-es-user"}
			g.Expect(k8sClient.Get(ctx, key, &secret)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Expect(secret.Data["username"]).To(Equal([]byte("camunda")))
		Expect(secret.Data["roles"]).To(Equal([]byte("camunda")))
		Expect(secret.Data["password"]).To(HaveLen(32))
		expectControlledBy(&secret, server)

		contract := fetchSearchConfig(server)
		Expect(contract.Spec.Engine).To(Equal(v1.SearchEngineElasticsearch))
		Expect(contract.Spec.Endpoint).To(Equal(
			"https://" + server.Name + "-es-http." + server.Namespace + ".svc:9200",
		))
		Expect(contract.Spec.CredentialsSecretRef).To(Equal(v1.LocalCredentialsSecretRef{
			Name:        server.Name + "-es-user",
			UsernameKey: "username", PasswordKey: "password",
		}))
		Expect(contract.Spec.CASecretRef).To(Equal(&v1.LocalSecretKeyRef{
			Name: server.Name + "-es-http-certs-public", Key: "ca.crt",
		}))
		expectControlledBy(contract, server)

		By("leaving status.provider unset")
		Eventually(func(g Gomega) {
			latest := latestServer(g, server)
			g.Expect(latest.Status.Version).To(Equal(serverVersion))
			g.Expect(latest.Status.Provider).To(BeNil())
		}, timeout, interval).Should(Succeed())
	})

	It("mirrors ECK health onto Ready", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})
		fetchElasticsearch(server, anyElasticsearch)

		updateECKStatus(server, func(es *esv1.Elasticsearch) {
			es.Status.Health = esv1.ElasticsearchGreenHealth
			es.Status.AvailableNodes = 0
		})
		expectReady(
			server, metav1.ConditionFalse, converging,
			"elasticsearch: Elasticsearch reports green health, and no Elasticsearch pod is Ready yet",
		)

		makeHealthy(server)
		Eventually(func(g Gomega) {
			ready := meta.FindStatusCondition(latestServer(g, server).Status.Conditions, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionTrue))
			g.Expect(ready.Reason).To(Equal(v1.ReasonHealthy))
		}, timeout, interval).Should(Succeed())

		updateECKStatus(server, func(es *esv1.Elasticsearch) {
			es.Status.Health = esv1.ElasticsearchRedHealth
		})
		expectReady(
			server, metav1.ConditionFalse, reasons{string(component.AliveFailing)},
			"elasticsearch: Elasticsearch reports red health",
		)
	})

	It("regenerates the password when the credentials Secret is deleted", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})

		key := client.ObjectKey{Namespace: server.Namespace, Name: eck.UserSecretName(server)}
		var secret corev1.Secret
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, key, &secret)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		oldPassword := string(secret.Data["password"])

		Expect(k8sClient.Delete(ctx, &secret)).To(Succeed())

		Eventually(func(g Gomega) {
			var recreated corev1.Secret
			g.Expect(k8sClient.Get(ctx, key, &recreated)).To(Succeed())
			g.Expect(recreated.UID).NotTo(Equal(secret.UID))
			g.Expect(recreated.Data["password"]).To(HaveLen(32))
			g.Expect(string(recreated.Data["password"])).NotTo(Equal(oldPassword))
		}, timeout, interval).Should(Succeed())

		Expect(fetchSearchConfig(server).Spec.CredentialsSecretRef.Name).To(Equal(key.Name))
	})

	It("deploys the exporter while serviceMonitor.enabled is true in the settings and removes it when false", func() {
		server, settings := serverOnSettings(providersv1.ECKSettingsSpec{
			Monitoring: &providersv1.MonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true}},
		})
		exporterKey := client.ObjectKey{Namespace: server.Namespace, Name: server.Name + "-es-exporter"}
		metricsKey := client.ObjectKey{Namespace: server.Namespace, Name: server.Name + "-es-metrics"}

		var exporter appsv1.Deployment
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, exporterKey, &exporter)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectControlledBy(&exporter, server)
		container := exporter.Spec.Template.Spec.Containers[0]
		Expect(container.Image).To(Equal(eck.DefaultExporterImage))
		Expect(container.Args).To(ContainElement(
			"--es.uri=https://" + server.Name + "-es-http." + server.Namespace + ".svc:9200",
		))

		// One reconcile applies the Deployment and then the Service, so the
		// Service can still be missing when the Deployment shows up.
		var metrics corev1.Service
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, metricsKey, &metrics)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectControlledBy(&metrics, server)

		By("turning the ServiceMonitor off in the settings")
		updateSettings(settings, func(s *providersv1.ECKSettings) {
			s.Spec.Monitoring.ServiceMonitor.Enabled = false
		})

		Eventually(func(g Gomega) {
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, exporterKey, &appsv1.Deployment{}))).To(BeTrue())
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, metricsKey, &corev1.Service{}))).To(BeTrue())

			conditions := latestServer(g, server).Status.Conditions
			metricsReady := meta.FindStatusCondition(conditions, v1.ConditionMetricsReady)
			g.Expect(metricsReady).NotTo(BeNil())
			g.Expect(metricsReady.Reason).To(Equal(string(component.Disabled)))
			ready := meta.FindStatusCondition(conditions, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).NotTo(Equal(string(component.Disabled)))
		}, timeout, interval).Should(Succeed())
	})

	It("carries a change of the settings to the pods at the next reconcile", func() {
		server, settings := serverOnSettings(providersv1.ECKSettingsSpec{})
		fetchElasticsearch(server, anyElasticsearch)

		updateSettings(settings, func(s *providersv1.ECKSettings) {
			s.Spec.PodLabels = map[string]string{"team": "search"}
		})

		fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(es.Spec.NodeSets[0].PodTemplate.Labels).To(HaveKeyWithValue("team", "search"))
		})
	})

	It("renders the retaining volume policy when the settings say Retain", func() {
		server, _ := serverOnSettings(providersv1.ECKSettingsSpec{
			PersistentVolumeClaimRetentionPolicy: &v1.PersistentVolumeClaimRetentionPolicy{
				WhenDeleted: v1.RetainPersistentVolumeClaimRetentionPolicyType,
			},
		})

		fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(es.Spec.VolumeClaimDeletePolicy).To(Equal(esv1.DeleteOnScaledownOnlyPolicy))
		})
	})

	It("records the reconciled generation", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})
		expectObservedGeneration(server)

		updateServer(server, func(s *v1.SearchServer) { s.Spec.Instances = new(int32(2)) })
		Expect(latestServer(Default, server).Generation).To(BeNumerically(">", 1))

		expectObservedGeneration(server)
	})
})
