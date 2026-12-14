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
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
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

// createDataClaim creates the data claim of server with the given ordinal, as
// ECK names and labels it, bound with the given capacity, and deletes it when
// the spec ends. envtest runs no ECK and no volume binder, so the spec writes
// the claim and its status itself.
func createDataClaim(server *v1.SearchServer, ordinal, capacity string) *corev1.PersistentVolumeClaim {
	GinkgoHelper()

	claim := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      eck.DataVolumeClaimName + "-" + server.Name + "-es-" + eck.NodeSetName + "-" + ordinal,
			Namespace: server.Namespace,
			Labels:    map[string]string{eck.ECKClusterNameLabel: server.Name},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(capacity)},
			},
		},
	}
	Expect(k8sClient.Create(ctx, claim)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, claim) })

	claim.Status.Capacity = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(capacity)}
	claim.Status.Phase = corev1.ClaimBound
	Expect(k8sClient.Status().Update(ctx, claim)).To(Succeed())

	return claim
}

// countEvents returns how many times an event with the reason called reason
// was recorded for server. The recorder folds repeats of one event into one
// object and counts them in its series.
func countEvents(g Gomega, server *v1.SearchServer, reason string) int32 {
	var recorded corev1.EventList
	g.Expect(k8sClient.List(ctx, &recorded, client.InNamespace(server.Namespace))).To(Succeed())

	var count int32
	for _, event := range recorded.Items {
		if event.Reason != reason || event.InvolvedObject.Name != server.Name {
			continue
		}
		times := max(event.Count, 1)
		if event.Series != nil {
			times = max(times, event.Series.Count)
		}
		count += times
	}

	return count
}

// expectEventCount waits until server has count events with the reason
// called reason, and checks that no more arrive.
func expectEventCount(server *v1.SearchServer, reason string, count int32) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		g.Expect(countEvents(g, server, reason)).To(Equal(count))
	}, timeout, interval).Should(Succeed())
	Consistently(func(g Gomega) {
		g.Expect(countEvents(g, server, reason)).To(Equal(count))
	}, 2*time.Second, interval).Should(Succeed())
}

// expectWarning waits until server has a Warning event with the reason
// called reason and the message called message.
func expectWarning(server *v1.SearchServer, reason, message string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var recorded corev1.EventList
		g.Expect(k8sClient.List(ctx, &recorded, client.InNamespace(server.Namespace))).To(Succeed())
		g.Expect(recorded.Items).To(ContainElement(SatisfyAll(
			HaveField("Reason", reason),
			HaveField("InvolvedObject.Name", server.Name),
			HaveField("Type", corev1.EventTypeWarning),
			HaveField("Message", message),
		)))
	}, timeout, interval).Should(Succeed())
}

// reconcileAgain changes the instance count of server and waits until status
// reports that generation, so one more reconcile has run.
func reconcileAgain(server *v1.SearchServer) {
	GinkgoHelper()

	updateServer(server, func(s *v1.SearchServer) {
		s.Spec.Instances = new(ptr.Deref(s.Spec.Instances, 1) + 1)
	})
	expectObservedGeneration(server)
}

// setSuspend sets spec.suspend of server.
func setSuspend(server *v1.SearchServer, suspend bool) {
	GinkgoHelper()

	updateServer(server, func(s *v1.SearchServer) { s.Spec.Suspend = suspend })
}

// expectRetainingPolicy waits until the ECK resource of server keeps its
// volumes on deletion. A suspension switches the policy before it deletes
// the resource.
func expectRetainingPolicy(server *v1.SearchServer) {
	GinkgoHelper()

	fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
		g.Expect(es.Spec.VolumeClaimDeletePolicy).To(Equal(esv1.DeleteOnScaledownOnlyPolicy))
	})
}

// suspendUntilDeleted suspends server and waits until its ECK resource is
// gone. ECK deletes the resource only once it has observed the retaining
// policy, and envtest runs no ECK, so the spec stamps the observed
// generation. envtest also runs no garbage collector, so a Get that finds no
// resource proves the delete of the controller.
func suspendUntilDeleted(server *v1.SearchServer) {
	GinkgoHelper()

	setSuspend(server, true)
	expectRetainingPolicy(server)
	updateECKStatus(server, func(es *esv1.Elasticsearch) {
		es.Status.Phase = esv1.ElasticsearchReadyPhase
	})

	Eventually(func(g Gomega) {
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &esv1.Elasticsearch{})
		g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "the ECK resource must be deleted on suspension")
	}, timeout, interval).Should(Succeed())
}

