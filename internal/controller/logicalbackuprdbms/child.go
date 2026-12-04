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
	"errors"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	camundacluster "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	components "github.com/konsole-is/camunda-operator/pkg/components/logicalbackuprdbms"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
)

// errClusterReplaced reports that the cluster of a started backup is not the
// cluster that admitted it. It is terminal: the old cluster is gone for good.
var errClusterReplaced = errors.New("the CamundaCluster was replaced")

// dump creates the DatabaseBackup of the backup once and mirrors it to
// completion. A dependency that stopped resolving before the creation holds
// the backup for the mid-run grace, then fails it. A Running backup must
// either finish or terminalize. It must never park.
func (r *LogicalBackupRDBMSReconciler) dump(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (hold, error) {
	// The read is live. A cache that missed the creation must not make a
	// recorded child look gone, and a second create must not race a stale
	// view.
	var child v1.DatabaseBackup
	err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(backup), &child)
	switch {
	case err == nil:
		return r.adopt(ctx, backup, &child)
	case !apierrors.IsNotFound(err):
		return settle, fmt.Errorf("reading the DatabaseBackup: %w", err)
	case backup.Status.DatabaseBackup != "":
		// The recorded child is gone before it reported, so someone deleted
		// it. The controller cannot trust that the dump uploaded.
		r.fail(backup, fmt.Sprintf(
			"the DatabaseBackup %s disappeared before it completed", backup.Status.DatabaseBackup,
		))

		return settle, nil
	}

	return r.createChild(ctx, backup)
}

