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
	"cmp"
	"context"
	"fmt"
	"strings"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/cnpgcluster"
)

// The events of a recovery. A recovery replaces the server behind the
// contract, so every step of it is worth a line in kubectl describe.
// RecoveryCompleted reports the Completed result. RecoveryFailed reports the
// Failed and the Unavailable results: neither gives the requester the point
// it asked for.
const (
	eventReasonRecoveryStarted         = "RecoveryStarted"
	eventReasonRecoveryCompleted       = "RecoveryCompleted"
	eventReasonRecoveryFailed          = "RecoveryFailed"
	eventReasonRecoveryClusterNotOwned = "RecoveryClusterNotOwned"
	eventActionRecover                 = "Recover"
)

// day is how long the retention period of an archive counts one day.
const day = 24 * time.Hour

// recoveryRefusal is the answer to a recovery request that the server does not
// perform.
type recoveryRefusal struct {
	result  v1.RecoveryResult
	message string
}

// reconcileRecovery answers the recovery request that the published contract
// carries, and reports whether a recovery is still running. Each step is
// keyed on what exists, so a reconcile that re-enters in the middle continues
// where the last one stopped.
//
// The steps are: record the request, wait, for a bounded time, for the
// archive to hold the requested point, build the cluster that recovers to it,
// wait for CloudNativePG to declare it healthy, point the contract at it,
// publish the outcome, and remove what it replaced. The contract points at
// the new cluster before the old one goes, so a failure at any point up to
// that leaves the old server whole and the restore reads a refusal rather
// than an empty server.
//
// status.recovery is the record of the answer, and the contract is where the
// answer is published. Every step reads the record, so an answer whose status
// write was lost is given again rather than acted on twice, and an answer that
// a replaced contract no longer carries is published again.
//
// It runs before the reconcile holds a suspended server, because a suspended
// server has to answer the request it refuses. Everything it needs for that
// answer is the request itself.
func (r *Reconciler) reconcileRecovery(
	ctx context.Context,
	server *components.Server,
	resolved resolvedSpec,
) (bool, error) {
	// A delete can conflict after publication. A queued request or a
	// contract rename must not retire the only record of the cluster UIDs.
	if answered := server.Recovery; answered != nil && answered.CompletedAt != nil {
		if waiting, err := r.cleanUpAnsweredRecovery(ctx, server); waiting || err != nil {
			return waiting, err
		}
	}

	contract, err := r.recoveryContract(ctx, server, resolved.values.DatabaseServerConfig)
	if err != nil {
		return false, err
	}
	if contract == nil {
		if cutOver(server) {
			return r.completeRecovery(ctx, server, nil, recordedRequest(server.Recovery))
		}
		return false, nil
	}

	request, ok := pendingRequest(server, contract)
	if !ok {
		return false, nil
	}

	// The answer lives in two places, and either one alone is enough to know
	// that the request is done. The record is what the server keeps for
	// itself. The contract is where the answer is published, and it is written
	// first. A look that finds one and not the other completes the pair. A
	// look that reads the answer from neither builds the cluster of an
	// answered request a second time.
	published := publishedOutcome(contract)
	switch {
	case recoveryAnswered(server.Recovery, request):
		if request.AnsweredBy(published) && published.Result == server.Recovery.Result {
			return false, nil
		}
		return r.republishRecoveryOutcome(ctx, contract, server.Recovery)

	case request.AnsweredBy(published):
		if err := r.recordPublishedOutcome(ctx, server, contract, published); err != nil {
			return false, err
		}

		return r.cleanUpAnsweredRecovery(ctx, server)
	}

	// Once status selects the replacement, clients can see its endpoint
	// before the next reconcile. A spec edit must not undo the switch.
	if cutOver(server) {
		return r.completeRecovery(ctx, server, contract, request)
	}

	source, refusal := recoverySource(server, resolved, request)
	if refusal != nil {
		return false, r.answerRecovery(ctx, server, contract, request, refusal.result, refusal.message)
	}

	// The record goes in before anything is built, and it carries the name of
	// the cluster to build. A name derived again later moves with the archive
	// history, so a recovery that resumes after the history grew builds a
	// second cluster.
	if !recoveryMatches(server.Recovery, request) {
		server.Recovery = &components.Recovery{
			RequestID:   request.RequestID,
			Contract:    contract.Name,
			RequestedBy: request.RequestedBy,
			TargetTime:  request.TargetTime,
			Cluster:     components.RecoveryClusterName(server),
			StartedAt:   new(metav1.Now()),
			// recoverySource refuses a request when the resolved values have
			// no archive, so the block is here on every path that records one.
			Archive: recordedArchive(source, *resolved.values.Archive, resolved.archive),
		}
		r.EventRecorder.Eventf(
			server.DatabaseServer,
			nil,
			corev1.EventTypeNormal,
			eventReasonRecoveryStarted,
			eventActionRecover,
			"%s asked for a rollback to %s. The server recovers into %q from the archive of %q",
			request.RequestedBy,
			request.TargetTime,
			server.Recovery.Cluster,
			source.ServerName,
		)

		return true, nil
	}

	return r.advanceRecovery(ctx, server, contract, resolved, request, source)
}

// recordedArchive returns the archive record of a recovery that is about to
// start: what it reads, the archive settings of the server at that moment, and
// the identity of the bucket. Every edit of spec.pitr is held against those
// settings while the rollback is unanswered, so the archive keeps being
// rendered as it was.
func recordedArchive(
	source components.ArchiveRecord,
	spec components.Archive,
	archive *components.ArchiveStorage,
) *components.RecoveryArchiveRef {
	return &components.RecoveryArchiveRef{
		ServerName:          source.ServerName,
		ObjectStorageRef:    source.ObjectStorageRef,
		Location:            source.Location,
		RetentionPeriodDays: spec.RetentionPeriodDays,
		BaseBackupSchedule:  spec.BaseBackupSchedule,
		Identity:            archive.Identity(),
	}
}

// cutOver reports whether the server selected the replacement.
// The contract can still name the original cluster.
func cutOver(server *components.Server) bool {
	recovery := server.Recovery
	if recovery == nil || recovery.CompletedAt != nil || recovery.Cluster == "" {
		return false
	}

	return recovery.Cluster == server.Cluster
}

