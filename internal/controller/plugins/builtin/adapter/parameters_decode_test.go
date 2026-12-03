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

package adapter

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

func TestMergePostgresParametersTakesEachOverrideOverTheBase(t *testing.T) {
	base := map[string]string{"work_mem": "8MB", "max_connections": "200"}
	overrides := map[string]string{"work_mem": "32MB", "log_min_duration_statement": "1s"}

	merged := MergePostgresParameters(base, overrides)

	assert.Equal(
		t, map[string]string{
			"work_mem":                   "32MB",
			"max_connections":            "200",
			"log_min_duration_statement": "1s",
		}, merged,
	)
	assert.Equal(t, "8MB", base["work_mem"], "the base is not changed")
}

// Each map fits the schema of the registration, and the merge does not fit
// the DatabaseServer. The API server would refuse the server on every pass.
func TestCheckPostgresParametersRefusesAMergeOverTheLimitOfTheServer(t *testing.T) {
	numbered := func(from, to int) map[string]string {
		m := map[string]string{}
		for i := from; i < to; i++ {
			m[fmt.Sprintf("custom.p%d", i)] = "on"
		}
		return m
	}

	require.NoError(t, CheckPostgresParameters(numbered(0, 64), nil))
	require.NoError(t, CheckPostgresParameters(numbered(0, 64), numbered(0, 64)), "the same names merge into one")
	require.NoError(t, CheckPostgresParameters(numbered(0, 40), numbered(30, 64)))

	err := CheckPostgresParameters(numbered(0, 40), numbered(40, 65))
	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
	assert.Contains(t, failure.Message, "hold 65 PostgreSQL parameters")
	assert.Contains(t, failure.Message, "at most 64")
}

func TestMergePostgresParametersOfNothingIsNil(t *testing.T) {
	assert.Nil(t, MergePostgresParameters(nil, nil))
	assert.Nil(t, MergePostgresParameters(map[string]string{}, nil))
	assert.Equal(
		t,
		map[string]string{"work_mem": "8MB"},
		MergePostgresParameters(nil, map[string]string{"work_mem": "8MB"}),
	)
}

func TestDecodeFieldsDecodesEachFieldByItsExactName(t *testing.T) {
	var name string
	var replicas *int32
	values := map[string]json.RawMessage{"name": json.RawMessage(`"a"`), "replicas": json.RawMessage(`3`)}

	err := DecodeFields(values, "spec.parameters.", map[string]any{"name": &name, "replicas": &replicas})

	require.NoError(t, err)
	assert.Equal(t, "a", name)
	require.NotNil(t, replicas)
	assert.Equal(t, int32(3), *replicas)
}

func TestDecodeFieldsDecodesNoValues(t *testing.T) {
	name := "kept"

	err := DecodeFields(nil, "spec.parameters.", map[string]any{"name": &name})

	require.NoError(t, err)
	assert.Equal(t, "kept", name)
}

func TestDecodeFieldsRefusesAFieldThatDoesNotDecode(t *testing.T) {
	type target struct {
		Size string `json:"size"`
	}
	tests := []struct {
		name, raw, field string
	}{
		{"a name in another case", `{"Name":"a"}`, "spec.parameters.Name"},
		{"an unknown name", `{"nodeCount":3}`, "spec.parameters.nodeCount"},
		{"a value of the wrong type", `{"name":3}`, "spec.parameters.name"},
		{"an unknown nested field", `{"nested":{"sise":"1Gi"}}`, "spec.parameters.nested"},
		{"a nested field in another case", `{"nested":{"Size":"1Gi"}}`, "Size"},
		{"a field twice", `{"nested":{"size":"1Gi","size":"2Gi"}}`, "size"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var values map[string]json.RawMessage
			require.NoError(t, json.Unmarshal([]byte(tt.raw), &values))
			var name string
			var nested target

			err := DecodeFields(values, "spec.parameters.", map[string]any{"name": &name, "nested": &nested})

			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
			assert.Contains(t, failure.Message, tt.field)
		})
	}
}
