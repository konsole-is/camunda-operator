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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// An oidc cluster with an external URL, connectors, and an Optimize lists
// every component that Hub knows, in a fixed order. The orchestration
// cluster carries its client APIs and the readiness of the gateway, each web
// application its browser URL and the readiness of the process behind it.
func TestHubClustersEnvRendersEveryComponent(t *testing.T) {
	t.Parallel()

	env := envMap(hubClustersEnv(fixtureHubAttachedClusters()[:1]))

	readiness := "http://prod-gateway.prod-ns.svc:9600/actuator/health/readiness"
	assert.Equal(
		t, map[string]string{
			"CAMUNDA_HUB_CLUSTERS_0_ID":                          string(fixtureClusterOIDCUID),
			"CAMUNDA_HUB_CLUSTERS_0_NAME":                        "prod-ns/prod",
			"CAMUNDA_HUB_CLUSTERS_0_VERSION":                     "8.9.9",
			"CAMUNDA_HUB_CLUSTERS_0_AUTHENTICATION":              "BEARER_TOKEN",
			"CAMUNDA_HUB_CLUSTERS_0_AUTHORIZATIONS_ENABLED":      "true",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_0_NAME":           "Orchestration Cluster",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_0_TYPE":           "orchestration",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_0_VERSION":        "8.9.9",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_0_URLS_GRPC":      "grpc://prod-gateway.prod-ns.svc:26500",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_0_URLS_REST":      "http://prod-gateway.prod-ns.svc:8080",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_0_URLS_READINESS": readiness,
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_1_NAME":           "Admin",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_1_TYPE":           "admin",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_1_VERSION":        "8.9.9",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_1_URLS_WEBAPP":    "https://prod.example.com/admin",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_1_URLS_READINESS": readiness,
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_NAME":           "Operate",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_TYPE":           "operate",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_VERSION":        "8.9.9",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_URLS_WEBAPP":    "https://prod.example.com/operate",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_URLS_READINESS": readiness,
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_3_NAME":           "Tasklist",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_3_TYPE":           "tasklist",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_3_VERSION":        "8.9.9",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_3_URLS_WEBAPP":    "https://prod.example.com/tasklist",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_3_URLS_READINESS": readiness,
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_4_NAME":           "Connectors",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_4_TYPE":           "connectors",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_4_VERSION":        "8.9.22",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_4_URLS_REST":      "http://prod-connectors.prod-ns.svc:8080",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_4_URLS_READINESS": "http://prod-connectors.prod-ns.svc:8080" +
				"/actuator/health/readiness",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_5_NAME":        "Optimize",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_5_TYPE":        "optimize",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_5_VERSION":     "8.9.30",
			"CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_5_URLS_WEBAPP": fixtureOptimize,
		}, env,
	)
}

// A basic-auth cluster without an external URL, connectors, or an Optimize
// takes a user and a password, and lists its web applications with their
// readiness alone.
func TestHubClustersEnvRendersABasicAuthClusterWithoutAnExternalURL(t *testing.T) {
	t.Parallel()

	env := envMap(hubClustersEnv(fixtureHubAttachedClusters()[1:2]))

	assert.Equal(t, "BASIC", env["CAMUNDA_HUB_CLUSTERS_0_AUTHENTICATION"])
	assert.Equal(t, "operate", env["CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_TYPE"])
	assert.NotContains(t, env, "CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_URLS_WEBAPP")
	assert.Contains(t, env, "CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_URLS_READINESS")
	assert.NotContains(t, env, "CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_4_TYPE")
}

// Hub reads the list only when it starts, and a pod template that changes
// rolls the pods. The same clusters give the same list, and a cluster that
// publishes no gateway endpoints leaves no gap in the numbering, because Hub
// stops reading at the first index that it does not find.
func TestHubClustersEnvIsStable(t *testing.T) {
	t.Parallel()

	assert.Equal(t, hubClustersEnv(fixtureHubAttachedClusters()), hubClustersEnv(fixtureHubAttachedClusters()))
	assert.Equal(
		t,
		ConfigHash(fixtureHubRealistic(t), ComponentHubRestapi),
		ConfigHash(fixtureHubRealistic(t), ComponentHubRestapi),
	)

	starting := fixtureHubAttachedClusters()[2]
	clusters := []AttachedCluster{starting, fixtureHubAttachedClusters()[0], starting, fixtureHubAttachedClusters()[1]}
	env := envMap(hubClustersEnv(clusters))

	assert.Equal(t, "prod-ns/prod", env["CAMUNDA_HUB_CLUSTERS_0_NAME"])
	assert.Equal(t, "staging-ns/staging", env["CAMUNDA_HUB_CLUSTERS_1_NAME"])
	assert.NotContains(t, env, "CAMUNDA_HUB_CLUSTERS_2_NAME")
}

