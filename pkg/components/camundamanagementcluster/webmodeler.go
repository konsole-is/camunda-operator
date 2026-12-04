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

	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/images"
)

// The environment variables of the Web Modeler restapi container that no other
// component of the management plane sets. Every one of them is on the
// configuration page, in the section its comment names. Web Modeler also sets
// CAMUNDA_IDENTITY_TYPE, which identity.go declares.
//
// Configuration of the restapi component:
// https://docs.camunda.io/docs/self-managed/components/modeler/web-modeler/configuration/
// Web Modeler reads its database under the names that modeling.go declares
// ("Database").
const (
	// The SMTP server that Web Modeler sends its notifications through. It
	// does not start without one ("SMTP / email").
	webModelerEnvMailHost        = "RESTAPI_MAIL_HOST"
	webModelerEnvMailPort        = "RESTAPI_MAIL_PORT"
	webModelerEnvMailUser        = "RESTAPI_MAIL_USER"
	webModelerEnvMailPassword    = "RESTAPI_MAIL_PASSWORD"
	webModelerEnvMailEnableTLS   = "RESTAPI_MAIL_ENABLE_TLS"
	webModelerEnvMailFromAddress = "RESTAPI_MAIL_FROM_ADDRESS"
	webModelerEnvMailFromName    = "RESTAPI_MAIL_FROM_NAME"
	// webModelerEnvServerURL is the URL that a browser reaches Web Modeler
	// at. Web Modeler builds its login redirects and the links in its
	// notification emails from it ("General").
	webModelerEnvServerURL = "RESTAPI_SERVER_URL"
	// webModelerEnvContextPath is required when the server URL does not point
	// at the root of its domain ("General").
	webModelerEnvContextPath = "SERVER_SERVLET_CONTEXTPATH"
	// webModelerEnvHTTPSOnly redirects a browser from http to https. It
	// defaults to true, so an http external URL needs it turned off
	// ("General").
	webModelerEnvHTTPSOnly = "SERVER_HTTPS_ONLY"
	// webModelerEnvClientID is the client of the Web Modeler user interface
	// ("Identity / Keycloak").
	webModelerEnvClientID = "OAUTH2_CLIENT_ID"
	// webModelerEnvIdentityBaseURL is the in-cluster URL of Management
	// Identity, which Web Modeler reads its users from ("Identity /
	// Keycloak").
	webModelerEnvIdentityBaseURL = "CAMUNDA_IDENTITY_BASEURL"
	// The two audiences that Web Modeler validates: the internal one in the
	// tokens of a person, the public one in the tokens of an application that
	// calls the Web Modeler API ("Identity / Keycloak").
	webModelerEnvAudienceInternalAPI = "CAMUNDA_MODELER_SECURITY_JWT_AUDIENCE_INTERNAL_API"
	webModelerEnvAudiencePublicAPI   = "CAMUNDA_MODELER_SECURITY_JWT_AUDIENCE_PUBLIC_API"
	// The issuer of the tokens, for validation ("Identity / Keycloak"). The
	// backend URL is the one that Web Modeler requests the provider
	// configuration from, from inside the Kubernetes cluster.
	webModelerEnvIssuerURI        = "SPRING_SECURITY_OAUTH2_RESOURCESERVER_JWT_ISSUER_URI"
	webModelerEnvJWKSetURI        = "SPRING_SECURITY_OAUTH2_RESOURCESERVER_JWT_JWK_SET_URI"
	webModelerEnvIssuerBackendURL = "RESTAPI_OAUTH2_TOKEN_ISSUER_BACKEND_URL"
	// webModelerEnvUsernameClaim is the token claim that Web Modeler reads a
	// username from. It defaults to "name" ("Identity / Keycloak").
	webModelerEnvUsernameClaim = "CAMUNDA_MODELER_OAUTH2_TOKEN_USERNAMECLAIM"
	// The WebSocket server as the restapi process reaches it ("WebSocket").
	// The three credentials must match the ones of the websockets process.
	webModelerEnvPusherHost   = "RESTAPI_PUSHER_HOST"
	webModelerEnvPusherPort   = "RESTAPI_PUSHER_PORT"
	webModelerEnvPusherAppID  = "RESTAPI_PUSHER_APP_ID"
	webModelerEnvPusherKey    = "RESTAPI_PUSHER_KEY"
	webModelerEnvPusherSecret = "RESTAPI_PUSHER_SECRET"
	// The WebSocket server as a browser reaches it ("WebSocket").
	webModelerEnvClientPusherHost     = "CLIENT_PUSHER_HOST"
	webModelerEnvClientPusherPort     = "CLIENT_PUSHER_PORT"
	webModelerEnvClientPusherPath     = "CLIENT_PUSHER_PATH"
	webModelerEnvClientPusherForceTLS = "CLIENT_PUSHER_FORCE_TLS"
)

