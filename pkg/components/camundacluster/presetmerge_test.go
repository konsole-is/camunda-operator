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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// fullPreset returns a preset baseline with every merge rule represented, so
// the overlay tests can prove per-field inheritance and override.
func fullPreset() *v1.CamundaClusterPresetSpec {
	return &v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{
		Auth: &v1.ClusterAuthSpec{
			ClientID:        "preset-client",
			Audience:        "preset-audience",
			ClientSecretRef: &v1.LocalSecretKeyRef{Name: "p", Key: "s"},
		},
		ExtraEnv: []corev1.EnvVar{{Name: "TZ", Value: "UTC"}, {Name: "KEEP", Value: "preset"}},
		ExtraEnvFrom: []corev1.EnvFromSource{{
			ConfigMapRef: &corev1.ConfigMapEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{Name: "preset-cm"},
			},
		}},
		PodLabels:      map[string]string{"team": "preset", "shared": "preset"},
		PodAnnotations: map[string]string{"note": "preset", "shared": "preset"},
		Scheduling:     &v1.SchedulingSpec{Tolerations: []corev1.Toleration{{Key: "preset"}}},
		Zeebe: &v1.ZeebeSpec{
			WorkloadSpec: v1.WorkloadSpec{
				Replicas: new(int32(3)),
				Resources: &corev1.ResourceRequirements{
					Requests: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("1"),
						corev1.ResourceMemory: resource.MustParse("2Gi"),
					},
				},
				ExtraEnv:            []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Xmx4g"}},
				PodLabels:           map[string]string{"tier": "preset"},
				Scheduling:          &v1.SchedulingSpec{Tolerations: []corev1.Toleration{{Key: "preset-zeebe"}}},
				PodDisruptionBudget: &v1.PodDisruptionBudgetSpec{Enabled: new(false)},
			},
			Partitions:        new(int32(3)),
			ReplicationFactor: new(int32(3)),
			StorageClassName:  new("ssd"),
			StorageSize:       new(resource.MustParse("32Gi")),
			PersistentVolumeClaimRetentionPolicy: &v1.PersistentVolumeClaimRetentionPolicy{
				WhenDeleted: v1.RetainPersistentVolumeClaimRetentionPolicyType,
			},
		},
		Gateway: &v1.GatewaySpec{
			Mode: v1.ComponentModeStandalone,
			WorkloadSpec: v1.WorkloadSpec{
				Replicas:            new(int32(2)),
				PodDisruptionBudget: &v1.PodDisruptionBudgetSpec{Enabled: new(false), MaxUnavailable: new(int32(2))},
			},
		},
		Operate:    &v1.WebAppSpec{Mode: v1.ComponentModeStandalone},
		Connectors: &v1.ConnectorsSpec{Enabled: new(true)},
	}}
}

// fullRelease returns a release with every field represented, so the layer
// tests can prove where each one lands.
func fullRelease() *v1.CamundaReleaseSpec {
	return &v1.CamundaReleaseSpec{
		Version: "8.9.4",
		Connectors: &v1.ReleaseConnectorsSpec{
			Version: "8.9.7",
			ReleaseEnvSpec: v1.ReleaseEnvSpec{
				ExtraEnv: []corev1.EnvVar{{Name: "CONNECTORS_LOG_LEVEL", Value: "DEBUG"}},
			},
		},
		Images: &v1.ReleaseImagesSpec{Camunda: "mirror.example.com/camunda@sha256:abc"},
		ExtraEnv: []corev1.EnvVar{
			{Name: "KEEP", Value: "release"},
			{Name: "RELEASE_ONLY", Value: "release"},
		},
		ExtraEnvFrom: []corev1.EnvFromSource{{
			ConfigMapRef: &corev1.ConfigMapEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{Name: "release-cm"},
			},
		}},
		Zeebe: &v1.ReleaseEnvSpec{
			ExtraEnv: []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Xmx8g"}},
		},
	}
}

