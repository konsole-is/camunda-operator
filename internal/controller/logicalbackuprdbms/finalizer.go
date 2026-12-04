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

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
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

	gone, waiting, err := ownedchild.Delete[v1.DatabaseBackup](ctx, r.Client, r.APIReader, backup)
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
