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

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/components/databaserestore"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/restore"
)

// backup is what a restore reads off the LogicalBackupRDBMS it restores.
// Every phase after admission reads the backup through this one shape.
//
// It records no partition count. The restore application reads the exporter
// position from the restored database and aligns the partitions itself.
type backup struct {
	// Namespace and Name locate the backup resource. It lives in the
	// namespace of the restore.
	Namespace string
	Name      string
	// ID is the backup id that keys every artifact of the backup.
	ID int64
	// Version is the Camunda version that the cluster ran when the backup was
	// taken. It is empty for a backup that recorded none.
	Version string
	// Cluster is the CamundaCluster that the backup was taken from. The target
	// must carry the same name, because the restore application reads the
	// primary-storage backup under the prefix of the cluster it runs as.
	Cluster string
	// Bucket is the ObjectStorageConfig that the backup wrote its dump to.
	// The target must back up through the same one.
	Bucket string
	// BucketLocation is where that ObjectStorageConfig pointed when the
	// backup started.
	BucketLocation string
	// DatabaseBackup is the DatabaseBackup that holds the dump. The backup
	// controls it, it is Completed, and it is not in deletion.
	DatabaseBackup string
	// DatabaseBackupUID is the UID of that DatabaseBackup. It is empty in a
	// phase that no longer reads the dump.
	DatabaseBackupUID types.UID
	// ObjectKey is the key of the dump in the bucket.
	ObjectKey string
	// ZeebeSize is the effective restore size that the backup recorded for
	// the broker volumes, or nil when it recorded none.
	ZeebeSize *resource.Quantity
}

// resolution is everything a phase after admission reads again: the target
// cluster and its identity, the backup it restores, the facts of the live
// broker StatefulSet, and the storage contract of the target. A phase
// resolves it on every look, because a reference that breaks mid-run has to
// reach the Ready condition and the mid-run grace.
type resolution struct {
	cluster *v1.CamundaCluster
	backup  *backup
	target  *restore.Target
	storage *clusterstorage.Storage
}

