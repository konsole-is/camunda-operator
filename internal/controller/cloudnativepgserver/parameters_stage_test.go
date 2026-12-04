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

func TestFinishLeavesAStagedConditionAlone(t *testing.T) {
	t.Parallel()

	server := stageServer()
	var stage parametersStage
	stage.stage(server, components.Resolved{Parameters: map[string]string{"work_mem": "16MB"}}, RejectedSettings{}, "")

	stage.finish(server)

	assert.Equal(t, v1.ReasonHealthy, parametersReady(t, server).Reason)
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

	stage.stage(server, components.Resolved{RefusedParameters: refused}, RejectedSettings{}, "")

	assert.LessOrEqual(t, len(parametersReady(t, server).Message), 32768)
}

// CloudNativePG writes extension_control_path merged with a value of its
// own, so the file never holds the value of the server.
func TestStageRecordsARejectedValueThatCloudNativePGRewrote(t *testing.T) {
	t.Parallel()

	server := stageServer()
	values := components.Resolved{
		Version:    "18",
		Parameters: map[string]string{"extension_control_path": "/ext", "work_mem": "16MB"},
	}
	found := RejectedSettings{Parameters: map[string]components.RejectedParameter{
		"extension_control_path": {Value: "$system:/ext:/image", Cause: "bad"},
		"work_mem":               {Value: "8MB", Cause: "stale"},
	}}
	var stage parametersStage

	stage.stage(server, values, found, "")

	assert.Equal(
		t, map[string]components.RejectedParameter{
			"extension_control_path": {Value: "/ext", Major: "18", Cause: "bad"},
		}, server.RejectedParameters, "a value of work_mem from before this apply is not recorded",
	)
}