func TestMergeSpec(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		spec v1.CamundaClusterSpec
		want func(t *testing.T, got v1.CamundaClusterSpec)
	}{
		{
			"a cluster client id replaces the whole client of the preset",
			v1.CamundaClusterSpec{Auth: &v1.ClusterAuthSpec{
				ClientID:        "mine",
				ClientSecretRef: &v1.LocalSecretKeyRef{Name: "c", Key: "s"},
			}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Auth)
				assert.Equal(t, "mine", got.Auth.ClientID)
				assert.Empty(t, got.Auth.Audience, "the preset audience belongs to the preset client")
				require.NotNil(t, got.Auth.ClientSecretRef)
				assert.Equal(t, "c", got.Auth.ClientSecretRef.Name)
			},
		},
		{
			"a cluster client id without a secret does not inherit the preset secret",
			v1.CamundaClusterSpec{Auth: &v1.ClusterAuthSpec{ClientID: "mine"}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Auth)
				assert.Equal(t, "mine", got.Auth.ClientID)
				assert.Empty(t, got.Auth.Audience)
				assert.Nil(t, got.Auth.ClientSecretRef, "the preset secret belongs to the preset client")
			},
		},
		{
			"without a cluster client id the auth fields override individually",
			v1.CamundaClusterSpec{Auth: &v1.ClusterAuthSpec{Audience: "mine"}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Auth)
				assert.Equal(t, "preset-client", got.Auth.ClientID)
				assert.Equal(t, "mine", got.Auth.Audience)
				require.NotNil(t, got.Auth.ClientSecretRef)
				assert.Equal(t, "p", got.Auth.ClientSecretRef.Name)
			},
		},
		{
			"pointer override: zeebe.replicas, partitions inherited",
			v1.CamundaClusterSpec{Zeebe: &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{Replicas: new(int32(5))}}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Zeebe)
				assert.Equal(t, int32(5), *got.Zeebe.Replicas)
				assert.Equal(t, int32(3), *got.Zeebe.Partitions)
				assert.Equal(t, int32(3), *got.Zeebe.ReplicationFactor)
				assert.Equal(t, "ssd", *got.Zeebe.StorageClassName)
				assert.Equal(t, resource.MustParse("32Gi"), *got.Zeebe.StorageSize)
				assert.Equal(
					t,
					v1.RetainPersistentVolumeClaimRetentionPolicyType,
					got.Zeebe.PersistentVolumeClaimRetentionPolicy.WhenDeleted,
				)
			},
		},
		{
			"podDisruptionBudget fields override individually",
			v1.CamundaClusterSpec{
				Gateway: &v1.GatewaySpec{WorkloadSpec: v1.WorkloadSpec{
					PodDisruptionBudget: &v1.PodDisruptionBudgetSpec{Enabled: new(true)},
				}},
			},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(
					t,
					&v1.PodDisruptionBudgetSpec{Enabled: new(true), MaxUnavailable: new(int32(2))},
					got.Gateway.PodDisruptionBudget,
				)
				assert.Equal(
					t,
					&v1.PodDisruptionBudgetSpec{Enabled: new(false)},
					got.Zeebe.PodDisruptionBudget,
				)
			},
		},
		{
			"zeebe storage fields override individually",
			v1.CamundaClusterSpec{Zeebe: &v1.ZeebeSpec{
				StorageSize: new(resource.MustParse("64Gi")),
				PersistentVolumeClaimRetentionPolicy: &v1.PersistentVolumeClaimRetentionPolicy{
					WhenDeleted: v1.DeletePersistentVolumeClaimRetentionPolicyType,
				},
			}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(t, resource.MustParse("64Gi"), *got.Zeebe.StorageSize)
				assert.Equal(t, "ssd", *got.Zeebe.StorageClassName)
				assert.Equal(
					t,
					v1.DeletePersistentVolumeClaimRetentionPolicyType,
					got.Zeebe.PersistentVolumeClaimRetentionPolicy.WhenDeleted,
				)
			},
		},
		{
			"resources merge per entry",
			v1.CamundaClusterSpec{Zeebe: &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{
				Resources: &corev1.ResourceRequirements{
					Requests: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("4Gi")},
					Limits:   corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("2")},
				},
			}}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Zeebe.Resources)
				assert.Equal(t, resource.MustParse("4Gi"), got.Zeebe.Resources.Requests[corev1.ResourceMemory])
				assert.Equal(t, resource.MustParse("1"), got.Zeebe.Resources.Requests[corev1.ResourceCPU])
				assert.Equal(t, resource.MustParse("2"), got.Zeebe.Resources.Limits[corev1.ResourceCPU])
			},
		},
		{
			"extraEnv by name, cluster wins, preset first",
			v1.CamundaClusterSpec{
				ExtraEnv: []corev1.EnvVar{{Name: "KEEP", Value: "cluster"}, {Name: "NEW", Value: "x"}},
			},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(
					t, []corev1.EnvVar{
						{Name: "TZ", Value: "UTC"},
						{Name: "KEEP", Value: "cluster"},
						{Name: "NEW", Value: "x"},
					}, got.ExtraEnv,
				)
			},
		},
		{
			"component extraEnv by name",
			v1.CamundaClusterSpec{Zeebe: &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{
				ExtraEnv: []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Xmx6g"}},
			}}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(t, []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Xmx6g"}}, got.Zeebe.ExtraEnv)
			},
		},
		{
			"extraEnvFrom concatenates preset first",
			v1.CamundaClusterSpec{ExtraEnvFrom: []corev1.EnvFromSource{{
				SecretRef: &corev1.SecretEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: "cluster-secret"},
				},
			}}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.Len(t, got.ExtraEnvFrom, 2)
				assert.Equal(t, "preset-cm", got.ExtraEnvFrom[0].ConfigMapRef.Name)
				assert.Equal(t, "cluster-secret", got.ExtraEnvFrom[1].SecretRef.Name)
			},
		},
		{
			"podLabels and podAnnotations merge by key, cluster wins",
			v1.CamundaClusterSpec{
				PodLabels:      map[string]string{"shared": "cluster", "own": "cluster"},
				PodAnnotations: map[string]string{"shared": "cluster"},
			},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(
					t,
					map[string]string{"team": "preset", "shared": "cluster", "own": "cluster"},
					got.PodLabels,
				)
				assert.Equal(t, map[string]string{"note": "preset", "shared": "cluster"}, got.PodAnnotations)
			},
		},
		{
			"component podLabels merge by key",
			v1.CamundaClusterSpec{Zeebe: &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{
				PodLabels: map[string]string{"own": "cluster"},
			}}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(t, map[string]string{"tier": "preset", "own": "cluster"}, got.Zeebe.PodLabels)
			},
		},
		{
			"scheduling replaced entirely at top level",
			v1.CamundaClusterSpec{Scheduling: &v1.SchedulingSpec{NodeAffinity: &corev1.NodeAffinity{}}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Scheduling)
				assert.NotNil(t, got.Scheduling.NodeAffinity)
				assert.Empty(
					t,
					got.Scheduling.Tolerations,
					"an inline scheduling block must drop the preset's tolerations",
				)
				assert.Equal(t, []corev1.Toleration{{Key: "preset-zeebe"}}, got.Zeebe.Scheduling.Tolerations)
			},
		},
		{
			"scheduling at component level replaced only there",
			v1.CamundaClusterSpec{Zeebe: &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{
				Scheduling: &v1.SchedulingSpec{NodeAffinity: &corev1.NodeAffinity{}},
			}}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Empty(t, got.Zeebe.Scheduling.Tolerations)
				assert.Equal(t, []corev1.Toleration{{Key: "preset"}}, got.Scheduling.Tolerations)
			},
		},
		{
			"mode overrides individually",
			v1.CamundaClusterSpec{
				Gateway: &v1.GatewaySpec{Mode: v1.ComponentModeEmbedded},
				Operate: &v1.WebAppSpec{WorkloadSpec: v1.WorkloadSpec{Replicas: new(int32(2))}},
			},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(t, v1.ComponentModeEmbedded, got.Gateway.Mode)
				assert.Equal(t, int32(2), *got.Gateway.Replicas)
				assert.Equal(t, v1.ComponentModeStandalone, got.Operate.Mode)
				assert.Equal(t, int32(2), *got.Operate.Replicas)
			},
		},
		{
			"component block absent in the preset comes from the cluster",
			v1.CamundaClusterSpec{Tasklist: &v1.WebAppSpec{Mode: v1.ComponentModeStandalone}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Tasklist)
				assert.Equal(t, v1.ComponentModeStandalone, got.Tasklist.Mode)
				assert.Nil(t, got.Admin)
			},
		},
		{
			"connectors.enabled pointer override",
			v1.CamundaClusterSpec{Connectors: &v1.ConnectorsSpec{Enabled: new(false)}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Connectors)
				assert.False(t, *got.Connectors.Enabled)
			},
		},
		{
			"instance-bound fields come from the cluster",
			v1.CamundaClusterSpec{
				PlatformConfigRef: "pc",
				PresetRef:         "medium",
				ReleaseRef:        "camunda-8-9-4",
				ExternalURL:       "https://example.com",
				ServiceAccount:    &v1.ServiceAccountSpec{Annotations: map[string]string{"a": "b"}},
				Secrets: &v1.SecretsSpec{Store: v1.SecretStoreSpec{
					AWS: &v1.AWSSecretStoreSpec{Region: "eu-west-1"},
				}},
				Storage:            &v1.ClusterStorage{Search: "storage"},
				BackupStorageRef:   "backup",
				DocumentStorageRef: "documents",
				Monitoring:         &v1.ClusterMonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true}},
				Suspend:            true,
				Pause:              true,
			},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(t, "pc", got.PlatformConfigRef)
				assert.Equal(t, "medium", got.PresetRef)
				assert.Equal(t, "camunda-8-9-4", got.ReleaseRef)
				assert.Equal(t, "https://example.com", got.ExternalURL)
				assert.Equal(t, map[string]string{"a": "b"}, got.ServiceAccount.Annotations)
				require.NotNil(t, got.Secrets)
				assert.Equal(t, "eu-west-1", got.Secrets.Store.AWS.Region)
				assert.Equal(t, &v1.ClusterStorage{Search: "storage"}, got.Storage)
				assert.Equal(t, "backup", got.BackupStorageRef)
				assert.Equal(t, "documents", got.DocumentStorageRef)
				assert.True(t, got.Monitoring.ServiceMonitor.Enabled)
				assert.True(t, got.Suspend)
				assert.True(t, got.Pause)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.want(t, MergeSpec(tt.spec, fullPreset(), nil))
		})
	}
}

