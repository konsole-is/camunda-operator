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
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The per-process conditions of a CamundaCluster. Every process reports one.
// The condition of an embedded gateway, an embedded web application, or
// disabled connectors reads True with reason Disabled and stays out of Ready.
// The condition of the host process covers an embedded web application.
const (
	// ConditionZeebeReady reports whether every broker replica is ready.
	ConditionZeebeReady = "ZeebeReady"
	// ConditionGatewayReady reports whether every gateway replica is ready.
	// It reads Disabled when the gateway is embedded.
	ConditionGatewayReady = "GatewayReady"
	// ConditionOperateReady reports whether every standalone Operate replica
	// is ready. It reads Disabled when Operate is embedded.
	ConditionOperateReady = "OperateReady"
	// ConditionTasklistReady reports whether every standalone Tasklist replica
	// is ready. It reads Disabled when Tasklist is embedded.
	ConditionTasklistReady = "TasklistReady"
	// ConditionAdminReady reports whether every standalone Admin replica is
	// ready. It reads Disabled when Admin is embedded.
	ConditionAdminReady = "AdminReady"
	// ConditionConnectorsReady reports whether every connectors replica is
	// ready. It reads Disabled when connectors are not enabled.
	ConditionConnectorsReady = "ConnectorsReady"
	// ConditionAdminSecretReady reports whether the admin credentials Secret
	// of a basic-auth cluster is applied. It takes part in Ready under basic
	// authentication and reads Disabled under OIDC.
	ConditionAdminSecretReady = "AdminSecretReady"
)

// ReasonInvalidCredentials on AdminSecretReady means that the orchestration
// cluster does not accept the password that the admin Secret publishes. The
// operator sees this when it updates the admin user to rotate its password
// or to set its email. The usual cause is an admin password that changed
// outside the operator. The operator retries. To recover, set the password
// from the admin Secret on the admin user in the Admin web application.
const ReasonInvalidCredentials = "InvalidCredentials"

// ReasonRejected on AdminSecretReady means that the orchestration cluster
// accepted the credentials but refused an update of the admin user. The
// operator sends this update to rotate the password or to set the email. The
// message holds the response, which gives the reason. The operator retries.
// A change of the password does not recover it.
const ReasonRejected = "Rejected"

// ReasonVersionDowngradeRefused on Ready means that the effective version
// of the cluster is below the version that its brokers run, and no
// annotation permits the downgrade. Camunda does not
// support a downgrade of a running cluster. The operator applies nothing
// while this reason stays. The message names the two versions and the
// remedies. The annotation camunda.io/allow-version-downgrade, with the
// target version as its value, permits one such downgrade.
const ReasonVersionDowngradeRefused = "VersionDowngradeRefused"

// ReasonVersionSkipRefused on Ready means that the effective version of the
// cluster is more than one minor above the version that its brokers run, in
// the same major. Camunda upgrades one minor at a time and blocks the start
// after a skipped minor. The operator applies nothing while this reason
// stays. The message names the two versions and the minor to move to first.
// No annotation permits the move.
const ReasonVersionSkipRefused = "VersionSkipRefused"

// ComponentMode says where a process of the unified binary runs.
// +kubebuilder:validation:Enum=Standalone;Embedded
type ComponentMode string

const (
	// ComponentModeStandalone runs the process as its own Deployment of the
	// unified binary.
	ComponentModeStandalone ComponentMode = "Standalone"
	// ComponentModeEmbedded runs the process inside the nearest standalone
	// host up the chain: the gateway when it is standalone, otherwise zeebe.
	ComponentModeEmbedded ComponentMode = "Embedded"
)

// The names of the entries of status.endpoints of a CamundaCluster.
const (
	// EndpointDefault routes every path that no other entry names, for
	// example the login and the OIDC callback.
	EndpointDefault = "default"
	// EndpointREST routes the orchestration cluster REST API under /v2.
	EndpointREST = "rest"
	// EndpointOperate routes Operate under /operate.
	EndpointOperate = "operate"
	// EndpointTasklist routes Tasklist under /tasklist.
	EndpointTasklist = "tasklist"
	// EndpointAdmin routes Admin under /admin.
	EndpointAdmin = "admin"
	// EndpointGRPC routes the gRPC API of the gateway.
	EndpointGRPC = "grpc"
	// EndpointConnectors routes the inbound webhooks of connectors under
	// /inbound. It is present only while spec.connectors.enabled is true.
	EndpointConnectors = "connectors"
)

