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

package camundamanagementcluster

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
)

var _ = Describe("Orchestration cluster attachment", func() {
	It("claims the clusters that the selector matches", func() {
		s := newScenario(withSelector(map[string]string{"tier": "production"}))
		served := createOrchestrationCluster(s, map[string]string{"tier": "production"}, true)
		other := createOrchestrationCluster(s, map[string]string{"tier": "staging"}, true)

		expectAttached(s.mc, served)

		Expect(readOrchestrationCluster(Default, other).Annotations).NotTo(
			HaveKey(components.ClaimAnnotation),
		)
	})

	It("claims no cluster while the selector is unset", func() {
		s := newScenario()
		cluster := createOrchestrationCluster(s, map[string]string{"tier": "production"}, true)

		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Status.Clusters).To(BeEmpty())
			g.Expect(readOrchestrationCluster(g, cluster).Annotations).NotTo(
				HaveKey(components.ClaimAnnotation),
			)
		}, timeout, interval).Should(Succeed())
	})

	It("withdraws the claim when the selector is unset again", func() {
		s := newScenario(withSelector(map[string]string{}))
		cluster := createOrchestrationCluster(s, nil, true)

		expectAttached(s.mc, cluster)

		Eventually(func(g Gomega) {
			latest := readManagementCluster(g, s.mc)
			latest.Spec.ClusterSelector = nil
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		expectClaimWithdrawn(cluster)
	})

	It("reports a cluster that another management plane serves", func() {
		s := newScenario(withSelector(map[string]string{}))
		claimed := createOrchestrationCluster(s, nil, true)

		Eventually(func(g Gomega) {
			latest := readOrchestrationCluster(g, claimed)
			latest.Annotations = map[string]string{components.ClaimAnnotation: "other-ns/other-management"}
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			row := rowOf(g, s.mc, claimed)
			g.Expect(row.Attached).To(BeFalse())
			g.Expect(row.Reason).To(Equal(v1.ReasonClaimedElsewhere))
			g.Expect(readOrchestrationCluster(g, claimed).Annotations).To(
				HaveKeyWithValue(components.ClaimAnnotation, "other-ns/other-management"),
			)
		}, timeout, interval).Should(Succeed())
	})

	It("reports a cluster that publishes no gateway endpoints", func() {
		s := newScenario(withSelector(map[string]string{}))
		starting := createOrchestrationCluster(s, nil, false)

		Eventually(func(g Gomega) {
			row := rowOf(g, s.mc, starting)
			g.Expect(row.Attached).To(BeFalse())
			g.Expect(row.Reason).To(Equal(v1.ReasonNotReady))
			g.Expect(readOrchestrationCluster(g, starting).Annotations).To(
				HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(s.mc)),
			)
		}, timeout, interval).Should(Succeed())
	})

	// Web Modeler deploys to an oidc cluster with the bearer token of the
	// person who is signed in, and that token is issued by the identity
	// provider of the management plane. A cluster on another issuer refuses
	// every such deployment, so the management plane must not offer it.
	It("leaves an oidc cluster that trusts another issuer out of the clusters it serves", func() {
		mc := newManagementCluster("camunda", "identity-db")
		mc.Spec.ClusterSelector = &metav1.LabelSelector{}

		platform := newPlatformConfig(mc.Namespace)
		elsewhere := newPlatformConfig(mc.Namespace)
		elsewhere.Spec.Auth.OIDC.IssuerURL = otherIssuerURL

		trusting := readyCluster("cc-trusting", mc.Namespace, platform.Name)
		trusting.Annotations = map[string]string{components.ClaimAnnotation: ClaimValue(mc)}
		wrongIssuer := readyCluster("cc-wrong-issuer", mc.Namespace, elsewhere.Name)
		wrongIssuer.Annotations = map[string]string{components.ClaimAnnotation: ClaimValue(mc)}

		reader := readerWith(platform, elsewhere, trusting, wrongIssuer)
		r := &Reconciler{Client: refusingClient(), APIReader: reader, Scheme: k8sClient.Scheme()}

		clusters, err := r.listClusters(ctx)
		Expect(err).NotTo(HaveOccurred())

		attached, rows, err := r.attachedClusters(ctx, mc, clusters, nil, oidcProvider(issuerURL))

		Expect(err).NotTo(HaveOccurred())
		Expect(attached).To(HaveLen(1))
		Expect(attached[0].Name).To(Equal(trusting.Name))
		Expect(rows).To(HaveLen(2))
		Expect(rows[0].Attached).To(BeTrue())
		Expect(rows[1].Attached).To(BeFalse())
		Expect(rows[1].Reason).To(Equal(v1.ReasonInvalidReference))
		Expect(rows[1].Message).To(ContainSubstring(otherIssuerURL))
		Expect(rows[1].Message).To(ContainSubstring(issuerURL))
	})

	// A spec that a failed check never deployed must not reach Hub, so the
	// plane takes the version that the cluster publishes.
	It("lists the connectors version that a cluster publishes, and reads no preset or release", func() {
		mc := newManagementCluster("camunda", "identity-db")
		mc.Spec.ClusterSelector = &metav1.LabelSelector{}
		mc.Spec.Hub = &v1.HubSpec{}

		platform := newPlatformConfig(mc.Namespace)
		preset := &v1.CamundaClusterPreset{
			ObjectMeta: metav1.ObjectMeta{Name: "shared-preset"},
			Spec: v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{
				Connectors: &v1.ConnectorsSpec{Enabled: new(true), Version: "8.9.7"},
			}},
		}
		release := &v1.CamundaRelease{
			ObjectMeta: metav1.ObjectMeta{Name: "shared-release"},
			Spec:       v1.CamundaReleaseSpec{Version: "8.9.4"},
		}
		objects := []client.Object{platform, preset, release}
		published := map[string]string{"cc-deployed": "8.9.5", "cc-new": ""}
		for _, name := range []string{"cc-deployed", "cc-new"} {
			cluster := readyCluster(name, mc.Namespace, platform.Name)
			cluster.Annotations = map[string]string{components.ClaimAnnotation: ClaimValue(mc)}
			cluster.Spec.PresetRef = preset.Name
			cluster.Spec.ReleaseRef = release.Name
			cluster.Status.ConnectorsVersion = published[name]
			objects = append(objects, cluster)
		}

		reads := map[string]int{}
		r := &Reconciler{
			Client:    refusingClient(),
			APIReader: countingReader(reads, objects...),
			Scheme:    k8sClient.Scheme(),
		}
		clusters, err := r.listClusters(ctx)
		Expect(err).NotTo(HaveOccurred())

		attached, _, err := r.attachedClusters(ctx, mc, clusters, nil, oidcProvider(issuerURL))

		Expect(err).NotTo(HaveOccurred())
		Expect(attached).To(HaveLen(2))
		Expect(attached[0].ConnectorsVersion).To(Equal("8.9.5"))
		Expect(attached[1].ConnectorsVersion).To(BeEmpty(), "a version that no deployment published stays out")
		Expect(reads[fmt.Sprintf("%T", preset)]).To(BeZero())
		Expect(reads[fmt.Sprintf("%T", release)]).To(BeZero())
	})

	It("attaches an oidc cluster whose issuer differs only in case and a trailing slash", func() {
		s := newScenario(withSelector(map[string]string{}))
		variant := createPlatformConfig(s.namespace, "https://LOGIN.Example.com/")
		cluster := createOrchestrationClusterOn(s, nil, true, variant)

		expectAttached(s.mc, cluster)
	})

	It("withdraws the claim from a cluster that leaves the selector", func() {
		s := newScenario(withSelector(map[string]string{"tier": "production"}))
		cluster := createOrchestrationCluster(s, map[string]string{"tier": "production"}, true)

		expectAttached(s.mc, cluster)

		Eventually(func(g Gomega) {
			latest := readOrchestrationCluster(g, cluster)
			latest.Labels = map[string]string{"tier": "staging"}
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		expectClaimWithdrawn(cluster)
	})

	// A claim that waits for a reference of the management cluster keeps
	// another management plane from taking the cluster, and the withdrawal
	// reads none of those references.
	It("releases a deselected cluster while a reference of the management cluster is broken", func() {
		api := newClusterUserAPI()
		s := newScenario(withSelector(map[string]string{}), withConsole, withWebModeler)
		cluster := createBasicCluster(s, api.URL())

		expectAttached(s.mc, cluster)
		password := components.WebModelerClusterUserSecretName(s.mc, cluster.UID)
		Eventually(func(g Gomega) {
			g.Expect(pingOf(g, cluster)).NotTo(BeEmpty())
			readSecret(g, s.namespace, password)
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		By("removing the platform config that the management cluster names")
		Expect(k8sClient.Delete(ctx, &v1.CamundaPlatformConfig{
			ObjectMeta: metav1.ObjectMeta{Name: s.mc.Spec.PlatformConfigRef},
		})).To(Succeed())
		expectReadyReason(s.mc, v1.ReasonInvalidReference)

		By("unsetting the selector while the reference is still broken")
		Eventually(func(g Gomega) {
			latest := readManagementCluster(g, s.mc)
			latest.Spec.ClusterSelector = nil
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeFalse())
			expectSecretGone(g, s.namespace, password)
			g.Expect(pingOf(g, cluster)).To(BeEmpty())
			g.Expect(readOrchestrationCluster(g, cluster).Annotations).NotTo(
				HaveKey(components.ClaimAnnotation),
			)
		}, timeout, interval).Should(Succeed())

		ready := conditionOf(Default, s.mc, v1.ConditionReady)
		Expect(ready.Status).To(Equal(metav1.ConditionFalse))
		Expect(ready.Reason).To(Equal(v1.ReasonInvalidReference))
	})

	// The claim goes last on this path too: a claim that went first would let
	// another management plane adopt the web-modeler user that this one still
	// has to remove.
	It("holds the claim of a deselected cluster whose user it could not remove", func() {
		api := newClusterUserAPI()
		s := newScenario(withSelector(map[string]string{}), withWebModeler)
		cluster := createBasicCluster(s, api.URL())

		expectAttached(s.mc, cluster)
		Eventually(func(g Gomega) {
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		By("removing the platform config that the management cluster names")
		Expect(k8sClient.Delete(ctx, &v1.CamundaPlatformConfig{
			ObjectMeta: metav1.ObjectMeta{Name: s.mc.Spec.PlatformConfigRef},
		})).To(Succeed())
		expectReadyReason(s.mc, v1.ReasonInvalidReference)

		By("unsetting the selector while the cluster refuses every removal")
		api.FailNext("deleteUser", failureBudget)
		Eventually(func(g Gomega) {
			latest := readManagementCluster(g, s.mc)
			latest.Spec.ClusterSelector = nil
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Consistently(func(g Gomega) {
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
			g.Expect(readOrchestrationCluster(g, cluster).Annotations).To(
				HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(s.mc)),
			)
		}, 5*time.Second, interval).Should(Succeed())

		api.FailNext("deleteUser", 0)
		Eventually(func(g Gomega) {
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeFalse())
			g.Expect(readOrchestrationCluster(g, cluster).Annotations).NotTo(
				HaveKey(components.ClaimAnnotation),
			)
		}, timeout, interval).Should(Succeed())
	})

	// A refused claim concerns one cluster: the cluster changed while the
	// reconcile ran, and its own event brings the next one. The API server is
	// reachable, so every other cluster must still converge in this pass.
	It("refuses the second of two management clusters that claim one cluster at once", func() {
		// Two management clusters that read an unclaimed cluster at the same
		// time both try the claim. The annotation belongs to the manager of
		// the first, and the API server refuses the second without forced
		// ownership, so one holder remains and the other reads it on its next
		// pass.
		s := newScenario(withSelector(map[string]string{"unmatched": "none"}))
		cluster := createOrchestrationCluster(s, nil, true)

		first := newManagementCluster("first-plane", "identity-db")
		first.UID = types.UID("11111111-1111-1111-1111-111111111111")
		second := newManagementCluster("second-plane", "identity-db")
		second.UID = types.UID("22222222-2222-2222-2222-222222222222")
		r := &Reconciler{Client: k8sClient, APIReader: k8sClient, Scheme: k8sClient.Scheme()}

		var latest v1.CamundaCluster
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		Expect(r.claim(ctx, first, &latest)).To(Succeed())

		err := r.claim(ctx, second, &latest)
		Expect(apierrors.IsConflict(err)).To(BeTrue(), "the second claim must be refused, got: %v", err)
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		Expect(latest.Annotations).To(HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(first)))

		// The holder withdraws, and the other takes the cluster on its next
		// pass.
		Expect(r.withdrawClaim(ctx, first, &latest)).To(Succeed())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		Expect(r.claim(ctx, second, &latest)).To(Succeed())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		Expect(latest.Annotations).To(HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(second)))
	})

	It("serves only the namespaces that the namespaceSelector matches", func() {
		s := newScenario(withSelector(map[string]string{}), withNamespaceSelector(map[string]string{"team": "a"}))

		setNamespaceLabels(s.namespace, map[string]string{"team": "a"})
		inside := createOrchestrationCluster(s, nil, true)

		outside := inside.DeepCopy()
		outside.ObjectMeta = metav1.ObjectMeta{
			Name:      "cc-" + utilrand.String(8),
			Namespace: newTestNamespace(),
		}
		outside.ResourceVersion = ""
		outside.Status = v1.CamundaClusterStatus{}
		Expect(k8sClient.Create(ctx, outside)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, outside) })

		Eventually(func(g Gomega) {
			g.Expect(readOrchestrationCluster(g, inside).Annotations).To(
				HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(s.mc)),
			)
			g.Expect(readOrchestrationCluster(g, outside).Annotations).NotTo(HaveKey(components.ClaimAnnotation))
			latest := readManagementCluster(g, s.mc)
			g.Expect(latest.Status.Clusters).To(HaveLen(1))
			g.Expect(latest.Status.Clusters[0].Name).To(Equal(inside.Name))
		}, timeout, interval).Should(Succeed())

		// The namespace leaves the bound, and the claim goes with it.
		setNamespaceLabels(s.namespace, nil)
		Eventually(func(g Gomega) {
			g.Expect(readOrchestrationCluster(g, inside).Annotations).NotTo(HaveKey(components.ClaimAnnotation))
			g.Expect(readManagementCluster(g, s.mc).Status.Clusters).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
	})

	It("goes on when the API server refuses one claim", func() {
		mc := newManagementCluster("camunda", "identity-db")
		mc.Spec.ClusterSelector = &metav1.LabelSelector{}

		platform := newPlatformConfig(mc.Namespace)
		held := readyCluster("cc-held", mc.Namespace, platform.Name)
		held.Annotations = map[string]string{components.ClaimAnnotation: ClaimValue(mc)}
		refused := readyCluster("cc-refused", mc.Namespace, platform.Name)

		r := &Reconciler{
			Client:    refusingClient(),
			APIReader: readerWith(platform, held, refused),
			Scheme:    k8sClient.Scheme(),
		}

		clusters, err := r.listClusters(ctx)
		Expect(err).NotTo(HaveOccurred())

		attached, rows, err := r.attachedClusters(ctx, mc, clusters, nil, oidcProvider(issuerURL))

		Expect(err).NotTo(HaveOccurred())
		Expect(attached).To(HaveLen(1))
		Expect(attached[0].Name).To(Equal(held.Name))
		Expect(rows).To(HaveLen(2))
		Expect(rows[0].Attached).To(BeTrue())
		Expect(rows[1].Attached).To(BeFalse())
		Expect(rows[1].Reason).To(Equal(v1.ReasonNotReady))
	})

	It("withdraws every claim with the management cluster", func() {
		s := newScenario(withSelector(map[string]string{}))
		cluster := createOrchestrationCluster(s, nil, true)

		expectAttached(s.mc, cluster)

		Expect(deleteManagementCluster(s.mc)).To(Succeed())

		expectClaimWithdrawn(cluster)
	})
})

