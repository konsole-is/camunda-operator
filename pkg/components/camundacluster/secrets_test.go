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
	"testing"
	"time"

	"github.com/sourcehawk/operator-component-framework/pkg/primitives/statefulset"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The environment variables of the secret store, as Camunda binds them.
const (
	envSecretsFilePath         = "CAMUNDA_SECRETS_STORES_FILE_DEFAULT_PATH"
	envSecretsAWSRegion        = "CAMUNDA_SECRETS_STORES_AWS_DEFAULT_REGION"
	envSecretsAWSPathPrefix    = "CAMUNDA_SECRETS_STORES_AWS_DEFAULT_PATHPREFIX"
	envSecretsAWSBatchEnabled  = "CAMUNDA_SECRETS_STORES_AWS_DEFAULT_BATCHENABLED"
	envSecretsAWSBatchSize     = "CAMUNDA_SECRETS_STORES_AWS_DEFAULT_BATCHSIZE"
	envSecretsAWSContainerID   = "CAMUNDA_SECRETS_STORES_AWS_DEFAULT_CONTAINERSECRETID"
	envSecretsGCPProjectID     = "CAMUNDA_SECRETS_STORES_GCP_DEFAULT_PROJECTID"
	envSecretsGCPPathPrefix    = "CAMUNDA_SECRETS_STORES_GCP_DEFAULT_PATHPREFIX"
	envSecretsGCPEndpoint      = "CAMUNDA_SECRETS_STORES_GCP_DEFAULT_ENDPOINT"
	envSecretsGCPContainerID   = "CAMUNDA_SECRETS_STORES_GCP_DEFAULT_CONTAINERSECRETID"
	envSecretsCacheTTL         = "CAMUNDA_SECRETS_CACHE_TTL"
	envSecretsCacheMaxSize     = "CAMUNDA_SECRETS_CACHE_MAXSIZE"
	secretsTestVolumeName      = "camunda-secrets"
	secretsTestFileStoreFolder = "/etc/camunda/secrets/default"
)

// secretsInput is the minimal cluster at the given version with the given
// secrets block.
func secretsInput(t *testing.T, version string, secrets *v1.SecretsSpec) Input {
	t.Helper()
	return newInput(t, func(in *Input) {
		in.Cluster.Spec.Version = version
		in.Cluster.Spec.Secrets = secrets
		in.Effective = NewEffective(in.Cluster.Spec)
	})
}

// processTemplates returns the previewed pod template of every enabled
// process, by component.
func processTemplates(t *testing.T, in Input) map[string]corev1.PodTemplateSpec {
	t.Helper()

	comps, err := Build(in)
	require.NoError(t, err)

	templates := map[string]corev1.PodTemplateSpec{}
	for _, pc := range comps {
		if pc.Process.Enabled {
			templates[pc.Process.Component] = previewedPodTemplate(t, previewObjects(t, pc.Component))
		}
	}
	return templates
}

// secretsVolumeOf returns the volume of the file secret store in the pod spec.
func secretsVolumeOf(spec corev1.PodSpec) (corev1.Volume, bool) {
	for _, v := range spec.Volumes {
		if v.Name == secretsTestVolumeName {
			return v, true
		}
	}
	return corev1.Volume{}, false
}

// Every process except connectors reads the file store: one projected source
// per Secret, mounted read only, and the path of the store in the
// environment. Camunda reads the files on each call, so the cache settings
// travel with it and nothing else is needed.
func TestSecretsFileStoreReachesEveryProcessButConnectors(t *testing.T) {
	t.Parallel()

	templates := processTemplates(t, fixtureSecretsFile(t))

	for _, component := range []string{
		ComponentZeebe, ComponentGateway, ComponentOperate, ComponentTasklist, ComponentAdmin,
	} {
		template, ok := templates[component]
		require.True(t, ok, component)

		volume, ok := secretsVolumeOf(template.Spec)
		require.True(t, ok, "%s: no secrets volume", component)
		require.NotNil(t, volume.Projected, component)
		var names []string
		for _, source := range volume.Projected.Sources {
			require.NotNil(t, source.Secret, component)
			names = append(names, source.Secret.Name)
		}
		assert.Equal(t, []string{"process-secrets", "partner-api-keys"}, names, component)

		c := template.Spec.Containers[0]
		mount := corev1.VolumeMount{Name: secretsTestVolumeName, MountPath: secretsTestFileStoreFolder, ReadOnly: true}
		assert.Contains(t, c.VolumeMounts, mount, component)
		assertEnv(t, c.Env, envSecretsFilePath, secretsTestFileStoreFolder)
		assertEnv(t, c.Env, envSecretsCacheTTL, "5m")
		assertEnv(t, c.Env, envSecretsCacheMaxSize, "500")
	}

	connectors, ok := templates[ComponentConnectors]
	require.True(t, ok)
	_, ok = secretsVolumeOf(connectors.Spec)
	assert.False(t, ok, "connectors get no secrets volume")
	assertNoEnv(t, connectors.Spec.Containers[0].Env, envSecretsFilePath)
	assertNoEnv(t, connectors.Spec.Containers[0].Env, envSecretsCacheTTL)
}