// The cluster overrides the indexReplicas of a preset, 0 included.
func TestMergeSpecIndexReplicas(t *testing.T) {
	t.Parallel()

	preset := &v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{IndexReplicas: new(int32(2))}}

	inherited := MergeSpec(v1.CamundaClusterSpec{}, preset, nil)
	require.NotNil(t, inherited.IndexReplicas)
	assert.Equal(t, int32(2), *inherited.IndexReplicas)

	overridden := MergeSpec(v1.CamundaClusterSpec{IndexReplicas: new(int32(0))}, preset, nil)
	require.NotNil(t, overridden.IndexReplicas)
	assert.Equal(t, int32(0), *overridden.IndexReplicas)
}

func TestMergeSpecReleaseLayer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		spec v1.CamundaClusterSpec
		want func(t *testing.T, got v1.CamundaClusterSpec)
	}{
		{
			"version comes from the release",
			v1.CamundaClusterSpec{},
			func(t *testing.T, got v1.CamundaClusterSpec) { assert.Equal(t, "8.9.4", got.Version) },
		},
		{
			"cluster version wins over the release",
			v1.CamundaClusterSpec{Version: "8.9.5"},
			func(t *testing.T, got v1.CamundaClusterSpec) { assert.Equal(t, "8.9.5", got.Version) },
		},
		{
			"connectors.version comes from the release, enabled from the preset",
			v1.CamundaClusterSpec{},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Connectors)
				assert.Equal(t, "8.9.7", got.Connectors.Version)
				assert.True(t, *got.Connectors.Enabled)
			},
		},
		{
			"extraEnv orders preset, release, cluster, later layers replace by name",
			v1.CamundaClusterSpec{
				ExtraEnv: []corev1.EnvVar{{Name: "RELEASE_ONLY", Value: "cluster"}},
			},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				assert.Equal(
					t, []corev1.EnvVar{
						{Name: "TZ", Value: "UTC"},
						{Name: "KEEP", Value: "release"},
						{Name: "RELEASE_ONLY", Value: "cluster"},
					}, got.ExtraEnv,
				)
			},
		},
		{
			"extraEnvFrom concatenates preset, release, cluster",
			v1.CamundaClusterSpec{ExtraEnvFrom: []corev1.EnvFromSource{{
				SecretRef: &corev1.SecretEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: "cluster-secret"},
				},
			}}},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.Len(t, got.ExtraEnvFrom, 3)
				assert.Equal(t, "preset-cm", got.ExtraEnvFrom[0].ConfigMapRef.Name)
				assert.Equal(t, "release-cm", got.ExtraEnvFrom[1].ConfigMapRef.Name)
				assert.Equal(t, "cluster-secret", got.ExtraEnvFrom[2].SecretRef.Name)
			},
		},
		{
			"component extraEnv of the release merges into the preset block",
			v1.CamundaClusterSpec{},
			func(t *testing.T, got v1.CamundaClusterSpec) {
				require.NotNil(t, got.Zeebe)
				assert.Equal(t, []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Xmx8g"}}, got.Zeebe.ExtraEnv)
				assert.Equal(t, int32(3), *got.Zeebe.Replicas, "the sizing of the preset stays")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.want(t, MergeSpec(tt.spec, fullPreset(), fullRelease()))
		})
	}
}

