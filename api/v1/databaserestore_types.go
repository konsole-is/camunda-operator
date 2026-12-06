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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

// DatabaseRestorePhase is the phase of a DatabaseRestore. Completed and Failed
// are final. To try again, create a new resource.
// +kubebuilder:validation:Enum=Pending;Restoring;Completed;Failed
type DatabaseRestorePhase string

// The phases of a DatabaseRestore.
const (
	// DatabaseRestorePending means that the restore did not start. A
	// reference does not resolve yet, or another writer holds the database.
	DatabaseRestorePending DatabaseRestorePhase = "Pending"
	// DatabaseRestoreRestoring means that the restore writes the dump into the
	// database.
	DatabaseRestoreRestoring DatabaseRestorePhase = "Restoring"
	// DatabaseRestoreCompleted means that the database holds the data of the
	// dump.
	DatabaseRestoreCompleted DatabaseRestorePhase = "Completed"
	// DatabaseRestoreFailed means that the restore failed. The message of the
	// Ready condition tells why. The database can hold a partial restore.
	DatabaseRestoreFailed DatabaseRestorePhase = "Failed"
)

// DatabaseRestoreSpec names the database to restore into and the dump to
// restore.
type DatabaseRestoreSpec struct {
	// DatabaseConfigRef is the DatabaseConfig of the logical database to
	// restore into, in the namespace of the restore. The restore connects as
	// the user of its credentialsSecretRef, because only the owner of a table
	// can drop it.
	// +kubebuilder:validation:MinLength=1
	// +required
	DatabaseConfigRef string `json:"databaseConfigRef"`
	// Source is the dump to restore.
	// +required
	Source DatabaseRestoreSource `json:"source"`
	// ServiceAccountName is the ServiceAccount that the pod of the restore
	// runs under. Empty means the default ServiceAccount of the namespace. A
	// bucket with workload identity needs an account that the identity is
	// bound to. Whoever can create a DatabaseRestore can run a pod under any
	// account of the namespace. Give that right only to a person who can
	// create pods there.
	// +optional
	ServiceAccountName string `json:"serviceAccountName,omitempty"`
	// PostgresImage is the full image reference of the containers that run
	// psql and pg_restore. Empty means postgres:<major>, with the major
	// version that the DatabaseServerConfig reports. Whoever can create a
	// DatabaseRestore chooses the program that runs with the database
	// credentials. Give that right only to a person who can create pods in
	// the namespace.
	// +optional
	PostgresImage string `json:"postgresImage,omitempty"`
	// Pod shapes the pod of the restore: resources, scratch volume,
	// scheduling, labels, annotations, and the deadline. Its extraEnv and
	// extraEnvFrom reach every container of the pod.
	// +optional
	Pod *DumpPodSpec `json:"pod,omitempty"`
}

// DatabaseRestoreSource is the dump that a restore reads. Set exactly one of
// the two fields.
// +kubebuilder:validation:XValidation:rule="has(self.backupRef) != has(self.object)",message="set exactly one of backupRef and object"
type DatabaseRestoreSource struct {
	// BackupRef names a Completed DatabaseBackup in the namespace of the
	// restore. The restore reads its dump through the ObjectStorageConfig that
	// the backup wrote to.
	// +optional
	BackupRef *LogicalBackupRef `json:"backupRef,omitempty"`
	// Object names a dump in a bucket directly. It is the way back when the
	// DatabaseBackup is gone and only the bucket holds the dump, as after the
	// loss of a Kubernetes cluster.
	// +optional
	Object *DatabaseDumpObject `json:"object,omitempty"`
}

// DatabaseDumpObject is one dump in a bucket.
type DatabaseDumpObject struct {
	// StorageRef is the ObjectStorageConfig of the bucket that holds the dump,
	// in the namespace of the restore.
	// +kubebuilder:validation:MinLength=1
	// +required
	StorageRef string `json:"storageRef"`
	// Key is the full key of the dump in the bucket, as the status.objectKey
	// of its DatabaseBackup gave it.
	// +kubebuilder:validation:MinLength=1
	// +required
	Key string `json:"key"`
}