// WorkloadSpec holds the settings of one process: the size, the environment,
// the pod metadata, and the scheduling. Every component block of a
// CamundaCluster uses it, and so does each workload of a CamundaOptimize.
type WorkloadSpec struct {
	// Replicas is the number of pods of this process. Defaults to 1. On a
	// CamundaCluster it has no effect on an embedded web application.
	// +kubebuilder:validation:Minimum=0
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`
	// Resources are the CPU and memory of the container of this process.
	// +optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty"`
	// ExtraEnv are extra environment variables of the container of this
	// process. On a CamundaCluster, an entry here wins over a top-level entry
	// with the same name. The entries of an embedded web application apply to
	// its host process.
	//
	// The list merges by name under server-side apply. Each field manager owns
	// only the entries that it applies, so an extension controller can add its
	// own entry next to yours. One applied manifest cannot hold two entries
	// with the same name.
	//
	// Two field managers that apply the same name do not conflict, because the
	// merge is per field inside the entry. One manager can own value and the
	// other valueFrom. A container rejects an entry that has both, so the API
	// server refuses to store such an entry.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:XValidation:rule="self.all(e, !(has(e.value) && has(e.valueFrom)))",message="an extraEnv entry sets value or valueFrom, never both"
	// +optional
	ExtraEnv []corev1.EnvVar `json:"extraEnv,omitempty"`
	// ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
	// container of this process.
	// +optional
	ExtraEnvFrom []corev1.EnvFromSource `json:"extraEnvFrom,omitempty"`
	// PodLabels are extra labels of the pods of this process.
	// +optional
	PodLabels map[string]string `json:"podLabels,omitempty"`
	// PodAnnotations are extra annotations of the pods of this process. In a
	// CamundaCluster, the keys camunda.io/config-hash and
	// camunda.io/service-account-hash belong to the operator, and a value for
	// them does not reach the pods.
	// +optional
	PodAnnotations map[string]string `json:"podAnnotations,omitempty"`
	// Scheduling holds the scheduling constraints of the pods of this process.
	// When set, it replaces all other scheduling blocks for this process, with
	// no merge. On a CamundaCluster, these are the top-level block and the
	// block of a preset.
	// +optional
	Scheduling *SchedulingSpec `json:"scheduling,omitempty"`
	// PodDisruptionBudget limits how many pods of this process the drain of a
	// node can stop at the same time. By default, a process with two or more
	// replicas loses at most one pod at a time. It has no effect on an
	// embedded web application, and none on the importer of a CamundaOptimize,
	// which runs one pod.
	// +optional
	PodDisruptionBudget *PodDisruptionBudgetSpec `json:"podDisruptionBudget,omitempty"`
}

// ZeebeSpec configures the brokers. Zeebe is always a standalone StatefulSet
// with persistent volumes.
type ZeebeSpec struct {
	WorkloadSpec `json:",inline"`
	// Partitions is the number of partitions. Defaults to 1. Once set, it can
	// neither be decreased nor removed.
	// +kubebuilder:validation:Minimum=1
	// +optional
	Partitions *int32 `json:"partitions,omitempty"`
	// ReplicationFactor is the number of brokers that hold a copy of each
	// partition. Defaults to 1. It must not exceed replicas.
	// +kubebuilder:validation:Minimum=1
	// +optional
	ReplicationFactor *int32 `json:"replicationFactor,omitempty"`
	// StorageClassName is the StorageClass of the broker volumes. Defaults to
	// the default StorageClass of the Kubernetes cluster. The class cannot
	// change after the broker StatefulSet exists. The API server refuses a
	// change of a value that the CamundaCluster sets itself. A preset can
	// change the class, and a cluster that got its class from a preset can
	// set another one. A cluster whose broker StatefulSet exists, also a
	// suspended one, then keeps its class and records a
	// StorageClassChangeIgnored event. A cluster without a broker StatefulSet
	// takes the new class. Volumes that whenDeleted Retain kept from a
	// deleted cluster of the same name keep their class.
	// +optional
	StorageClassName *string `json:"storageClassName,omitempty"`
	// StorageSize is the size of the data volume of each broker. Defaults to
	// 10Gi. It can only grow. The API server refuses a change of this field
	// in a CamundaCluster to a smaller value. A smaller value is accepted when
	// the field was not set before, or when a preset lowers the size. A
	// cluster whose volumes are already larger then keeps that size and
	// records a StorageShrinkIgnored event.
	// When the size grows, the operator expands the existing claims in place.
	// The storage class must support volume expansion.
	// +optional
	StorageSize *resource.Quantity `json:"storageSize,omitempty"`
	// PersistentVolumeClaimRetentionPolicy says what happens to the broker
	// volumes when the CamundaCluster is deleted. A scale-down and a
	// suspension always keep them.
	// +optional
	PersistentVolumeClaimRetentionPolicy *PersistentVolumeClaimRetentionPolicy `json:"persistentVolumeClaimRetentionPolicy,omitempty"`
}

