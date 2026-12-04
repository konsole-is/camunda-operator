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
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	camundacluster "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/management"
	"github.com/konsole-is/camunda-operator/pkg/mirror"
)

// dumpResolution is what the Dumping step needs to create its DatabaseBackup.
type dumpResolution struct {
	cluster *v1.CamundaCluster
	// clusterDump is the spec.backup.dump block of the cluster through its
	// preset, or nil.
	clusterDump *v1.BackupDumpSpec
}

// admit runs the full pre-checks and starts the backup when they pass. The
// full pre-checks run only here. A backup that started already owns its
// resolved identity, and a pre-check that runs again mid-run lets a broken
// reference park it forever. A backup that leaves without a start holds no
// claim: every park and every error releases the Lease when this backup
// holds it.
func (r *LogicalBackupRDBMSReconciler) admit(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (_ hold, err error) {
	// The backup can hold the Lease at any exit: from the claim below, or
	// from a start whose status flush failed and lost the id. A held Lease
	// with no id blocks every sibling until this backup passes its checks,
	// and a park can last as long as the backup does. Release is a no-op for
	// a backup that holds nothing.
	started := false
	defer func() {
		if started {
			return
		}
		if releaseErr := r.releaseClaim(ctx, backup); releaseErr != nil {
			err = errors.Join(err, releaseErr)
		}
	}()

	foreign, err := r.foreignChild(ctx, backup)
	if err != nil {
		return settle, err
	}
	if foreign != nil {
		r.failForeign(backup, foreign)

		return settle, nil
	}

	precheck, err := logicalbackup.PreCheck(ctx, logicalbackup.PreCheckRequest{
		Reader:     r.APIReader,
		Ref:        backup.Spec.ClusterRef,
		Namespace:  backup.Namespace,
		Kind:       clusterstorage.KindDatabase,
		Consumer:   consumer,
		InProgress: r.inProgress(backup),
	})
	if err != nil {
		var failure *conditions.PreCheckFailure
		if errors.As(err, &failure) {
			return r.parkPending(backup, failure), nil
		}

		return settle, err
	}

	if failure := logicalbackup.ClusterConverged(precheck.Cluster); failure != nil {
		return r.parkPending(backup, failure), nil
	}
	if _, failure, err := r.resolveDump(ctx, backup, precheck); err != nil || failure != nil {
		if err != nil {
			return settle, err
		}

		return r.parkPending(backup, failure), nil
	}
	if failure := r.checkManagement(ctx, precheck.Cluster); failure != nil {
		return r.parkPending(backup, failure), nil
	}

	// The claim is the gate. The pre-checks above order the claimants and
	// check the references. Only the Lease decides who holds the cluster.
	// The backup takes the Lease before it writes its identity.
	blocked, err := r.claimCluster(ctx, backup)
	if err != nil {
		return settle, err
	}
	if blocked != "" {
		return r.parkPending(backup, &conditions.PreCheckFailure{
			Reason:  v1.ReasonBackupInProgress,
			Message: blocked,
		}), nil
	}

	hash, failure, err := r.rolledOutConfigHash(ctx, precheck)
	if err != nil {
		return settle, err
	}
	if failure != nil {
		return r.parkPending(backup, failure), nil
	}

	highest, err := r.highestSiblingBackupID(ctx, backup)
	if err != nil {
		return settle, err
	}
	r.start(backup, precheck, highest, hash)
	started = true

	// The identity must be in status before the DatabaseBackup exists.
	// Otherwise a crash between the two allocates a second id and pins a
	// second bucket. The deferred flush writes the identity, and the requeue
	// re-enters with it recorded.
	return shortly, nil
}

// foreignChild reads the DatabaseBackup of the name of backup from the live
// API and returns it when backup does not control it, or nil.
func (r *LogicalBackupRDBMSReconciler) foreignChild(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (*v1.DatabaseBackup, error) {
	var child v1.DatabaseBackup
	err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(backup), &child)
	switch {
	case apierrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("reading the DatabaseBackup: %w", err)
	case metav1.IsControlledBy(&child, backup):
		return nil, nil
	}

	return &child, nil
}

// parkPending records a pre-check failure as the documented Pending phase and
// a Ready condition that carries the reason. Nothing watches most of the
// checked references from here, so the reconcile comes back on a timer.
func (r *LogicalBackupRDBMSReconciler) parkPending(
	backup *v1.LogicalBackupRDBMS,
	failure *conditions.PreCheckFailure,
) hold {
	backup.Status.Phase = v1.LogicalBackupPending
	conditions.Stage(backup, conditions.Failed(backup, failure))

	return hold{after: r.opts.RetryInterval}
}

// resolveDump resolves what the DatabaseBackup of the backup is created
// from, and checks what a dump needs before the backup takes the cluster:
// the backup user, the probed server, the database that Zeebe runs, the
// Secrets, and the environment of spec.dump. A missing object of the
// database chain reports InvalidReference before any check of what the
// chain holds. It returns a failure that the user must see, or an error to
// retry. The DatabaseBackup checks the same inputs again when it starts.
func (r *LogicalBackupRDBMSReconciler) resolveDump(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
	precheck *logicalbackup.PreCheckResult,
) (*dumpResolution, *conditions.PreCheckFailure, error) {
	storage, unresolved, err := precheck.Storage.Resolve(ctx, r.APIReader)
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

	if failure, err := r.zeebeRunsDatabase(ctx, precheck.Cluster, storage); err != nil || failure != nil {
		return nil, failure, err
	}

	failure, err := r.checkCredentials(
		ctx, precheck.Cluster, precheck.Bucket, *dbConfig.Spec.BackupCredentialsSecretRef,
	)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	if failure := checkDumpEnv(backup); failure != nil {
		return nil, failure, nil
	}

	clusterDump, failure, err := r.clusterDump(ctx, precheck.Cluster)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	return &dumpResolution{cluster: precheck.Cluster, clusterDump: clusterDump}, nil, nil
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
// server probed. The dump runs client tools of that major. A guessed major
// risks a pg_dump that is older than the server.
func requireProbedServer(server *v1.DatabaseServerConfig) *conditions.PreCheckFailure {
	if serverProbedForCurrentSpec(server) {
		return nil
	}

	return logicalbackup.InvalidReference(
		"DatabaseServerConfig %s has not been probed for its current spec: its controller "+
			"publishes status.serverVersion once it reaches the server as declared, and the "+
			"dump needs it to run matching client tools",
		client.ObjectKeyFromObject(server),
	)
}

// serverProbedForCurrentSpec reports whether the version that the server
// publishes belongs to the spec that it has now. That is the case when Ready
// is True for the current generation and a version is recorded. The
// controller keeps the last version while a retargeted server is unreachable,
// so the version alone can belong to the old server. Only a current Ready
// proves that it belongs to this one.
func serverProbedForCurrentSpec(server *v1.DatabaseServerConfig) bool {
	if server.Status.ServerVersion == "" {
		return false
	}
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)

	return ready != nil &&
		ready.Status == metav1.ConditionTrue &&
		ready.ObservedGeneration == server.Generation
}

// zeebeRunsDatabase requires the database that a dump captures to be the one
// that the live Zeebe pod template names. The database of the dump is the
// DatabaseServerConfig host and port and the DatabaseConfig database name, as
// resolved now. The pinned config hash proves only that Zeebe did not roll
// since the start. It cannot tell that the referents changed while the
// cluster controller did not render them yet. In that window the dump reads
// the new referents while Zeebe still runs the old database. Then a dump and
// a Zeebe backup of two databases report one restore point. The template
// carries the URL that Zeebe runs, so the function compares the two directly.
// A mismatch is a wait. No dump starts until the cluster rolls to the
// referenced database or the referents go back.
func (r *LogicalBackupRDBMSReconciler) zeebeRunsDatabase(
	ctx context.Context,
	cluster *v1.CamundaCluster,
	storage *clusterstorage.Storage,
) (*conditions.PreCheckFailure, error) {
	running, failure, err := r.zeebeDatabase(ctx, cluster)
	if err != nil || failure != nil {
		return failure, err
	}

	db := storage.Database
	wanted := camundacluster.RDBMSURL(db.Host, db.Port, db.DatabaseName)
	if running != wanted {
		return &conditions.PreCheckFailure{
			Reason: v1.ReasonProgressing,
			Message: fmt.Sprintf(
				"Zeebe of CamundaCluster %s/%s runs %s, but DatabaseConfig %s/%s and "+
					"DatabaseServerConfig %s now resolve to %s; the dump waits until Zeebe runs "+
					"the database it would capture",
				cluster.Namespace, cluster.Name, running,
				storage.Read.DatabaseConfig.Namespace, storage.Read.DatabaseConfig.Name, db.Server.Name, wanted,
			),
		}, nil
	}

	return nil, nil
}

// zeebeDatabase returns the relational storage URL in the live Zeebe pod
// template of cluster. A workload that carries no URL yet is a failure with
// reason Progressing.
func (r *LogicalBackupRDBMSReconciler) zeebeDatabase(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) (string, *conditions.PreCheckFailure, error) {
	workload, failure, err := camundacluster.LiveZeebeWorkload(ctx, r.APIReader, cluster)
	if err != nil || failure != nil {
		return "", failure, err
	}

	running, ok := camundacluster.TemplateEnvValue(&workload.Spec.Template, camundaconfig.KeyRDBMSURL.Env())
	if !ok {
		return "", &conditions.PreCheckFailure{
			Reason: v1.ReasonProgressing,
			Message: fmt.Sprintf(
				"the Zeebe workload %s/%s carries no relational storage URL yet; the backup needs "+
					"the database it runs to compare against", workload.Namespace, workload.Name,
			),
		}, nil
	}

	return running, nil, nil
}

// checkCredentials checks the two Secrets that the dump mounts: the backup
// user of the database and the static credentials of the bucket. Both live
// in the namespace of the cluster.
func (r *LogicalBackupRDBMSReconciler) checkCredentials(
	ctx context.Context,
	cluster *v1.CamundaCluster,
	bucket *v1.ObjectStorageConfig,
	dbSecret v1.LocalCredentialsSecretRef,
) (*conditions.PreCheckFailure, error) {
	failure, err := mirror.CheckLocalSecret(
		ctx, r.APIReader, cluster.Namespace, dbSecret.Name, v1.ReasonMissingSecret, "dump",
		dbSecret.UsernameKey, dbSecret.PasswordKey,
	)
	if err != nil || failure != nil {
		return failure, err
	}

	credentials := bucket.CredentialsSecret()
	if credentials == nil {
		return nil, nil
	}

	return mirror.CheckLocalSecret(
		ctx, r.APIReader, cluster.Namespace, credentials.Name, v1.ReasonMissingCredentials, "bucket",
		credentials.Keys...,
	)
}

// checkDumpEnv applies the environment bound to the spec.dump of the backup.
// The spec.backup.dump of the cluster is the policy of its owner inside
// their own boundary, so it has no bound. The CRD schema enforces the
// extraEnv rule too. The DatabaseBackup checks the same bound again, but the
// backup checks it here so that a backup with an unsafe source never takes
// the cluster.
func checkDumpEnv(backup *v1.LogicalBackupRDBMS) *conditions.PreCheckFailure {
	if backup.Spec.Dump == nil {
		return nil
	}
	env := &v1.DumpEnvSpec{ExtraEnv: backup.Spec.Dump.ExtraEnv, ExtraEnvFrom: backup.Spec.Dump.ExtraEnvFrom}

	if reserved := databasebackup.ReservedEnv(env); len(reserved) > 0 {
		return logicalbackup.InvalidReference(
			"the backup's dump block sets %s in extraEnv; every name under PG or UPLOAD_ is "+
				"reserved, so a dump cannot be redirected or run as someone else",
			strings.Join(reserved, ", "),
		)
	}
	if unsafe := databasebackup.UnsafeEnvFrom(env); len(unsafe) > 0 {
		return logicalbackup.InvalidReference(
			"the backup's dump block has extraEnvFrom %s without a safe prefix; a source "+
				"could otherwise supply PGHOSTADDR and redirect the dump",
			strings.Join(unsafe, ", "),
		)
	}

	return nil
}

// clusterDump returns the spec.backup.dump block of the cluster, merged with
// the preset of the cluster when it names one, or nil when neither sets it.
func (r *LogicalBackupRDBMSReconciler) clusterDump(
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

// checkManagement checks that the management binding is usable at admission,
// so a backup never dumps gigabytes that it cannot pair with a Zeebe backup
// afterwards. The step that needs the client builds it again.
func (r *LogicalBackupRDBMSReconciler) checkManagement(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) *conditions.PreCheckFailure {
	_, failure, err := management.NewClient(ctx, r.APIReader, cluster)
	if err != nil {
		return &conditions.PreCheckFailure{Reason: v1.ReasonConnectionFailed, Message: err.Error()}
	}

	return failure
}

// rolledOutConfigHash returns the config hash of the live Zeebe workload
// when every broker runs its pod template, the workload runs the Camunda
// version that the cluster publishes, and the template names the backup
// store of the precheck bucket. Zeebe not yet running them returns a
// failure with reason Progressing. A read error returns an error.
func (r *LogicalBackupRDBMSReconciler) rolledOutConfigHash(
	ctx context.Context,
	precheck *logicalbackup.PreCheckResult,
) (string, *conditions.PreCheckFailure, error) {
	workload, failure, err := camundacluster.LiveZeebeWorkload(ctx, r.APIReader, precheck.Cluster)
	if err != nil || failure != nil {
		return "", failure, err
	}
	// The template changes before the first broker restarts. A hash read
	// during a rollout can name a configuration that no broker runs.
	if failure := camundacluster.RolledOut(workload); failure != nil {
		return "", failure, nil
	}
	// start records the version of the binding, and the later checks compare
	// the workload with it.
	if failure := camundacluster.RunsPublishedVersion(workload, precheck.Cluster); failure != nil {
		return "", failure, nil
	}
	if failure := camundacluster.RunsBackupStore(
		&workload.Spec.Template, precheck.Cluster, precheck.Bucket,
	); failure != nil {
		return "", failure, nil
	}

	hash, failure := camundacluster.RunningConfigHash(workload)

	return hash, failure, nil
}

// highestSiblingBackupID returns the highest backup ID among the other
// backups of this kind that name the same cluster, terminal ones included, or
// zero. It arbitrates the ID allocation against the siblings that this
// controller can see. A clock that stepped backwards then cannot hand out an
// ID that one of them holds. The id does not name the dump: the key of the
// dump carries the UID of the DatabaseBackup.
func (r *LogicalBackupRDBMSReconciler) highestSiblingBackupID(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
) (int64, error) {
	var list v1.LogicalBackupRDBMSList
	if err := r.APIReader.List(ctx, &list, client.InNamespace(backup.Namespace)); err != nil {
		return 0, fmt.Errorf("listing LogicalBackupRDBMS: %w", err)
	}

	cluster := clusterKey(backup)
	var highest int64
	for i := range list.Items {
		other := &list.Items[i]
		if other.UID == backup.UID || clusterKey(other) != cluster {
			continue
		}
		highest = max(highest, other.Status.BackupID)
	}

	return highest, nil
}

// start allocates the identity of the backup, pins the bucket that it writes
// through, and records the effective restore size of the brokers. The id
// comes after the highest id that a visible sibling holds, so a clock that
// stepped backwards cannot reuse one. start only mutates status. The caller
// persists it.
func (r *LogicalBackupRDBMSReconciler) start(
	backup *v1.LogicalBackupRDBMS,
	precheck *logicalbackup.PreCheckResult,
	highestSiblingID int64,
	workloadConfigHash string,
) {
	id := logicalbackup.AllocateBackupIDAfter(metav1.Now(), highestSiblingID)
	cluster := precheck.Cluster

	backup.Status.BackupID = id
	backup.Status.BucketRef = precheck.Bucket.Name
	backup.Status.BucketGeneration = precheck.Bucket.Generation
	backup.Status.BucketLocation = precheck.Bucket.Location()
	backup.Status.WorkloadConfigHash = workloadConfigHash
	backup.Status.ClusterUID = cluster.UID
	// checkManagement ran before this point, so the binding is published.
	backup.Status.Version = cluster.Status.Management.Version
	backup.Status.Step = v1.StepDumping
	backup.Status.Phase = v1.LogicalBackupRunning

	logicalbackup.RecordStorageSizes(&backup.Status.StorageSizes, v1.LogicalBackupStorageSizes{
		Zeebe: logicalbackup.ZeebeSize(cluster.Status.Volumes),
	})

	conditions.Stage(backup, progressing(backup, "the DatabaseBackup starts"))
	r.EventRecorder.Eventf(
		backup,
		nil,
		corev1.EventTypeNormal,
		eventReasonStarted,
		eventActionBackup,
		"Backup %d of CamundaCluster %s/%s started",
		id,
		cluster.Namespace,
		cluster.Name,
	)
}

// workloadUnchanged requires the live Zeebe workload to still carry the
// config hash and the Camunda version pinned at start. A change means that
// Zeebe rolled to another configuration, for example a swapped database, or
// to another version. A dump paired with a Zeebe backup taken now then
// reports an unusable restore point as complete.
func (r *LogicalBackupRDBMSReconciler) workloadUnchanged(
	ctx context.Context,
	backup *v1.LogicalBackupRDBMS,
	cluster *v1.CamundaCluster,
) (*conditions.PreCheckFailure, error) {
	hash, version, failure, err := r.runningZeebe(ctx, cluster)
	if err != nil || failure != nil {
		return failure, err
	}
	if version != backup.Status.Version {
		return logicalbackup.InvalidReference(
			"the Zeebe workload of CamundaCluster %s/%s now runs Camunda %s, but the backup recorded %s "+
				"at start, so the dump and a Zeebe backup taken now are not one restore point",
			cluster.Namespace, cluster.Name, version, backup.Status.Version,
		), nil
	}
	if hash != backup.Status.WorkloadConfigHash {
		return logicalbackup.InvalidReference(
			"the Zeebe workload of CamundaCluster %s/%s now runs config hash %s, but the backup "+
				"pinned %s at start; its configuration — for example the database — changed in "+
				"between, so the dump and a Zeebe backup taken now would not be one restore point",
			cluster.Namespace, cluster.Name, hash, backup.Status.WorkloadConfigHash,
		), nil
	}

	return nil, nil
}

// runningZeebe reads the config hash that the live Zeebe pod template
// carries, and the Camunda version of the workload. Mutable referents, for
// example the DatabaseConfig and the DatabaseServerConfig, enter that hash
// without a bump of the cluster generation. So the converged generation
// alone cannot prove that Zeebe still runs the database that a dump
// captures. The backup pins both at start and requires them unchanged
// before the DatabaseBackup, before the Zeebe request, and on each poll of
// the Zeebe backup.
func (r *LogicalBackupRDBMSReconciler) runningZeebe(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) (hash, version string, failure *conditions.PreCheckFailure, err error) {
	workload, failure, err := camundacluster.LiveZeebeWorkload(ctx, r.APIReader, cluster)
	if err != nil || failure != nil {
		return "", "", failure, err
	}

	if hash, failure = camundacluster.RunningConfigHash(workload); failure != nil {
		return "", "", failure, nil
	}
	version, failure = camundacluster.RunningVersion(workload)

	return hash, version, failure, nil
}
