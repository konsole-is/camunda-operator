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

package cloudnativepgserver

import (
	"context"
	"errors"
	"fmt"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

// derivedCluster is what a live read of the CloudNativePG cluster of the name
// the server derives found.
type derivedCluster struct {
	// A numeric tag can have leading zeros. Changing its spelling triggers a rollout.
	imageTag string
	// cluster is nil unless this server controls it.
	cluster *cnpgv1.Cluster
	// taken says why that cluster is not this server's to write, and it is
	// empty when the name is free or the cluster is the server's own.
	taken string
	// absent says that no object of that name exists.
	absent    bool
	published bool
	// outage is what CloudNativePG reports about the write-ahead log uploads
	// of that cluster, or nil when it reports nothing wrong. A cluster that
	// belongs to somebody else carries none: its uploads are not this
	// server's archive.
	outage *components.ArchiveOutage
}

func cnpgNotInstalled() *conditions.PreCheckFailure {
	return &conditions.PreCheckFailure{
		Reason:  v1.ReasonCNPGNotInstalled,
		Message: "CloudNativePG is not installed on this cluster. Install it, then restart the operator",
	}
}

// reportPreCheckFailure marks Ready and, for ClusterTaken, ClusterReady. It returns transient errors for retry.
func reportPreCheckFailure(server *components.Server, err error) error {
	var failure *conditions.PreCheckFailure
	if !errors.As(err, &failure) {
		return err
	}

	if failure.Reason == v1.ReasonClusterTaken {
		stageFailure(server, v1.ConditionClusterReady, failure.Reason, failure.Message)
	}
	stageReadyFailure(server, failure)

	return nil
}

// preCheck stages the observed major and resolves the class settings, the
// initial release default when needed, and the archive bucket. A failed
// check returns or wraps a *conditions.PreCheckFailure with the Ready reason.
// An operator that started without the CloudNativePG CRDs reports
// CNPGNotInstalled, and a server that asks for an archive on a cluster
// without the plugin CRD reports BarmanPluginNotInstalled. Rejected class
// settings give ClassNotAccepted. A server that the class cannot serve
// reports the reason of components.Resolve. The caller must withdraw a
// *foreignEndpoint. Other errors need a retry.
//
// If a suspended server still requests suspension, a bucket precheck
// failure sets holdForSuspension. The bucket alone does not end Suspended.
// The caller still checks the CA of the published contract.
func (r *Reconciler) preCheck(
	ctx context.Context,
	server *components.Server,
	class serverclass.Class,
) (resolvedSpec, error) {
	var resolved resolvedSpec

	if !r.cnpgInstalled {
		return resolved, cnpgNotInstalled()
	}

	// Not AcceptClass: a server never reads the size offers of its class, so
	// an offer that the class refuses must not stop the server.
	settings, err := components.ResolveSettings(ctx, r.APIReader, class)
	var refused *conditions.PreCheckFailure
	if errors.As(err, &refused) {
		return resolved, &conditions.PreCheckFailure{
			Reason:  v1.ReasonClassNotAccepted,
			Message: fmt.Sprintf("DatabaseServerClass %q is not accepted: %s", server.Spec.Class, refused.Message),
		}
	}
	if err != nil {
		return resolved, err
	}

	if err := r.observeVersion(ctx, server); err != nil {
		return resolved, err
	}

	var releaseSpec *v1.ReleaseDatabaseServerSpec
	if server.Status.InitialVersion == "" && server.Spec.Version == "" {
		releaseSpec, err = r.releaseDefault(ctx, server.Spec)
		if err != nil {
			return resolved, err
		}
	}

	resolved.values, err = components.Resolve(server.DatabaseServer, settings, releaseSpec)
	if err != nil {
		return resolved, err
	}

	// Not a failure: the server keeps the contract and the archive that the
	// running recovery depends on, and it reports why. The recovery needs the
	// contract republished to finish, so holding the components instead holds
	// the recovery that the hold exists to protect.
	if hold := recoveryHoldsSpec(server, resolved.values); hold != nil {
		running := server.Recovery
		resolved.holdForRecovery = hold
		resolved.values.DatabaseServerConfig = running.Contract
		if running.Archive != nil {
			resolved.values.Archive = heldArchive(running.Archive)
		}
	}

	// The plugin check stands outside the suspension tolerance below. Nothing
	// reports that the plugin arrived, so a server held on it would sit with
	// no reason on its Ready condition until something else wrote the status.
	if resolved.values.Archive != nil && !r.barmanInstalled {
		return resolved, &conditions.PreCheckFailure{
			Reason: v1.ReasonBarmanPluginNotInstalled,
			Message: "The Barman Cloud plugin is not installed on this cluster. " +
				"Install it, then restart the operator",
		}
	}

	archive, err := r.resolveArchiveStorage(ctx, server.Namespace, resolved.values)
	var failure *conditions.PreCheckFailure
	switch {
	case err == nil:
		resolved.archive = archive
		resolved.archiveLocation = archive.ArchiveLocation(server)

	// A server whose instances are already down keeps reporting Suspended
	// when its bucket stops resolving. It runs nothing and takes no backups,
	// so the reference matters again only when it is unsuspended, and
	// flapping Ready in the meantime tells the reader nothing they can act
	// on. Both references are watched, so the reconcile comes back.
	//
	// The test is the suspension the server reached, never the suspension it
	// asked for. A running server whose spec has just turned to suspend still
	// has instances to take down, and holding it there would leave them
	// running under a Ready that says otherwise.
	case resolved.values.Suspend && errors.As(err, &failure) && instancesAreDown(server):
		resolved.holdForSuspension = true

	default:
		return resolved, err
	}

	// After the bucket resolved, because an ObjectStorageConfig edited in
	// place keeps its name and only the location it resolves to shows the
	// move. The archive component is held with it, so the ObjectStore that
	// the recovering cluster reads keeps describing the archive it asked for.
	// The archive history is held with it too: nothing applies the location
	// the spec resolves to now, so no record of the server belongs to it.
	if hold := recoveryHoldsLocation(server, resolved.archiveLocation); hold != nil {
		resolved.holdForRecovery = hold
		resolved.holdArchive = true
		// The ObjectStore of a bucket with workload identity names no
		// identity of its own, so the hold on that object holds nothing of
		// the identity. The record is what keeps the pods on the identity
		// that reads the archive the rollback asked for.
		resolved.archive.HeldIdentity = server.Recovery.Archive.Identity
	}

	// Here rather than beside the read of the cluster, which waits for the
	// recovery to settle status.provider.cluster. The ObjectStore is named after the
	// server, and no recovery moves that name, so the answer is the same on
	// either side of the recovery. The recovery is what needs it first: a
	// rollback reads the archive that this ObjectStore describes, so it is
	// refused while the object belongs to somebody else.
	archiveTaken, err := r.archiveTaken(ctx, server, resolved.values)
	if err != nil {
		return resolved, err
	}
	resolved.archiveTaken = archiveTaken

	// The cluster component blocks on this account, but a rollback builds its
	// cluster outside the component, so the recovery reads it here.
	serviceAccountTaken, err := r.serviceAccountTaken(ctx, server)
	if err != nil {
		return resolved, err
	}
	resolved.serviceAccountTaken = serviceAccountTaken

	return resolved, nil
}

func (r *Reconciler) releaseDefault(
	ctx context.Context,
	spec v1.DatabaseServerSpec,
) (*v1.ReleaseDatabaseServerSpec, error) {
	if spec.ReleaseRef != "" {
		var release v1.CamundaRelease
		if err := r.APIReader.Get(ctx, types.NamespacedName{Name: spec.ReleaseRef}, &release); err != nil {
			if apierrors.IsNotFound(err) {
				return nil, &conditions.PreCheckFailure{
					Reason:  v1.ReasonInvalidReference,
					Message: fmt.Sprintf("CamundaRelease %q not found", spec.ReleaseRef),
				}
			}
			return nil, fmt.Errorf("resolving release %q: %w", spec.ReleaseRef, err)
		}
		return release.Spec.DatabaseServer, nil
	}
	if name := spec.ManagementReleaseRef; name != "" {
		var release v1.CamundaManagementRelease
		if err := r.APIReader.Get(ctx, types.NamespacedName{Name: name}, &release); err != nil {
			if apierrors.IsNotFound(err) {
				return nil, &conditions.PreCheckFailure{
					Reason:  v1.ReasonInvalidReference,
					Message: fmt.Sprintf("CamundaManagementRelease %q not found", name),
				}
			}
			return nil, fmt.Errorf("resolving management release %q: %w", name, err)
		}
		if db := release.Spec.DatabaseServer; db != nil {
			return &v1.ReleaseDatabaseServerSpec{Version: db.Version}, nil
		}

		return nil, &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: fmt.Sprintf("CamundaManagementRelease %q gives no spec.databaseServer.version", name),
		}
	}

	return nil, nil
}

