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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
)

// identity810 is the Management Identity version of a Hub plane.
const identity810 = "8.10.7"

var _ = Describe("Hub", func() {
	It("deploys both processes with the pusher credentials paired, and routes them", func() {
		s := newScenario(withHub)

		Eventually(func(g Gomega) {
			pusher := readSecret(g, s.namespace, components.HubPusherSecretName(s.mc))
			g.Expect(pusher.Data).To(HaveKey(components.PusherAppKeyKey))

			restapi := readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
			websockets := readDeployment(g, s.namespace, components.HubWebsocketsName(s.mc))
			g.Expect(envOf(restapi)).To(HaveKeyWithValue(
				"CAMUNDA_HUB_PUSHER_HOST", components.HubWebsocketsName(s.mc)+"."+s.namespace+".svc",
			))
			g.Expect(secretRefOf(restapi, "CAMUNDA_HUB_PUSHER_KEY")).To(
				Equal(secretRefOf(websockets, "PUSHER_APP_KEY")),
			)

			endpoints := map[string]string{}
			for _, e := range readManagementCluster(g, s.mc).Status.Endpoints {
				endpoints[e.Name] = e.Service
			}
			g.Expect(endpoints).To(HaveKeyWithValue(v1.EndpointHub, components.HubRestapiName(s.mc)))
			g.Expect(endpoints).To(HaveKeyWithValue(v1.EndpointHubWebsockets, components.HubWebsocketsName(s.mc)))
			g.Expect(endpoints).NotTo(HaveKey(v1.EndpointWebModeler))
		}, timeout, interval).Should(Succeed())

		expectReadyWhileStamping(
			s.mc,
			client.ObjectKey{Namespace: s.namespace, Name: components.IdentityName(s.mc)},
			client.ObjectKey{Namespace: s.namespace, Name: components.HubRestapiName(s.mc)},
			client.ObjectKey{Namespace: s.namespace, Name: components.HubWebsocketsName(s.mc)},
		)
		Expect(conditionOf(Default, s.mc, v1.ConditionHubReady).Status).To(Equal(metav1.ConditionTrue))
	})

	It("reads HubReady Disabled on a plane without Hub", func() {
		s := newScenario()

		Eventually(func(g Gomega) {
			g.Expect(conditionOf(g, s.mc, v1.ConditionHubReady).Reason).To(Equal(string(component.Disabled)))
		}, timeout, interval).Should(Succeed())
	})

	// Hub 8.10 lists clusters of 8.9 too, so an 8.10 plane serves them.
	It("lists an attached cluster of 8.9", func() {
		s := newScenario(withHub, withSelector(map[string]string{}))
		cluster := createOrchestrationCluster(s, nil, true)

		expectAttached(s.mc, cluster)

		Eventually(func(g Gomega) {
			env := envOf(readDeployment(g, s.namespace, components.HubRestapiName(s.mc)))
			g.Expect(env).To(HaveKeyWithValue("CAMUNDA_HUB_CLUSTERS_0_NAME", s.namespace+"/"+cluster.Name))
			g.Expect(env).To(HaveKeyWithValue("CAMUNDA_HUB_CLUSTERS_0_VERSION", "8.9.4"))
			g.Expect(env).To(HaveKeyWithValue("CAMUNDA_HUB_CLUSTERS_0_AUTHENTICATION", "BEARER_TOKEN"))
			g.Expect(env).To(HaveKeyWithValue("CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_0_TYPE", "orchestration"))
		}, timeout, interval).Should(Succeed())
	})

	// A plane of 8.9 cannot serve a cluster of 8.10: Console and Web Modeler
	// of 8.9 do not know that minor.
	It("does not attach a cluster of a newer minor than the plane", func() {
		s := newScenario(withSelector(map[string]string{}))
		cluster := createOrchestrationCluster(s, nil, true)
		publishVersion(cluster, "8.10.13")

		Eventually(func(g Gomega) {
			row := rowOf(g, s.mc, cluster)
			g.Expect(row.Attached).To(BeFalse())
			g.Expect(row.Reason).To(Equal(v1.ReasonUnsupportedVersion))
			g.Expect(row.Message).To(Equal("Camunda 8.10.13 is newer than the management plane (8.9.4)"))
		}, timeout, interval).Should(Succeed())
	})

	It("gives Hub the user of Web Modeler on an attached basic-auth cluster", func() {
		api := newClusterUserAPI()
		s := newScenario(withHub, withSelector(map[string]string{}))
		cluster := createBasicCluster(s, api.URL())

		expectAttached(s.mc, cluster)

		Eventually(func(g Gomega) {
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
			published := readSecret(g, s.namespace, components.WebModelerClusterUserSecretName(s.mc, cluster.UID))
			g.Expect(string(published.Data[components.WebModelerClusterUserPasswordKey])).To(
				Equal(api.Password(components.WebModelerClusterUsername)),
			)

			env := envOf(readDeployment(g, s.namespace, components.HubRestapiName(s.mc)))
			g.Expect(env).To(HaveKeyWithValue("CAMUNDA_HUB_CLUSTERS_0_AUTHENTICATION", "BASIC"))
		}, timeout, interval).Should(Succeed())
	})

	// Hub replaces Web Modeler and deploys with the same user, so a plane
	// that replaces Web Modeler with Hub on a database of its own keeps the
	// user and its password.
	It("keeps the user of a basic-auth cluster when the plane replaces Web Modeler with Hub", func() {
		api := newClusterUserAPI()
		s := newScenario(withWebModeler, withSelector(map[string]string{}))
		cluster := createBasicCluster(s, api.URL())
		secretName := components.WebModelerClusterUserSecretName(s.mc, cluster.UID)

		var password string
		Eventually(func(g Gomega) {
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
			password = string(readSecret(g, s.namespace, secretName).Data[components.WebModelerClusterUserPasswordKey])
			g.Expect(password).To(Equal(api.Password(components.WebModelerClusterUsername)))
		}, timeout, interval).Should(Succeed())

		moveToHub(s.mc)

		Eventually(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.WebModelerRestapiName(s.mc))
			readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
			g.Expect(api.Password(components.WebModelerClusterUsername)).To(Equal(password))
			g.Expect(string(readSecret(g, s.namespace, secretName).Data[components.WebModelerClusterUserPasswordKey])).
				To(Equal(password))
			g.Expect(rowOf(g, s.mc, cluster).Attached).To(BeTrue())
		}, "3s", interval).Should(Succeed())
	})

	// A plane of 8.9 takes no claim on a cluster of 8.10, so a Hub plane that
	// selects the cluster too can serve it.
	It("leaves a cluster of 8.10 that an 8.9 plane also selects to a Hub plane", func() {
		shared := map[string]string{"camunda.io/test-tier": utilrand.String(8)}
		old := newScenario(withSelector(shared))
		cluster := createOrchestrationCluster(old, shared, true)
		publishVersion(cluster, "8.10.13")

		Eventually(func(g Gomega) {
			g.Expect(rowOf(g, old.mc, cluster).Reason).To(Equal(v1.ReasonUnsupportedVersion))
		}, timeout, interval).Should(Succeed())

		hub := newScenario(withHub, withSelector(shared))

		expectAttached(hub.mc, cluster)
		Consistently(func(g Gomega) {
			g.Expect(rowOf(g, old.mc, cluster).Attached).To(BeFalse())
			g.Expect(readOrchestrationCluster(g, cluster).Annotations).To(
				HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(hub.mc)),
			)
		}, "3s", interval).Should(Succeed())
	})

	// A cluster that moves to a newer minor than its plane leaves the plane,
	// and the plane gives back its claim.
	It("gives back the claim on a cluster that moves to a newer minor", func() {
		s := newScenario(withSelector(map[string]string{}))
		cluster := createOrchestrationCluster(s, nil, true)
		expectAttached(s.mc, cluster)

		publishVersion(cluster, "8.10.13")

		expectClaimWithdrawn(cluster)
		Eventually(func(g Gomega) {
			g.Expect(rowOf(g, s.mc, cluster).Reason).To(Equal(v1.ReasonUnsupportedVersion))
		}, timeout, interval).Should(Succeed())
	})

	// The cluster publishes the version that its brokers run, and that stays
	// on 8.9 while the API server refuses the upgrade. The plane keeps serving
	// the cluster on that version, whatever its spec asks for.
	It("keeps serving a cluster that asks for 8.10 while it still publishes 8.9", func() {
		api := newClusterUserAPI()
		s := newScenario(withSelector(map[string]string{}), withConsole, withWebModeler)
		cluster := createBasicCluster(s, api.URL())
		publishVersion(cluster, "8.9.4")
		expectAttached(s.mc, cluster)
		Eventually(func(g Gomega) {
			latest := readOrchestrationCluster(g, cluster)
			g.Expect(components.PingsConsole(latest.Spec.ExtraEnv, components.ConsoleServiceURL(s.mc))).To(BeTrue())
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			latest := readOrchestrationCluster(g, cluster)
			latest.Spec.Version = "8.10.13"
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Consistently(func(g Gomega) {
			latest := readOrchestrationCluster(g, cluster)
			g.Expect(latest.Annotations).To(HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(s.mc)))
			g.Expect(components.PingsConsole(latest.Spec.ExtraEnv, components.ConsoleServiceURL(s.mc))).To(BeTrue())
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
			g.Expect(rowOf(g, s.mc, cluster).Attached).To(BeTrue())
		}, "3s", interval).Should(Succeed())
	})

	// A spec that fails its checks renders nothing, so the minor that it asks
	// for runs nowhere and gives back no cluster.
	It("keeps the clusters of a Hub plane whose Identity version fails the checks", func() {
		api := newClusterUserAPI()
		s := newScenario(withHub, withSelector(map[string]string{}))
		cluster := createBasicCluster(s, api.URL())
		publishVersion(cluster, "8.10.13")
		expectAttached(s.mc, cluster)
		listed := func(g Gomega) {
			env := envOf(readDeployment(g, s.namespace, components.HubRestapiName(s.mc)))
			g.Expect(env).To(HaveKeyWithValue("CAMUNDA_HUB_CLUSTERS_0_ID", string(cluster.UID)))
		}
		Eventually(func(g Gomega) {
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
			listed(g)
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			var latest v1.CamundaManagementCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(s.mc), &latest)).To(Succeed())
			latest.Spec.Identity.Version = "8.9.4"
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		expectReadyReason(s.mc, v1.ReasonUnsupportedVersion)

		Consistently(func(g Gomega) {
			latest := readOrchestrationCluster(g, cluster)
			g.Expect(latest.Annotations).To(HaveKeyWithValue(components.ClaimAnnotation, ClaimValue(s.mc)))
			g.Expect(api.Exists(components.WebModelerClusterUsername)).To(BeTrue())
			listed(g)
		}, "3s", interval).Should(Succeed())
	})

	DescribeTable(
		"refuses a plane that mixes the web applications of two minors",
		func(mutate func(f *fixture), want string) {
			s := newScenario(mutate)

			expectReadyReason(s.mc, v1.ReasonUnsupportedVersion)
			Expect(conditionOf(Default, s.mc, v1.ConditionReady).Message).To(ContainSubstring(want))
		},
		Entry(
			"a Console of 8.10", func(f *fixture) {
				withConsole(f)
				f.mc.Spec.Console.Version = "8.10.0"
			}, "spec.console.version is 8.10.0",
		),
		Entry(
			"a Web Modeler of 8.10", func(f *fixture) {
				withWebModeler(f)
				f.mc.Spec.WebModeler.Version = "8.10.0"
			}, "spec.webModeler.version is 8.10.0",
		),
		Entry(
			"a Hub of 8.9", func(f *fixture) {
				withHub(f)
				f.mc.Spec.Hub.Version = "8.9.4"
			}, "spec.hub.version is 8.9.4",
		),
		Entry(
			"a Hub on Management Identity 8.9", func(f *fixture) {
				withHub(f)
				f.mc.Spec.Identity.Version = "8.9.4"
			}, "Hub needs Management Identity 8.10 or later",
		),
		Entry(
			"a Console on Management Identity 8.10", func(f *fixture) {
				withConsole(f)
				f.mc.Spec.Identity.Version = identity810
			}, "Management Identity 8.10 serves Hub only",
		),
	)
})