// recoveryContract reads the contract that the recovery is answered on: the
// one the record names while a recovery runs, and the one the spec names
// otherwise. It is nil when the server names none, has not published it yet,
// or the object of that name belongs to another server.
//
// The record wins while a recovery is unanswered. A spec that is repointed at
// another contract mid-recovery abandons the cluster that is building and
// leaves whoever asked with no answer. preCheck keeps the resolved values on
// this contract in that case, and Ready reports why. The record always names
// a contract this server published, so the ownership test never hides one.
//
// A cached answer can point back to a terminating cluster after status loss.
func (r *Reconciler) recoveryContract(
	ctx context.Context,
	server *components.Server,
	name string,
) (*v1.DatabaseServerConfig, error) {
	if running := server.Recovery; running != nil && running.CompletedAt == nil {
		name = running.Contract
	}
	if name == "" {
		return nil, nil
	}

	key := types.NamespacedName{Namespace: server.Namespace, Name: name}

	var contract v1.DatabaseServerConfig
	if err := r.APIReader.Get(ctx, key, &contract); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("reading DatabaseServerConfig %s: %w", key, err)
	}

	// Two servers can name one contract. The request on it was written against
	// the archive and the endpoint of the server that owns it, so the other
	// one must not read it: it recovers its own archive and publishes the
	// answer on somebody else's contract.
	if !ownedByServer(server, &contract) {
		return nil, nil
	}

	return &contract, nil
}

// pendingRequest returns the request that the server works on, and whether
// there is one.
//
// A recorded recovery without an answer is the one the server runs, whatever
// the contract says now. Its cluster is already building, and a request that
// arrived after it asks for another point: answering that one from this
// cluster answers a question nobody asked. The later request starts once
// the recorded one is answered, and it starts under a name of its own.
func pendingRequest(
	server *components.Server,
	contract *v1.DatabaseServerConfig,
) (v1.RecoveryRequest, bool) {
	if running := server.Recovery; running != nil && running.CompletedAt == nil {
		return recordedRequest(running), true
	}

	// A new request is taken only from a contract that declares the operator
	// answers it. The declaration is what the consumer reads before it asks,
	// so a request on a contract that declares external was written against a
	// server that never offered to roll itself back.
	if contract.Spec.Recovery == nil || !contract.OperatorRecovers() {
		return v1.RecoveryRequest{}, false
	}

	return *contract.Spec.Recovery, true
}

// recordPublishedOutcome writes the published answer into the record. The name
// of the cluster the recovery built is kept when the record already names one:
// it is the only place that holds it, and the cleanup reads it.
//
// A completed answer also ends the archive of the cluster the recovery
// replaced. completeRecovery closes that record and publishes the outcome in
// one pass, and the outcome is written first, so a status write that is lost
// there leaves the answer published and the record open. This is the only
// reconcile left that reads the answer, and nothing else ever ends that
// interval: the archive of that cluster stopped when the contract moved off
// it, which is the moment the outcome carries.
func (r *Reconciler) recordPublishedOutcome(
	ctx context.Context,
	server *components.Server,
	contract *v1.DatabaseServerConfig,
	published *v1.RecoveryOutcome,
) error {
	request := v1.RecoveryRequest{
		RequestID:   published.RequestID,
		RequestedBy: published.RequestedBy,
		TargetTime:  published.TargetTime,
	}

	var carry *components.Recovery
	if recoveryMatches(server.Recovery, request) {
		carry = server.Recovery
	}

	answered := answeredRecovery(
		carry,
		request,
		contract.Name,
		published.Result,
		published.Message,
		published.CompletedAt,
	)

	if published.Result == v1.RecoveryResultCompleted {
		if carry != nil && carry.ClusterUID != "" &&
			(carry.Cluster != server.Cluster || contract.Spec.Host != components.ReadWriteHost(server)) {
			return uncertainVersion("DatabaseServerConfig %q conflicts with the recorded cutover", contract.Name)
		}
		current, err := r.recoveredClusterOf(ctx, server, contract)
		if err != nil {
			return err
		}
		if current != nil {
			if err := checkClusterVersion(
				server,
				current,
				cmp.Or(server.Status.Version, server.Status.InitialVersion),
			); err != nil {
				return err
			}
			server.Cluster = current.Name
			server.ClusterUID = current.UID
			server.SystemIdentifier = current.Status.SystemID
			answered.Cluster = current.Name
		}

		closeArchiveRecord(server, answered.PreviousCluster, published.CompletedAt)
	}

	// A Failed answer past the cutover is a rollback that abandonRecovery
	// published: the server runs from the cluster it came from again. A look
	// whose record of that move was lost still names the abandoned cluster,
	// and the sweep would remove the one that holds the data.
	if published.Result == v1.RecoveryResultFailed && carry != nil && carry.Cluster != "" &&
		carry.Cluster == server.Cluster && carry.PreviousCluster != "" {
		server.Cluster = carry.PreviousCluster
		server.ClusterUID = carry.PreviousClusterUID
		server.SystemIdentifier = carry.PreviousSystemIdentifier
		answered.Cluster = ""
	}

	server.Recovery = answered

	return nil
}

// recoveredClusterOf returns the cluster of this server that the endpoint of
// the contract names, or nil when the endpoint names none of
// them.
//
// The contract is the record of which cluster the server runs from, and a
// recovery that finished and lost its status write left status.provider.cluster naming
// a cluster that is gone. Reading the endpoint back is what puts that right.
//
// A name parsed out of an endpoint is not proof on its own. Two servers can
// name one contract, and the one that loses the race reads the endpoint of the
// other. Adopting that name makes this server delete its own live cluster as
// the superseded one, so the name counts only when this server owns a cluster
// of it.
func (r *Reconciler) recoveredClusterOf(
	ctx context.Context,
	server *components.Server,
	contract *v1.DatabaseServerConfig,
) (*cnpgv1.Cluster, error) {
	name := components.ClusterFromReadWriteHost(server, contract.Spec.Host)
	if name == "" || name == components.ClusterName(server) {
		return nil, nil
	}

	key := types.NamespacedName{Namespace: server.Namespace, Name: name}

	var candidate cnpgv1.Cluster
	if err := r.APIReader.Get(ctx, key, &candidate); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}

		return nil, fmt.Errorf(
			"reading the cluster %s that DatabaseServerConfig %s names: %w",
			key, client.ObjectKeyFromObject(contract), err,
		)
	}
	if !ownedByServer(server, &candidate) {
		r.recordForeignRecoveryCluster(server, contract, name)

		return nil, nil
	}

	if !candidate.DeletionTimestamp.IsZero() {
		return nil, uncertainVersion("DatabaseServerConfig %q names a terminating cluster", contract.Name)
	}
	if err := checkProbedIdentity(contract, &candidate); err != nil {
		return nil, err
	}

	return &candidate, nil
}