// DatabaseRestoreStatus is the observed state of one DatabaseRestore.
type DatabaseRestoreStatus struct {
	// Phase is the phase of the restore. Completed and Failed are final.
	// +optional
	Phase DatabaseRestorePhase `json:"phase,omitempty"`
	// JobName is the Job that downloads the dump and runs pg_restore. A Job
	// that ends on its own stays until the restore is deleted, so its logs stay
	// available. A restore that fails while its Job runs deletes the Job.
	// +optional
	JobName string `json:"jobName,omitempty"`
	// BackupUID is the UID of the DatabaseBackup of source.backupRef at the
	// start. A backup that is deleted and created again under the same name
	// is another backup, and the restore does not read it.
	// +optional
	BackupUID types.UID `json:"backupUID,omitempty"`
	// ObjectKey is the key of the dump that the restore reads.
	// +optional
	ObjectKey string `json:"objectKey,omitempty"`
	// BucketRef is the ObjectStorageConfig that holds the dump.
	// +optional
	BucketRef string `json:"bucketRef,omitempty"`
	// BucketLocation is the storage type, the bucket, the base path, and the
	// endpoint of the ObjectStorageConfig at the start. The restore reads the
	// dump only while the contract still points there.
	// +optional
	BucketLocation string `json:"bucketLocation,omitempty"`
	// Database is the logical database that the restore writes, as it was at
	// the start.
	// +optional
	Database *RecordedDatabase `json:"database,omitempty"`
	// FirstFailedAt is when a dependency of the running restore first stopped
	// resolving. After 10 minutes the restore fails. It clears when the
	// dependency recovers.
	// +optional
	FirstFailedAt *metav1.Time `json:"firstFailedAt,omitempty"`
	// FailureMessage tells why the restore failed. The Ready condition has
	// the same message.
	// +optional
	FailureMessage string `json:"failureMessage,omitempty"`
	// CompletionTime is when the restore reached a final phase.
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
// +kubebuilder:resource:path=databaserestores,shortName=dbrestore
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Backup",type=string,JSONPath=`.spec.source.backupRef.name`
// +kubebuilder:printcolumn:name="Database",type=string,JSONPath=`.spec.databaseConfigRef`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// DatabaseRestore writes one dump back into a logical database. The dump is
// the one of a DatabaseBackup in source.backupRef, or a key in a bucket in
// source.object. It drops every table, view, and sequence that the
// application user owns, then runs pg_restore. It needs a DatabaseConfig and
// an ObjectStorageConfig, and no CamundaCluster.
//
// A restore without a controller owner of the group core.camunda.io holds
// the database while it runs. No CamundaCluster starts on it, and another
// restore of it waits. It does not stop a program that already uses the
// database. Stop those first.
type DatabaseRestore struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec names the database and the dump. It is immutable. A restore runs
	// one time. To try again, create a new resource.
	// +required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec is immutable: a restore runs once, retried by creating a new resource"
	Spec DatabaseRestoreSpec `json:"spec"`

	// status defines the observed state of the restore
	// +optional
	Status DatabaseRestoreStatus `json:"status,omitzero"`
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages conditions on the resource through it.
func (in *DatabaseRestore) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event and
// metric recording.
func (in *DatabaseRestore) GetKind() string { return "DatabaseRestore" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *DatabaseRestore) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// Terminal reports whether the restore reached a phase it never leaves.
func (in *DatabaseRestore) Terminal() bool {
	return in.Status.Phase == DatabaseRestoreCompleted || in.Status.Phase == DatabaseRestoreFailed
}

// +kubebuilder:object:root=true

// DatabaseRestoreList contains a list of DatabaseRestore
type DatabaseRestoreList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []DatabaseRestore `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DatabaseRestore{}, &DatabaseRestoreList{})
}