// resolveArchiveStorage resolves the archive bucket of the resolved values into
// the contract and, for a contract with static credentials, the keys of its
// Secret. The bucket is read from namespace, the namespace of the server. It
// returns nil when the spec names no bucket, which means the server has no
// archive.
//
// A reference that does not resolve is a pre-check failure, not an error: the
// contract, or the Secret it names, can appear later, and both are watched.
func (r *Reconciler) resolveArchiveStorage(
	ctx context.Context,
	namespace string,
	values components.Resolved,
) (*components.ArchiveStorage, error) {
	if values.Archive == nil {
		return nil, nil
	}

	bucketKey := types.NamespacedName{Namespace: namespace, Name: values.Archive.ObjectStorageRef}

	// The cached client: the type is watched, so the cache is current, and
	// every bucket event lands here again anyway.
	var config v1.ObjectStorageConfig
	if err := r.Get(ctx, bucketKey, &config); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidReference,
				Message: fmt.Sprintf("ObjectStorageConfig %s not found", bucketKey),
			}
		}

		return nil, fmt.Errorf("resolving archive storage %s: %w", bucketKey, err)
	}

	if err := components.ValidateArchiveStorage(&config); err != nil {
		return nil, &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: err.Error(),
		}
	}

	archive := &components.ArchiveStorage{Config: &config}

	credentialsSecret := config.CredentialsSecret()
	if credentialsSecret == nil {
		return archive, nil
	}

	// The Secret is read live: the watch on it is metadata-only.
	key := types.NamespacedName{Namespace: credentialsSecret.Namespace, Name: credentialsSecret.Name}
	bucketSecret, msg, err := secretref.Get(ctx, r.APIReader, key, credentialsSecret.Keys...)
	if err != nil {
		return nil, fmt.Errorf("reading credentials of archive storage %q: %w", config.Name, err)
	}
	if msg != "" {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: msg}
	}

	credentials, err := objectstore.CredentialsFrom(&config, bucketSecret.Data)
	if err != nil {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: err.Error()}
	}
	archive.Credentials = credentials

	return archive, nil
}

