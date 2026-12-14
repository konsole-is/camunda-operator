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

package eck

import (
	"time"

	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/deployment"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/service"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/credentials"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/servicemonitor"
)

const (
	// DefaultExporterImage is the elasticsearch_exporter release that the
	// operator deploys unless monitoring.exporter.image of the settings
	// overrides it.
	DefaultExporterImage = "quay.io/prometheuscommunity/elasticsearch-exporter:v1.9.0"
	// ConfigHashAnnotation is the annotation of the exporter pod template that
	// carries a digest of the credentials that the exporter reads. A change to
	// it rolls the exporter. It is the same annotation key that the
	// CamundaCluster workloads carry.
	ConfigHashAnnotation = "camunda.io/config-hash"

	// exporterContainerName is the exporter container.
	exporterContainerName = "exporter"
	// metricsPortName and metricsPort are the port that elasticsearch_exporter
	// serves /metrics on.
	metricsPortName = "metrics"
	metricsPort     = 9114
	// exporterUID is the UID that the exporter runs as: nobody, the user of
	// the exporter image.
	exporterUID int64 = 65534
	// caMountPath is where the exporter reads the CA that ECK publishes.
	caMountPath = "/etc/elasticsearch/ca"
	// exporterUsernameEnv and exporterPasswordEnv are the environment
	// variables that elasticsearch_exporter reads its basic auth from.
	exporterUsernameEnv = "ES_USERNAME"
	exporterPasswordEnv = "ES_PASSWORD"
)

// MetricsComponent builds the metrics component of server: the
// elasticsearch_exporter Deployment, the Service that exposes its metrics
// port, and the ServiceMonitor that scrapes that Service. Elasticsearch serves
// no Prometheus endpoint itself, so the exporter is what Prometheus scrapes.
// The component follows MonitoringEnabled: disabled, it deletes its resources
// and reports Disabled. password is the password of the user Secret that
// CredentialsComponent publishes, and the exporter pod template carries a
// digest of it under ConfigHashAnnotation. serviceMonitorSupported reports
// whether the cluster serves the ServiceMonitor kind. When it is false, the ServiceMonitor is
// omitted and the exporter still runs. gracePeriod is the time that the
// exporter has to become ready before MetricsReady reports Degraded or Down.
// Zero keeps the progress reason.
//
// The clusterTaken message is the ClusterTakenMessage while the ECK resource of
// server belongs to somebody else, and empty otherwise. While it is set, the
// component is disabled as if monitoring were off, because the exporter reads
// the cluster of the other owner.
func MetricsComponent(
	server *v1.SearchServer,
	values Resolved,
	password credentials.Password,
	serviceMonitorSupported bool,
	clusterTaken string,
	gracePeriod time.Duration,
) (*component.Component, error) {
	exporter, err := deployment.NewBuilder(exporterDeployment(server, values, password)).Build()
	if err != nil {
		return nil, err
	}

	metrics, err := service.NewBuilder(metricsService(server)).Build()
	if err != nil {
		return nil, err
	}

	monitor, err := servicemonitor.NewBuilder(serviceMonitor(server, values)).Build()
	if err != nil {
		return nil, err
	}

	// The ServiceMonitor is included only where the cluster serves the kind
	// and never deleted by inclusion alone: when the CRD goes away, the API
	// server removes every instance, and a delete against a missing kind
	// fails.
	return component.NewComponentBuilder().
		WithName("metrics").
		WithConditionType(v1.ConditionMetricsReady).
		WithFeatureGate(feature.NewBooleanGate(MonitoringEnabled(values) && clusterTaken == "")).
		WithResource(exporter, component.DeleteOnlyIfOwned()).
		WithResource(metrics, component.DeleteOnlyIfOwned()).
		IncludeWhen(serviceMonitorSupported, func() component.Resource { return monitor }, component.DeleteOnlyIfOwned()).
		WithGracePeriod(gracePeriod).
		Suspend(values.Suspend).
		Build()
}

