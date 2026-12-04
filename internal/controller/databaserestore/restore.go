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

	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	ocfjob "github.com/sourcehawk/operator-component-framework/pkg/primitives/job"
	batchv1 "k8s.io/api/batch/v1"
	coordinationv1 "k8s.io/api/coordination/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaserestore"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/podstate"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// whatRestore names the work of the pg_restore Job in the messages of a pod
// that cannot start.
const whatRestore = "the pg_restore Job"

// restoreDatabase creates the pg_restore Job once and tracks it to its end.
// Until the Job exists, each look resolves the source and the database again:
// a backup that was replaced, a bucket that moved, or a DatabaseConfig that
// points at another database holds the restore for the mid-run grace, then
// fails it. The Job carries the key and the database in its environment, so
// once it exists the restore follows only the Job and its pods.
func (r *Reconciler) restoreDatabase(ctx context.Context, restore *v1.DatabaseRestore) (hold, error) {
	key := pinnedKey(restore)
	if standalone(restore) {
		// Register restores a registration that someone deleted while the
		// restore runs.
		if err := storagewriter.Register(
			ctx,
			r.Client,
			r.APIReader,
			r.opts.ClaimNamespace,
			key,
			clusterstorage.ClaimLeaseName(key),
			pinnedWriter(restore),
		); err != nil {
			return settle, err
		}
	}

	if restore.Status.JobName != "" {
		job, gone, err := r.recordedJob(ctx, restore)
		if err != nil {
			return settle, err
		}
		if gone {
			r.fail(
				restore,
				fmt.Sprintf("the pg_restore Job %s disappeared before it completed", restore.Status.JobName),
			)

			return shortly, nil
		}
		if !components.JobBelongsTo(job, restore) {
			return r.foreignJob(restore, job), nil
		}

		return r.trackJob(ctx, restore, job)
	}

	res, failure, err := r.resolve(ctx, restore)
	if err != nil {
		return settle, err
	}
	if failure == nil && res.key(restore.Namespace) != key {
		failure = logicalbackup.InvalidReference(
			"DatabaseConfig %s now resolves to the database %q, and the restore started against %q",
			restore.Spec.DatabaseConfigRef, res.key(restore.Namespace), key,
		)
	}
	if failure == nil && !standalone(restore) {
		failure, err = r.ownerHolds(ctx, restore, key)
		if err != nil {
			return settle, err
		}
	}
	if failure != nil {
		return r.holdRunning(restore, failure), nil
	}

	return r.createJob(ctx, restore, res, key)
}

// ownerHolds reports why an owned restore must not write the database of key
// yet: its controller owner holds no writer Lease on that database. The owner
// takes the place of the Lease that a standalone restore registers, so a
// restore whose DatabaseConfig moved to a database that the owner does not
// hold waits.
func (r *Reconciler) ownerHolds(
	ctx context.Context,
	restore *v1.DatabaseRestore,
	key string,
) (*conditions.PreCheckFailure, error) {
	owner := metav1.GetControllerOf(restore)

	var lease coordinationv1.Lease
	err := r.APIReader.Get(
		ctx,
		types.NamespacedName{Namespace: r.opts.ClaimNamespace, Name: storagewriter.LeaseName(key, owner.UID)},
		&lease,
	)
	switch {
	case err != nil && !apierrors.IsNotFound(err):
		return nil, fmt.Errorf("reading the writer Lease of the owner: %w", err)
	case err == nil && lease.Labels[labels.StorageHolderUIDKey] == string(owner.UID) &&
		lease.Labels[labels.ComponentKey] == storagewriter.Component:
		return nil, nil
	}

	return &conditions.PreCheckFailure{
		Reason: v1.ReasonDatabaseBusy,
		Message: fmt.Sprintf(
			"%s %s does not hold the database %s yet. The restore writes it when its owner holds it",
			owner.Kind, owner.Name, key,
		),
	}, nil
}

// pinnedKey is the claim key of the database that the restore started on.
func pinnedKey(restore *v1.DatabaseRestore) string {
	db := restore.Status.Database
	if db == nil {
		return ""
	}

	return clusterstorage.DatabaseClaimKey(restore.Namespace, db.Host, db.Port, db.Name)
}

// pinnedWriter is the writer of the restore on the database that it started
// on.
func pinnedWriter(restore *v1.DatabaseRestore) storagewriter.Writer {
	var contract string
	if db := restore.Status.Database; db != nil {
		contract = clusterstorage.DatabaseContract(
			types.NamespacedName{Namespace: restore.Namespace, Name: db.Server}, db.Name,
		)
	}

	return storagewriter.Writer{
		Kind:      restore.GetKind(),
		Namespace: restore.Namespace,
		Name:      restore.Name,
		UID:       restore.UID,
		Contract:  contract,
	}
}

// recordedJob reads the Job that status records. It reports gone only when
// the live API server agrees, because a cache that has not caught up with a
// Job that was just created would end the restore for nothing.
func (r *Reconciler) recordedJob(ctx context.Context, restore *v1.DatabaseRestore) (*batchv1.Job, bool, error) {
	key := types.NamespacedName{Namespace: restore.Namespace, Name: restore.Status.JobName}

	var cached batchv1.Job
	err := r.Get(ctx, key, &cached)
	if err == nil {
		return &cached, false, nil
	}
	if !apierrors.IsNotFound(err) {
		return nil, false, fmt.Errorf("reading the pg_restore Job %s: %w", key, err)
	}

	var live batchv1.Job
	err = r.APIReader.Get(ctx, key, &live)
	switch {
	case err == nil:
		return &live, false, nil
	case apierrors.IsNotFound(err):
		return nil, true, nil
	default:
		return nil, false, fmt.Errorf("reading the pg_restore Job %s: %w", key, err)
	}
}

