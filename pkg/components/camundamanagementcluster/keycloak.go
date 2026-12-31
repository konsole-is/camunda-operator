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

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
	"github.com/konsole-is/camunda-operator/pkg/images"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/scheduling"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/keycloak"
)

// A Keycloak server option that the rendered Keycloak sets, and the value of
// another one. Camunda documents both, together with the whole custom
// resource, in the guide to the operator-based infrastructure:
// https://docs.camunda.io/docs/self-managed/deployment/helm/configure/operator-based-infrastructure/
const (
	// keycloakOptionRelativePath serves Keycloak under /auth. The Camunda
	// build of Keycloak is built for that path, and the issuer URLs of the
	// realm carry it. It has no field of its own on the custom resource, so
	// it goes into the additional options.
	keycloakOptionRelativePath = "http-relative-path"
	// keycloakProxyHeadersValue makes Keycloak read the scheme and the host
	// of a request from the X-Forwarded headers, so the URLs it builds match
	// the address that the browser used to reach the ingress. Camunda
	// documents it as the proxy-headers server option; the custom resource
	// carries spec.proxy.headers for it, and the Keycloak Operator warns on
	// the resource when the option is set through the additional options
	// instead.
	keycloakProxyHeadersValue = "xforwarded"
)

// The label that tells a server pod of the Keycloak Operator from the pod of a
// realm import, which carries every other label of the server.
const (
	keycloakAppLabel = "app"
	keycloakApp      = "keycloak"
)

// keycloakDBVendor is the database that the operator runs Keycloak on, and
// keycloakDBSchema is the schema it opens there. Keycloak needs a PostgreSQL
// database of its own. The reference deployment of Camunda names the schema
// instead of leaving it to the search path of the database user
// (the keycloak-instance manifests of
// https://github.com/camunda/camunda-deployment-references, under
// generic/kubernetes/operator-based/keycloak).
const (
	keycloakDBVendor = "postgres"
	keycloakDBSchema = "public"
)

// keycloakJDBCPrefix builds the JDBC URL of the Keycloak database. The
// Camunda build of Keycloak bundles the AWS JDBC wrapper, and the reference
// deployment of Camunda passes the whole URL rather than the host, the port,
// and the database name, because the optimized image is built for the wrapper
// driver
// (the keycloak-instance manifests of
// https://github.com/camunda/camunda-deployment-references, under
// generic/kubernetes/operator-based/keycloak).
const keycloakJDBCPrefix = "jdbc:aws-wrapper:postgresql://"

// keycloakComponents renders the Keycloak that the operator runs through the
// Keycloak Operator. The component is built in every mode and gated on the
// keycloak mode, so a move to externalKeycloak or to oidc deletes the custom
// resource.
//
// The Keycloak Operator owns everything below the custom resource: the
// StatefulSet, the Service, and the Secret with the first administrator. This
// operator only writes the resource and reads its Ready condition.
func keycloakComponents(in Input) (Built, error) {
	if !in.KeycloakCRDServed {
		// The one builder that renders nothing rather than a gated-off
		// component: there is no Keycloak to delete on a Kubernetes cluster
		// that serves no such kind, and the delete itself would fail.
		return Built{}, nil
	}

	resource, err := keycloak.NewBuilder(keycloakCR(in)).Build()
	if err != nil {
		return Built{}, fmt.Errorf("building the %s component: %w", ComponentKeycloak, err)
	}

	managed := in.Provider.Mode == ModeKeycloak
	gate := feature.NewBooleanGate(managed)
	comp, err := component.NewComponentBuilder().
		WithName(ComponentKeycloak).
		WithConditionType(component.ConditionType(v1.ConditionKeycloakReady)).
		WithFeatureGate(gate).
		WithResource(resource, component.GatedBy(gate), component.DeleteOnlyIfOwned()).
		WithGracePeriod(in.GracePeriod).
		Suspend(in.Suspended).
		Build()
	if err != nil {
		return Built{}, fmt.Errorf("building the %s component: %w", ComponentKeycloak, err)
	}

	built := Built{Components: []*component.Component{comp}}
	if managed {
		built.Ready = built.Components
	}
	built.budgetWorkloads = []disruptionbudget.Workload{
		budgetWorkload(in, ComponentKeycloak, KeycloakName(in.Cluster), keycloakPodLabels(in), managed),
	}

	return built, nil
}

