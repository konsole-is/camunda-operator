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
	"strings"

	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// dumpSource is the dump that a restore reads.
type dumpSource struct {
	backupUID types.UID
	objectKey string
	bucket    *v1.ObjectStorageConfig
}

// resolution is what the pg_restore Job renders from.
type resolution struct {
	source  *dumpSource
	storage *clusterstorage.Storage
	// bucketSecret is the credentials Secret of the bucket, empty for
	// workload identity.
	bucketSecret string
	owner        v1.LocalCredentialsSecretRef
}

// key is the claim key of the database that res resolved.
func (res *resolution) key(namespace string) string {
	db := res.storage.Database

	return clusterstorage.DatabaseClaimKey(namespace, db.Host, db.Port, db.DatabaseName)
}

// admit resolves the source and the database of the restore and starts it.
// A standalone restore first registers itself as a writer of the database,
// and starts only when a later look finds no other writer and no reader, such
// as a running backup. If that look finds one, the restore gives its own
// registration up and waits. So two restores never hold the database
// together, and a restore that waits holds nothing.
func (r *Reconciler) admit(ctx context.Context, restore *v1.DatabaseRestore) (hold, error) {
	res, failure, err := r.resolve(ctx, restore)
	if err != nil {
		return settle, err
	}
	if failure != nil {
		return r.waiting(ctx, restore, failure)
	}

	if standalone(restore) {
		key := res.key(restore.Namespace)
		writer := writerOf(restore, res.storage)

		others, err := storagewriter.LiveExcept(
			ctx, r.APIReader, r.opts.ClaimNamespace, key, clusterstorage.ClaimLeaseName(key), writer,
		)
		if err != nil {
			return settle, err
		}
		// A backup that dumps the database registers as a reader. A restore
		// that starts under it leaves a dump of half of each.
		readers, err := storagewriter.Readers(
			ctx, r.APIReader, r.opts.ClaimNamespace, key, clusterstorage.ClaimLeaseName(key), writer.Contract,
		)
		if err != nil {
			return settle, err
		}
		others = append(others, readers...)
		if len(others) > 0 {
			return r.waiting(ctx, restore, &conditions.PreCheckFailure{
				Reason: v1.ReasonDatabaseBusy,
				Message: fmt.Sprintf(
					"the database %s has other writers or a running backup: %s. The restore starts when they are done",
					key, strings.Join(others, ", "),
				),
			})
		}

		registered, err := r.registered(ctx, key, restore)
		if err != nil {
			return settle, err
		}
		if !registered {
			if err := storagewriter.Register(
				ctx, r.Client, r.APIReader, r.opts.ClaimNamespace, key, clusterstorage.ClaimLeaseName(key), writer,
			); err != nil {
				return settle, err
			}
			restore.Status.Phase = v1.DatabaseRestorePending
			conditions.Stage(
				restore,
				progressing(restore, "the restore holds the database and looks for other writers"),
			)

			// The next look reads the writers again. A writer that registered
			// at the same time is visible then.
			return shortly, nil
		}
	}

	r.start(restore, res)

	// The pinned source and database must be in status before the Job
	// exists, so the requeue creates the Job from what the flush recorded.
	return shortly, nil
}

// waiting holds the restore in Pending with failure. A standalone restore
// gives up its writer registration, so a restore that waits holds nothing.
func (r *Reconciler) waiting(
	ctx context.Context,
	restore *v1.DatabaseRestore,
	failure *conditions.PreCheckFailure,
) (hold, error) {
	if err := storagewriter.ReleaseAll(ctx, r.Client, r.APIReader, r.opts.ClaimNamespace, restore.UID); err != nil {
		return settle, err
	}

	restore.Status.Phase = v1.DatabaseRestorePending
	conditions.Stage(restore, conditions.Failed(restore, failure))

	return hold{after: r.opts.RetryInterval}, nil
}

// resolve reads the source, the database chain, and the Secrets that the Job
// mounts, all live. A restore that started reads the source that status
// pinned: the same DatabaseBackup UID, key, and bucket location.
func (r *Reconciler) resolve(
	ctx context.Context,
	restore *v1.DatabaseRestore,
) (*resolution, *conditions.PreCheckFailure, error) {
	source, failure, err := r.resolveSource(ctx, restore)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	storage, failure, err := r.resolveDatabase(ctx, restore)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	owner := storage.Read.DatabaseConfig.Spec.CredentialsSecretRef
	bucketSecret, failure, err := r.checkCredentials(ctx, restore.Namespace, owner, source.bucket)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	return &resolution{source: source, storage: storage, bucketSecret: bucketSecret, owner: owner}, nil, nil
}