func TestSecretsAWSStore(t *testing.T) {
	t.Parallel()

	template := processTemplates(t, fixtureSecretsAWS(t))[ComponentZeebe]
	env := template.Spec.Containers[0].Env

	assertEnv(t, env, envSecretsAWSRegion, "eu-west-1")
	assertEnv(t, env, envSecretsAWSPathPrefix, "camunda/my-cluster/")
	assertEnv(t, env, envSecretsAWSBatchEnabled, "true")
	assertEnv(t, env, envSecretsAWSBatchSize, "10")
	assertNoEnv(t, env, envSecretsAWSContainerID)
	assertNoEnv(t, env, envSecretsFilePath)
	assertNoEnv(t, env, envSecretsCacheTTL)
	assertNoEnv(t, env, envSecretsCacheMaxSize)
	_, ok := secretsVolumeOf(template.Spec)
	assert.False(t, ok, "an AWS store mounts no volume")
}

// Camunda keeps its own defaults for every setting that the spec leaves out.
func TestSecretsAWSStoreRendersOnlyWhatIsSet(t *testing.T) {
	t.Parallel()

	in := secretsInput(t, "8.10.13", &v1.SecretsSpec{Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{
		Region:            "eu-west-1",
		ContainerSecretID: "app-config",
		Batch:             &v1.SecretStoreBatchSpec{Enabled: new(false)},
	}}})
	env := processTemplates(t, in)[ComponentZeebe].Spec.Containers[0].Env

	assertEnv(t, env, envSecretsAWSRegion, "eu-west-1")
	assertEnv(t, env, envSecretsAWSContainerID, "app-config")
	assertEnv(t, env, envSecretsAWSBatchEnabled, "false")
	assertNoEnv(t, env, envSecretsAWSBatchSize)
	assertEnv(t, env, envSecretsAWSPathPrefix, "")
}

// Camunda finds the region and the project on a workload with a cloud
// identity. A store with nothing else set still exists for Camunda, because
// its empty path prefix declares it.
func TestSecretsCloudStoresWithoutRegionOrProject(t *testing.T) {
	t.Parallel()

	aws := secretsInput(t, "8.10.13", &v1.SecretsSpec{Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{}}})
	env := processTemplates(t, aws)[ComponentZeebe].Spec.Containers[0].Env
	assertNoEnv(t, env, envSecretsAWSRegion)
	assertEnv(t, env, envSecretsAWSPathPrefix, "")

	gcp := secretsInput(t, "8.10.13", &v1.SecretsSpec{Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{}}})
	env = processTemplates(t, gcp)[ComponentZeebe].Spec.Containers[0].Env
	assertNoEnv(t, env, envSecretsGCPProjectID)
	assertEnv(t, env, envSecretsGCPPathPrefix, "")
}

func TestSecretsGCPStore(t *testing.T) {
	t.Parallel()

	in := secretsInput(t, "8.10.13", &v1.SecretsSpec{
		Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{
			ProjectID:         "my-project",
			PathPrefix:        "camunda-",
			Endpoint:          "secretmanager.europe-west1.rep.googleapis.com:443",
			ContainerSecretID: "app-config",
		}},
		Cache: &v1.SecretCacheSpec{TTL: &metav1.Duration{Duration: 20 * time.Minute}},
	})
	template := processTemplates(t, in)[ComponentZeebe]
	env := template.Spec.Containers[0].Env

	assertEnv(t, env, envSecretsGCPProjectID, "my-project")
	assertEnv(t, env, envSecretsGCPPathPrefix, "camunda-")
	assertEnv(t, env, envSecretsGCPEndpoint, "secretmanager.europe-west1.rep.googleapis.com:443")
	assertEnv(t, env, envSecretsGCPContainerID, "app-config")
	assertEnv(t, env, envSecretsCacheTTL, "20m")
	assertNoEnv(t, env, envSecretsCacheMaxSize)
	assertNoEnv(t, env, envSecretsAWSRegion)
	_, ok := secretsVolumeOf(template.Spec)
	assert.False(t, ok, "a GCP store mounts no volume")
}

