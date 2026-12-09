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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// expectEndpoints polls until the published cluster satisfies match.
func expectEndpoints(cluster *v1.CamundaCluster, match func(Gomega, *v1.CamundaCluster)) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.CamundaCluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
		match(g, &latest)
	}, timeout, interval).Should(Succeed())
}

// endpointsByName indexes a route table by name.
func endpointsByName(endpoints []v1.Endpoint) map[string]v1.Endpoint {
	byName := make(map[string]v1.Endpoint, len(endpoints))
	for _, endpoint := range endpoints {
		byName[endpoint.Name] = endpoint
	}
	return byName
}

// createEmbeddedGatewayCluster creates a cluster whose brokers run the
// gateway.
func createEmbeddedGatewayCluster() *v1.CamundaCluster {
	GinkgoHelper()
	ns := newNamespace()
	cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
	cluster.Spec.Gateway = &v1.GatewaySpec{Mode: v1.ComponentModeEmbedded}
	createCluster(cluster)
	return cluster
}

var _ = Describe("CamundaCluster endpoints", func() {
	It("publishes a route for every path of a new cluster", func() {
		cluster := createDefaultCluster()
		gateway, http := cluster.Name+"-gateway", v1.EndpointProtocolHTTP

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.Endpoints).To(Equal([]v1.Endpoint{
				{Name: "admin", Service: gateway, Port: 8080, PathPrefix: "/admin", Protocol: http},
				{Name: "default", Service: gateway, Port: 8080, PathPrefix: "/", Protocol: http},
				{Name: "grpc", Service: gateway, Port: 26500, Protocol: v1.EndpointProtocolGRPC},
				{Name: "operate", Service: gateway, Port: 8080, PathPrefix: "/operate", Protocol: http},
				{Name: "rest", Service: gateway, Port: 8080, PathPrefix: "/v2", Protocol: http},
				{Name: "tasklist", Service: gateway, Port: 8080, PathPrefix: "/tasklist", Protocol: http},
			}))
		})
	})

	// A consumer that routes each path must see the one route that moved,
	// and only that one, or it rewrites routes that still work.
	It("changes only the operate route when Operate runs standalone", func() {
		cluster := createDefaultCluster()
		var before map[string]v1.Endpoint
		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.Endpoints).NotTo(BeEmpty())
			before = endpointsByName(latest.Status.Endpoints)
		})

		updateCluster(cluster, func(c *v1.CamundaCluster) {
			c.Spec.Operate = &v1.WebAppSpec{Mode: v1.ComponentModeStandalone}
		})

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			after := endpointsByName(latest.Status.Endpoints)
			g.Expect(after["operate"].Service).To(Equal(cluster.Name + "-operate"))

			delete(after, "operate")
			unchanged := make(map[string]v1.Endpoint, len(before))
			for name, endpoint := range before {
				if name != "operate" {
					unchanged[name] = endpoint
				}
			}
			g.Expect(after).To(Equal(unchanged))
		})
	})

	// The routes describe Services, and the Services stay while the pods are
	// at zero. A route kept through a suspension answers again on resume
	// without a new hostname or certificate.
	It("keeps its routes while suspended, while status.gateway is cleared", func() {
		cluster := createEmbeddedGatewayCluster()
		var before []v1.Endpoint
		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.Gateway).NotTo(BeNil())
			g.Expect(latest.Status.Endpoints).NotTo(BeEmpty())
			before = latest.Status.Endpoints
		})

		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Suspend = true })

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.Gateway).To(BeNil(), "the suspension reached the status")
			g.Expect(latest.Status.Endpoints).To(Equal(before))
		})
		clientKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe-client"}
		Expect(k8sClient.Get(ctx, clientKey, &corev1.Service{})).To(Succeed(), "the routed Service stays")
	})

	// A management plane shows the connectors version of the cluster, so the
	// status names the version that runs, not one that a failed check never
	// deployed.
	It("keeps the connectors version of the last deployment while a check fails", func() {
		ns := newNamespace()
		search := createSearchConfig(ns, true)
		cluster := newCluster(ns, createPlatformConfig(), search)
		cluster.Spec.Connectors = &v1.ConnectorsSpec{Enabled: new(true), Version: "8.9.7"}
		createCluster(cluster)
		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.ConnectorsVersion).To(Equal("8.9.7"))
		})

		name := search.Spec.CredentialsSecretRef.Name
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
		})).To(Succeed())
		expectReady(cluster, metav1.ConditionFalse, Equal(v1.ReasonMissingSecret), ContainSubstring(name))
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Connectors.Version = "8.9.8" })

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation), "the check read the new version")
			g.Expect(latest.Status.ConnectorsVersion).To(Equal("8.9.7"))
		})
		expectReady(cluster, metav1.ConditionFalse, Equal(v1.ReasonMissingSecret), ContainSubstring(name))
	})

	It("keeps the connectors version that runs while the API server refuses the new one", func() {
		ns := newNamespace()
		cluster := newCluster(ns, createPlatformConfig(), createSearchConfig(ns, true))
		cluster.Spec.Connectors = &v1.ConnectorsSpec{Enabled: new(true), Version: "8.9.7"}
		createCluster(cluster)
		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.ConnectorsVersion).To(Equal("8.9.7"))
		})

		connectorsKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-connectors"}
		refuseImage(&appsv1.Deployment{}, connectorsKey, ":8.9.12")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Connectors.Version = "8.9.12" })

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation), "a pass read the new version")
		})
		Consistently(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Status.ConnectorsVersion).To(Equal("8.9.7"))
		}, "3s", interval).Should(Succeed())
	})

	// A plane and the backup kinds read status.management as what the brokers
	// run, so a refused upgrade of the brokers keeps it.
	It("keeps the management binding that runs while the API server refuses a new version", func() {
		cluster := createDefaultCluster()
		var published v1.ManagementBinding
		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.Management).NotTo(BeNil())
			published = *latest.Status.Management
		})

		zeebeKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}
		refuseImage(&appsv1.StatefulSet{}, zeebeKey, ":8.9.12")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "8.9.12" })

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation), "a pass read the new version")
		})
		Consistently(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Status.Management).To(Equal(&published))
		}, "3s", interval).Should(Succeed())
	})

	// A standalone gateway serves the management API, so its refused apply
	// keeps the binding too.
	It("keeps the management binding while the API server refuses the new gateway", func() {
		cluster := createDefaultCluster()
		var published v1.ManagementBinding
		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.Management).NotTo(BeNil())
			published = *latest.Status.Management
		})

		gatewayKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-gateway"}
		refuseImage(&appsv1.Deployment{}, gatewayKey, ":8.9.12")
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "8.9.12" })

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation), "a pass read the new version")
		})
		Consistently(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Status.Management).To(Equal(&published))
		}, "3s", interval).Should(Succeed())
	})

	// The brokers apply their StatefulSet after their other resources. A
	// refused Service stops the change before it reaches the brokers, so the
	// binding and the brokers both stay on the version they run.
	It("keeps the management binding and the brokers while the API server refuses their Service", func() {
		cluster := createDefaultCluster()
		var published v1.ManagementBinding
		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.Management).NotTo(BeNil())
			published = *latest.Status.Management
		})
		zeebeKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe"}
		image := fetchStatefulSet(zeebeKey).Spec.Template.Spec.Containers[0].Image

		refuseService(zeebeKey)
		updateCluster(cluster, func(c *v1.CamundaCluster) { c.Spec.Version = "8.9.12" })

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation), "a pass read the new version")
		})
		Consistently(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &latest)).To(Succeed())
			g.Expect(latest.Status.Management).To(Equal(&published))

			var sts appsv1.StatefulSet
			g.Expect(k8sClient.Get(ctx, zeebeKey, &sts)).To(Succeed())
			g.Expect(sts.Spec.Template.Spec.Containers[0].Image).To(Equal(image))
		}, "3s", interval).Should(Succeed())
	})

	It("routes an embedded gateway through the client Service, and deletes it on a standalone gateway", func() {
		cluster := createEmbeddedGatewayCluster()
		clientKey := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Name + "-zeebe-client"}

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			routes := endpointsByName(latest.Status.Endpoints)
			g.Expect(routes["default"].Service).To(Equal(cluster.Name + "-zeebe-client"))
			g.Expect(routes["grpc"].Service).To(Equal(cluster.Name + "-zeebe-client"))
			g.Expect(latest.Status.Gateway).NotTo(BeNil())
			g.Expect(latest.Status.Gateway.GRPCEndpoint).To(Equal(
				cluster.Name+"-zeebe."+cluster.Namespace+".svc:26500",
			), "clients keep the address they have")
		})
		var svc corev1.Service
		Expect(k8sClient.Get(ctx, clientKey, &svc)).To(Succeed())
		Expect(svc.Spec.ClusterIP).NotTo(Equal(corev1.ClusterIPNone))
		Expect(svc.Spec.PublishNotReadyAddresses).To(BeFalse())

		updateCluster(cluster, func(c *v1.CamundaCluster) {
			c.Spec.Gateway = &v1.GatewaySpec{Mode: v1.ComponentModeStandalone}
		})

		expectEndpoints(cluster, func(g Gomega, latest *v1.CamundaCluster) {
			g.Expect(endpointsByName(latest.Status.Endpoints)["default"].Service).To(Equal(cluster.Name + "-gateway"))
		})
		Eventually(func(g Gomega) {
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, clientKey, &corev1.Service{}))).To(BeTrue())
		}, timeout, interval).Should(Succeed())
	})
})