func (r *Reconciler) recordForeignRecoveryCluster(
	server *components.Server,
	contract *v1.DatabaseServerConfig,
	name string,
) {
	r.EventRecorder.Eventf(
		server.DatabaseServer,
		nil,
		corev1.EventTypeWarning,
		eventReasonRecoveryClusterNotOwned,
		eventActionRecover,
		"DatabaseServerConfig %s names Cluster %q, which this server does not own. The server will not switch from %q",
		client.ObjectKeyFromObject(contract), name, components.ClusterName(server),
	)
}

// republishRecoveryOutcome restores the recorded answer on a recreated
// contract. A true result requires another check of the contract before cleanup.
func (r *Reconciler) republishRecoveryOutcome(
	ctx context.Context,
	contract *v1.DatabaseServerConfig,
	answered *components.Recovery,
) (bool, error) {
	outcome := publishedOutcome(contract)
	if recordedRequest(answered).AnsweredBy(outcome) {
		if outcome.Result == answered.Result && outcome.CompletedAt.Equal(answered.CompletedAt) {
			return false, nil
		}
	} else if request := contract.Spec.Recovery; request == nil || !recoveryMatches(answered, *request) {
		return false, nil
	}

	return true, r.publishRecoveryOutcome(ctx, contract, v1.RecoveryOutcome{
		RequestID:   answered.RequestID,
		RequestedBy: answered.RequestedBy,
		TargetTime:  answered.TargetTime,
		CompletedAt: *answered.CompletedAt,
		Result:      answered.Result,
		Message:     answered.Message,
	})
}

// recordedRequest returns the request that the record holds.
func recordedRequest(recorded *components.Recovery) v1.RecoveryRequest {
	return v1.RecoveryRequest{
		RequestID:   recorded.RequestID,
		RequestedBy: recorded.RequestedBy,
		TargetTime:  recorded.TargetTime,
	}
}

// publishedOutcome returns the answer that the contract carries, or nil when it
// carries none.
func publishedOutcome(contract *v1.DatabaseServerConfig) *v1.RecoveryOutcome {
	if contract.Spec.PITR == nil {
		return nil
	}

	return contract.Spec.PITR.LastRecovery
}

// cleanUpAnsweredRecovery removes what the answered recovery left behind: the
// cluster it built and did not become, and the cluster and the base backup
// schedule it replaced.
//
// Retry a failed delete while the record still holds the cluster UIDs.
// A true result waits for the contract to be republished or probed.
func (r *Reconciler) cleanUpAnsweredRecovery(
	ctx context.Context,
	server *components.Server,
) (bool, error) {
	if server.Recovery.Result == v1.RecoveryResultCompleted {
		if name := server.Recovery.Cluster; name != "" && name != components.ClusterName(server) {
			return false, uncertainVersion("The completed recovery names a different Cluster %q", name)
		}
	} else if err := r.removeAbandonedRecoveryCluster(ctx, server); err != nil {
		return false, err
	}

	return r.removeSupersededCluster(ctx, server)
}

// removeAbandonedRecoveryCluster removes the cluster that an answered recovery
// built and did not become. A recovery that the server refused leaves one, and
// a recovery that finished leaves the cluster it replaced, which
// removeSupersededCluster takes instead.
func (r *Reconciler) removeAbandonedRecoveryCluster(
	ctx context.Context,
	server *components.Server,
) error {
	answered := server.Recovery
	if answered.Cluster == "" || answered.Cluster == components.ClusterName(server) {
		return nil
	}

	key := types.NamespacedName{Namespace: server.Namespace, Name: answered.Cluster}

	// Live: a cached read can name a cluster that is already gone, and the
	// name is one that another recovery of this server takes again.
	var abandoned cnpgv1.Cluster
	if err := r.APIReader.Get(ctx, key, &abandoned); err != nil {
		return client.IgnoreNotFound(err)
	}
	if !ownedByServer(server, &abandoned) {
		return nil
	}

	if err := r.deleteOwned(ctx, &abandoned); err != nil {
		return fmt.Errorf("deleting the abandoned recovery cluster %s: %w", key, err)
	}

	return nil
}

// recoveryAnswered reports whether the server already published the answer to
// request.
func recoveryAnswered(recorded *components.Recovery, request v1.RecoveryRequest) bool {
	return recoveryMatches(recorded, request) && recorded.CompletedAt != nil
}

