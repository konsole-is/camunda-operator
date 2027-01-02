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
	"maps"
	"slices"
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
			Size: &v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: new(resource.MustParse("1"))},
			}},
			Storage:              &v1.ServerStorage{Size: new(resource.MustParse("20Gi"))},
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
	server.Spec.Identity = &v1.ServerIdentity{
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

	release := &v1.ReleaseDatabaseServerSpec{Version: "16"}

	server := resolveServer()
	server.Spec.Version = "017"
	values, err := Resolve(server, nil, release)
	require.NoError(t, err)
	assert.Equal(t, "17", values.Version, "the version of the server wins")

	server.Spec.Version = ""
	release.Version = "016"
	values, err = Resolve(server, nil, release)
	require.NoError(t, err)
	assert.Equal(t, "16", values.Version)
}

// TestResolveKeepsTheServerMajor covers a restart and a Git sync after an upgrade.
func TestResolveKeepsTheServerMajor(t *testing.T) {
	t.Parallel()

	release := &v1.ReleaseDatabaseServerSpec{Version: "18"}
	server := resolveServer()
	server.Status.InitialVersion = "17"
	server.Spec.Version = ""

	values, err := Resolve(server, nil, release)
	require.NoError(t, err)
	assert.Equal(t, "17", values.Version)

	server.Status.Version = "18"
	server.Status.InitialVersionExplicit = true
	server.Spec.Version = "17"
	values, err = Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "18", values.Version)
}

func TestResolveRefusesAServerWithoutResources(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Size = &v1.ServerSize{InstanceClass: "db.t4g.medium"}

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
	server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: "orders-backups"}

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
	server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: "orders-backups"}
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
	assert.Equal(
		t,
		"Camunda needs PostgreSQL 14 or later: the server version is 13",
		requireRefusal(t, err, v1.ReasonUnsupportedVersion),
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

func TestResolveMergesTheParametersOfTheServerOverTheSettingsOneByOne(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Parameters = map[string]string{"work_mem": "16MB", "max_connections": "300"}
	settings := &providersv1.CloudNativePGSettingsSpec{Parameters: map[string]string{
		"work_mem":                   "8MB",
		"log_min_duration_statement": "1s",
	}}

	values, err := Resolve(server, settings, nil)
	require.NoError(t, err)
	assert.Equal(
		t, map[string]string{
			"work_mem":                   "16MB",
			"max_connections":            "300",
			"log_min_duration_statement": "1s",
		}, values.Parameters,
	)
	assert.Empty(t, values.RefusedParameters)
}

func TestResolveHasNoParametersWhenNothingSetsOne(t *testing.T) {
	t.Parallel()

	values, err := Resolve(resolveServer(), nil, nil)
	require.NoError(t, err)
	assert.Empty(t, values.Parameters)
	assert.Empty(t, values.RefusedParameters)
}

// PostgreSQL reads a parameter name in any case, and the denylist of the API
// compares exact names. A name with an upper-case letter can pass the
// denylist as PORT, so it never reaches the provider.
func TestResolveRefusesAParameterNameWithAnUpperCaseLetter(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Parameters = map[string]string{"PORT": "5433", "work_mem": "16MB"}
	settings := &providersv1.CloudNativePGSettingsSpec{Parameters: map[string]string{"Shared_Buffers": "1GB"}}

	values, err := Resolve(server, settings, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"work_mem": "16MB"}, values.Parameters)
	assert.ElementsMatch(t, []string{"PORT", "Shared_Buffers"}, slices.Collect(maps.Keys(values.RefusedParameters)))
	assert.Equal(t, invalidParameterNameCause, values.RefusedParameters["PORT"])
}

// ParametersReady carries the cause, so it must name the rule that a name
// breaks, the first character too.
func TestResolveNamesTheRuleThatARefusedNameBreaks(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"1work_mem", "pg_stat_statements.1max"} {
		server := resolveServer()
		server.Spec.Parameters = map[string]string{name: "1"}

		values, err := Resolve(server, nil, nil)

		require.NoError(t, err)
		assert.Contains(t, values.RefusedParameters[name], "starts with a letter or _, also after the dot", name)
	}
}

