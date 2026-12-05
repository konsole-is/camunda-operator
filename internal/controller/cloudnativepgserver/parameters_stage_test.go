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

package cloudnativepgserver

import (
	"strings"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
)

// stageServer returns a server of generation 3 with no status.
func stageServer() *components.Server {
	return &components.Server{DatabaseServer: &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "orders-db", Namespace: "orders", Generation: 3},
	}}
}

// parametersReady returns ParametersReady of server.
func parametersReady(t *testing.T, server *components.Server) metav1.Condition {
	t.Helper()

	condition := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionParametersReady)
	require.NotNil(t, condition)

	return *condition
}

// A pass that stops after the refusals are known still reports them. An
// Unknown there would flap the condition on each such pass.
func TestFinishKeepsTheRefusalsThatTheSettlementFound(t *testing.T) {
	t.Parallel()

	server := stageServer()
	values := components.Resolved{
		Parameters:        map[string]string{"work_mem": "16MB"},
		RefusedParameters: map[string]string{"log_destination": "CloudNativePG refused it: fixed"},
	}
	stage := parametersStage{settled: &values}

	stage.finish(server)

	condition := parametersReady(t, server)
	assert.Equal(t, metav1.ConditionFalse, condition.Status)
	assert.Equal(t, v1.ReasonParameterRefused, condition.Reason)
	assert.Equal(t, int64(3), condition.ObservedGeneration)
	assert.Nil(t, server.Status.Parameters, "this pass applied nothing, so the last status stays")
}

func TestFinishIsUnknownWithoutARefusal(t *testing.T) {
	t.Parallel()

	for name, stage := range map[string]parametersStage{
		"before the settlement": {},
		"after the settlement":  {settled: &components.Resolved{Parameters: map[string]string{"work_mem": "16MB"}}},
	} {
		server := stageServer()

		stage.finish(server)

		condition := parametersReady(t, server)
		assert.Equal(t, metav1.ConditionUnknown, condition.Status, name)
		assert.Equal(t, v1.ReasonParametersNotChecked, condition.Reason, name)
	}
}

// appliedCell returns the cell of the parameters that the cluster component
// applied, set to parameters, or unset when parameters is nil.
func appliedCell(parameters map[string]string) *concepts.Data[map[string]string] {
	cell := concepts.NewData[map[string]string]("applied")
	if parameters != nil {
		cell.Set(parameters)
	}

	return cell
}

// read returns the look that read files from PostgreSQL.
func read(files map[string]components.FileSetting) parametersLook {
	return parametersLook{files: &FileSettings{Parameters: files}}
}

func TestFinishLeavesAStagedConditionAlone(t *testing.T) {
	t.Parallel()

	server := stageServer()
	var stage parametersStage
	stage.stage(
		server, components.Resolved{Parameters: map[string]string{"work_mem": "16MB"}},
		appliedCell(nil), read(map[string]components.FileSetting{"work_mem": {Value: "16MB"}}),
	)

	stage.finish(server)

	assert.Equal(t, v1.ReasonHealthy, parametersReady(t, server).Reason)
}

// status.parameters says what the provider got. A cluster whose apply did not
// happen, such as one of a name that another owner holds, still runs the
// parameters of the last apply.
func TestStageWritesStatusParametersOnlyAfterTheClusterApply(t *testing.T) {
	t.Parallel()

	values := components.Resolved{Parameters: map[string]string{"work_mem": "16MB"}}

	server := stageServer()
	server.Status.Parameters = map[string]string{"work_mem": "8MB"}
	var notApplied parametersStage
	notApplied.stage(server, values, appliedCell(nil), parametersLook{unchecked: "taken"})
	assert.Equal(t, map[string]string{"work_mem": "8MB"}, server.Status.Parameters)

	var applied parametersStage
	applied.stage(server, values, appliedCell(map[string]string{"work_mem": "16MB"}), parametersLook{unchecked: "x"})
	assert.Equal(t, map[string]string{"work_mem": "16MB"}, server.Status.Parameters)
}

// The files of a change come after the apply, and a read can fail. Either way
// nothing that the server watches reports the moment a new read can answer.
func TestStageAsksAgainUntilPostgreSQLConfirmsTheCurrentValues(t *testing.T) {
	t.Parallel()

	values := components.Resolved{Version: "17", Parameters: map[string]string{"work_mem": "16MB"}}
	tests := []struct {
		name   string
		look   parametersLook
		again  bool
		status metav1.ConditionStatus
	}{
		{"the files hold the values", read(map[string]components.FileSetting{"work_mem": {Value: "16MB"}}),
			false, metav1.ConditionTrue},
		{"the files hold the values before the change",
			read(map[string]components.FileSetting{"work_mem": {Value: "8MB"}}), true, metav1.ConditionUnknown},
		{"the read failed", parametersLook{unchecked: "no answer", again: true}, true, metav1.ConditionUnknown},
		{"the cluster is not ready", parametersLook{unchecked: "not ready"}, false, metav1.ConditionUnknown},
		{"PostgreSQL rejected the value",
			read(map[string]components.FileSetting{"work_mem": {Value: "16MB", Error: "bad"}}),
			true, metav1.ConditionFalse},
		{"the value waits for a restart",
			read(map[string]components.FileSetting{"work_mem": {Value: "16MB", Error: "bad", RestartOnly: true}}),
			true, metav1.ConditionUnknown},
		{"the value runs after the restart",
			read(map[string]components.FileSetting{"work_mem": {Value: "16MB", RestartOnly: true}}),
			false, metav1.ConditionTrue},
	}

	for _, tt := range tests {
		server := stageServer()
		var stage parametersStage

		again := stage.stage(server, values, appliedCell(values.Parameters), tt.look)

		assert.Equal(t, tt.again, again, tt.name)
		assert.Equal(t, tt.status, parametersReady(t, server).Status, tt.name)
	}
}