// foreignJob fails the restore on a Job of its name that carries another UID:
// a leftover of a same-named restore, or a foreign Job. Its completion would
// let this restore complete without a restore of its own.
func (r *Reconciler) foreignJob(restore *v1.DatabaseRestore, job *batchv1.Job) hold {
	r.fail(restore, fmt.Sprintf(
		"Job %s/%s exists but belongs to another restore (label %s=%q). This restore does not track "+
			"it and does not create a second Job under the same name",
		job.Namespace, job.Name, components.RestoreUIDLabel, job.Labels[components.RestoreUIDLabel],
	))

	return settle
}

// trackJob maps the Job onto the restore through the status handler of the
// ocf job primitive. A pod that cannot start uses no retry and never fails
// the Job, so the mid-run grace bounds it.
func (r *Reconciler) trackJob(ctx context.Context, restore *v1.DatabaseRestore, job *batchv1.Job) (hold, error) {
	status, err := ocfjob.DefaultConvergingStatusHandler(concepts.ConvergingOperationNone, job)
	if err != nil {
		return settle, err
	}
	switch status.Status {
	case concepts.CompletionStatusCompleted:
		r.complete(restore)

		return shortly, nil
	case concepts.CompletionStatusFailing:
		r.fail(restore, fmt.Sprintf("the pg_restore Job %s failed: %s", job.Name, status.Reason))

		return shortly, nil
	}

	// The pods are selected by the restore UID that the pod template carries,
	// so a leftover pod of another restore of the same name never holds this
	// one. The read goes through the cache, which the pod watch keeps
	// current. See podstate.Stuck.
	stuck, err := podstate.Stuck(
		ctx,
		r.Client,
		restore.Namespace,
		map[string]string{components.RestoreUIDLabel: string(restore.UID)},
		whatRestore,
	)
	if err != nil {
		return settle, err
	}
	if stuck != nil {
		return r.holdRunning(restore, stuck), nil
	}

	restore.Status.FirstFailedAt = nil
	conditions.Stage(restore, progressing(restore, "the pg_restore Job runs"))

	// The poll also checks the pods again, because a Job does not report
	// their waiting states.
	return hold{after: r.opts.PollInterval}, nil
}

// holdRunning stages a failure of a started restore. Within the grace, it
// holds the restore. Past the grace, the restore fails. The grace counts from
// when the dependency first stopped resolving, which status records.
func (r *Reconciler) holdRunning(restore *v1.DatabaseRestore, failure *conditions.PreCheckFailure) hold {
	now := metav1.Now()
	if restore.Status.FirstFailedAt == nil {
		restore.Status.FirstFailedAt = &now
	}
	if now.Sub(restore.Status.FirstFailedAt.Time) > r.opts.MidRunGrace {
		r.fail(restore, fmt.Sprintf("a dependency stopped resolving and did not recover: %s", failure.Message))

		return shortly
	}

	conditions.Stage(restore, conditions.Failed(restore, failure))

	return hold{after: r.opts.PollInterval}
}

// createJob creates the pg_restore Job as an identity claim: create-only,
// never a server-side apply. A forced apply after a NotFound is not atomic.
// It overwrites the UID label and the owner reference of a same-named Job
// that lands in between. On AlreadyExists, the restore adopts the winner only
// when it carries the UID of this restore.
func (r *Reconciler) createJob(
	ctx context.Context,
	restore *v1.DatabaseRestore,
	res *resolution,
	key string,
) (hold, error) {
	db := res.storage.Database
	job, err := components.BuildJob(components.JobInput{
		Restore:            restore,
		Pod:                restore.Spec.Pod,
		PostgresImage:      restore.Spec.PostgresImage,
		Bucket:             res.source.bucket,
		BucketSecretName:   res.bucketSecret,
		DBSecretName:       res.owner.Name,
		DBUsernameKey:      res.owner.UsernameKey,
		DBPasswordKey:      res.owner.PasswordKey,
		ServiceAccountName: restore.Spec.ServiceAccountName,
		ServerVersion:      restore.Status.Database.ServerVersion,
		Host:               db.Host,
		Port:               db.Port,
		Database:           db.DatabaseName,
		ObjectKey:          restore.Status.ObjectKey,
		CLIImage:           r.opts.CLIImage,
		StorageClaim:       clusterstorage.ClaimLeaseName(key),
	})
	if err != nil {
		// The builder refuses a pod block that it cannot render. No retry
		// changes that answer, and the spec is immutable.
		r.fail(restore, err.Error())

		return settle, nil
	}
	if err := controllerutil.SetControllerReference(restore, job, r.Scheme); err != nil {
		return settle, fmt.Errorf("owning the pg_restore Job: %w", err)
	}

	err = r.Create(ctx, job, fieldOwner)
	switch {
	case apierrors.IsAlreadyExists(err):
		var winner batchv1.Job
		if err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(job), &winner); err != nil {
			if apierrors.IsNotFound(err) {
				return shortly, nil
			}

			return settle, fmt.Errorf("reading the pg_restore Job that won the name: %w", err)
		}
		if !components.JobBelongsTo(&winner, restore) {
			return r.foreignJob(restore, &winner), nil
		}
	case err != nil:
		return settle, fmt.Errorf("creating the pg_restore Job: %w", err)
	}

	restore.Status.JobName = job.Name
	restore.Status.FirstFailedAt = nil
	conditions.Stage(restore, progressing(restore, "the pg_restore Job runs"))

	return hold{after: r.opts.PollInterval}, nil
}