// withSelector sets spec.clusterSelector of the management cluster under test.
func withSelector(matchLabels map[string]string) func(f *fixture) {
	return func(f *fixture) {
		f.mc.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: matchLabels}
	}
}

func withNamespaceSelector(matchLabels map[string]string) func(f *fixture) {
	return func(f *fixture) {
		f.mc.Spec.NamespaceSelector = &metav1.LabelSelector{MatchLabels: matchLabels}
	}
}

// userEnv is an entry that the user of an orchestration cluster set. Every
// cluster of a scenario carries it, so a spec can pin that the management
// plane owns the ping entries and leaves the rest of spec.extraEnv alone.
var userEnv = corev1.EnvVar{Name: "USER_SETTING", Value: "1"}

// setNamespaceLabels replaces the labels of a namespace.
func setNamespaceLabels(name string, set map[string]string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var namespace corev1.Namespace
		g.Expect(k8sClient.Get(ctx, client.ObjectKey{Name: name}, &namespace)).To(Succeed())
		namespace.Labels = set
		g.Expect(k8sClient.Update(ctx, &namespace)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// newTestNamespace creates a namespace of its own and returns its name.
func newTestNamespace() string {
	GinkgoHelper()

	namespace := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "ns-" + utilrand.String(8)}}
	Expect(k8sClient.Create(ctx, namespace)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, namespace) })

	return namespace.Name
}