// readDerivedCluster reads the CloudNativePG cluster of the name the server
// derives. Withdrawing what names a taken cluster is a decision above one
// resource, made before anything renders, so this read stays even though ocf
// reads the cluster again before each apply.
//
// The caller reads it once the recovery has settled status.provider.cluster. A name
// read before that is the name of the cluster the server is leaving, and the
// answer then guards the wrong object for a whole pass.
//
// A cluster with no controller counts as taken, the way a contract of the
// same shape does: see components.ClusterTakenMessage.
//
// The read is live. A cached read that has not seen the cluster of the other
// owner yet lets this server apply over it, which is the write the guard
// exists to stop.
func (r *Reconciler) readDerivedCluster(
	ctx context.Context,
	server *components.Server,
) (derivedCluster, error) {
	name := components.ClusterName(server)
	key := types.NamespacedName{Namespace: server.Namespace, Name: name}

	var cluster cnpgv1.Cluster
	err := r.APIReader.Get(ctx, key, &cluster)
	if apierrors.IsNotFound(err) {
		if record := server.Recovery; record != nil && record.CompletedAt == nil && record.Cluster != "" {
			// Only the recovery can build a cluster while its source or replacement is missing.
			return derivedCluster{absent: true}, nil
		}
		// A foreign cluster can give up the name but leave its data
		// between the first read and this one.
		var published bool
		if server.Status.Version == "" {
			if err := r.checkNewServer(ctx, server, nil); err != nil {
				return derivedCluster{}, err
			}
		} else {
			if err := r.checkOtherClusters(ctx, server, ""); err != nil {
				return derivedCluster{}, err
			}
			contracts, err := r.controlledContracts(ctx, server)
			if err != nil {
				return derivedCluster{}, err
			}
			published = len(contracts) > 0
		}

		// Another cluster can take the name during the storage checks.
		err = r.APIReader.Get(ctx, key, &cluster)
		if apierrors.IsNotFound(err) {
			if record := server.Recovery; record != nil && record.PreviousCluster == name {
				return derivedCluster{}, uncertainVersion("The original Cluster %q is missing", name)
			}
			if !cutOver(server) && (name != server.Name || server.ClusterUID != "") {
				return derivedCluster{}, uncertainVersion("The recovered Cluster %q is missing", name)
			}
			return derivedCluster{absent: true, published: published}, nil
		}
	}
	if err != nil {
		return derivedCluster{}, fmt.Errorf("reading the CloudNativePG cluster %s: %w", key, err)
	}

	controller := metav1.GetControllerOf(&cluster)
	if ownedByServer(server, &cluster) {
		if err := checkDerivedCluster(server, &cluster); err != nil {
			return derivedCluster{}, err
		}

		return derivedCluster{
			cluster:  &cluster,
			imageTag: imageTag(cluster.Spec.ImageName),
			outage:   components.ArchiveOutageOf(&cluster, time.Now()),
		}, nil
	}

	return derivedCluster{taken: components.ClusterTakenMessage(name, controller)}, nil
}