// recoverySource returns the archive that a recovery to the requested point
// starts from, or why the server refuses the request. The archive it returns
// names the directory, the location it lives in, and the bucket contract of
// that location.
//
// It is answered again on every look, so a server that is suspended while a
// recovery runs refuses the request it was working on. That is the honest
// answer: hibernation takes the instances away, and a recovery needs one. A
// server whose ObjectStore another owner takes mid-recovery refuses the same
// way, because the recovered cluster reads the archive that object describes.
func recoverySource(
	server *components.Server,
	resolved resolvedSpec,
	request v1.RecoveryRequest,
) (components.ArchiveRecord, *recoveryRefusal) {
	values := resolved.values

	// The archive of a recovery that is already running is the one it
	// recorded, whatever the history says now. The rules below still answer:
	// a server that is suspended in the middle refuses the request it was
	// working on.
	recorded := server.Recovery
	pinned := recoveryMatches(recorded, request) && recorded.Archive != nil

	switch {
	case values.Suspend:
		return components.ArchiveRecord{}, &recoveryRefusal{
			result: v1.RecoveryResultFailed,
			message: "The server is suspended, so it cannot roll back to a point in time. " +
				"Unsuspend it, then create a new restore",
		}

	case values.Archive == nil:
		return components.ArchiveRecord{}, &recoveryRefusal{
			result:  v1.RecoveryResultUnavailable,
			message: "The server writes no archive, so it holds no point to roll back to",
		}

	// The recovered cluster reads the archive through the one ObjectStore of
	// the server, and that object belongs to somebody else. Recovering from it
	// puts the database of another server under this name.
	case resolved.archiveTaken != "":
		return components.ArchiveRecord{}, &recoveryRefusal{
			result: v1.RecoveryResultUnavailable,
			message: "A Barman Cloud ObjectStore that another owner controls holds the name of " +
				"the archive of this server, so the server reads no archive of its own. " +
				"ArchiveReady names the holder",
		}

	// The recovered cluster runs under this account, and so under the
	// identity of whoever controls it.
	case resolved.serviceAccountTaken != "":
		return components.ArchiveRecord{}, &recoveryRefusal{
			result: v1.RecoveryResultFailed,
			message: resolved.serviceAccountTaken + ". The instance pods of this server run " +
				"under it, so the server does not roll back. Remove that ServiceAccount, then " +
				"create a new restore",
		}
	}

	target, err := time.Parse(time.RFC3339Nano, request.TargetTime)
	if err != nil {
		return components.ArchiveRecord{}, &recoveryRefusal{
			result:  v1.RecoveryResultFailed,
			message: fmt.Sprintf("targetTime %q is not a timestamp with a zone", request.TargetTime),
		}
	}

	// The retention of a recovery that is already running is the one it
	// recorded, for the same reason the archive is.
	retention := values.Archive.RetentionPeriodDays
	if pinned {
		retention = recorded.Archive.RetentionPeriodDays
	}

	var reachableFrom *metav1.Time
	if server.Archive != nil {
		reachableFrom = server.Archive.ReachableFrom
	}

	if refusal := outOfReach(time.Now(), target, retention, reachableFrom); refusal != nil {
		return components.ArchiveRecord{}, refusal
	}

	if pinned {
		return components.ArchiveRecord{
			ServerName:       recorded.Archive.ServerName,
			ObjectStorageRef: recorded.Archive.ObjectStorageRef,
			Location:         recorded.Archive.Location,
		}, nil
	}

	var history []components.ArchiveRecord
	if server.Archive != nil {
		history = server.Archive.History
	}

	source, err := components.SelectArchive(
		history, target, resolved.archiveLocation, values.Archive.ObjectStorageRef,
	)
	if err != nil {
		return components.ArchiveRecord{}, &recoveryRefusal{
			result:  v1.RecoveryResultUnavailable,
			message: err.Error(),
		}
	}

	return source, nil
}

// outOfReach reports why the archive holds no write-ahead log of the requested
// point, or nil when it can reach it. An interval of the history says which
// archive wrote a point. It does not say that the objects of that point are
// still there: the record that is open has no end, and the bucket drops
// everything older than the retention period.
//
// reachableFrom is status.provider.archive.reachableFrom, the floor that the
// prunes of a shorter retention period left. It is nil while no floor is
// recorded, and the retention period alone bounds the reach then.
func outOfReach(
	now, target time.Time,
	retentionDays int32,
	reachableFrom *metav1.Time,
) *recoveryRefusal {
	// The clock is the reason these rules are not schema rules on the request.
	if target.After(now) {
		return &recoveryRefusal{
			result: v1.RecoveryResultUnavailable,
			message: fmt.Sprintf(
				"targetTime %s lies in the future. The server holds no state of a point that "+
					"did not happen yet", target.UTC().Format(time.RFC3339),
			),
		}
	}

	if oldest := now.Add(-time.Duration(retentionDays) * day); target.Before(oldest) {
		return &recoveryRefusal{
			result: v1.RecoveryResultUnavailable,
			message: fmt.Sprintf(
				"targetTime %s is older than the retention period of the archive, which is %d "+
					"days. The bucket keeps nothing of that point any more",
				target.UTC().Format(time.RFC3339), retentionDays,
			),
		}
	}

	if reachableFrom != nil && target.Before(reachableFrom.Time) {
		return &recoveryRefusal{
			result: v1.RecoveryResultUnavailable,
			message: fmt.Sprintf(
				"targetTime %s is inside the retention period of %d days, but a shorter one "+
					"pruned the archive to %s before that. The archive reaches further back only "+
					"as it writes past that point",
				target.UTC().Format(time.RFC3339), retentionDays,
				reachableFrom.UTC().Format(time.RFC3339),
			),
		}
	}

	return nil
}

// advanceRecovery carries the recorded recovery one step further and reports
// whether it is still running.
func (r *Reconciler) advanceRecovery(
	ctx context.Context,
	server *components.Server,
	contract *v1.DatabaseServerConfig,
	resolved resolvedSpec,
	request v1.RecoveryRequest,
	source components.ArchiveRecord,
) (bool, error) {
	key := types.NamespacedName{Namespace: server.Namespace, Name: server.Recovery.Cluster}

	// Live: a cached read can miss a cluster the operator created moments ago,
	// and a second create under one name is a second recovery of one request.
	//
	// A cluster that is going counts as gone. The name comes back once the
	// number of archives comes back, so a request that follows a refused one
	// is recorded under the name the refusal is still deleting. Grading that
	// cluster answers the new request from the state of the dead one, and it
	// answers it at once.
	var recovered cnpgv1.Cluster
	if err := r.APIReader.Get(ctx, key, &recovered); err != nil {
		if !apierrors.IsNotFound(err) {
			return false, fmt.Errorf("reading the recovery cluster %s: %w", key, err)
		}

		// PostgreSQL fails a recovery whose target the archive lacks, so the
		// server first waits, for a bounded time, for the archive to hold it.
		if r.awaitArchivedTarget(ctx, server, source) {
			return true, nil
		}

		return true, r.createRecoveryCluster(ctx, server, resolved, source, request.TargetTime)
	}
	if !recovered.DeletionTimestamp.IsZero() {
		return true, nil
	}

	// The name is derived, so it can already be taken. A cluster that this
	// server does not own holds data of somebody else, and recovering into it
	// would destroy that data.
	if !ownedByServer(server, &recovered) {
		if err := r.answerRecovery(
			ctx, server, contract, request, v1.RecoveryResultFailed,
			fmt.Sprintf(
				"A CloudNativePG cluster %s already exists and this DatabaseServer does not own "+
					"it. Remove that cluster, or rename the server, then ask again", key,
			),
		); err != nil {
			return false, err
		}

		// A retry needs the name until the refusal reaches the contract.
		// Cleanup must never take this foreign cluster for our own.
		server.Recovery.Cluster = ""

		return false, nil
	}

	if phase, failing := cnpgcluster.Failing(&recovered); failing {
		// The answer goes out before the cluster it abandons. The cluster is
		// removed on the look that reads the answer back, so a lost status
		// write cannot leave a request that reads unanswered with no cluster.
		return false, r.answerRecovery(
			ctx, server, contract, request, v1.RecoveryResultFailed,
			fmt.Sprintf(
				"CloudNativePG could not recover %s to %s. It reports %q",
				key, request.TargetTime, phase,
			),
		)
	}

	if !cnpgcluster.Converged(&recovered) {
		return true, nil
	}

	if err := checkClusterVersion(server, &recovered, resolved.values.Version); err != nil {
		return true, err
	}

	if !hasRecoveryIdentity(&recovered) {
		return true, nil
	}

	replacement := server.DeepCopy()
	replacement.Cluster = recovered.Name
	replacement.ClusterUID = recovered.UID
	replacement.SystemIdentifier = recovered.Status.SystemID
	replacement.Recovery.ClusterUID = recovered.UID
	ca, err := r.recoveryCA(ctx, replacement, &recovered)
	if err != nil || ca == nil {
		return true, err
	}

	previous, err := r.clusterOrNil(ctx, server.Namespace, server.Cluster)
	if err != nil {
		return true, err
	}
	previousUID := server.ClusterUID
	if previous != nil && ownedByServer(server, previous) {
		if err := checkDerivedCluster(server, previous); err != nil {
			return true, err
		}
		previousUID = previous.UID
	}
	server.Recovery.PreviousClusterUID = previousUID
	server.Recovery.ClusterUID = recovered.UID
	server.Recovery.PreviousCluster = server.Cluster
	server.Recovery.PreviousSystemIdentifier = server.SystemIdentifier
	server.Cluster = recovered.Name
	server.ClusterUID = recovered.UID
	server.SystemIdentifier = recovered.Status.SystemID

	return true, nil
}

