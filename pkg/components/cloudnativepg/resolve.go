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
	"fmt"
	"maps"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// MinimumPostgresMajor is the oldest PostgreSQL major that Camunda 8.9
// supports as secondary storage. Camunda calls it deprecated and supports it
// until the vendor ends support
// (https://docs.camunda.io/docs/self-managed/concepts/databases/relational-db/rdbms-support-policy/).
const MinimumPostgresMajor = 14

// DefaultImageRepository is the PostgreSQL image repository of a class that
// points to no settings.
const DefaultImageRepository = "ghcr.io/cloudnative-pg/postgresql"

// Resolved is everything a server renders from: its spec, the settings of its
// class, and its release, reduced once. Every renderer reads it.
type Resolved struct {
	// Version is the PostgreSQL major version: the one of the server, else
	// the one of the release.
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
	// Suspend stops the instances and keeps their volumes.
	Suspend bool
	// Parameters are the PostgreSQL parameters that the cluster carries: the
	// ones of the settings with the ones of the server over them, without the
	// names of RefusedParameters.
	Parameters map[string]string
	// RefusedParameters holds each parameter name that the cluster does not
	// carry, with the cause, for ParametersReady.
	RefusedParameters map[string]string
}

// upperCaseParameterCause is the cause of RefusedParameters for a name with
// an upper-case letter.
const upperCaseParameterCause = "the name has an upper-case letter, " +
	"and the server takes parameter names in lower case only"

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
// empty. The result shares no memory with settings.
//
// A server that the class cannot serve returns a *conditions.PreCheckFailure:
// reason v1.ReasonSizeFormMissing without size.resources,
// v1.ReasonStorageSizeMissing without storage.size,
// v1.ReasonBackupStorageMissing with pitr and no backupStorage, and
// v1.ReasonInvalidReference without a version, or with a version below
// MinimumPostgresMajor.
func Resolve(
	server *v1.DatabaseServer,
	settings *providersv1.CloudNativePGSettingsSpec,
	release *v1.CamundaReleaseSpec,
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

	version := spec.Version
	if version == "" && release != nil && release.DatabaseServer != nil {
		version = release.DatabaseServer.Version
	}
	if err := checkVersion(version); err != nil {
		return Resolved{}, &conditions.PreCheckFailure{Reason: v1.ReasonInvalidReference, Message: err.Error()}
	}

	resolved := Resolved{
		Version:              version,
		ImageRepository:      strings.TrimSuffix(settings.ImageRepository, "/"),
		DatabaseServerConfig: spec.DatabaseServerConfig,
		Instances:            1,
		Resources:            resourceRequirements(spec.Size.Resources),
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
// class, key by key, and the names that it leaves out with their causes.
//
// PostgreSQL reads a name in any case, and the rule of the API compares exact
// names. A name with an upper-case letter can therefore pass that rule as PORT,
// so it never reaches the provider.
func mergeParameters(defaults, server map[string]string) (map[string]string, map[string]string) {
	var merged, refused map[string]string
	for _, layer := range []map[string]string{defaults, server} {
		for name, value := range layer {
			if strings.ToLower(name) != name {
				if refused == nil {
					refused = map[string]string{}
				}
				refused[name] = upperCaseParameterCause
				continue
			}
			if merged == nil {
				merged = map[string]string{}
			}
			merged[name] = value
		}
	}

	return merged, refused
}

// resourceRequirements maps size.resources to the resources of a container.
func resourceRequirements(size *v1.DatabaseServerResources) *corev1.ResourceRequirements {
	return &corev1.ResourceRequirements{
		Requests: resourceList(size.Requests),
		Limits:   resourceList(size.Limits),
	}
}

// resourceList returns the CPU and memory of amounts, or nil when it sets
// neither.
func resourceList(amounts *v1.CPUAndMemory) corev1.ResourceList {
	if amounts == nil || (amounts.CPU == nil && amounts.Memory == nil) {
		return nil
	}

	list := corev1.ResourceList{}
	if amounts.CPU != nil {
		list[corev1.ResourceCPU] = amounts.CPU.DeepCopy()
	}
	if amounts.Memory != nil {
		list[corev1.ResourceMemory] = amounts.Memory.DeepCopy()
	}

	return list
}

// checkVersion rejects a missing PostgreSQL major and one below the Camunda
// 8.9 floor. Any later major passes: Camunda adds a major to its policy before
// the operator hears about it, and a server the user runs on purpose must not
// be held back by a number in this file.
func checkVersion(version string) error {
	if version == "" {
		return fmt.Errorf("the server sets no version, and its release gives none")
	}

	major, err := strconv.Atoi(version)
	if err != nil || major < MinimumPostgresMajor {
		return fmt.Errorf(
			"version %q is not supported: Camunda 8.9 requires PostgreSQL %d or later",
			version, MinimumPostgresMajor,
		)
	}

	return nil
}
