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
)

// ReasonDatabaseBusy means that another writer holds the database, for
// example a restore. A DatabaseBackup or a DatabaseRestore waits in Pending
// until that writer is done. The message names the writers.
const ReasonDatabaseBusy = "DatabaseBusy"

// DatabaseBackupPhase is the phase of a DatabaseBackup. Completed and Failed
// are final. To try again, create a new resource.
// +kubebuilder:validation:Enum=Pending;Running;Completed;Failed
type DatabaseBackupPhase string

// The phases of a DatabaseBackup.
const (
	// DatabaseBackupPending means that the backup did not start. A reference
	// does not resolve yet, or another writer holds the database.
	DatabaseBackupPending DatabaseBackupPhase = "Pending"
	// DatabaseBackupRunning means that the dump runs.
	DatabaseBackupRunning DatabaseBackupPhase = "Running"
	// DatabaseBackupCompleted means that the dump is in the bucket and a
	// restore can read it.
	DatabaseBackupCompleted DatabaseBackupPhase = "Completed"
	// DatabaseBackupFailed means that the backup failed. The message of the
	// Ready condition tells why.
	DatabaseBackupFailed DatabaseBackupPhase = "Failed"
)

// DatabaseBackupSpec names the database to dump and the bucket to write the
// dump to.
type DatabaseBackupSpec struct {
	// DatabaseConfigRef is the DatabaseConfig of the logical database to dump,
	// in the namespace of the backup. The dump connects as the user of its
	// backupCredentialsSecretRef.
	// +kubebuilder:validation:MinLength=1
	// +required
	DatabaseConfigRef string `json:"databaseConfigRef"`
	// StorageRef is the ObjectStorageConfig of the bucket that receives the
	// dump, in the namespace of the backup.
	// +kubebuilder:validation:MinLength=1
	// +required
	StorageRef string `json:"storageRef"`
	// ServiceAccountName is the ServiceAccount that the pod of the backup runs
	// under. Empty means the default ServiceAccount of the namespace. A bucket
	// with workload identity needs an account that the identity is bound to.
	// Whoever can create a DatabaseBackup can run a pod under any account of
	// the namespace. Give that right only to a person who can create pods
	// there.
	// +optional
	ServiceAccountName string `json:"serviceAccountName,omitempty"`
	// PostgresImage is the full image reference of the dump container. Empty
	// means postgres:<major>, with the major version that the
	// DatabaseServerConfig reports. Set it in an air-gapped installation.
	// Whoever can create a DatabaseBackup chooses the program that runs with
	// the database credentials. Give that right only to a person who can
	// create pods in the namespace.
	// +optional
	PostgresImage string `json:"postgresImage,omitempty"`
	// Pod shapes the pod of the backup: resources, scratch volume, scheduling,
	// labels, annotations, and the deadline. Its extraEnv and extraEnvFrom
	// reach every container of the pod, the upload container included.
	// +optional
	Pod *DumpPodSpec `json:"pod,omitempty"`
	// DumpEnv is extra environment of the pg_dump container only. The upload
	// container never gets it. An extraEnv name cannot start with PG or
	// UPLOAD_, and the API server refuses such a name. Each extraEnvFrom
	// source needs a prefix that cannot make such a name. A source without a
	// safe prefix holds the backup in Pending with reason InvalidReference.
	// +optional
	DumpEnv *DumpEnvSpec `json:"dumpEnv,omitempty"`
}

// DumpEnvSpec is environment that reaches the pg_dump container only.
// +kubebuilder:validation:XValidation:rule="!has(self.extraEnv) || self.extraEnv.all(e, !e.name.startsWith('PG') && !e.name.startsWith('UPLOAD_'))",message="the extraEnv of a dump cannot name a PG* or UPLOAD_* variable"
type DumpEnvSpec struct {
	// ExtraEnv are extra environment variables of the pg_dump container. A
	// name that starts with PG or UPLOAD_ is reserved. The list is atomic.
	// +optional
	ExtraEnv []corev1.EnvVar `json:"extraEnv,omitempty"`
	// ExtraEnvFrom are extra environment sources of the pg_dump container.
	// Each source needs a prefix that cannot make a PG* or UPLOAD_* name,
	// because the writer of the referenced object chooses its keys.
	// +optional
	ExtraEnvFrom []corev1.EnvFromSource `json:"extraEnvFrom,omitempty"`
}

