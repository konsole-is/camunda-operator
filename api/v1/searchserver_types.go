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
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SearchServerSpec defines the desired state of SearchServer.
type SearchServerSpec struct {
	// Class names the cluster-scoped SearchServerClass of the server. The
	// controller that the class names provides the server. Class cannot
	// change after the server is created.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="class is immutable"
	// +required
	Class string `json:"class"`
	// Engine is the search engine that the server runs. The only value is
	// elasticsearch. A server whose class does not serve its engine is not
	// Ready, with the reason EngineNotServed. Engine cannot change after the
	// server is created. To move to another engine, create a new server.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="engine is immutable"
	// +required
	Engine SearchEngine `json:"engine"`
	// ReleaseRef names a cluster-scoped CamundaRelease that provides the
	// version of the engine. A version on the server wins over the release.
	// +optional
	ReleaseRef string `json:"releaseRef,omitempty"`
	// Version is the version of the engine to run, as a full semantic
	// version. For elasticsearch, the server refuses a version below 8.19,
	// and 9.0 and 9.1, also from the release, with Ready reason
	// UnsupportedVersion. Camunda 8.10 needs Elasticsearch 8.19 or later, or
	// 9.4 or later. Required unless the release provides it.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// Size is the size of each instance of the server. A class reads one form
	// of it. A class that runs the search engine in pods reads
	// size.resources. A class that orders a managed search service reads
	// size.instanceClass. A server that lacks the form of its class is not
	// Ready, with the reason SizeFormMissing. An amount must not be negative,
	// and a limit must not be less than its request.
	// +kubebuilder:validation:XValidation:rule="!has(self.resources) || ((!has(self.resources.requests) || ((!has(self.resources.requests.cpu) || !quantity(string(self.resources.requests.cpu)).isLessThan(quantity('0'))) && (!has(self.resources.requests.memory) || !quantity(string(self.resources.requests.memory)).isLessThan(quantity('0'))))) && (!has(self.resources.limits) || ((!has(self.resources.limits.cpu) || !quantity(string(self.resources.limits.cpu)).isLessThan(quantity('0'))) && (!has(self.resources.limits.memory) || !quantity(string(self.resources.limits.memory)).isLessThan(quantity('0'))))))",message="size.resources amounts must not be negative"
	// +kubebuilder:validation:XValidation:rule="!has(self.resources) || !has(self.resources.requests) || !has(self.resources.limits) || !has(self.resources.requests.cpu) || !has(self.resources.limits.cpu) || !quantity(string(self.resources.limits.cpu)).isLessThan(quantity(string(self.resources.requests.cpu)))",message="size.resources.limits.cpu must not be less than size.resources.requests.cpu"
	// +kubebuilder:validation:XValidation:rule="!has(self.resources) || !has(self.resources.requests) || !has(self.resources.limits) || !has(self.resources.requests.memory) || !has(self.resources.limits.memory) || !quantity(string(self.resources.limits.memory)).isLessThan(quantity(string(self.resources.requests.memory)))",message="size.resources.limits.memory must not be less than size.resources.requests.memory"
	// +optional
	Size *ServerSize `json:"size,omitempty"`
	// Instances is the number of instances of the server. Defaults to 1. One
	// instance has no failover. If its node goes away, the server is down
	// until the volume is attached again.
	// +kubebuilder:validation:Minimum=1
	// +optional
	Instances *int32 `json:"instances,omitempty"`
	// Storage is the storage of each instance of the server. A managed search
	// service can run without it. Storage cannot be removed once set.
	// +optional
	Storage *ServerStorage `json:"storage,omitempty"`
	// BackupStorage names the bucket for the backups of the server. The class
	// registers a snapshot repository in that bucket and publishes its name
	// in the SearchConfig. A CamundaCluster on this server needs it for
	// backups. The CamundaCluster must reference the same bucket. A class
	// that keeps its own backups lists this field in status.ignoredFields.
	// +optional
	BackupStorage *ServerBackupStorage `json:"backupStorage,omitempty"`
	// Identity is the identity of the workloads of the server.
	// +optional
	Identity *ServerIdentity `json:"identity,omitempty"`
	// SearchConfig names the SearchConfig that the server publishes in its
	// namespace. It holds the endpoint and the generated credentials of the
	// server. A CamundaCluster names it in spec.storage.search.
	// The server does not change a SearchConfig of that name that it does
	// not own. This includes a SearchConfig that you wrote. StorageContractReady
	// is then False with the reason Blocked until you give the server another
	// name or remove that SearchConfig.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +required
	SearchConfig string `json:"searchConfig"`
	// Suspend stops the instances of the server and keeps their data.
	// Defaults to false. When you set the field back to false, the instances
	// start again on the same data.
	// +optional
	Suspend bool `json:"suspend,omitempty"`
}

// ReasonECKNotInstalled is the Ready reason of a SearchServer of the class
// eck on an operator that started without the ECK CRDs.
const ReasonECKNotInstalled = "ECKNotInstalled"

