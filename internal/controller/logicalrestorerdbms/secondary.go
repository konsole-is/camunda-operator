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
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	camundacluster "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	components "github.com/konsole-is/camunda-operator/pkg/components/logicalrestorerdbms"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/restore"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// restoreDatabase writes the dump of the backup back into the logical
// database of the target through a DatabaseRestore of the name of the
// restore. It creates that DatabaseRestore once and mirrors it to its end.
func (r *Reconciler) restoreDatabase(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
) (restore.Outcome, error) {
	// Every look resolves the target again, the one that tracks a running
	// DatabaseRestore included. The DatabaseRestore rewrites the database of
	// the target while it runs, so a cluster that is unsuspended under it and
	// a backup that was replaced under its name both have to reach the
	// restore, and the mid-run grace bounds how long either can hold it.
	resolved, failure, err := r.resolve(ctx, lrr)
	if err != nil {
		return restore.Outcome{}, err
	}
	if failure != nil {
		return r.holdStarted(lrr, failure), nil
	}

	var child v1.DatabaseRestore
	err = r.APIReader.Get(ctx, client.ObjectKeyFromObject(lrr), &child)
	switch {
	case err == nil:
		return r.adoptChild(ctx, lrr, resolved, &child)
	case !apierrors.IsNotFound(err):
		return restore.Outcome{}, fmt.Errorf("reading the DatabaseRestore: %w", err)
	case lrr.Status.DatabaseRestore != "":
		// The recorded child is gone before it reported, so someone deleted
		// it. The database can hold a part of the dump.
		r.fail(lrr, v1.ReasonFailed, fmt.Sprintf(
			"the DatabaseRestore %s disappeared before it completed", lrr.Status.DatabaseRestore,
		))

		return restore.Outcome{}, nil
	}

	return r.createChild(ctx, lrr, resolved)
}

// createChild creates the DatabaseRestore. It runs once per restore. A
// backup that reads the database holds it: a restore that writes under a
// running dump leaves a dump of half of each.
func (r *Reconciler) createChild(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
	resolved *resolution,
) (restore.Outcome, error) {
	key := lrr.Status.Backend
	readers, err := storagewriter.Readers(
		ctx, r.APIReader, r.opts.ClaimNamespace, key, clusterstorage.ClaimLeaseName(key), lrr.Status.Contract,
	)
	if err != nil {
		return restore.Outcome{}, err
	}
	if len(readers) > 0 {
		return r.holdStarted(lrr, &conditions.PreCheckFailure{
			Reason: v1.ReasonDatabaseBusy,
			Message: fmt.Sprintf(
				"a backup reads the database %s: %s. The restore writes it when the backup is done",
				key, strings.Join(readers, ", "),
			),
		}), nil
	}

	clusterDump, failure, err := r.clusterDump(ctx, resolved.cluster)
	if err != nil {
		return restore.Outcome{}, err
	}
	if failure != nil {
		return r.holdStarted(lrr, failure), nil
	}

	child := components.BuildDatabaseRestore(components.DatabaseRestoreInput{
		Restore:          lrr,
		Cluster:          resolved.cluster,
		DatabaseBackup:   resolved.backup.DatabaseBackup,
		ClusterDump:      clusterDump,
		AccountPodLabels: camundacluster.ClusterAccountPodLabels(resolved.cluster),
	})
	if err := controllerutil.SetControllerReference(lrr, child, r.Scheme); err != nil {
		return restore.Outcome{}, fmt.Errorf("owning the DatabaseRestore: %w", err)
	}

	return r.claimChild(ctx, lrr, resolved, child)
}

// claimChild creates the DatabaseRestore as an identity claim: create-only,
// never a forced apply. A forced apply after a NotFound is not atomic, and it
// takes over a same-named DatabaseRestore that lands in between, before the
// adoption check looks at its owner. The create carries the field manager of
// this kind, so every resource of a restore names the same owner.
func (r *Reconciler) claimChild(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
	resolved *resolution,
	child *v1.DatabaseRestore,
) (restore.Outcome, error) {
	err := r.Create(ctx, child, restore.FieldManagerLogicalRestoreRDBMS)
	switch {
	case apierrors.IsAlreadyExists(err):
		var winner v1.DatabaseRestore
		if err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(child), &winner); err != nil {
			if apierrors.IsNotFound(err) {
				// The object was deleted again in between. The requeue
				// re-enters the claim.
				return restore.Outcome{Wait: restore.Shortly}, nil
			}

			return restore.Outcome{}, fmt.Errorf("reading the DatabaseRestore that won the name: %w", err)
		}

		return r.adoptChild(ctx, lrr, resolved, &winner)
	case err != nil:
		return restore.Outcome{}, fmt.Errorf("creating the DatabaseRestore: %w", err)
	}

	lrr.Status.DatabaseRestore = child.Name
	r.progressing(lrr, "the DatabaseRestore "+child.Name+" starts")

	return restore.Outcome{Wait: r.opts.PollInterval}, nil
}

