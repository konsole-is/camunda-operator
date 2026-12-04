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

package conformance

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// validClassConfig returns a config that passes validation, for the tests to
// break one field at a time.
func validClassConfig() ClassConfig {
	return ClassConfig{
		Class:     "managed-postgres",
		Namespace: "conformance-managed-postgres",
		Server: v1.DatabaseServerSpec{
			Version: "17",
			Size: &v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Requests: &v1.CPUAndMemory{CPU: new(resource.MustParse("100m"))},
			}},
			PITR:          &v1.DatabaseServerPITR{RetentionDays: 1},
			BackupStorage: &v1.DatabaseServerBackupStorage{ObjectStorageRef: "conformance-bucket"},
		},
		SizeForm: SizeFormResources,
	}
}

func TestClassConfigValidateAcceptsTheValidConfig(t *testing.T) {
	assert.NoError(t, validClassConfig().validate())
}

func TestClassConfigValidateRefusesEachBrokenField(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(c *ClassConfig)
		message string
	}{
		{"an empty class", func(c *ClassConfig) { c.Class = "" }, "class is empty"},
		{"an empty namespace", func(c *ClassConfig) { c.Namespace = "" }, "namespace is empty"},
		{"server.class set", func(c *ClassConfig) { c.Server.Class = "other" }, "server.class"},
		{
			"server.databaseServerConfig set",
			func(c *ClassConfig) { c.Server.DatabaseServerConfig = "orders" },
			"server.databaseServerConfig",
		},
		{"a suspended server", func(c *ClassConfig) { c.Server.Suspend = true }, "set server.suspend to false"},
		{"an empty version", func(c *ClassConfig) { c.Server.Version = "" }, "server.version is empty"},
		{
			"the size form resources without size.resources",
			func(c *ClassConfig) { c.Server.Size = &v1.DatabaseServerSize{InstanceClass: "db.t4g.medium"} },
			"server.size.resources is unset",
		},
		{
			"the size form instanceClass without size.instanceClass",
			func(c *ClassConfig) { c.SizeForm = SizeFormInstanceClass },
			"server.size.instanceClass is unset",
		},
		{"an unknown size form", func(c *ClassConfig) { c.SizeForm = "memory" }, `sizeForm "memory"`},
		{"a negative timeout", func(c *ClassConfig) { c.Timeouts.Quiet = -time.Second }, "timeout Quiet is negative"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validClassConfig()
			tt.mutate(&cfg)

			assert.ErrorContains(t, cfg.validate(), tt.message)
		})
	}
}

func TestClassConfigValidateRefusesAServerWithoutPITRAndNamesEachCheckThatNeedsIt(t *testing.T) {
	cfg := validClassConfig()
	cfg.Server.PITR = nil

	err := cfg.validate()

	assert.ErrorContains(t, err, "server.pitr is unset, and CLASS-RESTORE-SPAN needs it")
	assert.ErrorContains(t, err, "server.pitr is unset, and CLASS-RECOVERY needs it")
}

func TestClassConfigValidateNamesOnlyTheCheckThatIsNotSkippedForAServerWithoutPITR(t *testing.T) {
	cfg := validClassConfig()
	cfg.Server.PITR = nil
	cfg.Skip = []Skip{{ID: ClassRecovery, Reason: "the class publishes recovery external"}}

	err := cfg.validate()

	assert.ErrorContains(t, err, "CLASS-RESTORE-SPAN")
	assert.NotContains(t, err.Error(), "CLASS-RECOVERY")
}

func TestClassConfigValidateAcceptsAServerWithoutPITRWhenBothRecoveryChecksAreSkipped(t *testing.T) {
	cfg := validClassConfig()
	cfg.Server.PITR = nil
	cfg.Skip = []Skip{
		{ID: ClassRestoreSpan, Reason: "the class keeps no backups"},
		{ID: ClassRecovery, Reason: "the class keeps no backups"},
	}

	assert.NoError(t, cfg.validate())
}

func TestClassConfigValidateAcceptsAClassThatReadsEitherSizeForm(t *testing.T) {
	cfg := validClassConfig()
	cfg.SizeForm = ""
	cfg.Server.Size = nil

	assert.NoError(t, cfg.validate())
}

func TestClassTimeoutsWithDefaultsFillsEachZeroField(t *testing.T) {
	got := ClassTimeouts{Ready: time.Minute}.withDefaults()

	want := ClassTimeouts{
		Status:   2 * time.Minute,
		Ready:    time.Minute,
		Recovery: 30 * time.Minute,
		Suspend:  15 * time.Minute,
		Deletion: 15 * time.Minute,
		Quiet:    30 * time.Second,
	}
	assert.Equal(t, want, got)
}

func TestPlanClassRefusesASkipOfAMandatoryCheckAndOfACheckThatIsNotAClassCheck(t *testing.T) {
	cfg := validClassConfig()
	cfg.Skip = []Skip{
		{ID: ClassContract, Reason: "the class has no contract"},
		{ID: ReqLogs, Reason: "a check of the registration suite"},
	}

	_, err := planClass(cfg, classChecks)

	require.Error(t, err)
	assert.ErrorContains(t, err, `skip "CLASS-CONTRACT" names a mandatory check`)
	assert.ErrorContains(t, err, `skip "REQ-LOGS" names no check`)
}

func TestPlanClassKeepsTheReasonOfASkippableCheck(t *testing.T) {
	cfg := validClassConfig()
	cfg.Skip = []Skip{{ID: ClassContractReachable, Reason: "the runner cannot reach the database network"}}

	steps, err := planClass(cfg, classChecks)
	require.NoError(t, err)

	for _, st := range steps {
		if st.check.ID == ClassContractReachable {
			assert.Equal(t, "the runner cannot reach the database network", st.skipReason)
			continue
		}
		assert.Empty(t, st.skipReason, "check %s", st.check.ID)
	}
}