// createOrchestrationCluster creates a CamundaCluster in the namespace of the
// scenario with the given labels. A ready cluster publishes its gateway
// endpoints, the way its own controller does once it is up. Every entry of
// extraEnv joins userEnv in spec.extraEnv, under the field manager of the
// test client.
func createOrchestrationCluster(
	s scenario,
	clusterLabels map[string]string,
	ready bool,
	extraEnv ...corev1.EnvVar,
) *v1.CamundaCluster {
	GinkgoHelper()

	return createOrchestrationClusterOn(s, clusterLabels, ready, s.mc.Spec.PlatformConfigRef, extraEnv...)
}

// createOrchestrationClusterOn creates a CamundaCluster that reads the named
// platform config, which is how a spec puts a cluster on another identity
// provider than the management plane.
func createOrchestrationClusterOn(
	s scenario,
	clusterLabels map[string]string,
	ready bool,
	platformRef string,
	extraEnv ...corev1.EnvVar,
) *v1.CamundaCluster {
	GinkgoHelper()

	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "cc-" + utilrand.String(8),
			Namespace: s.namespace,
			Labels:    clusterLabels,
		},
		Spec: v1.CamundaClusterSpec{
			Version:           "8.9.4",
			Storage:           &v1.ClusterStorage{Search: "storage"},
			PlatformConfigRef: platformRef,
			ExtraEnv:          append([]corev1.EnvVar{userEnv}, extraEnv...),
		},
	}
	Expect(k8sClient.Create(ctx, cluster)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, cluster) })

	if ready {
		publishGateway(cluster, "http://"+cluster.Name+"-gateway."+s.namespace+".svc:8080")
	}

	return cluster
}