// adoptChild tracks a DatabaseRestore found under the name of the restore,
// after it proves that this restore controls it. Any other DatabaseRestore
// is a leftover of a same-named restore, or one that a person created. Its
// completion would let this restore advance without a restore of its own
// database, so the restore fails and leaves it alone. A child in deletion
// counts as gone.
func (r *Reconciler) adoptChild(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
	resolved *resolution,
	child *v1.DatabaseRestore,
) (restore.Outcome, error) {
	if !metav1.IsControlledBy(child, lrr) {
		r.fail(lrr, v1.ReasonFailed, fmt.Sprintf(
			"DatabaseRestore %s/%s exists, and this restore does not control it. This restore cannot "+
				"track it and will not create a second DatabaseRestore under the same name",
			child.Namespace, child.Name,
		))

		return restore.Outcome{}, nil
	}
	lrr.Status.DatabaseRestore = child.Name
	if !child.DeletionTimestamp.IsZero() {
		r.fail(lrr, v1.ReasonFailed, fmt.Sprintf(
			"the DatabaseRestore %s was deleted before the restore completed", child.Name,
		))

		return restore.Outcome{}, nil
	}

	return r.trackChild(ctx, lrr, resolved, child)
}

// trackChild mirrors the DatabaseRestore onto the restore. A child that
// writes another database or reads another bucket than the restore holds is
// deleted, and the restore fails. A child that has not started holds the
// restore for the mid-run grace, also when it reports nothing yet. A child
// that restores bounds its own waits.
func (r *Reconciler) trackChild(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
	resolved *resolution,
	child *v1.DatabaseRestore,
) (restore.Outcome, error) {
	if moved := movedChild(lrr, resolved.backup, child); moved != "" {
		return r.endChild(ctx, lrr, child, moved)
	}

	switch child.Status.Phase {
	case v1.DatabaseRestoreCompleted:
		restore.Recovered(&lrr.Status.RestoreProgress)
		lrr.Status.Phase = v1.LogicalRestoreRestoringPrimaryStorage
		r.progressing(lrr, "the logical database is restored. The broker volumes come next")

		return restore.Outcome{Wait: restore.Shortly}, nil
	case v1.DatabaseRestoreFailed:
		r.fail(lrr, v1.ReasonFailed, fmt.Sprintf(
			"the DatabaseRestore %s failed: %s", child.Name, child.Status.FailureMessage,
		))

		return restore.Outcome{}, nil
	}

	failure := &conditions.PreCheckFailure{
		Reason:  v1.ReasonProgressing,
		Message: "the DatabaseRestore " + child.Name + " has not started",
	}
	ready := meta.FindStatusCondition(child.Status.Conditions, v1.ConditionReady)
	switch {
	case ready == nil:
	case ready.Reason == v1.ReasonProgressing:
		failure.Message = ready.Message
	default:
		failure.Reason = ready.Reason
		failure.Message = "DatabaseRestore " + child.Name + ": " + ready.Message
	}

	if child.Status.Phase == v1.DatabaseRestoreRestoring {
		restore.Recovered(&lrr.Status.RestoreProgress)
		conditions.Stage(lrr, conditions.Failed(lrr, failure))

		return restore.Outcome{Wait: r.opts.PollInterval}, nil
	}

	outcome := restore.HoldRunning(
		lrr, &lrr.Status.RestoreProgress, failure, metav1.Now(), r.opts.MidRunGrace, r.opts.PollInterval,
	)
	if outcome.Failure == nil {
		return outcome, nil
	}

	return r.endChild(ctx, lrr, child, outcome.Failure.Message)
}

