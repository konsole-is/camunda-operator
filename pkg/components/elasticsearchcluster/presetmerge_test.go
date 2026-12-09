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

package elasticsearchcluster

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// versionBelowFloor is an Elasticsearch version below the lowest floor of the
// supported Camunda minors.
const versionBelowFloor = "8.18.0"

// fullPresetSpec returns a preset baseline with every inheritable field set,
// so the overlay tests can prove per-field inheritance and override.
func fullPresetSpec() *providersv1.ElasticsearchClusterPresetSpec {
	return &providersv1.ElasticsearchClusterPresetSpec{
		Cluster: providersv1.ElasticsearchClusterSpec{
			Replicas: new(int32(3)),
			Resources: &corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceCPU:    resource.MustParse("1"),
					corev1.ResourceMemory: resource.MustParse("2Gi"),
				},
			},
			StorageSize:      new(resource.MustParse("64Gi")),
			StorageClassName: new("standard"),
			ServiceAccount: &v1.ServiceAccountSpec{
				Annotations: map[string]string{"preset/annotation": "a"},
			},
			ExtraEnv:       []corev1.EnvVar{{Name: "PRESET_ENV", Value: "1"}},
			ExtraEnvFrom:   []corev1.EnvFromSource{{Prefix: "PRESET_"}},
			PodLabels:      map[string]string{"preset": "label"},
			PodAnnotations: map[string]string{"preset": "annotation"},
			PersistentVolumeClaimRetentionPolicy: &v1.PersistentVolumeClaimRetentionPolicy{
				WhenDeleted: v1.RetainPersistentVolumeClaimRetentionPolicyType,
			},
			Scheduling: &v1.SchedulingSpec{
				NodeAffinity: &corev1.NodeAffinity{
					RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
						NodeSelectorTerms: []corev1.NodeSelectorTerm{{
							MatchExpressions: []corev1.NodeSelectorRequirement{{
								Key: "preset", Operator: corev1.NodeSelectorOpExists,
							}},
						}},
					},
				},
				Tolerations: []corev1.Toleration{{
					Key: "preset", Operator: corev1.TolerationOpExists,
				}},
			},
		},
	}
}

func TestMergeSpecNoBaselinePassesSpecThrough(t *testing.T) {
	t.Parallel()

	spec := goldenRealisticElasticsearchCluster().Spec

	merged := MergeSpec(spec, nil, nil)

	assert.Equal(t, spec, merged)
}

func TestMergeSpecTakesTheVersionFromTheRelease(t *testing.T) {
	t.Parallel()

	spec := providersv1.ElasticsearchClusterSpec{
		PresetRef:    "standard",
		ReleaseRef:   "camunda-8-9",
		SearchConfig: "my-storage-config",
	}
	release := &v1.CamundaReleaseSpec{
		Version:       "8.9.18",
		Elasticsearch: &v1.ReleaseElasticsearchSpec{Version: "9.2.8"},
	}

	merged := MergeSpec(spec, fullPresetSpec(), release)

	assert.Equal(t, "9.2.8", merged.Version)
	assert.Equal(t, fullPresetSpec().Cluster.Replicas, merged.Replicas, "the preset still supplies the shape")
}

// A release alone must be enough, so a cluster that names no preset still
// follows the fleet version.
func TestMergeSpecTakesTheVersionFromTheReleaseWithoutAPreset(t *testing.T) {
	t.Parallel()

	release := &v1.CamundaReleaseSpec{
		Version:       "8.9.18",
		Elasticsearch: &v1.ReleaseElasticsearchSpec{Version: "9.2.8"},
	}

	merged := MergeSpec(providersv1.ElasticsearchClusterSpec{ReleaseRef: "camunda-8-9"}, nil, release)

	assert.Equal(t, "9.2.8", merged.Version)
}

func TestMergeSpecInlineVersionWinsOverTheRelease(t *testing.T) {
	t.Parallel()

	spec := providersv1.ElasticsearchClusterSpec{ReleaseRef: "camunda-8-9", Version: "9.2.9"}
	release := &v1.CamundaReleaseSpec{
		Version:       "8.9.18",
		Elasticsearch: &v1.ReleaseElasticsearchSpec{Version: "9.2.8"},
	}

	merged := MergeSpec(spec, nil, release)

	assert.Equal(t, "9.2.9", merged.Version)
}