// The component conditions of a SearchServer of the class eck.
const (
	// ConditionCredentialsReady reports whether the file-realm user Secret and
	// the roles Secret of the server are applied.
	ConditionCredentialsReady = "CredentialsReady"
	// ConditionElasticsearchReady reports whether the ECK Elasticsearch
	// resource is ready.
	ConditionElasticsearchReady = "ElasticsearchReady"
	// ConditionStorageContractReady reports whether the SearchConfig that
	// the server publishes is applied and the user Secret behind it exists.
	ConditionStorageContractReady = "StorageContractReady"
	// ConditionKeystoreReady reports whether the keystore entries that the
	// bucket of spec.backupStorage needs are applied.
	ConditionKeystoreReady = "KeystoreReady"
	// ConditionSnapshotRepositoryReady reports whether the snapshot
	// repository of the server is registered in Elasticsearch.
	ConditionSnapshotRepositoryReady = "SnapshotRepositoryReady"
	// ConditionMetricsReady reports whether the exporter is ready.
	ConditionMetricsReady = "MetricsReady"
)

// SearchServerStatus is the observed state of a SearchServer.
type SearchServerStatus struct {
	// ObservedGeneration is the last generation that the controller of the
	// class processed.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Version is the version of the engine that the server runs, as a full
	// semantic version. It comes from the server or from its release. During an
	// upgrade, or when the class cannot apply the change, the old version can
	// still run. It is empty until the controller of the class resolves the
	// references of the server for the first time.
	// +optional
	Version string `json:"version,omitempty"`
	// IgnoredFields lists each field of the spec that is set and that the
	// class of the server does not use. Each entry is a path from spec, for
	// example size.instanceClass.
	// +listType=set
	// +optional
	IgnoredFields []string `json:"ignoredFields,omitempty"`
	// SnapshotRepository is the snapshot repository that the controller of
	// the class registered in the search engine for this server. The published
	// SearchConfig holds the same name. It is empty until the first
	// registration succeeds. It shows the last registration that succeeded,
	// not a new check that the repository still exists.
	// +optional
	SnapshotRepository string `json:"snapshotRepository,omitempty"`
	// Volumes lists the bound data PersistentVolumeClaims of the server and
	// the capacity that each one reports, sorted by name.
	// +listType=map
	// +listMapKey=name
	// +optional
	Volumes []VolumeStatus `json:"volumes,omitempty"`
	// Provider is the state that the controller of the class keeps for the
	// server. Only that controller writes and reads it. Its keys are not part
	// of the API, and no other reader can depend on them.
	// +kubebuilder:validation:Type=object
	// +optional
	Provider *apiextensionsv1.JSON `json:"provider,omitempty"`
	// Conditions represent the current state. Ready holds the reason of a
	// failed check (ClassNotAccepted, SizeFormMissing, StorageSizeMissing,
	// EngineNotServed, InvalidReference, UnsupportedVersion, MissingSecret,
	// and more), or the state of the server. A class controller can report
	// more condition types. The class eck reports CredentialsReady,
	// ElasticsearchReady, StorageContractReady, KeystoreReady,
	// SnapshotRepositoryReady, and MetricsReady.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Class",type=string,JSONPath=`.spec.class`
// +kubebuilder:printcolumn:name="Engine",type=string,JSONPath=`.spec.engine`,priority=1
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.status.version`,priority=1
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:validation:XValidation:rule="oldSelf.hasValue() || (self.metadata.name.matches('^[a-z]([-a-z0-9]*[a-z0-9])?$') && self.metadata.name.size() <= 36)",message="metadata.name must be a DNS-1035 label of at most 36 characters",optionalOldSelf=true

// SearchServer is one search server. The controller that its
// SearchServerClass names provides it, and only that controller writes its
// status. A server of a class that no controller serves has no status. The
// server publishes its connection details as a SearchConfig, which a
// CamundaCluster names in spec.storage.search.
//
// On create, the name must be a DNS-1035 label of at most 36 characters, so
// that each class can name its resources after the server.
type SearchServer struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of SearchServer
	// +kubebuilder:validation:XValidation:rule="!has(oldSelf.storage) || has(self.storage)",message="storage cannot be removed once set"
	// +kubebuilder:validation:XValidation:rule="(has(self.identity) && has(self.identity.serviceAccountName) ? self.identity.serviceAccountName : '') == (has(oldSelf.identity) && has(oldSelf.identity.serviceAccountName) ? oldSelf.identity.serviceAccountName : '')",message="identity.serviceAccountName is immutable"
	// +required
	Spec SearchServerSpec `json:"spec"`

	// status defines the observed state of SearchServer
	// +optional
	Status SearchServerStatus `json:"status,omitzero"`
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages per-component conditions on the resource through
// it.
func (in *SearchServer) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event and
// metric recording and derives its per-component SSA field managers
// (SearchServer/<component>) from it.
func (in *SearchServer) GetKind() string { return "SearchServer" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *SearchServer) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// +kubebuilder:object:root=true

// SearchServerList contains a list of SearchServer
type SearchServerList struct {
	metav1.TypeMeta `               json:",inline"`
	metav1.ListMeta `               json:"metadata,omitzero"`
	Items           []SearchServer `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SearchServer{}, &SearchServerList{})
}
