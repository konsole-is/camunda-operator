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
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	camundav1 "github.com/konsole-is/camunda-operator/api/v1"
)

// CloudNativePGSettingsSpec defines the settings that the CloudNativePG
// controller applies to each database server of a class that points to
// them.
type CloudNativePGSettingsSpec struct {
	// ImageRepository is the repository of the PostgreSQL image, for example
	// a mirror in an air-gapped cluster. The tag is the major version of the
	// server, so a replacement must publish the same tags.
	// +kubebuilder:default="ghcr.io/cloudnative-pg/postgresql"
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$`
	// +optional
	ImageRepository string `json:"imageRepository,omitempty"`
	// StorageClassName is the StorageClass of the data volumes. A server that
	// names a StorageClass of its own uses that one. When both are unset, the
	// volumes use the default StorageClass of the Kubernetes cluster.
	// +optional
	StorageClassName *string `json:"storageClassName,omitempty"`
	// WALStorageSize puts the write-ahead log of each instance on a separate
	// volume of this size. When unset, the log stays on the data volume.
	// +optional
	WALStorageSize *resource.Quantity `json:"walStorageSize,omitempty"`
	// Scheduling holds the scheduling constraints of the instance pods.
	// +optional
	Scheduling *camundav1.SchedulingSpec `json:"scheduling,omitempty"`
	// PodLabels are extra labels applied to the instance pods.
	// +optional
	PodLabels map[string]string `json:"podLabels,omitempty"`
	// PodAnnotations are extra annotations applied to the instance pods.
	// +optional
	PodAnnotations map[string]string `json:"podAnnotations,omitempty"`
	// Monitoring configures the Prometheus scraping integration.
	// +optional
	Monitoring *CloudNativePGMonitoring `json:"monitoring,omitempty"`
	// Archive configures the continuous archive of a server that asks for
	// point-in-time recovery.
	// +kubebuilder:default={}
	// +optional
	Archive *CloudNativePGArchive `json:"archive,omitempty"`
	// Parameters are the default PostgreSQL parameters of each server, by
	// name. A server that sets a parameter of the same name in spec.parameters
	// uses its own value. The API server refuses the same names as on a
	// DatabaseServer.
	//
	// Each server also refuses the names and values that a DatabaseServer
	// describes, and CloudNativePG refuses some more. ParametersReady on each
	// server reports them, and the other parameters still apply. A change of
	// some parameters restarts the instances of each server.
	// +kubebuilder:validation:MaxProperties=64
	// +kubebuilder:validation:XValidation:rule="!self.exists(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))",messageExpression="'parameter ' + self.filter(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))[0] + ' belongs to the operator or the provider and cannot be set'"
	// +optional
	Parameters map[string]string `json:"parameters,omitempty"`
}

// CloudNativePGMonitoring groups the Prometheus scraping integration of the
// servers.
type CloudNativePGMonitoring struct {
	// PodMonitor configures the Prometheus PodMonitor over the instance pods.
	// +optional
	PodMonitor *camundav1.PodMonitorSpec `json:"podMonitor,omitempty"`
}

// CloudNativePGArchive configures the continuous archive of the servers.
type CloudNativePGArchive struct {
	// BaseBackupSchedule is when the server takes a base backup. It is the
	// six-field cron of CloudNativePG (seconds first, in UTC), or one of the
	// descriptors @yearly, @annually, @monthly, @weekly, @daily, @midnight,
	// @hourly and @every. The first base backup runs on the primary as soon
	// as the primary is healthy and Barman is ready, whatever the schedule
	// says. Recovery from the archive requires that backup to complete.
	//
	// The API server refuses the five-field cron of a Kubernetes CronJob.
	// CloudNativePG reads the first field as seconds, so a five-field value
	// runs at a different time than intended.
	//
	// Each field has the bounds that CloudNativePG accepts. Seconds and
	// minutes take 0-59, and hours take 0-23. The day of the month takes
	// 1-31, and the month takes 1-12 or JAN-DEC. The day of the week takes
	// 0-6 or SUN-SAT. The schema cannot find a range whose first value is
	// above its second, such as FRI-MON. The operator refuses such a range:
	// each class that points to these settings reports Accepted False with
	// the reason InvalidParameters.
	//
	// A step has at most three digits. An @every number has at most six
	// digits on each side of the point. These limits are stricter than the
	// parser of CloudNativePG. That parser accepts a longer number, then
	// overflows and stops taking base backups.
	// +kubebuilder:validation:Pattern=`^(\s*([*?]|[0-5]?\d(-[0-5]?\d)?)(/[1-9]\d{0,2})?(,([*?]|[0-5]?\d(-[0-5]?\d)?)(/[1-9]\d{0,2})?)*\s+([*?]|[0-5]?\d(-[0-5]?\d)?)(/[1-9]\d{0,2})?(,([*?]|[0-5]?\d(-[0-5]?\d)?)(/[1-9]\d{0,2})?)*\s+([*?]|([01]?\d|2[0-3])(-([01]?\d|2[0-3]))?)(/[1-9]\d{0,2})?(,([*?]|([01]?\d|2[0-3])(-([01]?\d|2[0-3]))?)(/[1-9]\d{0,2})?)*\s+([*?]|([1-9]|[12]\d|3[01])(-([1-9]|[12]\d|3[01]))?)(/[1-9]\d{0,2})?(,([*?]|([1-9]|[12]\d|3[01])(-([1-9]|[12]\d|3[01]))?)(/[1-9]\d{0,2})?)*\s+([*?]|([1-9]|1[0-2]|[Jj]([Aa][Nn]|[Uu][LlNn])|[Ff][Ee][Bb]|[Mm][Aa][RrYy]|[Aa]([Pp][Rr]|[Uu][Gg])|[Ss][Ee][Pp]|[Oo][Cc][Tt]|[Nn][Oo][Vv]|[Dd][Ee][Cc])(-([1-9]|1[0-2]|[Jj]([Aa][Nn]|[Uu][LlNn])|[Ff][Ee][Bb]|[Mm][Aa][RrYy]|[Aa]([Pp][Rr]|[Uu][Gg])|[Ss][Ee][Pp]|[Oo][Cc][Tt]|[Nn][Oo][Vv]|[Dd][Ee][Cc]))?)(/[1-9]\d{0,2})?(,([*?]|([1-9]|1[0-2]|[Jj]([Aa][Nn]|[Uu][LlNn])|[Ff][Ee][Bb]|[Mm][Aa][RrYy]|[Aa]([Pp][Rr]|[Uu][Gg])|[Ss][Ee][Pp]|[Oo][Cc][Tt]|[Nn][Oo][Vv]|[Dd][Ee][Cc])(-([1-9]|1[0-2]|[Jj]([Aa][Nn]|[Uu][LlNn])|[Ff][Ee][Bb]|[Mm][Aa][RrYy]|[Aa]([Pp][Rr]|[Uu][Gg])|[Ss][Ee][Pp]|[Oo][Cc][Tt]|[Nn][Oo][Vv]|[Dd][Ee][Cc]))?)(/[1-9]\d{0,2})?)*\s+([*?]|([0-6]|[Ss]([Uu][Nn]|[Aa][Tt])|[Mm][Oo][Nn]|[Tt]([Uu][Ee]|[Hh][Uu])|[Ww][Ee][Dd]|[Ff][Rr][Ii])(-([0-6]|[Ss]([Uu][Nn]|[Aa][Tt])|[Mm][Oo][Nn]|[Tt]([Uu][Ee]|[Hh][Uu])|[Ww][Ee][Dd]|[Ff][Rr][Ii]))?)(/[1-9]\d{0,2})?(,([*?]|([0-6]|[Ss]([Uu][Nn]|[Aa][Tt])|[Mm][Oo][Nn]|[Tt]([Uu][Ee]|[Hh][Uu])|[Ww][Ee][Dd]|[Ff][Rr][Ii])(-([0-6]|[Ss]([Uu][Nn]|[Aa][Tt])|[Mm][Oo][Nn]|[Tt]([Uu][Ee]|[Hh][Uu])|[Ww][Ee][Dd]|[Ff][Rr][Ii]))?)(/[1-9]\d{0,2})?)*\s*|@((year|annual|month|week|dai|hour)ly|midnight|every (\d{1,6}(\.\d{1,6})?[hms])+))$`
	// +kubebuilder:default="0 0 2 * * *"
	// +optional
	BaseBackupSchedule string `json:"baseBackupSchedule,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// CloudNativePGSettings is a cluster-scoped kind that holds the settings of
// the CloudNativePG controller. A DatabaseServerClass points to it with
// parametersRef. It has no status. A change reaches each server of each class
// that points to it at the next reconcile of the server. The operator creates
// the settings default at its start when they do not exist.
type CloudNativePGSettings struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the settings of CloudNativePGSettings
	// +required
	Spec CloudNativePGSettingsSpec `json:"spec"`
}

// +kubebuilder:object:root=true

// CloudNativePGSettingsList contains a list of CloudNativePGSettings
type CloudNativePGSettingsList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []CloudNativePGSettings `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CloudNativePGSettings{}, &CloudNativePGSettingsList{})
}
