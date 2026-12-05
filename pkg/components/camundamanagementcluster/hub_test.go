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
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/credentials"
)

// fixtureHubMinimal is a management cluster on Management Identity 8.10 that
// deploys Hub with nothing but the required fields.
func fixtureHubMinimal(t *testing.T) Input {
	t.Helper()

	return newInput(t, func(in *Input) {
		in.Cluster.Spec.Identity.Version = fixtureIdentity810
		withHub(in.Cluster)
		in.Platform = newPlatform(withWebModelerClients)
		in.Databases.Hub = hubDatabase()
		in.HubPusher = PusherCredentials{
			Key:    credentials.Password{Value: fixturePusherKey},
			Secret: credentials.Password{Value: fixturePusherSecret},
		}
	})
}

// fixtureHubRealistic deploys Hub under a path of its own, with the workload
// overrides of both processes, SMTP credentials, a sender name, a username
// claim, an account of its own, the license, and attached clusters with every
// component that Hub lists.
func fixtureHubRealistic(t *testing.T) Input {
	t.Helper()

	in := fixtureHubMinimal(t)
	hub := in.Cluster.Spec.Hub
	hub.ExternalURL = fixtureHubPathURL
	hub.WebsocketsExternalURL = fixtureHubWSPathURL
	hub.Mail.FromName = "Camunda Hub"
	hub.Mail.TLS = new(false)
	hub.Mail.CredentialsSecretRef = &v1.LocalCredentialsSecretRef{
		Name: "smtp-credentials", UsernameKey: "username", PasswordKey: "password",
	}
	hub.ServiceAccount = &v1.ServiceAccountSpec{
		Annotations: map[string]string{"iam.gke.io/gcp-service-account": "hub@example.iam.gserviceaccount.com"},
	}
	hub.Restapi = &v1.WorkloadSpec{
		Replicas: new(int32(2)),
		Resources: &corev1.ResourceRequirements{
			Requests: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("1Gi")},
		},
		ExtraEnv: []corev1.EnvVar{{Name: "CAMUNDA_HUB_FEATURE_AIENABLED", Value: "false"}},
	}
	hub.Websockets = &v1.WorkloadSpec{PodLabels: map[string]string{"team": "platform"}}
	in.HubMail = hub.Mail.CredentialsSecretRef.DeepCopy()

	in.Platform.LicenseSecretRef = &v1.SecretKeyRef{
		Name: MirroredSecretName(in.Cluster, MirrorPurposeLicense), Namespace: fixtureNamespace, Key: "license",
	}
	in.Mirrors = map[MirrorPurpose]map[string][]byte{MirrorPurposeLicense: {"license": []byte("golden-license")}}
	in.Platform.Auth.OIDC.Management.Clients.WebModelerAPI.PublicAPIAudience = "hub-public"
	in.Platform.Auth.OIDC.UsernameClaim = "preferred_username"
	in.HubPusher = PusherCredentials{
		Key:    credentials.Password{Value: fixturePusherKey, SourceUID: fixturePusherSourceUID},
		Secret: credentials.Password{Value: fixturePusherSecret, SourceUID: fixturePusherSourceUID},
	}
	in.Clusters = fixtureHubAttachedClusters()

	provider, err := ResolveIdentityProvider(in)
	require.NoError(t, err)
	in.Provider = provider

	return in
}

// fixtureHubMigrating is the realistic Hub while it migrates the Web Modeler
// database.
func fixtureHubMigrating(t *testing.T) Input {
	t.Helper()

	in := fixtureHubRealistic(t)
	in.HubPhase = HubPhaseMigrate

	return in
}