// A release without a preset stands on its own, and a component block it
// does not touch stays absent.
func TestMergeSpecReleaseWithoutAPreset(t *testing.T) {
	t.Parallel()

	got := MergeSpec(v1.CamundaClusterSpec{Storage: &v1.ClusterStorage{Search: "storage"}}, nil, fullRelease())

	assert.Equal(t, "8.9.4", got.Version)
	assert.Equal(t, "8.9.7", got.Connectors.Version)
	require.NotNil(t, got.Zeebe)
	assert.Nil(t, got.Zeebe.Replicas)
	assert.Nil(t, got.Gateway)
	assert.Nil(t, got.Operate)
	assert.Equal(t, &v1.ClusterStorage{Search: "storage"}, got.Storage)
}

// An empty block on a release counts as unset, so it introduces no block
// into the merged spec.
func TestMergeSpecReleaseEmptyBlocksStayAbsent(t *testing.T) {
	t.Parallel()

	release := &v1.CamundaReleaseSpec{
		Version:    "8.9.4",
		Zeebe:      &v1.ReleaseEnvSpec{},
		Connectors: &v1.ReleaseConnectorsSpec{},
	}

	got := MergeSpec(v1.CamundaClusterSpec{}, nil, release)

	assert.Nil(t, got.Zeebe)
	assert.Nil(t, got.Connectors)
}

// A pin belongs to the version of the release, so a version that another
// layer supplies drops it: the operator must not pull the artifact of one
// version while it renders the environment of another. A restore that
// forces spec.version is the sharpest case, because it sanctions the
// downgrade and the version rule never compares the image.
func TestReleaseImages(t *testing.T) {
	t.Parallel()

	pins := &v1.ReleaseImagesSpec{
		Camunda:    "mirror.example.com/camunda@sha256:abc",
		Connectors: "mirror.example.com/connectors:8.9.7-patched",
	}
	release := func() *v1.CamundaReleaseSpec {
		return &v1.CamundaReleaseSpec{
			Version:    "8.9.4",
			Connectors: &v1.ReleaseConnectorsSpec{Version: "8.9.7"},
			Images:     pins,
		}
	}

	tests := []struct {
		name    string
		spec    v1.CamundaClusterSpec
		release *v1.CamundaReleaseSpec
		want    *v1.ReleaseImagesSpec
	}{
		{
			name:    "no release",
			release: nil,
			want:    nil,
		},
		{
			name:    "no pins",
			release: &v1.CamundaReleaseSpec{Version: "8.9.4"},
			want:    nil,
		},
		{
			name:    "both pins apply while the release versions are effective",
			release: release(),
			want:    pins,
		},
		{
			name:    "a cluster version drops the camunda pin",
			spec:    v1.CamundaClusterSpec{Version: "8.9.2"},
			release: release(),
			want:    &v1.ReleaseImagesSpec{Connectors: pins.Connectors},
		},
		{
			name:    "a cluster connectors version drops the connectors pin",
			spec:    v1.CamundaClusterSpec{Connectors: &v1.ConnectorsSpec{Version: "8.9.8"}},
			release: release(),
			want:    &v1.ReleaseImagesSpec{Camunda: pins.Camunda},
		},
		{
			name: "a connectors pin needs a connectors version on the release",
			release: &v1.CamundaReleaseSpec{
				Version: "8.9.4",
				Images:  pins,
			},
			want: &v1.ReleaseImagesSpec{Camunda: pins.Camunda},
		},
		{
			name: "nothing left returns nil",
			spec: v1.CamundaClusterSpec{
				Version:    "8.9.2",
				Connectors: &v1.ConnectorsSpec{Version: "8.9.8"},
			},
			release: release(),
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			merged := MergeSpec(tt.spec, nil, tt.release)
			assert.Equal(t, tt.want, ReleaseImages(merged, tt.release))
		})
	}
}