// The framework replays the mutations onto the object of the previous pass,
// so each pass must leave one volume, one mount, and one entry of each name.
func TestSecretsMutationIsIdempotent(t *testing.T) {
	t.Parallel()

	in := fixtureSecretsFile(t)
	p := process(t, in, ComponentZeebe)

	resource, err := statefulset.NewBuilder(zeebeStatefulSet(in, p)).
		WithMutation(statefulSetMutations(in, p)...).
		Build()
	require.NoError(t, err)

	for pass := 1; pass <= 3; pass++ {
		object, err := resource.Object()
		require.NoError(t, err)
		require.NoError(t, resource.Mutate(object))

		pod := object.(*appsv1.StatefulSet).Spec.Template.Spec
		assert.Equal(t, 1, countVolumes(pod, secretsTestVolumeName), "pass %d: volumes", pass)
		assert.Equal(t, 1, countMounts(pod.Containers[0], secretsTestVolumeName), "pass %d: mounts", pass)
		for _, name := range []string{envSecretsFilePath, envSecretsCacheTTL, envSecretsCacheMaxSize} {
			count := 0
			for _, e := range pod.Containers[0].Env {
				if e.Name == name {
					count++
				}
			}
			assert.Equal(t, 1, count, "pass %d: %s", pass, name)
		}
	}
}

// Camunda 8.9 has no secret store. The controller refuses the field there, and
// the renderer adds nothing for it either.
func TestSecretsRenderNothingBelowCamunda810(t *testing.T) {
	t.Parallel()

	in := secretsInput(t, "8.9.9", fixtureSecretsFile(t).Effective.Secrets)
	for component, template := range processTemplates(t, in) {
		_, ok := secretsVolumeOf(template.Spec)
		assert.False(t, ok, component)
		assertNoEnv(t, template.Spec.Containers[0].Env, envSecretsFilePath)
		assertNoEnv(t, template.Spec.Containers[0].Env, envSecretsCacheTTL)
	}
}

// An extraEnv entry wins over the value that spec.secrets renders, as it does
// over every other value of the operator.
func TestSecretsExtraEnvWins(t *testing.T) {
	t.Parallel()

	in := newInput(t, func(in *Input) {
		in.Cluster.Spec.Version = "8.10.13"
		in.Cluster.Spec.Secrets = &v1.SecretsSpec{
			Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{Region: "eu-west-1"}},
			Cache: &v1.SecretCacheSpec{TTL: &metav1.Duration{Duration: 5 * time.Minute}},
		}
		in.Cluster.Spec.Zeebe = &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{
			ExtraEnv: []corev1.EnvVar{{Name: envSecretsCacheTTL, Value: "30m"}},
		}}
		in.Effective = NewEffective(in.Cluster.Spec)
	})
	env := processTemplates(t, in)[ComponentZeebe].Spec.Containers[0].Env

	assertEnv(t, env, envSecretsCacheTTL, "30m")
	assertEnv(t, env, envSecretsAWSRegion, "eu-west-1")
	count := 0
	for _, e := range env {
		if e.Name == envSecretsCacheTTL {
			count++
		}
	}
	assert.Equal(t, 1, count, "the container holds one entry of each name")
}

// The config hash reads no Secret of the file store: a changed value must
// not roll the pods. Another list of Secrets changes the volume of the pod
// template, which rolls the pods without the hash.
func TestSecretsLeaveTheConfigHashAlone(t *testing.T) {
	t.Parallel()

	one := secretsInput(t, "8.10.13", fixtureSecretsFile(t).Effective.Secrets)
	other := secretsInput(t, "8.10.13", &v1.SecretsSpec{
		Store: v1.SecretStoreSpec{File: &v1.FileSecretStoreSpec{
			SecretRefs: []v1.LocalSecretRef{{Name: "other-secrets"}},
		}},
		Cache: fixtureSecretsFile(t).Effective.Secrets.Cache,
	})

	p := process(t, one, ComponentZeebe)
	assert.Equal(t, ConfigHash(one, p), ConfigHash(other, p))
}

// The store settings come before the extraEnv layer, so an extraEnv value can
// reference one of them, and Kubernetes expands it.
func TestSecretsComeBeforeExtraEnv(t *testing.T) {
	t.Parallel()

	in := newInput(t, func(in *Input) {
		in.Cluster.Spec.Version = "8.10.13"
		in.Cluster.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{
			AWS: &v1.AWSSecretStoreSpec{Region: "eu-west-1"},
		}}
		in.Cluster.Spec.ExtraEnv = []corev1.EnvVar{
			{Name: "AWS_REGION", Value: "$(" + envSecretsAWSRegion + ")"},
		}
		in.Effective = NewEffective(in.Cluster.Spec)
	})
	env := processTemplates(t, in)[ComponentZeebe].Spec.Containers[0].Env

	region := slices.IndexFunc(env, func(e corev1.EnvVar) bool { return e.Name == envSecretsAWSRegion })
	user := slices.IndexFunc(env, func(e corev1.EnvVar) bool { return e.Name == "AWS_REGION" })
	require.GreaterOrEqual(t, region, 0)
	require.GreaterOrEqual(t, user, 0)
	assert.Less(t, region, user, "the store setting comes before the extraEnv entry that references it")
}
