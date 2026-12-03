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

package databasebackup

import (
	"context"
	"fmt"

	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	ocfjob "github.com/sourcehawk/operator-component-framework/pkg/primitives/job"
	batchv1 "k8s.io/api/batch/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/podstate"
)

// whatDump names the work of the dump Job in the messages of a pod that
// cannot start.
const whatDump = "the dump Job"

// dump creates the Job once and tracks it to completion. A dependency that
// stopped resolving holds the backup for the mid-run grace, then fails it.
func (r *Reconciler) dump(ctx context.Context, backup *v1.DatabaseBackup) (hold, error) {
	// Register restores a reader registration that someone deleted while the
	// backup runs.
	if db := backup.Status.Database; db != nil {
		server := types.NamespacedName{Namespace: backup.Namespace, Name: db.Server}
		if err := r.registerReader(ctx, backup, server, db.Host, db.Port, db.Name); err != nil {
			return settle, err
		}
	}

	key := types.NamespacedName{Namespace: backup.Namespace, Name: components.JobName(backup)}

	if backup.Status.JobName != "" {
		job, gone, err := r.recordedJob(ctx, key)
		if err != nil {
			return settle, err
		}
		if gone {
			// Someone deleted the Job before it reported, so the controller
			// cannot trust that the dump uploaded.
			r.fail(backup, fmt.Sprintf("the dump Job %s disappeared before it completed", key.Name))

			return settle, nil
		}

		return r.adopt(ctx, backup, job)
	}

	// The Job is not recorded, so the read must be live. A crash after the
	// create and before the status write leaves a Job that the cache can
	// still miss.
	var job batchv1.Job
	err := r.APIReader.Get(ctx, key, &job)
	switch {
	case err == nil:
		return r.adopt(ctx, backup, &job)
	case !apierrors.IsNotFound(err):
		return settle, fmt.Errorf("reading the dump Job: %w", err)
	}

	return r.createJob(ctx, backup)
}

// recordedJob reads the dump Job that status records. It reports gone only
// when the live API server agrees, because a cache that has not caught up
// with a Job that was just created would end the backup for nothing.
func (r *Reconciler) recordedJob(ctx context.Context, key types.NamespacedName) (*batchv1.Job, bool, error) {
	var cached batchv1.Job
	err := r.Get(ctx, key, &cached)
	if err == nil {
		return &cached, false, nil
	}
	if !apierrors.IsNotFound(err) {
		return nil, false, fmt.Errorf("reading the dump Job %s: %w", key, err)
	}

	var live batchv1.Job
	err = r.APIReader.Get(ctx, key, &live)
	switch {
	case err == nil:
		return &live, false, nil
	case apierrors.IsNotFound(err):
		return nil, true, nil
	default:
		return nil, false, fmt.Errorf("reading the dump Job %s: %w", key, err)
	}
}

// adopt tracks a Job found under the Job name of the backup, after it proves
// that the Job belongs to this backup. A Job that carries another UID is a
// leftover of a same-named backup, or a foreign Job. Its completion would let
// this backup complete without a dump of its own, so the backup fails at once.
func (r *Reconciler) adopt(ctx context.Context, backup *v1.DatabaseBackup, job *batchv1.Job) (hold, error) {
	if !components.JobBelongsTo(job, backup) {
		r.fail(backup, fmt.Sprintf(
			"Job %s/%s exists but belongs to another backup (label %s=%q). This backup does not "+
				"track it and does not create a second Job under the same name",
			job.Namespace, job.Name, components.BackupUIDLabel, job.Labels[components.BackupUIDLabel],
		))

		return settle, nil
	}
	backup.Status.JobName = job.Name

	return r.trackJob(ctx, backup, job)
}

