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
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
)

var _ = Describe("Console and the ping of the clusters it lists", func() {
	It("deploys Console next to Management Identity", func() {
		s := newScenario(withConsole)

		expectReadyWhileStamping(
			s.mc,
			client.ObjectKey{Namespace: s.namespace, Name: components.IdentityName(s.mc)},
			client.ObjectKey{Namespace: s.namespace, Name: components.ConsoleName(s.mc)},
		)

		var workload appsv1.Deployment
		key := client.ObjectKey{Namespace: s.namespace, Name: components.ConsoleName(s.mc)}
		Expect(k8sClient.Get(ctx, key, &workload)).To(Succeed())
		Expect(workload.Spec.Template.Spec.Containers[0].Env).To(ContainElement(
			corev1.EnvVar{Name: "CAMUNDA_CONSOLE_EXPERIMENTAL_DISCOVERY_MODE", Value: "true"},
		))

		var svc corev1.Service
		Expect(k8sClient.Get(ctx, key, &svc)).To(Succeed())
	})

	It("points every attached cluster at Console", func() {
		s := newScenario(withSelector(map[string]string{}), withConsole)
		cluster := createOrchestrationCluster(s, nil, true)

		expectAttached(s.mc, cluster)

		Eventually(func(g Gomega) {
			g.Expect(pingOf(g, cluster)).To(Equal(map[string]string{
				"CAMUNDA_CONSOLE_PING_ENABLED":     "true",
				"CAMUNDA_CONSOLE_PING_ENDPOINT":    components.ConsoleServiceURL(s.mc),
				"CAMUNDA_CONSOLE_PING_CLUSTERNAME": cluster.Name,
				"CAMUNDA_CONSOLE_PING_PINGPERIOD":  "1m",
			}))
			expectUserEnvKept(g, cluster)
		}, timeout, interval).Should(Succeed())
	})

	// The claim and the ping are two server-side applies against one cluster.
	// Under a single field manager each one would strip what the other wrote,
	// and the two would take turns for as long as the management plane runs.
	It("keeps the claim and the ping side by side", func() {
		s := newScenario(withSelector(map[string]string{}), withConsole)
		cluster := createOrchestrationCluster(s, nil, true)

		expectAttached(s.mc, cluster)
		expectPingApplied(cluster, s.mc)

		Consistently(func(g Gomega) {
			latest := readOrchestrationCluster(g, cluster)
			g.Expect(latest.Annotations).To(HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(s.mc)))
			g.Expect(components.PingsConsole(latest.Spec.ExtraEnv, components.ConsoleServiceURL(s.mc))).
				To(BeTrue())
		}, "3s", interval).Should(Succeed())
	})

	// The merge inside one entry is per field, so the value of the operator
	// would land next to the valueFrom of the person, and the API server
	// refuses an entry that carries both. The operator owns the four names, so
	// the entry goes before the apply and the ping of the operator takes its
	// place.
	It("replaces a ping entry that a person set with valueFrom", func() {
		s := newScenario(withSelector(map[string]string{}), withConsole)
		cluster := createOrchestrationCluster(s, nil, true, corev1.EnvVar{
			Name: "CAMUNDA_CONSOLE_PING_ENDPOINT",
			ValueFrom: &corev1.EnvVarSource{
				ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: "console-of-the-user"},
					Key:                  "endpoint",
				},
			},
		})

		expectAttached(s.mc, cluster)

		Eventually(func(g Gomega) {
			g.Expect(pingOf(g, cluster)).To(Equal(map[string]string{
				"CAMUNDA_CONSOLE_PING_ENABLED":     "true",
				"CAMUNDA_CONSOLE_PING_ENDPOINT":    components.ConsoleServiceURL(s.mc),
				"CAMUNDA_CONSOLE_PING_CLUSTERNAME": cluster.Name,
				"CAMUNDA_CONSOLE_PING_PINGPERIOD":  "1m",
			}))
			expectUserEnvKept(g, cluster)
		}, timeout, interval).Should(Succeed())

		// The removal runs once. A second one would say that the apply keeps
		// failing, which is the reconcile loop this replaces.
		Consistently(func(g Gomega) {
			g.Expect(entryOf(g, cluster, "CAMUNDA_CONSOLE_PING_ENDPOINT").ValueFrom).To(BeNil())
			g.Expect(rowOf(g, s.mc, cluster).Attached).To(BeTrue())
		}, "3s", interval).Should(Succeed())
	})

	// The entry is gone once the management plane replaces it, so the event
	// is the only place that says what it held and who wrote it.
	It("names the entry and the field manager of a ping entry it removed", func() {
		s := newScenario()
		cluster := createOrchestrationCluster(s, nil, true)
		applyEnvAs("a-person", cluster, corev1.EnvVar{
			Name: "CAMUNDA_CONSOLE_PING_CLUSTERNAME",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{FieldPath: "metadata.name"},
			},
		})

		recorder := events.NewFakeRecorder(4)
		r := &Reconciler{
			Client:        k8sClient,
			APIReader:     k8sClient,
			Scheme:        k8sClient.Scheme(),
			EventRecorder: recorder,
		}
		latest := readOrchestrationCluster(Default, cluster)

		Expect(r.removePingCollisions(ctx, s.mc, latest)).To(Succeed())

		Expect(readOrchestrationCluster(Default, cluster).Spec.ExtraEnv).To(ConsistOf(userEnv))
		Expect(recorder.Events).To(Receive(And(
			ContainSubstring("CAMUNDA_CONSOLE_PING_CLUSTERNAME"),
			ContainSubstring(`"a-person"`),
		)))

		// A cluster that carries no colliding entry is left alone, so the
		// next reconcile removes nothing and reports nothing.
		Expect(r.removePingCollisions(ctx, s.mc, readOrchestrationCluster(Default, cluster))).To(Succeed())
		Expect(recorder.Events).NotTo(Receive())
	})

	// Console runs on Camunda 8.9 only, and a plane serves no cluster of a
	// newer minor than its Management Identity. A cluster that moves to 8.10
	// therefore leaves the Console plane, and its ping goes with it.
	It("withdraws the ping from a cluster that moves to 8.10", func() {
		s := newScenario(withSelector(map[string]string{}), withConsole)
		cluster := createOrchestrationCluster(s, nil, true)

		expectPingApplied(cluster, s.mc)
		publishVersion(cluster, "8.10.0")

		expectPingWithdrawn(cluster, s.mc)
		Eventually(func(g Gomega) {
			g.Expect(rowOf(g, s.mc, cluster).Reason).To(Equal(v1.ReasonUnsupportedVersion))
		}, timeout, interval).Should(Succeed())
	})

	// An older release of the operator wrote the ping of an 8.10 cluster under
	// camunda.hub.ping. A Hub plane pings no cluster, so it withdraws those
	// entries too, from a cluster of any minor.
	It("withdraws the Hub ping entries of an older release from a cluster of a Hub plane", func() {
		s := newScenario(withSelector(map[string]string{}), withHub)
		cluster := createOrchestrationCluster(s, nil, true)
		expectAttached(s.mc, cluster)

		applyEnvAs(components.PingFieldManager, cluster, corev1.EnvVar{
			Name:  "CAMUNDA_HUB_PING_ENDPOINT",
			Value: components.ConsoleServiceURL(s.mc),
		})

		expectPingWithdrawn(cluster, s.mc)
	})

	// Neither plane of 8.10 writes a ping: Hub has none, and a Console plane
	// does not attach the cluster.
	It("writes no ping on a cluster of 8.10", func() {
		s := newScenario(withSelector(map[string]string{}), withHub)
		cluster := createOrchestrationCluster(s, nil, true)
		publishVersion(cluster, "8.10.13")

		expectAttached(s.mc, cluster)
		Consistently(func(g Gomega) {
			g.Expect(pingOf(g, cluster)).To(BeEmpty())
		}, "3s", interval).Should(Succeed())
	})

	// Only a returned error retries a ping that failed for a reason other
	// than the cluster changing. The row of the cluster is stable, so it
	// brings no watch event and nothing else would reach the cluster again.
	It("returns a ping that failed for any other reason", func() {
		mc := newManagementCluster("camunda", "identity-db")
		mc.Spec.ClusterSelector = &metav1.LabelSelector{}
		mc.Spec.Console = &v1.ConsoleSpec{Version: "8.9.4", ExternalURL: consoleExternalURL}
		cluster := readyCluster("cc-unreachable", mc.Namespace, "platform")

		r := &Reconciler{
			Client:    unavailableClient(),
			APIReader: readerWith(cluster),
			Scheme:    k8sClient.Scheme(),
		}
		attached := []components.AttachedCluster{{
			Name:      cluster.Name,
			Namespace: cluster.Namespace,
			UID:       cluster.UID,
			Version:   cluster.Spec.Version,
		}}

		err := r.syncPing(ctx, mc, []v1.CamundaCluster{*cluster}, attached)

		Expect(err).To(MatchError(ContainSubstring("applying the Console ping settings")))
	})

	It("removes Console and withdraws the ping when the spec drops it, and keeps the claim", func() {
		s := newScenario(withSelector(map[string]string{}), withConsole)
		cluster := createOrchestrationCluster(s, nil, true)

		expectAttached(s.mc, cluster)
		expectPingApplied(cluster, s.mc)

		Eventually(func(g Gomega) {
			latest := readManagementCluster(g, s.mc)
			latest.Spec.Console = nil
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.ConsoleName(s.mc))
			expectServiceGone(g, s.namespace, components.ConsoleName(s.mc))
		}, timeout, interval).Should(Succeed())

		expectPingWithdrawn(cluster, s.mc)

		Expect(readOrchestrationCluster(Default, cluster).Annotations).To(
			HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(s.mc)),
		)
	})

	It("withdraws the ping from a cluster that leaves the selector", func() {
		s := newScenario(withSelector(map[string]string{"tier": "production"}), withConsole)
		cluster := createOrchestrationCluster(s, map[string]string{"tier": "production"}, true)

		expectAttached(s.mc, cluster)
		expectPingApplied(cluster, s.mc)

		Eventually(func(g Gomega) {
			latest := readOrchestrationCluster(g, cluster)
			latest.Labels = map[string]string{"tier": "staging"}
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		expectPingWithdrawn(cluster, s.mc)
		expectClaimWithdrawn(cluster)
	})

	It("withdraws the ping with the management cluster", func() {
		s := newScenario(withSelector(map[string]string{}), withConsole)
		cluster := createOrchestrationCluster(s, nil, true)

		expectAttached(s.mc, cluster)
		expectPingApplied(cluster, s.mc)

		Expect(deleteManagementCluster(s.mc)).To(Succeed())

		expectPingWithdrawn(cluster, s.mc)
	})
})

