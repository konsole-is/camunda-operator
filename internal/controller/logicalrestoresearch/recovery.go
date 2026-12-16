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

package logicalrestoresearch

import (
	"context"
	"time"

	"k8s.io/utils/ptr"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/restore"
)

const (
	// eventReasonRecoveryHeld records that a restore keeps its backend while
	// Elasticsearch recovers the snapshots that the restore asked for.
	eventReasonRecoveryHeld = "RecoveryHeld"
	// eventReasonRecoveryEnded records that the recovery ended and the
	// restore gave its backend back.
	eventReasonRecoveryEnded = "RecoveryEnded"
	// eventReasonRecoveryUnknown records that the restore gave its backend
	// back without reading the end of the recovery.
	eventReasonRecoveryUnknown = "RecoveryUnknown"
)

// finalize ends a deleted restore. It returns how long to wait before the
// next look, or zero once the finalizer is gone.
func (r *Reconciler) finalize(ctx context.Context, lrs *v1.LogicalRestoreSearch) (time.Duration, error) {
	if !lrs.Terminal() {
		r.holdForRecovery(lrs)
	}
	wait, err := r.holdRecovery(ctx, lrs)
	if err != nil || wait > 0 {
		return wait, err
	}

	// Only the recovery writes the Elasticsearch backend. A Job pod writes the
	// broker volumes, so a pod that keeps the restore does not keep the backend.
	if err := restore.ReleaseWriters(ctx, r.Client, r.APIReader, r.opts.ClaimNamespace, lrs); err != nil {
		return 0, err
	}

	finalized, err := restore.FinalizeHold(
		ctx,
		r.Client,
		r.APIReader,
		r.opts.ClaimNamespace,
		lrs,
		labels.LogicalRestoreSearch(lrs.Name),
		lrs.Spec.TargetClusterRef.Name,
	)

	return finalized.Wait, err
}

// holdForRecovery marks a restore that ends while Elasticsearch can still
// recover its snapshots as held.
func (r *Reconciler) holdForRecovery(lrs *v1.LogicalRestoreSearch) {
	if lrs.Status.Repository == "" || lrs.Status.RecoveryHeld != nil {
		return
	}

	lrs.Status.RecoveryHeld = new(true)
	r.EventRecorder.Eventf(
		lrs,
		nil,
		corev1.EventTypeNormal,
		eventReasonRecoveryHeld,
		restore.EventActionRestore,
		"The restore keeps its backend until the search engine finishes the recovery of the restored indices",
	)
}

// holdRecovery keeps a held restore on its backend while Elasticsearch
// recovers the restored indices. It returns how long to wait before the next
// look, or zero once the hold is over and the caller can release the backend.
func (r *Reconciler) holdRecovery(ctx context.Context, lrs *v1.LogicalRestoreSearch) (time.Duration, error) {
	if !ptr.Deref(lrs.Status.RecoveryHeld, false) {
		return 0, nil
	}

	wait, err := r.keepWriter(ctx, lrs)
	if err != nil {
		return 0, err
	}

	state, failure, err := r.readRecovery(ctx, lrs)
	if err != nil {
		return 0, err
	}

	now := metav1.Now()
	switch {
	case failure != nil:
		if lrs.Status.RecoveryUnknownSince == nil {
			lrs.Status.RecoveryUnknownSince = &now
		}
		if now.Sub(lrs.Status.RecoveryUnknownSince.Time) < r.opts.MidRunGrace {
			return wait, nil
		}
		r.EventRecorder.Eventf(
			lrs,
			nil,
			corev1.EventTypeWarning,
			eventReasonRecoveryUnknown,
			restore.EventActionRestore,
			"The restore gives its backend back, but the search engine can still recover the restored indices. "+
				"It did not read the recovery for %s: %s",
			r.opts.MidRunGrace,
			failure.Message,
		)
	case state == esadmin.RestoreInProgress:
		lrs.Status.RecoveryUnknownSince = nil

		return wait, nil
	case state == esadmin.RestoreStranded:
		r.EventRecorder.Eventf(
			lrs,
			nil,
			corev1.EventTypeNormal,
			eventReasonRecoveryEnded,
			restore.EventActionRestore,
			"The search engine recovers no more of the restored indices, and the restore gives its backend back. "+
				"A restored primary shard gets no node, so its index stays red",
		)
	default:
		r.EventRecorder.Eventf(
			lrs,
			nil,
			corev1.EventTypeNormal,
			eventReasonRecoveryEnded,
			restore.EventActionRestore,
			"The search engine finished the recovery of the restored indices, and the restore gives its backend back",
		)
	}

	lrs.Status.RecoveryHeld = new(false)
	lrs.Status.RecoveryUnknownSince = nil

	return 0, nil
}

func (r *Reconciler) keepWriter(ctx context.Context, lrs *v1.LogicalRestoreSearch) (time.Duration, error) {
	if lrs.Status.Backend == "" {
		return r.opts.PollInterval, nil
	}
	// A look that released the registration can crash before the cleared hold
	// is in status, so the next look registers it again.
	err := restore.RegisterWriter(
		ctx,
		r.Client,
		r.APIReader,
		r.opts.ClaimNamespace,
		lrs.Status.Backend,
		lrs.Status.Contract,
		lrs,
		lrs.Status.TargetClusterUID,
	)

	return r.opts.PollInterval, err
}

// readRecovery reads how far Elasticsearch recovered the indices that the
// restore replaces. A failure says that the recovery cannot be read.
func (r *Reconciler) readRecovery(
	ctx context.Context,
	lrs *v1.LogicalRestoreSearch,
) (esadmin.RestoreState, *conditions.PreCheckFailure, error) {
	cluster, failure, err := restore.ResolveCluster(
		ctx,
		r.APIReader,
		types.NamespacedName{Namespace: lrs.Namespace, Name: lrs.Spec.TargetClusterRef.Name},
		lrs.Status.TargetClusterUID,
	)
	if err != nil || failure != nil {
		return "", failure, err
	}

	storage, backend, failure, err := r.resolveStorage(ctx, cluster)
	if err != nil || failure != nil {
		return "", failure, err
	}

	// A target that moved to another Elasticsearch cannot answer for the recovery on the pinned one.
	if failure := restore.MovedBackend(cluster, backend, lrs.Status.Backend); failure != nil {
		return "", failure, nil
	}

	admin, failure, err := clusterstorage.SearchAdmin(ctx, r.APIReader, storage)
	if err != nil || failure != nil {
		return "", failure, err
	}

	// A restore that ended before it recorded its snapshots can have asked
	// for an Optimize snapshot, so it reads the Optimize indices too.
	snapshots := lrs.Status.RestoredSnapshots
	optimize := len(snapshots) == 0 || logicalbackup.HasOptimizeSnapshot(snapshots)

	progress, err := admin.RestoreProgress(ctx, logicalbackup.CamundaIndexPatterns(optimize))
	if err != nil {
		return "", elasticsearchFailure("reading the recovery of the restored indices", err), nil
	}

	return progress.State, nil, nil
}