// The literal values and the identities that the renderer sets.
const (
	// webModelerDefaultPublicAPIAudience is what Web Modeler validates in the
	// tokens of the public API when the platform config names no audience of
	// its own ("Identity / Keycloak").
	webModelerDefaultPublicAPIAudience = "web-modeler-public-api"
	// webModelerRestapiHealthPath is the readiness endpoint on the management
	// port, and webModelerWebsocketsHealthPath the one of the websockets
	// process on its only port
	// (https://docs.camunda.io/docs/self-managed/components/modeler/web-modeler/monitoring/).
	webModelerRestapiHealthPath    = "/health/readiness"
	webModelerWebsocketsHealthPath = "/up"
)

// webModelerComponents renders Web Modeler as one component under
// WebModelerReady, in the shape of modelingComponents.
func webModelerComponents(in Input) (Built, error) {
	pusher, err := pusherSecret(in, PusherSecretName(in.Cluster), ComponentWebModeler, in.Pusher)
	if err != nil {
		return Built{}, err
	}

	restapi, err := processDeployment(
		in, ComponentWebModelerRestapi, WebModelerRestapiName(in.Cluster), webModelerRestapiContainerSpec(in), nil,
	)
	if err != nil {
		return Built{}, err
	}

	websockets, err := processDeployment(
		in, ComponentWebModelerWebsockets, WebModelerWebsocketsName(in.Cluster),
		webModelerWebsocketsContainerSpec(in), nil,
	)
	if err != nil {
		return Built{}, err
	}

	return modelingComponents(in, modelingApp{
		component:  ComponentWebModeler,
		condition:  v1.ConditionWebModelerReady,
		deployed:   in.Cluster.Spec.WebModeler != nil,
		pusher:     pusher,
		restapi:    restapi,
		websockets: websockets,
		restapiService: restapiService(
			in, WebModelerRestapiName(in.Cluster), ComponentWebModelerRestapi,
			WebModelerRestapiServicePortHTTP, WebModelerRestapiServicePortManagement,
		),
		websocketsService: websocketsService(
			in, WebModelerWebsocketsName(in.Cluster), ComponentWebModelerWebsockets,
			WebModelerWebsocketsServicePortHTTP,
		),
	})
}

// webModelerRestapiContainerSpec renders the restapi container. Like
// Management Identity it carries no liveness probe: its health endpoint
// aggregates the check of the Web Modeler datasource, so a liveness probe
// would restart every pod in a loop while the database is unreachable.
func webModelerRestapiContainerSpec(in Input) corev1.Container {
	return corev1.Container{
		Name: restapiContainer,
		Image: images.Resolve(
			in.Platform, images.WebModelerRestapi, in.webModeler().Version,
		),
		Env: webModelerRestapiEnv(in),
		Ports: []corev1.ContainerPort{
			{
				Name:          portNameHTTP,
				ContainerPort: WebModelerRestapiPortHTTP,
				Protocol:      corev1.ProtocolTCP,
			},
			{
				Name:          portNameManagement,
				ContainerPort: WebModelerRestapiPortManagement,
				Protocol:      corev1.ProtocolTCP,
			},
		},
		StartupProbe: probe(
			portNameManagement, webModelerRestapiHealthPath,
			startupPeriodSeconds, startupFailureThreshold,
		),
		ReadinessProbe: probe(
			portNameManagement, webModelerRestapiHealthPath, readinessPeriodSeconds, 0,
		),
	}
}