func checkDerivedCluster(server *components.Server, cluster *cnpgv1.Cluster) error {
	record := server.Recovery
	if record != nil {
		if cluster.Name == record.PreviousCluster {
			return verifyRecoveryCluster(server, cluster, record.PreviousClusterUID, record.PreviousSystemIdentifier)
		}
		if cluster.Name == record.Cluster &&
			(record.ClusterUID != "" || record.PreviousCluster != "" || cutOver(server)) {
			return verifyRecoveryCluster(server, cluster, record.ClusterUID, server.SystemIdentifier)
		}
	}

	if server.ClusterUID != "" && cluster.Name == components.ClusterName(server) {
		return verifyRecoveryCluster(server, cluster, server.ClusterUID, server.SystemIdentifier)
	}
	return checkClusterVersion(server, cluster, recordedMajor(server, cluster))
}

// clusterGuardReason blocks an ordinary apply when the name is taken or
// the database behind a published endpoint disappears. An empty database
// would have a different system identifier and prevent recovery.
func clusterGuardReason(server *components.Server, derived derivedCluster) string {
	if derived.taken != "" || !derived.absent {
		return derived.taken
	}
	if cutOver(server) {
		return components.RecoveryHoldsClusterMessage(components.ClusterName(server))
	}
	record := server.Recovery
	if (record != nil && record.CompletedAt == nil) || derived.published {
		return fmt.Sprintf(
			"Cluster %q is missing. Check the original database and its storage before restoring service",
			components.ClusterName(server),
		)
	}

	return ""
}

// contractWithdrawalReason returns why the contract component withdraws the
// contract, or the empty string when the contract stays. A rollback that cut
// over keeps it until the rollback is answered.
func contractWithdrawalReason(server *components.Server, derived derivedCluster) string {
	// The answer goes on the contract. An owner can take the cluster after the
	// recovery read it, and a withdrawn contract then leaves the rollback with
	// nothing to answer on, so it is never abandoned.
	if cutOver(server) {
		return ""
	}

	return derived.taken
}
