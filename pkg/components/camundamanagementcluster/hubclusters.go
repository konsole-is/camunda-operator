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
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	clustercomponents "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
)

// The settings of one cluster in the Hub cluster list. Hub numbers the
// clusters and the components of each cluster from zero, so every name below
// carries the index of its cluster, and a component setting the index of its
// component too
// (https://docs.camunda.io/docs/self-managed/components/hub/configuration/properties/#clusters).
const (
	hubClusterEnvPrefix                = "CAMUNDA_HUB_CLUSTERS_"
	hubClusterEnvID                    = "_ID"
	hubClusterEnvName                  = "_NAME"
	hubClusterEnvVersion               = "_VERSION"
	hubClusterEnvAuthentication        = "_AUTHENTICATION"
	hubClusterEnvAuthorizationsEnabled = "_AUTHORIZATIONS_ENABLED"
	hubClusterEnvComponents            = "_COMPONENTS_"
	hubComponentEnvName                = "_NAME"
	hubComponentEnvType                = "_TYPE"
	hubComponentEnvVersion             = "_VERSION"
	hubComponentEnvURLGRPC             = "_URLS_GRPC"
	hubComponentEnvURLREST             = "_URLS_REST"
	hubComponentEnvURLWebapp           = "_URLS_WEBAPP"
	hubComponentEnvURLReadiness        = "_URLS_READINESS"
)

// The component types that Hub 8.10 accepts in a cluster entry, from
// "Components" on the property reference. Hub refuses to start with a
// console or a keycloak component, so the list never carries one.
const (
	hubComponentOrchestration = "orchestration"
	hubComponentAdmin         = "admin"
	hubComponentOperate       = "operate"
	hubComponentTasklist      = "tasklist"
	hubComponentConnectors    = "connectors"
	hubComponentOptimize      = "optimize"
)

// hubComponent is one entry of the component list of a cluster.
type hubComponent struct {
	name, kind, version           string
	grpc, rest, webapp, readiness string
}

// hubClustersEnv renders the cluster list of Hub: one numbered block per
// cluster that Hub can deploy to, in the order of clusters, with the rules of
// numberClusters. The same clusters give the same list, so the pods roll only
// when a cluster changes.
//
// An oidc cluster takes the token of the person who is signed in. A basic-auth
// cluster takes a user name and a password that Hub asks the person for. The
// operator publishes a user for that in WebModelerClusterUserSecretName.
func hubClustersEnv(clusters []AttachedCluster) []corev1.EnvVar {
	return numberClusters(clusters, hubClusterEnv)
}

// hubClusterEnv renders one numbered block of the cluster list.
func hubClusterEnv(cluster AttachedCluster, index int) []corev1.EnvVar {
	prefix := hubClusterEnvPrefix + strconv.Itoa(index)

	env := []corev1.EnvVar{
		{Name: prefix + hubClusterEnvID, Value: string(cluster.UID)},
		{Name: prefix + hubClusterEnvName, Value: cluster.Namespace + "/" + cluster.Name},
		{Name: prefix + hubClusterEnvVersion, Value: cluster.Version},
		{Name: prefix + hubClusterEnvAuthentication, Value: clusterAuthentication(cluster.AuthMethod)},
		{Name: prefix + hubClusterEnvAuthorizationsEnabled, Value: strconv.FormatBool(true)},
	}
	for i, comp := range hubClusterComponents(cluster) {
		env = append(env, hubComponentEnv(prefix+hubClusterEnvComponents+strconv.Itoa(i), comp)...)
	}

	return env
}

// hubClusterComponents returns the components of one cluster that Hub lists:
// the orchestration cluster always, and each web application and connectors
// when the cluster routes them. The Optimize that runs for the cluster joins
// them. A browser reaches a web application under the external URL of the
// cluster, so a cluster without one lists its web applications with their
// readiness alone. Hub refuses a component without a version, so connectors
// and Optimize are left out while their version is unknown.
func hubClusterComponents(cluster AttachedCluster) []hubComponent {
	// The names of the Services of a cluster follow from its name alone.
	owner := &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{Name: cluster.Name, Namespace: cluster.Namespace}}
	routes := map[string]v1.Endpoint{}
	for _, endpoint := range cluster.Endpoints {
		routes[endpoint.Name] = endpoint
	}
	external := strings.TrimRight(cluster.ExternalURL, "/")

	orchestration := hubComponent{
		name:    "Orchestration Cluster",
		kind:    hubComponentOrchestration,
		version: cluster.Version,
		grpc:    grpcURL(cluster.GRPCEndpoint),
		rest:    cluster.RESTEndpoint,
	}
	if route, ok := routes[v1.EndpointREST]; ok {
		orchestration.readiness = clustercomponents.ReadinessURL(owner, route)
	}
	comps := []hubComponent{orchestration}

	for _, app := range []struct{ route, name, kind string }{
		{v1.EndpointAdmin, "Admin", hubComponentAdmin},
		{v1.EndpointOperate, "Operate", hubComponentOperate},
		{v1.EndpointTasklist, "Tasklist", hubComponentTasklist},
	} {
		route, ok := routes[app.route]
		if !ok {
			continue
		}
		comp := hubComponent{
			name:      app.name,
			kind:      app.kind,
			version:   cluster.Version,
			readiness: clustercomponents.ReadinessURL(owner, route),
		}
		if external != "" {
			comp.webapp = external + route.PathPrefix
		}
		comps = append(comps, comp)
	}

	if route, ok := routes[v1.EndpointConnectors]; ok && cluster.ConnectorsVersion != "" {
		comps = append(comps, hubComponent{
			name:      "Connectors",
			kind:      hubComponentConnectors,
			version:   cluster.ConnectorsVersion,
			rest:      serviceURL(route.Service, cluster.Namespace, route.Port),
			readiness: clustercomponents.ReadinessURL(owner, route),
		})
	}

	if cluster.OptimizeURL != "" && cluster.OptimizeVersion != "" {
		comps = append(comps, hubComponent{
			name:    "Optimize",
			kind:    hubComponentOptimize,
			version: cluster.OptimizeVersion,
			webapp:  cluster.OptimizeURL,
		})
	}

	return comps
}

// hubComponentEnv renders one numbered component of a cluster. A URL that the
// component does not have is left out.
func hubComponentEnv(prefix string, comp hubComponent) []corev1.EnvVar {
	env := []corev1.EnvVar{
		{Name: prefix + hubComponentEnvName, Value: comp.name},
		{Name: prefix + hubComponentEnvType, Value: comp.kind},
		{Name: prefix + hubComponentEnvVersion, Value: comp.version},
	}
	for _, url := range []struct{ suffix, value string }{
		{hubComponentEnvURLGRPC, comp.grpc},
		{hubComponentEnvURLREST, comp.rest},
		{hubComponentEnvURLWebapp, comp.webapp},
		{hubComponentEnvURLReadiness, comp.readiness},
	} {
		if url.value != "" {
			env = append(env, corev1.EnvVar{Name: prefix + url.suffix, Value: url.value})
		}
	}

	return env
}
