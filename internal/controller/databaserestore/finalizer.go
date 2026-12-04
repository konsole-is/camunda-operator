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

package databaserestore

import (
	"context"
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaserestore"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// finalize removes the Job of a deleted restore, waits until every pod of the
// Job is gone, then removes the writer Lease. The Lease goes last, so no
// CamundaCluster starts on the database while a pg_restore pod still writes
// it.
func (r *Reconciler) finalize(ctx context.Context, restore *v1.DatabaseRestore) (hold, error) {
	if !controllerutil.ContainsFinalizer(restore, Finalizer) {
		return settle, nil
	}

	gone, err := r.deleteJob(ctx, restore)
	if err != nil {
		return settle, err
	}
	if !gone {
		return shortly, nil
	}

	if err := storagewriter.ReleaseAll(ctx, r.Client, r.APIReader, r.opts.ClaimNamespace, restore.UID); err != nil {
		return settle, err
	}

	var current v1.DatabaseRestore
	if err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(restore), &current); err != nil {
		return settle, client.IgnoreNotFound(err)
	}
	if !controllerutil.RemoveFinalizer(&current, Finalizer) {
		return settle, nil
	}
	err = r.Update(ctx, &current)
	switch {
	case apierrors.IsConflict(err):
		return shortly, nil
	case err != nil:
		return settle, client.IgnoreNotFound(err)
	}

	return settle, nil
}

// deleteJob deletes the Job of the restore. It reports whether the Job and
// every pod of the restore are gone from the live API. A Job of another
// restore under the same name stays. The pods are selected by the UID of
// this restore, whichever Job holds the name now.
func (r *Reconciler) deleteJob(ctx context.Context, restore *v1.DatabaseRestore) (bool, error) {
	key := types.NamespacedName{Namespace: restore.Namespace, Name: components.JobName(restore)}

	var job batchv1.Job
	err := r.APIReader.Get(ctx, key, &job)
	switch {
	case err != nil && !apierrors.IsNotFound(err):
		return false, fmt.Errorf("reading the pg_restore Job: %w", err)
	case err == nil && components.JobBelongsTo(&job, restore):
		if job.DeletionTimestamp.IsZero() {
			// The UID precondition makes the read and the delete one step. A
			// same-named stranger that lands in between answers Conflict and
			// stays.
			if err := r.Delete(
				ctx, &job,
				client.PropagationPolicy(metav1.DeletePropagationBackground),
				client.Preconditions{UID: &job.UID},
			); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
				return false, fmt.Errorf("deleting the pg_restore Job: %w", err)
			}
		}

		return false, nil
	}

	pods, err := r.podsOf(ctx, restore)
	if err != nil {
		return false, err
	}

	return len(pods) == 0, nil
}

// stopJob deletes the Job of an ended restore while the Job still runs, and
// reports whether the Job can start no pod and no pod of the restore runs any
// more. An unfinished Job of the restore counts until it is gone, because it
// can still start a pod. A Job that finished on its own stays, so that its
// logs stay. The pods of a Job that ended remain in a final phase, and they
// write nothing.
func (r *Reconciler) stopJob(ctx context.Context, restore *v1.DatabaseRestore) (bool, error) {
	key := types.NamespacedName{Namespace: restore.Namespace, Name: components.JobName(restore)}

	var job batchv1.Job
	err := r.APIReader.Get(ctx, key, &job)
	switch {
	case err != nil && !apierrors.IsNotFound(err):
		return false, fmt.Errorf("reading the pg_restore Job: %w", err)
	case err == nil && components.JobBelongsTo(&job, restore) && !finished(&job):
		if job.DeletionTimestamp.IsZero() {
			// The UID precondition makes the read and the delete one step.
			if err := r.Delete(
				ctx, &job,
				client.PropagationPolicy(metav1.DeletePropagationBackground),
				client.Preconditions{UID: &job.UID},
			); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
				return false, fmt.Errorf("deleting the pg_restore Job: %w", err)
			}
		}

		return false, nil
	}

	pods, err := r.podsOf(ctx, restore)
	if err != nil {
		return false, err
	}
	for i := range pods {
		if phase := pods[i].Status.Phase; phase != corev1.PodSucceeded && phase != corev1.PodFailed {
			return false, nil
		}
	}

	return true, nil
}

// finished reports whether job reached its Complete or Failed condition.
func finished(job *batchv1.Job) bool {
	for _, condition := range job.Status.Conditions {
		done := condition.Type == batchv1.JobComplete || condition.Type == batchv1.JobFailed
		if done && condition.Status == corev1.ConditionTrue {
			return true
		}
	}

	return false
}

// podsOf lists every pod of the restore in the live API, by the restore UID
// that the pod template carries.
func (r *Reconciler) podsOf(ctx context.Context, restore *v1.DatabaseRestore) ([]corev1.Pod, error) {
	var pods corev1.PodList
	if err := r.APIReader.List(
		ctx,
		&pods,
		client.InNamespace(restore.Namespace),
		client.MatchingLabels{components.RestoreUIDLabel: string(restore.UID)},
	); err != nil {
		return nil, fmt.Errorf("listing the pods of the pg_restore Job: %w", err)
	}

	return pods.Items, nil
}