// trackJob maps the observed Job onto the backup through the status handler
// of the ocf job primitive. For a Job that is neither done nor failing, it
// checks for a pod that cannot start. Such a pod uses no retry and never
// fails the Job, so the mid-run grace bounds it.
func (r *Reconciler) trackJob(ctx context.Context, backup *v1.DatabaseBackup, job *batchv1.Job) (hold, error) {
	status, err := ocfjob.DefaultConvergingStatusHandler(concepts.ConvergingOperationNone, job)
	if err != nil {
		return settle, err
	}

	switch status.Status {
	case concepts.CompletionStatusCompleted:
		r.recovered(backup)
		r.complete(backup)

		return shortly, nil
	case concepts.CompletionStatusFailing:
		r.fail(backup, fmt.Sprintf("the dump Job failed: %s", status.Reason))

		return settle, nil
	}

	// The pods are selected by the backup UID that the pod template carries,
	// so a leftover pod of another backup of the same name never holds this
	// one. The read goes through the cache, which the pod watch keeps
	// current. See podstate.Stuck.
	stuck, err := podstate.Stuck(ctx, r.Client, backup.Namespace, dumpPods(backup), whatDump)
	if err != nil {
		return settle, err
	}
	if stuck != nil {
		return r.holdRunning(backup, stuck), nil
	}
	r.recovered(backup)
	conditions.Stage(backup, progressing(backup, status.Reason))

	// The poll also checks the pods again, because the Job does not report
	// their waiting states.
	return hold{after: r.opts.RetryInterval}, nil
}

// dumpPods selects the pods of the dump Job of backup.
func dumpPods(backup *v1.DatabaseBackup) map[string]string {
	return map[string]string{
		components.BackupUIDLabel: string(backup.UID),
		labels.ComponentKey:       components.ComponentName,
	}
}

// holdRunning stages a failure of a running backup. Within the grace, it
// holds the backup. Past the grace, the backup fails. The grace counts from
// when the dependency first stopped resolving, which status records.
func (r *Reconciler) holdRunning(backup *v1.DatabaseBackup, failure *conditions.PreCheckFailure) hold {
	now := metav1.Now()
	if backup.Status.FirstFailedAt == nil {
		backup.Status.FirstFailedAt = &now
	}
	if now.Sub(backup.Status.FirstFailedAt.Time) > r.opts.MidRunGrace {
		r.fail(backup, fmt.Sprintf("a dependency stopped resolving and did not recover: %s", failure.Message))

		return settle
	}

	conditions.Stage(backup, conditions.Failed(backup, failure))

	return hold{after: r.opts.RetryInterval}
}

// recovered clears the clock of the mid-run grace, so the next failure gets
// the full grace again.
func (r *Reconciler) recovered(backup *v1.DatabaseBackup) {
	backup.Status.FirstFailedAt = nil
}

// createJob resolves the references again and creates the Job. The Job dumps
// the database that status recorded into the key that status recorded, so a
// database or a bucket that moved since the start holds the backup.
func (r *Reconciler) createJob(ctx context.Context, backup *v1.DatabaseBackup) (hold, error) {
	if failure := checkDumpEnv(backup.Spec.DumpEnv); failure != nil {
		return r.holdRunning(backup, failure), nil
	}

	res, failure, err := r.resolve(ctx, backup)
	if err != nil {
		return settle, err
	}
	if failure == nil {
		failure = unmoved(backup, res)
	}
	// A restore can register in the moment between the check of admission
	// and the reader registration of the backup. Its Lease is visible now.
	if failure == nil {
		failure, err = r.databaseBusy(ctx, backup, res.storage)
		if err != nil {
			return settle, err
		}
	}
	if failure != nil {
		return r.holdRunning(backup, failure), nil
	}
	r.recovered(backup)

	db := res.storage.Database
	job, err := components.BuildJob(components.JobInput{
		Backup:             backup,
		Pod:                backup.Spec.Pod,
		DumpEnv:            backup.Spec.DumpEnv,
		PostgresImage:      backup.Spec.PostgresImage,
		Bucket:             res.bucket,
		BucketSecretName:   res.bucketSecret,
		DBSecretName:       res.backupUser.Name,
		DBUsernameKey:      res.backupUser.UsernameKey,
		DBPasswordKey:      res.backupUser.PasswordKey,
		ServiceAccountName: backup.Spec.ServiceAccountName,
		ServerVersion:      backup.Status.Database.ServerVersion,
		Host:               db.Host,
		Port:               db.Port,
		Database:           db.DatabaseName,
		ObjectKey:          backup.Status.ObjectKey,
		CLIImage:           r.opts.CLIImage,
	})
	if err != nil {
		// The builder refuses a pod block that it cannot render. No retry
		// changes that answer, and the spec is immutable.
		r.fail(backup, err.Error())

		return settle, nil
	}
	if err := controllerutil.SetControllerReference(backup, job, r.Scheme); err != nil {
		return settle, fmt.Errorf("owning the dump Job: %w", err)
	}

	return r.claimJob(ctx, backup, job)
}

