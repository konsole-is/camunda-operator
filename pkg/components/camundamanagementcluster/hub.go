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

	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/mutation/editors"
	"github.com/sourcehawk/operator-component-framework/pkg/mutation/selectors"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/deployment"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/images"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

// MutationHubMigration is the mutation of both Hub Deployments that renders
// the migration of the Web Modeler database. It is active only while
// Input.HubPhase is HubPhaseMigrate.
const MutationHubMigration = "HubMigration"

// The environment variables of the Hub restapi container. Each one is on the
// property reference of Hub, in the section its comment names. Hub also reads
// CAMUNDA_IDENTITY_TYPE, which identity.go declares.
//
// Property reference of the restapi component:
// https://docs.camunda.io/docs/self-managed/components/hub/configuration/properties/
//
// Hub reads its database under the names that modeling.go declares.
const (
	// The SMTP server that Hub sends its notifications through ("SMTP /
	// email"). Hub does not start without the sender address.
	hubEnvMailHost        = "SPRING_MAIL_HOST"
	hubEnvMailPort        = "SPRING_MAIL_PORT"
	hubEnvMailUsername    = "SPRING_MAIL_USERNAME"
	hubEnvMailPassword    = "SPRING_MAIL_PASSWORD"
	hubEnvMailAuth        = "SPRING_MAIL_PROPERTIES_MAIL_SMTP_AUTH"
	hubEnvMailStartTLS    = "SPRING_MAIL_PROPERTIES_MAIL_SMTP_STARTTLS_ENABLE"
	hubEnvMailFromAddress = "CAMUNDA_HUB_MAIL_FROMADDRESS"
	hubEnvMailFromName    = "CAMUNDA_HUB_MAIL_FROMNAME"
	// hubEnvServerURL is the URL that a browser reaches Hub at ("General").
	hubEnvServerURL = "CAMUNDA_HUB_SERVER_URL"
	// hubEnvContextPath is required when the server URL does not point at the
	// root of its domain ("General").
	hubEnvContextPath = "SERVER_SERVLET_CONTEXTPATH"
	// hubEnvHTTPSOnly redirects a browser from http to https. It defaults to
	// true, so an http external URL needs it turned off ("General").
	hubEnvHTTPSOnly = "CAMUNDA_HUB_SERVER_HTTPSONLY"
	// The identity provider and Management Identity ("Identity / Keycloak").
	hubEnvClientID            = "CAMUNDA_HUB_OAUTH2_CLIENTID"
	hubEnvIdentityBaseURL     = "CAMUNDA_IDENTITY_BASEURL"
	hubEnvAudienceInternalAPI = "CAMUNDA_HUB_SECURITY_JWT_AUDIENCE_INTERNALAPI"
	hubEnvAudiencePublicAPI   = "CAMUNDA_HUB_SECURITY_JWT_AUDIENCE_PUBLICAPI"
	hubEnvIssuerURI           = "SPRING_SECURITY_OAUTH2_RESOURCESERVER_JWT_ISSUERURI"
	hubEnvJWKSetURI           = "SPRING_SECURITY_OAUTH2_RESOURCESERVER_JWT_JWKSETURI"
	hubEnvIssuerBackendURL    = "CAMUNDA_IDENTITY_ISSUERBACKENDURL"
	hubEnvUsernameClaim       = "CAMUNDA_IDENTITY_USERNAMECLAIM"
	// The WebSocket server as the restapi process reaches it ("WebSocket").
	// The three credentials must match the ones of the websockets process.
	hubEnvPusherHost   = "CAMUNDA_HUB_PUSHER_HOST"
	hubEnvPusherPort   = "CAMUNDA_HUB_PUSHER_PORT"
	hubEnvPusherAppID  = "CAMUNDA_HUB_PUSHER_APPID"
	hubEnvPusherKey    = "CAMUNDA_HUB_PUSHER_KEY"
	hubEnvPusherSecret = "CAMUNDA_HUB_PUSHER_SECRET"
	// The WebSocket server as a browser reaches it ("WebSocket").
	hubEnvClientPusherHost     = "CAMUNDA_HUB_PUSHER_CLIENT_HOST"
	hubEnvClientPusherPort     = "CAMUNDA_HUB_PUSHER_CLIENT_PORT"
	hubEnvClientPusherPath     = "CAMUNDA_HUB_PUSHER_CLIENT_PATH"
	hubEnvClientPusherForceTLS = "CAMUNDA_HUB_PUSHER_CLIENT_FORCETLS"
)

