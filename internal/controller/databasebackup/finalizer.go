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
	"errors"
	"fmt"

	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	ocfjob "github.com/sourcehawk/operator-component-framework/pkg/primitives/job"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/podstate"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// errRepairable marks a cleanup failure that the user can repair, such as a
// credentials Secret that lost a key or a failed cleanup Job. The finalizer
// holds and polls for the repair.
var errRepairable = errors.New("cleanup is waiting for a repair")

// errCleanupRunning means that the cleanup Job of the backup runs and that
// the deletion waits for its result.
var errCleanupRunning = errors.New("the cleanup Job is running")

// finalize removes the artifacts of a deleted backup: the dump Job and the
// dump object. The object goes only after the live API shows that the Job and
// its pods are gone, so an upload that still runs cannot write the object
// again after the delete. The finalizer leaves the object in three cases,
// and records an event that names it: the pinned bucket contract, its
// credentials, or the ServiceAccount of a cleanup with workload identity no
// longer exist, or the contract now points somewhere else.
// Thus a dead or retargeted contract never blocks the deletion, and the
// finalizer never deletes an object of a stranger.
func (r *Reconciler) finalize(ctx context.Context, backup *v1.DatabaseBackup) (hold, error) {
	if !controllerutil.ContainsFinalizer(backup, logicalbackup.Finalizer) {
		return settle, nil
	}

	gone, err := r.deleteJob(ctx, backup)
	if err != nil {
		return settle, err
	}
	if !gone {
		return shortly, nil
	}

	if backup.Status.ObjectKey != "" {
		left, err := r.deleteObject(ctx, backup)
		switch {
		case errors.Is(err, errCleanupRunning):
			return shortly, nil
		case errors.Is(err, errRepairable):
			return hold{after: r.opts.RetryInterval}, nil
		case err != nil:
			return settle, err
		case left != "":
			r.leftEvent(backup, left)
		}
	}

	if err := storagewriter.ReleaseAllReaders(
		ctx,
		r.Client,
		r.APIReader,
		r.opts.ClaimNamespace,
		backup.UID,
	); err != nil {
		return settle, err
	}

	return r.releaseFinalizer(ctx, backup)
}

// deleteJob deletes the dump Job of the backup. It reports whether the Job
// and every pod of it are gone from the live API. The Job name derives from
// the backup, so a crash that never recorded status.jobName still finds the
// Job. A Job of another backup under the same name stays. The pods are
// selected by the UID of this backup, whichever Job holds the name now.
func (r *Reconciler) deleteJob(ctx context.Context, backup *v1.DatabaseBackup) (bool, error) {
	key := types.NamespacedName{Namespace: backup.Namespace, Name: components.JobName(backup)}

	var job batchv1.Job
	err := r.APIReader.Get(ctx, key, &job)
	switch {
	case err != nil && !apierrors.IsNotFound(err):
		return false, fmt.Errorf("reading the dump Job: %w", err)
	case err == nil && components.JobBelongsTo(&job, backup):
		if job.DeletionTimestamp.IsZero() {
			// The UID precondition makes the read and the delete one step. A
			// same-named stranger that lands in between answers Conflict and
			// stays.
			if err := r.Delete(
				ctx, &job,
				client.PropagationPolicy(metav1.DeletePropagationBackground),
				client.Preconditions{UID: &job.UID},
			); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
				return false, fmt.Errorf("deleting the dump Job: %w", err)
			}
		}

		return false, nil
	}

	pods, err := r.podsOf(ctx, backup)
	if err != nil {
		return false, err
	}

	return len(pods) == 0, nil
}

// stopJob deletes the dump Job of an ended backup while the Job still runs,
// and reports whether the Job can start no pod and no pod of the dump runs any
// more. An unfinished Job of the backup counts until it is gone, because it
// can still start a pod. A Job that finished on its own stays, so that its
// logs stay. The pods of a Job that ended remain in a final phase, and they
// read nothing.
func (r *Reconciler) stopJob(ctx context.Context, backup *v1.DatabaseBackup) (bool, error) {
	key := types.NamespacedName{Namespace: backup.Namespace, Name: components.JobName(backup)}

	var job batchv1.Job
	err := r.APIReader.Get(ctx, key, &job)
	switch {
	case err != nil && !apierrors.IsNotFound(err):
		return false, fmt.Errorf("reading the dump Job: %w", err)
	case err == nil && components.JobBelongsTo(&job, backup) && !podstate.JobFinished(&job):
		if job.DeletionTimestamp.IsZero() {
			// The UID precondition makes the read and the delete one step.
			if err := r.Delete(
				ctx, &job,
				client.PropagationPolicy(metav1.DeletePropagationBackground),
				client.Preconditions{UID: &job.UID},
			); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
				return false, fmt.Errorf("deleting the dump Job: %w", err)
			}
		}

		return false, nil
	}

	return podstate.Stopped(ctx, r.APIReader, backup.Namespace, client.MatchingLabels(dumpPods(backup)))
}