// completeRecovery waits for the contract to reach the selected replacement
// before publishing the outcome and removing the original.
func (r *Reconciler) completeRecovery(
	ctx context.Context,
	server *components.Server,
	contract *v1.DatabaseServerConfig,
	request v1.RecoveryRequest,
) (bool, error) {
	key := types.NamespacedName{Namespace: server.Namespace, Name: server.Recovery.Cluster}

	var recovered cnpgv1.Cluster
	if err := r.APIReader.Get(ctx, key, &recovered); err != nil {
		if !apierrors.IsNotFound(err) {
			return false, fmt.Errorf("reading the recovery cluster %s: %w", key, err)
		}

		// Somebody removed it. The server has no cluster to run from under
		// this name, and nothing here can build one: a recovery reads an
		// archive, and the point it read is gone.
		return false, r.abandonRecovery(
			ctx, server, contract, request, fmt.Sprintf("CloudNativePG cluster %s was removed", key),
		)
	}

	// A cluster that carries a finalizer keeps reporting the phase it last
	// reached while it goes, and that phase can be healthy. Completing on it
	// publishes a cluster that is on its way out and deletes the one the
	// server came from, which leaves the server with no cluster at all.
	if !recovered.DeletionTimestamp.IsZero() {
		return false, r.abandonRecovery(
			ctx, server, contract, request, fmt.Sprintf("CloudNativePG cluster %s is being removed", key),
		)
	}

	// The ownership was tested when the cluster was built, and the name is
	// derived, so it is tested again on what is there now. A cluster that
	// somebody removed and created again under this name holds a database of
	// theirs. Completing on it moves the contract onto that database and
	// deletes the cluster that holds the data of this server.
	if !ownedByServer(server, &recovered) {
		return false, r.abandonRecovery(
			ctx, server, contract, request,
			fmt.Sprintf("A CloudNativePG cluster %s exists and this DatabaseServer does not own it", key),
		)
	}

	// A cluster that turns unrecoverable once the contract points at it takes
	// the server with it.
	if phase, failing := cnpgcluster.Failing(&recovered); failing {
		return false, r.abandonRecovery(
			ctx, server, contract, request,
			fmt.Sprintf("CloudNativePG reports %q for %s", phase, key),
		)
	}

	current := cmp.Or(server.Status.Version, server.Status.InitialVersion)
	if recovered.UID != server.Recovery.ClusterUID {
		return true, uncertainVersion("The UID of recovery Cluster %q changed after cutover", recovered.Name)
	}
	if err := checkClusterVersion(server, &recovered, current); err != nil {
		return true, err
	}

	if !hasRecoveryIdentity(&recovered) {
		return true, nil
	}
	if waiting, err := r.awaitRecoveryEndpoint(ctx, server, contract, &recovered); waiting || err != nil {
		return waiting, err
	}

	if err := r.answerRecovery(
		ctx, server, contract, request, v1.RecoveryResultCompleted, "",
	); err != nil {
		return false, err
	}

	// The archive of the cluster that goes ends where the contract left it.
	// Closing it at the moment the pointer moved strands every point after
	// that if the move never becomes visible, and the archive of the
	// recovered cluster reaches no point before its first base backup, so the
	// window between the two lies in no interval.
	//
	// That one record only. The cluster this recovery built takes its first
	// base backup whenever CloudNativePG gets to it, so its own record can
	// already be open here, and closing it leaves the server with an archive
	// that no restore can reach.
	closeArchiveRecord(server, server.Recovery.PreviousCluster, *server.Recovery.CompletedAt)

	return r.removeSupersededCluster(ctx, server)
}