// The literal values that the Hub renderer sets.
const (
	// hubRestapiReadinessPath and hubRestapiLivenessPath are the health
	// endpoints of the restapi process on its management port, and
	// hubWebsocketsHealthPath the one of the websockets process
	// (https://docs.camunda.io/docs/self-managed/components/hub/monitoring/).
	hubRestapiReadinessPath = "/health/readiness"
	hubRestapiLivenessPath  = "/health/liveness"
	hubWebsocketsHealthPath = "/up"
)

// hubComponents renders Hub as one component under HubReady, in the shape of
// modelingComponents.
func hubComponents(in Input) (Built, error) {
	pusher, err := pusherSecret(in, HubPusherSecretName(in.Cluster), ComponentHub, in.HubPusher)
	if err != nil {
		return Built{}, err
	}

	restapi, err := processDeployment(in, process{
		comp:      ComponentHubRestapi,
		name:      HubRestapiName(in.Cluster),
		container: hubRestapiContainerSpec(in),
		strategy:  hubRestapiStrategy(),
		podLabels: map[string]string{HubServingLabel: "true"},
		// The migration needs one pod that no Service selects, whatever the
		// workload block asks for, so it goes after the overrides.
		mutations: []deployment.Mutation{hubMigrationRestapi(in)},
	})
	if err != nil {
		return Built{}, err
	}

	websockets, err := processDeployment(in, process{
		comp:      ComponentHubWebsockets,
		name:      HubWebsocketsName(in.Cluster),
		container: hubWebsocketsContainerSpec(in),
		mutations: []deployment.Mutation{hubMigrationWebsockets(in)},
	})
	if err != nil {
		return Built{}, err
	}

	restapiSvc := restapiService(
		in, HubRestapiName(in.Cluster), ComponentHubRestapi,
		HubRestapiServicePortHTTP, HubRestapiServicePortManagement,
	)
	restapiSvc.Spec.Selector[HubServingLabel] = "true"

	return modelingComponents(in, modelingApp{
		component:      ComponentHub,
		condition:      v1.ConditionHubReady,
		deployed:       in.Cluster.Spec.Hub != nil,
		held:           in.HubPhase == HubPhaseQuiesce,
		pusher:         pusher,
		restapi:        restapi,
		websockets:     websockets,
		restapiService: restapiSvc,
		websocketsService: websocketsService(
			in, HubWebsocketsName(in.Cluster), ComponentHubWebsockets, HubWebsocketsServicePortHTTP,
		),
	})
}

// hubMigrationRestapi runs the restapi process as the one pod that migrates
// the Web Modeler database, while in.HubPhase is HubPhaseMigrate. Hub runs
// the migration before its health endpoints answer, so a liveness or a
// startup probe would restart a migration that takes longer than the probe
// allows. The Recreate strategy stops the pod before a changed template
// starts another one, so two pods never migrate at once.
func hubMigrationRestapi(in Input) deployment.Mutation {
	return deployment.Mutation{
		Name:    MutationHubMigration,
		Feature: feature.NewBooleanGate(in.HubPhase == HubPhaseMigrate),
		Mutate: func(m *deployment.Mutator) error {
			m.EnsureReplicas(1)
			m.EditDeploymentSpec(func(spec *editors.DeploymentSpecEditor) error {
				spec.Raw().Strategy = appsv1.DeploymentStrategy{Type: appsv1.RecreateDeploymentStrategyType}
				return nil
			})
			m.EditPodTemplateMetadata(func(meta *editors.ObjectMetaEditor) error {
				meta.Raw().Labels = labels.Merge(meta.Raw().Labels, map[string]string{
					HubServingLabel:   "false",
					HubMigrationLabel: "true",
				})
				return nil
			})
			m.EditContainers(selectors.ContainerNamed(restapiContainer), func(c *editors.ContainerEditor) error {
				c.Raw().LivenessProbe = nil
				c.Raw().StartupProbe = nil
				return nil
			})

			return nil
		},
	}
}

