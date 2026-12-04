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

package camundacluster

import (
	"slices"
	"strconv"
	"time"

	"github.com/sourcehawk/operator-component-framework/pkg/mutation/editors"
	"github.com/sourcehawk/operator-component-framework/pkg/mutation/selectors"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives"
	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
)

// SecretsMountPath is the directory of the file secret store: every key of
// every Secret of spec.secrets.store.file is one file in it. It is a
// subdirectory of /etc/camunda/secrets, so that each physical tenant of a
// later Camunda release can get a directory of its own next to it.
const SecretsMountPath = "/etc/camunda/secrets/default"

const (
	// secretsSince is the version constraint of spec.secrets, in the syntax
	// of camundaversion.Gate: Camunda 8.10 and later have the secret store.
	secretsSince = ">= 8.10.0-0"
	// secretsVolumeName is the projected volume of the file secret store.
	secretsVolumeName = "camunda-secrets"
)

// secretsMutation configures the secret store of spec.secrets on a process
// of Camunda 8.10 or later: the environment of the store and, for a file
// store, the read-only mount of its Secrets. A name that the extraEnv of the
// process sets keeps the value of that entry, as in render.
func secretsMutation(in Input, p Process) workloadMutation {
	secrets := in.Effective.Secrets

	return workloadMutation{
		Name:    MutationSecrets,
		Feature: camundaversion.Gate(in.Effective.Version, secretsSince).When(usesSecretStore(in, p)),
		Mutate: func(m primitives.WorkloadMutator) error {
			user := userEnv(in, p)
			file := secrets.Store.File

			if file != nil {
				m.EditPodSpec(func(spec *editors.PodSpecEditor) error {
					spec.EnsureVolume(secretsVolume(file))
					return nil
				})
			}

			m.EditContainers(selectors.ContainerNamed(containerName(p)), func(c *editors.ContainerEditor) error {
				for _, e := range secretsEnv(secrets) {
					if !slices.ContainsFunc(user, func(u corev1.EnvVar) bool { return u.Name == e.Name }) {
						c.EnsureEnvVar(e)
					}
				}
				if file != nil {
					ensureVolumeMount(c.Raw(), corev1.VolumeMount{
						Name:      secretsVolumeName,
						MountPath: SecretsMountPath,
						ReadOnly:  true,
					})
				}
				return nil
			})

			return nil
		},
	}
}

// usesSecretStore reports whether process p reads the secret store: the
// cluster sets spec.secrets and p runs the Camunda binary. Every such
// process builds the store when it starts, and the engine and the REST API
// that it hosts resolve secrets from it. The connectors runtime resolves
// them through that REST API.
func usesSecretStore(in Input, p Process) bool {
	return in.Effective.Secrets != nil && p.Component != ComponentConnectors
}

// secretsVolume returns the projected volume that holds every key of the
// Secrets of the file store.
func secretsVolume(file *v1.FileSecretStoreSpec) corev1.Volume {
	sources := make([]corev1.VolumeProjection, 0, len(file.SecretRefs))
	for _, ref := range file.SecretRefs {
		sources = append(sources, corev1.VolumeProjection{Secret: &corev1.SecretProjection{
			LocalObjectReference: corev1.LocalObjectReference{Name: ref.Name},
		}})
	}

	return corev1.Volume{
		Name:         secretsVolumeName,
		VolumeSource: corev1.VolumeSource{Projected: &corev1.ProjectedVolumeSource{Sources: sources}},
	}
}

// secretsEnv returns the environment of the store of secrets under the store
// ID default. A field that the spec leaves out renders no entry, so Camunda
// keeps its default.
func secretsEnv(secrets *v1.SecretsSpec) []corev1.EnvVar {
	var env []corev1.EnvVar
	optional := func(k camundaconfig.Key, value string) {
		if value != "" {
			env = append(env, camundaconfig.Var(k, value))
		}
	}

	switch store := secrets.Store; {
	case store.File != nil:
		env = append(env, camundaconfig.Var(camundaconfig.KeySecretsFilePath, SecretsMountPath))
	case store.AWS != nil:
		aws := store.AWS
		// A store with no key in the environment does not exist for Camunda,
		// so the prefix always renders. Camunda reads an empty prefix as none.
		env = append(env, camundaconfig.Var(camundaconfig.KeySecretsAWSPathPrefix, aws.PathPrefix))
		optional(camundaconfig.KeySecretsAWSRegion, aws.Region)
		optional(camundaconfig.KeySecretsAWSContainerSecretID, aws.ContainerSecretID)
		if batch := aws.Batch; batch != nil {
			if batch.Enabled != nil {
				enabled := strconv.FormatBool(*batch.Enabled)
				env = append(env, camundaconfig.Var(camundaconfig.KeySecretsAWSBatchEnabled, enabled))
			}
			if batch.Size != nil {
				size := strconv.Itoa(int(*batch.Size))
				env = append(env, camundaconfig.Var(camundaconfig.KeySecretsAWSBatchSize, size))
			}
		}
	case store.GCP != nil:
		gcp := store.GCP
		// As for AWS, the prefix declares the store.
		env = append(env, camundaconfig.Var(camundaconfig.KeySecretsGCPPathPrefix, gcp.PathPrefix))
		optional(camundaconfig.KeySecretsGCPProjectID, gcp.ProjectID)
		optional(camundaconfig.KeySecretsGCPEndpoint, gcp.Endpoint)
		optional(camundaconfig.KeySecretsGCPContainerSecretID, gcp.ContainerSecretID)
	}

	if cache := secrets.Cache; cache != nil {
		// Spring reads "20m", not the "20m0s" of time.Duration, and the
		// schema admits whole minutes only.
		if cache.TTL != nil {
			minutes := strconv.FormatInt(int64(cache.TTL.Duration/time.Minute), 10)
			env = append(env, camundaconfig.Var(camundaconfig.KeySecretsCacheTTL, minutes+"m"))
		}
		if cache.MaxSize != nil {
			size := strconv.Itoa(int(*cache.MaxSize))
			env = append(env, camundaconfig.Var(camundaconfig.KeySecretsCacheMaxSize, size))
		}
	}

	return env
}
