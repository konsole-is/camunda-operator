/*
Copyright 2027.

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

package cloudnativepgserver

import (
	"context"
	"encoding/pem"
	"errors"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/util/cert"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
)

type unavailableContracts struct {
	client.Client
}

// List fails only the check for retained contracts.
func (c unavailableContracts) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if _, ok := list.(*v1.DatabaseServerConfigList); ok {
		return errors.New("contract list unavailable")
	}
	return c.Client.List(ctx, list, opts...)
}

type changingClusterClient struct {
	client.Client
	change func() error
}

// Patch runs the change after the public Secret reaches the API.
func (c changingClusterClient) Patch(
	ctx context.Context, obj client.Object, patch client.Patch, opts ...client.PatchOption,
) error {
	if err := c.Client.Patch(ctx, obj, patch, opts...); err != nil {
		return err
	}
	if _, ok := obj.(*corev1.Secret); ok {
		return c.change()
	}
	return nil
}

func writeCertificates(server *v1.DatabaseServer, name string) *corev1.Secret {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: name}
	var cluster cnpgv1.Cluster
	Eventually(func() error { return k8sClient.Get(ctx, key, &cluster) }, timeout, interval).Should(Succeed())

	source := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name + "-source-" + string(cluster.UID), Namespace: server.Namespace},
	}
	if cluster.Status.Certificates.ServerCASecret != "" {
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(source), source)).To(Succeed())
		return source
	}

	chain, _, err := cert.GenerateSelfSignedCertKey(name+"-rw."+server.Namespace+".svc", nil, nil)
	Expect(err).NotTo(HaveOccurred())
	_, ca := pem.Decode(chain)
	source.Data = map[string][]byte{"ca.crt": ca, "ca.key": []byte("signing key")}
	Expect(k8sClient.Create(ctx, source)).To(Succeed())
	tls := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: source.Name + "-leaf", Namespace: server.Namespace},
		Data:       map[string][]byte{corev1.TLSCertKey: chain},
	}
	Expect(k8sClient.Create(ctx, tls)).To(Succeed())

	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		cluster.Status.Certificates.ServerCASecret = source.Name
		cluster.Status.Certificates.ServerTLSSecret = tls.Name
		g.Expect(k8sClient.Status().Update(ctx, &cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	return source
}

func shareCA(contract *v1.DatabaseServerConfig) {
	GinkgoHelper()

	ref := contract.Spec.CASecretRef
	Expect(ref).NotTo(BeNil())
	shared := &unstructured.Unstructured{Object: map[string]any{
		"spec": map[string]any{"caSecretRef": map[string]any{"name": ref.Name, "key": ref.Key}},
	}}
	shared.SetGroupVersionKind(v1.GroupVersion.WithKind("DatabaseServerConfig"))
	shared.SetName(contract.Name)
	shared.SetNamespace(contract.Namespace)
	shared.SetAnnotations(map[string]string{"example.com/retained": "keep"})
	Expect(k8sClient.Apply(ctx, client.ApplyConfigurationFromUnstructured(shared), client.FieldOwner("second-owner"))).
		To(Succeed())
}

func expectCAWithdrawn(server *v1.DatabaseServer, original *v1.DatabaseServerConfig) {
	GinkgoHelper()

	expected := original.Spec
	expected.CASecretRef = nil
	Eventually(func(g Gomega) {
		raw := &unstructured.Unstructured{}
		raw.SetGroupVersionKind(v1.GroupVersion.WithKind("DatabaseServerConfig"))
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(original), raw)).To(Succeed())
		g.Expect(raw.GetUID()).To(Equal(original.UID))
		g.Expect(metav1.IsControlledBy(raw, server)).To(BeTrue())
		g.Expect(raw.GetAnnotations()).To(HaveKeyWithValue("example.com/retained", "keep"))
		g.Expect(raw.Object["spec"]).To(HaveKeyWithValue("caSecretRef", BeNil()))
		g.Expect(publishedContract(g, server).Spec).To(Equal(expected))
	}, timeout, interval).Should(Succeed())
}

func publicCA(g Gomega, server *v1.DatabaseServer, contract *v1.DatabaseServerConfig) *corev1.Secret {
	g.Expect(contract.Spec.CASecretRef).NotTo(BeNil())
	ref := contract.Spec.CASecretRef
	g.Expect(ref.Key).To(Equal("ca.crt"))

	var secret corev1.Secret
	key := client.ObjectKey{Namespace: server.Namespace, Name: ref.Name}
	g.Expect(k8sClient.Get(ctx, key, &secret)).To(Succeed())
	g.Expect(metav1.IsControlledBy(&secret, server)).To(BeTrue())
	g.Expect(secret.Immutable).To(HaveValue(BeTrue()))
	g.Expect(secret.Data).To(HaveLen(1))

	return &secret
}

var _ = Describe("PostgreSQL server CA", func() {
	DescribeTable(
		"withdraws stale trust while refusing a version change", func(rename bool) {
			server := serverInNamespace(nil)
			source := writeCertificates(server, server.Name)
			writeCredentials(server)
			makeClusterHealthy(server, "7000000000000000001")
			expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
			original := publishedContract(Default, server)
			shareCA(original)
			originalCluster := mustCluster(Default, client.ObjectKeyFromObject(server))

			if rename {
				occupied := &v1.DatabaseServerConfig{
					ObjectMeta: metav1.ObjectMeta{Name: "occupied", Namespace: server.Namespace},
					Spec:       original.Spec,
				}
				Expect(k8sClient.Create(ctx, occupied)).To(Succeed())
				renameContract(server, occupied.Name)
				expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)
				DeferCleanup(func() {
					var live v1.DatabaseServerConfig
					Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(occupied), &live)).To(Succeed())
					Expect(live.Spec).To(Equal(occupied.Spec))
					Expect(live.UID).To(Equal(occupied.UID))
				})
			}
			setVersion(server, "18")
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonVersionChangeRefused)
			Expect(k8sClient.Delete(ctx, source)).To(Succeed())
			expectCAWithdrawn(server, original)
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonVersionChangeRefused)
			if !rename {
				expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
			}

			source.ObjectMeta = metav1.ObjectMeta{Name: source.Name, Namespace: server.Namespace}
			Expect(k8sClient.Create(ctx, source)).To(Succeed())
			Eventually(func(g Gomega) {
				current := publishedContract(g, server)
				g.Expect(current.Spec.CASecretRef).To(Equal(original.Spec.CASecretRef))
				g.Expect(current.UID).To(Equal(original.UID))
				g.Expect(publicCA(g, server, current).Data[components.CAKey]).To(Equal(source.Data[components.CAKey]))
			}, timeout, interval).Should(Succeed())
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonVersionChangeRefused)
			current := mustCluster(Default, client.ObjectKeyFromObject(server))
			Expect(current.UID).To(Equal(originalCluster.UID))
			Expect(current.Spec.ImageName).To(Equal(originalCluster.Spec.ImageName))
			Expect(reconciledServer(server).Status.Version).To(Equal("17"))
		}, Entry("on the current name", false), Entry("during a blocked rename", true),
	)

	It("withdraws stale trust while the data directory reports a conflicting major", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, recoveredSystemIdentifier)
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		original := publishedContract(Default, server)
		shareCA(original)
		probeAnyEndpoint(server)

		key := client.ObjectKeyFromObject(server)
		cluster := mustCluster(Default, key)
		backupLists.refuseWithdrawal(server.Namespace)
		DeferCleanup(backupLists.refuseWithdrawal, "")
		cluster.Status.PGDataImageInfo.MajorVersion = 18
		Expect(k8sClient.Status().Update(ctx, cluster)).To(Succeed())
		Expect(k8sClient.Delete(ctx, source)).To(Succeed())
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonPostgresVersionUncertain)
		Expect(publishedContract(Default, server).Spec.CASecretRef).To(Equal(original.Spec.CASecretRef))
		backupLists.refuseWithdrawal("")
		expectCAWithdrawn(server, original)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonPostgresVersionUncertain)
		Expect(reconciledServer(server).Status.Version).To(Equal("17"))
		current := mustCluster(Default, key)
		Expect(current.Spec).To(Equal(cluster.Spec))
		Expect(current.UID).To(Equal(cluster.UID))

		By("restoring trust on the same contract and probing the repaired endpoint")
		makeClusterHealthy(server, recoveredSystemIdentifier)
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		source.ObjectMeta = metav1.ObjectMeta{Name: source.Name, Namespace: server.Namespace}
		Expect(k8sClient.Create(ctx, source)).To(Succeed())
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		repaired := publishedContract(Default, server)
		Expect(repaired.UID).To(Equal(original.UID))
		Expect(repaired.Spec.CASecretRef).To(Equal(original.Spec.CASecretRef))
		Expect(repaired.Status.ObservedGeneration).To(BeNumerically("<", repaired.Generation))
		probeAnyEndpoint(server)
		probed := publishedContract(Default, server)
		Expect(probed.Status.ObservedGeneration).To(Equal(probed.Generation))
		Expect(probed.ProbedForCurrentSpec()).To(BeTrue())
	})

	It("withdraws trust even if deletion of the contract for a foreign cluster fails", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		original := publishedContract(Default, server)
		shareCA(original)
		denied := backupLists.protectContract(client.ObjectKeyFromObject(original))
		DeferCleanup(func() { backupLists.protectContract(client.ObjectKey{}) })
		setVersion(server, "18")
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonVersionChangeRefused)
		key := client.ObjectKeyFromObject(server)
		var foreign cnpgv1.Cluster
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, key, &foreign)).To(Succeed())
			foreign.OwnerReferences = nil
			g.Expect(k8sClient.Update(ctx, &foreign)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Expect(k8sClient.Delete(ctx, source)).To(Succeed())
		Eventually(denied, timeout, interval).Should(BeClosed())
		expectCAWithdrawn(server, original)
		for _, kind := range []string{v1.ConditionReady, v1.ConditionClusterReady} {
			expectConditionReason(server, kind, metav1.ConditionFalse, v1.ReasonClusterTaken)
		}
		backupLists.protectContract(client.ObjectKey{})
		expectGone(client.ObjectKeyFromObject(original), &v1.DatabaseServerConfig{})
		Expect(mustCluster(Default, key)).To(Equal(&foreign))
	})

	DescribeTable(
		"rejects a cluster that starts terminating during CA publication", func(recovery bool) {
			server, _ := archivingServer()
			active := providerState(reconciledServer(server))
			holdRecoveryCluster(server, active.Cluster)
			DeferCleanup(releaseRecoveryCluster, server, active.Cluster)
			cluster := &cnpgv1.Cluster{}
			key := client.ObjectKey{Namespace: server.Namespace, Name: active.Cluster}
			Expect(k8sClient.Get(ctx, key, cluster)).To(Succeed())

			r := *reconciler
			r.Client = changingClusterClient{Client: k8sClient, change: func() error {
				return k8sClient.Delete(ctx, cluster)
			}}
			var err error
			if recovery {
				_, err = r.recoveryCA(ctx, active, cluster)
			} else {
				_, err = r.clusterWithCA(ctx, active, &resolvedSpec{})
			}
			expectTerminating(server, active.Cluster)
			Expect(err).To(HaveOccurred())
		}, Entry("before publishing a contract", false), Entry("before accepting a recovery", true),
	)

	It("rejects a recovery cluster that fails during CA publication", func() {
		server, _ := archivingServer()
		active := providerState(reconciledServer(server))
		cluster := &cnpgv1.Cluster{}
		key := client.ObjectKey{Namespace: server.Namespace, Name: active.Cluster}
		Expect(k8sClient.Get(ctx, key, cluster)).To(Succeed())
		Expect(cluster.Status.Phase).To(Equal(cnpgv1.PhaseHealthy))

		r := *reconciler
		r.Client = changingClusterClient{Client: k8sClient, change: func() error {
			setRecoveryClusterPhase(server, active.Cluster, cnpgv1.PhaseUnrecoverable, cluster.Status.SystemID)
			return nil
		}}
		ref, err := r.recoveryCA(ctx, active, cluster)
		Expect(k8sClient.Get(ctx, key, cluster)).To(Succeed())
		Expect(cluster.Status.Phase).To(Equal(cnpgv1.PhaseUnrecoverable))
		Expect(err).To(HaveOccurred())
		Expect(ref).To(BeNil())
	})

	It("rejects a recovery certificate that changes in place during CA publication", func() {
		server, _ := archivingServer()
		active := providerState(reconciledServer(server))
		cluster := &cnpgv1.Cluster{}
		key := client.ObjectKey{Namespace: server.Namespace, Name: active.Cluster}
		Expect(k8sClient.Get(ctx, key, cluster)).To(Succeed())
		chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(active), nil, nil)
		Expect(err).NotTo(HaveOccurred())

		leaf := &corev1.Secret{}
		key.Name = cluster.Status.Certificates.ServerTLSSecret
		Expect(k8sClient.Get(ctx, key, leaf)).To(Succeed())
		r := *reconciler
		r.Client = changingClusterClient{Client: k8sClient, change: func() error {
			leaf.Data[corev1.TLSCertKey] = chain
			return k8sClient.Update(ctx, leaf)
		}}
		ref, err := r.recoveryCA(ctx, active, cluster)
		Expect(k8sClient.Get(ctx, key, leaf)).To(Succeed())
		Expect(leaf.Data[corev1.TLSCertKey]).To(Equal(chain))
		Expect(err).To(HaveOccurred())
		Expect(ref).To(BeNil())
	})

	It("schedules a check when the verified certificate chain expires", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		var leaf corev1.Secret
		key := client.ObjectKey{Namespace: server.Namespace, Name: source.Name + "-leaf"}
		Expect(k8sClient.Get(ctx, key, &leaf)).To(Succeed())
		chain, err := cert.ParseCertsPEM(leaf.Data[corev1.TLSCertKey])
		Expect(err).NotTo(HaveOccurred())

		Eventually(func(g Gomega) {
			result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(time.Now().Add(result.RequeueAfter)).To(BeTemporally("~", chain[0].NotAfter, 2*time.Second))
		}, timeout, interval).Should(Succeed())
	})

	It("drops the retry delay when the check for retained contracts fails", func() {
		server := serverInNamespace(nil)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionFalse)
		r := *reconciler
		r.Client = unavailableContracts{r.Client}
		result, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
		Expect(err).To(MatchError(ContainSubstring("contract list unavailable")))
		Expect(result).To(BeZero())
	})

	It("rotates the public certificates and preserves the previous immutable copy", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		var original *corev1.Secret
		Eventually(func(g Gomega) {
			original = publicCA(g, server, publishedContract(g, server))
			g.Expect(original.Data).To(Equal(map[string][]byte{"ca.crt": source.Data["ca.crt"]}))
		}, timeout, interval).Should(Succeed())

		chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(providerState(server)), nil, nil)
		Expect(err).NotTo(HaveOccurred())
		_, next := pem.Decode(chain)
		source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
		Expect(k8sClient.Update(ctx, source)).To(Succeed())

		Eventually(func(g Gomega) {
			current := publicCA(g, server, publishedContract(g, server))
			g.Expect(current.Name).NotTo(Equal(original.Name))
			g.Expect(current.Data).To(Equal(map[string][]byte{"ca.crt": source.Data["ca.crt"]}))
		}, timeout, interval).Should(Succeed())

		By("waiting for the matching server certificate when the old root drops out")
		source.Data["ca.crt"] = next
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(publishedContract(Default, server).Spec.CASecretRef).To(BeNil())

		var leaf corev1.Secret
		key := client.ObjectKey{Namespace: server.Namespace, Name: source.Name + "-leaf"}
		Expect(k8sClient.Get(ctx, key, &leaf)).To(Succeed())
		leaf.Data[corev1.TLSCertKey] = chain
		Expect(k8sClient.Update(ctx, &leaf)).To(Succeed())
		Eventually(func(g Gomega) {
			current := publicCA(g, server, publishedContract(g, server))
			g.Expect(current.Data).To(Equal(map[string][]byte{"ca.crt": next}))
		}, timeout, interval).Should(Succeed())

		var previous corev1.Secret
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(original), &previous)).To(Succeed())
		Expect(previous.Data).To(Equal(original.Data))
	})

	It("withdraws only the CA reference on trust loss and restores it after repair", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		original := publishedContract(Default, server)
		snapshot := publicCA(Default, server, original)

		By("sharing the CA reference with another field manager")
		shareCA(original)

		missing := original.Spec
		missing.CASecretRef = nil

		Expect(k8sClient.Delete(ctx, source)).To(Succeed())
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		expectCAWithdrawn(server, original)
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(snapshot), snapshot)).To(Succeed())

		failed := expectConditionReason(
			server,
			v1.ConditionContractReady,
			metav1.ConditionFalse,
			v1.ReasonMissingSecret,
		)
		Consistently(func() metav1.Time {
			return conditionOf(server, v1.ConditionContractReady).LastTransitionTime
		}, "1500ms", interval).Should(Equal(failed.LastTransitionTime))

		source.ObjectMeta = metav1.ObjectMeta{Name: source.Name, Namespace: server.Namespace}
		source.Data["ca.crt"] = []byte("sensitive")
		Expect(k8sClient.Create(ctx, source)).To(Succeed())
		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(ready.Message).NotTo(ContainSubstring("sensitive"))
		Expect(conditionOf(server, v1.ConditionContractReady).LastTransitionTime).To(Equal(failed.LastTransitionTime))
		Expect(publishedContract(Default, server).Spec).To(Equal(missing))

		source.Data["ca.crt"] = snapshot.Data["ca.crt"]
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		Expect(publishedContract(Default, server).Spec).To(Equal(original.Spec))
	})

	It("retries a denied CA withdrawal without waiting for another certificate change", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		original := publishedContract(Default, server)
		shareCA(original)

		backupLists.refuseWithdrawal(server.Namespace)
		DeferCleanup(backupLists.refuseWithdrawal, "")
		Expect(k8sClient.Delete(ctx, source)).To(Succeed())
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		Expect(publishedContract(Default, server).Spec).To(Equal(original.Spec))
		expectRetry := func() {
			GinkgoHelper()
			result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
			Expect(err).To(MatchError(ContainSubstring("the spec refuses CA withdrawal")))
			Expect(result).To(Equal(ctrl.Result{}))
		}
		expectRetry()

		backupLists.refuseWithdrawal("")
		expectCAWithdrawn(server, original)
	})

	It("reports lost trust while a denied contract read blocks CA rotation", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		original := publishedContract(Default, server)
		previous := publicCA(Default, server, original)

		liveReads.denyContract(contractKey(server))
		DeferCleanup(liveReads.denyContract, client.ObjectKey{})
		chain, _, err := cert.GenerateSelfSignedCertKey(original.Spec.Host, nil, nil)
		Expect(err).NotTo(HaveOccurred())
		_, next := pem.Decode(chain)
		source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
		Expect(k8sClient.Update(ctx, source)).To(Succeed())

		failure := expectConditionReason(
			server,
			v1.ConditionContractReady,
			metav1.ConditionFalse,
			v1.ReasonInvalidReference,
		)
		Expect(failure.Message).To(ContainSubstring(original.Name))
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
		Expect(apierrors.IsForbidden(err)).To(BeTrue())
		Expect(result).To(BeZero())
		Expect(publishedContract(Default, server).Spec).To(Equal(original.Spec))
		Expect(conditionOf(server, v1.ConditionContractReady)).To(Equal(failure))

		By("publishing the new bundle when access returns without another Secret change")
		liveReads.denyContract(client.ObjectKey{})
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		current := publicCA(Default, server, publishedContract(Default, server))
		Expect(current.Name).NotTo(Equal(previous.Name))
		Expect(current.Data).To(Equal(map[string][]byte{"ca.crt": source.Data["ca.crt"]}))
	})

	It("withdraws the old CA when the server certificate becomes unreadable during rotation", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		original := publishedContract(Default, server).Spec
		Expect(original.CASecretRef).NotTo(BeNil())

		liveReads.deny(client.ObjectKey{Namespace: server.Namespace, Name: source.Name + "-leaf"})
		DeferCleanup(liveReads.deny, client.ObjectKey{})
		chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(providerState(server)), nil, nil)
		Expect(err).NotTo(HaveOccurred())
		_, next := pem.Decode(chain)
		source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		original.CASecretRef = nil
		Expect(publishedContract(Default, server).Spec).To(Equal(original))

		liveReads.deny(client.ObjectKey{})
		Eventually(func(g Gomega) {
			current := publicCA(g, server, publishedContract(g, server))
			g.Expect(current.Data["ca.crt"]).To(Equal(source.Data["ca.crt"]))
		}, timeout, interval).Should(Succeed())
	})

	It("withdraws trust when an existing public CA can be read but not published", func() {
		server := serverInNamespace(nil)
		writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		original := publishedContract(Default, server)
		snapshot := publicCA(Default, server, original)
		key := client.ObjectKeyFromObject(snapshot)
		backupLists.refusePublicCA(key)
		DeferCleanup(backupLists.refusePublicCA, client.ObjectKey{})
		Expect(touchServer(server)).To(Succeed())
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		expected := original.Spec
		expected.CASecretRef = nil
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec).To(Equal(expected))
		}, timeout, interval).Should(Succeed())
		var retained corev1.Secret
		Expect(k8sClient.Get(ctx, key, &retained)).To(Succeed())
		Expect(retained.UID).To(Equal(snapshot.UID))
		Expect(retained.Data).To(Equal(snapshot.Data))

		backupLists.refusePublicCA(client.ObjectKey{})
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		Expect(publishedContract(Default, server).Spec).To(Equal(original.Spec))
	})

	It("withdraws the old CA when the namespace refuses a rotated Secret", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		original := publishedContract(Default, server)
		snapshot := publicCA(Default, server, original)

		backupLists.refuseSecrets(server.Namespace)
		DeferCleanup(backupLists.refuseSecrets, "")
		chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(providerState(server)), nil, nil)
		Expect(err).NotTo(HaveOccurred())
		_, next := pem.Decode(chain)
		source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
			g.Expect(conditionOf(server, v1.ConditionReady).Status).To(Equal(metav1.ConditionFalse))
			g.Expect(conditionOf(server, v1.ConditionContractReady).Status).To(Equal(metav1.ConditionFalse))
		}, timeout, interval).Should(Succeed())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(snapshot), snapshot)).To(Succeed())

		By("suspending the server before the Secret quota is restored")
		suspend(server)
		hibernate(server)
		expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionTrue, string(component.Suspended))
		Expect(publishedContract(Default, server).Spec.CASecretRef).To(BeNil())

		backupLists.refuseSecrets("")
		Eventually(func(g Gomega) {
			current := publicCA(g, server, publishedContract(g, server))
			g.Expect(current.Data[components.CAKey]).To(Equal(source.Data[components.CAKey]))
		}, timeout, interval).Should(Succeed())
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
	})

	It("keeps the contract unready when the archive moves during CA withdrawal", func() {
		server, _ := archivingServer()
		Expect(k8sClient.Delete(ctx, writeCertificates(server, server.Name))).To(Succeed())
		failed := expectConditionReason(
			server,
			v1.ConditionContractReady,
			metav1.ConditionFalse,
			v1.ReasonMissingSecret,
		)
		Consistently(func() metav1.Time {
			return conditionOf(server, v1.ConditionContractReady).LastTransitionTime
		}, 1100*time.Millisecond, interval).Should(Equal(failed.LastTransitionTime))

		second := bucketInNamespace(server.Namespace)
		setArchive(server, &components.Archive{ObjectStorageRef: second.Name, RetentionPeriodDays: 30})
		Eventually(func(g Gomega) {
			boundary := providerState(reconciledServer(server)).Archive.Boundary
			g.Expect(boundary).NotTo(BeNil())
			g.Expect(boundary.ObjectStorageRef).To(Equal(second.Name))
		}, timeout, interval).Should(Succeed())
		current := conditionOf(server, v1.ConditionContractReady)
		Expect(current.Status).To(Equal(metav1.ConditionFalse))
		Expect(current.LastTransitionTime).To(Equal(failed.LastTransitionTime))
	})

	DescribeTable(
		"updates the recovery capability when archiving stops", func(withdraw, rename bool) {
			server, _ := archivingServer()
			active := publishedContract(Default, server).Spec
			Expect(active.PITR.Enabled).To(BeTrue())
			if withdraw {
				Expect(k8sClient.Delete(ctx, writeCertificates(server, server.Name))).To(Succeed())
				Eventually(func(g Gomega) {
					g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
				}, timeout, interval).Should(Succeed())
				active.CASecretRef = nil
			} else {
				var admin corev1.Secret
				key := client.ObjectKey{Namespace: server.Namespace, Name: active.AdminCredentialsSecretRef.Name}
				Expect(k8sClient.Get(ctx, key, &admin)).To(Succeed())
				delete(admin.Data, active.AdminCredentialsSecretRef.PasswordKey)
				Expect(k8sClient.Update(ctx, &admin)).To(Succeed())
			}

			Eventually(func(g Gomega) {
				var latest v1.DatabaseServer
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
				applyArchive(&latest.Spec, nil)
				if rename {
					latest.Spec.DatabaseServerConfig = "replacement"
				}
				g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			expectConditionReason(server, v1.ConditionArchiveReady, metav1.ConditionTrue, "Disabled")

			Eventually(func(g Gomega) {
				current := publishedContract(g, server).Spec
				g.Expect(current.PITR.Enabled).To(BeFalse())
				g.Expect(current.PITR.Recovery).To(Equal(v1.RecoveryModeExternal))
				g.Expect(current.Host).To(Equal(active.Host))
				g.Expect(current.AdminCredentialsSecretRef).To(Equal(active.AdminCredentialsSecretRef))
				g.Expect(current.CASecretRef).To(Equal(active.CASecretRef))
			}, timeout, interval).Should(Succeed())
			expectCondition(server, v1.ConditionContractReady, metav1.ConditionFalse)
		},
		Entry("after CA withdrawal", true, false),
		Entry("while CA withdrawal blocks a rename", true, true),
		Entry("without the password key", false, false),
	)

	DescribeTable(
		"losing the contract after checking ownership during a CA outage", func(replace bool) {
			server, _ := archivingServer()
			Expect(k8sClient.Delete(ctx, writeCertificates(server, server.Name))).To(Succeed())
			var held *v1.DatabaseServerConfig
			Eventually(func(g Gomega) {
				held = publishedContract(g, server)
				g.Expect(held.Spec.CASecretRef).To(BeNil())
			}, timeout, interval).Should(Succeed())

			external := &v1.DatabaseServerConfig{
				ObjectMeta: metav1.ObjectMeta{Name: held.Name, Namespace: held.Namespace},
				Spec:       held.Spec,
			}
			external.Spec.Host = "external.example.com"
			external.Spec.AdminCredentialsSecretRef.Name = "external-admin"
			external.Spec.CASecretRef = &v1.LocalSecretKeyRef{Name: "external-ca", Key: "ca.crt"}

			// The archive applies after the contract ownership check and before the contract apply.
			removed := make(chan error, 1)
			objectStoreApplies.onApply(func(store *barmanobjectstore.ObjectStore) {
				if store.Namespace != server.Namespace {
					return
				}
				objectStoreApplies.onApply(nil)
				err := k8sClient.Delete(ctx, held)
				if err == nil && replace {
					err = k8sClient.Create(ctx, external)
				}
				removed <- err
			})
			DeferCleanup(func() { objectStoreApplies.onApply(nil) })
			Expect(touchServer(server)).To(Succeed())
			Eventually(removed, timeout, interval).Should(Receive(Succeed()))

			if replace {
				expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)
				current := publishedContract(Default, server)
				Expect(current.OwnerReferences).To(BeEmpty())
				Expect(current.Spec).To(Equal(external.Spec))
				return
			}
			Consistently(func() error {
				return k8sClient.Get(ctx, contractKey(server), &v1.DatabaseServerConfig{})
			}, "2s", interval).Should(MatchError(apierrors.IsNotFound, "not found"))
		}, Entry("does not recreate a deleted contract", false), Entry("leaves an external replacement alone", true),
	)

	It("restores suspended readiness after the CA and data directory agree again", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef: bucket.Name, RetentionPeriodDays: 30,
		})
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		suspend(server)
		hibernate(server)
		expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionTrue, string(component.Suspended))
		Expect(k8sClient.Delete(ctx, bucket)).To(Succeed())
		original := publishedContract(Default, server)

		key := client.ObjectKeyFromObject(server)
		setDataMajor := func(major int) {
			GinkgoHelper()
			Eventually(func(g Gomega) {
				cluster := mustCluster(g, key)
				cluster.Status.PGDataImageInfo.MajorVersion = major
				g.Expect(k8sClient.Status().Update(ctx, cluster)).To(Succeed())
			}, timeout, interval).Should(Succeed())
		}
		setDataMajor(18)
		Expect(k8sClient.Delete(ctx, source)).To(Succeed())
		expectConditionReason(
			server,
			v1.ConditionContractReady,
			metav1.ConditionFalse,
			v1.ReasonPostgresVersionUncertain,
		)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonPostgresVersionUncertain)
		Expect(publishedContract(Default, server).Spec.CASecretRef).To(BeNil())

		By("repairing the CA first while the data directory still blocks publication")
		source.ObjectMeta = metav1.ObjectMeta{Name: source.Name, Namespace: server.Namespace}
		Expect(k8sClient.Create(ctx, source)).To(Succeed())
		setDataMajor(17)
		Eventually(func(g Gomega) {
			current := publishedContract(g, server)
			g.Expect(current.UID).To(Equal(original.UID))
			g.Expect(current.Spec.CASecretRef).To(Equal(original.Spec.CASecretRef))
		}, timeout, interval).Should(Succeed())
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, string(component.Suspended))
		Expect(mustCluster(Default, key).Annotations).To(HaveKeyWithValue("cnpg.io/hibernation", "on"))
	})

	DescribeTable(
		"repairs trust while suspension holds the archive", func(rename bool) {
			bucket := archiveBucket()
			server := serverInBucketNamespace(bucket, &components.Archive{
				ObjectStorageRef: bucket.Name, RetentionPeriodDays: 30,
			})
			source := writeCertificates(server, server.Name)
			writeCredentials(server)
			makeClusterHealthy(server, "7000000000000000001")
			expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
			suspend(server)
			hibernate(server)
			expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionTrue, string(component.Suspended))
			Expect(k8sClient.Delete(ctx, bucket)).To(Succeed())
			original := publishedContract(Default, server).Spec
			if rename {
				By("renaming the contract while the missing bucket blocks publication")
				renameContract(server, "new-contract")
			}

			By("losing the status write after the controller clears the reference")
			touched := make(chan error, 1)
			backupLists.onWithdrawal(func() { touched <- touchServer(server) })
			DeferCleanup(func() { backupLists.onWithdrawal(nil) })
			Expect(k8sClient.Delete(ctx, source)).To(Succeed())
			Eventually(touched, timeout, interval).Should(Receive(Succeed()))
			expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
			Expect(publishedContract(Default, server).Spec.CASecretRef).To(BeNil())
			Expect(conditionOf(server, v1.ConditionReady).Status).To(Equal(metav1.ConditionFalse))

			By("retrying without a watch event when the controller uses its default interval")
			r := *reconciler
			r.RetryInterval = 0
			result, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
			Expect(err).NotTo(HaveOccurred())
			Expect(result.RequeueAfter).To(Equal(defaultRetryInterval))

			By("keeping the suspension recoverable when the next cluster read fails")
			held := providerState(reconciledServer(server))
			r.APIReader = &trustReader{Reader: r.APIReader, denied: client.ObjectKeyFromObject(server)}
			err = r.renewHeldCA(ctx, held, publishedContract(Default, server), true)
			Expect(apierrors.IsForbidden(err)).To(BeTrue())
			ready := meta.FindStatusCondition(held.Status.Conditions, v1.ConditionReady)
			Expect(ready.Reason).To(Equal(v1.ReasonInvalidReference))
			stageHeldCA(held, nil)
			ready = meta.FindStatusCondition(held.Status.Conditions, v1.ConditionReady)
			Expect(ready.Reason).To(Equal(string(component.Suspended)))
			Expect(ready.Status).To(Equal(metav1.ConditionTrue))

			By("repairing trust before the archive returns")
			source.ObjectMeta = metav1.ObjectMeta{Name: source.Name, Namespace: server.Namespace}
			Expect(k8sClient.Create(ctx, source)).To(Succeed())
			Eventually(func(g Gomega) {
				g.Expect(publishedContract(g, server).Spec).To(Equal(original))
			}, timeout, interval).Should(Succeed())
			expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, string(component.Suspended))

			By("rotating the CA while the instances remain stopped")
			chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(providerState(server)), nil, nil)
			Expect(err).NotTo(HaveOccurred())
			_, next := pem.Decode(chain)
			source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
			if rename {
				backupLists.refuseCA(server.Namespace)
				DeferCleanup(backupLists.refuseCA, "")
			}
			Expect(k8sClient.Update(ctx, source)).To(Succeed())
			if rename {
				By("withdrawing the obsolete CA when the contract rejects the new one")
				Eventually(func(g Gomega) {
					g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
					g.Expect(conditionOf(server, v1.ConditionReady).Status).To(Equal(metav1.ConditionFalse))
				}, timeout, interval).Should(Succeed())
				backupLists.refuseCA("")
			}
			Eventually(func(g Gomega) {
				current := publishedContract(g, server)
				g.Expect(publicCA(g, server, current).Data).
					To(Equal(map[string][]byte{"ca.crt": source.Data["ca.crt"]}))
				current.Spec.CASecretRef = original.CASecretRef
				g.Expect(current.Spec).To(Equal(original))
			}, timeout, interval).Should(Succeed())
			expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionTrue, string(component.Suspended))
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, string(component.Suspended))
		}, Entry("on the current contract", false), Entry("during a rename", true),
	)

	It("withdraws the CA while missing archive credentials block publication", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef: bucket.Name, RetentionPeriodDays: 30,
		})
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: bucket.Name, Namespace: bucket.Namespace},
		})).To(Succeed())
		reason := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		Expect(reason.Message).To(ContainSubstring(bucket.Name))

		By("withdrawing trust if the cluster cannot be read during rotation")
		liveReads.deny(client.ObjectKeyFromObject(server))
		DeferCleanup(liveReads.deny, client.ObjectKey{})
		chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(providerState(server)), nil, nil)
		Expect(err).NotTo(HaveOccurred())
		_, next := pem.Decode(chain)
		source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
		}, "5s", interval).Should(Succeed())
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(conditionOf(server, v1.ConditionReady).Message).To(Equal(reason.Message))

		By("rotating trust independently of the missing archive credentials")
		liveReads.deny(client.ObjectKey{})
		Eventually(func(g Gomega) {
			current := publicCA(g, server, publishedContract(g, server))
			g.Expect(current.Data[components.CAKey]).To(Equal(source.Data["ca.crt"]))
		}, timeout, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, source)).To(Succeed())
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		Expect(publishedContract(Default, server).Spec.CASecretRef).To(BeNil())

		By("repairing the CA while the archive is still missing")
		source.ObjectMeta = metav1.ObjectMeta{Name: source.Name, Namespace: server.Namespace}
		Expect(k8sClient.Create(ctx, source)).To(Succeed())
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		Expect(publicCA(Default, server, publishedContract(Default, server)).Data[components.CAKey]).
			To(Equal(source.Data["ca.crt"]))
		Expect(conditionOf(server, v1.ConditionReady).Message).To(Equal(reason.Message))
	})

	It("stops trusting a replaced public Secret during an archive failure", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef: bucket.Name, RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		public := publicCA(Default, server, publishedContract(Default, server))
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: bucket.Name, Namespace: server.Namespace},
		})).To(Succeed())
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		// Hold off recreation until the unrelated Secret occupies the name.
		backupLists.refuseSecrets(server.Namespace)
		DeferCleanup(backupLists.refuseSecrets, "")
		Expect(k8sClient.Delete(ctx, public)).To(Succeed())
		other := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: public.Name, Namespace: server.Namespace},
			Data:       public.Data, Immutable: new(true),
		}
		Expect(k8sClient.Create(ctx, other)).To(Succeed())
		backupLists.refuseSecrets("")
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
		}, timeout, interval).Should(Succeed())
		var retained corev1.Secret
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(other), &retained)).To(Succeed())
		Expect(retained.ResourceVersion).To(Equal(other.ResourceVersion))
	})

	It("leaves a new external contract alone during first CA publication", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef: bucket.Name, RetentionPeriodDays: 30,
		})
		source := writeCertificates(server, server.Name)
		var leaf corev1.Secret
		key := client.ObjectKey{Namespace: server.Namespace, Name: source.Name + "-leaf"}
		Expect(k8sClient.Get(ctx, key, &leaf)).To(Succeed())
		public, _, err := components.PublicCASecret(
			providerState(server), source.Data[components.CAKey], leaf.Data[corev1.TLSCertKey],
		)
		Expect(err).NotTo(HaveOccurred())

		external := &v1.DatabaseServerConfig{
			ObjectMeta: metav1.ObjectMeta{Name: contractKey(server).Name, Namespace: server.Namespace},
			Spec: v1.DatabaseServerConfigSpec{
				Engine: v1.DatabaseEnginePostgres, Host: "external.example.com", Port: 5432,
				CASecretRef:               &v1.LocalSecretKeyRef{Name: "external-ca", Key: "ca.crt"},
				AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{Name: "external-admin"},
			},
		}

		// The archive applies after the public CA and before the first contract write.
		created := make(chan error, 1)
		objectStoreApplies.onApply(func(store *barmanobjectstore.ObjectStore) {
			if store.Namespace != server.Namespace {
				return
			}
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(public), &corev1.Secret{})
			if apierrors.IsNotFound(err) {
				return
			}
			objectStoreApplies.onApply(nil)
			if err == nil {
				err = k8sClient.Create(ctx, external)
			}
			created <- err
		})
		DeferCleanup(func() { objectStoreApplies.onApply(nil) })
		writeCredentials(server)
		Eventually(created, timeout, interval).Should(Receive(Succeed()))
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)
		current := publishedContract(Default, server)
		Expect(current.OwnerReferences).To(BeEmpty())
		Expect(current.Spec).To(Equal(external.Spec))
	})

	It("rotates the previous CA while quota blocks a new contract name", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		original := publishedContract(Default, server).Spec
		target := client.ObjectKey{Namespace: server.Namespace, Name: "blocked"}
		objectStoreApplies.refuseContract(target)
		DeferCleanup(objectStoreApplies.refuseContract, client.ObjectKey{})
		renameContract(server, target.Name)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionFalse)

		chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(providerState(server)), nil, nil)
		Expect(err).NotTo(HaveOccurred())
		_, next := pem.Decode(chain)
		source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		Eventually(func(g Gomega) {
			current := publishedContract(g, server)
			g.Expect(publicCA(g, server, current).Data["ca.crt"]).To(Equal(source.Data["ca.crt"]))
			current.Spec.CASecretRef = original.CASecretRef
			g.Expect(current.Spec).To(Equal(original))
		}, "5s", interval).Should(Succeed())
		Expect(k8sClient.Get(ctx, target, &v1.DatabaseServerConfig{})).To(MatchError(apierrors.IsNotFound, "not found"))
		Expect(conditionOf(server, v1.ConditionContractReady).Status).To(Equal(metav1.ConditionFalse))
	})

	DescribeTable(
		"rechecks the CA when a superseded contract remains", func(terminating bool) {
			server := serverInNamespace(nil)
			source := writeCertificates(server, server.Name)
			writeCredentials(server)
			expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
			original := publishedContract(Default, server)
			var denied <-chan struct{}
			if terminating {
				original.Finalizers = append(original.Finalizers, testHoldFinalizer)
				Expect(k8sClient.Update(ctx, original)).To(Succeed())
				DeferCleanup(func() {
					Eventually(func(g Gomega) {
						held := publishedContract(g, server)
						held.Finalizers = nil
						g.Expect(k8sClient.Update(ctx, held)).To(Succeed())
					}, timeout, interval).Should(Succeed())
				})
			} else {
				denied = backupLists.protectContract(contractKey(server))
				DeferCleanup(func() { backupLists.protectContract(client.ObjectKey{}) })
			}
			renameContract(server, "replacement")
			if terminating {
				Eventually(func(g Gomega) {
					g.Expect(publishedContract(g, server).DeletionTimestamp).NotTo(BeNil())
				}, timeout, interval).Should(Succeed())
			} else {
				Eventually(denied, timeout).Should(BeClosed())
			}

			chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(providerState(server)), nil, nil)
			Expect(err).NotTo(HaveOccurred())
			_, next := pem.Decode(chain)
			source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
			Expect(k8sClient.Update(ctx, source)).To(Succeed())
			Eventually(func(g Gomega) {
				var replacement v1.DatabaseServerConfig
				key := client.ObjectKey{Namespace: server.Namespace, Name: "replacement"}
				g.Expect(k8sClient.Get(ctx, key, &replacement)).To(Succeed())
				g.Expect(publicCA(g, server, &replacement).Data["ca.crt"]).To(Equal(source.Data["ca.crt"]))
				held := publishedContract(g, server)
				if terminating {
					g.Expect(held.Spec.CASecretRef).To(BeNil())
				} else {
					g.Expect(held.Spec.CASecretRef).To(Equal(replacement.Spec.CASecretRef))
				}
			}, "5s", interval).Should(Succeed())
		}, Entry("after a denied delete", false), Entry("under a finalizer", true),
	)

	It("withdraws trust from the previous contract during a blocked rename", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		writeCredentials(server)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		held := publishedContract(Default, server)
		stranger := &v1.DatabaseServerConfig{
			ObjectMeta: metav1.ObjectMeta{Name: "occupied", Namespace: server.Namespace},
			Spec:       held.Spec,
		}
		Expect(k8sClient.Create(ctx, stranger)).To(Succeed())
		renameContract(server, stranger.Name)
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)

		By("removing the label while the controller reference still identifies the server")
		held = publishedContract(Default, server)
		delete(held.Labels, labels.DatabaseServerKey)
		Expect(k8sClient.Update(ctx, held)).To(Succeed())
		Expect(k8sClient.Delete(ctx, source)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
		}, timeout, interval).Should(Succeed())
		var retained v1.DatabaseServerConfig
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(stranger), &retained)).To(Succeed())
		Expect(retained.Spec).To(Equal(stranger.Spec))

		By("restoring trust on the old name without taking over the new one")
		source.ObjectMeta = metav1.ObjectMeta{Name: source.Name, Namespace: server.Namespace}
		Expect(k8sClient.Create(ctx, source)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(Equal(held.Spec.CASecretRef))
		}, timeout, interval).Should(Succeed())
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)
	})

	It("refuses a public Secret name held by an unrelated Secret", func() {
		server := serverInNamespace(nil)
		source := writeCertificates(server, server.Name)
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: server.Namespace, Name: source.Name + "-leaf"},
		}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(secret), secret)).To(Succeed())
		desired, _, err := components.PublicCASecret(
			providerState(server),
			source.Data["ca.crt"],
			secret.Data[corev1.TLSCertKey],
		)
		Expect(err).NotTo(HaveOccurred())

		unrelated := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: server.Namespace, Name: desired.Name},
			Data:       map[string][]byte{"keep": []byte("untouched")},
		}
		Expect(k8sClient.Create(ctx, unrelated)).To(Succeed())
		writeCredentials(server)
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(apierrors.IsNotFound(k8sClient.Get(ctx, contractKey(server), &v1.DatabaseServerConfig{}))).To(BeTrue())

		var still corev1.Secret
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(unrelated), &still)).To(Succeed())
		Expect(still.ResourceVersion).To(Equal(unrelated.ResourceVersion))
		Expect(k8sClient.Delete(ctx, unrelated)).To(Succeed())
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
	})

	DescribeTable(
		"renews the recovery CA while the original cluster has another owner", func(rename bool) {
			server, from := archivingServer()
			request := askForRecovery(server, from.Add(time.Hour))
			recoverySucceeds(server)
			record := expectAnsweredRecovery(server, request.RequestID)
			Expect(record.Result).To(Equal(v1.RecoveryResultCompleted))
			original := publishedContract(Default, server)

			key := client.ObjectKeyFromObject(server)
			var previous cnpgv1.Cluster
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, &previous)).To(Succeed())
				g.Expect(previous.UID).To(Equal(record.PreviousClusterUID))
				previous.OwnerReferences = nil
				g.Expect(k8sClient.Update(ctx, &previous)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonPostgresVersionUncertain)
			if rename {
				renameContract(server, "new-contract")
			}

			source := writeCertificates(server, record.Cluster)
			chain, _, err := cert.GenerateSelfSignedCertKey(original.Spec.Host, nil, nil)
			Expect(err).NotTo(HaveOccurred())
			_, next := pem.Decode(chain)
			source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
			Expect(k8sClient.Update(ctx, source)).To(Succeed())

			Eventually(func(g Gomega) {
				live := publishedContract(g, server)
				g.Expect(live.UID).To(Equal(original.UID))
				g.Expect(live.Spec.Host).To(Equal(original.Spec.Host))
				g.Expect(live.Spec.CASecretRef).NotTo(Equal(original.Spec.CASecretRef))
				g.Expect(publicCA(g, server, live).Data[components.CAKey]).To(Equal(source.Data[components.CAKey]))
				g.Expect(publishedOutcome(live)).To(Equal(publishedOutcome(original)))
			}, timeout, interval).Should(Succeed())

			result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
			Expect(result.RequeueAfter).To(BeNumerically(">", 0))
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonPostgresVersionUncertain)
			Expect(mustCluster(Default, key)).To(Equal(&previous))
		}, Entry("on the current contract", false), Entry("on a held contract during a rename", true),
	)
})
