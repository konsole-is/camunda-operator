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
	"strconv"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/deployment"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/secret"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/service"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/externalurl"
	"github.com/konsole-is/camunda-operator/pkg/images"
	"github.com/konsole-is/camunda-operator/pkg/workloadmutations"
)

// The environment variables of the Hub restapi container. Each one is on the
// property reference of Hub, in the section its comment names. Hub also reads
// CAMUNDA_IDENTITY_TYPE, which identity.go declares. Hub reads no
// CAMUNDA_CONSOLE_* setting and refuses to start with one.
//
// Property reference of the restapi component:
// https://docs.camunda.io/docs/self-managed/components/hub/configuration/properties/
const (
	// The database connection. Hub needs a PostgreSQL database of its own.
	hubEnvDatasourceURL      = "SPRING_DATASOURCE_URL"
	hubEnvDatasourceUsername = "SPRING_DATASOURCE_USERNAME"
	hubEnvDatasourcePassword = "SPRING_DATASOURCE_PASSWORD"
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

// The environment variables of the Hub websockets container, from
// "Configuration of the websocket component" on the same page.
const (
	hubEnvAppID     = "PUSHER_APP_ID"
	hubEnvAppKey    = "PUSHER_APP_KEY"
	hubEnvAppSecret = "PUSHER_APP_SECRET"
	hubEnvAppPath   = "PUSHER_APP_PATH"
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
	// The containers of the two Deployments.
	hubRestapiContainer    = "restapi"
	hubWebsocketsContainer = "websockets"
)

// hubComponents renders Hub as one component under HubReady: the Secret that
// pairs the two processes, then the restapi and the websockets Deployment
// with their Services. Both processes have to answer for the product to work,
// so one condition covers them, and the Secret is generated for them alone,
// so it goes when they go.
//
// The component is built while spec.hub is unset too, gated off. A management
// cluster that drops Hub then has its workloads deleted instead of left
// running, and the gate keeps the Disabled condition out of Ready.
func hubComponents(in Input) (Built, error) {
	deployed := in.Cluster.Spec.Hub != nil
	gate := feature.NewBooleanGate(deployed)

	pusher, err := hubPusherSecret(in)
	if err != nil {
		return Built{}, err
	}

	restapi, err := hubDeploymentResource(
		in, ComponentHubRestapi, hubRestapiContainer, HubRestapiName(in.Cluster),
		hubRestapiContainerSpec(in), hubRestapiStrategy(),
	)
	if err != nil {
		return Built{}, err
	}

	websockets, err := hubDeploymentResource(
		in, ComponentHubWebsockets, hubWebsocketsContainer, HubWebsocketsName(in.Cluster),
		hubWebsocketsContainerSpec(in), nil,
	)
	if err != nil {
		return Built{}, err
	}

	restapiService, err := service.NewBuilder(hubRestapiService(in)).Build()
	if err != nil {
		return Built{}, fmt.Errorf("building the %s component: %w", ComponentHubRestapi, err)
	}

	websocketsService, err := service.NewBuilder(hubWebsocketsService(in)).Build()
	if err != nil {
		return Built{}, fmt.Errorf("building the %s component: %w", ComponentHubWebsockets, err)
	}

	comp, err := component.NewComponentBuilder().
		WithName(ComponentHub).
		WithConditionType(component.ConditionType(v1.ConditionHubReady)).
		WithFeatureGate(gate).
		WithResource(pusher, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithResource(restapi, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithResource(restapiService, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithResource(websockets, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithResource(websocketsService, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithGracePeriod(in.GracePeriod).
		Suspend(in.Suspended).
		Build()
	if err != nil {
		return Built{}, fmt.Errorf("building the %s component: %w", ComponentHub, err)
	}

	built := Built{Components: []*component.Component{comp}}
	if deployed {
		built.Ready = built.Components
	}

	return built, nil
}

// hubPusherSecret renders the generated credentials that both Hub processes
// authenticate the WebSocket connection with. A reused credential carries its
// apply precondition onto the Secret, so a delete of the Secret always
// rotates it. The controller must reconcile this component through
// credentials.NewApplyClient for that to hold.
func hubPusherSecret(in Input) (*secret.Resource, error) {
	pusher, err := secret.NewBuilder(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:        HubPusherSecretName(in.Cluster),
			Namespace:   in.Cluster.Namespace,
			Labels:      managedLabels(in, ComponentHub),
			Annotations: in.HubPusher.Key.PreconditionAnnotations(),
		},
		Type: corev1.SecretTypeOpaque,
		Data: map[string][]byte{
			PusherAppKeyKey:    []byte(in.HubPusher.Key.Value),
			PusherAppSecretKey: []byte(in.HubPusher.Secret.Value),
		},
	}).Build()
	if err != nil {
		return nil, fmt.Errorf("building the %s component: %w", ComponentHub, err)
	}

	return pusher, nil
}

// hubDeploymentResource builds one Hub Deployment with the override surfaces
// of its block layered on top. A nil strategy keeps the Kubernetes default.
func hubDeploymentResource(
	in Input,
	comp string,
	container string,
	name string,
	spec corev1.Container,
	strategy *appsv1.DeploymentStrategy,
) (*deployment.Resource, error) {
	object := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in, comp),
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: new(in.replicas(comp)),
			Selector: &metav1.LabelSelector{MatchLabels: discoveryLabels(in, comp)},
			Template: podTemplate(in, comp, spec),
		},
	}
	if strategy != nil {
		object.Spec.Strategy = *strategy
	}

	workload, err := deployment.NewBuilder(object).
		WithMutation(workloadmutations.Mutations(in.workload(comp), container)...).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building the %s component: %w", comp, err)
	}

	return workload, nil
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
		Name:  hubRestapiContainer,
		Image: images.Resolve(in.Platform, images.WebModelerRestapi, in.hub().Version),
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

// hubRestapiEnv renders the environment of the restapi container: its
// database, the SMTP server, where a browser reaches it, the identity
// provider, the WebSocket pairing, the license, and the attached clusters.
func hubRestapiEnv(in Input) []corev1.EnvVar {
	spec := in.hub()

	env := hubDatabaseEnv(in.Databases.Hub)
	env = append(env, hubMailEnv(spec.Mail, in.HubMail)...)
	env = append(env, hubServerEnv(spec)...)
	env = append(env, hubProviderEnv(in)...)
	env = append(env, hubPusherEnv(in)...)

	if ref := in.Platform.LicenseSecretRef; ref != nil {
		env = append(env, corev1.EnvVar{
			Name:      camundaconfig.EnvLicenseKey,
			ValueFrom: secretSource(ref.Name, ref.Key),
		})
	}

	return append(env, hubClustersEnv(in.Clusters)...)
}

// hubDatabaseEnv renders the connection to the Hub database. It is nil while
// the controller has resolved none, which is every management cluster that
// does not deploy Hub.
func hubDatabaseEnv(db *Database) []corev1.EnvVar {
	if db == nil {
		return nil
	}

	return []corev1.EnvVar{
		{
			Name:  hubEnvDatasourceURL,
			Value: fmt.Sprintf("jdbc:postgresql://%s:%d/%s", db.Host, db.Port, db.Name),
		},
		{
			Name:      hubEnvDatasourceUsername,
			ValueFrom: secretSource(db.Credentials.Name, db.Credentials.UsernameKey),
		},
		{
			Name:      hubEnvDatasourcePassword,
			ValueFrom: secretSource(db.Credentials.Name, db.Credentials.PasswordKey),
		},
	}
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

// hubServerEnv renders where a browser reaches Hub. A URL under a path needs
// the context path, and an http URL needs the redirect to https turned off,
// which is on by default.
func hubServerEnv(spec v1.HubSpec) []corev1.EnvVar {
	external := externalurl.Parse(spec.ExternalURL)

	env := []corev1.EnvVar{
		{Name: hubEnvServerURL, Value: spec.ExternalURL},
		{Name: hubEnvHTTPSOnly, Value: strconv.FormatBool(external.Scheme == schemeHTTPS)},
	}
	if path := externalurl.ContextPath(external); path != "" {
		env = append(env, corev1.EnvVar{Name: hubEnvContextPath, Value: path})
	}

	return env
}

// hubProviderEnv renders the identity provider and Management Identity. Hub
// uses the clients of Web Modeler.
func hubProviderEnv(in Input) []corev1.EnvVar {
	return providerEnv(in, providerEnvNames{
		clientID:         hubEnvClientID,
		identityBaseURL:  hubEnvIdentityBaseURL,
		audienceInternal: hubEnvAudienceInternalAPI,
		audiencePublic:   hubEnvAudiencePublicAPI,
		issuerURI:        hubEnvIssuerURI,
		issuerBackendURL: hubEnvIssuerBackendURL,
		jwkSetURI:        hubEnvJWKSetURI,
		usernameClaim:    hubEnvUsernameClaim,
	})
}

// hubPusherEnv renders both sides of the WebSocket pairing as the restapi
// process needs them: where the WebSocket server is inside the Kubernetes
// cluster, and where a browser reaches it.
func hubPusherEnv(in Input) []corev1.EnvVar {
	external := externalurl.Parse(in.hub().WebsocketsExternalURL)
	secretName := HubPusherSecretName(in.Cluster)

	return []corev1.EnvVar{
		{
			Name:  hubEnvPusherHost,
			Value: HubWebsocketsName(in.Cluster) + "." + in.Cluster.Namespace + ".svc",
		},
		{Name: hubEnvPusherPort, Value: strconv.Itoa(int(HubWebsocketsServicePortHTTP))},
		{Name: hubEnvPusherAppID, Value: HubPusherAppID},
		{Name: hubEnvPusherKey, ValueFrom: secretSource(secretName, PusherAppKeyKey)},
		{Name: hubEnvPusherSecret, ValueFrom: secretSource(secretName, PusherAppSecretKey)},
		{Name: hubEnvClientPusherHost, Value: external.Hostname()},
		{Name: hubEnvClientPusherPort, Value: webModelerClientPusherPort(external)},
		{Name: hubEnvClientPusherPath, Value: webModelerPusherPath(external)},
		{Name: hubEnvClientPusherForceTLS, Value: strconv.FormatBool(external.Scheme == schemeHTTPS)},
	}
}

// hubWebsocketsContainerSpec renders the websockets container. It reads the
// same pairing credentials as the restapi container and nothing else.
func hubWebsocketsContainerSpec(in Input) corev1.Container {
	return corev1.Container{
		Name:  hubWebsocketsContainer,
		Image: images.Resolve(in.Platform, images.WebModelerWebsockets, in.hub().Version),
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

// hubWebsocketsEnv renders the environment of the websockets container. The
// base path travels with the credentials, because the browser is told the
// same one through CAMUNDA_HUB_PUSHER_CLIENT_PATH.
func hubWebsocketsEnv(in Input) []corev1.EnvVar {
	external := externalurl.Parse(in.hub().WebsocketsExternalURL)
	secretName := HubPusherSecretName(in.Cluster)

	return []corev1.EnvVar{
		{Name: hubEnvAppID, Value: HubPusherAppID},
		{Name: hubEnvAppKey, ValueFrom: secretSource(secretName, PusherAppKeyKey)},
		{Name: hubEnvAppSecret, ValueFrom: secretSource(secretName, PusherAppSecretKey)},
		{Name: hubEnvAppPath, Value: webModelerPusherPath(external)},
	}
}

// hubRestapiService renders the Service of the restapi process. Both ports are
// exposed: the HTTP port serves the user interface and the API, the
// management port the health endpoints.
func hubRestapiService(in Input) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      HubRestapiName(in.Cluster),
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in, ComponentHubRestapi),
		},
		Spec: corev1.ServiceSpec{
			Selector: discoveryLabels(in, ComponentHubRestapi),
			Ports: []corev1.ServicePort{
				{
					Name:       portNameHTTP,
					Port:       HubRestapiServicePortHTTP,
					TargetPort: intstr.FromString(portNameHTTP),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       portNameManagement,
					Port:       HubRestapiServicePortManagement,
					TargetPort: intstr.FromString(portNameManagement),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		},
	}
}

// hubWebsocketsService renders the Service of the websockets process. The
// restapi container and the ingress of the browser both reach it here.
func hubWebsocketsService(in Input) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      HubWebsocketsName(in.Cluster),
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in, ComponentHubWebsockets),
		},
		Spec: corev1.ServiceSpec{
			Selector: discoveryLabels(in, ComponentHubWebsockets),
			Ports: []corev1.ServicePort{{
				Name:       portNameHTTP,
				Port:       HubWebsocketsServicePortHTTP,
				TargetPort: intstr.FromString(portNameHTTP),
				Protocol:   corev1.ProtocolTCP,
			}},
		},
	}
}
