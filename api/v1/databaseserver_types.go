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
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DatabaseServerSpec defines the desired state of DatabaseServer.
type DatabaseServerSpec struct {
	// Class names the cluster-scoped DatabaseServerClass of the server. The
	// controller that the class names provides the server. Class cannot
	// change after the server is created.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="class is immutable"
	// +required
	Class string `json:"class"`
	// ReleaseRef names a cluster-scoped CamundaRelease that provides the
	// PostgreSQL major version. A version on the server wins over the
	// release.
	// +optional
	ReleaseRef string `json:"releaseRef,omitempty"`
	// Version is the PostgreSQL major version to run, as a number such as
	// "17". The server refuses a version below 14, also when it comes from
	// the release. 14 is the lowest PostgreSQL major of the Camunda minors
	// that the operator supports. A CamundaCluster on a minor with a higher
	// floor refuses a server below that floor: Camunda 8.10 needs PostgreSQL
	// 15 or later. Required unless the release provides it.
	//
	// The major version of a running server cannot change. The server
	// refuses another major version, higher or lower, with Ready reason
	// VersionChangeRefused. The server then keeps the major version it has.
	// The same applies to a new major version from a release. To run another
	// major version, create a new server and move the data to it.
	// +kubebuilder:validation:Pattern=`^\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// Size is the size of each database instance. A class reads one form of
	// it. A class that runs the database in pods reads size.resources. A class
	// that orders a managed database reads size.instanceClass. A server that
	// lacks the form of its class is not Ready, with the reason
	// SizeFormMissing. An amount must not be negative, and a limit must not be
	// less than its request.
	// +kubebuilder:validation:XValidation:rule="!has(self.resources) || ((!has(self.resources.requests) || ((!has(self.resources.requests.cpu) || !quantity(string(self.resources.requests.cpu)).isLessThan(quantity('0'))) && (!has(self.resources.requests.memory) || !quantity(string(self.resources.requests.memory)).isLessThan(quantity('0'))))) && (!has(self.resources.limits) || ((!has(self.resources.limits.cpu) || !quantity(string(self.resources.limits.cpu)).isLessThan(quantity('0'))) && (!has(self.resources.limits.memory) || !quantity(string(self.resources.limits.memory)).isLessThan(quantity('0'))))))",message="size.resources amounts must not be negative"
	// +kubebuilder:validation:XValidation:rule="!has(self.resources) || !has(self.resources.requests) || !has(self.resources.limits) || !has(self.resources.requests.cpu) || !has(self.resources.limits.cpu) || !quantity(string(self.resources.limits.cpu)).isLessThan(quantity(string(self.resources.requests.cpu)))",message="size.resources.limits.cpu must not be less than size.resources.requests.cpu"
	// +kubebuilder:validation:XValidation:rule="!has(self.resources) || !has(self.resources.requests) || !has(self.resources.limits) || !has(self.resources.requests.memory) || !has(self.resources.limits.memory) || !quantity(string(self.resources.limits.memory)).isLessThan(quantity(string(self.resources.requests.memory)))",message="size.resources.limits.memory must not be less than size.resources.requests.memory"
	// +optional
	Size *DatabaseServerSize `json:"size,omitempty"`
	// Instances is the number of database instances. Defaults to 1. One
	// instance has no failover. If its node goes away, the server is down
	// until the volume is attached again.
	// +kubebuilder:validation:Minimum=1
	// +optional
	Instances *int32 `json:"instances,omitempty"`
	// Storage is the storage of each database instance. A managed database
	// can run without it. Storage cannot be removed once set.
	// +optional
	Storage *DatabaseServerStorage `json:"storage,omitempty"`
	// PITR asks for point-in-time recovery. Without it, no point-in-time
	// restore can reach the server, and its contract publishes
	// pitr.enabled false.
	// +optional
	PITR *DatabaseServerPITR `json:"pitr,omitempty"`
	// BackupStorage names the bucket that a class uses for the backups of the
	// server. A class that keeps its own backups lists this field in
	// status.ignoredFields. The class cloudnative-pg needs it for pitr: a
	// server with pitr and no backupStorage is not Ready, with the reason
	// BackupStorageMissing.
	// +optional
	BackupStorage *DatabaseServerBackupStorage `json:"backupStorage,omitempty"`
	// Identity is the identity of the workloads of the server.
	// +optional
	Identity *DatabaseServerIdentity `json:"identity,omitempty"`
	// Parameters are PostgreSQL parameters, by name, such as max_connections
	// or work_mem. The settings of the class can give defaults. A value here
	// wins over the class default of the same name, one parameter at a time.
	//
	// The API server refuses a name that the operator or the provider sets
	// itself, such as port, wal_level, archive_mode, or the recovery_target
	// names. It also refuses each name that starts with cnpg. The limit of 64
	// is for this field, and the class defaults have a limit of their own.
	//
	// A name holds only lower-case letters, digits, and _, with at most one
	// dot, and starts with a letter or _, also after the dot. A value must not
	// hold a control character, such as a line break, or a backslash. The server runs without a parameter that breaks
	// these rules, and without one that the provider or PostgreSQL refuses.
	// ParametersReady reports each of these parameters, and the other
	// parameters still apply.
	//
	// A change of some parameters restarts the instances. A server with one
	// instance is down during the restart. A class that cannot set parameters
	// lists this field in status.ignoredFields.
	// +kubebuilder:validation:MaxProperties=64
	// +kubebuilder:validation:XValidation:rule="!self.exists(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))",messageExpression="'parameter ' + self.filter(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))[0] + ' belongs to the operator or the provider and cannot be set'"
	// +optional
	Parameters map[string]string `json:"parameters,omitempty"`
	// DatabaseServerConfig names the DatabaseServerConfig that the server
	// publishes in its namespace. It holds the endpoint, the admin
	// credentials, and the point-in-time recovery capability of the server.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +required
	DatabaseServerConfig string `json:"databaseServerConfig"`
	// Suspend stops the database instances and keeps their data. Defaults to
	// false. When you set the field back to false, the instances start again
	// on the same data.
	// +optional
	Suspend bool `json:"suspend,omitempty"`
}