// The images of a release do not merge into the spec: they change only what
// is pulled, through Input.Images, never which version the operator renders.
func TestMergeSpecReleaseImagesStayOutOfTheSpec(t *testing.T) {
	t.Parallel()

	got := MergeSpec(v1.CamundaClusterSpec{}, nil, fullRelease())

	assert.Equal(t, "8.9.4", got.Version)
}

func TestMergeSpecSharesNoMemoryWithTheRelease(t *testing.T) {
	t.Parallel()

	const changed = "changed"
	release := fullRelease()
	got := MergeSpec(v1.CamundaClusterSpec{}, nil, release)

	got.ExtraEnv[0].Value = changed
	got.Zeebe.ExtraEnv[0].Value = changed

	assert.Equal(t, "release", release.ExtraEnv[0].Value)
	assert.Equal(t, "-Xmx8g", release.Zeebe.ExtraEnv[0].Value)
}

// mergeEnv is a pure function and states its own contract, so it holds that
// contract whatever the caller passes. The schema of the CRD rejects a
// manifest that repeats a name inside one list, so a repeat cannot arrive
// through the API today, but the merge must still leave one entry per name.
func TestMergeEnvKeepsEachNameOnce(t *testing.T) {
	t.Parallel()

	merged := mergeEnv(
		[]corev1.EnvVar{{Name: "A", Value: "base"}, {Name: "B", Value: "base"}},
		[]corev1.EnvVar{
			{Name: "B", Value: "over"},
			{Name: "C", Value: "first"},
			{Name: "C", Value: "second"},
		},
	)

	assert.Equal(
		t,
		[]corev1.EnvVar{
			{Name: "A", Value: "base"},
			{Name: "B", Value: "over"},
			{Name: "C", Value: "second"},
		},
		merged,
	)
}

func TestMergeSpecNilPresetReturnsSpecUnchanged(t *testing.T) {
	t.Parallel()

	spec := v1.CamundaClusterSpec{Version: "8.9.1", Storage: &v1.ClusterStorage{Search: "storage"}}

	assert.Equal(t, spec, MergeSpec(spec, nil, nil))
}

func TestMergeSpecSharesNoMemoryWithSpecOrPreset(t *testing.T) {
	t.Parallel()

	preset := fullPreset()
	spec := v1.CamundaClusterSpec{
		Tasklist:       &v1.WebAppSpec{WorkloadSpec: v1.WorkloadSpec{PodLabels: map[string]string{"own": "cluster"}}},
		ServiceAccount: &v1.ServiceAccountSpec{Annotations: map[string]string{"a": "b"}},
	}
	merged := MergeSpec(spec, preset, nil)

	const changed = "changed"
	merged.PodLabels["team"] = changed
	merged.Zeebe.ExtraEnv[0].Value = changed
	merged.Tasklist.PodLabels["own"] = changed
	merged.ServiceAccount.Annotations["a"] = changed

	assert.Equal(t, "preset", preset.Cluster.PodLabels["team"])
	assert.Equal(t, "-Xmx4g", preset.Cluster.Zeebe.ExtraEnv[0].Value)
	assert.Equal(t, "cluster", spec.Tasklist.PodLabels["own"])
	assert.Equal(t, "b", spec.ServiceAccount.Annotations["a"])
}

func TestMergeSpecNilPresetSharesNoMemoryWithSpec(t *testing.T) {
	t.Parallel()

	spec := v1.CamundaClusterSpec{PodLabels: map[string]string{"own": "cluster"}}
	merged := MergeSpec(spec, nil, nil)

	merged.PodLabels["own"] = "changed"

	assert.Equal(t, "cluster", spec.PodLabels["own"])
}

func TestCheckSupportedVersion(t *testing.T) {
	t.Parallel()

	assert.Nil(t, CheckSupportedVersion(v1.CamundaClusterSpec{Version: "8.9.31"}))
	assert.Nil(t, CheckSupportedVersion(v1.CamundaClusterSpec{Version: "8.10.13"}))
	assert.Nil(t, CheckSupportedVersion(v1.CamundaClusterSpec{}), "ValidateMerged reports a missing version")

	failure := CheckSupportedVersion(v1.CamundaClusterSpec{Version: "8.11.0"})
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonUnsupportedVersion, failure.Reason)
	assert.Equal(t, "Camunda 8.11.0 is not supported: the operator supports 8.9 and 8.10", failure.Message)
}