// RecordedDatabase is the logical database that a backup or a restore
// started on. It does not change when the contracts change later.
type RecordedDatabase struct {
	// Server is the name of the DatabaseServerConfig.
	// +optional
	Server string `json:"server,omitempty"`
	// Host is the host of the server.
	// +optional
	Host string `json:"host,omitempty"`
	// Port is the port of the server.
	// +optional
	Port int32 `json:"port,omitempty"`
	// Name is the name of the logical database.
	// +optional
	Name string `json:"name,omitempty"`
	// ServerVersion is the major version of the server. The pod runs client
	// tools of this major.
	// +optional
	ServerVersion string `json:"serverVersion,omitempty"`
}

// DatabaseBackupStatus is the observed state of one DatabaseBackup.
type DatabaseBackupStatus struct {
	// Phase is the phase of the backup. Completed and Failed are final.
	// +optional
	Phase DatabaseBackupPhase `json:"phase,omitempty"`
	// JobName is the Job that dumps and uploads the database, while the Job
	// exists. The operator removes the Job of a completed backup and clears
	// the name. A failed Job stays until the backup is deleted.
	// +optional
	JobName string `json:"jobName,omitempty"`
	// ObjectKey is the key of the dump in the bucket:
	// <basePath>/<namespace>/_databases/<databaseConfigRef>/<uid>/database.dump.
	// The uid is the UID of this backup.
	// +optional
	ObjectKey string `json:"objectKey,omitempty"`
	// BucketRef is the ObjectStorageConfig that the dump went to. On deletion,
	// the operator removes the dump through this contract.
	// +optional
	BucketRef string `json:"bucketRef,omitempty"`
	// BucketLocation is the storage type, the bucket, the base path, and the
	// endpoint of the ObjectStorageConfig at the start. On deletion, the
	// operator removes the dump only while the contract still points there.
	// +optional
	BucketLocation string `json:"bucketLocation,omitempty"`
	// Database is the logical database that the backup dumps, as it was at the
	// start.
	// +optional
	Database *RecordedDatabase `json:"database,omitempty"`
	// FirstFailedAt is when a dependency of the running backup first stopped
	// resolving. After 10 minutes the backup fails. It clears when the
	// dependency recovers.
	// +optional
	FirstFailedAt *metav1.Time `json:"firstFailedAt,omitempty"`
	// FailureMessage tells why the backup failed. The Ready condition has the
	// same message.
	// +optional
	FailureMessage string `json:"failureMessage,omitempty"`
	// CompletionTime is when the backup reached a final phase.
	// +optional
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`
	// ObservedGeneration is the last generation that the operator processed.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Conditions hold the Ready condition. Its reasons are Progressing,
	// Completed, Failed, InvalidReference, MissingSecret, MissingCredentials,
	// and DatabaseBusy.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=databasebackups,shortName=dbbackup
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Database",type=string,JSONPath=`.spec.databaseConfigRef`
// +kubebuilder:printcolumn:name="Storage",type=string,JSONPath=`.spec.storageRef`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// DatabaseBackup is one dump of a logical database to a bucket. It needs a
// DatabaseConfig and an ObjectStorageConfig, and no CamundaCluster. The dump
// is a pg_dump archive. A DatabaseRestore writes it back.
type DatabaseBackup struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec names the database and the bucket. It is immutable. A backup runs
	// one time. To try again, create a new resource.
	// +required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec is immutable: a backup runs once, retried by creating a new resource"
	Spec DatabaseBackupSpec `json:"spec"`

	// status defines the observed state of the backup
	// +optional
	Status DatabaseBackupStatus `json:"status,omitzero"`
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages conditions on the resource through it.
func (in *DatabaseBackup) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event and
// metric recording.
func (in *DatabaseBackup) GetKind() string { return "DatabaseBackup" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *DatabaseBackup) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// Terminal reports whether the backup reached a phase it never leaves.
func (in *DatabaseBackup) Terminal() bool {
	return in.Status.Phase == DatabaseBackupCompleted || in.Status.Phase == DatabaseBackupFailed
}

// +kubebuilder:object:root=true

// DatabaseBackupList contains a list of DatabaseBackup
type DatabaseBackupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []DatabaseBackup `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DatabaseBackup{}, &DatabaseBackupList{})
}
