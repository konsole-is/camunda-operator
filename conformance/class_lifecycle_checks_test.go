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

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// readyServer returns a server of generation 3 with Ready=True for that
// generation and reason.
func readyServer(reason string) *v1.DatabaseServer {
	return &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Generation: 3},
		Status: v1.DatabaseServerStatus{Conditions: []metav1.Condition{{
			Type:               v1.ConditionReady,
			Status:             metav1.ConditionTrue,
			Reason:             reason,
			ObservedGeneration: 3,
		}}},
	}
}

func TestSuspendProblemNeedsTheReasonSuspendedWhileSuspended(t *testing.T) {
	assert.NoError(t, suspendProblem(readyServer(reasonSuspended), true))
	assert.EqualError(
		t,
		suspendProblem(readyServer(v1.ReasonHealthy), true),
		"the Ready condition has the reason Healthy, not Suspended",
	)
}

func TestSuspendProblemNeedsAnotherReasonAfterTheResume(t *testing.T) {
	assert.NoError(t, suspendProblem(readyServer(v1.ReasonHealthy), false))
	assert.EqualError(
		t,
		suspendProblem(readyServer(reasonSuspended), false),
		"the Ready condition still has the reason Suspended",
	)
}

func TestSuspendProblemNeedsReadyForTheGeneration(t *testing.T) {
	server := readyServer(reasonSuspended)
	server.Generation = 4

	assert.ErrorContains(t, suspendProblem(server, true), "observedGeneration 3, and the server has generation 4")
}
