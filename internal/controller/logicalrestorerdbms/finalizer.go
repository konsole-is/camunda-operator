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

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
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

	gone, waiting, err := ownedchild.Delete[v1.DatabaseRestore](ctx, r.Client, r.APIReader, lrr)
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
