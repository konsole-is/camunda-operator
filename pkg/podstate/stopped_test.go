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

package podstate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/konsole-is/camunda-operator/pkg/podstate"
)

// job is the Job "dump" under selector with the given condition set to True.
// An empty condition leaves the Job running.
func job(condition batchv1.JobConditionType) *batchv1.Job {
	j := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: "dump", Namespace: namespace, Labels: selector}}
	if condition != "" {
		j.Status.Conditions = []batchv1.JobCondition{{Type: condition, Status: corev1.ConditionTrue}}
	}

	return j
}

// podIn is a pod under selector in the given phase.
func podIn(name string, phase corev1.PodPhase) *corev1.Pod {
	p := pod(name)
	p.Status.Phase = phase

	return p
}

func TestStopped(t *testing.T) {
	other := podIn("other", corev1.PodRunning)
	other.Labels = map[string]string{"camunda.io/component": "other"}

	tests := []struct {
		name    string
		objects []client.Object
		stopped bool
	}{
		{"nothing under the selector", []client.Object{other}, true},
		{"a running Job", []client.Object{job("")}, false},
		{"a suspended Job", []client.Object{job(batchv1.JobSuspended)}, false},
		{"a completed Job and a running pod", []client.Object{
			job(batchv1.JobComplete), podIn("dump-1", corev1.PodRunning),
		}, false},
		{"a failed Job and a pending pod", []client.Object{
			job(batchv1.JobFailed), podIn("dump-1", corev1.PodPending),
		}, false},
		{"a pod without a Job", []client.Object{podIn("dump-1", corev1.PodRunning)}, false},
		{"a completed Job and a succeeded pod", []client.Object{
			job(batchv1.JobComplete), podIn("dump-1", corev1.PodSucceeded),
		}, true},
		{"a failed Job and failed pods", []client.Object{
			job(batchv1.JobFailed), podIn("dump-1", corev1.PodFailed), podIn("dump-2", corev1.PodFailed),
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(podScheme(t)).WithObjects(tt.objects...).Build()

			stopped, err := podstate.Stopped(t.Context(), c, namespace, selector)
			require.NoError(t, err)
			assert.Equal(t, tt.stopped, stopped)
		})
	}
}