// CloudNativePG writes each name and value into the configuration file of
// PostgreSQL, where a space, a tab, or a line break can write a line of its
// own, and PostgreSQL trims "wal_level " to wal_level. None of them reaches
// the provider, whichever layer sets it.
func TestResolveRefusesANameOrValueThatCanWriteALineOfItsOwn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		parameters map[string]string
		refused    string
		cause      string
	}{
		{"a trailing space", map[string]string{"wal_level ": "minimal"}, "wal_level ", invalidParameterNameCause},
		{"a tab", map[string]string{"work_mem\t": "1MB"}, "work_mem\t", invalidParameterNameCause},
		{
			"a line break in the name",
			map[string]string{"work_mem = '1MB'\narchive_command": "sh"},
			"work_mem = '1MB'\narchive_command",
			invalidParameterNameCause,
		},
		{"a NUL", map[string]string{"work_mem\x00": "1MB"}, "work_mem\x00", invalidParameterNameCause},
		{"a leading digit", map[string]string{"1work_mem": "1MB"}, "1work_mem", invalidParameterNameCause},
		{"two dots", map[string]string{"a.b.c": "1"}, "a.b.c", invalidParameterNameCause},
		{"a denied name", map[string]string{"archive_command": "sh"}, "archive_command", deniedParameterCause},
		{
			"a name of CloudNativePG",
			map[string]string{"cnpg.config_sha256": "x"},
			"cnpg.config_sha256",
			deniedParameterCause,
		},
		{
			"a backslash in the value",
			map[string]string{"search_path": `a\b`},
			"search_path",
			invalidParameterValueCause,
		},
		{
			"a line break in the value",
			map[string]string{"work_mem": "1MB'\narchive_command = 'sh"},
			"work_mem",
			invalidParameterValueCause,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			for _, layer := range []string{"server", "settings"} {
				server := resolveServer()
				settings := &providersv1.CloudNativePGSettingsSpec{}
				parameters := maps.Clone(tt.parameters)
				parameters["work_mem_other"] = "2MB"
				if layer == "server" {
					server.Spec.Parameters = parameters
				} else {
					settings.Parameters = parameters
				}

				values, err := Resolve(server, settings, nil)
				require.NoError(t, err)
				assert.Equal(t, map[string]string{"work_mem_other": "2MB"}, values.Parameters, layer)
				assert.Equal(t, map[string]string{tt.refused: tt.cause}, values.RefusedParameters, layer)
			}
		})
	}
}

func TestResolveGivesTheProviderAnExtensionParameter(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Parameters = map[string]string{"pg_stat_statements.max": "10000"}

	values, err := Resolve(server, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"pg_stat_statements.max": "10000"}, values.Parameters)
	assert.Empty(t, values.RefusedParameters)
}

// The value that wins for a name is the one that is checked, so a valid value
// of the server replaces a refused default of the class.
func TestResolveGivesTheServerValueOverARefusedClassDefault(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Parameters = map[string]string{"work_mem": "16MB"}
	settings := &providersv1.CloudNativePGSettingsSpec{Parameters: map[string]string{"work_mem": "8MB\nport = 1"}}

	values, err := Resolve(server, settings, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"work_mem": "16MB"}, values.Parameters)
	assert.Empty(t, values.RefusedParameters)
}

// A refused value of the server does not fall back to the class default of
// the same name: the server runs without that parameter, as ParametersReady
// says.
func TestResolveLeavesARefusedNameOffWhateverTheOtherLayerSets(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Parameters = map[string]string{"work_mem": "1MB\nport = 1"}
	settings := &providersv1.CloudNativePGSettingsSpec{Parameters: map[string]string{"work_mem": "8MB"}}

	values, err := Resolve(server, settings, nil)
	require.NoError(t, err)
	assert.Empty(t, values.Parameters)
	assert.Equal(t, map[string]string{"work_mem": invalidParameterValueCause}, values.RefusedParameters)
}

func TestResolvedParametersShareNoMemoryWithTheServerOrTheSettings(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Parameters = map[string]string{"work_mem": "16MB"}
	settings := &providersv1.CloudNativePGSettingsSpec{Parameters: map[string]string{"max_connections": "200"}}

	values, err := Resolve(server, settings, nil)
	require.NoError(t, err)
	values.Parameters["work_mem"] = "1MB"
	values.Parameters["max_connections"] = "1"

	assert.Equal(t, "16MB", server.Spec.Parameters["work_mem"])
	assert.Equal(t, "200", settings.Parameters["max_connections"])
}
