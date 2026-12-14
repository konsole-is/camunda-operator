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

package eck

import (
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/secret"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// healthyComponent returns a component whose condition is staged True on
// server, so conditions.Aggregate over it reports a True Ready.
func healthyComponent(t *testing.T, server *v1.SearchServer) *component.Component {
	t.Helper()

	return stagedComponent(t, server, metav1.ConditionTrue, "Healthy")
}

// stagedComponent returns a component whose condition is staged on server
// with status and reason.
func stagedComponent(
	t *testing.T,
	server *v1.SearchServer,
	status metav1.ConditionStatus,
	reason string,
) *component.Component {
	t.Helper()

	resource, err := secret.NewBuilder(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "test", Namespace: "default"},
	}).Build()
	require.NoError(t, err)

	comp, err := component.NewComponentBuilder().
		WithName("test").
		WithConditionType("TestReady").
		WithResource(resource).
		Build()
	require.NoError(t, err)

	meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
		Type: "TestReady", Status: status, Reason: reason, Message: "test",
	})

	return comp
}

// repositoryFailure is a failing SnapshotRepositoryReady condition, as a
// failed registration reports it.
func repositoryFailure(server *v1.SearchServer) metav1.Condition {
	return metav1.Condition{
		Type:               v1.ConditionSnapshotRepositoryReady,
		Status:             metav1.ConditionFalse,
		Reason:             v1.ReasonConnectionFailed,
		Message:            "registering snapshot repository: connection refused",
		ObservedGeneration: server.Generation,
	}
}

// A server whose components are all healthy but whose repository cannot be
// registered is not ready: its backups have nowhere to go.
func TestReadyWithRepositoryOverridesATrueReady(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{}
	comp := healthyComponent(t, server)
	failure := repositoryFailure(server)

	ready := ReadyWithRepository(server, failure, []*component.Component{comp})

	require.Equal(t, metav1.ConditionFalse, ready.Status)
	assert.Equal(t, v1.ReasonConnectionFailed, ready.Reason)
	assert.Equal(t, failure.Message, ready.Message)

	staged := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionSnapshotRepositoryReady)
	require.NotNil(t, staged, "the repository condition must be staged on the server")
	assert.Equal(t, metav1.ConditionFalse, staged.Status)
}

// A healthy repository leaves a True Ready untouched and stages its
// condition.
func TestReadyWithRepositoryKeepsATrueReadyWhenHealthy(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{}
	comp := healthyComponent(t, server)
	healthy := metav1.Condition{
		Type:   v1.ConditionSnapshotRepositoryReady,
		Status: metav1.ConditionTrue,
		Reason: v1.ReasonHealthy,
	}

	ready := ReadyWithRepository(server, healthy, []*component.Component{comp})

	assert.Equal(t, metav1.ConditionTrue, ready.Status)
	assert.True(t, meta.IsStatusConditionTrue(server.Status.Conditions, v1.ConditionSnapshotRepositoryReady))
}

// A server that is already failing keeps the component failure as its
// reason, because that is the failure to fix first.
func TestReadyWithRepositoryKeepsTheReasonOfAFalseReady(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{}
	comp := stagedComponent(t, server, metav1.ConditionFalse, string(component.Down))

	ready := ReadyWithRepository(server, repositoryFailure(server), []*component.Component{comp})

	assert.Equal(t, metav1.ConditionFalse, ready.Status)
	assert.Equal(t, string(component.Down), ready.Reason)
}

// A zero repository condition means the server takes no part in backups, so
// a condition left from an earlier bucket is removed.
func TestReadyWithRepositoryDropsAStaleCondition(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{}
	meta.SetStatusCondition(&server.Status.Conditions, repositoryFailure(server))

	ReadyWithRepository(server, metav1.Condition{}, nil)

	assert.Nil(t, meta.FindStatusCondition(server.Status.Conditions, v1.ConditionSnapshotRepositoryReady))
}
