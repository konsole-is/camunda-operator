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

package logicalrestorerdbms

import (
	"context"
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/databaserestore"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/restore"
)

// finalize deletes the DatabaseRestore of a deleted restore and waits until
// it is gone, then runs the hold finalizer that every restore kind shares.
// The pg_restore pod of the DatabaseRestore writes the database, and the hold
// of the restore keeps the cluster off it until then.
func (r *Reconciler) finalize(ctx context.Context, lrr *v1.LogicalRestoreRDBMS) (restore.Outcome, error) {
	if !controllerutil.ContainsFinalizer(lrr, restore.HoldFinalizer) {
		return restore.Outcome{}, nil
	}

	gone, waiting, err := r.deleteChild(ctx, lrr)
	if err != nil {
		return restore.Outcome{}, err
	}
	if waiting {
		// The recorder folds the repeats of one event into a series, so a
		// long wait shows as one event.
		r.EventRecorder.Eventf(
			lrr,
			nil,
			corev1.EventTypeNormal,
			eventReasonWaitingForChild,
			eventActionFinalize,
			"Deletion waits until DatabaseRestore %s is gone. It stops its pg_restore Job first",
			lrr.Name,
		)
	}
	if !gone {
		// The watch on owned DatabaseRestores wakes the restore when the
		// child goes. The poll is the safety net.
		return restore.Outcome{Wait: r.opts.PollInterval}, nil
	}

	return restore.FinalizeHold(
		ctx,
		r.Client,
		r.APIReader,
		r.opts.ClaimNamespace,
		lrr,
		labels.LogicalRestoreRDBMS(lrr.Name),
		lrr.Spec.TargetClusterRef.Name,
	)
}

// deleteChild deletes the DatabaseRestore of a deleted restore and reports
// whether it is gone from the live API, and whether it was in deletion
// already before this call. A DatabaseRestore of that name that the restore
// does not control is left alone and counts as gone.
func (r *Reconciler) deleteChild(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
) (gone, waiting bool, err error) {
	child, err := r.liveChild(ctx, lrr)
	switch {
	case err != nil:
		return false, false, err
	case child == nil:
		return true, false, nil
	case !child.DeletionTimestamp.IsZero():
		return false, true, nil
	}

	return false, false, r.deleteExact(ctx, child)
}

// childSettled reports whether the DatabaseRestore of an ended restore can
// write the database no more. A child that did not end is deleted, and it
// counts until it is gone, because it can still start a pod. A child that
// ended counts while an unfinished Job of it exists or a pod of it runs. The
// restore keeps its writer Lease and its claim until then, because the
// DatabaseRestore holds no Lease.
func (r *Reconciler) childSettled(ctx context.Context, lrr *v1.LogicalRestoreRDBMS) (bool, error) {
	child, err := r.liveChild(ctx, lrr)
	switch {
	case err != nil:
		return false, err
	case child == nil:
		return true, nil
	case !child.Terminal():
		if child.DeletionTimestamp.IsZero() {
			return false, r.deleteExact(ctx, child)
		}

		return false, nil
	}

	selector := client.MatchingLabels{databaserestore.RestoreUIDLabel: string(child.UID)}

	// A child reports Failed before it stops its Job, and an unfinished Job
	// can start another pod.
	var jobs batchv1.JobList
	if err := r.APIReader.List(ctx, &jobs, client.InNamespace(child.Namespace), selector); err != nil {
		return false, fmt.Errorf("listing the Jobs of DatabaseRestore %s: %w", client.ObjectKeyFromObject(child), err)
	}
	for i := range jobs.Items {
		if !finished(&jobs.Items[i]) {
			return false, nil
		}
	}

	var pods corev1.PodList
	if err := r.APIReader.List(ctx, &pods, client.InNamespace(child.Namespace), selector); err != nil {
		return false, fmt.Errorf("listing the pods of DatabaseRestore %s: %w", client.ObjectKeyFromObject(child), err)
	}
	for i := range pods.Items {
		if phase := pods.Items[i].Status.Phase; phase != corev1.PodSucceeded && phase != corev1.PodFailed {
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

// liveChild reads the DatabaseRestore that lrr controls from the live API, or
// returns nil when it has none.
func (r *Reconciler) liveChild(ctx context.Context, lrr *v1.LogicalRestoreRDBMS) (*v1.DatabaseRestore, error) {
	var child v1.DatabaseRestore
	err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(lrr), &child)
	switch {
	case apierrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("reading the DatabaseRestore: %w", err)
	case !metav1.IsControlledBy(&child, lrr):
		return nil, nil
	}

	return &child, nil
}

// deleteExact deletes child with a UID precondition, so a same-named
// stranger that lands in between answers Conflict and stays.
func (r *Reconciler) deleteExact(ctx context.Context, child *v1.DatabaseRestore) error {
	if err := r.Delete(
		ctx, child, client.Preconditions{UID: &child.UID},
	); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
		return fmt.Errorf("deleting the DatabaseRestore: %w", err)
	}

	return nil
}
