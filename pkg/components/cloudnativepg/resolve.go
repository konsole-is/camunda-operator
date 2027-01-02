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

package cloudnativepg

import (
	"cmp"
	"fmt"
	"maps"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

// DefaultImageRepository is the PostgreSQL image repository of a class that
// points to no settings.
const DefaultImageRepository = "ghcr.io/cloudnative-pg/postgresql"

// FirstBackupState controls the immediate run of a new base backup schedule.
type FirstBackupState uint8

const (
	// FirstBackupDefault leaves target selection to CloudNativePG.
	FirstBackupDefault FirstBackupState = iota
	// FirstBackupWaiting keeps the immediate run pending until Barman starts.
	FirstBackupWaiting
	// FirstBackupOnPrimary sends the immediate run to the verified primary.
	FirstBackupOnPrimary
)

// Resolved is everything a server renders from: its spec, the settings of its
// class, and its release, reduced once. Every renderer reads it.
type Resolved struct {
	// Version is the last confirmed PostgreSQL major, or the initial choice before startup.
	Version string
	// ImageRepository is the repository of the PostgreSQL image, without a
	// trailing slash.
	ImageRepository string
	// DatabaseServerConfig is the contract that the server publishes.
	DatabaseServerConfig string
	// Instances is the number of instances, 1 when the server sets none.
	Instances int32
	// Resources are the CPU and memory of each instance, from
	// size.resources.
	Resources *corev1.ResourceRequirements
	// StorageSize is the size of the data volume of each instance.
	StorageSize resource.Quantity
	// StorageClassName is storage.className of the server, else the one of
	// the settings. Nil means the default StorageClass.
	StorageClassName *string
	// WALStorageSize is the size of the write-ahead log volume. Nil means no
	// such volume.
	WALStorageSize *resource.Quantity
	// ServiceAccountName is identity.serviceAccountName, else
	// <server name>-postgres.
	ServiceAccountName string
	// ServiceAccountAnnotations are identity.serviceAccountAnnotations.
	ServiceAccountAnnotations map[string]string
	// Scheduling holds the scheduling constraints of the instance pods.
	Scheduling *v1.SchedulingSpec
	// PodLabels and PodAnnotations are set on the instance pods.
	PodLabels, PodAnnotations map[string]string
	// PodMonitor configures the PodMonitor over the instance pods.
	PodMonitor *v1.PodMonitorSpec
	// Archive is the continuous archive. It is set only for a server with
	// pitr and backupStorage.
	Archive *Archive
	// FirstBackup returns to the default once CloudNativePG creates the first Backup.
	FirstBackup FirstBackupState
	// Suspend stops the instances and keeps their volumes.
	Suspend bool
	// Parameters are the PostgreSQL parameters that the cluster carries: the
	// ones of the settings with the ones of the server over them, without the
	// names of RefusedParameters and NotAppliedParameters.
	Parameters map[string]string
	// RefusedParameters holds each parameter name that the cluster does not
	// carry, with the cause, for ParametersReady.
	RefusedParameters map[string]string
	// NotAppliedParameters holds each parameter name that the cluster does not
	// carry because PostgreSQL did not apply its value, with the cause, for
	// ParametersReady. Resolve leaves it empty.
	NotAppliedParameters map[string]string
	// RestartParameters holds each parameter of Parameters whose value
	// PostgreSQL takes only at its next start, with that value, for
	// ParametersReady. Resolve leaves it empty.
	RestartParameters map[string]string
}

// The causes of RefusedParameters for a parameter that the server never gives
// to its provider.
const (
	invalidParameterNameCause  = "the name is not a PostgreSQL parameter name: " + v1.PostgresParameterNameMessage
	deniedParameterCause       = "the operator or the provider sets this parameter itself"
	invalidParameterValueCause = "the value holds a control character, such as a line break, or a backslash"
)

// Archive is the continuous archive a server asks for.
type Archive struct {
	// ObjectStorageRef names the ObjectStorageConfig of the bucket.
	ObjectStorageRef string
	// RetentionPeriodDays is how far into the past a restore can reach.
	RetentionPeriodDays int32
	// BaseBackupSchedule is when the server takes a base backup.
	BaseBackupSchedule string
}

// Resolve reduces server, the settings of its class, and its release to the
// values that the server renders from. Nil settings or a nil release are
// empty. The result shares no memory with settings. The last confirmed major
// wins over the initial choice. A saved major makes spec.version and the
// release irrelevant to version selection.
//
// A server that the class cannot serve returns a *conditions.PreCheckFailure:
// reason v1.ReasonSizeFormMissing without size.resources,
// v1.ReasonStorageSizeMissing without storage.size,
// v1.ReasonBackupStorageMissing with pitr and no backupStorage, and
// v1.ReasonInvalidReference without a version, and
// v1.ReasonUnsupportedVersion with a version below
// camundaversion.LowestPostgresMajor.
func Resolve(
	server *v1.DatabaseServer,
	settings *providersv1.CloudNativePGSettingsSpec,
	release *v1.ReleaseDatabaseServerSpec,
) (Resolved, error) {
	spec := server.Spec
	if settings == nil {
		settings = &providersv1.CloudNativePGSettingsSpec{}
	}
	settings = settings.DeepCopy()

	if spec.Size == nil || spec.Size.Resources == nil {
		return Resolved{}, &conditions.PreCheckFailure{
			Reason:  v1.ReasonSizeFormMissing,
			Message: "the class " + spec.Class + " reads size.resources, and the server sets none",
		}
	}

	if spec.Storage == nil || spec.Storage.Size == nil {
		return Resolved{}, &conditions.PreCheckFailure{
			Reason: v1.ReasonStorageSizeMissing,
			Message: "the class " + spec.Class + " needs spec.storage.size for the data volume of each " +
				"instance, and the server sets none",
		}
	}

	if spec.PITR != nil && spec.BackupStorage == nil {
		return Resolved{}, &conditions.PreCheckFailure{
			Reason: v1.ReasonBackupStorageMissing,
			Message: "the class " + spec.Class + " keeps the archive of pitr in a bucket, and the server " +
				"sets no backupStorage.objectStorageRef",
		}
	}

	version := cmp.Or(server.Status.Version, server.Status.InitialVersion, spec.Version)
	if version == "" && release != nil {
		version = release.Version
	}
	if failure := checkVersion(version); failure != nil {
		return Resolved{}, failure
	}

	resolved := Resolved{
		Version:              strings.TrimLeft(version, "0"),
		ImageRepository:      strings.TrimSuffix(settings.ImageRepository, "/"),
		DatabaseServerConfig: spec.DatabaseServerConfig,
		Instances:            1,
		Resources:            serversize.Requirements(spec.Size.Resources),
		StorageSize:          spec.Storage.Size.DeepCopy(),
		StorageClassName:     settings.StorageClassName,
		WALStorageSize:       settings.WALStorageSize,
		ServiceAccountName:   ServiceAccountName(server),
		Scheduling:           settings.Scheduling,
		PodLabels:            settings.PodLabels,
		PodAnnotations:       settings.PodAnnotations,
		Suspend:              spec.Suspend,
	}
	resolved.Parameters, resolved.RefusedParameters = mergeParameters(settings.Parameters, spec.Parameters)
	if resolved.ImageRepository == "" {
		resolved.ImageRepository = DefaultImageRepository
	}
	if spec.Instances != nil {
		resolved.Instances = *spec.Instances
	}
	if spec.Storage.ClassName != nil {
		resolved.StorageClassName = new(*spec.Storage.ClassName)
	}
	if identity := spec.Identity; identity != nil {
		resolved.ServiceAccountAnnotations = maps.Clone(identity.ServiceAccountAnnotations)
	}
	if settings.Monitoring != nil {
		resolved.PodMonitor = settings.Monitoring.PodMonitor
	}
	if spec.PITR != nil {
		resolved.Archive = &Archive{
			ObjectStorageRef:    spec.BackupStorage.ObjectStorageRef,
			RetentionPeriodDays: spec.PITR.RetentionDays,
			BaseBackupSchedule:  DefaultBaseBackupSchedule,
		}
		if settings.Archive != nil && settings.Archive.BaseBackupSchedule != "" {
			resolved.Archive.BaseBackupSchedule = settings.Archive.BaseBackupSchedule
		}
	}

	return resolved, nil
}

// mergeParameters returns the parameters of server over the defaults of the
// class, key by key, and the names that it leaves out with their causes. It
// checks the value that wins for each name, so a valid value of the server
// replaces a refused default of the same name.
//
// The CRDs cannot check names and values, so this is where a name like
// "wal_level " or a value with a line break stops. CloudNativePG writes both
// into the configuration file of PostgreSQL, where they can write a line of
// their own, and PostgreSQL reads "PORT" as port.
func mergeParameters(defaults, server map[string]string) (map[string]string, map[string]string) {
	merged := maps.Clone(defaults)
	if merged == nil {
		merged = map[string]string{}
	}
	maps.Copy(merged, server)

	refused := map[string]string{}
	for name, value := range merged {
		if cause := parameterCause(name, value); cause != "" {
			refused[name] = cause
			delete(merged, name)
		}
	}

	if len(merged) == 0 {
		merged = nil
	}
	if len(refused) == 0 {
		refused = nil
	}

	return merged, refused
}

// parameterCause returns why a parameter cannot reach the provider, or the
// empty string when it can.
func parameterCause(name, value string) string {
	switch {
	case !v1.ValidPostgresParameterName(name):
		return invalidParameterNameCause
	case v1.DeniedPostgresParameter(name):
		return deniedParameterCause
	case !v1.ValidPostgresParameterValue(value):
		return invalidParameterValueCause
	}

	return ""
}

// checkVersion refuses a missing PostgreSQL major with
// v1.ReasonInvalidReference, and one below the lowest floor of the supported
// Camunda minors with v1.ReasonUnsupportedVersion. A server can serve clusters
// of each minor, and a cluster checks the floor of its own minor. Any later
// major passes: Camunda adds a major to its policy before the operator hears
// about it, and a server the user runs on purpose must not be held back by a
// number of the operator
// (https://docs.camunda.io/docs/self-managed/concepts/databases/relational-db/rdbms-support-policy/).
func checkVersion(version string) *conditions.PreCheckFailure {
	if version == "" {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: "the server sets no version, and its release gives none",
		}
	}

	floor := camundaversion.LowestPostgresMajor()
	if !floor.AllowsVersion(version) {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonUnsupportedVersion,
			Message: fmt.Sprintf("Camunda needs PostgreSQL %d or later: the server version is %s", floor, version),
		}
	}

	return nil
}