// hubMigrationWebsockets stops the websockets process while in.HubPhase is
// HubPhaseMigrate. No restapi pod serves a browser then.
func hubMigrationWebsockets(in Input) deployment.Mutation {
	return deployment.Mutation{
		Name:    MutationHubMigration,
		Feature: feature.NewBooleanGate(in.HubPhase == HubPhaseMigrate),
		Mutate: func(m *deployment.Mutator) error {
			m.EnsureReplicas(0)
			return nil
		},
	}
}

// hubRestapiStrategy starts a new restapi pod before it stops an old one. Hub
// reads the cluster list only when it starts, so a change of the list rolls
// the pods, and the rollout keeps one pod that serves.
func hubRestapiStrategy() *appsv1.DeploymentStrategy {
	maxUnavailable := intstr.FromInt32(0)
	maxSurge := intstr.FromInt32(1)

	return &appsv1.DeploymentStrategy{
		Type: appsv1.RollingUpdateDeploymentStrategyType,
		RollingUpdate: &appsv1.RollingUpdateDeployment{
			MaxUnavailable: &maxUnavailable,
			MaxSurge:       &maxSurge,
		},
	}
}

// hubRestapiContainerSpec renders the restapi container. Its liveness
// endpoint holds no check of the database, so a database that cannot be
// reached does not restart the pods.
func hubRestapiContainerSpec(in Input) corev1.Container {
	return corev1.Container{
		Name:  restapiContainer,
		Image: images.Resolve(in.Platform, images.HubRestapi, in.hub().Version),
		Env:   hubRestapiEnv(in),
		Ports: []corev1.ContainerPort{
			{
				Name:          portNameHTTP,
				ContainerPort: HubRestapiPortHTTP,
				Protocol:      corev1.ProtocolTCP,
			},
			{
				Name:          portNameManagement,
				ContainerPort: HubRestapiPortManagement,
				Protocol:      corev1.ProtocolTCP,
			},
		},
		StartupProbe: probe(
			portNameManagement, hubRestapiReadinessPath,
			startupPeriodSeconds, startupFailureThreshold,
		),
		ReadinessProbe: probe(
			portNameManagement, hubRestapiReadinessPath, readinessPeriodSeconds, 0,
		),
		LivenessProbe: probe(
			portNameManagement, hubRestapiLivenessPath, livenessPeriodSeconds, 0,
		),
	}
}

// hubRestapiEnv renders the environment of the restapi container under the
// names of Hub, in the shape of restapiEnv.
func hubRestapiEnv(in Input) []corev1.EnvVar {
	spec := in.hub()

	return restapiEnv(in, restapiApp{
		database:    in.Databases.Hub,
		mail:        hubMailEnv(spec.Mail, in.HubMail),
		server:      serverEnvNames{hubEnvServerURL, hubEnvHTTPSOnly, hubEnvContextPath},
		externalURL: spec.ExternalURL,
		provider: providerEnvNames{
			hubEnvClientID, hubEnvIdentityBaseURL, hubEnvAudienceInternalAPI, hubEnvAudiencePublicAPI,
			hubEnvIssuerURI, hubEnvIssuerBackendURL, hubEnvJWKSetURI, hubEnvUsernameClaim,
		},
		pusher: pusherEnvNames{
			hubEnvPusherHost, hubEnvPusherPort, hubEnvPusherAppID, hubEnvPusherKey, hubEnvPusherSecret,
			hubEnvClientPusherHost, hubEnvClientPusherPort, hubEnvClientPusherPath, hubEnvClientPusherForceTLS,
		},
		target:   hubPusherTarget(in),
		clusters: hubRestapiClustersEnv(in),
	})
}