// admit resolves the references of the restore and holds it in Pending until
// every one of them answers and no other operation holds the target. It pins
// what the restore reads, the backup id and the identity of the target, then
// claims the cluster and carries it to the state the restore needs:
// suspended, its brokers stopped, and running the Camunda version of the
// backup. It fails the restore, and leaves the cluster as it was, when the
// cluster refuses to move to that version or a DatabaseRestore of its name
// that it does not control exists. From then on the restore never returns
// here, and a reference that breaks runs through the mid-run grace of its
// phase instead.
func (r *Reconciler) admit(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
) (restore.Outcome, error) {
	foreign, err := r.foreignChild(ctx, lrr)
	if err != nil {
		return restore.Outcome{}, err
	}
	if foreign != nil {
		r.failForeign(lrr, foreign)

		return restore.Outcome{}, nil
	}

	cluster, failure, err := restore.ResolveCluster(
		ctx,
		r.APIReader,
		types.NamespacedName{Namespace: lrr.Namespace, Name: lrr.Spec.TargetClusterRef.Name},
		lrr.Status.TargetClusterUID,
	)
	if err != nil {
		return restore.Outcome{}, err
	}
	if failure != nil {
		return r.waiting(lrr, failure), nil
	}

	source, failure, err := r.readBackup(ctx, lrr)
	if err != nil {
		return restore.Outcome{}, err
	}
	if failure != nil {
		return r.waiting(lrr, failure), nil
	}

	// The identities are pinned before the restore writes anything, and this
	// look returns here so the record is durable before that write.
	//
	// Preparation holds for as many looks as the brokers and the version
	// rollout need, and admission re-enters from the top on every one of
	// them. A cluster or a backup that somebody deletes and creates again
	// under one name during that hold would otherwise read as the original,
	// because both guards compare against a pin that is not there yet.
	if lrr.Status.TargetClusterUID == "" || lrr.Status.BackupID == 0 {
		lrr.Status.TargetClusterUID = cluster.UID
		lrr.Status.BackupID = source.ID
		r.progressing(lrr, "the restore pinned the backup and the target it prepares")

		return restore.Outcome{Wait: restore.Shortly}, nil
	}

	// Every rule of this restore holds, so the cluster becomes this restore's
	// alone. The claim point is the same for all three restore kinds, and it
	// comes before every phase that touches storage, and before the restore
	// writes anything on the cluster spec. Two restores of one cluster
	// therefore never both pass validation.
	claimed, err := restore.Take(
		ctx, r.Client, r.APIReader, lrr, lrr.Spec.TargetClusterRef.Name,
	)
	if err != nil {
		return restore.Outcome{}, err
	}
	if claimed.Failure != nil {
		return r.waiting(lrr, claimed.Failure), nil
	}

	target, failure, err := restore.ResolveTarget(ctx, r.APIReader, cluster)
	if err != nil {
		return restore.Outcome{}, err
	}
	if failure != nil {
		return r.waiting(lrr, failure), nil
	}

	// The restore carries the cluster to the state it needs: suspended, its
	// brokers stopped, and running the Camunda version of the backup. It
	// holds here until the cluster is there, and it has destroyed nothing
	// yet, so the hold costs nothing.
	prepared, err := restore.Prepare(
		ctx, r.Client, &lrr.Status.RestoreProgress, restore.PrepareInput{
			Owner:   lrr,
			Cluster: cluster,
			Target:  target,
			Version: source.Version,
			Poll:    r.opts.PollInterval,
		},
	)
	if err != nil {
		return restore.Outcome{}, err
	}
	if prepared.Failure != nil && prepared.Failure.Reason == v1.ReasonIncompatibleTarget {
		r.fail(lrr, prepared.Failure.Reason, prepared.Failure.Message)

		return restore.Outcome{}, nil
	}
	if prepared.Failure != nil {
		return r.waiting(lrr, prepared.Failure), nil
	}
	if !prepared.Done {
		// The restore stays in Pending while it prepares its cluster. It has
		// erased nothing, and it recovers on its own once the cluster
		// converges.
		lrr.Status.Phase = v1.LogicalRestorePending

		return prepared, nil
	}

	storage, backend, failure, err := r.resolveStorage(ctx, cluster)
	if err != nil {
		return restore.Outcome{}, err
	}
	if failure != nil {
		return r.waiting(lrr, failure), nil
	}
	failure, err = r.checkBackend(ctx, cluster, backend, "")
	if err != nil {
		return restore.Outcome{}, err
	}
	if failure != nil {
		return r.waiting(lrr, failure), nil
	}
	// This look writes nothing. The write waits for a later look, whose check
	// reads the claim after this registration exists, so a cluster that takes
	// the claim before that check is what the check finds, and one that takes
	// it after lists this restore as a writer.
	err = restore.RegisterWriter(
		ctx,
		r.Client,
		r.APIReader,
		r.opts.ClaimNamespace,
		backend,
		storage.Contract(),
		lrr,
		lrr.Status.TargetClusterUID,
	)
	if err != nil {
		return restore.Outcome{}, err
	}
	lrr.Status.Backend = backend
	lrr.Status.Contract = storage.Contract()

	r.start(lrr, cluster, source)

	return restore.Outcome{Wait: restore.Shortly}, nil
}

// foreignChild reads the DatabaseRestore of the name of lrr from the live API
// and returns it when lrr does not control it, or nil.
func (r *Reconciler) foreignChild(ctx context.Context, lrr *v1.LogicalRestoreRDBMS) (*v1.DatabaseRestore, error) {
	var child v1.DatabaseRestore
	err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(lrr), &child)
	switch {
	case apierrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("reading the DatabaseRestore: %w", err)
	case metav1.IsControlledBy(&child, lrr):
		return nil, nil
	}

	return &child, nil
}