// publishGateway writes the gateway binding that the controller of cluster
// would publish, with restEndpoint as its REST address.
func publishGateway(cluster *v1.CamundaCluster, restEndpoint string) {
	GinkgoHelper()

	// The management plane can claim the cluster as soon as it exists, and
	// the claim moves the resourceVersion under this write.
	Eventually(func(g Gomega) {
		var latest v1.CamundaCluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		latest.Status.Gateway = &v1.GatewayBinding{
			GRPCEndpoint: cluster.Name + "-gateway." + cluster.Namespace + ".svc:26500",
			RESTEndpoint: restEndpoint,
		}
		g.Expect(k8sClient.Status().Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// createPlatformConfig creates a CamundaPlatformConfig on the given issuer and
// returns its name.
func createPlatformConfig(namespace, issuer string) string {
	GinkgoHelper()

	platform := newPlatformConfig(namespace)
	platform.Spec.Auth.OIDC.IssuerURL = issuer
	Expect(k8sClient.Create(ctx, platform)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, platform) })

	return platform.Name
}

// oidcProvider returns the resolved identity provider of a management plane
// that serves one issuer to browsers and containers alike.
func oidcProvider(issuer string) components.IdentityProvider {
	return components.IdentityProvider{IssuerURL: issuer, IssuerBackendURL: issuer}
}

// readyCluster returns a CamundaCluster that publishes its gateway endpoints.
// It is never created: the specs that use it drive a Reconciler that reads
// through a fake client.
func readyCluster(name, namespace, platformRef string) *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, UID: types.UID(name)},
		Spec: v1.CamundaClusterSpec{
			Version:           "8.9.4",
			Storage:           &v1.ClusterStorage{Search: "storage"},
			PlatformConfigRef: platformRef,
		},
		Status: v1.CamundaClusterStatus{Gateway: &v1.GatewayBinding{
			GRPCEndpoint: name + "-gateway." + namespace + ".svc:26500",
			RESTEndpoint: "http://" + name + "-gateway." + namespace + ".svc:8080",
		}},
	}
}