// awaitRecoveryEndpoint can publish the verified CA. Complete recovery
// or delete its source only when it returns false, nil.
func (r *Reconciler) awaitRecoveryEndpoint(
	ctx context.Context,
	server *components.Server,
	contract *v1.DatabaseServerConfig,
	cluster *cnpgv1.Cluster,
) (bool, error) {
	// A failed CA check can leave the last identity in status, so both Ready
	// and the probe must describe the current endpoint.
	if contract == nil || !contract.DeletionTimestamp.IsZero() || contract.Spec.CASecretRef == nil ||
		!matchesEndpoint(server, contract.Spec) || !contract.ProbedForCurrentSpec() ||
		contract.Status.ObservedGeneration != contract.Generation ||
		contract.Status.SystemIdentifier == "" || contract.Status.ServerVersion == "" {
		return true, nil
	}
	ready := meta.FindStatusCondition(contract.Status.Conditions, v1.ConditionReady)
	if ready == nil || ready.Status != metav1.ConditionTrue || ready.ObservedGeneration != contract.Generation {
		return true, nil
	}
	if err := checkProbedIdentity(contract, cluster); err != nil {
		return false, err
	}
	if !cnpgcluster.Converged(cluster) {
		return true, nil
	}

	public, err := r.recoveryCA(ctx, server, cluster)
	if err != nil || public == nil || *contract.Spec.CASecretRef != *public {
		return true, err
	}
	live, err := r.recoveryContract(ctx, server, contract.Name)
	if err != nil || live == nil || live.UID != contract.UID || live.ResourceVersion != contract.ResourceVersion ||
		!live.DeletionTimestamp.IsZero() || !matchesEndpoint(server, live.Spec) ||
		live.Spec.CASecretRef == nil || *live.Spec.CASecretRef != *public {
		return true, err
	}

	ref := live.Spec.AdminCredentialsSecretRef
	key := types.NamespacedName{Namespace: server.Namespace, Name: ref.Name}
	secret, missing, err := secretref.Get(ctx, r.APIReader, key, ref.UsernameKey, ref.PasswordKey)
	if err != nil {
		return false, fmt.Errorf("checking the recovery probe Secret %s: %w", key, err)
	}

	return missing != "" || !secret.DeletionTimestamp.IsZero() ||
		secret.ResourceVersion != live.Status.ProbedSecretVersion, nil
}

func checkProbedIdentity(contract *v1.DatabaseServerConfig, cluster *cnpgv1.Cluster) error {
	if !contract.ProbedForCurrentSpec() {
		return nil
	}

	major := strings.TrimLeft(imageTag(cluster.Spec.ImageName), "0")
	if contract.Status.SystemIdentifier != cluster.Status.SystemID ||
		strings.TrimLeft(contract.Status.ServerVersion, "0") != major {
		return uncertainVersion(
			"DatabaseServerConfig %q reports a different PostgreSQL major or system identifier", contract.Name,
		)
	}

	return nil
}

// abandonRecovery refuses a request when its selected cluster can no longer serve the server.
//
// The contract goes back to the cluster it came from. That cluster still holds
// the data, and nothing has removed it: the removal runs after the answer, and
// the answer is this refusal.
//
// A record that names no cluster to go back to is refused instead. Leaving
// status.provider.cluster on the cluster it abandons points the sweep of the next look
// at every other cluster of this server, and the one holding the data is among
// them. The record is written with the cutover in one status write, so no
// reconcile reaches this without it.
func (r *Reconciler) abandonRecovery(
	ctx context.Context,
	server *components.Server,
	contract *v1.DatabaseServerConfig,
	request v1.RecoveryRequest,
	cause string,
) error {
	previous := server.Recovery.PreviousCluster
	if previous == "" {
		return fmt.Errorf(
			"%s, and DatabaseServer %s records no cluster to go back to. Its recovery names the "+
				"cluster %q and no previous cluster",
			cause, client.ObjectKeyFromObject(server), server.Recovery.Cluster,
		)
	}

	if contract == nil {
		return errMissingRecoveryContract
	}

	source, err := r.clusterOrNil(ctx, server.Namespace, previous)
	if err != nil {
		return err
	}
	if source == nil {
		return uncertainVersion("The original Cluster %q is missing", previous)
	}
	if ownedByServer(server, source) {
		if err := checkDerivedCluster(server, source); err != nil {
			return err
		}
	}

	before := server.DeepCopy()
	if err := r.answerRecovery(
		ctx, server, contract, request, v1.RecoveryResultFailed,
		fmt.Sprintf(
			"%s. The server had already moved to it, and it runs from %q again", cause, previous,
		),
	); err != nil {
		return err
	}

	server.Cluster = previous
	server.ClusterUID = before.Recovery.PreviousClusterUID
	server.SystemIdentifier = before.Recovery.PreviousSystemIdentifier
	server.Recovery.Cluster = ""

	// The move back is recorded at once, not left to the status write at the
	// end of the pass, which a conflict loses. A look that finds it lost still
	// repairs it from the Failed answer: see recordPublishedOutcome.
	return r.recordStatus(ctx, before, server)
}

// createRecoveryCluster creates the cluster that recovers the server to the
// requested point. It carries the owner reference of the server, so the
// recovery of a server that is deleted goes with it.
//
// A name that another object already holds is not an error of this look. The
// next look reads that object, and the ownership test in advanceRecovery
// decides what it is.
//
// It creates nothing, and returns no error, until the server controls its
// ServiceAccount and the account carries the annotations the cluster needs.
func (r *Reconciler) createRecoveryCluster(
	ctx context.Context,
	server *components.Server,
	resolved resolvedSpec,
	source components.ArchiveRecord,
	target string,
) error {
	// The pods take the identity that the account carries when they start,
	// and the cluster component applies the account after this step. The
	// watch on the account brings the create back once it is there.
	var account corev1.ServiceAccount
	key := types.NamespacedName{Namespace: server.Namespace, Name: components.ServiceAccountName(server.DatabaseServer)}
	if err := r.APIReader.Get(ctx, key, &account); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}

		return fmt.Errorf("reading the ServiceAccount %s: %w", key, err)
	}
	if !metav1.IsControlledBy(&account, server) ||
		!components.ServiceAccountCarries(&account, server, resolved.values, resolved.archive) {
		return nil
	}

	recovered, err := components.RecoveryCluster(
		server, resolved.values, resolved.requested, resolved.archive, resolved.archiveTaken,
		source, target,
	)
	if err != nil {
		return err
	}

	if err := ctrl.SetControllerReference(server.DatabaseServer, recovered, r.Scheme); err != nil {
		return fmt.Errorf("setting the owner of the recovery cluster %q: %w", recovered.Name, err)
	}

	// A create, not an apply. The caller read this name and found it free, and
	// the name is derived, so anybody can take it in between. A forced apply
	// would write the recovery over the database the other object holds, and
	// take the object over as well.
	if err := r.Create(ctx, recovered, components.RecoveryFieldManager); err != nil {
		if apierrors.IsAlreadyExists(err) {
			return nil
		}

		return fmt.Errorf("creating the recovery cluster %q: %w", recovered.Name, err)
	}

	return nil
}