// DatabaseServerStorage is the storage of each database instance.
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.size) || (has(self.size) && !quantity(string(self.size)).isLessThan(quantity(string(oldSelf.size))))",message="storage.size cannot decrease or be removed"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.className) || (has(self.className) && self.className == oldSelf.className)",message="storage.className cannot change once set"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.encryption) || (has(self.encryption) && self.encryption == oldSelf.encryption)",message="storage.encryption cannot change once set"
type DatabaseServerStorage struct {
	// Size is the size of the data volume of each instance. A class that runs
	// the database in pods needs it. A server of the class cloudnative-pg
	// without it is not Ready, with the reason StorageSizeMissing.
	//
	// Size can be added later. Once set, it cannot decrease and cannot be
	// removed, because a data volume of PostgreSQL cannot become smaller in
	// place.
	// +optional
	Size *resource.Quantity `json:"size,omitempty"`
	// ClassName is the StorageClass of the data volumes. When unset, the class
	// of the server chooses the StorageClass. ClassName cannot change once
	// set.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +optional
	ClassName *string `json:"className,omitempty"`
	// Encryption is the key that encrypts the data at rest, for a class that
	// can use a key of its own. Encryption cannot change once set.
	// +optional
	Encryption *DatabaseServerEncryption `json:"encryption,omitempty"`
}

// DatabaseServerEncryption names the key that encrypts the data of a server
// at rest.
type DatabaseServerEncryption struct {
	// KeyRef names the key, as the class of the server reads it, for example
	// the ARN of a key in AWS KMS.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=2048
	// +required
	KeyRef string `json:"keyRef"`
}