// readerWith returns a reader that holds the given objects.
func readerWith(objects ...client.Object) client.Reader {
	return fake.NewClientBuilder().WithScheme(k8sClient.Scheme()).WithObjects(objects...).Build()
}

// countingReader returns a reader that holds the given objects and counts
// each Get and each List in reads, by the type of the object or the list.
func countingReader(reads map[string]int, objects ...client.Object) client.Reader {
	return fake.NewClientBuilder().
		WithScheme(k8sClient.Scheme()).
		WithObjects(objects...).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(
				ctx context.Context,
				c client.WithWatch,
				key client.ObjectKey,
				obj client.Object,
				opts ...client.GetOption,
			) error {
				reads[fmt.Sprintf("%T", obj)]++

				return c.Get(ctx, key, obj, opts...)
			},
			List: func(
				ctx context.Context,
				c client.WithWatch,
				list client.ObjectList,
				opts ...client.ListOption,
			) error {
				reads[fmt.Sprintf("%T", list)]++

				return c.List(ctx, list, opts...)
			},
		}).
		Build()
}

// refusingClient returns a client that answers every apply with a conflict,
// the way the API server answers an apply against a cluster that changed
// under the UID precondition of the claim.
func refusingClient() client.Client {
	return fake.NewClientBuilder().
		WithScheme(k8sClient.Scheme()).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(
				_ context.Context,
				_ client.WithWatch,
				obj client.Object,
				_ client.Patch,
				_ ...client.PatchOption,
			) error {
				return apierrors.NewConflict(
					v1.GroupVersion.WithResource("camundaclusters").GroupResource(),
					obj.GetName(),
					errors.New("uid mismatch"),
				)
			},
		}).
		Build()
}