// GatewaySpec configures the gateway.
type GatewaySpec struct {
	// Mode selects a Deployment of the unified binary (Standalone) or the
	// embedded gateway of the brokers (Embedded). Defaults to Standalone.
	// The workload fields have an effect only in Standalone mode. The
	// exception is extraEnv and extraEnvFrom: in Embedded mode, they apply to
	// the brokers.
	// +optional
	Mode         ComponentMode `json:"mode,omitempty"`
	WorkloadSpec `              json:",inline"`
}

// WebAppSpec configures one of the web applications Operate, Tasklist, and
// Admin.
type WebAppSpec struct {
	// Mode selects a Deployment of the unified binary that serves only this
	// application (Standalone) or the nearest standalone host up the chain
	// (Embedded). Defaults to Embedded. The workload fields have an effect
	// only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
	// Embedded mode, they apply to the host process.
	// +optional
	Mode         ComponentMode `json:"mode,omitempty"`
	WorkloadSpec `              json:",inline"`
}

// ConnectorsSpec configures the connectors runtime. It is a separate
// application, never part of the unified binary, and always its own
// Deployment.
type ConnectorsSpec struct {
	// Enabled runs the connectors runtime when true. Defaults to false.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
	// Version is the version of the connectors bundle image, as a full
	// semantic version. Use the same minor as the cluster, such as 8.9.x for
	// a cluster on 8.9. The patch does not follow the cluster patch. Required
	// when connectors are enabled, unless the resolved release provides it.
	// Forbidden in a preset.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// ServiceAccount configures the ServiceAccount of the connectors pods.
	// When unset, they run under the default ServiceAccount of the namespace.
	// When set, they run under <name>-connectors, or under name. Only
	// the annotations of this block go on the account, never the identities
	// of the buckets. When they carry azure.workload.identity/client-id, the
	// connectors pods get the label azure.workload.identity/use: "true". The
	// connectors never run under the cluster ServiceAccount: name must differ
	// from it, and a spec.serviceAccount.name of default needs this block, or
	// Ready reports InvalidReference. The name default needs create false. A
	// preset can set this block, except name.
	// +kubebuilder:validation:XValidation:rule="!has(self.name) || self.name != 'default' || (has(self.create) && !self.create)",message="connectors.serviceAccount.name default requires create: false"
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`
	WorkloadSpec   `                    json:",inline"`
}

// ClusterAuthSpec holds the credentials of one cluster and the identities
// that get its admin role. Under OIDC it carries the client credentials,
// which override the defaults of the platform config and of the preset, and
// the identities of the administrators. A block that sets clientId replaces
// the whole client: the audience and the client secret then come from this
// block only. A block without clientId overrides the audience and the client
// secret one by one. Under basic authentication it carries the basic block,
// which configures the admin credential that the operator owns.
// +kubebuilder:validation:XValidation:rule="!has(self.clientId) || size(self.clientId) == 0 || has(self.clientSecretRef)",message="clientSecretRef is required when clientId is set"
type ClusterAuthSpec struct {
	// ClientID is the OIDC client ID of this cluster. A client ID replaces
	// the whole client: the audience and the client secret then come from
	// this block only. Requires clientSecretRef.
	// +optional
	ClientID string `json:"clientId,omitempty"`
	// Audience is the audience that access tokens must carry. Defaults to
	// the client ID that the cluster uses.
	// +optional
	Audience string `json:"audience,omitempty"`
	// ClientSecretRef names the Secret that holds the OIDC client secret of
	// this cluster. Required when clientId is set.
	// +optional
	ClientSecretRef *LocalSecretKeyRef `json:"clientSecretRef,omitempty"`
	// Admin holds the identities that get the admin role of this cluster. It
	// applies under OIDC only. Basic authentication seeds its own
	// administrator and ignores this block.
	// +optional
	Admin *ClusterAdminSpec `json:"admin,omitempty"`
	// Basic configures the admin credential that the operator owns. It
	// applies under basic authentication only. OIDC ignores this block, like
	// basic authentication ignores admin.
	// +optional
	Basic *BasicAuthSpec `json:"basic,omitempty"`
}

// BasicAuthSpec configures the admin credential of a basic-auth cluster.
type BasicAuthSpec struct {
	// AdminEmail is the email address of the admin user that the operator
	// seeds. The orchestration cluster stores it on that user, and the Admin
	// web application shows it. Set the address of the person or the team
	// that owns the cluster.
	//
	// When empty, the operator uses admin@example.com. RFC 2606 reserves this
	// domain for documentation, so the default is not the address of a real
	// person.
	//
	// The operator applies a changed value to the running cluster. The
	// cluster validates the address and refuses a domain without a dot. When
	// the cluster refuses an address, AdminSecretReady shows its answer.
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^$|^[^@[:space:]]+@[^@[:space:]]+\.[^@[:space:]]+$`
	// +optional
	AdminEmail string `json:"adminEmail,omitempty"`
	// PasswordRotation requests one rotation of the admin password. Set it
	// to a value that differs from the applied one, for example a date. The
	// operator generates a new password and sets it on the admin user of the
	// running cluster. Then it publishes the password in the admin Secret.
	// The connectors Deployment restarts with the new password. An empty
	// value never rotates. A suspended cluster rotates after it resumes.
	//
	// status.adminPassword.rotation shows the applied value. A preset can set
	// this field. Then every cluster that references the preset rotates, and
	// each of these clusters reports its own status.
	// +kubebuilder:validation:MaxLength=253
	// +optional
	PasswordRotation string `json:"passwordRotation,omitempty"`
}