// movedChild returns why the DatabaseRestore of lrr does not restore what lrr
// holds, or "": it writes another database than status.backend, or it reads
// the dump from another bucket location than the backup recorded.
func movedChild(lrr *v1.LogicalRestoreRDBMS, source *backup, child *v1.DatabaseRestore) string {
	if db := child.Status.Database; db != nil {
		if key := clusterstorage.DatabaseClaimKey(
			child.Namespace,
			db.Host,
			db.Port,
			db.Name,
		); key != lrr.Status.Backend {
			return fmt.Sprintf(
				"the DatabaseRestore %s writes the database %s, and the restore holds %s",
				child.Name, key, lrr.Status.Backend,
			)
		}
	}
	if location := child.Status.BucketLocation; location != "" && location != source.BucketLocation {
		return fmt.Sprintf(
			"the DatabaseRestore %s reads the dump at %s, and the backup wrote it to %s",
			child.Name, location, source.BucketLocation,
		)
	}

	return ""
}

// endChild deletes the DatabaseRestore, then fails the restore with message.
// A child left behind would write the database after the restore ended. When
// the delete fails, the restore stays where it is and tries again. The UID
// precondition keeps a same-named stranger that lands in between.
func (r *Reconciler) endChild(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
	child *v1.DatabaseRestore,
	message string,
) (restore.Outcome, error) {
	if err := r.Delete(
		ctx, child, client.Preconditions{UID: &child.UID},
	); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
		return restore.Outcome{}, fmt.Errorf("deleting the DatabaseRestore: %w", err)
	}
	r.fail(lrr, v1.ReasonFailed, message)

	return restore.Outcome{}, nil
}

// deleteChild deletes the DatabaseRestore of a deleted restore and reports
// whether it is gone from the live API, and whether it was in deletion
// already before this call. A DatabaseRestore of that name that the restore
// does not control is left alone and counts as gone.
func (r *Reconciler) deleteChild(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
) (gone, waiting bool, err error) {
	var child v1.DatabaseRestore
	err = r.APIReader.Get(ctx, client.ObjectKeyFromObject(lrr), &child)
	switch {
	case apierrors.IsNotFound(err):
		return true, false, nil
	case err != nil:
		return false, false, fmt.Errorf("reading the DatabaseRestore: %w", err)
	case !metav1.IsControlledBy(&child, lrr):
		return true, false, nil
	case !child.DeletionTimestamp.IsZero():
		return false, true, nil
	}

	// The UID precondition makes the read and the delete one step. A
	// same-named stranger that lands in between answers Conflict and stays.
	if err := r.Delete(
		ctx, &child, client.Preconditions{UID: &child.UID},
	); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
		return false, false, fmt.Errorf("deleting the DatabaseRestore: %w", err)
	}

	return false, false, nil
}

// childUID returns the UID of the DatabaseRestore that lrr controls, or ""
// when it has none.
func (r *Reconciler) childUID(ctx context.Context, lrr *v1.LogicalRestoreRDBMS) (types.UID, error) {
	if lrr.Status.DatabaseRestore == "" {
		return "", nil
	}

	var child v1.DatabaseRestore
	err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(lrr), &child)
	switch {
	case apierrors.IsNotFound(err):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("reading the DatabaseRestore: %w", err)
	case !metav1.IsControlledBy(&child, lrr):
		return "", nil
	}

	return child.UID, nil
}

// clusterDump returns the spec.backup.dump block of the cluster, merged with
// the preset of the cluster when it names one, or nil when neither sets it.
// The block belongs to the owner of the cluster: the restore runs under the
// ServiceAccount of the cluster, so the executable and the pod shape stay
// their choice. A restore resource carries no pod block of its own.
func (r *Reconciler) clusterDump(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) (*v1.BackupDumpSpec, *conditions.PreCheckFailure, error) {
	merged := cluster.Spec
	if cluster.Spec.PresetRef != "" {
		var preset v1.CamundaClusterPreset
		if err := r.APIReader.Get(
			ctx, types.NamespacedName{Name: cluster.Spec.PresetRef}, &preset,
		); err != nil {
			if apierrors.IsNotFound(err) {
				return nil, logicalbackup.InvalidReference(
					"CamundaClusterPreset %q does not exist", cluster.Spec.PresetRef,
				), nil
			}

			return nil, nil, fmt.Errorf(
				"reading CamundaClusterPreset %q: %w", cluster.Spec.PresetRef, err,
			)
		}
		merged = camundacluster.MergeSpec(cluster.Spec, &preset.Spec, nil)
	}

	if merged.Backup == nil {
		return nil, nil, nil
	}

	return merged.Backup.Dump, nil, nil
}
