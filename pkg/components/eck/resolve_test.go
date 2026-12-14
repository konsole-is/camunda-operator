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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// resolveServer returns a server of the shipped class named orders-search
// that asks for Elasticsearch 9.4.1, one CPU, and 20Gi of storage.
func resolveServer() *v1.SearchServer {
	return &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "orders-search", Namespace: "orders"},
		Spec: v1.SearchServerSpec{
			Class:   ShippedClass,
			Engine:  v1.SearchEngineElasticsearch,
			Version: "9.4.1",
			Size: &v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: new(resource.MustParse("1"))},
			}},
			Storage:      &v1.ServerStorage{Size: new(resource.MustParse("20Gi"))},
			SearchConfig: "orders-search",
		},
	}
}

// release returns the CamundaRelease camunda-8-10 that gives Elasticsearch
// the version.
func release(version string) *v1.CamundaRelease {
	return &v1.CamundaRelease{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda-8-10"},
		Spec: v1.CamundaReleaseSpec{SearchServer: &v1.ReleaseSearchServerSpec{
			Versions: []v1.ReleaseSearchServerVersion{{Engine: v1.SearchEngineElasticsearch, Version: version}},
		}},
	}
}

// requireRefusal asserts that err is a pre-check failure with reason, and
// returns its message.
func requireRefusal(t *testing.T, err error, reason string) string {
	t.Helper()

	var failure *conditions.PreCheckFailure
	require.True(t, errors.As(err, &failure), "want a pre-check failure, got %v", err)
	assert.Equal(t, reason, failure.Reason)

	return failure.Message
}

func TestResolveRefusesAServerWithoutResources(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Size = &v1.ServerSize{InstanceClass: "m6g.large.search"}

	_, err := Resolve(server, nil, nil)
	assert.Equal(
		t,
		"the class eck reads size.resources, and the server sets none",
		requireRefusal(t, err, v1.ReasonSizeFormMissing),
	)

	server.Spec.Size = nil
	_, err = Resolve(server, nil, nil)
	requireRefusal(t, err, v1.ReasonSizeFormMissing)
}

// No default size exists, so the class refuses a server without one.
func TestResolveRefusesAServerWithoutAStorageSize(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Storage.Size = nil

	_, err := Resolve(server, nil, nil)
	assert.Equal(
		t,
		"the class eck needs spec.storage.size for the data volume of each instance, and the server sets none",
		requireRefusal(t, err, v1.ReasonStorageSizeMissing),
	)

	server.Spec.Storage = nil
	_, err = Resolve(server, nil, nil)
	requireRefusal(t, err, v1.ReasonStorageSizeMissing)
}

func TestResolveRefusesAnEngineTheClassDoesNotServe(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Engine = "opensearch"

	_, err := Resolve(server, nil, nil)
	requireRefusal(t, err, v1.ReasonEngineNotServed)
}

func TestResolveTakesTheVersionOfTheServerOverTheRelease(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.ReleaseRef = "camunda-8-10"

	values, err := Resolve(server, nil, release("9.2.0"))
	require.NoError(t, err)
	assert.Equal(t, "9.4.1", values.Version)
}

func TestResolveTakesTheVersionOfTheRelease(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Version = ""
	server.Spec.ReleaseRef = "camunda-8-10"

	values, err := Resolve(server, nil, release("9.2.0"))
	require.NoError(t, err)
	assert.Equal(t, "9.2.0", values.Version)
}

func TestResolveNamesTheReleaseAndTheEngineWithoutAVersion(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Version = ""
	server.Spec.ReleaseRef = "camunda-8-10"
	empty := &v1.CamundaRelease{ObjectMeta: metav1.ObjectMeta{Name: "camunda-8-10"}}

	_, err := Resolve(server, nil, empty)
	assert.Equal(
		t,
		`CamundaRelease "camunda-8-10" has no version for the engine elasticsearch, and the server sets none`,
		requireRefusal(t, err, v1.ReasonInvalidReference),
	)
}

func TestResolveNamesTheEngineWithoutAVersionOrARelease(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Version = ""

	_, err := Resolve(server, nil, nil)
	assert.Equal(
		t,
		"the server sets no version for the engine elasticsearch and names no releaseRef",
		requireRefusal(t, err, v1.ReasonInvalidReference),
	)
}