// DatabaseServerPITR asks for point-in-time recovery of a server.
type DatabaseServerPITR struct {
	// RetentionDays is how far into the past a restore can reach. The
	// contract of the server publishes the same value.
	//
	// The maximum is 36500 days, which is a hundred years. The operator counts
	// the reachable window in nanoseconds, and that count overflows at about
	// 292 years. The maximum stays well below that limit.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=36500
	// +required
	RetentionDays int32 `json:"retentionDays"`
}

// DatabaseServerBackupStorage names the bucket for the backups of a server.
type DatabaseServerBackupStorage struct {
	// ObjectStorageRef names an ObjectStorageConfig in the namespace of the
	// server. The server writes under a prefix of that bucket that only this
	// server uses.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=253
	// +required
	ObjectStorageRef string `json:"objectStorageRef"`
}

// DatabaseServerIdentity is the identity of the workloads of a server.
type DatabaseServerIdentity struct {
	// ServiceAccountName is the ServiceAccount of the workloads of the server.
	// A class that runs pods creates it and runs each pod under it. When
	// unset, the class cloudnative-pg uses <server name>-postgres. It cannot
	// be added, changed, or removed after the server is created.
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	// +optional
	ServiceAccountName string `json:"serviceAccountName,omitempty"`
	// ServiceAccountAnnotations are set on that ServiceAccount. Usually these
	// are workload-identity annotations (IRSA, GCP Workload Identity, and
	// more) that give the workloads access to cloud resources. An annotation
	// set here wins over an annotation that the server adds with the same key.
	// +optional
	ServiceAccountAnnotations map[string]string `json:"serviceAccountAnnotations,omitempty"`
}

// The reasons of a DatabaseServer that each class controller reports.
const (
	// ReasonClassNotAccepted is the Ready reason of a server whose class the
	// controller of the class cannot use, for example because the settings of
	// the class are missing. The message gives the cause. The running
	// workloads of the server do not change. An invalid size offer on the
	// class does not stop the server.
	ReasonClassNotAccepted = "ClassNotAccepted"
	// ReasonSizeFormMissing is the Ready reason of a server that does not set
	// the form of size that its class reads. The message names the field.
	ReasonSizeFormMissing = "SizeFormMissing"
	// ReasonStorageSizeMissing is the Ready reason of a server that sets no
	// storage.size on a class that needs it. The message names the field.
	ReasonStorageSizeMissing = "StorageSizeMissing"
	// ReasonBackupStorageMissing is the Ready reason of a server that asks for
	// pitr on a class that needs backupStorage for it, and sets none.
	ReasonBackupStorageMissing = "BackupStorageMissing"
)

// The per-component conditions of a DatabaseServer of the class
// cloudnative-pg. Ready follows ClusterReady, ContractReady, and, on a server
// with pitr, ArchiveReady. MonitoringReady and ParametersReady never affect
// Ready. ArchiveReady
// on a server with no pitr does not affect Ready either.
const (
	// ConditionClusterReady reports whether the CloudNativePG cluster that the
	// published contract points at is healthy.
	ConditionClusterReady = "ClusterReady"
	// ConditionArchiveReady reports whether a recovery from the current
	// archive of the server is possible. This is true when the first base
	// backup completed and the write-ahead log of the server still reaches
	// the bucket. It reads Disabled on a server with no spec.pitr.
	ConditionArchiveReady = "ArchiveReady"
	// ConditionContractReady reports whether the DatabaseServerConfig of the
	// server is published and the superuser Secret behind it exists.
	ConditionContractReady = "ContractReady"
	// ConditionMonitoringReady reports whether the PodMonitor over the
	// instance pods is applied. It reads Disabled when scraping is off.
	ConditionMonitoringReady = "MonitoringReady"
	// ConditionParametersReady reports whether the provider and PostgreSQL
	// took each PostgreSQL parameter of the server. It never affects Ready. It
	// reads Healthy also when the server has no parameters, and Unknown while
	// the check has not run.
	ConditionParametersReady = "ParametersReady"
)