// Hub refuses to start with a console or a keycloak component, so no cluster
// entry carries one.
func TestHubClustersEnvNamesNoConsoleOrKeycloakComponent(t *testing.T) {
	t.Parallel()

	for name, value := range envMap(hubClustersEnv(fixtureHubAttachedClusters())) {
		if strings.HasSuffix(name, "_TYPE") {
			assert.NotContains(t, []string{"console", "keycloak"}, value, name)
		}
	}
}

// A cluster whose gateway the brokers run publishes its routes on the client
// Service of the brokers, which carries no management port. The readiness
// answers on the headless broker Service. camundacluster checks each
// readiness URL against the Services that a cluster renders.
func TestHubClustersEnvAsksTheBrokersOfAnEmbeddedGateway(t *testing.T) {
	t.Parallel()

	cluster := fixtureHubAttachedClusters()[0]
	for i := range cluster.Endpoints {
		if cluster.Endpoints[i].Name != v1.EndpointConnectors {
			cluster.Endpoints[i].Service = "prod-zeebe-client"
		}
	}

	env := envMap(hubClustersEnv([]AttachedCluster{cluster}))

	brokers := "http://prod-zeebe.prod-ns.svc:9600/actuator/health/readiness"
	assert.Equal(t, brokers, env["CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_0_URLS_READINESS"])
	assert.Equal(t, brokers, env["CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_2_URLS_READINESS"])
}

// Hub refuses to start with a component that has no version, so connectors
// and an Optimize whose version the plane cannot read are left out.
func TestHubClustersEnvLeavesOutAComponentWithoutAVersion(t *testing.T) {
	t.Parallel()

	cluster := fixtureHubAttachedClusters()[0]
	cluster.ConnectorsVersion = ""
	cluster.OptimizeVersion = ""

	env := envMap(hubClustersEnv([]AttachedCluster{cluster}))

	for name, value := range env {
		if strings.HasSuffix(name, "_TYPE") {
			assert.NotContains(t, []string{"connectors", "optimize"}, value, name)
		}
		if strings.HasSuffix(name, "_VERSION") {
			assert.NotEmpty(t, value, name)
		}
	}
	assert.Contains(t, env, "CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_3_TYPE")
	assert.NotContains(t, env, "CAMUNDA_HUB_CLUSTERS_0_COMPONENTS_4_TYPE")
}

// The Optimize that runs for a cluster is the one that the attachment
// election picks: the oldest in the namespace of the cluster, the name
// breaking a tie. Hub links it, with its version, when it names this plane
// and a URL.
func TestLinkOptimizes(t *testing.T) {
	t.Parallel()

	optimize := func(namespace, name, cluster, contract, url string, created int64) v1.CamundaOptimize {
		o := v1.CamundaOptimize{}
		o.Namespace, o.Name = namespace, name
		o.CreationTimestamp = metav1.Unix(created, 0)
		o.Spec.ClusterRef = v1.ClusterRef{Name: cluster}
		o.Spec.ManagementAuthRef = contract
		o.Status.ManagementAuthRef = contract
		o.Status.ExternalURL = url
		o.Status.Version = "8.9.30"

		return o
	}
	clusters := fixtureAttachedClusters()

	linked := LinkOptimizes(
		clusters, []v1.CamundaOptimize{
			// The oldest of prod wins over a name that sorts first.
			optimize("prod-ns", "z-optimize", "prod", "plane", "https://z.example.com", 100),
			optimize("prod-ns", "a-optimize", "prod", "plane", "https://a.example.com", 200),
			// Another namespace does not read staging, and the holder of staging
			// names another plane.
			optimize("other-ns", "optimize", "staging", "plane", "https://other.example.com", 100),
			optimize("staging-ns", "optimize", "staging", "other-plane", "https://staging.example.com", 100),
			// The holder of starting publishes no URL, so the younger one does not stand in.
			optimize("starting-ns", "a", "starting", "plane", "", 100),
			optimize("starting-ns", "b", "starting", "plane", "https://b.example.com", 200),
		}, "plane",
	)

	assert.Equal(t, "https://z.example.com", linked[0].OptimizeURL)
	assert.Equal(t, "8.9.30", linked[0].OptimizeVersion)
	assert.Empty(t, linked[1].OptimizeURL)
	assert.Empty(t, linked[2].OptimizeURL)
	assert.Empty(t, clusters[0].OptimizeURL, "the input is left as it was")
}

