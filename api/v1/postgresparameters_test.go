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

package v1

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The contract, the archive, the replication, and the rollback depend on
// these names, so a new list must still hold each of them.
func TestDeniedPostgresParametersHoldWhatTheOperatorAndTheProviderSet(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"port", "listen_addresses",
		"ssl", "ssl_cert_file", "ssl_key_file", "ssl_ca_file",
		"archive_mode", "archive_command", "archive_library", "restore_command",
		"wal_level",
		"hot_standby", "primary_conninfo", "primary_slot_name", "synchronous_standby_names",
		"recovery_target", "recovery_target_action", "recovery_target_inclusive", "recovery_target_lsn",
		"recovery_target_name", "recovery_target_time", "recovery_target_timeline", "recovery_target_xid",
	} {
		assert.Contains(t, deniedPostgresParameters, name)
	}
	assert.True(t, slices.IsSorted(deniedPostgresParameters), "the list is sorted")
	assert.False(t, DeniedPostgresParameter("work_mem"))
	assert.False(t, DeniedPostgresParameter("pg_stat_statements.max"))
	assert.True(t, DeniedPostgresParameter("cnpg.config_sha256"), "CloudNativePG keeps the cnpg. names")
	assert.Contains(t, DeniedPostgresParametersRule, "k.startsWith('cnpg.')")
	for _, name := range deniedPostgresParameters {
		assert.True(t, DeniedPostgresParameter(name), name)
		assert.True(t, ValidPostgresParameterName(name), name)
		assert.Contains(t, DeniedPostgresParametersRule, "'"+name+"'")
		assert.Contains(t, DeniedPostgresParametersMessage, "'"+name+"'")
	}
}

func TestDeniedPostgresParametersGivesACopyOfTheList(t *testing.T) {
	t.Parallel()

	denied := DeniedPostgresParameters()
	assert.Equal(t, deniedPostgresParameters, denied)
	assert.Len(t, denied, 23)
	assert.Contains(t, denied, "wal_level")
	assert.Contains(t, denied, "port")

	denied[0] = "work_mem"
	assert.Equal(t, "archive_command", DeniedPostgresParameters()[0])
	assert.False(t, DeniedPostgresParameter("work_mem"))
}

// controller-gen reads the rules from markers, which cannot name a Go
// constant. Each field that carries the rules must state the literals that
// this file gives, so the CRDs and the registration schemas refuse the same
// names. The name and value rules are not on the CRDs: a map key and a map
// value have no length limit, so their cost exceeds the budget of the API
// server.
func TestTheParameterFieldsStateTheRulesOfThisFile(t *testing.T) {
	t.Parallel()

	markers := []string{
		"// +kubebuilder:validation:MaxProperties=" + strconv.Itoa(MaxPostgresParameters),
		"// +kubebuilder:validation:XValidation:rule=\"" + DeniedPostgresParametersRule +
			"\",messageExpression=\"" + DeniedPostgresParametersMessage + "\"",
	}

	for _, file := range []string{"databaseserver_types.go", "../providers/v1/cloudnativepgsettings_types.go"} {
		source, err := os.ReadFile(file)
		require.NoError(t, err)

		for _, marker := range markers {
			assert.Equal(t, 1, strings.Count(string(source), marker), "%s: %s", file, marker)
		}
	}
}

func TestValidPostgresParameterName(t *testing.T) {
	t.Parallel()

	for name, valid := range map[string]bool{
		"work_mem":                      true,
		"_private":                      true,
		"pg_stat_statements.max":        true,
		"auto_explain.log_min_duration": true,
		"port ":                         false,
		" port":                         false,
		"wal\tlevel":                    false,
		"work_mem\narchive_command":     false,
		"work_mem\x00":                  false,
		"1work_mem":                     false,
		"Work_Mem":                      false,
		"a.b.c":                         false,
		"a.":                            false,
		".a":                            false,
		"a.1b":                          false,
		"work-mem":                      false,
		"":                              false,
	} {
		assert.Equal(t, valid, ValidPostgresParameterName(name), "%q", name)
	}
}

func TestValidPostgresParameterValue(t *testing.T) {
	t.Parallel()

	for value, valid := range map[string]bool{
		"16MB":       true,
		"":           true,
		"'%m [%p] '": true,
		// CloudNativePG 1.29.0 writes a backslash in a form that PostgreSQL
		// cannot read, and then PostgreSQL applies none of the file.
		`C:\path`:            false,
		"x\narchive_command": false,
		"x\r":                false,
		"x\t":                false,
		"x\x00":              false,
		"x\x7f":              false,
	} {
		assert.Equal(t, valid, ValidPostgresParameterValue(value), "%q", value)
	}
}

func TestParametersReadyVocabularyIsStable(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "ParametersReady", ConditionParametersReady)
	assert.Equal(t, "ParameterRefused", ReasonParameterRefused)
	assert.Equal(t, "ParameterNotApplied", ReasonParameterNotApplied)
	assert.Equal(t, "ParametersNotChecked", ReasonParametersNotChecked)
}