// ReasonParameterRefused is the ParametersReady reason of a DatabaseServer
// whose provider refused one or more parameter names or values. The server
// does not give these parameters to the provider, and the other parameters
// still apply. The message names each refused parameter with the cause.
// Remove the parameter, or correct its value.
const ReasonParameterRefused = "ParameterRefused"

// ReasonParameterNotApplied is the ParametersReady reason of a DatabaseServer
// whose PostgreSQL did not accept the value of a parameter. The server then
// runs without that parameter until the value changes. The message names each
// parameter with its value. Correct the value.
const ReasonParameterNotApplied = "ParameterNotApplied"

// ReasonParametersNotChecked is the ParametersReady reason, with the status
// Unknown, of a DatabaseServer whose parameters the provider and PostgreSQL
// have not confirmed yet. The message says why, for example because the
// instances do not run.
const ReasonParametersNotChecked = "ParametersNotChecked"

// ReasonParameterPendingRestart is the ParametersReady reason, with the status
// Unknown, of a DatabaseServer whose PostgreSQL takes the new value of a
// parameter only at its next restart, and has not restarted yet. The message
// names each parameter with its value.
const ReasonParameterPendingRestart = "ParameterPendingRestart"

// ReasonCNPGNotInstalled is the Ready reason of a DatabaseServer of the class
// cloudnative-pg on a cluster that did not serve the CloudNativePG Cluster
// kind when the operator started. Restart the operator after you install
// CloudNativePG.
const ReasonCNPGNotInstalled = "CNPGNotInstalled"

// ReasonBarmanPluginNotInstalled is the Ready reason of a DatabaseServer of
// the class cloudnative-pg that asks for pitr on a cluster that did not serve
// the ObjectStore kind of the Barman Cloud plugin when the operator started.
// A server without pitr is unaffected.
const ReasonBarmanPluginNotInstalled = "BarmanPluginNotInstalled"

// ReasonContractTaken is the ContractReady reason of a DatabaseServer whose
// spec.databaseServerConfig names a DatabaseServerConfig that already exists
// and that this server did not publish. The server does not write to it, so
// its consumers keep the endpoint and the credentials that they read. The
// server also refuses a contract with no owner. Such a contract is the
// bring-your-own-server API: a person wrote it for a server that the operator
// does not run.
// The message names the owner, or says that no owner controls it. Give this
// server a name of its own, or remove that contract.
const ReasonContractTaken = "ContractTaken"

// ReasonClusterTaken is the ClusterReady reason of a DatabaseServer that
// derives the name of an existing CloudNativePG cluster that it does not
// control. The server does not write to that cluster and runs nothing
// itself, so the database of the other owner stays unchanged. The server
// publishes no contract and takes no base backup of that cluster. The
// archive that it wrote before and its history stay. The message names the
// holder, or says that no owner controls it. Remove that cluster, or give
// this server a name of its own.
const ReasonClusterTaken = "ClusterTaken"

// ReasonArchiveTaken is the ArchiveReady reason of a DatabaseServer that
// derives the name of a Barman Cloud ObjectStore that another owner controls.
// The cluster archives its write-ahead log through the ObjectStore of that
// name, so the server removes the archive from the cluster. The server then
// archives no write-ahead log and takes no base backup. It publishes no
// point-in-time recovery capability on its contract, and it refuses a
// rollback. The archive that it wrote before and its history stay. The
// message names the holder. Remove that ObjectStore, or give this server a
// name of its own.
const ReasonArchiveTaken = "ArchiveTaken"

