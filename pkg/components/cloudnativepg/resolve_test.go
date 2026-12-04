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

// resolveServer returns a server of the shipped class named orders-db that
// asks for one CPU, version 17, and 20Gi of storage.
func resolveServer() *v1.DatabaseServer {
	return &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "orders-db", Namespace: "orders"},
		Spec: v1.DatabaseServerSpec{
			Class:   ShippedClass,
			Version: "17",
			Size: &v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Requests: &v1.CPUAndMemory{CPU: new(resource.MustParse("1"))},
			}},
			Storage:              &v1.DatabaseServerStorage{Size: new(resource.MustParse("20Gi"))},
			DatabaseServerConfig: "orders-db",
		},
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

func TestResolveTakesTheStorageClassOfTheServerOverTheSettings(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Storage.ClassName = new("encrypted")

	values, err := Resolve(server, &providersv1.CloudNativePGSettingsSpec{StorageClassName: new("standard")}, nil)
	require.NoError(t, err)
	require.NotNil(t, values.StorageClassName)
	assert.Equal(t, "encrypted", *values.StorageClassName)
}

func TestResolveTakesTheStorageClassOfTheSettings(t *testing.T) {
	t.Parallel()

	values, err := Resolve(
		resolveServer(),
		&providersv1.CloudNativePGSettingsSpec{StorageClassName: new("standard")},
		nil,
	)
	require.NoError(t, err)
	require.NotNil(t, values.StorageClassName)
	assert.Equal(t, "standard", *values.StorageClassName)

	values, err = Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Nil(t, values.StorageClassName, "no class anywhere is the default StorageClass")
}

func TestResolveDefaultsTheServiceAccountName(t *testing.T) {
	t.Parallel()

	values, err := Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "orders-db-postgres", values.ServiceAccountName)

	server := resolveServer()
	server.Spec.Identity = &v1.DatabaseServerIdentity{
		ServiceAccountName:        "orders-pg",
		ServiceAccountAnnotations: map[string]string{"eks.amazonaws.com/role-arn": "arn"},
	}
	values, err = Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "orders-pg", values.ServiceAccountName)
	assert.Equal(t, map[string]string{"eks.amazonaws.com/role-arn": "arn"}, values.ServiceAccountAnnotations)
}

func TestResolveTakesTheReleaseVersionUnderTheServer(t *testing.T) {
	t.Parallel()

	release := &v1.CamundaReleaseSpec{DatabaseServer: &v1.ReleaseDatabaseServerSpec{Version: "16"}}

	values, err := Resolve(resolveServer(), nil, release)
	require.NoError(t, err)
	assert.Equal(t, "17", values.Version, "the version of the server wins")

	server := resolveServer()
	server.Spec.Version = ""
	values, err = Resolve(server, nil, release)
	require.NoError(t, err)
	assert.Equal(t, "16", values.Version)
}

func TestResolveRefusesAServerWithoutResources(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Size = &v1.DatabaseServerSize{InstanceClass: "db.t4g.medium"}

	_, err := Resolve(server, nil, nil)
	message := requireRefusal(t, err, v1.ReasonSizeFormMissing)
	assert.Contains(t, message, "size.resources")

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
	message := requireRefusal(t, err, v1.ReasonStorageSizeMissing)
	assert.Contains(t, message, "spec.storage.size")
	assert.Contains(t, message, ShippedClass)

	server.Spec.Storage = nil
	_, err = Resolve(server, nil, nil)
	requireRefusal(t, err, v1.ReasonStorageSizeMissing)
}

func TestResolveTakesTheStorageSizeOfTheServer(t *testing.T) {
	t.Parallel()

	values, err := Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "20Gi", values.StorageSize.String())
}

func TestResolveRefusesPITRWithoutBackupStorage(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.PITR = &v1.DatabaseServerPITR{RetentionDays: 7}

	_, err := Resolve(server, nil, nil)
	message := requireRefusal(t, err, v1.ReasonBackupStorageMissing)
	assert.Contains(t, message, "backupStorage.objectStorageRef")
}