// removeSupersededCluster removes the cluster this recovery replaced or
// abandoned and the schedules that no longer serve the current cluster.
//
// The schedule has to go with the cluster it names. It follows the cluster
// name, so the archive component writes a schedule for the recovered cluster
// on its own, and a schedule left behind keeps firing base backups against a
// cluster that no longer exists.
//
// Both loops delete what this server owns, not what carries its label. A label
// is a value anybody can write, and the objects here hold whole databases.
//
// Only the schedules use the cache. A miss in the cluster list would let
// the next request replace the record before cleanup.
func (r *Reconciler) removeSupersededCluster(
	ctx context.Context,
	server *components.Server,
) (bool, error) {
	current := components.ClusterName(server)
	scope := []client.ListOption{
		client.InNamespace(server.Namespace),
		client.MatchingLabels{labels.DatabaseServerKey: labels.OwnerName(server.Name)},
	}

	var clusters cnpgv1.ClusterList
	if err := r.APIReader.List(ctx, &clusters, scope...); err != nil {
		return false, fmt.Errorf("listing the clusters of %q: %w", server.Name, err)
	}
	record := server.Recovery
	sourceDeleted := false
	for i := range clusters.Items {
		superseded := &clusters.Items[i]
		if superseded.Name == current || !ownedByServer(server, superseded) || !superseded.DeletionTimestamp.IsZero() {
			continue
		}
		if record.Result == v1.RecoveryResultCompleted {
			if waiting, err := r.deleteRecoverySource(ctx, server, superseded); waiting || err != nil {
				return waiting, err
			}
			sourceDeleted = true
			continue
		}
		// After a failed cutover only the abandoned UID belongs to this
		// request. An earlier rollback can still have an unverified source.
		if uid := record.ClusterUID; uid != "" && uid == superseded.UID {
			if err := r.deleteVerifiedCluster(ctx, superseded); err != nil {
				return false, err
			}
		}
	}
	// A source that lost its label can outlive a failed delete.
	if !sourceDeleted && record.Result == v1.RecoveryResultCompleted && record.PreviousClusterUID != "" {
		source, err := r.clusterOrNil(ctx, server.Namespace, record.PreviousCluster)
		if err != nil {
			return false, err
		}
		if source != nil && source.UID == record.PreviousClusterUID && source.DeletionTimestamp.IsZero() {
			failure := uncertainVersion("Cannot verify ownership of the recovery source Cluster %q", source.Name)
			if source.Name != current {
				if err := r.withdrawScheduleAndMonitor(ctx, server, source.Name); err != nil {
					stageReadyFailure(server, failure)
					return false, err
				}
			}
			return false, failure
		}
	}

	var schedules cnpgv1.ScheduledBackupList
	if err := r.List(ctx, &schedules, scope...); err != nil {
		return false, fmt.Errorf("listing the base backup schedules of %q: %w", server.Name, err)
	}
	for i := range schedules.Items {
		superseded := &schedules.Items[i]
		if superseded.Name == components.BaseBackupName(server) || !ownedByServer(server, superseded) {
			continue
		}
		if err := r.deleteOwned(ctx, superseded); err != nil {
			return false, fmt.Errorf(
				"deleting the superseded base backup schedule %q: %w", superseded.Name, err,
			)
		}
	}

	return false, nil
}

func (r *Reconciler) deleteRecoverySource(
	ctx context.Context,
	server *components.Server,
	listed *cnpgv1.Cluster,
) (bool, error) {
	record := server.Recovery
	if listed.Name != record.PreviousCluster || listed.UID != record.PreviousClusterUID {
		return false, uncertainVersion("Cluster %q does not match the recorded recovery source", listed.Name)
	}

	// The old archive closed at completion. Its schedule must stop even if
	// a new probe has to wait for credentials or certificates.
	if err := r.withdrawSchedule(ctx, server, listed.Name); err != nil {
		return false, err
	}

	contract, err := r.recoveryContract(ctx, server, record.Contract)
	if err != nil {
		return false, err
	}
	if (contract == nil || !contract.DeletionTimestamp.IsZero()) &&
		server.Spec.DatabaseServerConfig != record.Contract {
		contract, err = r.recoveryContract(ctx, server, server.Spec.DatabaseServerConfig)
		if err != nil {
			return false, err
		}
	}
	if contract != nil && contract.Spec.Host != components.ReadWriteHost(server) {
		return false, uncertainVersion("DatabaseServerConfig %q names a different endpoint", contract.Name)
	}
	current, err := r.clusterOrNil(ctx, server.Namespace, components.ClusterName(server))
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, uncertainVersion("The recovered Cluster %q is missing", server.Cluster)
	}
	if err := verifyRecoveryCluster(server, current, record.ClusterUID, server.SystemIdentifier); err != nil {
		return false, err
	}
	if phase, failing := cnpgcluster.Failing(current); failing {
		return false, uncertainVersion("CloudNativePG reports %q for the recovered Cluster %q", phase, current.Name)
	}
	if waiting, err := r.awaitRecoveryEndpoint(ctx, server, contract, current); waiting || err != nil {
		return waiting, err
	}

	// Publishing the answer changes the generation the probe must cover.
	if changed, err := r.republishRecoveryOutcome(ctx, contract, record); changed || err != nil {
		return changed, err
	}

	previous, err := r.clusterOrNil(ctx, server.Namespace, listed.Name)
	if err != nil || previous == nil {
		return false, err
	}
	if err := verifyRecoveryCluster(
		server,
		previous,
		record.PreviousClusterUID,
		record.PreviousSystemIdentifier,
	); err != nil {
		return false, err
	}

	return false, r.deleteVerifiedCluster(ctx, previous)
}

func (r *Reconciler) deleteVerifiedCluster(ctx context.Context, cluster *cnpgv1.Cluster) error {
	if err := r.deleteOwned(ctx, cluster); err != nil {
		return fmt.Errorf("deleting the superseded cluster %q: %w", cluster.Name, err)
	}

	return nil
}

func hasRecoveryIdentity(cluster *cnpgv1.Cluster) bool {
	data := cluster.Status.PGDataImageInfo
	return cluster.Status.SystemID != "" && data != nil && data.MajorVersion > 0
}