// ReasonArchiveFailing is the ArchiveReady reason of a DatabaseServer whose
// write-ahead log stopped reaching the bucket. CloudNativePG reports the
// failed uploads on its cluster. The server waits a grace period before it
// reports them, so a segment that the plugin retries does not change the
// condition. The archive holds every point up to the last segment that
// arrived. A restore cannot reach a point after it. The message gives the
// CloudNativePG report. Repair the bucket or the credentials of the bucket.
const ReasonArchiveFailing = "ArchiveFailing"

// ReasonVersionChangeRefused is the Ready reason of a DatabaseServer whose
// version names a PostgreSQL major version other than the one of its data
// directory. The server keeps its current major version. A rollback in
// progress finishes, and the server keeps the contract and the archive up to
// date. A change of the major version needs a new server. No annotation
// permits it.
const ReasonVersionChangeRefused = "VersionChangeRefused"

// DatabaseServerRecoveryStatus is the recovery request that the server works
// on now, or the last one that it answered. With it, a recovery can
// continue after an interruption.
//
// It holds the whole answer, not a reference to it. The server publishes the
// answer on a contract. If somebody deletes the contract and creates it
// again, the server publishes the answer again from this status.
type DatabaseServerRecoveryStatus struct {
	// RequestID is the requestID of the request, as the contract carries it.
	RequestID string `json:"requestID"`
	// Contract is the DatabaseServerConfig that carried the request. The
	// server answers on that contract. Until it answers, it does not change
	// the contract that it publishes.
	Contract string `json:"contract"`
	// RequestedBy is the requestedBy of the request, as the contract carries
	// it.
	RequestedBy string `json:"requestedBy"`
	// TargetTime is the targetTime of the request, as the contract carries it.
	TargetTime string `json:"targetTime"`
	// StartedAt is when the server took the request. The server waits up to
	// five minutes from this time for the archive to hold the requested
	// point.
	// +optional
	StartedAt *metav1.Time `json:"startedAt,omitempty"`
	// Result is the result that the server published for the request. It is
	// unset while the recovery runs.
	// +optional
	Result RecoveryResult `json:"result,omitempty"`
	// Message is the message that the server published with Result.
	// +optional
	Message string `json:"message,omitempty"`
	// CompletedAt is when the server answered the request. It is unset while
	// the recovery runs.
	// +optional
	CompletedAt *metav1.Time `json:"completedAt,omitempty"`
}