// spec.secrets configures a store that Camunda 8.9 does not have.
func TestCheckSupportedVersionRefusesSecretsBelowCamunda810(t *testing.T) {
	t.Parallel()

	secrets := &v1.SecretsSpec{Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{Region: "eu-west-1"}}}

	failure := CheckSupportedVersion(v1.CamundaClusterSpec{Version: "8.9.31", Secrets: secrets})
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonUnsupportedVersion, failure.Reason)
	assert.Equal(t, "spec.secrets needs Camunda 8.10 or later, but the version is 8.9.31", failure.Message)

	assert.Nil(t, CheckSupportedVersion(v1.CamundaClusterSpec{Version: "8.10.13", Secrets: secrets}))
	assert.Nil(t, CheckSupportedVersion(v1.CamundaClusterSpec{Version: "8.9.31"}))
}

func TestValidateMerged(t *testing.T) {
	t.Parallel()

	valid := v1.CamundaClusterSpec{
		Version: "8.9.0",
		Zeebe: &v1.ZeebeSpec{
			WorkloadSpec:      v1.WorkloadSpec{Replicas: new(int32(3))},
			ReplicationFactor: new(int32(3)),
		},
		Connectors: &v1.ConnectorsSpec{Enabled: new(true), Version: "8.9.7"},
	}

	tests := []struct {
		name    string
		spec    v1.CamundaClusterSpec
		wantErr string
	}{
		{"valid spec", valid, ""},
		{
			"missing version",
			v1.CamundaClusterSpec{},
			"missing required fields: version",
		},
		// camundaversion.Supported decides which versions the operator runs.
		{"an unsupported minor passes", v1.CamundaClusterSpec{Version: "8.8.0"}, ""},
		{
			"replicationFactor above default replicas",
			v1.CamundaClusterSpec{Version: "8.9.0", Zeebe: &v1.ZeebeSpec{ReplicationFactor: new(int32(3))}},
			"zeebe.replicationFactor 3 exceeds zeebe.replicas 1",
		},
		{
			"partitions below one",
			v1.CamundaClusterSpec{Version: "8.9.0", Zeebe: &v1.ZeebeSpec{Partitions: new(int32(0))}},
			"zeebe.partitions 0 is below the minimum 1",
		},
		{
			"connectors enabled without version",
			v1.CamundaClusterSpec{Version: "8.9.0", Connectors: &v1.ConnectorsSpec{Enabled: new(true)}},
			"connectors.version is required when connectors are enabled",
		},
		{
			"connectors disabled without version",
			v1.CamundaClusterSpec{Version: "8.9.0", Connectors: &v1.ConnectorsSpec{}},
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateMerged(tt.spec)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestValidateMergedJoinsEveryProblem(t *testing.T) {
	t.Parallel()

	spec := v1.CamundaClusterSpec{
		Zeebe:      &v1.ZeebeSpec{ReplicationFactor: new(int32(3))},
		Connectors: &v1.ConnectorsSpec{Enabled: new(true)},
	}

	err := ValidateMerged(spec)

	require.Error(t, err)
	assert.Equal(
		t,
		"missing required fields: version; "+
			"zeebe.replicationFactor 3 exceeds zeebe.replicas 1; "+
			"connectors.version is required when connectors are enabled",
		err.Error(),
	)
}

func TestValidateMergedDefaultRoleEnv(t *testing.T) {
	t.Parallel()

	const (
		roles       = "CAMUNDA_SECURITY_INITIALIZATION_DEFAULTROLES_"
		lowerRoles  = "camunda_security_initialization_defaultroles_"
		dotted      = "camunda.security.initialization.default-roles."
		dashedRoles = "CAMUNDA_SECURITY_INITIALIZATION_DEFAULT-ROLES_"
	)

	tests := []struct {
		name     string
		variable string
		wantErr  bool
	}{
		{"users of a role", roles + "ADMIN_USERS_0", false},
		{"a dash in the role", roles + "READONLY-ADMIN_USERS_0", false},
		{"groups at a two-digit index", roles + "TASK-WORKER_GROUPS_12", false},
		{"clients", roles + "ADMIN_CLIENTS_0", false},
		{"roles", roles + "ADMIN_ROLES_0", false},
		{"mapping rules", roles + "ADMIN_MAPPINGRULES_0", false},
		{"mapping rules with an underscore", roles + "ADMIN_MAPPING_RULES_0", false},
		{"mapping rules with a dash", roles + "ADMIN_MAPPING-RULES_0", false},
		{"mapping rules with a dot", roles + "ADMIN_MAPPING.RULES_0", false},
		{"a comma list without an index", roles + "ADMIN_USERS", false},
		{"lower case", lowerRoles + "admin_users_0", false},
		{"another initialization key", "CAMUNDA_SECURITY_INITIALIZATION_USERS_0_USERNAME", false},
		{"a dash in the prefix", dashedRoles + "ADMIN_USERS_0", false},
		{"the dotted form", dotted + "readonly-admin.users", false},
		{"the dotted form with mapping rules", dotted + "admin.mapping.rules", false},
		{"another dotted key", "camunda.security.initialization.users", false},
		{"a dash in the prefix and an underscore in the role", dashedRoles + "READONLY_ADMIN_USERS_0", true},
		{"an empty part", "CAMUNDA__SECURITY_INITIALIZATION_DEFAULTROLES_READONLY_ADMIN_USERS_0", true},
		{"the dotted form with a dot in the role", dotted + "readonly.admin.users", true},
		{"the dotted form with an index", dotted + "admin.users.0", true},
		{"a dotted underscore prefix", "CAMUNDA.SECURITY.INITIALIZATION.DEFAULT_ROLES.ADMIN.MAPPING_RULES", true},
		{"a bracketed index", roles + "ADMIN_USERS[0]", false},
		{"the dotted form with a bracketed index", dotted + "readonly-admin.users[0]", false},
		{"punctuation in the prefix", "CAMUNDA!_SECURITY_INITIALIZATION_DEFAULTROLES_READONLY_ADMIN_USERS_0", true},
		{"the dotted form with a dot in the role and an index", dotted + "readonly.admin.users[0]", true},
		{"an underscore in the role", roles + "READONLY_ADMIN_USERS_0", true},
		{"an unknown member type", roles + "ADMIN_MAPPINGS_0", true},
		{"a part after the index", roles + "ADMIN_USERS_0_NAME", true},
		{"no member type", roles + "ADMIN", true},
		{"an index in place of the member type", roles + "ADMIN_0", true},
		{"no role", roles + "_USERS_0", true},
		{"lower case with an underscore in the role", lowerRoles + "readonly_admin_users_0", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			spec := v1.CamundaClusterSpec{
				Version:  "8.9.0",
				ExtraEnv: []corev1.EnvVar{{Name: tt.variable, Value: "grace"}},
			}

			err := ValidateMerged(spec)

			if !tt.wantErr {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), "extraEnv entry "+tt.variable)
			assert.Contains(t, err.Error(), "READONLY-ADMIN")
		})
	}
}

// With an embedded gateway, every block of the orchestration cluster reaches
// the brokers, which run the identity initialization.
func TestValidateMergedDefaultRoleEnvNamesTheBlock(t *testing.T) {
	t.Parallel()

	bad := []corev1.EnvVar{{Name: "CAMUNDA_SECURITY_INITIALIZATION_DEFAULTROLES_READONLY_ADMIN_USERS_0"}}
	spec := v1.CamundaClusterSpec{
		Version:  "8.9.0",
		Zeebe:    &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{ExtraEnv: bad}},
		Gateway:  &v1.GatewaySpec{Mode: v1.ComponentModeEmbedded, WorkloadSpec: v1.WorkloadSpec{ExtraEnv: bad}},
		Operate:  &v1.WebAppSpec{WorkloadSpec: v1.WorkloadSpec{ExtraEnv: bad}},
		Tasklist: &v1.WebAppSpec{WorkloadSpec: v1.WorkloadSpec{ExtraEnv: bad}},
		Admin:    &v1.WebAppSpec{WorkloadSpec: v1.WorkloadSpec{ExtraEnv: bad}},
	}

	err := ValidateMerged(spec)

	require.Error(t, err)
	for _, block := range []string{"zeebe", "gateway", "operate", "tasklist", "admin"} {
		assert.Contains(t, err.Error(), block+".extraEnv entry "+bad[0].Name)
	}
}

