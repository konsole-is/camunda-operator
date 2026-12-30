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
	"net/url"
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

	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/externalurl"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/workloadmutations"
)

// Web Modeler and Hub run the same shape: a restapi process and a websockets
// process, paired by a generated Secret, behind one condition. This file holds
// what the two renderers share. Each renderer passes the names under which
// its application reads a setting.

// The environment variables that Web Modeler and Hub read under one name.
const (
	// The database connection, which Spring reads for both.
	envDatasourceURL      = "SPRING_DATASOURCE_URL"
	envDatasourceUsername = "SPRING_DATASOURCE_USERNAME"
	envDatasourcePassword = "SPRING_DATASOURCE_PASSWORD"
	// The settings of the websockets process, under "Configuration of the
	// websocket component" on the configuration page of each application.
	envPusherAppID   = "PUSHER_APP_ID"
	envPusherAppKey  = "PUSHER_APP_KEY"
	envPusherAppPath = "PUSHER_APP_PATH"
	// envPusherAppSecret has no _APP_ in the restapi name, so the two sides
	// of the pair spell it differently.
	envPusherAppSecret = "PUSHER_APP_SECRET"
)

// defaultPusherPath is the WebSocket base path when the external URL names
// none.
const defaultPusherPath = "/"

// The scheme and the default ports that an external URL is read against. The
// CRD accepts http and https only.
const (
	schemeHTTPS = "https"
	portHTTPS   = 443
	portHTTP    = 80
)

// The containers of the two Deployments.
const (
	restapiContainer    = "restapi"
	websocketsContainer = "websockets"
)

// modelingApp is one of the two applications in the shape of this file, with
// its rendered parts.
type modelingApp struct {
	// component is the ocf component, and condition its condition type.
	component, condition string
	// deployed is whether the spec runs the application.
	deployed bool
	// held removes both Deployments while the application is deployed. The
	// pairing Secret and the Services stay, and the component stays in Ready.
	held bool
	// pusher is the Secret that pairs the processes.
	pusher *secret.Resource
	// restapi and websockets are the processes, each with its Service.
	restapi, websockets               process
	restapiService, websocketsService *corev1.Service
}

// process is one Deployment of an application in the shape of this file.
type process struct {
	// comp is the workload, name the Deployment, and container its container.
	comp, name string
	container  corev1.Container
	// strategy is the rollout of the Deployment. Nil keeps the Kubernetes
	// default.
	strategy *appsv1.DeploymentStrategy
	// podLabels go on the pods next to the discovery labels, which the
	// Deployment selects on.
	podLabels map[string]string
	// mutations run after the overrides of the workload block, so they win
	// over them.
	mutations []deployment.Mutation
}

// providerEnvNames are the names under which an application reads each
// setting of the identity provider.
type providerEnvNames struct {
	clientID, identityBaseURL, audienceInternal, audiencePublic string
	issuerURI, issuerBackendURL, jwkSetURI, usernameClaim       string
}

// serverEnvNames are the names under which an application reads where a
// browser reaches it.
type serverEnvNames struct {
	url, httpsOnly, contextPath string
}

// pusherEnvNames are the names under which a restapi process reads the
// WebSocket server, as it reaches it and as a browser reaches it.
type pusherEnvNames struct {
	host, port, appID, key, secret                     string
	clientHost, clientPort, clientPath, clientForceTLS string
}

// restapiApp is what the restapi process of one application reads, each
// part under the names of that application.
type restapiApp struct {
	// database is the resolved database, nil while the spec does not run the
	// application.
	database *Database
	// mail is the rendered SMTP server.
	mail []corev1.EnvVar
	// server names where a browser reaches the application at externalURL.
	server      serverEnvNames
	externalURL string
	// provider names the settings of the identity provider.
	provider providerEnvNames
	// pusher names the WebSocket pairing with target.
	pusher pusherEnvNames
	target pusherTarget
	// clusters is the rendered cluster list.
	clusters []corev1.EnvVar
}

