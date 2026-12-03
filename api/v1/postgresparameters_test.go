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

package v1_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The contract, the archive, the replication, and the rollback depend on
// these names, so a new list must still hold each of them.
func TestDeniedPostgresParametersHoldWhatTheOperatorAndTheProviderSet(t *testing.T) {
	t.Parallel()

	denied := v1.DeniedPostgresParameters()

	for _, name := range []string{
		"port", "listen_addresses",
		"ssl", "ssl_cert_file", "ssl_key_file", "ssl_ca_file",
		"archive_mode", "archive_command", "archive_library", "restore_command",
		"wal_level",
		"hot_standby", "primary_conninfo", "primary_slot_name", "synchronous_standby_names",
		"recovery_target", "recovery_target_action", "recovery_target_inclusive", "recovery_target_lsn",
		"recovery_target_name", "recovery_target_time", "recovery_target_timeline", "recovery_target_xid",
	} {
		assert.Contains(t, denied, name)
	}
	assert.True(t, slices.IsSorted(denied), "the list is sorted")
	for _, name := range denied {
		assert.Equal(t, strings.ToLower(name), name, "PostgreSQL names are compared in lower case")
	}
}

func TestDeniedPostgresParametersIsACopy(t *testing.T) {
	t.Parallel()

	denied := v1.DeniedPostgresParameters()
	denied[0] = "changed"

	assert.NotEqual(t, "changed", v1.DeniedPostgresParameters()[0])
}

// controller-gen reads the rule from a marker, which cannot name a Go
// constant. Each field that carries the rule must state the literal that the
// list gives, so the CRDs and the registration schemas refuse the same names.
func TestTheParameterFieldsStateTheRuleOfTheList(t *testing.T) {
	t.Parallel()

	marker := "// +kubebuilder:validation:XValidation:rule=\"" + v1.DeniedPostgresParametersRule +
		"\",messageExpression=\"" + v1.DeniedPostgresParametersMessage + "\""

	for _, file := range []string{"databaseserver_types.go", "../providers/v1/cloudnativepgsettings_types.go"} {
		source, err := os.ReadFile(file)
		require.NoError(t, err)

		assert.Equal(t, 1, strings.Count(string(source), marker), file)
	}
}

func TestTheRuleNamesEachDeniedParameter(t *testing.T) {
	t.Parallel()

	for _, name := range v1.DeniedPostgresParameters() {
		assert.Contains(t, v1.DeniedPostgresParametersRule, "'"+name+"'")
		assert.Contains(t, v1.DeniedPostgresParametersMessage, "'"+name+"'")
	}
}

func TestParametersReadyVocabularyIsStable(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "ParametersReady", v1.ConditionParametersReady)
	assert.Equal(t, "ParameterRefused", v1.ReasonParameterRefused)
	assert.Equal(t, "ParameterNotApplied", v1.ReasonParameterNotApplied)
}