// fixtureHubKeycloak deploys Hub on a plane that runs Keycloak, where
// Management Identity creates the clients of Hub in the realm.
func fixtureHubKeycloak(t *testing.T) Input {
	t.Helper()

	return newKeycloakInput(t, true, func(in *Input) {
		in.Cluster.Spec.Identity.Version = fixtureIdentity810
		in.Cluster.Spec.Identity.Admin.Email = "admin@example.com"
		withHub(in.Cluster)
		in.Databases.Hub = hubDatabase()
		in.HubPusher = PusherCredentials{
			Key:    credentials.Password{Value: fixturePusherKey},
			Secret: credentials.Password{Value: fixturePusherSecret},
		}
		in.Clusters = fixtureHubAttachedClusters()
	})
}

// withHub deploys Hub of 8.10 on mc.
func withHub(mc *v1.CamundaManagementCluster) {
	mc.Spec.Hub = &v1.HubSpec{
		Version:               fixtureHubVersion,
		ExternalURL:           fixtureHubURL,
		WebsocketsExternalURL: fixtureHubWebSocketsURL,
		DatabaseConfigRef:     "hub-db",
		Mail: v1.WebModelerMailSpec{
			SMTPHost:    "smtp.example.com",
			SMTPPort:    587,
			FromAddress: "noreply@example.com",
		},
	}
}

// hubDatabase is the resolved database of Hub.
func hubDatabase() *Database {
	return &Database{
		Host: "postgres.camunda.svc",
		Port: 5432,
		Name: "hub",
		Credentials: v1.LocalCredentialsSecretRef{
			Name: "hub-db-credentials", UsernameKey: "username", PasswordKey: "password",
		},
	}
}

// fixtureHubAttachedClusters are the attached clusters of the Web Modeler
// fixtures, with the routes that a cluster publishes and an Optimize on the
// first one.
func fixtureHubAttachedClusters() []AttachedCluster {
	clusters := fixtureAttachedClusters()
	clusters[0].Endpoints = clusterRoutes("prod", true)
	clusters[0].ConnectorsVersion = "8.9.22"
	clusters[0].OptimizeURL = fixtureOptimize
	clusters[0].OptimizeVersion = "8.9.30"
	clusters[1].Endpoints = clusterRoutes("staging", false)

	return clusters
}

// clusterRoutes returns status.endpoints of a cluster with a standalone
// gateway, as the controller of the cluster publishes it.
func clusterRoutes(name string, connectors bool) []v1.Endpoint {
	gateway := name + "-gateway"
	routes := []v1.Endpoint{
		{Name: v1.EndpointAdmin, Service: gateway, Port: 8080, PathPrefix: "/admin", Protocol: v1.EndpointProtocolHTTP},
		{Name: v1.EndpointDefault, Service: gateway, Port: 8080, PathPrefix: "/", Protocol: v1.EndpointProtocolHTTP},
		{Name: v1.EndpointGRPC, Service: gateway, Port: 26500, Protocol: v1.EndpointProtocolGRPC},
		{
			Name:       v1.EndpointOperate,
			Service:    gateway,
			Port:       8080,
			PathPrefix: "/operate",
			Protocol:   v1.EndpointProtocolHTTP,
		},
		{Name: v1.EndpointREST, Service: gateway, Port: 8080, PathPrefix: "/v2", Protocol: v1.EndpointProtocolHTTP},
		{
			Name:       v1.EndpointTasklist,
			Service:    gateway,
			Port:       8080,
			PathPrefix: "/tasklist",
			Protocol:   v1.EndpointProtocolHTTP,
		},
	}
	if connectors {
		routes = append(routes, v1.Endpoint{
			Name: v1.EndpointConnectors, Service: name + "-connectors", Port: 8080,
			PathPrefix: "/inbound", Protocol: v1.EndpointProtocolHTTP,
		})
	}

	return routes
}

// A management cluster without spec.hub still builds the Hub component, gated
// off, so that a Hub the spec dropped is deleted. The component renders
// nothing and takes no part in Ready.
func TestHubRendersNothingWhileTheSpecDoesNotDeployIt(t *testing.T) {
	t.Parallel()

	built, err := hubComponents(fixtureMinimal(t))
	require.NoError(t, err)

	require.Len(t, built.Components, 1)
	assert.Equal(t, ComponentHub, built.Components[0].GetName())
	assert.Empty(t, built.Ready)
	objects, err := built.Components[0].Preview()
	require.NoError(t, err)
	assert.Empty(t, objects)
}