// refuseImage makes the API server refuse workload, an empty Deployment or
// StatefulSet at key, while a container runs an image that ends with suffix.
// It waits until the policy holds, and the policy goes away with the spec.
func refuseImage(workload client.Object, key client.ObjectKey, suffix string) {
	GinkgoHelper()
	resource := "deployments"
	if _, ok := workload.(*appsv1.StatefulSet); ok {
		resource = "statefulsets"
	}
	name := "refuse-" + key.Namespace
	policy := &admissionregistrationv1.ValidatingAdmissionPolicy{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicySpec{
			MatchConstraints: &admissionregistrationv1.MatchResources{
				ResourceRules: []admissionregistrationv1.NamedRuleWithOperations{{
					RuleWithOperations: admissionregistrationv1.RuleWithOperations{
						Operations: []admissionregistrationv1.OperationType{
							admissionregistrationv1.Create,
							admissionregistrationv1.Update,
						},
						Rule: admissionregistrationv1.Rule{
							APIGroups:   []string{"apps"},
							APIVersions: []string{"v1"},
							Resources:   []string{resource},
						},
					},
				}},
			},
			Validations: []admissionregistrationv1.Validation{{
				Expression: "object.metadata.namespace != '" + key.Namespace + "' || " +
					"object.metadata.name != '" + key.Name + "' || " +
					"!object.spec.template.spec.containers.exists(c, c.image.endsWith('" + suffix + "'))",
			}},
		},
	}
	binding := &admissionregistrationv1.ValidatingAdmissionPolicyBinding{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicyBindingSpec{
			PolicyName:        name,
			ValidationActions: []admissionregistrationv1.ValidationAction{admissionregistrationv1.Deny},
		},
	}
	Expect(k8sClient.Create(ctx, policy)).To(Succeed())
	Expect(k8sClient.Create(ctx, binding)).To(Succeed())
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, binding))).To(Succeed())
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, policy))).To(Succeed())
	})

	Eventually(func(g Gomega) {
		probe := workload.DeepCopyObject().(client.Object)
		g.Expect(k8sClient.Get(ctx, key, probe)).To(Succeed())
		var spec *corev1.PodSpec
		switch typed := probe.(type) {
		case *appsv1.Deployment:
			spec = &typed.Spec.Template.Spec
		case *appsv1.StatefulSet:
			spec = &typed.Spec.Template.Spec
		}
		spec.Containers[0].Image = "probe" + suffix
		err := k8sClient.Update(ctx, probe, client.DryRunAll)
		g.Expect(apierrors.IsInvalid(err) || apierrors.IsForbidden(err)).To(BeTrue(), "the policy refuses the image")
	}, timeout, interval).Should(Succeed())
}