// createChild re-resolves the dump dependencies and creates the
// DatabaseBackup. It runs once per backup. Afterwards the controller tracks
// the child and never re-creates it.
func (r *LogicalBackupRDBMSReconciler) createChild(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (hold, error) {
	res, failure, err := r.resolveRunning(ctx, backup)
	if errors.Is(err, errClusterReplaced) {
		r.fail(backup, err.Error())

		return settle, nil
	}
	if err != nil {
		return settle, err
	}
	if failure != nil {
		return r.holdRunning(backup, failure)
	}
	r.recovered(backup)

	child := components.BuildDatabaseBackup(components.DatabaseBackupInput{
		Backup:           backup,
		Cluster:          res.cluster,
		ClusterDump:      res.clusterDump,
		AccountPodLabels: camundacluster.ClusterAccountPodLabels(res.cluster),
	})
	if err := controllerutil.SetControllerReference(backup, child, r.Scheme); err != nil {
		return settle, fmt.Errorf("owning the DatabaseBackup: %w", err)
	}

	return r.claimChild(ctx, backup, child)
}

// resolveRunning re-resolves what the Dumping step needs. It reuses the
// admission resolution against the pinned bucket. It reports a failure that
// the user must see. holdRunning bounds how long that failure can hold the
// backup.
func (r *LogicalBackupRDBMSReconciler) resolveRunning(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (*dumpResolution, *conditions.PreCheckFailure, error) {
	cluster, failure, err := r.runningCluster(ctx, backup)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	if wrong := clusterstorage.Require(cluster, clusterstorage.KindDatabase, consumer); wrong != nil {
		return nil, wrong.PreCheck(v1.ReasonInvalidReference), nil
	}

	storage, unresolved, err := clusterstorage.Lookup(ctx, r.APIReader, cluster)
	if err != nil {
		return nil, nil, err
	}
	if unresolved != nil {
		return nil, unresolved.PreCheck(v1.ReasonInvalidReference), nil
	}

	// The same invariants that admission checked, right before createChild
	// creates the DatabaseBackup. Between the flush of admission and this
	// reconcile, the cluster can start a rollout, or its backup store can
	// move. A child created then dumps the wrong database or uploads
	// elsewhere, and the Zeebe step finds out only afterwards.
	if failure := logicalbackup.ClusterConverged(cluster); failure != nil {
		return nil, failure, nil
	}
	if failure, err := r.workloadUnchanged(ctx, backup, cluster); err != nil || failure != nil {
		return nil, failure, err
	}
	bucket, failure, err := r.pinnedBucket(ctx, backup, cluster)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	return r.resolveDump(ctx, backup, &logicalbackup.PreCheckResult{
		Cluster: cluster,
		Storage: storage,
		Bucket:  bucket,
	})
}

// runningCluster reads the cluster of a started backup and checks that it is
// the cluster that admitted the backup, by UID. A cluster that was deleted
// and created again under the same name is another cluster with other
// primary storage, whatever its config hash says. A gone cluster is a
// mid-run failure that the grace bounds. A replaced cluster returns
// errClusterReplaced, and the caller fails the backup at once.
func (r *LogicalBackupRDBMSReconciler) runningCluster(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (*v1.CamundaCluster, *conditions.PreCheckFailure, error) {
	var cluster v1.CamundaCluster
	if err := r.APIReader.Get(
		ctx,
		types.NamespacedName{Namespace: backup.Namespace, Name: backup.Spec.ClusterRef.Name},
		&cluster,
	); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, logicalbackup.InvalidReference(
				"CamundaCluster %s/%s does not exist", backup.Namespace, backup.Spec.ClusterRef.Name,
			), nil
		}

		return nil, nil, fmt.Errorf("reading the cluster: %w", err)
	}
	if backup.Status.ClusterUID != "" && cluster.UID != backup.Status.ClusterUID {
		return nil, nil, fmt.Errorf(
			"%w: CamundaCluster %s/%s admitted the backup with UID %s and now has UID %s, "+
				"so the dump and the Zeebe backup would not pair",
			errClusterReplaced, cluster.Namespace, cluster.Name, backup.Status.ClusterUID, cluster.UID,
		)
	}

	return &cluster, nil, nil
}

// claimChild creates the DatabaseBackup as an identity claim: create-only,
// never SSA. This deviates from the apply rule of the repo on purpose. A
// forced apply after a NotFound is not atomic. It takes over a same-named
// DatabaseBackup that lands in between, before adopt can check its owner. On
// AlreadyExists, the controller reads the winner and adopts it only when
// this backup controls it.
func (r *LogicalBackupRDBMSReconciler) claimChild(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
	child *v1.DatabaseBackup,
) (hold, error) {
	err := r.Create(ctx, child)
	switch {
	case apierrors.IsAlreadyExists(err):
		var winner v1.DatabaseBackup
		if err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(child), &winner); err != nil {
			if apierrors.IsNotFound(err) {
				// The object was deleted again in between. The requeue
				// re-enters the claim.
				return shortly, nil
			}

			return settle, fmt.Errorf("reading the DatabaseBackup that won the name: %w", err)
		}

		return r.adopt(ctx, backup, &winner)
	case err != nil:
		return settle, fmt.Errorf("creating the DatabaseBackup: %w", err)
	}

	backup.Status.DatabaseBackup = child.Name
	conditions.Stage(backup, progressing(backup, "the DatabaseBackup "+child.Name+" starts"))

	// The watch on owned DatabaseBackups wakes the backup on progress. The
	// poll is the safety net.
	return hold{after: r.opts.RetryInterval}, nil
}

// adopt tracks a DatabaseBackup found under the name of the backup, after it
// proves that this backup controls it. Any other DatabaseBackup is a
// leftover of a same-named backup that was deleted and recreated, or one
// that a person created. The controller must never track it, because its
// completion lets this backup advance without a dump of its own, and never
// delete it. That is a hard failure, not a wait.
func (r *LogicalBackupRDBMSReconciler) adopt(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
	child *v1.DatabaseBackup,
) (hold, error) {
	if !metav1.IsControlledBy(child, backup) {
		r.fail(backup, fmt.Sprintf(
			"DatabaseBackup %s/%s exists, and this backup does not control it; this backup cannot "+
				"track it and will not create a second DatabaseBackup under the same name",
			child.Namespace, child.Name,
		))

		return settle, nil
	}
	backup.Status.DatabaseBackup = child.Name
	if !child.DeletionTimestamp.IsZero() {
		// A child in deletion removes its dump, so it counts as gone.
		r.fail(backup, fmt.Sprintf("the DatabaseBackup %s was deleted before the backup completed", child.Name))

		return settle, nil
	}

	return r.trackChild(ctx, backup, child)
}

