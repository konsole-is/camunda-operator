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

package podstate

import (
	"context"
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Stopped reports whether every Job under selector in namespace reached its
// Complete or Failed condition, and every pod under selector succeeded or
// failed. A Job that has not finished can start another pod. reader must read
// the API server directly, because a cached look can miss a Job that was just
// created.
func Stopped(
	ctx context.Context,
	reader client.Reader,
	namespace string,
	selector client.MatchingLabels,
) (bool, error) {
	var jobs batchv1.JobList
	if err := reader.List(ctx, &jobs, client.InNamespace(namespace), selector); err != nil {
		return false, fmt.Errorf("listing the Jobs in %s: %w", namespace, err)
	}
	for i := range jobs.Items {
		if !JobFinished(&jobs.Items[i]) {
			return false, nil
		}
	}

	var pods corev1.PodList
	if err := reader.List(ctx, &pods, client.InNamespace(namespace), selector); err != nil {
		return false, fmt.Errorf("listing the pods in %s: %w", namespace, err)
	}
	for i := range pods.Items {
		if phase := pods.Items[i].Status.Phase; phase != corev1.PodSucceeded && phase != corev1.PodFailed {
			return false, nil
		}
	}

	return true, nil
}

// JobFinished reports whether job reached its Complete or Failed condition.
func JobFinished(job *batchv1.Job) bool {
	for _, condition := range job.Status.Conditions {
		done := condition.Type == batchv1.JobComplete || condition.Type == batchv1.JobFailed
		if done && condition.Status == corev1.ConditionTrue {
			return true
		}
	}

	return false
}