// hubRestapiClustersEnv renders the cluster list of the restapi process, and
// none for the pod that migrates the Web Modeler database. A change of the
// list rolls the pod, and a roll during the migration starts it over. Hub
// builds its environments from the clusters that the stored projects name,
// not from this list.
func hubRestapiClustersEnv(in Input) []corev1.EnvVar {
	if in.HubPhase == HubPhaseMigrate {
		return nil
	}

	return hubClustersEnv(in.Clusters)
}

// hubMailEnv renders the SMTP server. The user and the password are left out
// for a server that needs no credentials. Hub signs in to the server only
// when SMTP authentication is on, and its default turns it off together with
// STARTTLS, so the renderer sets it from the credentials.
func hubMailEnv(mail v1.WebModelerMailSpec, ref *v1.LocalCredentialsSecretRef) []corev1.EnvVar {
	env := []corev1.EnvVar{
		{Name: hubEnvMailHost, Value: mail.SMTPHost},
		{Name: hubEnvMailPort, Value: strconv.Itoa(int(mail.SMTPPort))},
		{Name: hubEnvMailStartTLS, Value: strconv.FormatBool(mail.TLS == nil || *mail.TLS)},
		{Name: hubEnvMailAuth, Value: strconv.FormatBool(ref != nil)},
		{Name: hubEnvMailFromAddress, Value: mail.FromAddress},
	}
	if mail.FromName != "" {
		env = append(env, corev1.EnvVar{Name: hubEnvMailFromName, Value: mail.FromName})
	}
	if ref != nil {
		env = append(
			env,
			corev1.EnvVar{Name: hubEnvMailUsername, ValueFrom: secretSource(ref.Name, ref.UsernameKey)},
			corev1.EnvVar{Name: hubEnvMailPassword, ValueFrom: secretSource(ref.Name, ref.PasswordKey)},
		)
	}

	return env
}

// hubPusherTarget is the WebSocket server of Hub.
func hubPusherTarget(in Input) pusherTarget {
	return pusherTarget{
		service:     HubWebsocketsName(in.Cluster),
		port:        HubWebsocketsServicePortHTTP,
		appID:       HubPusherAppID,
		secret:      HubPusherSecretName(in.Cluster),
		externalURL: in.hub().WebsocketsExternalURL,
	}
}

// hubWebsocketsContainerSpec renders the websockets container. It reads the
// same pairing credentials as the restapi container and nothing else.
func hubWebsocketsContainerSpec(in Input) corev1.Container {
	return corev1.Container{
		Name:  websocketsContainer,
		Image: images.Resolve(in.Platform, images.HubWebsockets, in.hub().Version),
		Env:   hubWebsocketsEnv(in),
		Ports: []corev1.ContainerPort{{
			Name:          portNameHTTP,
			ContainerPort: HubWebsocketsPortHTTP,
			Protocol:      corev1.ProtocolTCP,
		}},
		StartupProbe: probe(
			portNameHTTP, hubWebsocketsHealthPath, startupPeriodSeconds, startupFailureThreshold,
		),
		ReadinessProbe: probe(portNameHTTP, hubWebsocketsHealthPath, readinessPeriodSeconds, 0),
	}
}

// hubWebsocketsEnv renders the environment of the websockets container.
func hubWebsocketsEnv(in Input) []corev1.EnvVar {
	return websocketsEnv(hubPusherTarget(in))
}