// A server can serve clusters of every supported minor, so it takes the
// lowest floor of them, from its own version and from the release alike.
func TestResolveEnforcesTheVersionFloor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		version string
		allowed bool
	}{
		{"8.18.3", false},
		{"9.0.4", false},
		{"9.1.2", false},
		{"8.19.0", true},
		{"9.2.0", true},
		{"9.4.1", true},
	}

	for _, tt := range tests {
		for _, source := range []string{"spec", "release"} {
			t.Run(tt.version+" from the "+source, func(t *testing.T) {
				t.Parallel()

				server := resolveServer()
				server.Spec.ReleaseRef = "camunda-8-10"
				r := release(tt.version)
				if source == "spec" {
					server.Spec.Version = tt.version
					r = nil
				} else {
					server.Spec.Version = ""
				}

				values, err := Resolve(server, nil, r)
				if tt.allowed {
					require.NoError(t, err)
					assert.Equal(t, tt.version, values.Version)
					return
				}

				assert.Equal(
					t,
					"Camunda needs Elasticsearch 8.19 or later, or 9.2 or later: the server version is "+tt.version,
					requireRefusal(t, err, v1.ReasonUnsupportedVersion),
				)
			})
		}
	}
}

func TestResolveDefaultsTheInstancesToOne(t *testing.T) {
	t.Parallel()

	values, err := Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Equal(t, int32(1), values.Instances)

	server := resolveServer()
	server.Spec.Instances = new(int32(3))
	values, err = Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, int32(3), values.Instances)
}

func TestResolveTakesTheStorageClassOfTheServerOverTheSettings(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Storage.ClassName = new("encrypted")

	values, err := Resolve(server, &providersv1.ECKSettingsSpec{StorageClassName: new("standard")}, nil)
	require.NoError(t, err)
	require.NotNil(t, values.StorageClassName)
	assert.Equal(t, "encrypted", *values.StorageClassName)
}

func TestResolveTakesTheStorageClassOfTheSettings(t *testing.T) {
	t.Parallel()

	values, err := Resolve(resolveServer(), &providersv1.ECKSettingsSpec{StorageClassName: new("standard")}, nil)
	require.NoError(t, err)
	require.NotNil(t, values.StorageClassName)
	assert.Equal(t, "standard", *values.StorageClassName)

	values, err = Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Nil(t, values.StorageClassName, "no class anywhere is the default StorageClass")
}

func TestResolveTakesTheStorageSizeOfTheServer(t *testing.T) {
	t.Parallel()

	values, err := Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "20Gi", values.StorageSize.String())
}

func TestResolveMapsSizeToResourceRequirements(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Size.Resources.Limits = &v1.CPUAndMemory{Memory: new(resource.MustParse("4Gi"))}

	values, err := Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(
		t, &corev1.ResourceRequirements{
			Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("1")},
			Limits:   corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("4Gi")},
		}, values.Resources,
	)
}

func TestResolveDefaultsTheServiceAccountName(t *testing.T) {
	t.Parallel()

	values, err := Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "orders-search-es", values.ServiceAccountName)
	assert.Nil(t, values.ServiceAccountAnnotations)

	server := resolveServer()
	server.Spec.Identity = &v1.ServerIdentity{
		ServiceAccountName:        "orders-es",
		ServiceAccountAnnotations: map[string]string{"eks.amazonaws.com/role-arn": "arn"},
	}
	values, err = Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "orders-es", values.ServiceAccountName)
	assert.Equal(t, ServiceAccountName(server), values.ServiceAccountName)
	assert.Equal(t, map[string]string{"eks.amazonaws.com/role-arn": "arn"}, values.ServiceAccountAnnotations)
}

func TestResolveTakesTheFieldsOfTheServer(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: "orders-backups"}
	server.Spec.Suspend = true

	values, err := Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, v1.SearchEngineElasticsearch, values.Engine)
	assert.Equal(t, "orders-search", values.SearchConfig)
	assert.Equal(t, "orders-backups", values.BackupStorageRef)
	assert.True(t, values.Suspend)

	values, err = Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Empty(t, values.BackupStorageRef)
	assert.False(t, values.Suspend)
}