// Hub renders one component under HubReady over both processes and their
// pairing Secret, and the component takes part in Ready.
func TestHubRendersOneComponentOverBothProcesses(t *testing.T) {
	t.Parallel()

	built, err := hubComponents(fixtureHubMinimal(t))
	require.NoError(t, err)

	require.Len(t, built.Ready, 1)
	objects, err := built.Components[0].Preview()
	require.NoError(t, err)

	var names []string
	for _, obj := range objects {
		names = append(names, fmt.Sprintf("%T/%s", obj, obj.GetName()))
	}
	assert.ElementsMatch(
		t, []string{
			"*v1.Secret/my-management-hub-pusher",
			"*v1.Deployment/my-management-hub-restapi",
			"*v1.Service/my-management-hub-restapi",
			"*v1.Deployment/my-management-hub-websockets",
			"*v1.Service/my-management-hub-websockets",
		}, names,
	)
}

// Hub does not start with a Console setting, and Camunda removes the Web
// Modeler names in 8.12. No container of Hub carries either prefix, the
// attached clusters included.
func TestHubEnvHasNoConsoleOrModelerKeys(t *testing.T) {
	t.Parallel()

	for name, in := range map[string]Input{
		"minimal":   fixtureHubMinimal(t),
		"realistic": fixtureHubRealistic(t),
		"keycloak":  fixtureHubKeycloak(t),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, comp := range []string{ComponentHubRestapi, ComponentHubWebsockets} {
				for _, e := range componentEnv(in, comp) {
					assert.False(t, strings.HasPrefix(e.Name, "CAMUNDA_CONSOLE_"), "%s sets %s", comp, e.Name)
					assert.False(t, strings.HasPrefix(e.Name, "CAMUNDA_MODELER_"), "%s sets %s", comp, e.Name)
				}
			}
		})
	}
}

// The restapi environment is the table of the Hub property reference, with
// the values that the spec and the identity provider give.
func TestHubRestapiEnvIsTheDocumentedTable(t *testing.T) {
	t.Parallel()

	env := renderedEnv(fixtureHubMinimal(t), ComponentHubRestapi)

	assert.Equal(
		t, map[string]string{
			"SPRING_DATASOURCE_URL":                               "jdbc:postgresql://postgres.camunda.svc:5432/hub",
			"SPRING_DATASOURCE_USERNAME":                          "secretKeyRef:hub-db-credentials/username",
			"SPRING_DATASOURCE_PASSWORD":                          "secretKeyRef:hub-db-credentials/password",
			"SPRING_MAIL_HOST":                                    "smtp.example.com",
			"SPRING_MAIL_PORT":                                    "587",
			"SPRING_MAIL_PROPERTIES_MAIL_SMTP_STARTTLS_ENABLE":    "true",
			"SPRING_MAIL_PROPERTIES_MAIL_SMTP_AUTH":               "false",
			"CAMUNDA_HUB_MAIL_FROMADDRESS":                        "noreply@example.com",
			"CAMUNDA_HUB_SERVER_URL":                              fixtureHubURL,
			"CAMUNDA_HUB_SERVER_HTTPSONLY":                        "true",
			"CAMUNDA_HUB_OAUTH2_CLIENTID":                         fixtureWebModelerClientID,
			"CAMUNDA_IDENTITY_BASEURL":                            "http://my-management-identity.camunda.svc:80",
			"CAMUNDA_IDENTITY_TYPE":                               "GENERIC",
			"CAMUNDA_HUB_SECURITY_JWT_AUDIENCE_INTERNALAPI":       fixtureWebModelerAPIAudience,
			"CAMUNDA_HUB_SECURITY_JWT_AUDIENCE_PUBLICAPI":         "web-modeler-public-api",
			"SPRING_SECURITY_OAUTH2_RESOURCESERVER_JWT_ISSUERURI": fixtureIssuer,
			"SPRING_SECURITY_OAUTH2_RESOURCESERVER_JWT_JWKSETURI": fixtureIssuer + "/.well-known/jwks.json",
			"CAMUNDA_IDENTITY_ISSUERBACKENDURL":                   fixtureIssuer,
			"CAMUNDA_HUB_PUSHER_HOST":                             "my-management-hub-websockets.camunda.svc",
			"CAMUNDA_HUB_PUSHER_PORT":                             "80",
			"CAMUNDA_HUB_PUSHER_APPID":                            "hub",
			"CAMUNDA_HUB_PUSHER_KEY":                              "secretKeyRef:my-management-hub-pusher/app-key",
			"CAMUNDA_HUB_PUSHER_SECRET":                           "secretKeyRef:my-management-hub-pusher/app-secret",
			"CAMUNDA_HUB_PUSHER_CLIENT_HOST":                      "hub-ws.example.com",
			"CAMUNDA_HUB_PUSHER_CLIENT_PORT":                      "443",
			"CAMUNDA_HUB_PUSHER_CLIENT_PATH":                      "/",
			"CAMUNDA_HUB_PUSHER_CLIENT_FORCETLS":                  "true",
		}, env,
	)
}