// A name of any length reaches the message. The CRD stores at most 32768
// characters, and a refused write freezes every condition of the server.
func TestStageKeepsTheMessageWithinTheLimitOfTheCRD(t *testing.T) {
	t.Parallel()

	server := stageServer()
	refused := map[string]string{}
	for i := range 200 {
		refused[strings.Repeat("x", 300)+string(rune('a'+i%26))+strings.Repeat("y", i)] = "refused"
	}
	var stage parametersStage

	stage.stage(server, components.Resolved{RefusedParameters: refused}, appliedCell(nil), read(nil))

	assert.LessOrEqual(t, len(parametersReady(t, server).Message), 32768)
}

// CloudNativePG writes extension_control_path merged with paths of its own,
// so the file holds the paths of the server at the end of a longer list.
func TestStageRecordsARejectedValueThatCloudNativePGRewrote(t *testing.T) {
	t.Parallel()

	server := stageServer()
	values := components.Resolved{
		Version:    "18",
		Parameters: map[string]string{"extension_control_path": "/ext", "work_mem": "16MB"},
	}
	var stage parametersStage

	stage.stage(server, values, appliedCell(values.Parameters), read(map[string]components.FileSetting{
		"extension_control_path": {Value: "$system:/extensions/x/share:/ext", Error: "bad"},
		"work_mem":               {Value: "16MB"},
	}))

	assert.Equal(
		t, map[string]components.RejectedParameter{
			"extension_control_path": {Value: "/ext", Major: "18", Cause: "bad"},
		}, server.RejectedParameters,
	)
}

// A value that waits for a restart is valid, so it stays on the cluster.
func TestStageReportsAValueThatWaitsForARestart(t *testing.T) {
	t.Parallel()

	server := stageServer()
	values := components.Resolved{Version: "18", Parameters: map[string]string{"max_connections": "300"}}
	var stage parametersStage

	stage.stage(server, values, appliedCell(values.Parameters), read(map[string]components.FileSetting{
		"max_connections": {Value: "300", Error: "setting could not be applied", RestartOnly: true},
	}))

	assert.Empty(t, server.RejectedParameters)
	condition := parametersReady(t, server)
	assert.Equal(t, v1.ReasonParameterPendingRestart, condition.Reason)
	assert.Contains(t, condition.Message, `max_connections: "300"`)
}

// A line that the server did not write, such as a name that PostgreSQL does
// not know, stops the whole file. The values of the server are not at fault,
// so they stay on the cluster.
func TestStageReportsAnErrorOfAnotherLineAndKeepsTheValues(t *testing.T) {
	t.Parallel()

	server := stageServer()
	values := components.Resolved{Version: "18", Parameters: map[string]string{"work_mem": "16MB"}}
	look := read(map[string]components.FileSetting{"work_mem": {Value: "16MB"}})
	look.files.FileErrors = []string{"custom.conf line 2 (bogus_setting): unrecognized configuration parameter"}
	var stage parametersStage

	again := stage.stage(server, values, appliedCell(values.Parameters), look)

	assert.False(t, again)
	assert.Empty(t, server.RejectedParameters)
	condition := parametersReady(t, server)
	assert.Equal(t, v1.ReasonParameterNotApplied, condition.Reason)
	assert.Contains(t, condition.Message, "bogus_setting")
}

// After a correction, PostgreSQL still reports the old file until
// CloudNativePG writes the new one. The error of the old value must not count
// against the corrected one.
func TestStageRecordsNoErrorOfTheFilesBeforeACorrection(t *testing.T) {
	t.Parallel()

	server := stageServer()
	values := components.Resolved{
		Version:    "18",
		Parameters: map[string]string{"extension_control_path": "/new", "work_mem": "16MB"},
	}
	var stage parametersStage

	again := stage.stage(server, values, appliedCell(values.Parameters), read(map[string]components.FileSetting{
		"extension_control_path": {Value: "$system:/old", Error: "bad"},
		"work_mem":               {Value: "lots", Error: "setting could not be applied"},
	}))

	assert.Empty(t, server.RejectedParameters)
	assert.True(t, again)
	assert.Equal(t, v1.ReasonParametersNotChecked, parametersReady(t, server).Reason)
}