// trackChild mirrors the DatabaseBackup onto the backup. A child that runs
// gives its message. A child that waits gives its reason, and a child that
// waits before its dump starts holds the backup for the mid-run grace. A
// running child bounds its own waits.
func (r *LogicalBackupRDBMSReconciler) trackChild(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
	child *v1.DatabaseBackup,
) (hold, error) {
	switch child.Status.Phase {
	case v1.DatabaseBackupCompleted:
		return r.childCompleted(ctx, backup, child)
	case v1.DatabaseBackupFailed:
		r.fail(backup, fmt.Sprintf(
			"the DatabaseBackup %s failed: %s", child.Name, child.Status.FailureMessage,
		))

		return settle, nil
	}

	ready := meta.FindStatusCondition(child.Status.Conditions, v1.ConditionReady)
	if ready == nil || ready.Reason == v1.ReasonProgressing {
		r.recovered(backup)
		message := "the DatabaseBackup " + child.Name + " starts"
		if ready != nil {
			message = ready.Message
		}
		conditions.Stage(backup, progressing(backup, message))

		return hold{after: r.opts.RetryInterval}, nil
	}

	failure := &conditions.PreCheckFailure{
		Reason:  ready.Reason,
		Message: "DatabaseBackup " + child.Name + ": " + ready.Message,
	}
	if child.Status.Phase == v1.DatabaseBackupRunning {
		r.recovered(backup)
		conditions.Stage(backup, conditions.Failed(backup, failure))

		return hold{after: r.opts.RetryInterval}, nil
	}

	// The waiting child goes before the backup fails. A failed backup is not
	// looked at again, and a child left behind starts its dump later.
	if r.pastGrace(backup) {
		if err := r.deleteWaitingChild(ctx, child); err != nil {
			return settle, err
		}
	}

	return r.holdRunning(backup, failure)
}

// deleteWaitingChild deletes a DatabaseBackup that never started its dump
// Job. Nothing would pair the dump of such a child with a Zeebe backup. The
// UID precondition keeps a same-named stranger that lands in between. A nil
// error means that the child is gone or goes.
func (r *LogicalBackupRDBMSReconciler) deleteWaitingChild(ctx context.Context, child *v1.DatabaseBackup) error {
	if child.Status.JobName != "" {
		return nil
	}
	if err := r.Delete(
		ctx, child, client.Preconditions{UID: &child.UID},
	); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
		return fmt.Errorf("deleting the waiting DatabaseBackup: %w", err)
	}

	return nil
}