// pusherTarget is the WebSocket server that a restapi process pairs with.
type pusherTarget struct {
	// service is the Service of the websockets process, in the namespace of
	// the plane, and port its HTTP port.
	service string
	port    int32
	// appID identifies the application at the server, and secret names the
	// generated Secret with the key and the secret.
	appID, secret string
	// externalURL is the websockets URL that a browser reaches.
	externalURL string
}

// modelingComponents renders one application as one component: the Secret
// that pairs the two processes, the two Services, and the websockets and the
// restapi Deployment. Both processes have to answer for the
// product to work, so one condition covers them, and the Secret is generated
// for them alone, so it goes when they go.
//
// The component is built while the spec does not run the application too,
// gated off. A management cluster that drops it then has its workloads
// deleted instead of left running, and the gate keeps the Disabled condition
// out of Ready.
func modelingComponents(in Input, app modelingApp) (Built, error) {
	gate := feature.NewBooleanGate(app.deployed)

	restapiService, err := service.NewBuilder(app.restapiService).Build()
	if err != nil {
		return Built{}, fmt.Errorf("building the %s component: %w", app.component, err)
	}

	websocketsService, err := service.NewBuilder(app.websocketsService).Build()
	if err != nil {
		return Built{}, fmt.Errorf("building the %s component: %w", app.component, err)
	}

	restapi, err := processDeployment(in, app.restapi)
	if err != nil {
		return Built{}, err
	}

	websockets, err := processDeployment(in, app.websockets)
	if err != nil {
		return Built{}, err
	}

	runs := app.deployed && !app.held
	workloads := feature.NewBooleanGate(runs)

	restapiBudget, err := workloadBudget(
		in, app.restapi.comp, app.restapi.name, processPodLabels(in, app.restapi), runs,
	)
	if err != nil {
		return Built{}, err
	}

	websocketsBudget, err := workloadBudget(
		in, app.websockets.comp, app.websockets.name, processPodLabels(in, app.websockets), runs,
	)
	if err != nil {
		return Built{}, err
	}

	// The restapi Deployment, which writes the database, goes after
	// everything else that the application needs. The budgets follow, so that
	// a budget that the API server refuses never holds back a Deployment.
	// The status relies on this order: it counts the Deployments as applied
	// when only the apply of a budget failed.
	comp, err := component.NewComponentBuilder().
		WithName(app.component).
		WithConditionType(component.ConditionType(app.condition)).
		WithFeatureGate(gate).
		WithResource(app.pusher, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithResource(restapiService, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithResource(websocketsService, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithResource(websockets, component.GatedBy(workloads), component.DeleteOnlyIfOwned()).
		WithResource(restapi, component.GatedBy(workloads), component.DeleteOnlyIfOwned()).
		WithResource(websocketsBudget.Resource, websocketsBudget.Options...).
		WithResource(restapiBudget.Resource, restapiBudget.Options...).
		WithGracePeriod(in.GracePeriod).
		Suspend(in.Suspended).
		Build()
	if err != nil {
		return Built{}, fmt.Errorf("building the %s component: %w", app.component, err)
	}

	built := Built{Components: []*component.Component{comp}}
	if app.deployed {
		built.Ready = built.Components
	}
	built.addBudgetYield(websocketsBudget)
	built.addBudgetYield(restapiBudget)

	return built, nil
}

// pusherSecret renders the Secret called name with the credentials that the
// two processes authenticate the WebSocket connection with, labelled for the
// component comp. An ocf Secret models no suspension, so it stays as it is
// while the workloads are scaled to zero.
//
// A reused credential carries its apply precondition onto the Secret, so a
// delete of the Secret always rotates it. The controller must reconcile the
// component through credentials.NewApplyClient for that to hold.
func pusherSecret(in Input, name, comp string, creds PusherCredentials) (*secret.Resource, error) {
	pusher, err := secret.NewBuilder(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Namespace:   in.Cluster.Namespace,
			Labels:      managedLabels(in, comp),
			Annotations: creds.Key.PreconditionAnnotations(),
		},
		Type: corev1.SecretTypeOpaque,
		Data: map[string][]byte{
			PusherAppKeyKey:    []byte(creds.Key.Value),
			PusherAppSecretKey: []byte(creds.Secret.Value),
		},
	}).Build()
	if err != nil {
		return nil, fmt.Errorf("building the %s component: %w", comp, err)
	}

	return pusher, nil
}

// processDeployment builds the Deployment of one process, with the override
// surfaces of its block layered on top.
func processDeployment(in Input, proc process) (*deployment.Resource, error) {
	template := podTemplate(in, proc.comp, proc.container)
	template.Labels = processPodLabels(in, proc)

	object := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      proc.name,
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in, proc.comp),
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: new(in.replicas(proc.comp)),
			Selector: &metav1.LabelSelector{MatchLabels: discoveryLabels(in, proc.comp)},
			Template: template,
		},
	}
	if proc.strategy != nil {
		object.Spec.Strategy = *proc.strategy
	}

	workload, err := deployment.NewBuilder(object).
		WithMutation(workloadmutations.Mutations(in.workload(proc.comp), proc.container.Name)...).
		WithMutation(proc.mutations...).
		Build()
	if err != nil {
		return nil, fmt.Errorf("building the %s component: %w", proc.comp, err)
	}

	return workload, nil
}