// A server with credentials needs SMTP authentication, which the default of
// Hub turns off together with STARTTLS. The context path follows a URL under
// a path, and the username claim and the license follow the platform config.
func TestHubRestapiEnvCarriesTheOptionalSettings(t *testing.T) {
	t.Parallel()

	env := renderedEnv(fixtureHubRealistic(t), ComponentHubRestapi)

	assert.Equal(t, "false", env["SPRING_MAIL_PROPERTIES_MAIL_SMTP_STARTTLS_ENABLE"])
	assert.Equal(t, "true", env["SPRING_MAIL_PROPERTIES_MAIL_SMTP_AUTH"])
	assert.Equal(t, "secretKeyRef:smtp-credentials/username", env["SPRING_MAIL_USERNAME"])
	assert.Equal(t, "secretKeyRef:smtp-credentials/password", env["SPRING_MAIL_PASSWORD"])
	assert.Equal(t, "Camunda Hub", env["CAMUNDA_HUB_MAIL_FROMNAME"])
	assert.Equal(t, "/hub", env["SERVER_SERVLET_CONTEXTPATH"])
	assert.Equal(t, "/hub-ws", env["CAMUNDA_HUB_PUSHER_CLIENT_PATH"])
	assert.Equal(t, "hub-public", env["CAMUNDA_HUB_SECURITY_JWT_AUDIENCE_PUBLICAPI"])
	assert.Equal(t, "preferred_username", env["CAMUNDA_IDENTITY_USERNAMECLAIM"])
	assert.Equal(
		t,
		"secretKeyRef:"+MirroredSecretName(newCluster(nil), MirrorPurposeLicense)+"/license",
		env["CAMUNDA_LICENSE_KEY"],
	)
	assert.Contains(
		t,
		hubContainer(t, fixtureHubRealistic(t), ComponentHubRestapi).Env,
		corev1.EnvVar{Name: "CAMUNDA_HUB_FEATURE_AIENABLED", Value: "false"},
	)
}

// The websockets process reads the same pairing as the restapi process, under
// the same base path.
func TestHubWebsocketsEnvIsThePairing(t *testing.T) {
	t.Parallel()

	assert.Equal(
		t, map[string]string{
			"PUSHER_APP_ID":     "hub",
			"PUSHER_APP_KEY":    "secretKeyRef:my-management-hub-pusher/app-key",
			"PUSHER_APP_SECRET": "secretKeyRef:my-management-hub-pusher/app-secret",
			"PUSHER_APP_PATH":   "/hub-ws",
		}, renderedEnv(fixtureHubRealistic(t), ComponentHubWebsockets),
	)
}