// resolveSource reads the dump of the source. With source.backupRef, it
// requires a Completed DatabaseBackup and reads the key and the bucket that
// the backup recorded. With source.object, it reads the named key in the
// named bucket.
func (r *Reconciler) resolveSource(
	ctx context.Context,
	restore *v1.DatabaseRestore,
) (*dumpSource, *conditions.PreCheckFailure, error) {
	source := &dumpSource{}
	bucketName, location := "", ""

	switch {
	case restore.Spec.Source.BackupRef != nil:
		key := types.NamespacedName{Namespace: restore.Namespace, Name: restore.Spec.Source.BackupRef.Name}
		var backup v1.DatabaseBackup
		if err := r.APIReader.Get(ctx, key, &backup); err != nil {
			if apierrors.IsNotFound(err) {
				return nil, logicalbackup.InvalidReference("DatabaseBackup %s does not exist", key), nil
			}

			return nil, nil, fmt.Errorf("reading DatabaseBackup %s: %w", key, err)
		}
		if pinned := restore.Status.BackupUID; pinned != "" && backup.UID != pinned {
			return nil, logicalbackup.InvalidReference(
				"DatabaseBackup %s now has the UID %s, and the restore started from the backup with the UID %s",
				key, backup.UID, pinned,
			), nil
		}
		if backup.Status.Phase != v1.DatabaseBackupCompleted {
			return nil, logicalbackup.InvalidReference(
				"DatabaseBackup %s is not Completed. Its phase is %q", key, backup.Status.Phase,
			), nil
		}
		source.backupUID = backup.UID
		source.objectKey = backup.Status.ObjectKey
		bucketName, location = backup.Status.BucketRef, backup.Status.BucketLocation
	case restore.Spec.Source.Object != nil:
		source.objectKey = restore.Spec.Source.Object.Key
		bucketName = restore.Spec.Source.Object.StorageRef
	default:
		return nil, logicalbackup.InvalidReference("source names neither backupRef nor object"), nil
	}

	// A restore that started reads the dump where it was at the start.
	if restore.Status.BucketLocation != "" {
		location = restore.Status.BucketLocation
	}

	bucketKey := types.NamespacedName{Namespace: restore.Namespace, Name: bucketName}
	var bucket v1.ObjectStorageConfig
	if err := r.APIReader.Get(ctx, bucketKey, &bucket); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, logicalbackup.InvalidReference("ObjectStorageConfig %s does not exist", bucketKey), nil
		}

		return nil, nil, fmt.Errorf("reading ObjectStorageConfig %s: %w", bucketKey, err)
	}
	if location != "" && bucket.Location() != location {
		return nil, logicalbackup.InvalidReference(
			"ObjectStorageConfig %s now points at %s, and the dump is at %s",
			bucketKey, bucket.Location(), location,
		), nil
	}
	source.bucket = &bucket

	return source, nil, nil
}

// resolveDatabase reads the database chain of the restore and requires the
// version that the controller of the server probed for its current spec. The
// Job runs client tools of that major, and a guessed major risks a
// pg_restore that is older than the server.
func (r *Reconciler) resolveDatabase(
	ctx context.Context,
	restore *v1.DatabaseRestore,
) (*clusterstorage.Storage, *conditions.PreCheckFailure, error) {
	storage, unresolved, err := clusterstorage.ResolveContract(
		ctx,
		r.APIReader,
		clusterstorage.KindDatabase,
		types.NamespacedName{Namespace: restore.Namespace, Name: restore.Spec.DatabaseConfigRef},
	)
	if err != nil {
		return nil, nil, err
	}
	if unresolved != nil {
		return nil, unresolved.PreCheck(v1.ReasonInvalidReference), nil
	}

	server := storage.Read.DatabaseServerConfig
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	probed := server.Status.ServerVersion != "" && ready != nil &&
		ready.Status == metav1.ConditionTrue && ready.ObservedGeneration == server.Generation
	if !probed {
		return nil, logicalbackup.InvalidReference(
			"DatabaseServerConfig %s has no status.serverVersion for its current spec yet. "+
				"The restore runs the client tools of that version",
			client.ObjectKeyFromObject(server),
		), nil
	}

	return storage, nil, nil
}