// processPodLabels returns the labels that the operator sets on the pods of
// proc.
func processPodLabels(in Input, proc process) map[string]string {
	return labels.Merge(proc.podLabels, podLabels(in, proc.comp))
}

// restapiEnv renders the environment of the restapi container of app: its
// database, the SMTP server, where a browser reaches it, the identity
// provider, the WebSocket pairing, the license, and the attached clusters.
func restapiEnv(in Input, app restapiApp) []corev1.EnvVar {
	env := datasourceEnv(app.database)
	env = append(env, app.mail...)
	env = append(env, serverEnv(app.server, app.externalURL)...)
	env = append(env, providerEnv(in, app.provider)...)
	env = append(env, pusherEnv(in, app.pusher, app.target)...)

	if ref := in.Platform.LicenseSecretRef; ref != nil {
		env = append(env, corev1.EnvVar{
			Name:      camundaconfig.EnvLicenseKey,
			ValueFrom: secretSource(ref.Name, ref.Key),
		})
	}

	return append(env, app.clusters...)
}

// datasourceEnv renders the connection to the database of an application. It
// is nil while the controller has resolved none, which is every management
// cluster that does not run the application.
func datasourceEnv(db *Database) []corev1.EnvVar {
	if db == nil {
		return nil
	}

	return []corev1.EnvVar{
		{
			Name:  envDatasourceURL,
			Value: fmt.Sprintf("%s%s:%d/%s", datasourceScheme, db.Host, db.Port, db.Name),
		},
		{
			Name:      envDatasourceUsername,
			ValueFrom: secretSource(db.Credentials.Name, db.Credentials.UsernameKey),
		},
		{
			Name:      envDatasourcePassword,
			ValueFrom: secretSource(db.Credentials.Name, db.Credentials.PasswordKey),
		},
	}
}

// serverEnv renders where a browser reaches an application at externalURL. A
// URL under a path needs the context path, and an http URL needs the redirect
// to https turned off, which is on by default.
func serverEnv(names serverEnvNames, externalURL string) []corev1.EnvVar {
	external := externalurl.Parse(externalURL)

	env := []corev1.EnvVar{
		{Name: names.url, Value: externalURL},
		{Name: names.httpsOnly, Value: strconv.FormatBool(external.Scheme == schemeHTTPS)},
	}
	if path := externalurl.ContextPath(external); path != "" {
		env = append(env, corev1.EnvVar{Name: names.contextPath, Value: path})
	}

	return env
}

// providerEnv renders the identity provider and Management Identity under the
// given names.
func providerEnv(in Input, names providerEnvNames) []corev1.EnvVar {
	provider := in.Provider

	env := []corev1.EnvVar{
		{Name: names.clientID, Value: provider.Clients.WebModeler.ID},
		{Name: names.identityBaseURL, Value: identityInternalURL(in.Cluster)},
		{Name: identityEnvType, Value: provider.Type},
		{Name: names.audienceInternal, Value: provider.Clients.WebModelerAPI.Audience},
		{Name: names.audiencePublic, Value: provider.Clients.WebModelerPublicAPIAudience},
		{Name: names.issuerURI, Value: provider.IssuerURL},
		{Name: names.issuerBackendURL, Value: provider.IssuerBackendURL},
	}
	if provider.JwksURL != "" {
		env = append(env, corev1.EnvVar{Name: names.jwkSetURI, Value: provider.JwksURL})
	}
	if provider.UsernameClaim != "" {
		env = append(env, corev1.EnvVar{Name: names.usernameClaim, Value: provider.UsernameClaim})
	}

	return env
}