// Hub reads the cluster list only when it starts, so a change of the list
// rolls the restapi pods. The rollout starts a new pod before it stops an
// old one, so Hub keeps serving.
func TestHubRestapiRollsWithSurge(t *testing.T) {
	t.Parallel()

	restapi := hubDeployment(t, fixtureHubMinimal(t), HubRestapiName)
	assert.Equal(t, appsv1.RollingUpdateDeploymentStrategyType, restapi.Spec.Strategy.Type)
	require.NotNil(t, restapi.Spec.Strategy.RollingUpdate)
	assert.Equal(t, intstr.FromInt32(0), *restapi.Spec.Strategy.RollingUpdate.MaxUnavailable)
	assert.Equal(t, intstr.FromInt32(1), *restapi.Spec.Strategy.RollingUpdate.MaxSurge)

	websockets := hubDeployment(t, fixtureHubMinimal(t), HubWebsocketsName)
	assert.Equal(t, appsv1.DeploymentStrategy{}, websockets.Spec.Strategy)
}

// The restapi process answers its probes on the management port. Its
// liveness endpoint holds no check of the database, so it carries a liveness
// probe. The websockets process answers on its only port.
func TestHubProbes(t *testing.T) {
	t.Parallel()

	in := fixtureHubMinimal(t)

	restapi := hubContainer(t, in, ComponentHubRestapi)
	assert.Equal(
		t, []corev1.ContainerPort{
			{Name: "http", ContainerPort: 8081, Protocol: corev1.ProtocolTCP},
			{Name: "management", ContainerPort: 8091, Protocol: corev1.ProtocolTCP},
		}, restapi.Ports,
	)
	expectHTTPProbe(t, restapi.StartupProbe, "management", "/health/readiness")
	expectHTTPProbe(t, restapi.ReadinessProbe, "management", "/health/readiness")
	expectHTTPProbe(t, restapi.LivenessProbe, "management", "/health/liveness")

	websockets := hubContainer(t, in, ComponentHubWebsockets)
	assert.Equal(
		t, []corev1.ContainerPort{
			{Name: "http", ContainerPort: 8060, Protocol: corev1.ProtocolTCP},
		}, websockets.Ports,
	)
	expectHTTPProbe(t, websockets.StartupProbe, "http", "/up")
	expectHTTPProbe(t, websockets.ReadinessProbe, "http", "/up")
	assert.Nil(t, websockets.LivenessProbe)
}

// From 8.10 the two image keys of Web Modeler resolve to the repositories of
// Hub.
func TestHubRunsTheHubImages(t *testing.T) {
	t.Parallel()

	in := fixtureHubMinimal(t)

	assert.Equal(t, "camunda/hub:"+fixtureHubVersion, hubContainer(t, in, ComponentHubRestapi).Image)
	assert.Equal(t, "camunda/hub-websockets:"+fixtureHubVersion, hubContainer(t, in, ComponentHubWebsockets).Image)
}

// A rotated pusher credential rolls both Hub processes and nothing else.
func TestHubConfigHashFollowsThePusherCredential(t *testing.T) {
	t.Parallel()

	before := fixtureHubMinimal(t)
	after := fixtureHubMinimal(t)
	after.HubPusher.Key.SourceUID = "rotated"

	assert.NotEqual(t, ConfigHash(before, ComponentHubRestapi), ConfigHash(after, ComponentHubRestapi))
	assert.NotEqual(t, ConfigHash(before, ComponentHubWebsockets), ConfigHash(after, ComponentHubWebsockets))
	assert.Equal(t, ConfigHash(before, ComponentIdentity), ConfigHash(after, ComponentIdentity))
	assert.Equal(
		t, ConfigHash(before, ComponentWebModelerRestapi), ConfigHash(after, ComponentWebModelerRestapi),
	)
}