// Only the brokers run the identity initialization, so a block that does not
// reach them is not checked.
func TestValidateMergedDefaultRoleEnvIgnoresBlocksOffTheBrokers(t *testing.T) {
	t.Parallel()

	bad := v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{
		{Name: "CAMUNDA_SECURITY_INITIALIZATION_DEFAULTROLES_READONLY_ADMIN_USERS_0"},
	}}

	tests := []struct {
		name string
		spec v1.CamundaClusterSpec
	}{
		{"a standalone gateway and the web applications it hosts", v1.CamundaClusterSpec{
			Gateway:  &v1.GatewaySpec{WorkloadSpec: bad},
			Operate:  &v1.WebAppSpec{WorkloadSpec: bad},
			Tasklist: &v1.WebAppSpec{WorkloadSpec: bad},
			Admin:    &v1.WebAppSpec{WorkloadSpec: bad},
		}},
		{"a standalone web application beside an embedded gateway", v1.CamundaClusterSpec{
			Gateway: &v1.GatewaySpec{Mode: v1.ComponentModeEmbedded},
			Operate: &v1.WebAppSpec{Mode: v1.ComponentModeStandalone, WorkloadSpec: bad},
		}},
		{"connectors", v1.CamundaClusterSpec{Connectors: &v1.ConnectorsSpec{WorkloadSpec: bad}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.spec.Version = "8.9.0"

			assert.NoError(t, ValidateMerged(tt.spec))
		})
	}
}