// refuseService makes the API server refuse every write of the Service at key,
// and waits until it does. The policy goes away when the spec ends.
func refuseService(key client.ObjectKey) {
	GinkgoHelper()
	name := "refuse-service-" + key.Namespace
	policy := &admissionregistrationv1.ValidatingAdmissionPolicy{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicySpec{
			MatchConstraints: &admissionregistrationv1.MatchResources{
				ResourceRules: []admissionregistrationv1.NamedRuleWithOperations{{
					RuleWithOperations: admissionregistrationv1.RuleWithOperations{
						Operations: []admissionregistrationv1.OperationType{admissionregistrationv1.Update},
						Rule: admissionregistrationv1.Rule{
							APIGroups:   []string{""},
							APIVersions: []string{"v1"},
							Resources:   []string{"services"},
						},
					},
				}},
			},
			Validations: []admissionregistrationv1.Validation{{
				Expression: "object.metadata.namespace != '" + key.Namespace + "' || " +
					"object.metadata.name != '" + key.Name + "'",
			}},
		},
	}
	binding := &admissionregistrationv1.ValidatingAdmissionPolicyBinding{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicyBindingSpec{
			PolicyName:        name,
			ValidationActions: []admissionregistrationv1.ValidationAction{admissionregistrationv1.Deny},
		},
	}
	Expect(k8sClient.Create(ctx, policy)).To(Succeed())
	Expect(k8sClient.Create(ctx, binding)).To(Succeed())
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, binding))).To(Succeed())
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, policy))).To(Succeed())
	})

	Eventually(func(g Gomega) {
		var svc corev1.Service
		g.Expect(k8sClient.Get(ctx, key, &svc)).To(Succeed())
		svc.Labels["probe"] = "refused"
		err := k8sClient.Update(ctx, &svc, client.DryRunAll)
		g.Expect(apierrors.IsInvalid(err) || apierrors.IsForbidden(err)).To(BeTrue(), "the policy refuses the Service")
	}, timeout, interval).Should(Succeed())
}