// pusherEnv renders both sides of the WebSocket pairing as a restapi process
// reads them under names: where the WebSocket server is inside the Kubernetes
// cluster, and where a browser reaches it.
func pusherEnv(in Input, names pusherEnvNames, target pusherTarget) []corev1.EnvVar {
	external := externalurl.Parse(target.externalURL)

	return []corev1.EnvVar{
		{Name: names.host, Value: fmt.Sprintf("%s.%s.svc", target.service, in.Cluster.Namespace)},
		{Name: names.port, Value: strconv.Itoa(int(target.port))},
		{Name: names.appID, Value: target.appID},
		{Name: names.key, ValueFrom: secretSource(target.secret, PusherAppKeyKey)},
		{Name: names.secret, ValueFrom: secretSource(target.secret, PusherAppSecretKey)},
		{Name: names.clientHost, Value: external.Hostname()},
		{Name: names.clientPort, Value: clientPusherPort(external)},
		{Name: names.clientPath, Value: pusherPath(external)},
		{Name: names.clientForceTLS, Value: strconv.FormatBool(external.Scheme == schemeHTTPS)},
	}
}

// clientPusherPort returns the port a browser connects to: the one the
// WebSocket URL names, or the default of its scheme.
func clientPusherPort(external *url.URL) string {
	if port := external.Port(); port != "" {
		return port
	}
	if external.Scheme == schemeHTTPS {
		return strconv.Itoa(portHTTPS)
	}

	return strconv.Itoa(portHTTP)
}

// pusherPath returns the base path of the WebSocket endpoint, which both
// sides of the pairing must agree on. A URL that names no path uses the root.
func pusherPath(external *url.URL) string {
	if path := externalurl.ContextPath(external); path != "" {
		return path
	}

	return defaultPusherPath
}

// websocketsEnv renders the environment of a websockets process: the same
// pairing as its restapi process and nothing else. The base path travels with
// the credentials, because the browser is told the same one.
func websocketsEnv(target pusherTarget) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: envPusherAppID, Value: target.appID},
		{Name: envPusherAppKey, ValueFrom: secretSource(target.secret, PusherAppKeyKey)},
		{Name: envPusherAppSecret, ValueFrom: secretSource(target.secret, PusherAppSecretKey)},
		{Name: envPusherAppPath, Value: pusherPath(externalurl.Parse(target.externalURL))},
	}
}

// restapiService renders the Service called name of a restapi process, the
// workload comp. Both ports are exposed: the HTTP port serves the user
// interface and the API, the management port the health endpoints.
func restapiService(in Input, name, comp string, httpPort, managementPort int32) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in, comp),
		},
		Spec: corev1.ServiceSpec{
			Selector: discoveryLabels(in, comp),
			Ports: []corev1.ServicePort{
				{
					Name:       portNameHTTP,
					Port:       httpPort,
					TargetPort: intstr.FromString(portNameHTTP),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       portNameManagement,
					Port:       managementPort,
					TargetPort: intstr.FromString(portNameManagement),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		},
	}
}

// websocketsService renders the Service called name of a websockets process,
// the workload comp. The restapi container and the ingress of the browser
// both reach it here.
func websocketsService(in Input, name, comp string, port int32) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in, comp),
		},
		Spec: corev1.ServiceSpec{
			Selector: discoveryLabels(in, comp),
			Ports: []corev1.ServicePort{{
				Name:       portNameHTTP,
				Port:       port,
				TargetPort: intstr.FromString(portNameHTTP),
				Protocol:   corev1.ProtocolTCP,
			}},
		},
	}
}