// ClusterAdminSpec holds the identities that get the admin role of one
// cluster under OIDC. The identity provider authenticates a caller, and
// nothing else authorizes one, so an OIDC cluster without this block has no
// administrator. Basic authentication seeds its own administrator and ignores
// the block.
type ClusterAdminSpec struct {
	// Users are the values of the username claim that get the admin role.
	// +kubebuilder:validation:items:MinLength=1
	// +optional
	Users []string `json:"users,omitempty"`
	// Clients are the values of the client id claim that get the admin role.
	// A client entry matches only when the platform config sets
	// auth.oidc.clientIdClaim.
	// +kubebuilder:validation:items:MinLength=1
	// +optional
	Clients []string `json:"clients,omitempty"`
	// MappingRules give the admin role to every token that holds a claim with
	// a given value.
	// +optional
	MappingRules []AdminMappingRule `json:"mappingRules,omitempty"`
}

// AdminPasswordStatus is the state of the admin credential of a basic-auth
// cluster.
type AdminPasswordStatus struct {
	// Rotation is the last admin password rotation that the operator
	// applied. It is the value of spec.auth.basic.passwordRotation, after the
	// preset merge, that produced the password in the admin Secret. A
	// rotation is in progress while that value is not empty and differs from
	// this one. A cleared value does not stop a rotation that has started.
	// That rotation completes, and this field then records the value that
	// started it. A cluster that gets the value from its preset shows none in
	// its own spec.
	// +optional
	Rotation string `json:"rotation,omitempty"`
}

// AdminMappingRule gives the admin role to every token in which the claim
// ClaimName holds the value ClaimValue.
type AdminMappingRule struct {
	// ID names the rule inside the cluster. The Admin web application lists it
	// under Mapping Rules.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=256
	ID string `json:"id"`
	// ClaimName is the name of a claim, or a JSONPath expression that points
	// at a claim.
	// +kubebuilder:validation:MinLength=1
	ClaimName string `json:"claimName"`
	// ClaimValue is the value that the claim must hold for the rule to match.
	// +kubebuilder:validation:MinLength=1
	ClaimValue string `json:"claimValue"`
}

// ClusterMonitoringSpec groups the monitoring integrations of a
// CamundaCluster.
type ClusterMonitoringSpec struct {
	// ServiceMonitor configures the Prometheus ServiceMonitors. When enabled,
	// the operator creates one ServiceMonitor for each process, with the name
	// of the workload. It scrapes /actuator/prometheus on the management port
	// 9600 of a unified process, and on the HTTP port 8080 of connectors.
	// +optional
	ServiceMonitor *ServiceMonitorSpec `json:"serviceMonitor,omitempty"`
}

// ClusterStorage names the storage contract of a cluster. Set exactly one
// of database and search.
// +kubebuilder:validation:XValidation:rule="has(self.database) != has(self.search)",message="spec.storage must name exactly one of database and search"
type ClusterStorage struct {
	// Database names a DatabaseConfig in the namespace of the cluster. The
	// cluster stores its secondary data in that relational database.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=253
	// +optional
	Database string `json:"database,omitempty"`
	// Search names a SearchConfig in the namespace of the cluster. The
	// cluster stores its secondary data in that search engine.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=253
	// +optional
	Search string `json:"search,omitempty"`
}