// withHub moves the management cluster under test to Management Identity 8.10
// and adds Hub, with a database of its own and the two clients of Web Modeler
// that Hub uses in the oidc mode.
func withHub(f *fixture) {
	f.mc.Spec.Identity.Version = identity810
	f.mc.Spec.Hub = &v1.HubSpec{
		Version:               "8.10.9",
		ExternalURL:           "https://hub.example.com",
		WebsocketsExternalURL: "https://hub.example.com/hub-ws",
		DatabaseConfigRef:     createWebModelerDatabase(f.mc.Namespace),
		Mail: v1.WebModelerMailSpec{
			SMTPHost:    "smtp.example.com",
			SMTPPort:    587,
			FromAddress: "noreply@example.com",
		},
	}
	withHubClients(f)
}

// withHubClients declares the clients of Web Modeler on the platform config,
// which Hub uses.
func withHubClients(f *fixture) {
	clients := &f.platform.Spec.Auth.OIDC.Management.Clients
	clients.WebModeler = &v1.PublicClientSpec{ClientID: "web-modeler"}
	clients.WebModelerAPI = &v1.WebModelerAPIClientSpec{
		ConfidentialClientSpec: v1.ConfidentialClientSpec{
			ClientID: "web-modeler-api",
			ClientSecretRef: v1.SecretKeyRef{
				Name: "oidc-credentials", Namespace: f.mc.Namespace, Key: "identity-client-secret",
			},
		},
	}
}

// moveToHub moves a Web Modeler plane to Hub: Management Identity 8.10, no
// Console and no Web Modeler, and Hub on a database of its own.
func moveToHub(mc *v1.CamundaManagementCluster) {
	GinkgoHelper()

	database := createWebModelerDatabase(mc.Namespace)
	Eventually(func() error {
		var latest v1.CamundaManagementCluster
		if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(mc), &latest); err != nil {
			return err
		}
		modeler := latest.Spec.WebModeler
		latest.Spec.Identity.Version = identity810
		latest.Spec.Console = nil
		latest.Spec.WebModeler = nil
		latest.Spec.Hub = &v1.HubSpec{
			Version:               "8.10.9",
			ExternalURL:           modeler.ExternalURL,
			WebsocketsExternalURL: modeler.WebsocketsExternalURL,
			DatabaseConfigRef:     database,
			Mail:                  modeler.Mail,
		}

		return k8sClient.Update(ctx, &latest)
	}, timeout, interval).Should(Succeed())
}