// readOrchestrationCluster reads a CamundaCluster as the API server holds it
// now.
func readOrchestrationCluster(g Gomega, cluster *v1.CamundaCluster) *v1.CamundaCluster {
	var latest v1.CamundaCluster
	g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())

	return &latest
}

// rowOf reads the status.clusters row of one orchestration cluster and asserts
// that the management cluster reports it.
func rowOf(g Gomega, mc *v1.CamundaManagementCluster, cluster *v1.CamundaCluster) v1.AttachedClusterStatus {
	for _, row := range readManagementCluster(g, mc).Status.Clusters {
		if row.Name == cluster.Name && row.Namespace == cluster.Namespace {
			return row
		}
	}
	g.Expect(false).To(BeTrue(), "no status.clusters row for %s/%s", cluster.Namespace, cluster.Name)

	return v1.AttachedClusterStatus{}
}

// expectAttached polls until the management cluster serves the orchestration
// cluster: the claim is on it and its row reports it attached.
func expectAttached(mc *v1.CamundaManagementCluster, cluster *v1.CamundaCluster) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		g.Expect(readOrchestrationCluster(g, cluster).Annotations).To(
			HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(mc)),
		)
		g.Expect(rowOf(g, mc, cluster).Attached).To(BeTrue())
	}, timeout, interval).Should(Succeed())
}

// expectClaimWithdrawn polls until no claim is left on the orchestration
// cluster.
func expectClaimWithdrawn(cluster *v1.CamundaCluster) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		g.Expect(readOrchestrationCluster(g, cluster).Annotations).NotTo(
			HaveKey(components.ClaimAnnotation),
		)
	}, timeout, interval).Should(Succeed())
}

// TestNormalizeIssuer pins what the comparison of two issuer URLs ignores and
// what it keeps. A port, a path, and the case of a path all select a different
// issuer, so none of them may be normalized away.
func TestNormalizeIssuer(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ in, want string }{
		"unchanged":        {"https://login.example.com/realms/camunda", "https://login.example.com/realms/camunda"},
		"trailing slash":   {"https://login.example.com/", "https://login.example.com"},
		"trailing slashes": {"https://login.example.com/realms/camunda//", "https://login.example.com/realms/camunda"},
		"host case":        {"https://LOGIN.Example.COM/realms", "https://login.example.com/realms"},
		"scheme case":      {"HTTPS://login.example.com", "https://login.example.com"},
		"path case kept":   {"https://login.example.com/Realms/Camunda", "https://login.example.com/Realms/Camunda"},
		"port kept":        {"https://login.example.com:8443/realms", "https://login.example.com:8443/realms"},
		"unparseable":      {"https://login.example.com/%zz/", "https://login.example.com/%zz"},
		"empty":            {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, normalizeIssuer(tc.in))
		})
	}
}

// TestTrustsIssuer pins that a cluster may name either issuer form of the
// management plane. A Keycloak that the operator runs carries two: the one a
// browser reaches, which every token names, and the in-cluster one.
func TestTrustsIssuer(t *testing.T) {
	t.Parallel()

	provider := components.IdentityProvider{
		IssuerURL:        "https://keycloak.example.com/realms/camunda",
		IssuerBackendURL: "http://keycloak.camunda.svc:8080/auth/realms/camunda",
	}

	assert.True(t, trustsIssuer("https://keycloak.example.com/realms/camunda/", provider))
	assert.True(t, trustsIssuer("http://KEYCLOAK.camunda.svc:8080/auth/realms/camunda", provider))
	assert.False(t, trustsIssuer("https://keycloak.example.com/realms/other", provider))
	assert.False(t, trustsIssuer("", provider))
}