// CamundaClusterSpec defines the desired state of CamundaCluster.
//
// A CamundaClusterPreset uses the same type as its baseline. For this
// reason, the schema marks storage and platformConfigRef as optional, and
// the CamundaCluster requires them. A preset refuses the fields that belong
// to one cluster only.
type CamundaClusterSpec struct {
	// PlatformConfigRef names the cluster-scoped CamundaPlatformConfig that
	// provides auth, license, and image repositories. Required on a
	// CamundaCluster, forbidden in a preset.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=253
	// +optional
	PlatformConfigRef string `json:"platformConfigRef,omitempty"`
	// PresetRef names a cluster-scoped CamundaClusterPreset used as the
	// configuration baseline. The preset doc lists the merge rules.
	// +optional
	PresetRef string `json:"presetRef,omitempty"`
	// ReleaseRef names a cluster-scoped CamundaRelease that provides the
	// versions, the pinned images, and the environment of a version. It
	// merges over the preset and under this spec. Forbidden in a preset.
	// +optional
	ReleaseRef string `json:"releaseRef,omitempty"`
	// Version is the Camunda version to deploy, as a full semantic version.
	// Required unless the resolved release provides it. Forbidden in a
	// preset. The operator refuses a version whose minor it does not support,
	// with Ready reason UnsupportedVersion, also when the version comes from
	// the release. The operator also refuses a version below the
	// version that the brokers run, with Ready reason VersionDowngradeRefused.
	// The annotation camunda.io/allow-version-downgrade on the CamundaCluster,
	// set to that version, permits it.
	// The operator also refuses a version more than one minor above the
	// version that the brokers run, in the same major, with Ready reason
	// VersionSkipRefused. No annotation permits that move.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// ExternalURL is the external base URL of the cluster. The operator uses
	// it for OIDC redirect URLs and web application links. It creates no
	// Ingress.
	// +optional
	ExternalURL string `json:"externalUrl,omitempty"`
	// ServiceAccount configures the ServiceAccount of every workload except
	// the connectors, which connectors.serviceAccount configures. The
	// workloads get access to the buckets of backupStorageRef and
	// documentStorageRef through this identity. When the operator creates
	// the account, it adds the identity annotation of each bucket that names
	// one. When the annotations carry azure.workload.identity/client-id, the
	// pods of these workloads, the backup Jobs included, get the label
	// azure.workload.identity/use: "true". When name is unset, the account
	// is <name>-camunda. The pods need no account while neither the cluster
	// nor its preset sets this block and no referenced bucket uses workload
	// identity. The operator then deletes the account only when the cluster
	// owns it, because the operator created it or took it over. An account
	// of that name that you created stays.
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`
	// Secrets configures the store that the cluster resolves process secrets
	// from: Kubernetes Secrets, AWS Secrets Manager, or GCP Secret Manager.
	// Every workload except the connectors reads the store. The AWS and GCP
	// stores authenticate through the workload identity of serviceAccount.
	// Needs Camunda 8.10 or later: on an older version, Ready is False with
	// reason UnsupportedVersion. Forbidden in a preset.
	// +optional
	Secrets *SecretsSpec `json:"secrets,omitempty"`
	// Auth holds the credentials of this cluster and the identities that get
	// its admin role. Under OIDC, it holds the client credentials and the
	// administrators. Under basic authentication, it holds the admin
	// credential that the operator owns.
	// +optional
	Auth *ClusterAuthSpec `json:"auth,omitempty"`
	// Zeebe configures the brokers.
	// +optional
	Zeebe *ZeebeSpec `json:"zeebe,omitempty"`
	// Gateway configures the gateway.
	// +optional
	Gateway *GatewaySpec `json:"gateway,omitempty"`
	// Operate configures the Operate web application.
	// +optional
	Operate *WebAppSpec `json:"operate,omitempty"`
	// Tasklist configures the Tasklist web application.
	// +optional
	Tasklist *WebAppSpec `json:"tasklist,omitempty"`
	// Admin configures the Admin web application (Orchestration Cluster
	// Identity before Camunda 8.9). Its Spring profile is admin.
	// +optional
	Admin *WebAppSpec `json:"admin,omitempty"`
	// Connectors configures the connectors runtime.
	// +optional
	Connectors *ConnectorsSpec `json:"connectors,omitempty"`
	// ExtraEnv are extra environment variables of every workload. A
	// per-component entry wins over an entry here with the same name.
	//
	// The list merges by name under server-side apply. Each field manager owns
	// only the entries that it applies, so an extension controller can add its
	// own entry next to yours. One applied manifest cannot hold two entries
	// with the same name.
	//
	// A CamundaManagementCluster that runs Console and serves this cluster
	// owns the four CAMUNDA_CONSOLE_PING_ entries. It replaces what you set
	// under these names. If your entry under one of these names has
	// valueFrom, the management cluster removes it. One entry cannot hold a
	// value and a reference together.
	//
	// Two field managers that apply the same name do not conflict, because the
	// merge is per field inside the entry. One manager can own value and the
	// other valueFrom. A container rejects an entry that has both, so the API
	// server refuses to store such an entry.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:XValidation:rule="self.all(e, !(has(e.value) && has(e.valueFrom)))",message="an extraEnv entry sets value or valueFrom, never both"
	// +optional
	ExtraEnv []corev1.EnvVar `json:"extraEnv,omitempty"`
	// ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of
	// every workload.
	// +optional
	ExtraEnvFrom []corev1.EnvFromSource `json:"extraEnvFrom,omitempty"`
	// PodLabels are extra labels of every workload pod.
	// +optional
	PodLabels map[string]string `json:"podLabels,omitempty"`
	// PodAnnotations are extra annotations of every workload pod. The keys
	// camunda.io/config-hash and camunda.io/service-account-hash belong to the
	// operator. A value for them here, or in the podAnnotations of a process,
	// does not reach the pods.
	// +optional
	PodAnnotations map[string]string `json:"podAnnotations,omitempty"`
	// Scheduling holds the scheduling constraints of every workload that does
	// not set its own. When set, it replaces the scheduling block of a preset,
	// with no merge.
	// +optional
	Scheduling *SchedulingSpec `json:"scheduling,omitempty"`
	// Storage names the storage contract of this cluster: a DatabaseConfig
	// or a SearchConfig, in the namespace of this cluster. Required on a
	// CamundaCluster, forbidden in a preset. One backend serves one
	// CamundaCluster. Two contracts that name one address are one backend. If
	// another cluster already holds the backend, the operator suspends this
	// cluster with Ready reason StorageAlreadyAttached. The suspension stays
	// until the other cluster moves to another backend or is deleted.
	// +optional
	Storage *ClusterStorage `json:"storage,omitempty"`
	// IndexReplicas is the replica count of each index that the cluster
	// creates in an Elasticsearch secondary storage. When it is not set, the
	// nodeCount of the storage contract gives the count: 0 on one node, 1 on
	// two or more nodes. Without a nodeCount, Camunda keeps its own default.
	// When indexReplicas is not set and the extraEnv of a process sets a
	// legacy replica key, that process keeps the value of the key.
	//
	// The cluster applies the count to its existing indices when it starts.
	// If the nodes cannot place the count, the operator keeps it and records
	// an IndexReplicasExceedNodes Warning event on the CamundaCluster. A
	// relational secondary
	// storage ignores this field.
	// +kubebuilder:validation:Minimum=0
	// +optional
	IndexReplicas *int32 `json:"indexReplicas,omitempty"`
	// BackupStorageRef names an ObjectStorageConfig, in the namespace of
	// this cluster, for backups.
	// +optional
	BackupStorageRef string `json:"backupStorageRef,omitempty"`
	// DocumentStorageRef names an ObjectStorageConfig, in the namespace of
	// this cluster, for document storage.
	// +optional
	DocumentStorageRef string `json:"documentStorageRef,omitempty"`
	// Backup configures the backups of this cluster. It sets the schedule and
	// the retention of the primary-storage backups that Zeebe takes, and the
	// pod of the database dump Job. A preset can set this block, but not
	// backupStorageRef. The block applies only to a cluster with relational
	// secondary storage. Only such a cluster has continuous and scheduled
	// primary-storage backups and the dump Job.
	// +optional
	Backup *ClusterBackupSpec `json:"backup,omitempty"`
	// Monitoring configures the monitoring integrations.
	// +optional
	Monitoring *ClusterMonitoringSpec `json:"monitoring,omitempty"`
	// Suspend scales every workload to zero and keeps the data. Defaults to
	// false. An annotation with the prefix suspension-hold.camunda.io/ on the
	// CamundaCluster also suspends it, whatever this field says.
	// +optional
	Suspend bool `json:"suspend,omitempty"`
	// Pause stops the reconciliation of this cluster: the operator changes no
	// workload and writes no status. It records a Paused event instead. Other
	// resources that use the cluster, such as a BackupSchedule or a restore,
	// still act on it. When you delete a paused cluster, the operator still
	// releases its storage backends. Defaults to false.
	// +optional
	Pause bool `json:"pause,omitempty"`
}

// GatewayBinding is the published in-cluster address of the client APIs of a
// cluster. A client library takes the gRPC address as a host and a port, and
// the REST address as a base URL. Each field holds the form that a client
// takes.
type GatewayBinding struct {
	// GRPCEndpoint is the host and the port of the gRPC API, for example
	// my-cluster-gateway.my-cluster-ns.svc:26500.
	GRPCEndpoint string `json:"grpcEndpoint"`
	// RESTEndpoint is the base URL of the orchestration cluster REST API, for
	// example http://my-cluster-gateway.my-cluster-ns.svc:8080.
	RESTEndpoint string `json:"restEndpoint"`
}

// CamundaClusterStatus is the observed state of a CamundaCluster.
type CamundaClusterStatus struct {
	// ObservedGeneration is the last generation that the operator processed.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Volumes lists the bound broker PersistentVolumeClaims and the capacity
	// that each one reports, sorted by name.
	// +listType=map
	// +listMapKey=name
	// +optional
	Volumes []VolumeStatus `json:"volumes,omitempty"`
	// Management is the published address of the management API of this
	// cluster. Extensions read it and do not derive the Service name, the
	// port, and the authentication themselves. It is unset while the cluster
	// is suspended, so a consumer does not use an old endpoint.
	// +optional
	Management *ManagementBinding `json:"management,omitempty"`
	// Gateway is the published address of the client APIs of this cluster.
	// Extensions read it and do not derive the Service name and the ports
	// themselves. It is unset while the cluster is suspended, so a consumer
	// does not use an old endpoint.
	// +optional
	Gateway *GatewayBinding `json:"gateway,omitempty"`
	// Endpoints lists the routes of this cluster, sorted by name: each path
	// on the external URL, with the Service and the port that serve it. An
	// access extension reads it and does not derive a Service from the mode
	// fields. The longest matching path prefix wins, and default takes every
	// path that no other entry names. The entries stay while the cluster is
	// suspended, because the Services stay.
	// +listType=map
	// +listMapKey=name
	// +optional
	Endpoints []Endpoint `json:"endpoints,omitempty"`
	// AdminPassword is the state of the admin credential of a basic-auth
	// cluster. It is unset under OIDC.
	// +optional
	AdminPassword *AdminPasswordStatus `json:"adminPassword,omitempty"`
	// ServiceAccountName is the ServiceAccount that the pods of this cluster
	// run under, except the connectors. It is empty when they run under the
	// default account of the namespace. An extension that runs a pod for
	// this cluster reads it and does not derive the name itself.
	// +optional
	ServiceAccountName string `json:"serviceAccountName,omitempty"`
	// ConnectorsServiceAccountName is the ServiceAccount that the connectors
	// pods run under. It is empty when neither the cluster nor its preset
	// sets connectors.serviceAccount, and when connectors are not enabled.
	// +optional
	ConnectorsServiceAccountName string `json:"connectorsServiceAccountName,omitempty"`
	// ConnectorsVersion is the version of the connectors that the operator
	// deployed last, for example 8.9.7. It is empty when connectors are not
	// enabled, and before the first deployment. A failed check or a refused
	// change keeps the value, so it tells the version that runs and not the
	// one that spec.connectors.version asks for.
	// +optional
	ConnectorsVersion string `json:"connectorsVersion,omitempty"`
	// Conditions represent the current state. Ready holds the reason of a
	// failed pre-check, or it follows the conditions of the components that
	// the cluster needs. The per-process conditions (ZeebeReady, GatewayReady,
	// OperateReady, TasklistReady, AdminReady, ConnectorsReady) and
	// DisruptionBudgetsReady also appear here.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.status.management.version`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// CamundaCluster describes one Camunda orchestration cluster: the Zeebe
// brokers, the gateway, the web applications, and, when enabled, the
// connectors runtime. The operator creates the StatefulSets, Deployments,
// and Services of the cluster and keeps them in the declared state.
type CamundaCluster struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of CamundaCluster
	// +kubebuilder:validation:XValidation:rule="has(self.storage)",message="spec.storage is required"
	// +kubebuilder:validation:XValidation:rule="has(self.platformConfigRef) && self.platformConfigRef != ''",message="spec.platformConfigRef is required"
	// +kubebuilder:validation:XValidation:rule="!has(oldSelf.zeebe) || !has(oldSelf.zeebe.partitions) || (has(self.zeebe) && has(self.zeebe.partitions) && self.zeebe.partitions >= oldSelf.zeebe.partitions)",message="zeebe.partitions cannot be decreased or removed once set"
	// +kubebuilder:validation:XValidation:rule="!has(oldSelf.zeebe) || !has(oldSelf.zeebe.storageClassName) || (has(self.zeebe) && has(self.zeebe.storageClassName) && self.zeebe.storageClassName == oldSelf.zeebe.storageClassName)",message="zeebe.storageClassName is immutable"
	// +kubebuilder:validation:XValidation:rule="!has(oldSelf.zeebe) || !has(oldSelf.zeebe.storageSize) || !has(self.zeebe) || !has(self.zeebe.storageSize) || !quantity(string(self.zeebe.storageSize)).isLessThan(quantity(string(oldSelf.zeebe.storageSize)))",message="zeebe.storageSize cannot be shrunk"
	// +kubebuilder:validation:XValidation:rule="!has(self.zeebe) || !has(self.zeebe.replicas) || !has(self.zeebe.replicationFactor) || self.zeebe.replicationFactor <= self.zeebe.replicas",message="zeebe.replicationFactor must not exceed zeebe.replicas"
	// +kubebuilder:validation:XValidation:rule="!has(self.serviceAccount) || !has(self.serviceAccount.name) || !has(self.connectors) || !has(self.connectors.serviceAccount) || !has(self.connectors.serviceAccount.name) || self.connectors.serviceAccount.name != self.serviceAccount.name",message="connectors.serviceAccount.name must differ from serviceAccount.name"
	// +required
	Spec CamundaClusterSpec `json:"spec"`

	// status defines the observed state of CamundaCluster
	// +optional
	Status CamundaClusterStatus `json:"status,omitzero"`
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages per-component conditions on the resource through
// it.
func (in *CamundaCluster) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event
// and metric recording and derives its per-component SSA field managers
// (CamundaCluster/<component>) from it.
func (in *CamundaCluster) GetKind() string { return "CamundaCluster" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *CamundaCluster) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// suspendedReadyReasons are the Ready reasons under which the operator holds
// every workload of the cluster at zero: another cluster holds the storage
// claim of its backend, or the cluster waits for the pods of another cluster
// to leave that backend. A failed reference check is not one of them: the
// cluster keeps running on its last configuration. Neither is
// VersionDowngradeRefused: a refused cluster keeps running on the version
// it has.
var suspendedReadyReasons = []string{
	ReasonStorageAlreadyAttached,
	ReasonWaitingForHandover,
}

// SuspensionHoldPrefix is the prefix of a suspension hold annotation. A
// cluster that carries at least one such annotation stays suspended, whatever
// spec.suspend says. The part after the prefix names the holder, and the
// value says why it holds the cluster.
const SuspensionHoldPrefix = "suspension-hold.camunda.io/"

// SuspensionHold is one suspension hold annotation of a cluster.
type SuspensionHold struct {
	// Key is the whole annotation key, prefix included.
	Key string
	// Reason is the annotation value.
	Reason string
}

// SuspensionHolds returns the suspension holds of the cluster, sorted by key.
func (in *CamundaCluster) SuspensionHolds() []SuspensionHold {
	var holds []SuspensionHold
	for key, reason := range in.Annotations {
		if strings.HasPrefix(key, SuspensionHoldPrefix) {
			holds = append(holds, SuspensionHold{Key: key, Reason: reason})
		}
	}
	slices.SortFunc(holds, func(a, b SuspensionHold) int { return strings.Compare(a.Key, b.Key) })

	return holds
}

// SuspendRequested reports whether spec.suspend or a suspension hold suspends
// the cluster.
func (in *CamundaCluster) SuspendRequested() bool {
	return in.Spec.Suspend || len(in.SuspensionHolds()) > 0
}

// Suspended reports whether the operator scales every workload of the cluster
// to zero: spec.suspend or a suspension hold is set, or Ready reports
// StorageAlreadyAttached or WaitingForHandover. An extension attached to the
// cluster follows this, not spec.suspend alone.
func (in *CamundaCluster) Suspended() bool {
	if in.SuspendRequested() {
		return true
	}

	ready := meta.FindStatusCondition(in.Status.Conditions, ConditionReady)

	return ready != nil && slices.Contains(suspendedReadyReasons, ready.Reason)
}

// +kubebuilder:object:root=true

// CamundaClusterList contains a list of CamundaCluster
type CamundaClusterList struct {
	metav1.TypeMeta `                 json:",inline"`
	metav1.ListMeta `                 json:"metadata,omitzero"`
	Items           []CamundaCluster `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CamundaCluster{}, &CamundaClusterList{})
}