// keycloakPodLabels returns the labels of the running Keycloak pods: the ones
// of the pod template, and the ones that the Keycloak Operator adds. Those
// come from KeycloakDeploymentDependentResource and Utils.allInstanceLabels of
// Keycloak Operator 26.7.2.
func keycloakPodLabels(in Input) map[string]string {
	return labels.Merge(podLabels(in, ComponentKeycloak), map[string]string{
		keycloakAppLabel:              keycloakApp,
		labels.ManagedByKey:           "keycloak-operator",
		"app.kubernetes.io/instance":  KeycloakName(in.Cluster),
		"app.kubernetes.io/component": "server",
	})
}

// keycloakCR renders the Keycloak custom resource. The Ingress of the
// Keycloak Operator stays off: the route to Keycloak is the one that
// spec.identityProvider.keycloak.externalUrl names, and it is yours to run.
//
// Another mode carries no keycloak block. The component is then gated off, so
// it deletes the resource and never applies what this function returns.
func keycloakCR(in Input) *keycloak.Keycloak {
	meta := metav1.ObjectMeta{
		Name:        KeycloakName(in.Cluster),
		Namespace:   in.Cluster.Namespace,
		Annotations: in.versionAnnotations(ComponentKeycloak),
		Labels:      managedLabels(in, ComponentKeycloak),
	}

	if in.Provider.Mode != ModeKeycloak {
		return &keycloak.Keycloak{ObjectMeta: meta}
	}

	spec := in.Cluster.Spec.IdentityProvider.Keycloak
	_, accountAnnotations := podAccountMetadata(in.Cluster, ComponentKeycloak)

	cr := &keycloak.Keycloak{
		ObjectMeta: meta,
		Spec: keycloak.KeycloakSpec{
			Env:       in.Release.KeycloakEnv,
			Instances: new(in.replicas(ComponentKeycloak)),
			Image:     in.image(images.Keycloak, spec.Version),
			DB:        keycloakDB(in),
			HTTP: &keycloak.KeycloakHTTPSpec{
				HTTPEnabled: new(true),
				HTTPPort:    new(KeycloakServicePort),
			},
			Hostname: &keycloak.KeycloakHostnameSpec{
				Hostname: spec.ExternalURL,
				Strict:   new(true),
			},
			Ingress: &keycloak.KeycloakIngressSpec{Enabled: new(false)},
			Proxy:   &keycloak.KeycloakProxySpec{Headers: keycloakProxyHeadersValue},
			AdditionalOptions: []keycloak.KeycloakValueOrSecret{
				{Name: keycloakOptionRelativePath, Value: new(keycloakBasePath)},
			},
			Unsupported: &keycloak.KeycloakUnsupportedSpec{
				PodTemplate: &corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels:      podLabels(in, ComponentKeycloak),
						Annotations: accountAnnotations,
					},
					Spec: corev1.PodSpec{ServiceAccountName: PodServiceAccountName(in.Cluster, ComponentKeycloak)},
				},
			},
			Resources: spec.Resources.DeepCopy(),
		},
	}
	if spec.Scheduling != nil {
		constraints := scheduling.ForPods(spec.Scheduling, keycloakSelector(in))
		// The Keycloak Operator drops its own rule for a pod with an affinity
		// before 26.4. Later releases use topology spread constraints.
		if !atLeast(spec.Version, "26.4.0") {
			constraints = scheduling.ForOperatorPods(spec.Scheduling, keycloakSelector(in))
		}
		cr.Spec.Scheduling = &keycloak.KeycloakSchedulingSpec{
			Affinity:                  constraints.Affinity,
			Tolerations:               constraints.Tolerations,
			TopologySpreadConstraints: constraints.TopologySpreadConstraints,
		}
	}

	return cr
}

// keycloakSelector returns the labels that select the pods of the Keycloak. The
// pods of a KeycloakRealmImport carry the discovery labels too, so those are
// not enough.
func keycloakSelector(in Input) map[string]string {
	return labels.Merge(discoveryLabels(in, ComponentKeycloak), map[string]string{keycloakAppLabel: keycloakApp})
}

// keycloakDB renders the database connection of Keycloak, from the resolved
// DatabaseConfig of spec.identityProvider.keycloak.
func keycloakDB(in Input) *keycloak.KeycloakDBSpec {
	db := in.Databases.Keycloak
	if db == nil {
		return nil
	}

	return &keycloak.KeycloakDBSpec{
		Vendor: keycloakDBVendor,
		URL:    fmt.Sprintf("%s%s:%d/%s", keycloakJDBCPrefix, db.Host, db.Port, db.Name),
		Schema: keycloakDBSchema,
		UsernameSecret: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: db.Credentials.Name},
			Key:                  db.Credentials.UsernameKey,
		},
		PasswordSecret: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: db.Credentials.Name},
			Key:                  db.Credentials.PasswordKey,
		},
	}
}
