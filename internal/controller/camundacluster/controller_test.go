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

package camundacluster

import (
	"maps"
	"slices"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	storagev1 "k8s.io/api/storage/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

// lowerVersion is one patch below the version that newCluster sets, so a spec
// can ask for a version that the brokers already run past. The operator runs
// no cluster on retainedVersion, so only a broker claim that a spec stamps by
// hand carries it. skippedVersion is two minors above retainedVersion, so it
// skips 8.9.
const (
	runningVersion  = "8.9.9"
	lowerVersion    = "8.9.8"
	retainedVersion = "8.8.9"
	skippedVersion  = "8.10.13"
)

// newNamespace creates a uniquely named Namespace and registers its deletion.
func newNamespace() string {
	GinkgoHelper()
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "cc-ns-" + utilrand.String(8)}}
	Expect(k8sClient.Create(ctx, ns)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, ns) })
	return ns.Name
}

// createPlatformConfig creates the basic-auth platform config fixture and
// registers its deletion.
func createPlatformConfig() *v1.CamundaPlatformConfig {
	GinkgoHelper()
	cfg := newCamundaPlatformConfigBasic()
	Expect(k8sClient.Create(ctx, cfg)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, cfg) })
	return cfg
}

// createSecret creates a Secret with the given string data and registers its
// deletion.
func createSecret(namespace, name string, data map[string]string) *corev1.Secret {
	GinkgoHelper()
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		StringData: data,
	}
	Expect(k8sClient.Create(ctx, secret)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, secret) })
	return secret
}

// createSearchConfig creates the Elasticsearch SearchConfig fixture in
// namespace, with its credentials Secret when withCredentials is set.
func createSearchConfig(namespace string, withCredentials bool) *v1.SearchConfig {
	GinkgoHelper()
	search := newSearchConfig(namespace)
	Expect(k8sClient.Create(ctx, search)).To(Succeed())
	if withCredentials {
		createSecret(namespace, search.Spec.CredentialsSecretRef.Name, map[string]string{
			"username": "camunda", "password": "es-password",
		})
	}
	return search
}

// newCluster returns a minimal cluster in namespace that references cfg and
// stores its data in contract, a SearchConfig or a DatabaseConfig. It is not
// created.
func newCluster(namespace string, cfg *v1.CamundaPlatformConfig, contract client.Object) *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "cc-" + utilrand.String(8), Namespace: namespace},
		Spec: v1.CamundaClusterSpec{
			PlatformConfigRef: cfg.Name,
			Version:           runningVersion,
			Storage:           storageOf(contract),
		},
	}
}

// storageOf returns the storage field that names contract.
func storageOf(contract client.Object) *v1.ClusterStorage {
	if _, ok := contract.(*v1.DatabaseConfig); ok {
		return &v1.ClusterStorage{Database: contract.GetName()}
	}
	return &v1.ClusterStorage{Search: contract.GetName()}
}

// createCluster creates cluster and registers its deletion. The cleanup
// waits for the object to go: a cluster whose rotation keeps failing
// requeues on a timer for as long as it exists, and a spec must not run
// beside the reconciles of the one before it. The delete is checked, so a
// cleanup that cannot remove the cluster fails its spec instead of leaving
// it running for the rest of the suite.
func createCluster(cluster *v1.CamundaCluster) {
	GinkgoHelper()
	Expect(k8sClient.Create(ctx, cluster)).To(Succeed())
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, cluster))).To(Succeed())
		Eventually(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &v1.CamundaCluster{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "the cluster is still reconciling")
		}, timeout, interval).Should(Succeed())
	})
}

// createDefaultCluster creates a platform config, a SearchConfig with credentials,
// and a minimal cluster in a fresh namespace.
func createDefaultCluster() *v1.CamundaCluster {
	GinkgoHelper()
	ns := newNamespace()
	cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
	createCluster(cluster)
	return cluster
}

// updateCluster applies mutate to the latest revision of cluster, retrying on
// conflicts.
func updateCluster(cluster *v1.CamundaCluster, mutate func(*v1.CamundaCluster)) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.CamundaCluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		mutate(&latest)
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// expectReady polls until the Ready condition of cluster has the given status
// and its reason and message match.
func expectReady(cluster *v1.CamundaCluster, status metav1.ConditionStatus, reason, message types.GomegaMatcher) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.CamundaCluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		ready := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionReady)
		g.Expect(ready).NotTo(BeNil())
		g.Expect(ready.Status).To(Equal(status))
		g.Expect(ready.Reason).To(reason)
		g.Expect(ready.Message).To(message)
	}, timeout, interval).Should(Succeed())
}

// expectCondition polls until the condition of the given type on cluster has
// a reason that matches.
func expectCondition(cluster *v1.CamundaCluster, conditionType string, reason types.GomegaMatcher) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.CamundaCluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		cond := meta.FindStatusCondition(latest.Status.Conditions, conditionType)
		g.Expect(cond).NotTo(BeNil())
		g.Expect(cond.Reason).To(reason)
	}, timeout, interval).Should(Succeed())
}

// fetchStatefulSet polls until the StatefulSet exists and returns it.
func fetchStatefulSet(key client.ObjectKey) *appsv1.StatefulSet {
	GinkgoHelper()
	var sts appsv1.StatefulSet
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, key, &sts)).To(Succeed())
	}, timeout, interval).Should(Succeed())
	return &sts
}

// fetchDeployment polls until the Deployment exists and returns it.
func fetchDeployment(key client.ObjectKey) *appsv1.Deployment {
	GinkgoHelper()
	var deployment appsv1.Deployment
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, key, &deployment)).To(Succeed())
	}, timeout, interval).Should(Succeed())
	return &deployment
}

// stampStatefulSetReady writes the status a StatefulSet controller would
// write when every replica is ready. envtest runs no such controller.
func stampStatefulSetReady(key client.ObjectKey) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var sts appsv1.StatefulSet
		g.Expect(k8sClient.Get(ctx, key, &sts)).To(Succeed())
		replicas := *sts.Spec.Replicas
		sts.Status.ObservedGeneration = sts.Generation
		sts.Status.Replicas = replicas
		sts.Status.ReadyReplicas = replicas
		sts.Status.UpdatedReplicas = replicas
		sts.Status.CurrentReplicas = replicas
		sts.Status.AvailableReplicas = replicas
		g.Expect(k8sClient.Status().Update(ctx, &sts)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// expectHealthyOnceWorkloadsAreReady stamps the workloads of cluster ready
// until the cluster reports Ready Healthy. A cluster can apply its workloads
// again after a stamp, and nothing in envtest observes that apply.
func expectHealthyOnceWorkloadsAreReady(cluster *v1.CamundaCluster) {
	GinkgoHelper()
	zeebeKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}
	gatewayKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-gateway"}
	Eventually(func(g Gomega) {
		stampStatefulSetReady(zeebeKey)
		stampDeploymentReady(gatewayKey)
		var latest v1.CamundaCluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		ready := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionReady)
		g.Expect(ready).NotTo(BeNil())
		g.Expect(ready.Status).To(Equal(metav1.ConditionTrue))
		g.Expect(ready.Reason).To(Equal(v1.ReasonHealthy))
	}, timeout, interval).Should(Succeed())
}

// stampDeploymentReady writes the status a Deployment controller would write
// when every replica is ready.
func stampDeploymentReady(key client.ObjectKey) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var deployment appsv1.Deployment
		g.Expect(k8sClient.Get(ctx, key, &deployment)).To(Succeed())
		replicas := *deployment.Spec.Replicas
		deployment.Status.ObservedGeneration = deployment.Generation
		deployment.Status.Replicas = replicas
		deployment.Status.ReadyReplicas = replicas
		deployment.Status.UpdatedReplicas = replicas
		deployment.Status.AvailableReplicas = replicas
		g.Expect(k8sClient.Status().Update(ctx, &deployment)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// expectControlledBy asserts that obj carries a controller owner reference to
// cluster.
func expectControlledBy(obj client.Object, cluster *v1.CamundaCluster) {
	GinkgoHelper()
	controller := metav1.GetControllerOf(obj)
	Expect(controller).NotTo(BeNil())
	Expect(controller.Kind).To(Equal("CamundaCluster"))
	Expect(controller.Name).To(Equal(cluster.Name))
}

// expectEvent polls until an event with the given reason and type exists for
// cluster. Every extra matcher must match that same event.
func expectEvent(
	cluster *v1.CamundaCluster,
	reason, eventType string,
	extra ...types.GomegaMatcher,
) {
	GinkgoHelper()
	matchers := append([]types.GomegaMatcher{
		HaveField("Reason", reason),
		HaveField("InvolvedObject.Name", cluster.Name),
		HaveField("Type", eventType),
	}, extra...)

	Eventually(func(g Gomega) {
		var events corev1.EventList
		g.Expect(k8sClient.List(ctx, &events, client.InNamespace(cluster.Namespace))).To(Succeed())
		g.Expect(events.Items).To(ContainElement(SatisfyAll(matchers...)))
	}, timeout, interval).Should(Succeed())
}

// countEvents returns how many times an event with reason was recorded for
// cluster. The recorder folds repeats of one event into one object and
// counts them in its series.
func countEvents(g Gomega, cluster *v1.CamundaCluster, reason string) int32 {
	GinkgoHelper()
	var events corev1.EventList
	g.Expect(k8sClient.List(ctx, &events, client.InNamespace(cluster.Namespace))).To(Succeed())
	var count int32
	for _, event := range events.Items {
		if event.Reason != reason || event.InvolvedObject.Name != cluster.Name {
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

// configHash polls until the zeebe StatefulSet of cluster carries a config
// hash that differs from previous, and returns it.
func configHash(cluster *v1.CamundaCluster, previous string) string {
	GinkgoHelper()
	var hash string
	Eventually(func(g Gomega) {
		var sts appsv1.StatefulSet
		g.Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}, &sts,
		)).To(Succeed())
		hash = sts.Spec.Template.Annotations[components.ConfigHashAnnotation]
		g.Expect(hash).NotTo(BeEmpty())
		g.Expect(hash).NotTo(Equal(previous))
	}, timeout, interval).Should(Succeed())
	return hash
}

// zeebeContainer returns the camunda container of the zeebe StatefulSet.
func zeebeContainer(cluster *v1.CamundaCluster) corev1.Container {
	GinkgoHelper()
	return fetchStatefulSet(
		client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"},
	).Spec.Template.Spec.Containers[0]
}

// secretKeyRef returns the Secret reference of the named variable of
// container, or nil.
func secretKeyRef(container corev1.Container, name string) *corev1.SecretKeySelector {
	for _, e := range container.Env {
		if e.Name == name && e.ValueFrom != nil {
			return e.ValueFrom.SecretKeyRef
		}
	}
	return nil
}

// createExpandableStorageClass creates a StorageClass that allows volume
// expansion and registers its deletion. The resize admission of the API
// server accepts a claim growth only for such a class.
func createExpandableStorageClass() *storagev1.StorageClass {
	GinkgoHelper()
	sc := &storagev1.StorageClass{
		ObjectMeta:           metav1.ObjectMeta{Name: "sc-" + utilrand.String(8)},
		Provisioner:          "test.camunda.io/none",
		AllowVolumeExpansion: new(true),
	}
	Expect(k8sClient.Create(ctx, sc)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, sc) })
	return sc
}