// start moves the restore into the validation phase. The caller pins what it
// reads first.
func (r *Reconciler) start(
	lrr *v1.LogicalRestoreRDBMS,
	cluster *v1.CamundaCluster,
	source *backup,
) {
	lrr.Status.Phase = v1.LogicalRestoreValidatingCompatibility
	r.progressing(lrr, "the restore compares the backup against the target")
	r.EventRecorder.Eventf(
		lrr,
		nil,
		corev1.EventTypeNormal,
		restore.EventReasonStarted,
		restore.EventActionRestore,
		"The restore of backup %d into CamundaCluster %s/%s started",
		source.ID,
		cluster.Namespace,
		cluster.Name,
	)
}

// resolve resolves everything a running phase needs and reports the first
// failure that the user must see. The pg_restore pod of the DatabaseRestore
// with UID child is the restore's own pod on the backend. An empty child
// takes no pod as its own.
func (r *Reconciler) resolve(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
	child types.UID,
) (*resolution, *conditions.PreCheckFailure, error) {
	cluster, failure, err := restore.ResolveCluster(
		ctx,
		r.APIReader,
		types.NamespacedName{Namespace: lrr.Namespace, Name: lrr.Spec.TargetClusterRef.Name},
		lrr.Status.TargetClusterUID,
	)
	if err != nil || failure != nil {
		return nil, failure, err
	}
	// Suspension is a standing condition of a restore, not a gate that
	// admission passes once. Every phase after admission erases something of
	// the target: the rows of its database, the data volumes of its brokers.
	// A cluster that is unsuspended mid-run starts its workloads again, and
	// the restore would erase under them. The failure holds the restore for
	// the mid-run grace and then ends it.
	if failure := notSuspended(cluster); failure != nil {
		return nil, failure, nil
	}

	source, failure, err := r.readBackup(ctx, lrr)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	target, failure, err := restore.ResolveTarget(ctx, r.APIReader, cluster)
	if err != nil || failure != nil {
		return nil, failure, err
	}
	// The version of the target is a standing condition too, for the same
	// reason its suspension is. The restore Jobs copy the broker image, so a
	// version that moves mid-run reaches the restore application itself.
	if failure := restore.MovedVersion(source.Version, target.Version); failure != nil {
		return nil, failure, nil
	}

	storage, backend, failure, err := r.resolveStorage(ctx, cluster)
	if err != nil || failure != nil {
		return nil, failure, err
	}
	// The backend is a standing condition too.
	if failure := restore.MovedBackend(cluster, backend, lrr.Status.Backend); failure != nil {
		return nil, failure, nil
	}
	failure, err = r.checkBackend(ctx, cluster, backend, child)
	if err != nil || failure != nil {
		return nil, failure, err
	}

	return &resolution{cluster: cluster, backup: source, target: target, storage: storage}, nil, nil
}

// checkBackend reports why the restore must not write backend. The
// pg_restore pod of the DatabaseRestore with UID child is the restore's own
// pod. An empty child takes no pod as its own.
func (r *Reconciler) checkBackend(
	ctx context.Context,
	cluster *v1.CamundaCluster,
	backend string,
	child types.UID,
) (*conditions.PreCheckFailure, error) {
	return restore.CheckBackend(ctx, r.Client, r.APIReader, restore.BackendCheck{
		ClaimNamespace: r.opts.ClaimNamespace,
		Cluster:        cluster,
		Backend:        backend,
		OwnPod: func(podLabels map[string]string) bool {
			return child != "" && databaserestore.PodOfRestore(podLabels, child)
		},
	})
}

// resolveStorage resolves the storage of the target and the claim key of its
// backend. A reference that does not resolve, and a contract that names no
// address, is an InvalidReference failure.
func (r *Reconciler) resolveStorage(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) (*clusterstorage.Storage, string, *conditions.PreCheckFailure, error) {
	storage, failure, err := clusterstorage.Resolve(ctx, r.APIReader, cluster)
	if err != nil {
		return nil, "", nil, err
	}
	if failure != nil {
		return nil, "", failure.PreCheck(v1.ReasonInvalidReference), nil
	}
	key, failure := storage.ClaimKey()
	if failure != nil {
		return nil, "", failure.PreCheck(v1.ReasonInvalidReference), nil
	}

	return storage, key, nil, nil
}