// consoleExternalURL is where a browser reaches the Console of a scenario.
const consoleExternalURL = "https://console.example.com"

// withConsole deploys Console on the management cluster under test and
// declares its public client on the platform config.
func withConsole(f *fixture) {
	f.mc.Spec.Console = &v1.ConsoleSpec{Version: "8.9.4", ExternalURL: consoleExternalURL}
	f.platform.Spec.Auth.OIDC.Management.Clients.Console = &v1.PublicClientSpec{ClientID: "console"}
}

// publishVersion writes the Camunda version that a cluster reports, the way
// its own controller publishes it once the cluster is up.
func publishVersion(cluster *v1.CamundaCluster, version string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		latest := readOrchestrationCluster(g, cluster)
		latest.Status.Management = &v1.ManagementBinding{
			Endpoint:   "http://" + latest.Name + "-zeebe." + latest.Namespace + ".svc:9600",
			Auth:       v1.ManagementAuth{Method: v1.ManagementAuthMethodNone},
			Version:    version,
			Partitions: 1,
		}
		g.Expect(k8sClient.Status().Update(ctx, latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// pingOf returns the ping settings of one orchestration cluster, by name. The
// entries of the user are left out, so a spec pins what the management plane
// wrote and nothing else.
func pingOf(g Gomega, cluster *v1.CamundaCluster) map[string]string {
	ping := map[string]string{}
	for _, e := range readOrchestrationCluster(g, cluster).Spec.ExtraEnv {
		if strings.HasPrefix(e.Name, "CAMUNDA_CONSOLE_PING_") || strings.HasPrefix(e.Name, "CAMUNDA_HUB_PING_") {
			ping[e.Name] = e.Value
		}
	}

	return ping
}

// applyEnvAs adds one entry to spec.extraEnv of an orchestration cluster
// under the field manager manager, the way a person or another controller
// applies an entry of its own.
func applyEnvAs(manager string, cluster *v1.CamundaCluster, env corev1.EnvVar) {
	GinkgoHelper()

	patch := &v1.CamundaCluster{
		TypeMeta: metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaCluster"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      cluster.Name,
			Namespace: cluster.Namespace,
		},
		Spec: v1.CamundaClusterSpec{ExtraEnv: []corev1.EnvVar{env}},
	}

	//nolint:staticcheck // the repository applies through the deprecated client.Apply patch
	Expect(k8sClient.Patch(ctx, patch, client.Apply, client.FieldOwner(manager))).To(Succeed())
}

// entryOf returns the spec.extraEnv entry of one orchestration cluster, by
// name.
func entryOf(g Gomega, cluster *v1.CamundaCluster, name string) corev1.EnvVar {
	for _, e := range readOrchestrationCluster(g, cluster).Spec.ExtraEnv {
		if e.Name == name {
			return e
		}
	}
	g.Expect(false).To(BeTrue(), "no spec.extraEnv entry %q on %s", name, cluster.Name)

	return corev1.EnvVar{}
}

// unavailableClient returns a client that answers every apply with a service
// that is unavailable, the way the API server answers while it cannot reach
// its backing store.
func unavailableClient() client.Client {
	return fake.NewClientBuilder().
		WithScheme(k8sClient.Scheme()).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(
				_ context.Context,
				_ client.WithWatch,
				_ client.Object,
				_ client.Patch,
				_ ...client.PatchOption,
			) error {
				return apierrors.NewServiceUnavailable("the API server is not reachable")
			},
		}).
		Build()
}

