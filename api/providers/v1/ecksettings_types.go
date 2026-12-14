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

package v1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	camundav1 "github.com/konsole-is/camunda-operator/api/v1"
)

// ECKSettingsSpec defines the settings that the ECK controller applies to
// each search server of a class that points to them.
type ECKSettingsSpec struct {
	// StorageClassName is the StorageClass of the data volumes. A server that
	// names a StorageClass of its own uses that one. When both are unset, the
	// volumes use the default StorageClass of the Kubernetes cluster. The
	// StorageClass of a server cannot change after its ECK Elasticsearch
	// resource exists. A server whose ECK resource exists keeps its
	// StorageClass and records a StorageClassChangeIgnored event. A server
	// without an ECK resource takes the new StorageClass, also a suspended
	// server when it resumes. Volumes that a suspension or whenDeleted Retain
	// kept keep their StorageClass.
	// +optional
	StorageClassName *string `json:"storageClassName,omitempty"`
	// Scheduling holds the scheduling constraints of the Elasticsearch pods.
	// +optional
	Scheduling *camundav1.SchedulingSpec `json:"scheduling,omitempty"`
	// PodLabels are extra labels applied to the Elasticsearch pods.
	// +optional
	PodLabels map[string]string `json:"podLabels,omitempty"`
	// PodAnnotations are extra annotations applied to the Elasticsearch pods.
	// The key camunda.io/service-account-hash belongs to the operator, and a
	// value for it does not reach the pods.
	// +optional
	PodAnnotations map[string]string `json:"podAnnotations,omitempty"`
	// Monitoring configures the Prometheus scraping integration.
	// +optional
	Monitoring *MonitoringSpec `json:"monitoring,omitempty"`
	// ExtraEnv are extra environment variables for every Elasticsearch node.
	// Each ConfigMap and Secret that a variable reads must exist in the
	// namespace of every server of each class that points to these settings.
	// A reference with optional set to true can be missing.
	// +optional
	ExtraEnv []corev1.EnvVar `json:"extraEnv,omitempty"`
	// ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) for
	// every Elasticsearch node. Each source without optional set to true must
	// exist in the namespace of every server of each class that points to
	// these settings.
	// +optional
	ExtraEnvFrom []corev1.EnvFromSource `json:"extraEnvFrom,omitempty"`
	// SecureSettings are Secrets that ECK loads into the keystore of every
	// node. Each Secret must exist in the namespace of every server of each
	// class that points to these settings. The operator adds the credentials
	// of the backupStorage of a server to the keystore itself. Use this field
	// for all other keystore entries.
	// +optional
	SecureSettings []SecureSettingsSource `json:"secureSettings,omitempty"`
	// PersistentVolumeClaimRetentionPolicy says what happens to the data
	// volumes when a SearchServer is deleted. Suspension always keeps them.
	// +optional
	PersistentVolumeClaimRetentionPolicy *camundav1.PersistentVolumeClaimRetentionPolicy `json:"persistentVolumeClaimRetentionPolicy,omitempty"`
}

// SecureSettingEntry projects one key of a Secret to a named entry of the
// Elasticsearch keystore.
type SecureSettingEntry struct {
	// Key in the Secret.
	// +kubebuilder:validation:MinLength=1
	Key string `json:"key"`
	// Path is the keystore entry that the key becomes, for example
	// s3.client.default.access_key.
	// +kubebuilder:validation:MinLength=1
	Path string `json:"path"`
}

// SecureSettingsSource references a Secret that ECK loads into the keystore
// of every Elasticsearch node. Elasticsearch reads credentials only from the
// keystore, never from the settings of a snapshot repository.
type SecureSettingsSource struct {
	// SecretName is the Secret, in the namespace of the SearchServer that
	// loads it.
	// +kubebuilder:validation:MinLength=1
	SecretName string `json:"secretName"`
	// Entries maps single keys to keystore entries. An empty list loads
	// every key of the Secret under its own name.
	// +optional
	Entries []SecureSettingEntry `json:"entries,omitempty"`
}

// ExporterSpec tunes the elasticsearch_exporter Deployment that
// ServiceMonitorSpec.Enabled deploys.
type ExporterSpec struct {
	// Image overrides the exporter image. Defaults to the pinned
	// quay.io/prometheuscommunity/elasticsearch-exporter release of the
	// operator.
	// +optional
	Image string `json:"image,omitempty"`
	// Resources are the CPU and memory of the exporter container.
	// +optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty"`
}

// MonitoringSpec groups the Prometheus scraping integration of the servers
// of the settings.
type MonitoringSpec struct {
	// ServiceMonitor configures the exporter and the Prometheus
	// ServiceMonitor.
	// +optional
	ServiceMonitor *camundav1.ServiceMonitorSpec `json:"serviceMonitor,omitempty"`
	// Exporter tunes the exporter Deployment.
	// +optional
	Exporter *ExporterSpec `json:"exporter,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// ECKSettings is a cluster-scoped kind that holds the settings of the ECK
// controller. A SearchServerClass points to it with parametersRef. It has no
// status. A change reaches each server of each class that points to it at the
// next reconcile of the server. A server is not Ready while its namespace
// lacks a Secret, a ConfigMap, or a key that the settings need. A reference
// with optional set to true is not needed. The operator creates the settings
// default at its start when they do not exist.
type ECKSettings struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the settings of ECKSettings
	// +required
	Spec ECKSettingsSpec `json:"spec"`
}

// +kubebuilder:object:root=true

// ECKSettingsList contains a list of ECKSettings
type ECKSettingsList struct {
	metav1.TypeMeta `              json:",inline"`
	metav1.ListMeta `              json:"metadata,omitzero"`
	Items           []ECKSettings `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ECKSettings{}, &ECKSettingsList{})
}