// fullSettings returns settings that set every field that Resolve reads.
func fullSettings() *providersv1.ECKSettingsSpec {
	return &providersv1.ECKSettingsSpec{
		Scheduling: &v1.SchedulingSpec{
			Tolerations: []corev1.Toleration{{Key: "search", Operator: corev1.TolerationOpExists}},
		},
		PodLabels:      map[string]string{"team": "orders"},
		PodAnnotations: map[string]string{"owner": "orders"},
		Monitoring:     &providersv1.MonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true}},
		ExtraEnv:       []corev1.EnvVar{{Name: "ES_JAVA_OPTS", Value: "-Xms1g"}},
		ExtraEnvFrom: []corev1.EnvFromSource{{
			ConfigMapRef: &corev1.ConfigMapEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "env"}},
		}},
		SecureSettings: []providersv1.SecureSettingsSource{{SecretName: "keystore"}},
		PersistentVolumeClaimRetentionPolicy: &v1.PersistentVolumeClaimRetentionPolicy{
			WhenDeleted: v1.RetainPersistentVolumeClaimRetentionPolicyType,
		},
	}
}

func TestResolveTakesThePodSettingsOfTheSettings(t *testing.T) {
	t.Parallel()

	settings := fullSettings()

	values, err := Resolve(resolveServer(), settings, nil)
	require.NoError(t, err)
	assert.Equal(t, settings.Scheduling, values.Scheduling)
	assert.Equal(t, settings.PodLabels, values.PodLabels)
	assert.Equal(t, settings.PodAnnotations, values.PodAnnotations)
	assert.Equal(t, settings.Monitoring, values.Monitoring)
	assert.Equal(t, settings.ExtraEnv, values.ExtraEnv)
	assert.Equal(t, settings.ExtraEnvFrom, values.ExtraEnvFrom)
	assert.Equal(t, settings.SecureSettings, values.SecureSettings)
	assert.Equal(t, settings.PersistentVolumeClaimRetentionPolicy, values.RetentionPolicy)
}

func TestResolveReadsNilSettingsAsEmpty(t *testing.T) {
	t.Parallel()

	values, err := Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Nil(t, values.Scheduling)
	assert.Empty(t, values.PodLabels)
	assert.Empty(t, values.PodAnnotations)
	assert.Nil(t, values.Monitoring)
	assert.Empty(t, values.ExtraEnv)
	assert.Empty(t, values.ExtraEnvFrom)
	assert.Empty(t, values.SecureSettings)
	assert.Nil(t, values.RetentionPolicy)
	assert.Nil(t, values.StorageClassName)
}

// The settings belong to the class and each of its servers shares them, so a
// renderer that changes its values must not reach them, nor the server or the
// release.
func TestResolvedSharesNoMemoryWithItsInputs(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.ReleaseRef = "camunda-8-10"
	server.Spec.Version = ""
	server.Spec.Storage.ClassName = new("encrypted")
	server.Spec.Identity = &v1.ServerIdentity{ServiceAccountAnnotations: map[string]string{"role": "arn"}}
	settings := fullSettings()
	r := release("9.4.1")
	wantServer, wantSettings, wantRelease := server.DeepCopy(), settings.DeepCopy(), r.DeepCopy()

	values, err := Resolve(server, settings, r)
	require.NoError(t, err)
	values.PodLabels["team"] = "changed"
	values.PodAnnotations["owner"] = "changed"
	values.ServiceAccountAnnotations["role"] = "changed"
	values.Scheduling.Tolerations[0].Key = "changed"
	values.Monitoring.ServiceMonitor.Enabled = false
	values.ExtraEnv[0].Value = "changed"
	values.ExtraEnvFrom[0].ConfigMapRef.Name = "changed"
	values.SecureSettings[0].SecretName = "changed"
	values.RetentionPolicy.WhenDeleted = v1.DeletePersistentVolumeClaimRetentionPolicyType
	*values.StorageClassName = "changed"
	values.StorageSize.Add(resource.MustParse("1Gi"))
	values.Resources.Requests[corev1.ResourceCPU] = resource.MustParse("8")

	assert.Equal(t, wantServer, server)
	assert.Equal(t, wantSettings, settings)
	assert.Equal(t, wantRelease, r)
}

func TestResolvedStorageClassSharesNoMemoryWithTheSettings(t *testing.T) {
	t.Parallel()

	settings := &providersv1.ECKSettingsSpec{StorageClassName: new("standard")}

	values, err := Resolve(resolveServer(), settings, nil)
	require.NoError(t, err)
	*values.StorageClassName = "changed"

	assert.Equal(t, "standard", *settings.StorageClassName)
}
