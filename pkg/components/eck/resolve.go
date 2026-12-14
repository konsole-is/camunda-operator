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

package eck

import (
	"fmt"
	"maps"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

// Resolved is everything a server renders from: its spec, the settings of its
// class, and its release, reduced once. Every renderer reads it.
type Resolved struct {
	// Version is the version of the engine: the one of the server, else the
	// one of the release.
	Version string
	// Engine is the search engine of the server.
	Engine v1.SearchEngine
	// SearchConfig is the contract that the server publishes.
	SearchConfig string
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
	// ServiceAccountName is the name that ServiceAccountName returns.
	ServiceAccountName string
	// ServiceAccountAnnotations are identity.serviceAccountAnnotations.
	ServiceAccountAnnotations map[string]string
	// Scheduling holds the scheduling constraints of the Elasticsearch pods.
	Scheduling *v1.SchedulingSpec
	// PodLabels and PodAnnotations are set on the Elasticsearch pods.
	PodLabels, PodAnnotations map[string]string
	// Monitoring configures the exporter and its ServiceMonitor.
	Monitoring *providersv1.MonitoringSpec
	// ExtraEnv and ExtraEnvFrom are added to every Elasticsearch node.
	ExtraEnv     []corev1.EnvVar
	ExtraEnvFrom []corev1.EnvFromSource
	// SecureSettings are the Secrets that ECK loads into the keystore of
	// every node, besides the entries of the bucket.
	SecureSettings []providersv1.SecureSettingsSource
	// RetentionPolicy says what happens to the data volumes when the server
	// is deleted.
	RetentionPolicy *v1.PersistentVolumeClaimRetentionPolicy
	// BackupStorageRef names the ObjectStorageConfig of the snapshot bucket,
	// or is empty when the server sets no backupStorage.
	BackupStorageRef string
	// Suspend stops the instances and keeps their volumes.
	Suspend bool
}

// Resolve reduces server, the settings of its class, and its release to the
// values that the server renders from. Nil settings or a nil release are
// empty. The result shares no memory with server, settings, or release.
//
// A server that the class cannot serve returns a *conditions.PreCheckFailure:
// the failure of CheckEngine, reason v1.ReasonSizeFormMissing without
// size.resources, v1.ReasonStorageSizeMissing without storage.size,
// v1.ReasonInvalidReference without a version from the server or the
// release, and v1.ReasonUnsupportedVersion with a version below the lowest
// floor of the supported Camunda minors.
func Resolve(
	server *v1.SearchServer,
	settings *providersv1.ECKSettingsSpec,
	release *v1.CamundaRelease,
) (Resolved, error) {
	spec := server.Spec
	if settings == nil {
		settings = &providersv1.ECKSettingsSpec{}
	}
	settings = settings.DeepCopy()

	if failure := CheckEngine(spec); failure != nil {
		return Resolved{}, failure
	}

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

	version, err := resolveVersion(spec, release)
	if err != nil {
		return Resolved{}, err
	}

	resolved := Resolved{
		Version:            version,
		Engine:             spec.Engine,
		SearchConfig:       spec.SearchConfig,
		Instances:          1,
		Resources:          serversize.Requirements(spec.Size.Resources),
		StorageSize:        spec.Storage.Size.DeepCopy(),
		StorageClassName:   settings.StorageClassName,
		ServiceAccountName: ServiceAccountName(server),
		Scheduling:         settings.Scheduling,
		PodLabels:          settings.PodLabels,
		PodAnnotations:     settings.PodAnnotations,
		Monitoring:         settings.Monitoring,
		ExtraEnv:           settings.ExtraEnv,
		ExtraEnvFrom:       settings.ExtraEnvFrom,
		SecureSettings:     settings.SecureSettings,
		RetentionPolicy:    settings.PersistentVolumeClaimRetentionPolicy,
		Suspend:            spec.Suspend,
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
	if spec.BackupStorage != nil {
		resolved.BackupStorageRef = spec.BackupStorage.ObjectStorageRef
	}

	return resolved, nil
}

// resolveVersion returns the version of the server, else the one that the
// release gives its engine, and refuses a missing version with
// v1.ReasonInvalidReference and one below the lowest floor with
// v1.ReasonUnsupportedVersion. A server can serve clusters of each supported
// minor, and a cluster checks the floor of its own minor.
func resolveVersion(spec v1.SearchServerSpec, release *v1.CamundaRelease) (string, error) {
	engine, err := searchengine.For(spec.Engine)
	if err != nil {
		return "", fmt.Errorf("resolving the version: %w", err)
	}

	version := spec.Version
	if version == "" {
		version = release.SearchServerVersion(spec.Engine)
	}

	if version == "" {
		message := "the server sets no version for the engine " + string(spec.Engine) + " and names no releaseRef"
		if release != nil {
			message = fmt.Sprintf(
				"CamundaRelease %q has no version for the engine %s, and the server sets none",
				spec.ReleaseRef, spec.Engine,
			)
		}

		return "", &conditions.PreCheckFailure{Reason: v1.ReasonInvalidReference, Message: message}
	}

	if !engine.AllowsLowestVersion(version) {
		return "", &conditions.PreCheckFailure{
			Reason:  v1.ReasonUnsupportedVersion,
			Message: "Camunda needs " + engine.LowestFloorText() + ": the server version is " + version,
		}
	}

	return version, nil
}
