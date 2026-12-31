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
)

// ServiceAccountSpec configures the ServiceAccount of the pods of a resource.
type ServiceAccountSpec struct {
	// Name is the name of the ServiceAccount. When empty, the operator
	// derives the name from the name of the resource, as the doc of each kind
	// states. The cloud provider uses this name. A workload identity that
	// needs no annotation, such as EKS Pod Identity, binds the principal
	// system:serviceaccount:<namespace>:<name>.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=253
	// +optional
	Name string `json:"name,omitempty"`
	// Create makes the operator create and own the ServiceAccount. Defaults
	// to true. False names a ServiceAccount that already exists. The operator
	// then does not create, annotate, or own it. If it does not exist, Ready
	// reports InvalidReference. Ready does not report it for connectors that
	// are not enabled. It also does not report it for a component of a
	// CamundaManagementCluster that does not run.
	// While create is false, the operator never takes ownership of the
	// ServiceAccount, because it deletes an owned one with the resource. A
	// switch to false removes the owner reference from the account that the
	// operator created. The account then stays when the resource is deleted.
	// With create true, the operator owns and annotates the account of that
	// name, also one that it did not create. An account that another
	// resource controls is not taken over, and the apply fails.
	// +optional
	Create *bool `json:"create,omitempty"`
	// Annotations to set on the ServiceAccount that the operator creates.
	// Usually these are workload-identity annotations (IRSA, GCP Workload
	// Identity, and more) that give the pods access to cloud resources, such
	// as the snapshot bucket for backups. Except on connectors.serviceAccount
	// of a CamundaCluster, the operator also adds the identity annotation of
	// each referenced bucket that names an identity. An annotation set here
	// wins over it. With create false, the operator sets no annotation. Add them
	// to the existing ServiceAccount yourself.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// Creates reports whether the operator renders and owns the ServiceAccount.
// An absent spec and an unset create both mean true.
func (in *ServiceAccountSpec) Creates() bool {
	return in == nil || in.Create == nil || *in.Create
}

// PodDisruptionBudgetSpec configures the PodDisruptionBudget of one workload. It
// limits how many pods of the workload evictions, such as those of a node
// drain, can stop at the same time. The operator creates the budget only while
// the workload has two or more replicas.
//
// Kubernetes refuses to evict a pod that two budgets match. So the operator
// deletes its budget when another PodDisruptionBudget in the namespace selects
// the pods of the workload or has its name. It never changes the other budget.
type PodDisruptionBudgetSpec struct {
	// Enabled creates the PodDisruptionBudget. Defaults to true.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
	// MaxUnavailable is how many pods of the workload can be unavailable
	// during an eviction. Defaults to 1. Zeebe brokers need a majority of the
	// copies of each partition. With a replicationFactor of 3, at most 1
	// broker can be unavailable. With 5, at most 2 can.
	// +kubebuilder:validation:Minimum=1
	// +optional
	MaxUnavailable *int32 `json:"maxUnavailable,omitempty"`
}

// IsEnabled reports whether the spec asks for a PodDisruptionBudget. An absent
// spec and an unset enabled both mean true.
func (in *PodDisruptionBudgetSpec) IsEnabled() bool {
	return in == nil || in.Enabled == nil || *in.Enabled
}

// SchedulingSpec holds the scheduling constraints of the pods of a resource.
// When a resource sets its own block, it replaces the complete scheduling
// block of its preset. The two blocks never merge field by field.
type SchedulingSpec struct {
	// NodeAffinity rules for the pods.
	// +optional
	NodeAffinity *corev1.NodeAffinity `json:"nodeAffinity,omitempty"`
	// PodAffinity rules for the pods.
	// +optional
	PodAffinity *corev1.PodAffinity `json:"podAffinity,omitempty"`
	// PodAntiAffinity rules for the pods. When this field is absent, the pods
	// of a Camunda process prefer separate nodes: the operator adds one
	// preferred rule with the topology key kubernetes.io/hostname. An empty
	// value ({}) turns that rule off, and a value with rules replaces it.
	// Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
	// field has the same effect on them. A rule without a labelSelector
	// selects the pods of the same workload. The pod of a dump Job gets no
	// default rule and no default labelSelector.
	// +optional
	PodAntiAffinity *corev1.PodAntiAffinity `json:"podAntiAffinity,omitempty"`
	// TopologySpreadConstraints spread the pods over zones, nodes, or another
	// topology. A constraint without a labelSelector counts the pods of the
	// same workload. The pod of a dump Job gets no default labelSelector.
	// +listType=map
	// +listMapKey=topologyKey
	// +listMapKey=whenUnsatisfiable
	// +optional
	TopologySpreadConstraints []corev1.TopologySpreadConstraint `json:"topologySpreadConstraints,omitempty"`
	// Tolerations for the pods.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
}

// ServiceMonitorSpec configures the Prometheus ServiceMonitors of a resource
// that runs workloads. The kind of the resource sets what Prometheus scrapes.
// Elasticsearch serves no Prometheus endpoint, so a SearchServer of the class
// eck deploys the prometheus-community elasticsearch_exporter and scrapes it. A
// CamundaCluster scrapes /actuator/prometheus of every process. The operator
// creates the ServiceMonitor only when the Kubernetes cluster serves the kind.
type ServiceMonitorSpec struct {
	// Enabled creates the ServiceMonitors (and, for a SearchServer of the
	// class eck, the exporter) when true. Defaults to false.
	// +optional
	Enabled bool `json:"enabled,omitempty"`
	// Labels are extra labels applied to the ServiceMonitor.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// Annotations are extra annotations applied to the ServiceMonitor.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// PodMonitorSpec configures the Prometheus PodMonitor of a resource whose
// pods serve their own metrics endpoint. A DatabaseServer scrapes the
// metrics port of every CloudNativePG instance. The PodMonitor is created
// only when the Kubernetes cluster serves the kind.
type PodMonitorSpec struct {
	// Enabled creates the PodMonitor when true. Defaults to false.
	// +optional
	Enabled bool `json:"enabled,omitempty"`
	// Labels are extra labels applied to the PodMonitor.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// Annotations are extra annotations applied to the PodMonitor.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// Interval is how often Prometheus scrapes the pods, as a Prometheus
	// duration such as 30s. Empty leaves the interval to the Prometheus
	// configuration.
	// +kubebuilder:validation:Pattern=`^(0|(([0-9]+)y)?(([0-9]+)w)?(([0-9]+)d)?(([0-9]+)h)?(([0-9]+)m)?(([0-9]+)s)?(([0-9]+)ms)?)$`
	// +optional
	Interval string `json:"interval,omitempty"`
}

// PersistentVolumeClaimRetentionPolicyType is what happens to the data
// volumes of a resource (a SearchServer of the class eck, the brokers of a
// CamundaCluster) when the resource is deleted.
// +kubebuilder:validation:Enum=Retain;Delete
type PersistentVolumeClaimRetentionPolicyType string

const (
	// RetainPersistentVolumeClaimRetentionPolicyType keeps the data volumes.
	// You remove the data manually. For a SearchServer of the class eck, the
	// ECK resource has the volume claim delete policy DeleteOnScaledownOnly.
	// For a CamundaCluster, the broker StatefulSet has whenDeleted Retain.
	RetainPersistentVolumeClaimRetentionPolicyType PersistentVolumeClaimRetentionPolicyType = "Retain"
	// DeletePersistentVolumeClaimRetentionPolicyType deletes the data volumes
	// with the resource. For a SearchServer of the class eck, the ECK
	// resource has the volume claim delete policy
	// DeleteOnScaledownAndClusterDeletion, the ECK default. For a
	// CamundaCluster, the broker StatefulSet has whenDeleted Delete.
	DeletePersistentVolumeClaimRetentionPolicyType PersistentVolumeClaimRetentionPolicyType = "Delete"
)

// PersistentVolumeClaimRetentionPolicy is like the StatefulSet field of the
// same name, with only whenDeleted. There is no whenScaled choice. ECK
// deletes the volume of each Elasticsearch node that it removes in a scale
// down. The operator always keeps the volume of a broker that it removes in
// a scale down.
type PersistentVolumeClaimRetentionPolicy struct {
	// WhenDeleted is what happens to the data volumes when the resource is
	// deleted. Defaults to Delete. Delete removes them with the resource.
	// Retain keeps them, and a later resource with the same name attaches
	// them again.
	// +kubebuilder:default=Delete
	// +optional
	WhenDeleted PersistentVolumeClaimRetentionPolicyType `json:"whenDeleted,omitempty"`
}