// exporterDeployment renders the elasticsearch_exporter Deployment. It talks
// to the ECK HTTPS service with the Camunda user from the file-realm Secret,
// checks TLS against the CA that ECK publishes, and serves metrics in plain
// HTTP on the metrics port.
func exporterDeployment(server *v1.SearchServer, values Resolved, password credentials.Password) *appsv1.Deployment {
	image := DefaultExporterImage
	var resources corev1.ResourceRequirements
	if values.Monitoring != nil && values.Monitoring.Exporter != nil {
		if values.Monitoring.Exporter.Image != "" {
			image = values.Monitoring.Exporter.Image
		}
		if values.Monitoring.Exporter.Resources != nil {
			resources = *values.Monitoring.Exporter.Resources
		}
	}

	secretEnv := func(name, key string) corev1.EnvVar {
		return corev1.EnvVar{
			Name: name,
			ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: UserSecretName(server)},
				Key:                  key,
			}},
		}
	}

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      exporterName(server),
			Namespace: server.Namespace,
			Labels:    exporterLabels(server),
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: new(int32(1)),
			Selector: &metav1.LabelSelector{MatchLabels: exporterSelector(server)},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: exporterLabels(server),
					// The exporter takes the password into its environment at
					// the start of its pod.
					Annotations: map[string]string{
						ConfigHashAnnotation: secretref.DataDigest(userSecret(server, password), UsernameKey, PasswordKey),
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  exporterContainerName,
						Image: image,
						Args: []string{
							"--es.uri=" + HTTPEndpoint(server),
							"--es.ca=" + caMountPath + "/" + CACertKey,
							"--es.timeout=30s",
						},
						Env: []corev1.EnvVar{
							secretEnv(exporterUsernameEnv, UsernameKey),
							secretEnv(exporterPasswordEnv, PasswordKey),
						},
						Ports: []corev1.ContainerPort{{
							Name:          metricsPortName,
							ContainerPort: metricsPort,
							Protocol:      corev1.ProtocolTCP,
						}},
						Resources: resources,
						VolumeMounts: []corev1.VolumeMount{{
							Name:      "ca",
							MountPath: caMountPath,
							ReadOnly:  true,
						}},
						SecurityContext: &corev1.SecurityContext{
							AllowPrivilegeEscalation: new(false),
							ReadOnlyRootFilesystem:   new(true),
							RunAsNonRoot:             new(true),
							// The exporter image declares its user by name
							// (nobody). The kubelet refuses runAsNonRoot for a
							// non-numeric image user, so the UID is explicit.
							RunAsUser:    new(exporterUID),
							Capabilities: &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
						},
					}},
					Volumes: []corev1.Volume{{
						Name: "ca",
						VolumeSource: corev1.VolumeSource{Secret: &corev1.SecretVolumeSource{
							SecretName: CACertSecretName(server),
							Items:      []corev1.KeyToPath{{Key: CACertKey, Path: CACertKey}},
						}},
					}},
				},
			},
		},
	}
}

// metricsService renders the Service that exposes the exporter metrics port.
func metricsService(server *v1.SearchServer) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      metricsServiceName(server),
			Namespace: server.Namespace,
			Labels:    exporterLabels(server),
		},
		Spec: corev1.ServiceSpec{
			Selector: exporterSelector(server),
			Ports: []corev1.ServicePort{{
				Name:       metricsPortName,
				Port:       metricsPort,
				TargetPort: intstr.FromString(metricsPortName),
				Protocol:   corev1.ProtocolTCP,
			}},
		},
	}
}

// serviceMonitor renders the ServiceMonitor that scrapes the metrics Service.
// The exporter serves plain HTTP inside the cluster, so the endpoint needs no
// auth and no TLS.
func serviceMonitor(server *v1.SearchServer, values Resolved) *monitoringv1.ServiceMonitor {
	var userLabels, annotations map[string]string
	if values.Monitoring != nil && values.Monitoring.ServiceMonitor != nil {
		userLabels = values.Monitoring.ServiceMonitor.Labels
		annotations = values.Monitoring.ServiceMonitor.Annotations
	}

	return &monitoringv1.ServiceMonitor{
		ObjectMeta: metav1.ObjectMeta{
			Name:        metricsServiceName(server),
			Namespace:   server.Namespace,
			Labels:      labels.Merge(userLabels, exporterLabels(server)),
			Annotations: annotations,
		},
		Spec: monitoringv1.ServiceMonitorSpec{
			Selector:  metav1.LabelSelector{MatchLabels: exporterSelector(server)},
			Endpoints: []monitoringv1.Endpoint{{Port: metricsPortName}},
		},
	}
}

// MonitoringEnabled reports whether the settings ask for Prometheus
// scraping: monitoring.serviceMonitor.enabled is true.
func MonitoringEnabled(values Resolved) bool {
	return values.Monitoring != nil &&
		values.Monitoring.ServiceMonitor != nil &&
		values.Monitoring.ServiceMonitor.Enabled
}