// dataClaimOf returns the data volume claim template of es.
func dataClaimOf(es *esv1.Elasticsearch) corev1.PersistentVolumeClaimSpec {
	return es.Spec.NodeSets[0].VolumeClaimTemplates[0].Spec
}

// expectClaimSize waits until the data claim of the ECK resource of server
// requests size.
func expectClaimSize(server *v1.SearchServer, size string) {
	GinkgoHelper()

	fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
		g.Expect(dataClaimOf(es).Resources.Requests[corev1.ResourceStorage]).To(Equal(resource.MustParse(size)))
	})
}

// expectRequestedStorageSize waits until the ECK resource of server carries
// size as its requested storage size.
func expectRequestedStorageSize(server *v1.SearchServer, size string) {
	GinkgoHelper()

	fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
		g.Expect(es.Annotations).To(HaveKeyWithValue(eck.RequestedStorageSizeAnnotation, size))
	})
}

// expectRequestedStorageClass waits until the ECK resource of server carries
// class as its requested StorageClass, or no requested class for nil.
func expectRequestedStorageClass(server *v1.SearchServer, class *string) {
	GinkgoHelper()

	fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
		if class == nil {
			g.Expect(es.Annotations).NotTo(HaveKey(eck.RequestedStorageClassAnnotation))
			return
		}
		g.Expect(es.Annotations).To(HaveKeyWithValue(eck.RequestedStorageClassAnnotation, *class))
	})
}