// unmoved requires the database and the bucket that res resolved to be the
// ones that status recorded at the start.
func unmoved(backup *v1.DatabaseBackup, res *resolution) *conditions.PreCheckFailure {
	if location := res.bucket.Location(); location != backup.Status.BucketLocation {
		return logicalbackup.InvalidReference(
			"ObjectStorageConfig %s now points at %s, and the backup started against %s",
			res.bucket.Name, location, backup.Status.BucketLocation,
		)
	}

	db, recorded := res.storage.Database, backup.Status.Database
	if recorded == nil || db.Server.Name != recorded.Server || db.Host != recorded.Host ||
		db.Port != recorded.Port || db.DatabaseName != recorded.Name {
		return logicalbackup.InvalidReference(
			"DatabaseConfig %s now resolves to database %s on %s:%d, and the backup started against another one",
			backup.Spec.DatabaseConfigRef, db.DatabaseName, db.Host, db.Port,
		)
	}

	return nil
}

// claimJob creates the Job as an identity claim: create-only, never a
// server-side apply. A forced apply after a NotFound is not atomic. It
// overwrites the UID label and the owner reference of a same-named Job that
// lands in between, before adopt can check them. On AlreadyExists, the
// controller reads the winner and adopts it only when it carries the UID of
// this backup.
func (r *Reconciler) claimJob(ctx context.Context, backup *v1.DatabaseBackup, job *batchv1.Job) (hold, error) {
	err := r.Create(ctx, job, fieldOwner)
	switch {
	case apierrors.IsAlreadyExists(err):
		var winner batchv1.Job
		if err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(job), &winner); err != nil {
			if apierrors.IsNotFound(err) {
				return shortly, nil
			}

			return settle, fmt.Errorf("reading the dump Job that won the name: %w", err)
		}

		return r.adopt(ctx, backup, &winner)
	case err != nil:
		return settle, fmt.Errorf("creating the dump Job: %w", err)
	}

	backup.Status.JobName = job.Name
	conditions.Stage(backup, progressing(backup, "the dump Job runs"))

	return hold{after: r.opts.RetryInterval}, nil
}

// releaseJob deletes the Job of a completed backup and clears status.jobName,
// so the release runs once. A retained pod of the Job keeps a scratch volume
// that a claim can back, and the dump is in the bucket already. The delete
// carries the UID of the Job as a precondition, so a same-named Job of
// another backup that appears in between stays.
func (r *Reconciler) releaseJob(ctx context.Context, backup *v1.DatabaseBackup) error {
	if backup.Status.JobName == "" {
		return nil
	}
	key := types.NamespacedName{Namespace: backup.Namespace, Name: backup.Status.JobName}

	var job batchv1.Job
	err := r.APIReader.Get(ctx, key, &job)
	switch {
	case apierrors.IsNotFound(err):
	case err != nil:
		return fmt.Errorf("reading the dump Job to release it: %w", err)
	case components.JobBelongsTo(&job, backup):
		if err := r.Delete(
			ctx, &job,
			client.PropagationPolicy(metav1.DeletePropagationBackground),
			client.Preconditions{UID: &job.UID},
		); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
			return fmt.Errorf("releasing the dump Job: %w", err)
		}
	}
	backup.Status.JobName = ""

	return nil
}