// Hub uses the clients of Web Modeler, so the oidc mode needs both of them on
// the platform config, and needs no Console client.
func TestHubNeedsTheWebModelerClientsInTheOIDCMode(t *testing.T) {
	t.Parallel()

	in := fixtureHubMinimal(t)
	in.Platform = newPlatform(nil)

	_, err := ResolveIdentityProvider(in)

	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Contains(t, failure.Message, "spec.auth.oidc.management.clients.webModeler")
}

// In a Keycloak mode, Management Identity creates the web-modeler client of
// Hub from the root URL of Hub, and gives the first administrator the two
// roles of Hub. It creates no Console client.
func TestHubInTheKeycloakModes(t *testing.T) {
	t.Parallel()

	in := fixtureHubKeycloak(t)
	identity := renderedEnv(in, ComponentIdentity)

	assert.Equal(t, fixtureHubURL, identity["KEYCLOAK_INIT_WEBMODELER_ROOT_URL"])
	assert.NotContains(t, identity, "KEYCLOAK_INIT_CONSOLE_ROOT_URL")
	assert.Equal(t, []string{"ManagementIdentity", "Optimize", "Hub", "Hub Admin"}, keycloakAdminRoles(in))

	hub := renderedEnv(in, ComponentHubRestapi)
	assert.Equal(t, "web-modeler", hub["CAMUNDA_HUB_OAUTH2_CLIENTID"])
	assert.Equal(t, "web-modeler-api", hub["CAMUNDA_HUB_SECURITY_JWT_AUDIENCE_INTERNALAPI"])
	assert.Equal(t, "web-modeler-public-api", hub["CAMUNDA_HUB_SECURITY_JWT_AUDIENCE_PUBLICAPI"])
	assert.Equal(t, "KEYCLOAK", hub["CAMUNDA_IDENTITY_TYPE"])
}

// The workload block of each process sets its replicas, and the account of
// spec.hub.serviceAccount takes both pods.
func TestHubWorkloadsAndAccount(t *testing.T) {
	t.Parallel()

	in := fixtureHubRealistic(t)

	assert.Equal(t, int32(2), *hubDeployment(t, in, HubRestapiName).Spec.Replicas)
	assert.Equal(t, int32(1), *hubDeployment(t, in, HubWebsocketsName).Spec.Replicas)
	assert.Equal(t, fixtureName+"-hub", PodServiceAccountName(in.Cluster, ComponentHubRestapi))
	assert.Equal(t, fixtureName+"-hub", PodServiceAccountName(in.Cluster, ComponentHubWebsockets))
}

// A Hub plane routes the two Hub Services under the paths of their URLs, and
// each route names a port that the render produces. It routes no Console and
// no Web Modeler.
func TestEndpointsOfAHubPlane(t *testing.T) {
	t.Parallel()

	in := fixtureHubRealistic(t)
	built, err := hubComponents(in)
	require.NoError(t, err)
	objects, err := built.Components[0].Preview()
	require.NoError(t, err)
	rendered := map[string][]int32{}
	for _, obj := range objects {
		if svc, ok := obj.(*corev1.Service); ok {
			for _, port := range svc.Spec.Ports {
				rendered[svc.Name] = append(rendered[svc.Name], port.Port)
			}
		}
	}

	routes := map[string]v1.Endpoint{}
	for _, endpoint := range Endpoints(in.Cluster) {
		routes[endpoint.Name] = endpoint
	}

	assert.ElementsMatch(
		t,
		[]string{v1.EndpointIdentity, v1.EndpointHub, v1.EndpointHubWebsockets},
		slices.Collect(maps.Keys(routes)),
	)
	assert.Equal(
		t, v1.Endpoint{
			Name: v1.EndpointHub, Service: "my-management-hub-restapi", Port: 80,
			PathPrefix: "/hub", Protocol: v1.EndpointProtocolHTTP,
		}, routes[v1.EndpointHub],
	)
	assert.Equal(
		t, v1.Endpoint{
			Name: v1.EndpointHubWebsockets, Service: "my-management-hub-websockets", Port: 80,
			PathPrefix: "/hub-ws", Protocol: v1.EndpointProtocolHTTP,
		}, routes[v1.EndpointHubWebsockets],
	)
	for _, name := range []string{v1.EndpointHub, v1.EndpointHubWebsockets} {
		assert.Contains(t, rendered[routes[name].Service], routes[name].Port)
	}
}