// checkCredentials checks the two Secrets that the Job mounts, in the
// namespace of the restore. It returns the name of the credentials Secret of
// the bucket, which is empty for workload identity.
func (r *Reconciler) checkCredentials(
	ctx context.Context,
	namespace string,
	owner v1.LocalCredentialsSecretRef,
	bucket *v1.ObjectStorageConfig,
) (string, *conditions.PreCheckFailure, error) {
	message, err := secretref.CheckKeys(
		ctx,
		r.APIReader,
		types.NamespacedName{Namespace: namespace, Name: owner.Name},
		owner.UsernameKey,
		owner.PasswordKey,
	)
	if err != nil {
		return "", nil, fmt.Errorf("reading the Secret of the application user: %w", err)
	}
	if message != "" {
		return "", &conditions.PreCheckFailure{
			Reason:  v1.ReasonMissingSecret,
			Message: "the Secret of the application user does not resolve: " + message,
		}, nil
	}

	credentials := bucket.CredentialsSecret()
	if credentials == nil {
		return "", nil, nil
	}

	message, err = secretref.CheckKeys(
		ctx, r.APIReader, types.NamespacedName{Namespace: namespace, Name: credentials.Name}, credentials.Keys...,
	)
	if err != nil {
		return "", nil, fmt.Errorf("reading the credentials of the bucket: %w", err)
	}
	if message != "" {
		return "", &conditions.PreCheckFailure{
			Reason:  v1.ReasonMissingCredentials,
			Message: "the credentials of ObjectStorageConfig " + bucket.Name + " do not resolve: " + message,
		}, nil
	}

	return credentials.Name, nil, nil
}

// writerOf returns the writer that restore registers on the database of
// storage. A restore writes for no cluster.
func writerOf(restore *v1.DatabaseRestore, storage *clusterstorage.Storage) storagewriter.Writer {
	return storagewriter.Writer{
		Kind:      restore.GetKind(),
		Namespace: restore.Namespace,
		Name:      restore.Name,
		UID:       restore.UID,
		Contract:  clusterstorage.DatabaseContract(storage.Database.Server, storage.Database.DatabaseName),
	}
}

// registered reports whether the writer Lease of restore on key exists.
func (r *Reconciler) registered(ctx context.Context, key string, restore *v1.DatabaseRestore) (bool, error) {
	var lease coordinationv1.Lease
	err := r.APIReader.Get(
		ctx, types.NamespacedName{
			Namespace: r.opts.ClaimNamespace, Name: storagewriter.LeaseName(key, restore.UID),
		}, &lease,
	)
	switch {
	case err == nil:
		return true, nil
	case apierrors.IsNotFound(err):
		return false, nil
	default:
		return false, fmt.Errorf("reading the writer Lease of the restore: %w", err)
	}
}

// start pins the source and the database of the restore and moves it to
// Restoring. start only mutates status. The caller persists it.
func (r *Reconciler) start(restore *v1.DatabaseRestore, res *resolution) {
	db := res.storage.Database

	restore.Status.Phase = v1.DatabaseRestoreRestoring
	restore.Status.BackupUID = res.source.backupUID
	restore.Status.ObjectKey = res.source.objectKey
	restore.Status.BucketRef = res.source.bucket.Name
	restore.Status.BucketLocation = res.source.bucket.Location()
	restore.Status.Database = &v1.RecordedDatabase{
		Server:        db.Server.Name,
		Host:          db.Host,
		Port:          db.Port,
		Name:          db.DatabaseName,
		ServerVersion: res.storage.Read.DatabaseServerConfig.Status.ServerVersion,
	}
	restore.Status.FirstFailedAt = nil

	conditions.Stage(restore, progressing(restore, "the pg_restore Job starts"))
	r.EventRecorder.Eventf(
		restore,
		nil,
		corev1.EventTypeNormal,
		eventReasonStarted,
		eventActionRestore,
		"The restore of %s into database %s on %s:%d started",
		res.source.objectKey,
		db.DatabaseName,
		db.Host,
		db.Port,
	)
}