// DatabaseServerStatus is the observed state of a DatabaseServer.
type DatabaseServerStatus struct {
	// ObservedGeneration is the last generation that the controller of the
	// class processed.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Version is the PostgreSQL major version that the server runs, as a
	// number such as "17". It comes from the server or from its release.
	// While the server refuses a version change, it shows the major version
	// of the data directory. It is empty until the controller of the class
	// resolves the references of the server for the first time.
	// +optional
	Version string `json:"version,omitempty"`
	// IgnoredFields lists each field of the spec that is set and that the
	// class of the server does not use. Each entry is a path from spec, for
	// example size.instanceClass.
	// +listType=set
	// +optional
	IgnoredFields []string `json:"ignoredFields,omitempty"`
	// Parameters are the PostgreSQL parameters that the controller of the
	// class gives to its provider. They are the class defaults with
	// spec.parameters over them, without the names that ParametersReady reports
	// as refused or not applied. It can hold more names than spec.parameters.
	// +optional
	Parameters map[string]string `json:"parameters,omitempty"`
	// ReachableFrom is the start of the latest span in which a point-in-time
	// restore of the server can reach points without a break. reachableUntil
	// is the end of this span. A restore can reach some older points too, but
	// a gap lies between those and this span. A restore also cannot reach a
	// point older than spec.pitr.retentionDays. It is unset while no backup
	// can serve a restore.
	// +optional
	ReachableFrom *metav1.Time `json:"reachableFrom,omitempty"`
	// ReachableUntil is the end of the span that starts at reachableFrom. A
	// point-in-time restore of the server can reach only points before it.
	// It is unset when a restore can reach every point up to now. It is set,
	// for example, while the uploads of the backups fail, or after the backups
	// move back to an earlier location. It is also unset while reachableFrom
	// is unset.
	// +optional
	ReachableUntil *metav1.Time `json:"reachableUntil,omitempty"`
	// ObjectStorageRefs lists the ObjectStorageConfigs, in the namespace of
	// the server, whose buckets hold backups of the server. A bucket stays
	// listed after spec.backupStorage moves away from it, because it still
	// holds the backups that the server wrote there.
	// +listType=set
	// +optional
	ObjectStorageRefs []string `json:"objectStorageRefs,omitempty"`
	// Recovery is the recovery request that the server works on now, or the
	// last one it answered. The answer itself is published on the contract,
	// in spec.pitr.lastRecovery.
	// +optional
	Recovery *DatabaseServerRecoveryStatus `json:"recovery,omitempty"`
	// Provider is the state that the controller of the class keeps for the
	// server. Only that controller writes and reads it. Its keys are not part
	// of the API, and no other reader can depend on them.
	// +kubebuilder:validation:Type=object
	// +optional
	Provider *apiextensionsv1.JSON `json:"provider,omitempty"`
	// Conditions represent the current state. Ready holds the reason of a
	// failed check (ClassNotAccepted, SizeFormMissing, StorageSizeMissing,
	// BackupStorageMissing, InvalidReference, and more), or the state of the
	// server. A class controller can report more condition types. The class
	// cloudnative-pg reports ClusterReady, ArchiveReady, ContractReady,
	// MonitoringReady, and ParametersReady.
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
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.status.version`,priority=1
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:validation:XValidation:rule="oldSelf.hasValue() || (self.metadata.name.matches('^[a-z]([-a-z0-9]*[a-z0-9])?$') && self.metadata.name.size() <= 46)",message="metadata.name must be a DNS-1035 label of at most 46 characters",optionalOldSelf=true

// DatabaseServer is one PostgreSQL server. The controller that its
// DatabaseServerClass names provides it, and only that controller writes its
// status. A server of a class that no controller serves has no status. The
// server publishes its connection details as a DatabaseServerConfig, which a
// Database and a PointInTimeRestore use. One or more orchestration clusters
// use the server, each through its own Database.
//
// A PointInTimeRestore rolls the whole server back. It needs a server that
// holds the database of its cluster and nothing else.
//
// On create, the name must be a DNS-1035 label of at most 46 characters, so
// that each class can name its resources after the server.
type DatabaseServer struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of DatabaseServer
	// +kubebuilder:validation:XValidation:rule="!has(oldSelf.storage) || has(self.storage)",message="storage cannot be removed once set"
	// +kubebuilder:validation:XValidation:rule="(has(self.identity) && has(self.identity.serviceAccountName) ? self.identity.serviceAccountName : '') == (has(oldSelf.identity) && has(oldSelf.identity.serviceAccountName) ? oldSelf.identity.serviceAccountName : '')",message="identity.serviceAccountName is immutable"
	// +required
	Spec DatabaseServerSpec `json:"spec"`

	// status defines the observed state of DatabaseServer
	// +optional
	Status DatabaseServerStatus `json:"status,omitzero"`
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages per-component conditions on the resource through
// it.
func (in *DatabaseServer) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event and
// metric recording and derives its per-component SSA field managers
// (DatabaseServer/<component>) from it.
func (in *DatabaseServer) GetKind() string { return "DatabaseServer" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *DatabaseServer) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// +kubebuilder:object:root=true

// DatabaseServerList contains a list of DatabaseServer
type DatabaseServerList struct {
	metav1.TypeMeta `                 json:",inline"`
	metav1.ListMeta `                 json:"metadata,omitzero"`
	Items           []DatabaseServer `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DatabaseServer{}, &DatabaseServerList{})
}
