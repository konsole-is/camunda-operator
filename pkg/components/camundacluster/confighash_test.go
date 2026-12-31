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
	"regexp"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestConfigHashStableAndSensitive(t *testing.T) {
	t.Parallel()

	zeebe := func(in Input) Process { return Resolve(in.Effective)[0] }
	hash := func(in Input) string { return ConfigHash(in, zeebe(in)) }

	base := hash(fixtureDefault(t))
	assert.Regexp(t, regexp.MustCompile(`^[0-9a-f]{16}$`), base)
	assert.Equal(t, base, hash(fixtureDefault(t)), "same input, same hash")

	// The order of the hash inputs does not matter; the controller may pass
	// them in any order.
	reordered := fixtureDefault(t)
	reordered.HashInputs[0], reordered.HashInputs[1] = reordered.HashInputs[1], reordered.HashInputs[0]
	assert.Equal(t, base, hash(reordered))

	bumped := fixtureDefault(t)
	bumped.HashInputs[0] = "Secret/my-cluster-ns/es-user=13"
	assert.NotEqual(t, base, hash(bumped), "a changed Secret digest rolls the pods")

	url := fixtureDefault(t)
	url.Storage.Search.Endpoint = "https://other:9200"
	assert.NotEqual(t, base, hash(url), "an env value change rolls the pods")

	secretName := fixtureDefault(t)
	secretName.Storage.Search.CredentialsSecretRef.Name = "other-user"
	assert.NotEqual(t, base, hash(secretName), "a Secret reference change rolls the pods")

	envFrom := fixtureDefault(t)
	envFrom.Cluster.Spec.ExtraEnvFrom = nil
	envFrom.Effective = NewEffective(MergeSpec(envFrom.Cluster.Spec, mediumPreset(), mediumRelease()))
	assert.NotEqual(t, base, hash(envFrom), "an envFrom change rolls the pods")
}

// The active admin password feeds the hash of connectors only: connectors
// authenticate every call with it at runtime, while the unified processes
// read it once as the create-once initial user seed, so rolling them on a
// rotation would restart the brokers for nothing.
func TestConfigHashAdminPassword(t *testing.T) {
	t.Parallel()

	in := fixtureDefault(t)
	processes := Resolve(in.Effective)
	connectors := processes[len(processes)-1]
	require.Equal(t, ComponentConnectors, connectors.Component)
	zeebe := processes[0]

	base := ConfigHash(in, connectors)
	zeebeBase := ConfigHash(in, zeebe)

	rotated := fixtureDefault(t)
	rotated.AdminPasswordHash = PasswordHash("the-new-password")
	assert.NotEqual(t, base, ConfigHash(rotated, connectors), "a password change rolls connectors")
	assert.Equal(t, zeebeBase, ConfigHash(rotated, zeebe), "a password change does not roll the brokers")

	same := fixtureDefault(t)
	same.AdminPasswordHash = rotated.AdminPasswordHash
	assert.Equal(t, ConfigHash(rotated, connectors), ConfigHash(same, connectors), "same password, same hash")
}

// The connectors run under an account of their own and read nothing of a
// bucket, so a bucket change must not restart them.
func TestBucketChangeRollsTheClusterPodsOnly(t *testing.T) {
	t.Parallel()

	inputs := func(generation string) Input {
		in := separatedInput(t, s3Bucket(), nil)
		in.BucketHashInputs = []string{"ObjectStorageConfig/my-cluster-ns/my-backup-config=" + generation}
		return in
	}
	before := podTemplates(t, inputs("1"))
	after := podTemplates(t, inputs("2"))

	for _, process := range clusterProcesses {
		assert.NotEqual(t, before[process], after[process], "%s must roll", process)
	}
	assert.Equal(t, before[ComponentConnectors], after[ComponentConnectors], "the connectors must not roll")
}

// Before the bucket inputs had a field of their own, they sat in HashInputs.
// The processes of the cluster account must keep that hash, or every pod of
// a cluster with a bucket restarts on the operator upgrade.
func TestBucketHashInputsKeepTheHashOfTheClusterProcesses(t *testing.T) {
	t.Parallel()

	bucketInputs := []string{
		"ObjectStorageConfig/my-cluster-ns/my-backup-config=3",
		"Secret/my-cluster-ns/minio-keys=0123456789abcdef",
	}
	scoped := separatedInput(t, s3Bucket(), nil)
	scoped.HashInputs = []string{"Secret/my-cluster-ns/es-user=12", "SearchConfig/my-cluster-ns/es=1"}
	scoped.BucketHashInputs = bucketInputs
	shared := separatedInput(t, s3Bucket(), nil)
	shared.HashInputs = append(slices.Clone(scoped.HashInputs), bucketInputs...)

	for _, p := range Resolve(scoped.Effective) {
		if p.Component == ComponentConnectors {
			continue
		}
		assert.Equal(t, ConfigHash(shared, p), ConfigHash(scoped, p), p.Component)
	}
}

// PasswordHash never returns the password itself, and equal passwords hash
// equal so the config hash stays stable across reconciles.
func TestPasswordHash(t *testing.T) {
	t.Parallel()

	hash := PasswordHash("s3cret")
	assert.Regexp(t, regexp.MustCompile(`^[0-9a-f]{16}$`), hash)
	assert.NotContains(t, hash, "s3cret")
	assert.Equal(t, hash, PasswordHash("s3cret"))
	assert.NotEqual(t, hash, PasswordHash("other"))
	assert.Empty(t, PasswordHash(""), "no password, no hash input")
}