// createBoundBrokerClaim creates a broker claim of cluster with the given
// size, bound with the same capacity, as the StatefulSet controller and a
// provisioner would have left it. envtest runs neither.
func createBoundBrokerClaim(
	cluster *v1.CamundaCluster,
	ordinal, storageClass, size string,
) *corev1.PersistentVolumeClaim {
	GinkgoHelper()
	claim := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      components.DataVolumeName + "-" + cluster.Name + "-zeebe-" + ordinal,
			Namespace: cluster.Namespace,
			Labels:    components.BrokerClaimSelector(cluster),
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			StorageClassName: new(storageClass),
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(size)},
			},
		},
	}
	Expect(k8sClient.Create(ctx, claim)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, claim) })
	stampClaimCapacity(claim, size)
	return claim
}

// createRetainedBrokerClaim creates a bound broker claim of cluster that
// carries the broker version stamp of version, as the claims of a deleted
// cluster on retained volumes carry it. cluster need not exist yet.
func createRetainedBrokerClaim(cluster *v1.CamundaCluster, version string) {
	GinkgoHelper()
	claim := createBoundBrokerClaim(cluster, "0", createExpandableStorageClass().Name, "1Gi")
	Eventually(func(g Gomega) {
		var latest corev1.PersistentVolumeClaim
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(claim), &latest)).To(Succeed())
		if latest.Annotations == nil {
			latest.Annotations = map[string]string{}
		}
		latest.Annotations[components.BrokerVersionAnnotation] = version
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// stampClaimCapacity marks claim bound with the given capacity.
func stampClaimCapacity(claim *corev1.PersistentVolumeClaim, capacity string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest corev1.PersistentVolumeClaim
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(claim), &latest)).To(Succeed())
		latest.Status.Phase = corev1.ClaimBound
		latest.Status.Capacity = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(capacity)}
		g.Expect(k8sClient.Status().Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// expectVolumes polls until status.volumes of cluster lists exactly the
// given claim names with the given capacities, in name order.
func expectVolumes(cluster *v1.CamundaCluster, want map[string]string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.CamundaCluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		g.Expect(latest.Status.Volumes).To(HaveLen(len(want)))
		for i, volume := range latest.Status.Volumes {
			g.Expect(volume.Name).To(Equal(slices.Sorted(maps.Keys(want))[i]))
			g.Expect(volume.Capacity.Cmp(resource.MustParse(want[volume.Name]))).To(BeZero(), volume.Name)
		}
	}, timeout, interval).Should(Succeed())
}

// claimTemplateSize returns the storage request of the data volume claim
// template of sts.
func claimTemplateSize(sts *appsv1.StatefulSet) resource.Quantity {
	return sts.Spec.VolumeClaimTemplates[0].Spec.Resources.Requests[corev1.ResourceStorage]
}

// claimTemplateClass returns the storage class of the data claim template of
// sts.
func claimTemplateClass(sts *appsv1.StatefulSet) *string {
	return sts.Spec.VolumeClaimTemplates[0].Spec.StorageClassName
}

// expectRequestedStorageClass polls until the StatefulSet under key carries
// class as its requested storage class.
func expectRequestedStorageClass(key client.ObjectKey, class string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var sts appsv1.StatefulSet
		g.Expect(k8sClient.Get(ctx, key, &sts)).To(Succeed())
		g.Expect(sts.Annotations).To(HaveKeyWithValue(components.RequestedStorageClassAnnotation, class))
	}, timeout, interval).Should(Succeed())
}

// updatePresetStorageSize sets the zeebe storageSize of preset.
func updatePresetStorageSize(preset *v1.CamundaClusterPreset, size string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.CamundaClusterPreset
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(preset), &latest)).To(Succeed())
		latest.Spec.Cluster.Zeebe.StorageSize = new(resource.MustParse(size))
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// envValue returns the plain value of the named variable of container.
func envValue(container corev1.Container, name string) string {
	for _, e := range container.Env {
		if e.Name == name {
			return e.Value
		}
	}
	return ""
}

