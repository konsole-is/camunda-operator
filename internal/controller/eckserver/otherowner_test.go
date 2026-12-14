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
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/snapshotrepository"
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
		expectConditionReason(server, v1.ConditionStorageContractReady, metav1.ConditionTrue, v1.ReasonHealthy)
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

		By("naming the holder on Ready while the Elasticsearch still converges")
		Expect(conditionOf(server, v1.ConditionElasticsearchReady).Reason).To(BeElementOf(converging))
		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonContractTaken)
		Expect(ready.Message).To(Equal(taken.Message))

		By("deleting the SearchConfig that the person wrote")
		Expect(k8sClient.Delete(ctx, external)).To(Succeed())

		Eventually(func(g Gomega) {
			var contract v1.SearchConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(external), &contract)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&contract, latestServer(g, server))).To(BeTrue())
			g.Expect(contract.Spec.Endpoint).To(Equal(eck.HTTPEndpoint(server)))
		}, timeout, interval).Should(Succeed())
		expectConditionReason(server, v1.ConditionStorageContractReady, metav1.ConditionTrue, v1.ReasonHealthy)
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

		taken := expectConditionReason(
			server, v1.ConditionElasticsearchReady, metav1.ConditionFalse, v1.ReasonClusterTaken,
		)
		Expect(taken.Message).To(Equal(eck.ClusterTakenMessage(occupant.Name, &occupant.OwnerReferences[0])))
		expectUntouched(occupant, &esv1.Elasticsearch{})

		By("deleting the ECK resource of the other owner")
		Expect(k8sClient.Delete(ctx, occupant)).To(Succeed())

		fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(metav1.IsControlledBy(es, latestServer(g, server))).To(BeTrue())
		})
		makeHealthy(server)
		expectConditionReason(server, v1.ConditionElasticsearchReady, metav1.ConditionTrue, v1.ReasonHealthy)
	})

	// An ECK resource that a person wrote holds data that the server did not
	// build. The apply rewrites its spec, and the owner reference that it
	// leaves behind deletes that data with the server.
	It("writes no ECK resource that a person wrote, and takes the name once it is free", func() {
		namespace := newNamespace()
		external := &esv1.Elasticsearch{
			ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: namespace},
			Spec: esv1.ElasticsearchSpec{
				Version:  serverVersion,
				NodeSets: []esv1.NodeSet{{Name: "default", Count: 3}},
			},
		}
		Expect(k8sClient.Create(ctx, external)).To(Succeed())

		server := newServer(namespace, external.Name, eck.ShippedClass)
		createServer(server)

		taken := expectConditionReason(
			server, v1.ConditionElasticsearchReady, metav1.ConditionFalse, v1.ReasonClusterTaken,
		)
		Expect(taken.Message).To(Equal(eck.ClusterTakenMessage(external.Name, nil)))
		expectUntouched(external, &esv1.Elasticsearch{})
		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		Expect(ready.Message).To(Equal(taken.Message))

		By("deleting the ECK resource that the person wrote")
		Expect(k8sClient.Delete(ctx, external)).To(Succeed())

		fetchElasticsearch(server, func(g Gomega, es *esv1.Elasticsearch) {
			g.Expect(metav1.IsControlledBy(es, latestServer(g, server))).To(BeTrue())
		})
		makeHealthy(server)
		expectConditionReason(server, v1.ConditionElasticsearchReady, metav1.ConditionTrue, v1.ReasonHealthy)
	})

	// The server derives the names that the cluster of the ECK resource reads,
	// its file realm, roles, and keystore, and the names that ECK publishes
	// for it, its HTTPS Service and Secrets. A server that is created again
	// under its name meets the ECK resource of its predecessor until the
	// garbage collector removes it.
	It("writes nothing that the cluster of another owner reads", func() {
		namespace := newNamespace()
		settings := newSettings(providersv1.ECKSettingsSpec{
			Monitoring: &providersv1.MonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true}},
		})
		bucket := createBucket(namespace, s3BucketSpec(nil))
		occupant := &esv1.Elasticsearch{
			ObjectMeta: metav1.ObjectMeta{
				Name:            "search",
				Namespace:       namespace,
				OwnerReferences: heldBy("predecessor"),
			},
			Spec: esv1.ElasticsearchSpec{
				Version:  serverVersion,
				NodeSets: []esv1.NodeSet{{Name: "default", Count: 1}},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		server := newServer(namespace, occupant.Name, classOf(settings.Name).Name)
		server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: bucket.Name}
		createECKSecrets(server)
		createServer(server)

		expectConditionReason(server, v1.ConditionElasticsearchReady, metav1.ConditionFalse, v1.ReasonClusterTaken)

		derived := map[client.ObjectKey]client.Object{
			{Namespace: namespace, Name: eck.UserSecretName(server)}:     &corev1.Secret{},
			{Namespace: namespace, Name: eck.RolesSecretName(server)}:    &corev1.Secret{},
			{Namespace: namespace, Name: server.Spec.SearchConfig}:       &v1.SearchConfig{},
			{Namespace: namespace, Name: server.Name + "-es-exporter"}:   &appsv1.Deployment{},
			{Namespace: namespace, Name: eck.ServiceAccountName(server)}: &corev1.ServiceAccount{},
		}
		Consistently(func(g Gomega) {
			g.Expect(elasticsearch.RepositoryPuts(snapshotrepository.RepositoryName(server))).To(BeZero())
			latest := latestServer(g, server)
			g.Expect(meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionSnapshotRepositoryReady)).
				To(BeNil())
			g.Expect(latest.Status.SnapshotRepository).To(BeEmpty())
			for key, obj := range derived {
				g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, key, obj))).To(BeTrue(), key.Name)
			}
		}, 3*time.Second, interval).Should(Succeed())
	})

	// The registration reads the ECK resource again after the components. An
	// ECK resource that another owner creates between the two reads is not
	// the server's, and its elastic user is not the server's to use.
	It("registers no repository in an ECK resource that another owner creates during a reconcile", func() {
		namespace := newNamespace()
		bucket := createBucket(namespace, s3BucketSpec(nil))
		server := newServer(namespace, "search", eck.ShippedClass)
		server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: bucket.Name}
		createECKSecrets(server)

		occupant := &esv1.Elasticsearch{
			ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: namespace, OwnerReferences: heldBy("holder")},
			Spec: esv1.ElasticsearchSpec{
				Version:  serverVersion,
				NodeSets: []esv1.NodeSet{{Name: "default", Count: 1}},
			},
		}
		var created error
		done := make(chan struct{})
		absentElasticsearch.once(client.ObjectKeyFromObject(occupant), func() {
			created = k8sClient.Create(ctx, occupant)
			close(done)
		})
		createServer(server)

		Eventually(done, timeout, interval).Should(BeClosed())
		Expect(created).To(Succeed())
		expectConditionReason(server, v1.ConditionElasticsearchReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		Consistently(func() int {
			return elasticsearch.RepositoryPuts(snapshotrepository.RepositoryName(server))
		}, 3*time.Second, interval).Should(BeZero())
	})

	// The ECK resource of a running server can go and come back under another
	// owner, for example an ElasticsearchCluster of the same name. The server
	// then withdraws what points at that cluster and writes nothing that the
	// cluster reads.
	It("withdraws from its ECK name once another owner takes it", func() {
		namespace := newNamespace()
		settings := newSettings(providersv1.ECKSettingsSpec{
			Monitoring: &providersv1.MonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true}},
		})
		server := newServer(namespace, "search", classOf(settings.Name).Name)
		createECKSecrets(server)
		createServer(server)

		makeHealthy(server)
		expectConditionReason(server, v1.ConditionElasticsearchReady, metav1.ConditionTrue, v1.ReasonHealthy)
		withdrawn := map[client.ObjectKey]client.Object{
			{Namespace: namespace, Name: server.Spec.SearchConfig}:       &v1.SearchConfig{},
			{Namespace: namespace, Name: server.Name + "-es-exporter"}:   &appsv1.Deployment{},
			{Namespace: namespace, Name: server.Name + "-es-metrics"}:    &corev1.Service{},
			{Namespace: namespace, Name: eck.ServiceAccountName(server)}: &corev1.ServiceAccount{},
		}
		Eventually(func(g Gomega) {
			for key, obj := range withdrawn {
				g.Expect(k8sClient.Get(ctx, key, obj)).To(Succeed(), key.Name)
			}
		}, timeout, interval).Should(Succeed())

		var user, roles corev1.Secret
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: eck.UserSecretName(server)}, &user)).
			To(Succeed())
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: eck.RolesSecretName(server)}, &roles)).
			To(Succeed())

		By("replacing the ECK resource with one of another owner")
		occupant := &esv1.Elasticsearch{
			ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: namespace, OwnerReferences: heldBy("holder")},
			Spec: esv1.ElasticsearchSpec{
				Version:  serverVersion,
				NodeSets: []esv1.NodeSet{{Name: "default", Count: 1}},
			},
		}
		var created error
		done := make(chan struct{})
		absentElasticsearch.once(client.ObjectKeyFromObject(occupant), func() {
			created = k8sClient.Create(ctx, occupant)
			close(done)
		})
		Expect(k8sClient.Delete(ctx, fetchElasticsearch(server, anyElasticsearch))).To(Succeed())
		Eventually(done, timeout, interval).Should(BeClosed())
		Expect(created).To(Succeed())

		message := eck.ClusterTakenMessage(occupant.Name, &occupant.OwnerReferences[0])
		for _, conditionType := range []string{
			v1.ConditionReady, v1.ConditionElasticsearchReady, v1.ConditionCredentialsReady,
			v1.ConditionStorageContractReady, v1.ConditionMetricsReady,
		} {
			taken := expectConditionReason(server, conditionType, metav1.ConditionFalse, v1.ReasonClusterTaken)
			Expect(taken.Message).To(Equal(message), conditionType)
		}
		Eventually(func(g Gomega) {
			for key, obj := range withdrawn {
				g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, key, obj))).To(BeTrue(), key.Name)
			}
		}, timeout, interval).Should(Succeed())

		expectUntouched(&user, &corev1.Secret{})
		expectUntouched(&roles, &corev1.Secret{})
		expectUntouched(occupant, &esv1.Elasticsearch{})
	})
})