// podsOf lists the pods of the dump Job of backup in the live API.
func (r *Reconciler) podsOf(ctx context.Context, backup *v1.DatabaseBackup) ([]corev1.Pod, error) {
	var pods corev1.PodList
	if err := r.APIReader.List(
		ctx, &pods, client.InNamespace(backup.Namespace), client.MatchingLabels(dumpPods(backup)),
	); err != nil {
		return nil, fmt.Errorf("listing the pods of the dump Job: %w", err)
	}

	return pods.Items, nil
}

// deleteObject removes the dump from the pinned bucket while that bucket
// still points where it did at the start. It returns a non-empty reason when
// it leaves the object on purpose. An error means that the failure is
// repairable or transient, and the deletion tries again.
func (r *Reconciler) deleteObject(ctx context.Context, backup *v1.DatabaseBackup) (string, error) {
	var bucket v1.ObjectStorageConfig
	bucketKey := types.NamespacedName{Namespace: backup.Namespace, Name: backup.Status.BucketRef}
	if err := r.APIReader.Get(ctx, bucketKey, &bucket); err != nil {
		if apierrors.IsNotFound(err) {
			return fmt.Sprintf("the pinned ObjectStorageConfig %q is gone", backup.Status.BucketRef), nil
		}

		return "", fmt.Errorf("reading ObjectStorageConfig %s: %w", bucketKey, err)
	}
	if location := bucket.Location(); location != backup.Status.BucketLocation {
		return fmt.Sprintf(
			"ObjectStorageConfig %q now points at %s, but the dump went to %s. "+
				"A delete there can hit an unrelated object",
			bucket.Name, location, backup.Status.BucketLocation,
		), nil
	}

	// The manager holds no identity of a bucket with workload identity. The
	// delete runs as a Job under the ServiceAccount that uploaded the object.
	credentials := bucket.CredentialsSecret()
	if credentials == nil {
		return r.cleanupWithJob(ctx, backup, &bucket)
	}

	secretKey := types.NamespacedName{Namespace: backup.Namespace, Name: credentials.Name}
	var secret corev1.Secret
	if err := r.APIReader.Get(ctx, secretKey, &secret); err != nil {
		if apierrors.IsNotFound(err) {
			return fmt.Sprintf("the bucket credentials Secret %s is gone", secretKey), nil
		}

		return "", fmt.Errorf("reading the bucket credentials %s: %w", secretKey, err)
	}
	creds, err := objectstore.CredentialsFrom(&bucket, secret.Data)
	if err != nil {
		// The Secret exists and lacks a key. A release would orphan the dump
		// during an edit, so the deletion waits for the repair.
		r.cleanupEvent(
			backup, "Deletion is waiting for the bucket credentials Secret %s to be repaired: %v", secretKey, err,
		)

		return "", fmt.Errorf("%w: the bucket credentials do not resolve: %w", errRepairable, err)
	}

	store, err := r.opts.OpenBucket(ctx, &bucket, creds)
	if err != nil {
		return "", fmt.Errorf("opening the bucket: %w", err)
	}
	defer store.Close()

	if err := store.Delete(ctx, backup.Status.ObjectKey); err != nil {
		return "", fmt.Errorf("deleting %q: %w", backup.Status.ObjectKey, err)
	}

	return "", nil
}

// cleanupWithJob removes the dump object through the cleanup Job, under the
// ServiceAccount and with the pod block of the backup. A running Job holds
// the deletion. A completed Job is removed, and the cleanup is done. A failed
// Job holds the deletion with an event that names it. When the user deletes
// the failed Job, the cleanup tries again with a new one. A ServiceAccount
// that does not exist returns why the object stays.
func (r *Reconciler) cleanupWithJob(
	ctx context.Context,
	backup *v1.DatabaseBackup,
	bucket *v1.ObjectStorageConfig,
) (string, error) {
	key := types.NamespacedName{Namespace: backup.Namespace, Name: components.CleanupJobName(backup)}

	var job batchv1.Job
	err := r.APIReader.Get(ctx, key, &job)
	switch {
	case err != nil && !apierrors.IsNotFound(err):
		return "", fmt.Errorf("reading the cleanup Job: %w", err)
	case err == nil && !components.JobBelongsTo(&job, backup):
		r.cleanupEvent(backup, "Deletion is waiting: Job %s belongs to another backup", key)

		return "", fmt.Errorf("%w: the cleanup Job name %s is taken by another backup", errRepairable, key)
	case err == nil && succeeded(&job):
		return r.watchCleanupJob(ctx, backup, &job)
	}

	found := err == nil

	// Without its ServiceAccount the cleanup pod never starts. The account of
	// a cluster goes with the cluster.
	left, err := r.accountGone(ctx, backup)
	if err != nil || left != "" {
		return left, err
	}
	if found {
		return r.watchCleanupJob(ctx, backup, &job)
	}

	cleanup, err := components.BuildCleanupJob(components.CleanupJobInput{
		Backup:             backup,
		Pod:                backup.Spec.Pod,
		Bucket:             bucket,
		ServiceAccountName: backup.Spec.ServiceAccountName,
		ObjectKey:          backup.Status.ObjectKey,
		CLIImage:           r.opts.CLIImage,
	})
	if err != nil {
		return "", err
	}
	if err := controllerutil.SetControllerReference(backup, cleanup, r.Scheme); err != nil {
		return "", fmt.Errorf("owning the cleanup Job: %w", err)
	}
	// Create-only, like every identity claim on a derived name. An
	// AlreadyExists lost the race to another look, and the next look reads
	// the Job.
	if err := r.Create(ctx, cleanup, fieldOwner); err != nil && !apierrors.IsAlreadyExists(err) {
		return "", fmt.Errorf("creating the cleanup Job: %w", err)
	}

	return "", errCleanupRunning
}

