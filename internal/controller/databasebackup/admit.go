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
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	components "github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// resolution is what the dump Job renders from.
type resolution struct {
	storage *clusterstorage.Storage
	bucket  *v1.ObjectStorageConfig
	// bucketSecret is the credentials Secret of the bucket, empty for
	// workload identity.
	bucketSecret string
	backupUser   v1.LocalCredentialsSecretRef
}

// admit resolves the references of the backup and starts it when they
// resolve and no writer holds the database. A started backup registers as a
// reader of the database, so a restore of it waits until the backup ends. A
// backup that waits holds nothing, so the wait has no bound.
func (r *Reconciler) admit(ctx context.Context, backup *v1.DatabaseBackup) (hold, error) {
	if failure := checkDumpEnv(backup.Spec.DumpEnv); failure != nil {
		return r.waiting(ctx, backup, failure)
	}

	res, failure, err := r.resolve(ctx, backup)
	if err != nil {
		return settle, err
	}
	if failure != nil {
		return r.waiting(ctx, backup, failure)
	}

	failure, err = r.databaseBusy(ctx, backup, res.storage)
	if err != nil {
		return settle, err
	}
	if failure != nil {
		return r.waiting(ctx, backup, failure)
	}

	db := res.storage.Database
	if err := r.registerReader(ctx, backup, db.Server, db.Host, db.Port, db.DatabaseName); err != nil {
		return settle, err
	}
	r.start(backup, res)

	// The key and the database must be in status before the Job exists, so
	// the requeue creates the Job from what the flush recorded.
	return shortly, nil
}

// waiting stages a check that holds the backup in Pending. It gives up a
// reader registration that a look which crashed before its status write left.
func (r *Reconciler) waiting(
	ctx context.Context,
	backup *v1.DatabaseBackup,
	failure *conditions.PreCheckFailure,
) (hold, error) {
	if err := storagewriter.ReleaseAllReaders(
		ctx,
		r.Client,
		r.APIReader,
		r.opts.ClaimNamespace,
		backup.UID,
	); err != nil {
		return settle, err
	}

	backup.Status.Phase = v1.DatabaseBackupPending
	conditions.Stage(backup, conditions.Failed(backup, failure))

	return hold{after: r.opts.RetryInterval}, nil
}

// checkDumpEnv refuses a dump environment that can redirect the dump. The
// schema refuses a reserved extraEnv name. Only the prefix of an envFrom
// source needs this check.
func checkDumpEnv(env *v1.DumpEnvSpec) *conditions.PreCheckFailure {
	if reserved := components.ReservedEnv(env); len(reserved) > 0 {
		return logicalbackup.InvalidReference(
			"dumpEnv sets %s in extraEnv. Every name that starts with PG or UPLOAD_ is reserved",
			strings.Join(reserved, ", "),
		)
	}
	if unsafe := components.UnsafeEnvFrom(env); len(unsafe) > 0 {
		return logicalbackup.InvalidReference(
			"dumpEnv has extraEnvFrom %s without a safe prefix. Give each source a prefix "+
				"that cannot make a PG* or UPLOAD_* name",
			strings.Join(unsafe, ", "),
		)
	}

	return nil
}

// resolve reads the database chain, the bucket, and the Secrets that the Job
// mounts, all live. It returns a failure that the user must see, or an error
// to retry.
func (r *Reconciler) resolve(
	ctx context.Context,
	backup *v1.DatabaseBackup,
) (*resolution, *conditions.PreCheckFailure, error) {
	storage, unresolved, err := clusterstorage.ResolveContract(
		ctx,
		r.APIReader,
		clusterstorage.KindDatabase,
		types.NamespacedName{Namespace: backup.Namespace, Name: backup.Spec.DatabaseConfigRef},
	)
	if err != nil {
		return nil, nil, err
	}
	if unresolved != nil {
		return nil, unresolved.PreCheck(v1.ReasonInvalidReference), nil
	}

	dbConfig := storage.Read.DatabaseConfig
	if failure := requireBackupUser(dbConfig); failure != nil {
		return nil, failure, nil
	}
	if failure := requireProbedServer(storage.Read.DatabaseServerConfig); failure != nil {
		return nil, failure, nil
	}

	var bucket v1.ObjectStorageConfig
	bucketKey := types.NamespacedName{Namespace: backup.Namespace, Name: backup.Spec.StorageRef}
	if err := r.APIReader.Get(ctx, bucketKey, &bucket); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, logicalbackup.InvalidReference("ObjectStorageConfig %s does not exist", bucketKey), nil
		}

		return nil, nil, fmt.Errorf("reading ObjectStorageConfig %s: %w", bucketKey, err)
	}

	backupUser := *dbConfig.Spec.BackupCredentialsSecretRef
	bucketSecret, failure, err := r.checkCredentials(ctx, backup.Namespace, backupUser, &bucket)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	return &resolution{
		storage:      storage,
		bucket:       &bucket,
		bucketSecret: bucketSecret,
		backupUser:   backupUser,
	}, nil, nil
}

// requireBackupUser requires the backup user that a dump runs as.
func requireBackupUser(dbConfig *v1.DatabaseConfig) *conditions.PreCheckFailure {
	if dbConfig.Spec.BackupCredentialsSecretRef != nil {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason: v1.ReasonMissingSecret,
		Message: fmt.Sprintf(
			"DatabaseConfig %s has no backupCredentialsSecretRef, which a dump needs",
			client.ObjectKeyFromObject(dbConfig),
		),
	}
}