// expectPingApplied polls until the orchestration cluster reports to the
// Console of the management cluster.
func expectPingApplied(cluster *v1.CamundaCluster, mc *v1.CamundaManagementCluster) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		latest := readOrchestrationCluster(g, cluster)
		g.Expect(components.PingsConsole(latest.Spec.ExtraEnv, components.ConsoleServiceURL(mc))).To(BeTrue())
		expectUserEnvKept(g, cluster)
	}, timeout, interval).Should(Succeed())
}

// expectPingWithdrawn polls until no ping setting of the management cluster is
// left on the orchestration cluster.
func expectPingWithdrawn(cluster *v1.CamundaCluster, mc *v1.CamundaManagementCluster) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		g.Expect(pingOf(g, cluster)).To(BeEmpty())
		latest := readOrchestrationCluster(g, cluster)
		g.Expect(components.PingsConsole(latest.Spec.ExtraEnv, components.ConsoleServiceURL(mc))).To(BeFalse())
		expectUserEnvKept(g, cluster)
	}, timeout, interval).Should(Succeed())
}

// expectUserEnvKept asserts that the entry the user set on the orchestration
// cluster is still in spec.extraEnv.
func expectUserEnvKept(g Gomega, cluster *v1.CamundaCluster) {
	g.Expect(readOrchestrationCluster(g, cluster).Spec.ExtraEnv).To(ContainElement(userEnv))
}
