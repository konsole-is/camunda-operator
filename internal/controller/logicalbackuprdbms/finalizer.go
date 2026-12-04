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

package logicalbackuprdbms

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/podstate"
)

// finalize removes the DatabaseBackup of a deleted backup and waits until it
// is gone. The DatabaseBackup removes the dump, so the backup stays until
// its dump is gone, and the cluster does not have to exist. It never touches
// Zeebe backups. They belong to the continuous range that a point-in-time
// restore consumes.
func (r *LogicalBackupRDBMSReconciler) finalize(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (hold, error) {
	if !controllerutil.ContainsFinalizer(backup, logicalbackup.Finalizer) {
		return settle, nil
	}

	gone, waiting, err := r.deleteChild(ctx, backup)
	if err != nil {
		return settle, err
	}
	if waiting {
		// The recorder folds the repeats of one event into a series, so a
		// long wait shows as one event.
		r.EventRecorder.Eventf(
			backup,
			nil,
			corev1.EventTypeNormal,
			eventReasonWaitingForChild,
			eventActionFinalize,
			"Deletion waits until DatabaseBackup %s is gone. It removes the dump first",
			backup.Name,
		)
	}
	if !gone {
		// The watch on owned DatabaseBackups wakes the backup when the child
		// goes. The poll is the safety net.
		return hold{after: r.opts.RetryInterval}, nil
	}

	// The claim is released before the finalizer is removed. This also holds
	// for a backup that claimed the cluster but never flushed an id.
	if err := r.releaseClaim(ctx, backup); err != nil {
		return settle, err
	}

	return settle, r.releaseFinalizer(ctx, backup)
}

// deleteChild deletes the DatabaseBackup of the backup and reports whether it
// is gone from the live API, and whether it was in deletion already before
// this call. A DatabaseBackup of that name that this backup does not control
// is left alone and counts as gone.
func (r *LogicalBackupRDBMSReconciler) deleteChild(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (gone, waiting bool, err error) {
	child, err := r.liveChild(ctx, backup)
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

// childSettled reports whether the DatabaseBackup of an ended backup can read
// the database no more. A child that did not end is deleted, and it counts
// until it is gone, because it can still start a pod. A child that ended
// counts while an unfinished Job of it exists or a pod of it runs. The backup
// keeps its claim until then.
func (r *LogicalBackupRDBMSReconciler) childSettled(ctx context.Context, backup *v1.LogicalBackupRDBMS) (bool, error) {
	child, err := r.liveChild(ctx, backup)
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

	// A child reports Failed before it stops its Job.
	stopped, err := podstate.Stopped(
		ctx, r.APIReader, child.Namespace, client.MatchingLabels{databasebackup.BackupUIDLabel: string(child.UID)},
	)
	if err != nil {
		return false, fmt.Errorf("checking the pods of DatabaseBackup %s: %w", client.ObjectKeyFromObject(child), err)
	}

	return stopped, nil
}

// liveChild reads the DatabaseBackup that backup controls from the live API,
// or returns nil when it has none.
func (r *LogicalBackupRDBMSReconciler) liveChild(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (*v1.DatabaseBackup, error) {
	var child v1.DatabaseBackup
	err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(backup), &child)
	switch {
	case apierrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("reading the DatabaseBackup: %w", err)
	case !metav1.IsControlledBy(&child, backup):
		return nil, nil
	}

	return &child, nil
}

// deleteExact deletes child with a UID precondition, so a same-named
// stranger that lands in between answers Conflict and stays.
func (r *LogicalBackupRDBMSReconciler) deleteExact(ctx context.Context, child *v1.DatabaseBackup) error {
	if err := r.Delete(
		ctx, child, client.Preconditions{UID: &child.UID},
	); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
		return fmt.Errorf("deleting the DatabaseBackup: %w", err)
	}

	return nil
}

// releaseFinalizer removes the finalizer against the live object and retries
// a write conflict. The deletion itself updates the object concurrently, and
// cleanup must not run again over a resolvable conflict.
func (r *LogicalBackupRDBMSReconciler) releaseFinalizer(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) error {
	key := client.ObjectKeyFromObject(backup)

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		var current v1.LogicalBackupRDBMS
		if err := r.Get(ctx, key, &current); err != nil {
			return client.IgnoreNotFound(err)
		}
		if !controllerutil.RemoveFinalizer(&current, logicalbackup.Finalizer) {
			return nil
		}

		return r.Update(ctx, &current)
	})
}