// webModelerRestapiEnv renders the environment of the restapi container: its
// database, the SMTP server, where a browser reaches it, the identity
// provider, the WebSocket pairing, the license, and the attached clusters.
func webModelerRestapiEnv(in Input) []corev1.EnvVar {
	spec := in.webModeler()

	env := datasourceEnv(in.Databases.WebModeler)
	env = append(env, webModelerMailEnv(spec.Mail, in.WebModelerMail)...)
	env = append(env, serverEnv(serverEnvNames{
		url:         webModelerEnvServerURL,
		httpsOnly:   webModelerEnvHTTPSOnly,
		contextPath: webModelerEnvContextPath,
	}, spec.ExternalURL)...)
	env = append(env, providerEnv(in, providerEnvNames{
		clientID:         webModelerEnvClientID,
		identityBaseURL:  webModelerEnvIdentityBaseURL,
		audienceInternal: webModelerEnvAudienceInternalAPI,
		audiencePublic:   webModelerEnvAudiencePublicAPI,
		issuerURI:        webModelerEnvIssuerURI,
		issuerBackendURL: webModelerEnvIssuerBackendURL,
		jwkSetURI:        webModelerEnvJWKSetURI,
		usernameClaim:    webModelerEnvUsernameClaim,
	})...)
	env = append(env, pusherEnv(
		in, pusherEnvNames{
			host:           webModelerEnvPusherHost,
			port:           webModelerEnvPusherPort,
			appID:          webModelerEnvPusherAppID,
			key:            webModelerEnvPusherKey,
			secret:         webModelerEnvPusherSecret,
			clientHost:     webModelerEnvClientPusherHost,
			clientPort:     webModelerEnvClientPusherPort,
			clientPath:     webModelerEnvClientPusherPath,
			clientForceTLS: webModelerEnvClientPusherForceTLS,
		}, webModelerPusherTarget(in),
	)...)

	if ref := in.Platform.LicenseSecretRef; ref != nil {
		env = append(env, corev1.EnvVar{
			Name:      camundaconfig.EnvLicenseKey,
			ValueFrom: secretSource(ref.Name, ref.Key),
		})
	}

	return append(env, clustersEnv(in.Clusters)...)
}

// webModelerMailEnv renders the SMTP server. The user and the password are
// left out for a server that needs no credentials.
func webModelerMailEnv(mail v1.WebModelerMailSpec, ref *v1.LocalCredentialsSecretRef) []corev1.EnvVar {
	env := []corev1.EnvVar{
		{Name: webModelerEnvMailHost, Value: mail.SMTPHost},
		{Name: webModelerEnvMailPort, Value: strconv.Itoa(int(mail.SMTPPort))},
		{Name: webModelerEnvMailEnableTLS, Value: strconv.FormatBool(mail.TLS == nil || *mail.TLS)},
		{Name: webModelerEnvMailFromAddress, Value: mail.FromAddress},
	}
	if mail.FromName != "" {
		env = append(env, corev1.EnvVar{Name: webModelerEnvMailFromName, Value: mail.FromName})
	}
	if ref != nil {
		env = append(
			env,
			corev1.EnvVar{
				Name:      webModelerEnvMailUser,
				ValueFrom: secretSource(ref.Name, ref.UsernameKey),
			},
			corev1.EnvVar{
				Name:      webModelerEnvMailPassword,
				ValueFrom: secretSource(ref.Name, ref.PasswordKey),
			},
		)
	}

	return env
}

// webModelerPusherTarget is the WebSocket server of Web Modeler.
func webModelerPusherTarget(in Input) pusherTarget {
	return pusherTarget{
		service:     WebModelerWebsocketsName(in.Cluster),
		port:        WebModelerWebsocketsServicePortHTTP,
		appID:       PusherAppID,
		secret:      PusherSecretName(in.Cluster),
		externalURL: in.webModeler().WebsocketsExternalURL,
	}
}

// webModelerWebsocketsContainerSpec renders the websockets container. It reads
// the same pairing credentials as the restapi container and nothing else.
func webModelerWebsocketsContainerSpec(in Input) corev1.Container {
	return corev1.Container{
		Name: websocketsContainer,
		Image: images.Resolve(
			in.Platform, images.WebModelerWebsockets, in.webModeler().Version,
		),
		Env: webModelerWebsocketsEnv(in),
		Ports: []corev1.ContainerPort{{
			Name:          portNameHTTP,
			ContainerPort: WebModelerWebsocketsPortHTTP,
			Protocol:      corev1.ProtocolTCP,
		}},
		StartupProbe: probe(
			portNameHTTP, webModelerWebsocketsHealthPath,
			startupPeriodSeconds, startupFailureThreshold,
		),
		ReadinessProbe: probe(
			portNameHTTP, webModelerWebsocketsHealthPath, readinessPeriodSeconds, 0,
		),
	}
}

// webModelerWebsocketsEnv renders the environment of the websockets
// container.
func webModelerWebsocketsEnv(in Input) []corev1.EnvVar {
	return websocketsEnv(webModelerPusherTarget(in))
}