// The admin block never merges per field: a cluster that sets it replaces the
// block of the preset entirely, so one manifest names every administrator.
func TestMergeSpecAdminBlockReplacesWholesale(t *testing.T) {
	t.Parallel()

	preset := &v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{
		Auth: &v1.ClusterAuthSpec{
			ClientID: "preset-client",
			Admin: &v1.ClusterAdminSpec{
				Users:   []string{"platform-ops@example.com"},
				Clients: []string{"platform-ops"},
			},
		},
	}}

	inherited := MergeSpec(v1.CamundaClusterSpec{}, preset, nil)
	require.NotNil(t, inherited.Auth)
	require.NotNil(t, inherited.Auth.Admin)
	assert.Equal(t, []string{"platform-ops@example.com"}, inherited.Auth.Admin.Users)
	assert.Equal(t, []string{"platform-ops"}, inherited.Auth.Admin.Clients)

	replaced := MergeSpec(v1.CamundaClusterSpec{
		Auth: &v1.ClusterAuthSpec{Admin: &v1.ClusterAdminSpec{Users: []string{"team-a@example.com"}}},
	}, preset, nil)
	require.NotNil(t, replaced.Auth.Admin)
	assert.Equal(t, []string{"team-a@example.com"}, replaced.Auth.Admin.Users)
	assert.Empty(t, replaced.Auth.Admin.Clients, "the clients of the preset do not survive a cluster block")
	assert.Equal(t, "preset-client", replaced.Auth.ClientID, "the other auth fields still merge per field")
}

// The basic block never merges per field: a cluster that sets it replaces
// the block of the preset entirely. A preset block still applies to every
// cluster that sets none, so a fleet can rotate on one preset change.
func TestMergeSpecBasicBlockReplacesWholesale(t *testing.T) {
	t.Parallel()

	preset := &v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{
		Auth: &v1.ClusterAuthSpec{
			ClientID: "preset-client",
			Basic:    &v1.BasicAuthSpec{PasswordRotation: "fleet-2026-08"},
		},
	}}

	inherited := MergeSpec(v1.CamundaClusterSpec{}, preset, nil)
	require.NotNil(t, inherited.Auth)
	require.NotNil(t, inherited.Auth.Basic)
	assert.Equal(t, "fleet-2026-08", inherited.Auth.Basic.PasswordRotation)

	replaced := MergeSpec(v1.CamundaClusterSpec{
		Auth: &v1.ClusterAuthSpec{Basic: &v1.BasicAuthSpec{PasswordRotation: "mine"}},
	}, preset, nil)
	require.NotNil(t, replaced.Auth.Basic)
	assert.Equal(t, "mine", replaced.Auth.Basic.PasswordRotation)
	assert.Equal(t, "preset-client", replaced.Auth.ClientID, "the other auth fields still merge per field")
}

// connectors.serviceAccount merges like a workload field: create overrides
// on its own, and the annotations merge by key, the cluster winning. The
// preset schema refuses a name, so the name always comes from the cluster.
func TestMergeSpecConnectorsServiceAccount(t *testing.T) {
	t.Parallel()

	presetWith := func(account *v1.ServiceAccountSpec) *v1.CamundaClusterPresetSpec {
		return &v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{
			Connectors: &v1.ConnectorsSpec{ServiceAccount: account},
		}}
	}
	specWith := func(account *v1.ServiceAccountSpec) v1.CamundaClusterSpec {
		return v1.CamundaClusterSpec{Connectors: &v1.ConnectorsSpec{ServiceAccount: account}}
	}

	tests := []struct {
		name    string
		preset  *v1.ServiceAccountSpec
		cluster *v1.ServiceAccountSpec
		want    *v1.ServiceAccountSpec
	}{
		{
			name:   "the preset block reaches a cluster without one",
			preset: &v1.ServiceAccountSpec{Annotations: map[string]string{"a": "preset"}},
			want:   &v1.ServiceAccountSpec{Annotations: map[string]string{"a": "preset"}},
		},
		{
			name:    "the cluster block stands without a preset block",
			cluster: &v1.ServiceAccountSpec{Name: "mine"},
			want:    &v1.ServiceAccountSpec{Name: "mine"},
		},
		{
			name: "annotations merge by key and the cluster wins",
			preset: &v1.ServiceAccountSpec{
				Annotations: map[string]string{"a": "preset", "b": "preset"},
			},
			cluster: &v1.ServiceAccountSpec{Annotations: map[string]string{"b": "cluster"}},
			want: &v1.ServiceAccountSpec{
				Annotations: map[string]string{"a": "preset", "b": "cluster"},
			},
		},
		{
			name:    "the create of the cluster overrides the preset",
			preset:  &v1.ServiceAccountSpec{Create: new(false)},
			cluster: &v1.ServiceAccountSpec{Create: new(true)},
			want:    &v1.ServiceAccountSpec{Create: new(true)},
		},
		{
			name:    "an unset cluster create keeps the preset create",
			preset:  &v1.ServiceAccountSpec{Create: new(false)},
			cluster: &v1.ServiceAccountSpec{Name: "mine"},
			want:    &v1.ServiceAccountSpec{Name: "mine", Create: new(false)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			merged := MergeSpec(specWith(tt.cluster), presetWith(tt.preset), nil)

			require.NotNil(t, merged.Connectors)
			assert.Equal(t, tt.want, merged.Connectors.ServiceAccount)
		})
	}
}