var _ = Describe("CamundaCluster controller", func() {
	It("renders the default topology, mirrors workload readiness onto per-process conditions and Ready", func() {
		cluster := createDefaultCluster()
		zeebeKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}
		gatewayKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-gateway"}

		sts := fetchStatefulSet(zeebeKey)
		expectControlledBy(sts, cluster)
		Expect(sts.Labels).To(HaveKeyWithValue(labels.ClusterKey, cluster.Name))
		Expect(sts.Labels).To(HaveKeyWithValue(labels.ComponentKey, components.ComponentZeebe))
		Expect(*sts.Spec.Replicas).To(Equal(int32(1)))
		Expect(sts.Spec.Template.Annotations).To(HaveKey(components.ConfigHashAnnotation))
		Expect(sts.Spec.Template.Spec.Containers).To(HaveLen(1))
		container := sts.Spec.Template.Spec.Containers[0]
		Expect(container.Name).To(Equal("camunda"))
		Expect(container.Image).To(Equal("camunda/camunda:8.9.9"))
		Expect(envValue(container, "SPRING_PROFILES_ACTIVE")).To(Equal("broker,consolidated-auth"))

		deployment := fetchDeployment(gatewayKey)
		expectControlledBy(deployment, cluster)
		Expect(deployment.Labels).To(HaveKeyWithValue(labels.ComponentKey, components.ComponentGateway))

		var zeebeService, gatewayService corev1.Service
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, zeebeKey, &zeebeService)).To(Succeed())
			g.Expect(k8sClient.Get(ctx, gatewayKey, &gatewayService)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Expect(zeebeService.Spec.ClusterIP).To(Equal(corev1.ClusterIPNone))
		expectControlledBy(&gatewayService, cluster)

		var admin corev1.Secret
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-camunda-admin"}, &admin,
			)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectControlledBy(&admin, cluster)
		Expect(admin.Data["username"]).To(Equal([]byte("admin")))
		Expect(admin.Data["password"]).To(HaveLen(32))

		expectCondition(cluster, v1.ConditionZeebeReady, Not(Equal(v1.ReasonHealthy)))
		expectCondition(cluster, v1.ConditionGatewayReady, Not(Equal(v1.ReasonHealthy)))
		// No referenced Secret lives outside the namespace, so the mirrored
		// Secrets component is disabled and stays out of Ready.
		expectCondition(cluster, v1.ConditionMirroredSecretsReady, Equal(string(component.Disabled)))
		expectReady(cluster, metav1.ConditionFalse, Not(Equal(v1.ReasonHealthy)), Not(BeEmpty()))

		stampStatefulSetReady(zeebeKey)
		expectCondition(cluster, v1.ConditionZeebeReady, Equal(v1.ReasonHealthy))
		expectReady(cluster, metav1.ConditionFalse, Not(Equal(v1.ReasonHealthy)), HavePrefix("gateway: "))

		stampDeploymentReady(gatewayKey)
		expectCondition(cluster, v1.ConditionGatewayReady, Equal(v1.ReasonHealthy))
		expectReady(cluster, metav1.ConditionTrue, Equal(v1.ReasonHealthy), Not(BeEmpty()))
	})

	It(
		"reports InvalidReference for a missing preset, platform config, SearchConfig, DatabaseConfig, DatabaseServerConfig, ObjectStorageConfig",
		func() {
			ns := newNamespace()
			cfg := createPlatformConfig()
			search := createSearchConfig(ns, true)
			missing := "missing-" + utilrand.String(8)

			dbConfig := newDatabaseConfig()
			dbConfig.Namespace = ns
			dbConfig.Spec.ServerRef = missing
			Expect(k8sClient.Create(ctx, dbConfig)).To(Succeed())

			cases := map[string]func(*v1.CamundaCluster){
				"CamundaClusterPreset":  func(c *v1.CamundaCluster) { c.Spec.PresetRef = missing },
				"CamundaRelease":        func(c *v1.CamundaCluster) { c.Spec.ReleaseRef = missing },
				"CamundaPlatformConfig": func(c *v1.CamundaCluster) { c.Spec.PlatformConfigRef = missing },
				"SearchConfig": func(c *v1.CamundaCluster) {
					c.Spec.Storage = &v1.ClusterStorage{Search: missing}
				},
				"DatabaseConfig": func(c *v1.CamundaCluster) {
					c.Spec.Storage = &v1.ClusterStorage{Database: missing}
				},
				"DatabaseServerConfig": func(c *v1.CamundaCluster) {
					c.Spec.Storage = &v1.ClusterStorage{Database: dbConfig.Name}
				},
				"ObjectStorageConfig": func(c *v1.CamundaCluster) { c.Spec.BackupStorageRef = missing },
			}
			for kind, mutate := range cases {
				cluster := newCluster(ns, cfg, search)
				mutate(cluster)
				createCluster(cluster)

				expectReady(
					cluster, metav1.ConditionFalse,
					Equal(v1.ReasonInvalidReference),
					And(ContainSubstring(kind), ContainSubstring(missing)),
				)
				Expect(k8sClient.Get(
					ctx, client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}, &appsv1.StatefulSet{},
				)).NotTo(Succeed(), kind)
			}
		},
	)

	It("reports InvalidReference with the field names when the merged spec is invalid", func() {
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		// Admission sees no replicas, so it cannot compare. The merged spec
		// defaults replicas to 1.
		cluster.Spec.Zeebe = &v1.ZeebeSpec{ReplicationFactor: new(int32(3))}
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonInvalidReference),
			And(HavePrefix("invalid effective spec: "), ContainSubstring("zeebe.replicationFactor 3")),
		)
	})

	It("reports the refused apply when the merged CPU limit of the brokers is below their request", func() {
		ns := newNamespace()
		preset := minimalPreset()
		preset.Spec.Cluster.Zeebe.Resources = &corev1.ResourceRequirements{
			Limits: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("1")},
		}
		Expect(k8sClient.Create(ctx, preset)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, preset) })

		// Requests and limits merge key by key, so the limit of the preset
		// stays under the request of the cluster.
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.PresetRef = preset.Name
		cluster.Spec.Zeebe = &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{
			Resources: &corev1.ResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("2")},
			},
		}}
		createCluster(cluster)

		applyFailed := "failed to apply resource apps/v1/StatefulSet/" + ns + "/" + cluster.Name + "-zeebe: "
		belowLimit := ContainSubstring("must be less than or equal to cpu limit of 1")
		Eventually(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			zeebe := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionZeebeReady)
			g.Expect(zeebe).NotTo(BeNil())
			g.Expect(zeebe.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(zeebe.Reason).To(Equal(string(component.Error)))
			g.Expect(zeebe.Message).To(And(HavePrefix(applyFailed), belowLimit))
		}, timeout, interval).Should(Succeed())
		expectReady(
			cluster,
			metav1.ConditionFalse,
			Equal(string(component.Error)),
			And(HavePrefix("zeebe: "+applyFailed), belowLimit),
		)
		err := k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}, &appsv1.StatefulSet{})
		Expect(apierrors.IsNotFound(err)).To(BeTrue(), "the API server stored the refused StatefulSet: %v", err)
	})

	It("reports MissingSecret for a missing storage credentials Secret and recovers when it appears", func() {
		ns := newNamespace()
		search := createSearchConfig(ns, false)
		cluster := newCluster(ns, createPlatformConfig(), search)
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonMissingSecret),
			ContainSubstring(search.Spec.CredentialsSecretRef.Name),
		)

		createSecret(ns, search.Spec.CredentialsSecretRef.Name, map[string]string{
			"username": "camunda", "password": "es-password",
		})
		fetchStatefulSet(client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"})
		expectReady(cluster, metav1.ConditionFalse, Not(Equal(v1.ReasonMissingSecret)), Not(BeEmpty()))
	})

	It("keeps a running cluster on its workloads when its credentials Secret goes away", func() {
		ns := newNamespace()
		search := createSearchConfig(ns, true)
		cluster := newCluster(ns, createPlatformConfig(), search)
		createCluster(cluster)
		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(Equal(int32(1)))
		}, timeout, interval).Should(Succeed())

		By("deleting the storage credentials Secret")
		name := search.Spec.CredentialsSecretRef.Name
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
		})).To(Succeed())

		expectReady(cluster, metav1.ConditionFalse, Equal(v1.ReasonMissingSecret), ContainSubstring(name))
		Consistently(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(
				Equal(int32(1)), "the broker StatefulSet keeps its replicas",
			)

			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Status.Gateway).NotTo(BeNil(), "a running cluster keeps publishing its endpoints")
			g.Expect(latest.Status.Management).NotTo(BeNil())
			g.Expect(latest.Status.Endpoints).NotTo(BeEmpty(), "a failed check keeps the last routes")
		}, "3s", interval).Should(Succeed())

		By("recreating the Secret")
		createSecret(ns, name, map[string]string{"username": "camunda", "password": "es-password"})
		expectReady(cluster, metav1.ConditionFalse, Not(Equal(v1.ReasonMissingSecret)), Not(BeEmpty()))
		Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(Equal(int32(1)))
	})

	// spec.suspend is the instruction of the user, and a broken Secret is
	// exactly when a user reaches for it. It must not wait for the reference
	// to resolve.
	It("suspends a cluster whose reference check fails at the same time", func() {
		ns := newNamespace()
		search := createSearchConfig(ns, true)
		cluster := newCluster(ns, createPlatformConfig(), search)
		createCluster(cluster)
		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(Equal(int32(1)))
		}, timeout, interval).Should(Succeed())

		By("suspending the cluster and deleting its credentials Secret in one step")
		name := search.Spec.CredentialsSecretRef.Name
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
		})).To(Succeed())
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = true })

		expectReady(
			cluster,
			metav1.ConditionFalse,
			Equal(v1.ReasonMissingSecret),
			And(
				ContainSubstring(name),
				ContainSubstring("The workloads are scaled to zero because the cluster is suspended"),
			),
		)
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(BeZero())
		}, timeout, interval).Should(Succeed(), "the broker StatefulSet is scaled, not deleted")
		expectCondition(cluster, v1.ConditionZeebeReady, Equal(string(component.Suspended)))
		Eventually(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Status.Management).To(BeNil(), "a suspended cluster publishes no endpoints")
			g.Expect(latest.Status.Gateway).To(BeNil())
		}, timeout, interval).Should(Succeed())
		// The reason, the action, and the note are API surface: a user reads
		// them in kubectl describe. Literals here catch a rename of the
		// constants that the code records.
		expectEvent(
			cluster,
			"WorkloadsSuspended",
			corev1.EventTypeNormal,
			HaveField("Action", "Suspend"),
			HaveField("Message", SatisfyAll(
				ContainSubstring(cluster.Name+"-zeebe"),
				ContainSubstring("because the cluster is suspended"),
			)),
		)

		By("clearing spec.suspend while the Secret is still missing")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = false })
		expectReady(
			cluster,
			metav1.ConditionFalse,
			Equal(v1.ReasonMissingSecret),
			And(
				ContainSubstring(name),
				ContainSubstring("The workloads that stopped stay at zero until the reference check passes"),
			),
		)
		Eventually(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			zeebe := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionZeebeReady)
			g.Expect(zeebe).NotTo(BeNil())
			g.Expect(zeebe.Reason).To(
				Equal(string(component.Suspended)),
				"the pods are gone, so the drain is over even though it started mid-drain",
			)
			g.Expect(zeebe.Message).To(
				Equal("Kept at zero until the reference check passes"),
				"the suspension ended, so its message must not name spec.suspend",
			)
		}, timeout, interval).Should(Succeed())
		Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(BeZero())

		By("recreating the Secret")
		createSecret(ns, name, map[string]string{"username": "camunda", "password": "es-password"})
		Eventually(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Status.Management).NotTo(BeNil(), "the endpoints come back with the workloads")
			g.Expect(latest.Status.Gateway).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(Equal(int32(1)))
		}, timeout, interval).Should(Succeed())
	})

	It("keeps the admin password stable across reconciles and regenerates it when the Secret is deleted", func() {
		cluster := createDefaultCluster()
		adminKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-camunda-admin"}

		var admin corev1.Secret
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, adminKey, &admin)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		password := string(admin.Data["password"])

		// Another reconcile through a spec change: the password is kept.
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.PodLabels = map[string]string{"touch": "1"} })
		Eventually(func(g Gomega) {
			var sts appsv1.StatefulSet
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}, &sts,
			)).To(Succeed())
			g.Expect(sts.Spec.Template.Labels).To(HaveKeyWithValue("touch", "1"))
		}, timeout, interval).Should(Succeed())
		Expect(k8sClient.Get(ctx, adminKey, &admin)).To(Succeed())
		Expect(string(admin.Data["password"])).To(Equal(password))

		Expect(k8sClient.Delete(ctx, &admin)).To(Succeed())
		Eventually(func(g Gomega) {
			var recreated corev1.Secret
			g.Expect(k8sClient.Get(ctx, adminKey, &recreated)).To(Succeed())
			g.Expect(recreated.UID).NotTo(Equal(admin.UID))
			g.Expect(recreated.Data["password"]).To(HaveLen(32))
			g.Expect(string(recreated.Data["password"])).NotTo(Equal(password))
		}, timeout, interval).Should(Succeed())
	})

	It("deletes what a topology or auth change no longer needs and reports Disabled for it", func() {
		cluster := createDefaultCluster()
		operateKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-operate"}
		connectorsKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-connectors"}
		adminKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-camunda-admin"}
		fetchStatefulSet(client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"})
		expectCondition(cluster, v1.ConditionOperateReady, Equal(string(component.Disabled)))
		expectCondition(cluster, v1.ConditionConnectorsReady, Equal(string(component.Disabled)))

		By("running Operate standalone and connectors")
		updateCluster(cluster, func(c *v1.CamundaCluster) {
			c.Spec.Operate = &v1.WebAppSpec{Mode: v1.ComponentModeStandalone}
			c.Spec.Connectors = &v1.ConnectorsSpec{Enabled: new(true), Version: "8.9.7"}
		})
		fetchDeployment(operateKey)
		fetchDeployment(connectorsKey)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, operateKey, &corev1.Service{})).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectCondition(cluster, v1.ConditionOperateReady, Not(Equal(string(component.Disabled))))
		expectCondition(cluster, v1.ConditionConnectorsReady, Not(Equal(string(component.Disabled))))

		By("embedding Operate again and disabling connectors")
		updateCluster(cluster, func(c *v1.CamundaCluster) {
			c.Spec.Operate.Mode = v1.ComponentModeEmbedded
			c.Spec.Connectors.Enabled = new(false)
		})
		Eventually(func(g Gomega) {
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, operateKey, &appsv1.Deployment{}))).To(BeTrue())
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, operateKey, &corev1.Service{}))).To(BeTrue())
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, connectorsKey, &appsv1.Deployment{}))).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		expectCondition(cluster, v1.ConditionOperateReady, Equal(string(component.Disabled)))
		expectCondition(cluster, v1.ConditionConnectorsReady, Equal(string(component.Disabled)))

		By("switching the platform config from basic to oidc")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, adminKey, &corev1.Secret{})).To(Succeed())
		}, timeout, interval).Should(Succeed())
		oidcSecret := createSecret(cluster.Namespace, "oidc", map[string]string{"client-secret": "s"})
		Eventually(func(g Gomega) {
			var latest v1.CamundaPlatformConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKey{Name: cluster.Spec.PlatformConfigRef}, &latest)).To(Succeed())
			latest.Spec.Auth = &v1.PlatformAuthSpec{
				Method: v1.AuthenticationMethodOIDC,
				OIDC: &v1.OIDCSpec{
					IssuerURL: "https://idp.example.com/realms/camunda",
					ClientID:  "platform-client",
					ClientSecretRef: v1.SecretKeyRef{
						Name: oidcSecret.Name, Namespace: cluster.Namespace, Key: "client-secret",
					},
				},
			}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, adminKey, &corev1.Secret{}))).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		expectCondition(cluster, v1.ConditionAdminSecretReady, Equal(string(component.Disabled)))
		Expect(envValue(zeebeContainer(cluster), "CAMUNDA_SECURITY_AUTHENTICATION_METHOD")).To(Equal("oidc"))
	})

	It("does nothing while paused, not even status", func() {
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Pause = true
		createCluster(cluster)
		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}

		expectEvent(cluster, "Paused", corev1.EventTypeNormal)
		Consistently(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Status.Conditions).To(BeEmpty())
			g.Expect(latest.Status.ObservedGeneration).To(BeZero())
			g.Expect(latest.Finalizers).To(BeEmpty(), "a paused cluster is not written at all")
			g.Expect(k8sClient.Get(ctx, zeebeKey, &appsv1.StatefulSet{})).NotTo(Succeed())
		}, 2*time.Second, interval).Should(Succeed())

		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Pause = false })
		fetchStatefulSet(zeebeKey)
	})

	It("suspends every workload to zero replicas and reports Ready True Suspended, then resumes", func() {
		cluster := createDefaultCluster()
		zeebeKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}
		gatewayKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-gateway"}
		fetchStatefulSet(zeebeKey)
		fetchDeployment(gatewayKey)

		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = true })
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(BeZero())
			g.Expect(*fetchDeployment(gatewayKey).Spec.Replicas).To(BeZero())
		}, timeout, interval).Should(Succeed())
		expectReady(cluster, metav1.ConditionTrue, Equal(string(component.Suspended)), Not(BeEmpty()))

		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = false })
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(Equal(int32(1)))
			g.Expect(*fetchDeployment(gatewayKey).Spec.Replicas).To(Equal(int32(1)))
		}, timeout, interval).Should(Succeed())
		// The cluster does not claim readiness again until the workloads it
		// brought back are healthy.
		expectReady(cluster, metav1.ConditionFalse, Equal(string(component.AliveUpdating)), Not(BeEmpty()))
		expectHealthyOnceWorkloadsAreReady(cluster)
	})

	// A hold written by hand proves that the cluster needs to know no holder
	// kind: any annotation under the prefix suspends it.
	It("stays suspended while it carries a suspension hold, whatever spec.suspend says", func() {
		cluster := createDefaultCluster()
		zeebeKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}
		gatewayKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-gateway"}
		fetchStatefulSet(zeebeKey)
		fetchDeployment(gatewayKey)
		hold := v1.SuspensionHoldPrefix + "by-hand"

		By("putting a hold on a cluster that does not set spec.suspend")
		updateCluster(cluster, func(c *v1.CamundaCluster) {
			if c.Annotations == nil {
				c.Annotations = map[string]string{}
			}
			c.Annotations[hold] = "a test holds this cluster"
		})
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(BeZero())
			g.Expect(*fetchDeployment(gatewayKey).Spec.Replicas).To(BeZero())
		}, timeout, interval).Should(Succeed())
		expectReady(
			cluster,
			metav1.ConditionFalse,
			Equal(v1.ReasonSuspensionHeld),
			And(ContainSubstring(hold), ContainSubstring("a test holds this cluster")),
		)

		By("setting and clearing spec.suspend under the hold")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = true })
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = false })
		Consistently(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(BeZero())
		}, "2s", interval).Should(Succeed(), "clearing spec.suspend does not remove a hold")
		expectReady(cluster, metav1.ConditionFalse, Equal(v1.ReasonSuspensionHeld), ContainSubstring(hold))

		By("removing the hold")
		updateCluster(cluster, func(c *v1.CamundaCluster) { delete(c.Annotations, hold) })
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(Equal(int32(1)))
			g.Expect(*fetchDeployment(gatewayKey).Spec.Replicas).To(Equal(int32(1)))
		}, timeout, interval).Should(Succeed())
	})

	It("refuses a version below the one the brokers run, and applies a sanctioned one", func() {
		cluster := createDefaultCluster()
		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.9.9"))

		By("lowering spec.version")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = lowerVersion })
		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonVersionDowngradeRefused),
			And(
				ContainSubstring("8.9.8 is below the running version 8.9.9"),
				ContainSubstring(components.AllowVersionDowngradeAnnotation+"="),
			),
		)
		expectEvent(cluster, v1.ReasonVersionDowngradeRefused, corev1.EventTypeWarning)
		Consistently(func(g Gomega) {
			g.Expect(countEvents(g, cluster, v1.ReasonVersionDowngradeRefused)).To(Equal(int32(1)))
		}, "2s", interval).Should(Succeed(), "the refusal is recorded once, not once per reconcile")
		Consistently(func() string { return zeebeContainer(cluster).Image }, "2s", interval).Should(
			HaveSuffix(":8.9.9"),
			"the refusal keeps the running image. A lower image means the refusal applied it",
		)

		By("sanctioning the move with the annotation")
		updateCluster(cluster, func(c *v1.CamundaCluster) {
			if c.Annotations == nil {
				c.Annotations = map[string]string{}
			}
			c.Annotations[components.AllowVersionDowngradeAnnotation] = lowerVersion
		})
		Eventually(func(g Gomega) {
			g.Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.9.8"))
		}, timeout, interval).Should(Succeed())

		By("consuming the annotation once the brokers carry the version")
		Eventually(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Annotations).NotTo(HaveKey(components.AllowVersionDowngradeAnnotation))
		}, timeout, interval).Should(Succeed())
		expectHealthyOnceWorkloadsAreReady(cluster)
	})

	It("stops the workloads of a suspended cluster whose downgrade is refused", func() {
		cluster := createDefaultCluster()
		zeebeKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}
		gatewayKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-gateway"}
		// The brokers run 8.9.9 before the edit; an edit that lands before
		// the first render meets no running version to refuse.
		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.9.9"))

		By("lowering spec.version and setting spec.suspend in one edit")
		updateCluster(cluster, func(c *v1.CamundaCluster) {
			c.Spec.Version = lowerVersion
			c.Spec.Suspend = true
		})
		// The user asked for zero, and a refusal is no reason to keep the
		// workloads up. The suspended render carries the running version, so
		// the refusal applies no lower image.
		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(BeZero())
			g.Expect(*fetchDeployment(gatewayKey).Spec.Replicas).To(BeZero())
		}, timeout, interval).Should(Succeed())
		expectReady(cluster, metav1.ConditionTrue, Equal(string(component.Suspended)), Not(BeEmpty()))
		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.9.9"), "the suspended render keeps the running image")

		By("resuming the cluster, which meets the refusal")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = false })
		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonVersionDowngradeRefused),
			ContainSubstring("8.9.8 is below the running version 8.9.9"),
		)
	})

	It("refuses a removed spec.version when the release carries a lower one", func() {
		ns := newNamespace()
		release := minimalRelease(lowerVersion)
		Expect(k8sClient.Create(ctx, release)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, release) })
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.ReleaseRef = release.Name
		createCluster(cluster)
		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.9.9"))

		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "" })
		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonVersionDowngradeRefused),
			ContainSubstring("8.9.8 is below the running version 8.9.9"),
		)
	})

	It("refuses a downgrade of a cluster recreated on retained volumes", func() {
		ns := newNamespace()
		cfg := createPlatformConfig()
		search := createSearchConfig(ns, true)
		cluster := newCluster(ns, cfg, search)
		createCluster(cluster)
		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		fetchStatefulSet(zeebeKey)

		By("stamping the running version on the bound broker claims")
		sc := createExpandableStorageClass()
		claim := createBoundBrokerClaim(cluster, "0", sc.Name, "1Gi")
		Eventually(func(g Gomega) {
			var latest corev1.PersistentVolumeClaim
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(claim), &latest)).To(Succeed())
			g.Expect(latest.Annotations).To(HaveKeyWithValue(components.BrokerVersionAnnotation, runningVersion))
		}, timeout, interval).Should(Succeed())

		By("deleting the cluster and its StatefulSet while the claims stay")
		Expect(k8sClient.Delete(ctx, cluster)).To(Succeed())
		Eventually(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &v1.CamundaCluster{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		// The collector of the suite removes the StatefulSet that the delete
		// would take, as the garbage collector does. The claims stay, as
		// Retain keeps them.
		Eventually(func(g Gomega) {
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, zeebeKey, &appsv1.StatefulSet{}))).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		By("recreating it under the same name at a lower version")
		recreated := newCluster(ns, cfg, search)
		recreated.Name = cluster.Name
		recreated.Spec.Version = lowerVersion
		createCluster(recreated)
		expectReady(
			recreated, metav1.ConditionFalse,
			Equal(v1.ReasonVersionDowngradeRefused),
			ContainSubstring("8.9.8 is below the running version 8.9.9"),
		)
	})

	It("refuses a release whose version is lowered under a running cluster", func() {
		ns := newNamespace()
		release := minimalRelease(runningVersion)
		Expect(k8sClient.Create(ctx, release)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, release) })
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.ReleaseRef = release.Name
		cluster.Spec.Version = ""
		createCluster(cluster)
		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.9.9"))

		Eventually(func(g Gomega) {
			var latest v1.CamundaRelease
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(release), &latest)).To(Succeed())
			latest.Spec.Version = lowerVersion
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonVersionDowngradeRefused),
			ContainSubstring("8.9.8 is below the running version 8.9.9"),
		)
	})

	It("refuses a minor that the operator does not support, and keeps the brokers on their version", func() {
		cluster := createDefaultCluster()
		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":" + runningVersion))

		By("raising spec.version to a minor above the supported ones")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "8.11.0" })
		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonUnsupportedVersion),
			Equal("Camunda 8.11.0 is not supported: the operator supports 8.9 and 8.10"),
		)
		Consistently(func() string { return zeebeContainer(cluster).Image }, "2s", interval).Should(
			HaveSuffix(":"+runningVersion),
			"the refusal keeps the running image. A newer image means the refusal applied it",
		)
	})

	It("refuses a new cluster on a minor below the supported ones", func() {
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Version = "8.8.9"
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonUnsupportedVersion),
			Equal("Camunda 8.8.9 is not supported: the operator supports 8.9 and 8.10"),
		)
		Consistently(func(g Gomega) {
			zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, zeebeKey, &appsv1.StatefulSet{}))).To(BeTrue())
		}, "2s", interval).Should(Succeed(), "a refused cluster applies nothing")
	})

	It("refuses spec.secrets on Camunda 8.9", func() {
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Version = "8.9.31"
		cluster.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{
			AWS: &v1.AWSSecretStoreSpec{Region: "eu-west-1"},
		}}
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonUnsupportedVersion),
			Equal("spec.secrets needs Camunda 8.10 or later, but the version is 8.9.31"),
		)
		Consistently(func(g Gomega) {
			zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, zeebeKey, &appsv1.StatefulSet{}))).To(BeTrue())
		}, "2s", interval).Should(Succeed(), "a refused cluster applies nothing")
	})

	It("waits for a Secret of the file secret store and keeps the pods when a value changes", func() {
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Version = "8.10.13"
		cluster.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{File: &v1.FileSecretStoreSpec{
			SecretRefs: []v1.LocalSecretRef{{Name: "process-secrets"}},
		}}}
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonMissingSecret),
			ContainSubstring("process-secrets"),
		)

		By("creating the Secret")
		secret := createSecret(ns, "process-secrets", map[string]string{"token": "s3cr3t"})
		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		template := fetchStatefulSet(zeebeKey).Spec.Template
		Expect(template.Spec.Volumes).To(ContainElement(HaveField("Name", "camunda-secrets")))
		hash := template.Annotations[components.ConfigHashAnnotation]
		Expect(hash).NotTo(BeEmpty())
		expectReady(cluster, metav1.ConditionFalse, Not(Equal(v1.ReasonMissingSecret)), Not(BeEmpty()))

		By("changing a value of the Secret")
		Eventually(func(g Gomega) {
			var latest corev1.Secret
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(secret), &latest)).To(Succeed())
			latest.StringData = map[string]string{"token": "rotated"}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		// A pod label reaches the template only through a reconcile, and that
		// reconcile starts after the Secret update, so it read the new value.
		By("adding a pod label, which only a later reconcile applies")
		updateCluster(cluster, func(c *v1.CamundaCluster) {
			c.Spec.PodLabels = map[string]string{"company.com/team": "orders"}
		})
		Eventually(func(g Gomega) {
			template := fetchStatefulSet(zeebeKey).Spec.Template
			g.Expect(template.Labels).To(HaveKeyWithValue("company.com/team", "orders"))
			g.Expect(template.Annotations).To(
				HaveKeyWithValue(components.ConfigHashAnnotation, hash),
				"the store reads the new value without a restart",
			)
		}, timeout, interval).Should(Succeed())
	})

	It("refuses a key that two Secrets of the file secret store hold, and runs after the rename", func() {
		ns := newNamespace()
		createSecret(ns, "process-secrets", map[string]string{"token": "s3cr3t"})
		partner := createSecret(ns, "partner-secrets", map[string]string{"token": "other"})
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Version = "8.10.13"
		cluster.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{File: &v1.FileSecretStoreSpec{
			SecretRefs: []v1.LocalSecretRef{{Name: "process-secrets"}, {Name: "partner-secrets"}},
		}}}
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonInvalidReference),
			Equal(`key "token" is in Secret `+ns+`/process-secrets and in Secret `+ns+`/partner-secrets `+
				`of spec.secrets.store.file. Each key of the store must be in one Secret only`),
		)
		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		Expect(apierrors.IsNotFound(k8sClient.Get(ctx, zeebeKey, &appsv1.StatefulSet{}))).To(BeTrue())

		By("renaming the key in one Secret")
		Eventually(func(g Gomega) {
			var latest corev1.Secret
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(partner), &latest)).To(Succeed())
			latest.Data = map[string][]byte{"partner_token": []byte("other")}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		fetchStatefulSet(zeebeKey)
		expectReady(cluster, metav1.ConditionFalse, Not(Equal(v1.ReasonInvalidReference)), Not(BeEmpty()))
	})

	It("refuses a version that skips a minor of retained volumes, and records it once", func() {
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Version = skippedVersion
		createRetainedBrokerClaim(cluster, retainedVersion)
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonVersionSkipRefused),
			And(
				ContainSubstring("8.10.13 skips a minor: the brokers run 8.8.9"),
				ContainSubstring("latest patch of 8.9 first"),
			),
		)
		expectEvent(cluster, v1.ReasonVersionSkipRefused, corev1.EventTypeWarning)
		Consistently(func(g Gomega) {
			g.Expect(countEvents(g, cluster, v1.ReasonVersionSkipRefused)).To(Equal(int32(1)))
		}, "2s", interval).Should(Succeed(), "the refusal is recorded once, not once per reconcile")
		Consistently(func(g Gomega) {
			zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, zeebeKey, &appsv1.StatefulSet{}))).To(BeTrue())
		}, "2s", interval).Should(Succeed(), "a refused cluster applies nothing")
	})

	It("applies a patch move and a one-minor move", func() {
		cluster := createDefaultCluster()
		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":" + runningVersion))

		By("moving one patch")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "8.9.10" })
		Eventually(func(g Gomega) {
			g.Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.9.10"))
		}, timeout, interval).Should(Succeed())

		By("moving one minor")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "8.10.0" })
		Eventually(func(g Gomega) {
			g.Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.10.0"))
		}, timeout, interval).Should(Succeed())

		expectHealthyOnceWorkloadsAreReady(cluster)
		Expect(countEvents(Default, cluster, v1.ReasonVersionSkipRefused)).To(BeZero())
	})

	It("renders a suspended cluster whose skipped minor is refused at zero on the retained version", func() {
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Version = skippedVersion
		cluster.Spec.Suspend = true
		createRetainedBrokerClaim(cluster, retainedVersion)
		createCluster(cluster)
		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		gatewayKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-gateway"}

		Eventually(func(g Gomega) {
			g.Expect(*fetchStatefulSet(zeebeKey).Spec.Replicas).To(BeZero())
			g.Expect(*fetchDeployment(gatewayKey).Spec.Replicas).To(BeZero())
		}, timeout, interval).Should(Succeed())
		expectReady(cluster, metav1.ConditionTrue, Equal(string(component.Suspended)), Not(BeEmpty()))
		Expect(zeebeContainer(cluster).Image).To(
			HaveSuffix(":"+retainedVersion), "the suspended render keeps the retained version",
		)

		By("resuming the cluster, which meets the refusal")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = false })
		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonVersionSkipRefused),
			ContainSubstring("8.10.13 skips a minor: the brokers run 8.8.9"),
		)
	})

	It("runs the version of the release with the sizing of the preset and rolls on a release edit", func() {
		ns := newNamespace()
		preset := minimalPreset()
		Expect(k8sClient.Create(ctx, preset)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, preset) })
		release := minimalRelease("8.9.4")
		Expect(k8sClient.Create(ctx, release)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, release) })

		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Version = ""
		cluster.Spec.PresetRef = preset.Name
		cluster.Spec.ReleaseRef = release.Name
		createCluster(cluster)

		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		Expect(zeebeContainer(cluster).Image).To(Equal("camunda/camunda:8.9.4"))
		Expect(fetchStatefulSet(zeebeKey).Annotations).To(
			HaveKeyWithValue(components.BrokerVersionAnnotation, "8.9.4"),
		)

		By("editing the release to a later version")
		Eventually(func(g Gomega) {
			var latest v1.CamundaRelease
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(release), &latest)).To(Succeed())
			latest.Spec.Version = "8.9.5"
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(zeebeContainer(cluster).Image).To(Equal("camunda/camunda:8.9.5"))
		}, timeout, interval).Should(Succeed())

		By("editing the preset, which resizes and does not change the version")
		Eventually(func(g Gomega) {
			var latest v1.CamundaClusterPreset
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(preset), &latest)).To(Succeed())
			latest.Spec.Cluster.Zeebe.Resources = &corev1.ResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("3Gi")},
			}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(zeebeContainer(cluster).Resources.Requests[corev1.ResourceMemory]).To(
				Equal(resource.MustParse("3Gi")),
			)
		}, timeout, interval).Should(Succeed())
		Expect(zeebeContainer(cluster).Image).To(Equal("camunda/camunda:8.9.5"))
	})

	It("pulls a pinned release image while the version stays the semantic truth", func() {
		ns := newNamespace()
		release := minimalRelease("8.9.4")
		release.Spec.Images = &v1.ReleaseImagesSpec{
			Camunda: "mirror.example.com/camunda/camunda@sha256:" +
				"7d865e959b2466918c9863afca942d0fb89d7c9ac0c99bafc3749504ded97730",
		}
		Expect(k8sClient.Create(ctx, release)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, release) })

		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Version = ""
		cluster.Spec.ReleaseRef = release.Name
		createCluster(cluster)

		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		Expect(zeebeContainer(cluster).Image).To(Equal(release.Spec.Images.Camunda))
		Expect(fetchStatefulSet(zeebeKey).Annotations).To(
			HaveKeyWithValue(components.BrokerVersionAnnotation, "8.9.4"),
		)

		By("dropping the pin when the cluster overrides the version")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "8.9.5" })
		Eventually(func(g Gomega) {
			g.Expect(zeebeContainer(cluster).Image).To(
				Equal("camunda/camunda:8.9.5"),
				"the pin belongs to the version of the release, not to the one the cluster set",
			)
		}, timeout, interval).Should(Succeed())

		By("refusing a lower version against the annotation, not the image tag")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "" })
		Eventually(func(g Gomega) {
			var latest v1.CamundaRelease
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(release), &latest)).To(Succeed())
			latest.Spec.Version = "8.9.3"
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonVersionDowngradeRefused),
			ContainSubstring("8.9.3 is below the running version 8.9.5"),
		)
	})

	It(
		"rolls the workloads when the platform config, the preset, the SearchConfig, or a referenced Secret changes",
		func() {
			ns := newNamespace()
			cfg := createPlatformConfig()
			search := createSearchConfig(ns, true)
			preset := minimalPreset()
			Expect(k8sClient.Create(ctx, preset)).To(Succeed())
			DeferCleanup(func() { _ = k8sClient.Delete(ctx, preset) })
			cluster := newCluster(ns, cfg, search)
			cluster.Spec.PresetRef = preset.Name
			createCluster(cluster)
			hash := configHash(cluster, "")

			By("editing the platform config")
			Eventually(func(g Gomega) {
				var latest v1.CamundaPlatformConfig
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cfg), &latest)).To(Succeed())
				latest.Spec.Images = &v1.ImagesSpec{Camunda: "registry.example.com/camunda/camunda"}
				g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			hash = configHash(cluster, hash)
			Expect(zeebeContainer(cluster).Image).To(Equal("registry.example.com/camunda/camunda:8.9.9"))

			By("editing the preset")
			Eventually(func(g Gomega) {
				var latest v1.CamundaClusterPreset
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(preset), &latest)).To(Succeed())
				latest.Spec.Cluster.Zeebe.Resources = &corev1.ResourceRequirements{
					Requests: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("2Gi")},
				}
				g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			hash = configHash(cluster, hash)
			Expect(
				zeebeContainer(cluster).Resources.Requests[corev1.ResourceMemory],
			).To(Equal(resource.MustParse("2Gi")))

			By("editing the SearchConfig")
			Eventually(func(g Gomega) {
				var latest v1.SearchConfig
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(search), &latest)).To(Succeed())
				latest.Spec.Endpoint = "https://other-es." + ns + ".svc:9200"
				g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			hash = configHash(cluster, hash)
			Expect(envValue(zeebeContainer(cluster), "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_URL")).
				To(Equal("https://other-es." + ns + ".svc:9200"))

			By("editing the credentials Secret of the SearchConfig")
			Eventually(func(g Gomega) {
				var latest corev1.Secret
				g.Expect(k8sClient.Get(
					ctx,
					client.ObjectKey{Namespace: ns, Name: search.Spec.CredentialsSecretRef.Name},
					&latest,
				)).To(Succeed())
				latest.StringData = map[string]string{"password": "rotated"}
				g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			configHash(cluster, hash)
		},
	)

	It("rolls the brokers for a new value of a referenced Secret key, not for new Secret metadata", func() {
		ns := newNamespace()
		search := createSearchConfig(ns, true)
		cluster := newCluster(ns, createPlatformConfig(), search)
		createCluster(cluster)
		hash := configHash(cluster, "")
		stsKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
		generation := fetchStatefulSet(stsKey).Generation
		secretKey := client.ObjectKey{Namespace: ns, Name: search.Spec.CredentialsSecretRef.Name}

		By("annotating and labelling the credentials Secret of the SearchConfig")
		Eventually(func(g Gomega) {
			var latest corev1.Secret
			g.Expect(k8sClient.Get(ctx, secretKey, &latest)).To(Succeed())
			latest.Annotations = map[string]string{"example.com/refreshed-at": "now"}
			latest.Labels = map[string]string{"example.com/team": "platform"}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			var sts appsv1.StatefulSet
			g.Expect(k8sClient.Get(ctx, stsKey, &sts)).To(Succeed())
			g.Expect(sts.Generation).To(Equal(generation))
			g.Expect(sts.Spec.Template.Annotations[components.ConfigHashAnnotation]).To(Equal(hash))
		}, "5s", interval).Should(Succeed())

		By("changing the value of a referenced key")
		Eventually(func(g Gomega) {
			var latest corev1.Secret
			g.Expect(k8sClient.Get(ctx, secretKey, &latest)).To(Succeed())
			latest.StringData = map[string]string{"password": "rotated"}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		configHash(cluster, hash)
		Expect(fetchStatefulSet(stsKey).Generation).To(BeNumerically(">", generation))
	})

	It("rolls an RDBMS cluster when its DatabaseServerConfig or DatabaseConfig changes", func() {
		ns := newNamespace()
		server := newDatabaseServerConfig(ns)
		Expect(k8sClient.Create(ctx, server)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, server) })
		recordProbe(server, "17")
		dbConfig := newDatabaseConfig()
		dbConfig.Namespace = ns
		dbConfig.Spec.ServerRef = server.Name
		Expect(k8sClient.Create(ctx, dbConfig)).To(Succeed())
		createSecret(ns, dbConfig.Spec.CredentialsSecretRef.Name, map[string]string{
			"username": "camunda", "password": "db-password",
		})
		cluster := newCluster(ns, createPlatformConfig(), dbConfig)
		createCluster(cluster)

		hash := configHash(cluster, "")
		Expect(envValue(zeebeContainer(cluster), "CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_URL")).
			To(Equal("jdbc:postgresql://" + server.Spec.Host + ":5432/camunda"))

		By("editing the DatabaseServerConfig host")
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			latest.Spec.Host = "other-postgres." + ns + ".svc"
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonServerVersionUnknown),
			ContainSubstring("has not reached the server that its spec names now"),
		)
		recordProbe(server, "17")
		hash = configHash(cluster, hash)
		Expect(envValue(zeebeContainer(cluster), "CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_URL")).
			To(Equal("jdbc:postgresql://other-postgres." + ns + ".svc:5432/camunda"))

		By("editing the DatabaseConfig database name")
		Eventually(func(g Gomega) {
			var latest v1.DatabaseConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(dbConfig), &latest)).To(Succeed())
			latest.Spec.DatabaseName = "camunda2"
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		configHash(cluster, hash)
		Expect(envValue(zeebeContainer(cluster), "CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_URL")).
			To(Equal("jdbc:postgresql://other-postgres." + ns + ".svc:5432/camunda2"))
	})

	It("mirrors a referenced Secret from another namespace and follows its changes", func() {
		ns := newNamespace()
		sourceNamespace := newNamespace()
		source := createSecret(sourceNamespace, "license", map[string]string{"key": "license-v1", "other": "x"})
		cfg := createPlatformConfig()
		Eventually(func(g Gomega) {
			var latest v1.CamundaPlatformConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cfg), &latest)).To(Succeed())
			latest.Spec.LicenseSecretRef = &v1.SecretKeyRef{Name: source.Name, Namespace: sourceNamespace, Key: "key"}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		cluster := newCluster(ns, cfg, createSearchConfig(ns, true))
		createCluster(cluster)

		mirrorKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-camunda-license"}
		var mirror corev1.Secret
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, mirrorKey, &mirror)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectControlledBy(&mirror, cluster)
		Expect(mirror.Data).To(Equal(map[string][]byte{"key": []byte("license-v1")}))
		expectCondition(cluster, v1.ConditionMirroredSecretsReady, Not(BeEmpty()))

		ref := secretKeyRef(zeebeContainer(cluster), "CAMUNDA_LICENSE_KEY")
		Expect(ref).NotTo(BeNil())
		Expect(ref.Name).To(Equal(mirrorKey.Name))
		Expect(ref.Key).To(Equal("key"))
		hash := configHash(cluster, "")

		Eventually(func(g Gomega) {
			var latest corev1.Secret
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(source), &latest)).To(Succeed())
			latest.StringData = map[string]string{"key": "license-v2"}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		configHash(cluster, hash)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, mirrorKey, &mirror)).To(Succeed())
			g.Expect(mirror.Data["key"]).To(Equal([]byte("license-v2")))
		}, timeout, interval).Should(Succeed())
	})

	It(
		"grows the broker claims in place, keeps the StatefulSet, reports every bound claim, and ignores a shrink once",
		func() {
			ns := newNamespace()
			sc := createExpandableStorageClass()
			preset := minimalPreset()
			Expect(k8sClient.Create(ctx, preset)).To(Succeed())
			DeferCleanup(func() { _ = k8sClient.Delete(ctx, preset) })
			cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
			cluster.Spec.PresetRef = preset.Name
			cluster.Spec.Zeebe = &v1.ZeebeSpec{StorageClassName: new(sc.Name)}
			createCluster(cluster)
			zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}

			sts := fetchStatefulSet(zeebeKey)
			Expect(claimTemplateSize(sts)).To(Equal(resource.MustParse("10Gi")))
			Expect(sts.Annotations).To(HaveKeyWithValue(components.RequestedStorageSizeAnnotation, "10Gi"))
			claim0 := createBoundBrokerClaim(cluster, "0", sc.Name, "10Gi")
			claim1 := createBoundBrokerClaim(cluster, "1", sc.Name, "10Gi")
			expectVolumes(cluster, map[string]string{claim0.Name: "10Gi", claim1.Name: "10Gi"})

			By("growing the storage size: the claims grow, the StatefulSet and its template stay")
			updatePresetStorageSize(preset, "20Gi")
			for _, claim := range []*corev1.PersistentVolumeClaim{claim0, claim1} {
				Eventually(func(g Gomega) {
					var latest corev1.PersistentVolumeClaim
					g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(claim), &latest)).To(Succeed())
					g.Expect(latest.Spec.Resources.Requests[corev1.ResourceStorage]).
						To(Equal(resource.MustParse("20Gi")))
				}, timeout, interval).Should(Succeed())
			}
			Eventually(func(g Gomega) {
				var latest appsv1.StatefulSet
				g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
				g.Expect(latest.Annotations).To(HaveKeyWithValue(components.RequestedStorageSizeAnnotation, "20Gi"))
			}, timeout, interval).Should(Succeed())
			Consistently(func(g Gomega) {
				var latest appsv1.StatefulSet
				g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
				g.Expect(latest.UID).To(Equal(sts.UID))
				g.Expect(latest.DeletionTimestamp).To(BeNil())
				g.Expect(claimTemplateSize(&latest)).To(Equal(resource.MustParse("10Gi")))
			}, 2*time.Second, interval).Should(Succeed())

			By("growing a claim that binds later, as a new replica would")
			claim2 := createBoundBrokerClaim(cluster, "2", sc.Name, "10Gi")
			Eventually(func(g Gomega) {
				var latest corev1.PersistentVolumeClaim
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(claim2), &latest)).To(Succeed())
				g.Expect(latest.Spec.Resources.Requests[corev1.ResourceStorage]).To(Equal(resource.MustParse("20Gi")))
			}, timeout, interval).Should(Succeed())

			By("reporting every bound claim with its own capacity")
			stampClaimCapacity(claim0, "20Gi")
			expectVolumes(cluster, map[string]string{claim0.Name: "20Gi", claim1.Name: "10Gi", claim2.Name: "10Gi"})
			stampClaimCapacity(claim1, "20Gi")
			stampClaimCapacity(claim2, "20Gi")
			expectVolumes(cluster, map[string]string{claim0.Name: "20Gi", claim1.Name: "20Gi", claim2.Name: "20Gi"})

			By("ignoring a preset shrink once: the claims and the template keep their size")
			updatePresetStorageSize(preset, "5Gi")
			expectEvent(cluster, "StorageShrinkIgnored", corev1.EventTypeWarning)
			Eventually(func(g Gomega) {
				var latest appsv1.StatefulSet
				g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
				g.Expect(latest.Annotations).To(HaveKeyWithValue(components.RequestedStorageSizeAnnotation, "5Gi"))
			}, timeout, interval).Should(Succeed())
			// A second reconcile after the annotation is applied records nothing.
			updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.PodLabels = map[string]string{"touch": "1"} })
			Eventually(func(g Gomega) {
				var latest appsv1.StatefulSet
				g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
				g.Expect(latest.Spec.Template.Labels).To(HaveKeyWithValue("touch", "1"))
			}, timeout, interval).Should(Succeed())
			Consistently(func(g Gomega) {
				g.Expect(countEvents(g, cluster, "StorageShrinkIgnored")).To(Equal(int32(1)))
				var latest appsv1.StatefulSet
				g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
				g.Expect(latest.UID).To(Equal(sts.UID))
				g.Expect(claimTemplateSize(&latest)).To(Equal(resource.MustParse("10Gi")))
				var claim corev1.PersistentVolumeClaim
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(claim0), &claim)).To(Succeed())
				g.Expect(claim.Spec.Resources.Requests[corev1.ResourceStorage]).To(Equal(resource.MustParse("20Gi")))
			}, 2*time.Second, interval).Should(Succeed())
		},
	)

	It("keeps the storage class of the broker claim template when a preset or an inline value changes it", func() {
		ns := newNamespace()
		preset := minimalPreset()
		preset.Spec.Cluster.Zeebe.StorageClassName = new("class-a")
		Expect(k8sClient.Create(ctx, preset)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, preset) })
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.PresetRef = preset.Name
		createCluster(cluster)
		zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}

		sts := fetchStatefulSet(zeebeKey)
		Expect(claimTemplateClass(sts)).To(Equal(new("class-a")))
		Expect(sts.Annotations).To(HaveKeyWithValue(components.RequestedStorageClassAnnotation, "class-a"))

		By("changing the class in the preset: the apply succeeds and the template keeps its class")
		Eventually(func(g Gomega) {
			var latest v1.CamundaClusterPreset
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(preset), &latest)).To(Succeed())
			latest.Spec.Cluster.Zeebe.StorageClassName = new("class-b")
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectEvent(cluster, "StorageClassChangeIgnored", corev1.EventTypeWarning)
		expectRequestedStorageClass(zeebeKey, "class-b")

		By("applying a later preset change to the StatefulSet, with one event for the class")
		updatePresetStorageSize(preset, "20Gi")
		Eventually(func(g Gomega) {
			var latest appsv1.StatefulSet
			g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
			g.Expect(latest.Annotations).To(HaveKeyWithValue(components.RequestedStorageSizeAnnotation, "20Gi"))
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(countEvents(g, cluster, "StorageClassChangeIgnored")).To(Equal(int32(1)))
			var latest appsv1.StatefulSet
			g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
			g.Expect(latest.UID).To(Equal(sts.UID))
			g.Expect(claimTemplateClass(&latest)).To(Equal(new("class-a")))
		}, 2*time.Second, interval).Should(Succeed())

		By("removing the class from the preset: the annotation goes, with one event for the request")
		Eventually(func(g Gomega) {
			var latest v1.CamundaClusterPreset
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(preset), &latest)).To(Succeed())
			latest.Spec.Cluster.Zeebe.StorageClassName = nil
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			var latest appsv1.StatefulSet
			g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
			g.Expect(latest.Annotations).NotTo(HaveKey(components.RequestedStorageClassAnnotation))
		}, timeout, interval).Should(Succeed())
		updatePresetStorageSize(preset, "30Gi")
		Eventually(func(g Gomega) {
			var latest appsv1.StatefulSet
			g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
			g.Expect(latest.Annotations).To(HaveKeyWithValue(components.RequestedStorageSizeAnnotation, "30Gi"))
			g.Expect(countEvents(g, cluster, "StorageClassChangeIgnored")).To(Equal(int32(2)))
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(countEvents(g, cluster, "StorageClassChangeIgnored")).To(Equal(int32(2)))
			var latest appsv1.StatefulSet
			g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
			g.Expect(claimTemplateClass(&latest)).To(Equal(new("class-a")))
		}, 2*time.Second, interval).Should(Succeed())

		By("adding a different inline class: admission accepts it, and the template keeps its class")
		updateCluster(cluster, func(c *v1.CamundaCluster) {
			c.Spec.Zeebe = &v1.ZeebeSpec{StorageClassName: new("class-c")}
		})
		expectRequestedStorageClass(zeebeKey, "class-c")
		Eventually(func(g Gomega) {
			g.Expect(countEvents(g, cluster, "StorageClassChangeIgnored")).To(Equal(int32(3)))
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			var latest appsv1.StatefulSet
			g.Expect(k8sClient.Get(ctx, zeebeKey, &latest)).To(Succeed())
			g.Expect(claimTemplateClass(&latest)).To(Equal(new("class-a")))
		}, 2*time.Second, interval).Should(Succeed())
	})

	// A cluster reference to the client secret, whether set on the cluster or
	// inherited from its preset, carries no namespace of its own: it resolves
	// directly in the cluster namespace, with no copy.
	It("resolves the OIDC client secret that a preset references, in the cluster namespace", func() {
		ns := newNamespace()
		sourceNamespace := newNamespace()
		platformSecret := createSecret(sourceNamespace, "platform-oidc", map[string]string{"client-secret": "platform"})
		presetSecret := createSecret(ns, "preset-oidc", map[string]string{"client-secret": "preset-v1"})
		cfg := createPlatformConfig()
		Eventually(func(g Gomega) {
			var latest v1.CamundaPlatformConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cfg), &latest)).To(Succeed())
			latest.Spec.Auth = &v1.PlatformAuthSpec{
				Method: v1.AuthenticationMethodOIDC,
				OIDC: &v1.OIDCSpec{
					IssuerURL: "https://idp.example.com/realms/camunda",
					ClientID:  "platform-client",
					ClientSecretRef: v1.SecretKeyRef{
						Name: platformSecret.Name, Namespace: sourceNamespace, Key: "client-secret",
					},
				},
			}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		preset := minimalPreset()
		preset.Spec.Cluster.Auth = &v1.ClusterAuthSpec{
			ClientID: "preset-client",
			ClientSecretRef: &v1.LocalSecretKeyRef{
				Name: presetSecret.Name, Key: "client-secret",
			},
		}
		Expect(k8sClient.Create(ctx, preset)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, preset) })
		cluster := newCluster(ns, cfg, createSearchConfig(ns, true))
		cluster.Spec.PresetRef = preset.Name
		createCluster(cluster)

		container := zeebeContainer(cluster)
		Expect(envValue(container, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_CLIENTID")).To(Equal("preset-client"))
		ref := secretKeyRef(container, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_CLIENTSECRET")
		Expect(ref).NotTo(BeNil())
		Expect(ref.Name).To(Equal(presetSecret.Name))
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: ns, Name: cluster.Name + "-camunda-admin"}, &corev1.Secret{},
		)).NotTo(Succeed(), "no admin Secret under oidc")
		hash := configHash(cluster, "")

		Eventually(func(g Gomega) {
			var latest corev1.Secret
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(presetSecret), &latest)).To(Succeed())
			latest.StringData = map[string]string{"client-secret": "preset-v2"}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		configHash(cluster, hash)
	})

	// A SearchConfig resolves its credentials Secret in its own namespace, which
	// is the cluster namespace, so the pods reference the Secret directly.
	It("resolves the credentials Secret of a SearchConfig in the cluster namespace and follows its changes", func() {
		ns := newNamespace()
		search := newSearchConfig(ns)
		Expect(k8sClient.Create(ctx, search)).To(Succeed())
		source := createSecret(ns, search.Spec.CredentialsSecretRef.Name, map[string]string{
			"username": "camunda", "password": "v1",
		})
		cluster := newCluster(ns, createPlatformConfig(), search)
		createCluster(cluster)

		ref := secretKeyRef(zeebeContainer(cluster), "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_PASSWORD")
		Expect(ref).NotTo(BeNil())
		Expect(ref.Name).To(Equal(source.Name))
		hash := configHash(cluster, "")

		Eventually(func(g Gomega) {
			var latest corev1.Secret
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(source), &latest)).To(Succeed())
			latest.StringData = map[string]string{"password": "v2"}
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		configHash(cluster, hash)
	})

	// The legacy Zeebe Elasticsearch exporter carries no TLS setting of its
	// own and trusts what the JVM trusts. A SearchConfig with a certificate
	// authority therefore gives every process a JVM trust store, built by an
	// init container from the CA that the pod already mounts.
	It("builds a JVM trust store when the SearchConfig names a certificate authority", func() {
		ns := newNamespace()
		search := newSearchConfig(ns)
		search.Spec.CASecretRef = &v1.LocalSecretKeyRef{
			Name: "es-ca", Key: "ca.crt",
		}
		Expect(k8sClient.Create(ctx, search)).To(Succeed())
		createSecret(ns, search.Spec.CredentialsSecretRef.Name, map[string]string{
			"username": "camunda", "password": "es-password",
		})
		createSecret(ns, "es-ca", map[string]string{"ca.crt": certificatePEM()})

		cluster := newCluster(ns, createPlatformConfig(), search)
		createCluster(cluster)

		sts := fetchStatefulSet(client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"})
		pod := sts.Spec.Template.Spec

		Expect(pod.InitContainers).To(HaveLen(1))
		init := pod.InitContainers[0]
		Expect(init.Name).To(Equal(components.InitContainerTrustStore))
		Expect(init.Image).To(Equal(pod.Containers[0].Image))
		Expect(init.VolumeMounts).To(ContainElement(HaveField("MountPath", components.TrustStoreMountPath)))

		Expect(pod.Volumes).To(ContainElement(SatisfyAll(
			HaveField("Name", components.InitContainerTrustStore),
			HaveField("VolumeSource.EmptyDir", Not(BeNil())),
		)))
		Expect(pod.Containers[0].VolumeMounts).To(ContainElement(corev1.VolumeMount{
			Name: components.InitContainerTrustStore, MountPath: components.TrustStoreMountPath, ReadOnly: true,
		}))
		Expect(envValue(pod.Containers[0], "JAVA_TOOL_OPTIONS")).To(
			ContainSubstring("-Djavax.net.ssl.trustStore=" + components.TrustStorePath),
		)

		gateway := fetchDeployment(client.ObjectKey{Namespace: ns, Name: cluster.Name + "-gateway"})
		Expect(gateway.Spec.Template.Spec.InitContainers).To(HaveLen(1))
	})

	// One variable holds a value or a reference, never both, so the operator
	// cannot add the trust store options to a referenced JAVA_TOOL_OPTIONS.
	// The pods still build the store, and the cluster warns instead of
	// exporting nothing without a sign. It does not park: the referenced
	// value can already name a trust store of the user.
	It("warns when a process reads JAVA_TOOL_OPTIONS from a reference", func() {
		ns := newNamespace()
		search := newSearchConfig(ns)
		search.Spec.CASecretRef = &v1.LocalSecretKeyRef{
			Name: "es-ca", Key: "ca.crt",
		}
		Expect(k8sClient.Create(ctx, search)).To(Succeed())
		createSecret(ns, search.Spec.CredentialsSecretRef.Name, map[string]string{
			"username": "camunda", "password": "es-password",
		})
		createSecret(ns, "es-ca", map[string]string{"ca.crt": certificatePEM()})
		createSecret(ns, "jvm", map[string]string{"options": "-Xmx6g"})

		cluster := newCluster(ns, createPlatformConfig(), search)
		cluster.Spec.ExtraEnv = []corev1.EnvVar{{
			Name: "JAVA_TOOL_OPTIONS",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: "jvm"},
					Key:                  "options",
				},
			},
		}}
		createCluster(cluster)

		By("building the trust store and keeping the referenced entry")
		sts := fetchStatefulSet(client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"})
		pod := sts.Spec.Template.Spec
		Expect(pod.InitContainers).To(HaveLen(1))
		Expect(pod.Containers[0].Env).To(ContainElement(SatisfyAll(
			HaveField("Name", "JAVA_TOOL_OPTIONS"),
			HaveField("ValueFrom", Not(BeNil())),
		)))

		By("warning that the trust store options were not applied")
		Eventually(func(g Gomega) {
			var events eventsv1.EventList
			g.Expect(k8sClient.List(ctx, &events, client.InNamespace(ns))).To(Succeed())
			reasons := make([]string, 0, len(events.Items))
			for _, event := range events.Items {
				reasons = append(reasons, event.Reason)
			}
			g.Expect(reasons).To(ContainElement("TrustStoreOptionsNotApplied"))
		}, timeout, interval).Should(Succeed())
	})

	// A SearchConfig without a certificate authority costs nothing: no init
	// container, no volume, and the JVM options of the base.
	It("builds no trust store when the SearchConfig names no certificate authority", func() {
		cluster := createDefaultCluster()

		sts := fetchStatefulSet(client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"})
		Expect(sts.Spec.Template.Spec.InitContainers).To(BeEmpty())
		Expect(sts.Spec.Template.Spec.Volumes).To(BeEmpty())
		Expect(envValue(sts.Spec.Template.Spec.Containers[0], "JAVA_TOOL_OPTIONS")).To(
			Equal("-XX:+ExitOnOutOfMemoryError"),
		)
	})
})