// An empty block is what templated YAML renders for a release that names no
// Elasticsearch version. It must leave the version to the layers below.
func TestMergeSpecEmptyReleaseElasticsearchBlockIsUnset(t *testing.T) {
	t.Parallel()

	spec := providersv1.ElasticsearchClusterSpec{ReleaseRef: "camunda-8-9", Version: "9.2.9"}

	empty := MergeSpec(spec, nil, &v1.CamundaReleaseSpec{
		Version:       "8.9.18",
		Elasticsearch: &v1.ReleaseElasticsearchSpec{},
	})
	assert.Equal(t, "9.2.9", empty.Version)

	absent := MergeSpec(spec, nil, &v1.CamundaReleaseSpec{Version: "8.9.18"})
	assert.Equal(t, "9.2.9", absent.Version)
}

// The Camunda version of a release governs the orchestration cluster. An
// Elasticsearch cluster must never read it.
func TestMergeSpecIgnoresTheCamundaVersionOfTheRelease(t *testing.T) {
	t.Parallel()

	merged := MergeSpec(
		providersv1.ElasticsearchClusterSpec{ReleaseRef: "camunda-8-9"},
		nil,
		&v1.CamundaReleaseSpec{Version: "8.9.18"},
	)

	assert.Empty(t, merged.Version)
}

func TestMergeSpecInheritsUnsetFields(t *testing.T) {
	t.Parallel()

	spec := providersv1.ElasticsearchClusterSpec{
		PresetRef:    "standard",
		SearchConfig: "my-storage-config",
	}
	preset := fullPresetSpec()

	merged := MergeSpec(spec, preset, nil)

	assert.Equal(t, preset.Cluster.Replicas, merged.Replicas)
	assert.Equal(t, preset.Cluster.Resources, merged.Resources)
	assert.Equal(t, preset.Cluster.StorageSize, merged.StorageSize)
	assert.Equal(t, preset.Cluster.StorageClassName, merged.StorageClassName)
	assert.Equal(t, preset.Cluster.ServiceAccount, merged.ServiceAccount)
	assert.Equal(t, preset.Cluster.ExtraEnv, merged.ExtraEnv)
	assert.Equal(t, preset.Cluster.ExtraEnvFrom, merged.ExtraEnvFrom)
	assert.Equal(t, preset.Cluster.PodLabels, merged.PodLabels)
	assert.Equal(t, preset.Cluster.PodAnnotations, merged.PodAnnotations)
	assert.Equal(t, preset.Cluster.Scheduling, merged.Scheduling)
	assert.Equal(
		t,
		preset.Cluster.PersistentVolumeClaimRetentionPolicy,
		merged.PersistentVolumeClaimRetentionPolicy,
	)
}

func TestMergeSpecRetentionPolicyIsOverriddenInline(t *testing.T) {
	t.Parallel()

	spec := providersv1.ElasticsearchClusterSpec{
		PersistentVolumeClaimRetentionPolicy: &v1.PersistentVolumeClaimRetentionPolicy{
			WhenDeleted: v1.DeletePersistentVolumeClaimRetentionPolicyType,
		},
	}
	merged := MergeSpec(spec, fullPresetSpec(), nil)

	assert.Equal(t, spec.PersistentVolumeClaimRetentionPolicy, merged.PersistentVolumeClaimRetentionPolicy)
}

func TestMergeSpecOverridesInlineFieldsWholesale(t *testing.T) {
	t.Parallel()

	spec := providersv1.ElasticsearchClusterSpec{
		PresetRef: "standard",
		Version:   "9.2.5",
		Replicas:  new(int32(5)),
		Resources: &corev1.ResourceRequirements{
			Limits: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("8Gi")},
		},
		StorageSize:      new(resource.MustParse("128Gi")),
		StorageClassName: new("ssd"),
		ServiceAccount: &v1.ServiceAccountSpec{
			Annotations: map[string]string{"inline/annotation": "b"},
		},
		ExtraEnv:       []corev1.EnvVar{{Name: "INLINE_ENV", Value: "2"}},
		ExtraEnvFrom:   []corev1.EnvFromSource{{Prefix: "INLINE_"}},
		PodLabels:      map[string]string{"inline": "label"},
		PodAnnotations: map[string]string{"inline": "annotation"},
		SearchConfig:   "my-storage-config",
	}
	preset := fullPresetSpec()

	merged := MergeSpec(spec, preset, nil)

	assert.Equal(t, spec.Version, merged.Version)
	assert.Equal(t, spec.Replicas, merged.Replicas)
	assert.Equal(t, spec.Resources, merged.Resources)
	assert.Equal(t, spec.StorageSize, merged.StorageSize)
	assert.Equal(t, spec.StorageClassName, merged.StorageClassName)
	assert.Equal(t, spec.ServiceAccount, merged.ServiceAccount)
	assert.Equal(t, spec.ExtraEnv, merged.ExtraEnv)
	assert.Equal(t, spec.ExtraEnvFrom, merged.ExtraEnvFrom)
	assert.Equal(t, spec.PodLabels, merged.PodLabels)
	assert.Equal(t, spec.PodAnnotations, merged.PodAnnotations)
}