// requireProbedServer requires the major version that the controller of the
// server probed for its current spec. The dump runs client tools of that
// major, and a guessed major risks a pg_dump that is older than the server.
// The controller keeps the last version while a retargeted server is
// unreachable, so only a Ready of the current generation proves the version.
func requireProbedServer(server *v1.DatabaseServerConfig) *conditions.PreCheckFailure {
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	probed := server.Status.ServerVersion != "" && ready != nil &&
		ready.Status == metav1.ConditionTrue && ready.ObservedGeneration == server.Generation
	if probed {
		return nil
	}

	return logicalbackup.InvalidReference(
		"DatabaseServerConfig %s has no status.serverVersion for its current spec yet. "+
			"The dump runs the client tools of that version",
		client.ObjectKeyFromObject(server),
	)
}

// checkCredentials checks the two Secrets that the Job mounts, in the
// namespace of the backup. It returns the name of the credentials Secret of
// the bucket, which is empty for workload identity.
func (r *Reconciler) checkCredentials(
	ctx context.Context,
	namespace string,
	backupUser v1.LocalCredentialsSecretRef,
	bucket *v1.ObjectStorageConfig,
) (string, *conditions.PreCheckFailure, error) {
	message, err := secretref.CheckKeys(
		ctx,
		r.APIReader,
		types.NamespacedName{Namespace: namespace, Name: backupUser.Name},
		backupUser.UsernameKey,
		backupUser.PasswordKey,
	)
	if err != nil {
		return "", nil, fmt.Errorf("reading the Secret of the backup user: %w", err)
	}
	if message != "" {
		return "", &conditions.PreCheckFailure{
			Reason:  v1.ReasonMissingSecret,
			Message: "the Secret of the backup user does not resolve: " + message,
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

// databaseBusy reports a writer Lease on the database of storage, from a
// restore of the database or of a cluster, as a DatabaseBusy failure that
// names the writers. A dump taken while a restore rewrites the database holds
// half of each.
func (r *Reconciler) databaseBusy(
	ctx context.Context,
	backup *v1.DatabaseBackup,
	storage *clusterstorage.Storage,
) (*conditions.PreCheckFailure, error) {
	db := storage.Database
	key := clusterstorage.DatabaseClaimKey(backup.Namespace, db.Host, db.Port, db.DatabaseName)
	writers, err := storagewriter.LiveExcept(
		ctx,
		r.APIReader,
		r.opts.ClaimNamespace,
		key,
		clusterstorage.ClaimLeaseName(key),
		storagewriter.Writer{
			Kind:      backup.GetKind(),
			Namespace: backup.Namespace,
			Name:      backup.Name,
			UID:       backup.UID,
			Contract:  clusterstorage.DatabaseContract(db.Server, db.DatabaseName),
		},
	)
	if err != nil {
		return nil, err
	}
	if len(writers) == 0 {
		return nil, nil
	}

	return &conditions.PreCheckFailure{
		Reason: v1.ReasonDatabaseBusy,
		Message: fmt.Sprintf(
			"the database %s has other writers: %s. The dump waits until they are done",
			key, strings.Join(writers, ", "),
		),
	}, nil
}

// registerReader registers backup as a reader of the database on the server
// at host and port.
func (r *Reconciler) registerReader(
	ctx context.Context,
	backup *v1.DatabaseBackup,
	server types.NamespacedName,
	host string,
	port int32,
	databaseName string,
) error {
	key := clusterstorage.DatabaseClaimKey(backup.Namespace, host, port, databaseName)

	return storagewriter.RegisterReader(
		ctx,
		r.Client,
		r.APIReader,
		r.opts.ClaimNamespace,
		key,
		clusterstorage.ClaimLeaseName(key),
		storagewriter.Writer{
			Kind:      backup.GetKind(),
			Namespace: backup.Namespace,
			Name:      backup.Name,
			UID:       backup.UID,
			Contract:  clusterstorage.DatabaseContract(server, databaseName),
		},
	)
}

// start records the key, the bucket, and the database of the backup and moves
// it to Running. start only mutates status. The caller persists it.
func (r *Reconciler) start(backup *v1.DatabaseBackup, res *resolution) {
	db := res.storage.Database

	backup.Status.Phase = v1.DatabaseBackupRunning
	backup.Status.ObjectKey = components.ObjectKey(
		res.bucket.BasePath(), backup.Namespace, backup.Spec.DatabaseConfigRef, backup.UID,
	)
	backup.Status.BucketRef = res.bucket.Name
	backup.Status.BucketLocation = res.bucket.Location()
	backup.Status.Database = &v1.RecordedDatabase{
		Server:        db.Server.Name,
		Host:          db.Host,
		Port:          db.Port,
		Name:          db.DatabaseName,
		ServerVersion: res.storage.Read.DatabaseServerConfig.Status.ServerVersion,
	}
	r.recovered(backup)

	conditions.Stage(backup, progressing(backup, "the dump Job starts"))
	r.EventRecorder.Eventf(
		backup,
		nil,
		corev1.EventTypeNormal,
		eventReasonStarted,
		eventActionBackup,
		"The dump of database %s/%s on %s:%d started",
		backup.Namespace,
		db.DatabaseName,
		db.Host,
		db.Port,
	)
}