// The restapi Service sends traffic only to pods that serve, and every pod of
// a Hub that the spec runs as it asks serves.
func TestHubServiceSelectsTheServingPods(t *testing.T) {
	t.Parallel()

	in := fixtureHubRealistic(t)
	in.Cluster.Spec.Hub.Restapi.PodLabels = map[string]string{HubServingLabel: "false"}

	selector := hubService(t, in, HubRestapiName).Spec.Selector
	assert.Equal(t, "true", selector[HubServingLabel])
	assert.Subset(t, hubDeployment(t, in, HubRestapiName).Spec.Template.Labels, selector)
}

// Hub applies the pairing Secret and the Services before its workloads, and
// the restapi Deployment last, so a Hub component that reconciled without an
// error has applied the restapi Deployment too.
func TestHubRegistersItsWorkloadsLast(t *testing.T) {
	t.Parallel()

	built, err := hubComponents(fixtureHubMinimal(t))
	require.NoError(t, err)
	objects, err := built.Components[0].Preview()
	require.NoError(t, err)

	var names []string
	for _, obj := range objects {
		names = append(names, fmt.Sprintf("%T/%s", obj, obj.GetName()))
	}
	assert.Equal(
		t, []string{
			"*v1.Secret/my-management-hub-pusher",
			"*v1.Service/my-management-hub-restapi",
			"*v1.Service/my-management-hub-websockets",
			"*v1.Deployment/my-management-hub-websockets",
			"*v1.Deployment/my-management-hub-restapi",
		}, names,
	)
}

// While Hub waits for the backup of the Web Modeler database, no Hub workload
// runs. The pairing Secret and the Services stay, and Hub stays in Ready, so
// the plane does not read ready while it waits.
func TestHubQuiesceRunsNoWorkload(t *testing.T) {
	t.Parallel()

	in := fixtureHubMinimal(t)
	in.HubPhase = HubPhaseQuiesce

	built, err := hubComponents(in)
	require.NoError(t, err)
	require.Len(t, built.Ready, 1)
	objects, err := built.Components[0].Preview()
	require.NoError(t, err)

	var names []string
	for _, obj := range objects {
		names = append(names, fmt.Sprintf("%T/%s", obj, obj.GetName()))
	}
	assert.ElementsMatch(
		t, []string{
			"*v1.Secret/my-management-hub-pusher",
			"*v1.Service/my-management-hub-restapi",
			"*v1.Service/my-management-hub-websockets",
		}, names,
	)
}

// While Hub migrates the Web Modeler database, one restapi pod runs, whatever
// the workload block asks for. Nothing restarts it while it migrates, no
// Service selects it, and a changed template stops it before another pod
// starts. The websockets process does not run.
func TestHubMigrateRunsOnePodThatNoServiceSelects(t *testing.T) {
	t.Parallel()

	in := fixtureHubRealistic(t)
	in.Cluster.Spec.Hub.Restapi.PodLabels = map[string]string{HubServingLabel: "true"}
	in.HubPhase = HubPhaseMigrate

	restapi := hubDeployment(t, in, HubRestapiName)
	assert.Equal(t, int32(1), *restapi.Spec.Replicas)
	assert.Equal(t, appsv1.DeploymentStrategy{Type: appsv1.RecreateDeploymentStrategyType}, restapi.Spec.Strategy)

	container := restapi.Spec.Template.Spec.Containers[0]
	assert.Nil(t, container.LivenessProbe)
	assert.Nil(t, container.StartupProbe)
	expectHTTPProbe(t, container.ReadinessProbe, "management", "/health/readiness")
	assert.Equal(t, "1Gi", container.Resources.Requests.Memory().String(), "the workload block still applies")

	pods := restapi.Spec.Template.Labels
	assert.Subset(t, pods, HubRestapiPodLabels(in.Cluster))
	assert.Equal(t, "true", pods[HubMigrationLabel])
	assert.Subset(t, pods, restapi.Spec.Selector.MatchLabels)
	selector := hubService(t, in, HubRestapiName).Spec.Selector
	assert.NotEqual(t, selector[HubServingLabel], pods[HubServingLabel], "the Service must not select the pod")

	assert.Equal(t, int32(0), *hubDeployment(t, in, HubWebsocketsName).Spec.Replicas)
}