func TestMergeSpecReplacesSchedulingBlockEntirely(t *testing.T) {
	t.Parallel()

	inline := &v1.SchedulingSpec{
		NodeAffinity: &corev1.NodeAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
				NodeSelectorTerms: []corev1.NodeSelectorTerm{{
					MatchExpressions: []corev1.NodeSelectorRequirement{{
						Key: "inline", Operator: corev1.NodeSelectorOpExists,
					}},
				}},
			},
		},
	}
	spec := providersv1.ElasticsearchClusterSpec{
		PresetRef:    "standard",
		Scheduling:   inline,
		SearchConfig: "my-storage-config",
	}

	merged := MergeSpec(spec, fullPresetSpec(), nil)

	require.NotNil(t, merged.Scheduling)
	assert.Equal(t, inline, merged.Scheduling)
	assert.Empty(
		t, merged.Scheduling.Tolerations,
		"an inline scheduling block must drop the preset's tolerations, not merge them",
	)
}

func TestMergeSpecKeepsInstanceBoundFieldsFromSpec(t *testing.T) {
	t.Parallel()

	spec := providersv1.ElasticsearchClusterSpec{
		PresetRef:    "standard",
		ReleaseRef:   "camunda-8-9",
		SearchConfig: "my-storage-config",
		Suspend:      true,
	}

	merged := MergeSpec(spec, fullPresetSpec(), nil)

	assert.Equal(t, spec.PresetRef, merged.PresetRef)
	assert.Equal(t, spec.ReleaseRef, merged.ReleaseRef)
	assert.Equal(t, spec.SearchConfig, merged.SearchConfig)
	assert.Equal(t, spec.Suspend, merged.Suspend)
}

func TestMergeSpecMonitoringIsInheritedAndOverriddenWholesale(t *testing.T) {
	t.Parallel()

	preset := &providersv1.ElasticsearchClusterPresetSpec{Cluster: providersv1.ElasticsearchClusterSpec{
		Monitoring: &providersv1.MonitoringSpec{
			ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true, Labels: map[string]string{"release": "prometheus"}},
			Exporter: &providersv1.ExporterSpec{
				Image: "registry.example.com/mirror/elasticsearch-exporter:v1.9.0",
			},
		},
	}}

	inherited := MergeSpec(providersv1.ElasticsearchClusterSpec{}, preset, nil)
	assert.Equal(t, preset.Cluster.Monitoring, inherited.Monitoring, "an unset monitoring block inherits the preset")

	override := providersv1.ElasticsearchClusterSpec{Monitoring: &providersv1.MonitoringSpec{
		ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: false},
	}}
	merged := MergeSpec(override, preset, nil)
	assert.Equal(
		t,
		override.Monitoring,
		merged.Monitoring,
		"an inline monitoring block replaces the preset's wholesale",
	)
	assert.Nil(t, merged.Monitoring.Exporter, "the exporter image of the preset does not survive a wholesale override")
}

func TestMergeSpecDoesNotAliasThePresetBaseline(t *testing.T) {
	t.Parallel()

	preset := fullPresetSpec()

	merged := MergeSpec(providersv1.ElasticsearchClusterSpec{
		SearchConfig: "my-storage-config",
	}, preset, nil)
	merged.PodLabels["mutated"] = "yes"

	assert.NotContains(
		t, preset.Cluster.PodLabels, "mutated",
		"mutating the merged spec must not write through to the preset",
	)
}

// A cluster that names its own bucket and keystore sources must keep them:
// dropping either would silently disable backups for every cluster that uses
// a preset.
func TestMergeSpecKeepsTheSnapshotBucketAndSecureSettings(t *testing.T) {
	t.Parallel()

	preset := &providersv1.ElasticsearchClusterPresetSpec{Cluster: providersv1.ElasticsearchClusterSpec{
		SnapshotStorageRef: "fleet-bucket",
		SecureSettings:     []providersv1.SecureSettingsSource{{SecretName: "fleet-keystore"}},
	}}

	inherited := MergeSpec(providersv1.ElasticsearchClusterSpec{}, preset, nil)
	assert.Equal(t, "fleet-bucket", inherited.SnapshotStorageRef)
	assert.Equal(t, "fleet-keystore", inherited.SecureSettings[0].SecretName)

	overridden := MergeSpec(providersv1.ElasticsearchClusterSpec{
		SnapshotStorageRef: "team-bucket",
		SecureSettings:     []providersv1.SecureSettingsSource{{SecretName: "team-keystore"}},
	}, preset, nil)
	assert.Equal(t, "team-bucket", overridden.SnapshotStorageRef)
	assert.Len(t, overridden.SecureSettings, 1)
	assert.Equal(t, "team-keystore", overridden.SecureSettings[0].SecretName)
}