func TestLinkOptimizesLinksEachClusterOfANamespaceToItsOwnOptimize(t *testing.T) {
	t.Parallel()

	optimize := func(namespace, name, cluster, url string, created int64) v1.CamundaOptimize {
		o := v1.CamundaOptimize{}
		o.Namespace, o.Name = namespace, name
		o.CreationTimestamp = metav1.Unix(created, 0)
		o.Spec.ClusterRef = v1.ClusterRef{Name: cluster}
		o.Spec.ManagementAuthRef = "plane"
		o.Status.ManagementAuthRef = "plane"
		o.Status.ExternalURL = url
		o.Status.Version = "8.9.30"

		return o
	}
	clusters := []AttachedCluster{
		{Name: "blue", Namespace: "shared-ns"},
		{Name: "green", Namespace: "shared-ns"},
		{Name: "blue", Namespace: "other-ns"},
	}

	linked := LinkOptimizes(
		clusters, []v1.CamundaOptimize{
			// The Optimize of green is the oldest of the namespace.
			optimize("shared-ns", "green-optimize", "green", "https://green.example.com", 100),
			optimize("shared-ns", "blue-optimize", "blue", "https://blue.example.com", 200),
			optimize("other-ns", "blue-optimize", "blue", "https://other-blue.example.com", 50),
		}, "plane",
	)

	assert.Equal(t, "https://blue.example.com", linked[0].OptimizeURL)
	assert.Equal(t, "https://green.example.com", linked[1].OptimizeURL)
	assert.Equal(t, "https://other-blue.example.com", linked[2].OptimizeURL)
}

// A spec that a failed check never deployed must not reach Hub: it links what
// the Optimize runs.
func TestLinkOptimizesTakesWhatTheOptimizePublishes(t *testing.T) {
	t.Parallel()

	optimize := func(cluster string) v1.CamundaOptimize {
		o := v1.CamundaOptimize{}
		o.Namespace, o.Name = "shared-ns", cluster+"-optimize"
		o.Spec.ClusterRef = v1.ClusterRef{Name: cluster}
		o.Spec.ManagementAuthRef = "plane"
		o.Spec.ExternalURL = "https://" + cluster + "-next.example.com"
		o.Spec.Version = "8.9.31"

		return o
	}
	deployed := optimize("blue")
	deployed.Status.ExternalURL = "https://blue.example.com"
	deployed.Status.Version = "8.9.30"
	deployed.Status.ManagementAuthRef = "plane"
	clusters := []AttachedCluster{
		{Name: "blue", Namespace: "shared-ns"},
		{Name: "green", Namespace: "shared-ns"},
	}

	linked := LinkOptimizes(clusters, []v1.CamundaOptimize{deployed, optimize("green")}, "plane")

	assert.Equal(t, "https://blue.example.com", linked[0].OptimizeURL)
	assert.Equal(t, "8.9.30", linked[0].OptimizeVersion)
	assert.Empty(t, linked[1].OptimizeURL, "an Optimize that deployed nothing yet links nothing")
	assert.Empty(t, linked[1].OptimizeVersion)
}

// An Optimize that moves to another plane runs with the settings of the first
// plane until its webapp deploys again, so neither plane links it in between.
func TestLinkOptimizesFollowsAMoveToAnotherPlaneOnlyOnceItDeployed(t *testing.T) {
	t.Parallel()

	optimize := v1.CamundaOptimize{}
	optimize.Namespace, optimize.Name = "shared-ns", "blue-optimize"
	optimize.Spec.ClusterRef = v1.ClusterRef{Name: "blue"}
	optimize.Spec.ManagementAuthRef = "plane-b"
	optimize.Status.ManagementAuthRef = "plane-a"
	optimize.Status.ExternalURL = "https://blue.example.com"
	optimize.Status.Version = "8.9.30"
	clusters := []AttachedCluster{{Name: "blue", Namespace: "shared-ns"}}

	for _, contract := range []string{"plane-a", "plane-b"} {
		linked := LinkOptimizes(clusters, []v1.CamundaOptimize{optimize}, contract)
		assert.Empty(t, linked[0].OptimizeURL, "%s links an Optimize that moves between planes", contract)
		assert.Empty(t, linked[0].OptimizeVersion)
	}

	optimize.Status.ManagementAuthRef = "plane-b"

	linked := LinkOptimizes(clusters, []v1.CamundaOptimize{optimize}, "plane-b")
	assert.Equal(t, "https://blue.example.com", linked[0].OptimizeURL)
	assert.Equal(t, "8.9.30", linked[0].OptimizeVersion)
	assert.Empty(t, LinkOptimizes(clusters, []v1.CamundaOptimize{optimize}, "plane-a")[0].OptimizeURL)
}