// The pod that migrates the Web Modeler database gets no cluster list, so a
// cluster that joins, leaves, or upgrades does not roll it and start the
// migration over. The serving pods list the clusters.
func TestHubMigrateRendersNoClusterList(t *testing.T) {
	t.Parallel()

	migrating := fixtureHubMigrating(t)
	for name := range renderedEnv(migrating, ComponentHubRestapi) {
		assert.False(t, strings.HasPrefix(name, "CAMUNDA_HUB_CLUSTERS_"), "the migration pod reads %s", name)
	}

	alone := fixtureHubMigrating(t)
	alone.Clusters = nil
	assert.Equal(t, ConfigHash(alone, ComponentHubRestapi), ConfigHash(migrating, ComponentHubRestapi))
	assert.Equal(
		t,
		ConfigHash(migrating, ComponentHubRestapi),
		hubDeployment(t, migrating, HubRestapiName).Spec.Template.Annotations[ConfigHashAnnotation],
	)

	serving := fixtureHubRealistic(t)
	assert.Contains(t, renderedEnv(serving, ComponentHubRestapi), "CAMUNDA_HUB_CLUSTERS_0_ID")
}

// hubService returns the previewed Hub Service that name gives.
func hubService(t *testing.T, in Input, name func(*v1.CamundaManagementCluster) string) *corev1.Service {
	t.Helper()

	built, err := hubComponents(in)
	require.NoError(t, err)
	objects, err := built.Components[0].Preview()
	require.NoError(t, err)

	for _, obj := range objects {
		if svc, ok := obj.(*corev1.Service); ok && svc.Name == name(in.Cluster) {
			return svc
		}
	}
	require.Failf(t, "no Service", "no Service %s", name(in.Cluster))

	return nil
}

// hubDeployment returns the previewed Hub Deployment that name gives.
func hubDeployment(
	t *testing.T,
	in Input,
	name func(*v1.CamundaManagementCluster) string,
) *appsv1.Deployment {
	t.Helper()

	built, err := hubComponents(in)
	require.NoError(t, err)
	objects, err := built.Components[0].Preview()
	require.NoError(t, err)

	for _, obj := range objects {
		if workload, ok := obj.(*appsv1.Deployment); ok && workload.Name == name(in.Cluster) {
			return workload
		}
	}
	require.Failf(t, "no Deployment", "no Deployment %s", name(in.Cluster))

	return nil
}

// hubContainer returns the container of the previewed Hub Deployment of comp.
func hubContainer(t *testing.T, in Input, comp string) corev1.Container {
	t.Helper()

	name := HubRestapiName
	if comp == ComponentHubWebsockets {
		name = HubWebsocketsName
	}

	return hubDeployment(t, in, name).Spec.Template.Spec.Containers[0]
}

// expectHTTPProbe asserts that probe calls path on the named port.
func expectHTTPProbe(t *testing.T, probe *corev1.Probe, port, path string) {
	t.Helper()

	require.NotNil(t, probe)
	require.NotNil(t, probe.HTTPGet)
	assert.Equal(t, intstr.FromString(port), probe.HTTPGet.Port)
	assert.Equal(t, path, probe.HTTPGet.Path)
}