func TestValidateMerged(t *testing.T) {
	t.Parallel()

	complete := func() providersv1.ElasticsearchClusterSpec {
		return providersv1.ElasticsearchClusterSpec{
			Version:      "9.2.4",
			Replicas:     new(int32(3)),
			StorageSize:  new(resource.MustParse("64Gi")),
			SearchConfig: "my-storage-config",
		}
	}

	tests := []struct {
		name       string
		mutate     func(*providersv1.ElasticsearchClusterSpec)
		wantReason string
		wantErr    []string
	}{
		{
			name:   "complete spec at the 9.x floor passes",
			mutate: func(*providersv1.ElasticsearchClusterSpec) {},
		},
		{
			name:   "8.19.0 is at the 8.x floor",
			mutate: func(s *providersv1.ElasticsearchClusterSpec) { s.Version = "8.19.0" },
		},
		{
			name:   "9.2.0 is at the 9.x floor",
			mutate: func(s *providersv1.ElasticsearchClusterSpec) { s.Version = "9.2.0" },
		},
		{
			name:   "a later major is above the floor",
			mutate: func(s *providersv1.ElasticsearchClusterSpec) { s.Version = "10.0.0" },
		},
		{
			name: "all required fields missing are each named",
			mutate: func(s *providersv1.ElasticsearchClusterSpec) {
				s.Version = ""
				s.Replicas = nil
				s.StorageSize = nil
			},
			wantReason: v1.ReasonInvalidReference,
			wantErr:    []string{"version", "replicas", "storageSize"},
		},
		{
			name:       "a single missing field is named",
			mutate:     func(s *providersv1.ElasticsearchClusterSpec) { s.StorageSize = nil },
			wantReason: v1.ReasonInvalidReference,
			wantErr:    []string{"storageSize"},
		},
		{
			name:       "8.18.0 is below the 8.x floor",
			mutate:     func(s *providersv1.ElasticsearchClusterSpec) { s.Version = versionBelowFloor },
			wantReason: v1.ReasonUnsupportedVersion,
			wantErr: []string{
				"Camunda needs Elasticsearch 8.19 or later, or 9.2 or later: the server version is 8.18.0",
			},
		},
		{
			name:       "9.1.9 is below the 9.x floor",
			mutate:     func(s *providersv1.ElasticsearchClusterSpec) { s.Version = "9.1.9" },
			wantReason: v1.ReasonUnsupportedVersion,
			wantErr:    []string{"the server version is 9.1.9"},
		},
		{
			// An 8.9 cluster runs on 9.2, so a server for clusters of every
			// supported minor does too.
			name:   "9.2.0 is the lowest 9.x floor",
			mutate: func(s *providersv1.ElasticsearchClusterSpec) { s.Version = "9.2.0" },
		},
		{
			name:       "7.17.0 is below both floors",
			mutate:     func(s *providersv1.ElasticsearchClusterSpec) { s.Version = "7.17.0" },
			wantReason: v1.ReasonUnsupportedVersion,
			wantErr:    []string{"7.17.0"},
		},
		{
			name:       "an unparsable version is rejected",
			mutate:     func(s *providersv1.ElasticsearchClusterSpec) { s.Version = "nine.two.four" },
			wantReason: v1.ReasonUnsupportedVersion,
			wantErr:    []string{"nine.two.four"},
		},
		{
			name: "a missing field and a below-floor version are both reported",
			mutate: func(s *providersv1.ElasticsearchClusterSpec) {
				s.Version = versionBelowFloor
				s.StorageSize = nil
			},
			wantReason: v1.ReasonInvalidReference,
			wantErr:    []string{"storageSize", versionBelowFloor},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			spec := complete()
			tt.mutate(&spec)

			err := ValidateMerged(spec)
			if len(tt.wantErr) == 0 {
				assert.NoError(t, err)
				return
			}
			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, tt.wantReason, failure.Reason)
			for _, want := range tt.wantErr {
				assert.Contains(t, failure.Message, want)
			}
		})
	}
}