func TestResolveArchivesOnlyWithPITRAndBackupStorage(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.BackupStorage = &v1.DatabaseServerBackupStorage{ObjectStorageRef: "orders-backups"}

	values, err := Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Nil(t, values.Archive, "a bucket without pitr asks for no archive")

	server.Spec.PITR = &v1.DatabaseServerPITR{RetentionDays: 7}
	values, err = Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(
		t, &Archive{
			ObjectStorageRef:    "orders-backups",
			RetentionPeriodDays: 7,
			BaseBackupSchedule:  DefaultBaseBackupSchedule,
		}, values.Archive,
	)
}

func TestResolveTakesTheBaseBackupScheduleOfTheSettings(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.PITR = &v1.DatabaseServerPITR{RetentionDays: 7}
	server.Spec.BackupStorage = &v1.DatabaseServerBackupStorage{ObjectStorageRef: "orders-backups"}
	settings := &providersv1.CloudNativePGSettingsSpec{
		Archive: &providersv1.CloudNativePGArchive{BaseBackupSchedule: "0 30 3 * * *"},
	}

	values, err := Resolve(server, settings, nil)
	require.NoError(t, err)
	require.NotNil(t, values.Archive)
	assert.Equal(t, "0 30 3 * * *", values.Archive.BaseBackupSchedule)
}

func TestResolveMapsSizeToResourceRequirements(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Size.Resources.Limits = &v1.CPUAndMemory{Memory: new(resource.MustParse("2Gi"))}

	values, err := Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(
		t, &corev1.ResourceRequirements{
			Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("1")},
			Limits:   corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("2Gi")},
		}, values.Resources,
	)
}

// A server can serve clusters of every supported minor, so it takes the
// lowest PostgreSQL floor of them.
func TestResolveRefusesAVersionBelowTheLowestFloor(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Version = "13"
	_, err := Resolve(server, nil, nil)
	assert.Contains(
		t,
		requireRefusal(t, err, v1.ReasonInvalidReference),
		"PostgreSQL 13 is not supported: Camunda needs PostgreSQL 14 or later",
	)

	server.Spec.Version = ""
	_, err = Resolve(server, nil, nil)
	assert.Contains(t, requireRefusal(t, err, v1.ReasonInvalidReference), "sets no version")

	server.Spec.Version = "14"
	_, err = Resolve(server, nil, nil)
	assert.NoError(t, err)
}

func TestResolveTakesThePodSettingsAndTheImageOfTheSettings(t *testing.T) {
	t.Parallel()

	settings := &providersv1.CloudNativePGSettingsSpec{
		ImageRepository: "mirror.example.com/postgresql/",
		WALStorageSize:  new(resource.MustParse("8Gi")),
		PodLabels:       map[string]string{"team": "orders"},
		Monitoring: &providersv1.CloudNativePGMonitoring{
			PodMonitor: &v1.PodMonitorSpec{Enabled: true},
		},
	}

	values, err := Resolve(resolveServer(), settings, nil)
	require.NoError(t, err)
	assert.Equal(t, "mirror.example.com/postgresql", values.ImageRepository)
	assert.Equal(t, resource.MustParse("8Gi"), *values.WALStorageSize)
	assert.Equal(t, map[string]string{"team": "orders"}, values.PodLabels)
	assert.True(t, values.PodMonitor.Enabled)

	values, err = Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Equal(t, DefaultImageRepository, values.ImageRepository)
	assert.Equal(t, int32(1), values.Instances)
}

// The settings belong to the class and are shared by each of its servers, so
// a renderer that changes its values must not reach them.
func TestResolvedSharesNoMemoryWithTheSettings(t *testing.T) {
	t.Parallel()

	settings := &providersv1.CloudNativePGSettingsSpec{
		PodLabels:      map[string]string{"team": "orders"},
		WALStorageSize: new(resource.MustParse("8Gi")),
	}

	values, err := Resolve(resolveServer(), settings, nil)
	require.NoError(t, err)
	values.PodLabels["team"] = "changed"
	*values.WALStorageSize = resource.MustParse("1Gi")

	assert.Equal(t, "orders", settings.PodLabels["team"])
	assert.Equal(t, resource.MustParse("8Gi"), *settings.WALStorageSize)
}