var _ = Describe("SearchServer data volumes", func() {
	It("keeps a data volume that grew beyond storage.size and records StorageShrinkIgnored", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})
		expectRequestedStorageSize(server, "1Gi")

		By("keeping the size of a data volume that grew outside the spec")
		createDataClaim(server, "0", "2Gi")
		expectClaimSize(server, "2Gi")

		By("raising storage.size to a size below the volume")
		updateServer(server, func(s *v1.SearchServer) {
			s.Spec.Storage.Size = new(resource.MustParse("1536Mi"))
		})
		expectWarning(
			server, eventReasonStorageShrinkIgnored,
			"storage.size 1536Mi is below the size 2Gi of the existing data volume. The volume keeps 2Gi, "+
				"because an Elasticsearch data volume cannot become smaller",
		)
		expectRequestedStorageSize(server, "1536Mi")
		expectClaimSize(server, "2Gi")

		By("recording nothing more for the same size")
		reconcileAgain(server)
		expectEventCount(server, eventReasonStorageShrinkIgnored, 1)

		By("recording a new event for another size")
		updateServer(server, func(s *v1.SearchServer) {
			s.Spec.Storage.Size = new(resource.MustParse("1792Mi"))
		})
		expectEventCount(server, eventReasonStorageShrinkIgnored, 2)
		expectClaimSize(server, "2Gi")
	})

	It("keeps the class of the data claim when the settings change it and records StorageClassChangeIgnored", func() {
		server, settings := serverOnSettings(providersv1.ECKSettingsSpec{StorageClassName: new("class-a")})
		applied := fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(dataClaimOf(es).StorageClassName).To(Equal(new("class-a")))
		})

		expectKeptClass := func(events int32) {
			GinkgoHelper()
			Consistently(func(g Gomega) {
				var es esv1.Elasticsearch
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &es)).To(Succeed())
				g.Expect(dataClaimOf(&es).StorageClassName).To(Equal(dataClaimOf(applied).StorageClassName))
			}, 2*time.Second, interval).Should(Succeed())
			expectEventCount(server, eventReasonStorageClassChangeIgnored, events)
		}

		By("changing the class in the settings: the claim keeps its class, with one event")
		updateSettings(settings, func(s *providersv1.ECKSettings) { s.Spec.StorageClassName = new("class-b") })
		expectWarning(
			server, eventReasonStorageClassChangeIgnored,
			`The StorageClass "class-b" is not applied. The data volume claim of the Elasticsearch resource `+
				`keeps the StorageClass "class-a", because ECK cannot change it`,
		)
		expectRequestedStorageClass(server, new("class-b"))
		reconcileAgain(server)
		expectKeptClass(1)

		By("removing the class from the settings: the annotation goes, with one more event")
		updateSettings(settings, func(s *providersv1.ECKSettings) { s.Spec.StorageClassName = nil })
		expectRequestedStorageClass(server, nil)
		reconcileAgain(server)
		expectKeptClass(2)
	})

	It("gives a suspended server the new StorageClass on resume", func() {
		server, settings := serverOnSettings(providersv1.ECKSettingsSpec{StorageClassName: new("class-a")})
		fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(dataClaimOf(es).StorageClassName).To(Equal(new("class-a")))
		})

		suspendUntilDeleted(server)
		updateSettings(settings, func(s *providersv1.ECKSettings) { s.Spec.StorageClassName = new("class-b") })
		setSuspend(server, false)

		fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(dataClaimOf(es).StorageClassName).To(Equal(new("class-b")))
		})
		expectRequestedStorageClass(server, new("class-b"))
		expectEventCount(server, eventReasonStorageClassChangeIgnored, 0)
	})

	It("suspends by deleting the ECK resource with retained volumes, and recreates it on resume", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})
		es := fetchElasticsearch(server, anyElasticsearch)
		// The default retention policy deletes the volumes with the server.
		Expect(es.Spec.VolumeClaimDeletePolicy).To(Equal(esv1.DeleteOnScaledownAndClusterDeletionPolicy))
		claim := createDataClaim(server, "0", "1Gi")

		suspendUntilDeleted(server)

		// Suspended is Ready True: the server is in its desired state.
		Eventually(func(g Gomega) {
			ready := meta.FindStatusCondition(latestServer(g, server).Status.Conditions, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionTrue))
			g.Expect(ready.Reason).To(Equal(string(component.Suspended)))
			g.Expect(ready.Message).To(HavePrefix("elasticsearch: "))
		}, timeout, interval).Should(Succeed())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(claim), &corev1.PersistentVolumeClaim{})).To(Succeed())

		setSuspend(server, false)

		// ECK attaches the retained volumes again by name.
		fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(es.Spec.VolumeClaimDeletePolicy).To(Equal(esv1.DeleteOnScaledownAndClusterDeletionPolicy))
		})
		expectClaimSize(server, "1Gi")
	})

	It("records a shrink during a suspension that is cancelled before the delete", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})
		expectRequestedStorageSize(server, "1Gi")
		createDataClaim(server, "0", "4Gi")
		expectClaimSize(server, "4Gi")

		// The spec stamps no ECK status, so the suspension never reaches the
		// delete and the ECK resource stays.
		setSuspend(server, true)
		expectRetainingPolicy(server)
		updateServer(server, func(s *v1.SearchServer) {
			s.Spec.Storage.Size = new(resource.MustParse("2Gi"))
		})
		expectObservedGeneration(server)
		Consistently(func(g Gomega) {
			var es esv1.Elasticsearch
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &es)).To(Succeed())
			g.Expect(es.Annotations).To(HaveKeyWithValue(eck.RequestedStorageSizeAnnotation, "1Gi"))
			g.Expect(countEvents(g, server, eventReasonStorageShrinkIgnored)).To(BeZero())
		}, 2*time.Second, interval).Should(Succeed())

		setSuspend(server, false)
		expectRequestedStorageSize(server, "2Gi")
		expectClaimSize(server, "4Gi")
		reconcileAgain(server)
		expectEventCount(server, eventReasonStorageShrinkIgnored, 1)
	})

	It("reports every bound data volume with its capacity in status.volumes, sorted by name", func() {
		server := serverInNewNamespace(eck.ShippedClass, func(*v1.SearchServerSpec) {})
		fetchElasticsearch(server, anyElasticsearch)

		expectVolumes := func(want ...v1.VolumeStatus) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				volumes := latestServer(g, server).Status.Volumes
				g.Expect(volumes).To(HaveLen(len(want)))
				for i := range want {
					g.Expect(volumes[i].Name).To(Equal(want[i].Name))
					g.Expect(volumes[i].Capacity.Cmp(want[i].Capacity)).To(BeZero(), want[i].Name)
				}
			}, timeout, interval).Should(Succeed())
		}

		// Before any claim reports a capacity, nothing is listed.
		expectVolumes()

		// The claims grow apart, and the later claim sorts first.
		claim1 := createDataClaim(server, "1", "1Gi")
		expectVolumes(v1.VolumeStatus{Name: claim1.Name, Capacity: resource.MustParse("1Gi")})

		claim0 := createDataClaim(server, "0", "2Gi")
		expectVolumes(
			v1.VolumeStatus{Name: claim0.Name, Capacity: resource.MustParse("2Gi")},
			v1.VolumeStatus{Name: claim1.Name, Capacity: resource.MustParse("1Gi")},
		)
	})
})