// readBackup reads the LogicalBackupRDBMS that the restore names, and reports
// a backup that is not completed, that is not the backup that the restore
// pinned, or whose DatabaseBackup no longer holds the dump, as a failure the
// user corrects. A backup that is deleted after the restore started is a
// failure too: the phases that still read the backup cannot run without it.
func (r *Reconciler) readBackup(
	ctx context.Context,
	lrr *v1.LogicalRestoreRDBMS,
) (*backup, *conditions.PreCheckFailure, error) {
	key := types.NamespacedName{Namespace: lrr.Namespace, Name: lrr.Spec.BackupRef.Name}

	var source v1.LogicalBackupRDBMS
	if err := r.APIReader.Get(ctx, key, &source); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, logicalbackup.InvalidReference("LogicalBackupRDBMS %s does not exist", key), nil
		}

		return nil, nil, fmt.Errorf("reading LogicalBackupRDBMS %s: %w", key, err)
	}

	if source.Status.Phase != v1.LogicalBackupCompleted {
		reported := string(source.Status.Phase)
		if reported == "" {
			reported = "no phase yet"
		}

		return nil, logicalbackup.InvalidReference(
			"LogicalBackupRDBMS %s reports %s. A restore reads a Completed backup only", key, reported,
		), nil
	}

	found := &backup{
		Namespace:      source.Namespace,
		Name:           source.Name,
		ID:             source.Status.BackupID,
		Version:        source.Status.Version,
		Cluster:        source.Spec.ClusterRef.Name,
		Bucket:         source.Status.BucketRef,
		BucketLocation: source.Status.BucketLocation,
		DatabaseBackup: source.Status.DatabaseBackup,
		ObjectKey:      source.Status.ObjectKey,
		ZeebeSize:      source.Status.StorageSizes.Zeebe,
	}
	if failure := pinnedBackup(lrr.Status.BackupID, found); failure != nil {
		return nil, failure, nil
	}

	// The restore reads the dump until its logical database is restored, and
	// never after.
	if !needsDump(lrr.Status.Phase) {
		return found, nil, nil
	}
	dump, lost, err := logicalbackup.HeldDump(ctx, r.APIReader, &source)
	if err != nil {
		return nil, nil, err
	}
	if lost != "" {
		return nil, logicalbackup.InvalidReference("%s", lost), nil
	}
	found.DatabaseBackupUID = dump.UID

	return found, nil, nil
}

// needsDump reports whether a restore in phase still reads the dump.
func needsDump(phase v1.LogicalRestorePhase) bool {
	switch phase {
	case "", v1.LogicalRestorePending, v1.LogicalRestoreValidatingCompatibility,
		v1.LogicalRestoreRestoringSecondaryStorage:
		return true
	default:
		return false
	}
}

// notSuspended reports the target that started running again. A restore
// rewrites the storage of its target, so it only touches a cluster whose
// workloads are scaled down.
//
// Only a phase after admission reports it. Admission suspends the cluster
// itself, so a cluster that is not suspended there is one that the restore
// is about to suspend.
func notSuspended(cluster *v1.CamundaCluster) *conditions.PreCheckFailure {
	if cluster.SuspendRequested() {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason: v1.ReasonClusterNotSuspended,
		Message: fmt.Sprintf(
			"CamundaCluster %s/%s is not suspended: somebody removed the suspension hold of the "+
				"restore and spec.suspend is false. A restore rewrites the storage of its target, so it "+
				"runs only while the target is suspended",
			cluster.Namespace, cluster.Name,
		),
	}
}

// pinnedBackup reports the backup that is not the backup the restore pinned.
// The pinned id is the identity of the backup, and the name alone is not: a
// backup that somebody deleted and created again under one name is another set
// of artifacts, and its dump lies under another key. A restore that has pinned
// nothing yet passes.
func pinnedBackup(pinned int64, source *backup) *conditions.PreCheckFailure {
	if pinned == 0 || source.ID == pinned {
		return nil
	}

	return logicalbackup.InvalidReference(
		"LogicalBackupRDBMS %s/%s holds backup %d and the restore started against %d, so it is "+
			"another backup",
		source.Namespace, source.Name, source.ID, pinned,
	)
}