// succeeded reports whether job reached its Complete condition.
func succeeded(job *batchv1.Job) bool {
	for _, condition := range job.Status.Conditions {
		if condition.Type == batchv1.JobComplete && condition.Status == corev1.ConditionTrue {
			return true
		}
	}

	return false
}

// accountGone returns why the dump stays when spec.serviceAccountName names a
// ServiceAccount that does not exist, or "". The default account of the
// namespace counts as present.
func (r *Reconciler) accountGone(ctx context.Context, backup *v1.DatabaseBackup) (string, error) {
	name := backup.Spec.ServiceAccountName
	if name == "" {
		return "", nil
	}

	key := types.NamespacedName{Namespace: backup.Namespace, Name: name}
	if err := r.APIReader.Get(ctx, key, &corev1.ServiceAccount{}); err != nil {
		if apierrors.IsNotFound(err) {
			return fmt.Sprintf("the ServiceAccount %s that the cleanup runs under is gone", key), nil
		}

		return "", fmt.Errorf("reading the ServiceAccount %s: %w", key, err)
	}

	return "", nil
}

// watchCleanupJob maps the observed cleanup Job onto the deletion: done,
// still running, or held on a failure that the user must see.
func (r *Reconciler) watchCleanupJob(ctx context.Context, backup *v1.DatabaseBackup, job *batchv1.Job) (string, error) {
	status, err := ocfjob.DefaultConvergingStatusHandler(concepts.ConvergingOperationNone, job)
	if err != nil {
		return "", err
	}

	switch status.Status {
	case concepts.CompletionStatusCompleted:
		if err := r.Delete(
			ctx, job,
			client.PropagationPolicy(metav1.DeletePropagationBackground),
			client.Preconditions{UID: &job.UID},
		); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
			return "", fmt.Errorf("removing the finished cleanup Job: %w", err)
		}

		return "", nil
	case concepts.CompletionStatusFailing:
		r.cleanupEvent(
			backup,
			"Deletion is waiting: the cleanup Job %s/%s failed (%s). Read its logs, correct the cause, "+
				"and delete the Job to try again",
			job.Namespace, job.Name, status.Reason,
		)

		return "", fmt.Errorf("%w: the cleanup Job %s/%s failed", errRepairable, job.Namespace, job.Name)
	}

	return "", errCleanupRunning
}

// releaseFinalizer removes the finalizer from the live object. A conflict
// means that the object changed, and the next look reads it again.
func (r *Reconciler) releaseFinalizer(ctx context.Context, backup *v1.DatabaseBackup) (hold, error) {
	var current v1.DatabaseBackup
	if err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(backup), &current); err != nil {
		return settle, client.IgnoreNotFound(err)
	}
	if !controllerutil.RemoveFinalizer(&current, logicalbackup.Finalizer) {
		return settle, nil
	}

	err := r.Update(ctx, &current)
	switch {
	case apierrors.IsConflict(err):
		return shortly, nil
	case err != nil:
		return settle, client.IgnoreNotFound(err)
	}

	return settle, nil
}

// leftEvent records that the dump stays in the bucket, and why, on the backup
// and on its controller owner. The owner can outlive the backup, so the key
// stays readable there.
func (r *Reconciler) leftEvent(backup *v1.DatabaseBackup, left string) {
	r.cleanupEvent(backup, "The dump object %q was left behind: %s", backup.Status.ObjectKey, left)

	owner := metav1.GetControllerOf(backup)
	if owner == nil {
		return
	}
	parent := &metav1.PartialObjectMetadata{
		TypeMeta:   metav1.TypeMeta{APIVersion: owner.APIVersion, Kind: owner.Kind},
		ObjectMeta: metav1.ObjectMeta{Name: owner.Name, Namespace: backup.Namespace, UID: owner.UID},
	}
	r.EventRecorder.Eventf(
		parent,
		backup,
		corev1.EventTypeWarning,
		eventReasonCleanup,
		eventActionFinalize,
		"The dump object %q of DatabaseBackup %s was left behind: %s",
		backup.Status.ObjectKey, backup.Name, left,
	)
}

// cleanupEvent records why the deletion leaves or holds the dump.
func (r *Reconciler) cleanupEvent(backup *v1.DatabaseBackup, format string, args ...any) {
	r.EventRecorder.Eventf(
		backup,
		nil,
		corev1.EventTypeWarning,
		eventReasonCleanup,
		eventActionFinalize,
		format,
		args...)
}