// childCompleted moves the backup to the Zeebe step once the DatabaseBackup
// completed. The child resolved the DatabaseConfig and the bucket again, and
// they can have moved since the admission of the backup. So the database
// that the child dumped must be the one that the Zeebe pod template runs,
// and the bucket location must be the pinned one. A mismatch fails the
// backup before any Zeebe request: no grace can make the dump match again.
func (r *LogicalBackupRDBMSReconciler) childCompleted(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
	child *v1.DatabaseBackup,
) (hold, error) {
	if child.Status.BucketLocation != backup.Status.BucketLocation {
		r.fail(backup, fmt.Sprintf(
			"the DatabaseBackup %s wrote the dump to %s, but the backup was pinned to %s, so a Zeebe "+
				"backup taken now would land in a different bucket",
			child.Name, child.Status.BucketLocation, backup.Status.BucketLocation,
		))

		return settle, nil
	}

	cluster, failure, err := r.runningCluster(ctx, backup)
	if errors.Is(err, errClusterReplaced) {
		r.fail(backup, err.Error())

		return settle, nil
	}
	if err != nil {
		return settle, err
	}
	if failure != nil {
		return r.holdRunning(backup, failure)
	}
	running, failure, err := r.zeebeDatabase(ctx, cluster)
	if err != nil {
		return settle, err
	}
	if failure != nil {
		return r.holdRunning(backup, failure)
	}

	var dumped string
	if db := child.Status.Database; db != nil {
		dumped = camundacluster.RDBMSURL(db.Host, db.Port, db.Name)
	}
	if dumped != running {
		r.fail(backup, fmt.Sprintf(
			"the DatabaseBackup %s dumped %q, but Zeebe of CamundaCluster %s/%s runs %s, so the dump "+
				"and a Zeebe backup would not be one restore point",
			child.Name, dumped, cluster.Namespace, cluster.Name, running,
		))

		return settle, nil
	}

	r.recovered(backup)
	backup.Status.ObjectKey = child.Status.ObjectKey
	backup.Status.Step = v1.StepZeebeBackup
	conditions.Stage(backup, progressing(backup, "the dump uploaded; the Zeebe backup starts"))

	return shortly, nil
}

// holdRunning stages a mid-run failure and decides its fate. Within the
// grace, it holds the backup on a timer. Past the grace, the backup fails.
// The grace counts from when the dependency first stopped resolving.
// holdRunning records that time in status, and recovered clears it. So an
// hours-old backup gets the same full grace as a fresh one.
func (r *LogicalBackupRDBMSReconciler) holdRunning(
	backup *v1.LogicalBackupRDBMS,
	failure *conditions.PreCheckFailure,
) (hold, error) {
	if r.pastGrace(backup) {
		r.fail(backup, fmt.Sprintf(
			"a dependency stopped resolving and did not recover: %s", failure.Message,
		))

		return settle, nil
	}

	conditions.Stage(backup, conditions.Failed(backup, failure))

	return hold{after: r.opts.RetryInterval}, nil
}

// pastGrace starts the mid-run failure clock of backup when it does not run
// yet, and reports whether the grace is over.
func (r *LogicalBackupRDBMSReconciler) pastGrace(backup *v1.LogicalBackupRDBMS) bool {
	now := metav1.Now()
	if backup.Status.FirstFailedAt == nil {
		backup.Status.FirstFailedAt = &now
	}

	return now.Sub(backup.Status.FirstFailedAt.Time) > r.opts.MidRunGrace
}

// childLost returns why the DatabaseBackup of backup no longer holds a dump,
// or "" while it holds one: it exists, this backup controls it, it is
// Completed, and it is not in deletion.
func (r *LogicalBackupRDBMSReconciler) childLost(ctx context.Context, backup *v1.LogicalBackupRDBMS) (string, error) {
	var child v1.DatabaseBackup
	err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(backup), &child)
	switch {
	case apierrors.IsNotFound(err) || err == nil && !metav1.IsControlledBy(&child, backup):
		return fmt.Sprintf("the DatabaseBackup %s that holds the dump is gone", backup.Name), nil
	case err != nil:
		return "", fmt.Errorf("reading the DatabaseBackup: %w", err)
	case !child.DeletionTimestamp.IsZero():
		return fmt.Sprintf("the DatabaseBackup %s that holds the dump was deleted", child.Name), nil
	case child.Status.Phase != v1.DatabaseBackupCompleted:
		return fmt.Sprintf("the DatabaseBackup %s is %s, not Completed", child.Name, child.Status.Phase), nil
	}

	return "", nil
}

// recovered clears the mid-run failure clock. The step just succeeded at
// what it needed, so the next failure gets the full grace again.
func (r *LogicalBackupRDBMSReconciler) recovered(backup *v1.LogicalBackupRDBMS) {
	backup.Status.FirstFailedAt = nil
}