func verifyRecoveryCluster(server *components.Server, cluster *cnpgv1.Cluster, uid types.UID, systemID string) error {
	if !ownedByServer(server, cluster) || !cluster.DeletionTimestamp.IsZero() || uid == "" || cluster.UID != uid ||
		(cluster.Name == components.ClusterName(server) && server.ClusterUID != "" && cluster.UID != server.ClusterUID) ||
		!hasRecoveryIdentity(cluster) || cluster.Status.SystemID != systemID {
		return uncertainVersion("Cannot verify the identity or data directory of Cluster %q", cluster.Name)
	}

	return checkClusterVersion(server, cluster, recordedMajor(server, cluster))
}

// ownedByServer reports whether server is the controller of obj and labelled
// it. Both are what the operator writes on everything it builds, so an object
// that carries neither is somebody else's, whatever its name is.
func ownedByServer(server *components.Server, obj client.Object) bool {
	return metav1.IsControlledBy(obj, server) &&
		obj.GetLabels()[labels.DatabaseServerKey] == labels.OwnerName(server.Name)
}

// deleteOwned deletes only the version the caller checked. On conflict,
// check ownership again because the name can be reused or change hands.
func (r *Reconciler) deleteOwned(ctx context.Context, obj client.Object) error {
	uid, version := obj.GetUID(), obj.GetResourceVersion()
	pre := client.Preconditions{UID: &uid, ResourceVersion: &version}

	return client.IgnoreNotFound(r.Delete(ctx, obj, pre))
}

// answerRecovery publishes the outcome of request on the contract and records
// the whole of it in status.
//
// The outcome goes on the contract under a field manager of its own, not
// through the contract component. A suspended server whose bucket stops
// resolving applies no component, and it still has to answer the request it
// refuses.
func (r *Reconciler) answerRecovery(
	ctx context.Context,
	server *components.Server,
	contract *v1.DatabaseServerConfig,
	request v1.RecoveryRequest,
	result v1.RecoveryResult,
	message string,
) error {
	now := metav1.Now()

	if err := r.publishRecoveryOutcome(
		ctx, contract, components.RecoveryOutcomeFor(request, result, message, now),
	); err != nil {
		return err
	}

	var carry *components.Recovery
	if recoveryMatches(server.Recovery, request) {
		carry = server.Recovery
	}
	server.Recovery = answeredRecovery(
		carry, request, contract.Name, result, message, now,
	)

	r.recordRecoveryOutcome(server, request, result, message)

	return nil
}

// recoveryMatches reports whether the recorded recovery is the one that
// request asks for.
func recoveryMatches(recorded *components.Recovery, request v1.RecoveryRequest) bool {
	return recorded != nil &&
		recorded.RequestID == request.RequestID &&
		recorded.RequestedBy == request.RequestedBy &&
		recorded.TargetTime == request.TargetTime
}

// answeredRecovery builds the record of an answered recovery. Pass the running
// record as carry only if it belongs to this request. Otherwise pass nil.
// Only that record holds the new cluster, the previous cluster and its system
// identifier, the archive, the start time and the closed segment.
//
// Both writers of status.recovery build the record here, so neither of them
// can drop a part that the other keeps.
func answeredRecovery(
	carry *components.Recovery,
	request v1.RecoveryRequest,
	contract string,
	result v1.RecoveryResult,
	message string,
	completedAt metav1.Time,
) *components.Recovery {
	answered := &components.Recovery{
		RequestID:   request.RequestID,
		Contract:    contract,
		RequestedBy: request.RequestedBy,
		TargetTime:  request.TargetTime,
		Result:      result,
		Message:     message,
		CompletedAt: &completedAt,
	}

	if carry != nil {
		answered.Cluster = carry.Cluster
		answered.ClusterUID = carry.ClusterUID
		answered.PreviousCluster = carry.PreviousCluster
		answered.PreviousClusterUID = carry.PreviousClusterUID
		answered.PreviousSystemIdentifier = carry.PreviousSystemIdentifier
		answered.Archive = carry.Archive
		answered.StartedAt = carry.StartedAt
		answered.ClosedSegment = carry.ClosedSegment
	}

	return answered
}

// publishRecoveryOutcome applies outcome on the contract that the caller read.
// The apply states spec.pitr.lastRecovery and nothing else, so it declares no
// field that the contract component or the consumer owns.
//
// It returns an error whenever the answer did not reach the contract, and the
// caller records nothing when it does. The record of the server says answered
// only after a contract carries the answer, which is what lets a later look
// read the answer back from either place.
func (r *Reconciler) publishRecoveryOutcome(
	ctx context.Context,
	contract *v1.DatabaseServerConfig,
	outcome v1.RecoveryOutcome,
) error {
	key := client.ObjectKeyFromObject(contract)

	patch, err := components.RecoveryOutcomePatch(contract, outcome)
	if err != nil {
		return err
	}

	// A cached contract can still name a withdrawn CA. A conflict keeps
	// the original cluster until the controller rechecks the contract.
	//nolint:staticcheck // the operator applies through the deprecated client.Apply patch
	if err := r.Patch(
		ctx, patch, client.Apply, components.RecoveryFieldManager, client.ForceOwnership,
	); err != nil {
		return fmt.Errorf("publishing the recovery outcome on DatabaseServerConfig %s: %w", key, err)
	}

	return nil
}

// recordRecoveryOutcome publishes the outcome of request as an event on the
// server.
func (r *Reconciler) recordRecoveryOutcome(
	server *components.Server,
	request v1.RecoveryRequest,
	result v1.RecoveryResult,
	message string,
) {
	if result == v1.RecoveryResultCompleted {
		r.EventRecorder.Eventf(
			server.DatabaseServer,
			nil,
			corev1.EventTypeNormal,
			eventReasonRecoveryCompleted,
			eventActionRecover,
			"The server holds the state of %s and runs from %q",
			request.TargetTime,
			components.ClusterName(server),
		)

		return
	}

	r.EventRecorder.Eventf(
		server.DatabaseServer,
		nil,
		corev1.EventTypeWarning,
		eventReasonRecoveryFailed,
		eventActionRecover,
		"The rollback to %s that %s asked for ended as %s: %s",
		request.TargetTime,
		request.RequestedBy,
		result,
		message,
	)
}