func TestPresetFingerprintIgnoresThePasswordRotation(t *testing.T) {
	t.Parallel()

	base := v1.CamundaClusterPresetSpec{
		Cluster: v1.CamundaClusterSpec{
			Version: "8.9.9",
			Auth:    &v1.ClusterAuthSpec{Basic: &v1.BasicAuthSpec{PasswordRotation: "2026-08"}},
		},
	}

	rotated := *base.DeepCopy()
	rotated.Cluster.Auth.Basic.PasswordRotation = "2026-09"

	other := *base.DeepCopy()
	other.Cluster.Version = "8.9.8"

	first, err := PresetFingerprint(base)
	require.NoError(t, err)
	second, err := PresetFingerprint(rotated)
	require.NoError(t, err)
	third, err := PresetFingerprint(other)
	require.NoError(t, err)

	assert.Equal(t, first, second, "a rotation renders nothing, so no process may roll for it")
	assert.NotEqual(t, first, third, "every other preset change still rolls the workloads")

	// The first rotation of a preset adds the block that carries it, so the
	// fingerprint must not see the wrapper either.
	none := v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{Version: "8.9.9"}}
	bare, err := PresetFingerprint(none)
	require.NoError(t, err)
	assert.Equal(t, bare, first, "adding the first rotation to a preset may not roll the workloads")

	// The address reaches the processes through the admin Secret, so it
	// renders nothing either.
	addressed := *base.DeepCopy()
	addressed.Cluster.Auth.Basic.AdminEmail = "team@example.com"
	withEmail, err := PresetFingerprint(addressed)
	require.NoError(t, err)
	assert.Equal(t, first, withEmail, "an admin email may not roll the workloads either")
}

// The connectors account of a preset reaches the connectors pods through
// their own ServiceAccount hash, so a change to it must not roll the other
// processes through the fingerprint.
func TestPresetFingerprintIgnoresTheConnectorsAccount(t *testing.T) {
	t.Parallel()

	none := v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{Version: "8.9.9"}}
	annotated := *none.DeepCopy()
	annotated.Cluster.Connectors = &v1.ConnectorsSpec{ServiceAccount: &v1.ServiceAccountSpec{
		Annotations: map[string]string{v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/connectors"},
	}}
	enabled := *annotated.DeepCopy()
	enabled.Cluster.Connectors.Enabled = new(true)
	enabledOnly := *none.DeepCopy()
	enabledOnly.Cluster.Connectors = &v1.ConnectorsSpec{Enabled: new(true)}

	bare, err := PresetFingerprint(none)
	require.NoError(t, err)
	withAccount, err := PresetFingerprint(annotated)
	require.NoError(t, err)
	assert.Equal(t, bare, withAccount, "the first connectors account of a preset may not roll the workloads")

	withEnabled, err := PresetFingerprint(enabled)
	require.NoError(t, err)
	onlyEnabled, err := PresetFingerprint(enabledOnly)
	require.NoError(t, err)
	assert.Equal(t, onlyEnabled, withEnabled)
	assert.NotEqual(t, bare, onlyEnabled, "every other connectors change still rolls the workloads")
}

// A budget is an object of its own beside the workload. A restart for it is
// the disruption that it exists to prevent.
func TestPresetFingerprintIgnoresTheDisruptionBudgets(t *testing.T) {
	t.Parallel()

	workload := v1.WorkloadSpec{PodDisruptionBudget: &v1.PodDisruptionBudgetSpec{MaxUnavailable: new(int32(2))}}
	budget := func(set func(*v1.CamundaClusterSpec)) v1.CamundaClusterPresetSpec {
		spec := v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{Version: "8.9.9"}}
		set(&spec.Cluster)

		return spec
	}
	bare, err := PresetFingerprint(budget(func(*v1.CamundaClusterSpec) {}))
	require.NoError(t, err)

	for name, preset := range map[string]v1.CamundaClusterPresetSpec{
		"zeebe": budget(func(c *v1.CamundaClusterSpec) { c.Zeebe = &v1.ZeebeSpec{WorkloadSpec: workload} }),
		"gateway": budget(func(c *v1.CamundaClusterSpec) {
			c.Gateway = &v1.GatewaySpec{WorkloadSpec: workload}
		}),
		"operate": budget(func(c *v1.CamundaClusterSpec) {
			c.Operate = &v1.WebAppSpec{WorkloadSpec: workload}
		}),
		"tasklist": budget(func(c *v1.CamundaClusterSpec) {
			c.Tasklist = &v1.WebAppSpec{WorkloadSpec: workload}
		}),
		"admin": budget(func(c *v1.CamundaClusterSpec) { c.Admin = &v1.WebAppSpec{WorkloadSpec: workload} }),
		"connectors": budget(func(c *v1.CamundaClusterSpec) {
			c.Connectors = &v1.ConnectorsSpec{WorkloadSpec: workload}
		}),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := PresetFingerprint(preset)
			require.NoError(t, err)
			assert.Equal(t, bare, got)
		})
	}

	partitions := budget(func(c *v1.CamundaClusterSpec) {
		c.Zeebe = &v1.ZeebeSpec{WorkloadSpec: workload, Partitions: new(int32(3))}
	})
	moved, err := PresetFingerprint(partitions)
	require.NoError(t, err)
	assert.NotEqual(t, bare, moved, "every other change of the same block still rolls the workloads")
}
