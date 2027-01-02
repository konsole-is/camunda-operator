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
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/apikind"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/cnpgcluster"
)

const eventActionUpgrade = "Upgrade"

// foreignEndpoint identifies a cluster whose endpoint the server must withdraw.
type foreignEndpoint struct {
	*conditions.PreCheckFailure
	cluster string
}

// Unwrap exposes the failure that sets the Ready condition.
func (e *foreignEndpoint) Unwrap() error { return e.PreCheckFailure }

// stageInitialVersion keeps the original choice when the provider recovered it.
func stageInitialVersion(server *components.Server, version string, parameters *parametersStage) {
	if server.Status.InitialVersion == "" {
		server.Status.InitialVersion = version
		server.Status.InitialVersionExplicit = server.Spec.Version != ""
	}

	pending := components.ParametersNotCheckedCondition()
	pending.Message = "The server saves the PostgreSQL major first. It checks parameters once ClusterReady is True."
	setParametersReady(server, pending)
	parameters.staged = true
}

// observeVersion stages only a major confirmed by the data directory. An
// image tag alone can describe a pending upgrade or an empty cluster.
func (r *Reconciler) observeVersion(ctx context.Context, server *components.Server) error {
	if name := server.PendingWithdrawal; name != "" {
		cluster, err := r.clusterOrNil(ctx, server.Namespace, name)
		if err != nil {
			return err
		}
		server.PendingWithdrawal = ""
		if cluster == nil {
			return &foreignEndpoint{
				PreCheckFailure: uncertainVersion("Cluster %q disappeared during endpoint withdrawal", name),
				cluster:         name,
			}
		}
		if !metav1.IsControlledBy(cluster, server) {
			return foreignClusterFailure(server, cluster)
		}
	}

	if err := r.restoreCutover(ctx, server); err != nil {
		return err
	}

	cluster, err := r.runningCluster(ctx, server, server.Spec.DatabaseServerConfig)
	if err != nil {
		return err
	}
	if err := checkRecordedRecovery(server, cluster); err != nil || cluster == nil {
		return err
	}

	initial, explicit := server.Status.InitialVersion, server.Status.InitialVersionExplicit
	saved := cluster.Annotations[components.InitialVersionAnnotation]
	if initial == "" {
		initial = saved
		explicit, err = strconv.ParseBool(cluster.Annotations[components.InitialVersionExplicitAnnotation])
		if err != nil || initial == "" {
			return uncertainVersion("Cluster %q has no record of the initial PostgreSQL major", cluster.Name)
		}
	} else if strings.TrimLeft(initial, "0") == strings.TrimLeft(saved, "0") &&
		cluster.Annotations[components.InitialVersionExplicitAnnotation] == "true" {
		explicit = true
	}

	current := recordedMajor(server, cluster)
	if err := checkClusterVersion(server, cluster, current); err != nil {
		return err
	}

	// Only an unfinished recovery decides its own next cluster. Cleanup
	// after a completed recovery must preserve the published cluster.
	if cluster.Name != server.Cluster && (server.Recovery == nil || server.Recovery.CompletedAt != nil) {
		if server.SystemIdentifier != "" && cluster.Status.SystemID != server.SystemIdentifier {
			return uncertainVersion(
				"Cannot verify the recorded PostgreSQL system identifier of Cluster %q",
				cluster.Name,
			)
		}
		server.Cluster = cluster.Name
	}
	recordClusterIdentity(server, cluster)
	server.Status.InitialVersion = initial
	server.Status.InitialVersionExplicit = explicit

	data := cluster.Status.PGDataImageInfo
	confirmed := cluster.Annotations[components.ConfirmedVersionAnnotation]
	// CloudNativePG fills PGDataImageInfo from the image before any pod
	// starts. Only an instance can report the first system identifier.
	if data != nil && data.MajorVersion > 0 &&
		(cluster.Status.SystemID != "" || strings.TrimLeft(confirmed, "0") == current) {
		server.Status.Version = strconv.Itoa(data.MajorVersion)
	}

	return nil
}

func recordClusterIdentity(server *components.Server, cluster *cnpgv1.Cluster) {
	if cluster.Name != server.Cluster {
		return
	}
	server.SystemIdentifier = cmp.Or(server.SystemIdentifier, cluster.Status.SystemID)
	if cluster.Name != server.Name && hasRecoveryIdentity(cluster) && !cutOver(server) {
		server.ClusterUID = cluster.UID
	}
}

// restoreCutover verifies the saved identity before repairing the active
// name. Repeating the cutover could replace the UIDs that protect both clusters.
func (r *Reconciler) restoreCutover(ctx context.Context, server *components.Server) error {
	active := server.Recovery
	if active == nil {
		return nil
	}

	// A new probe and the live cluster can agree on a different database.
	// Neither can replace the identity recorded at cutover.
	if active.ClusterUID != "" && server.SystemIdentifier == "" &&
		(active.CompletedAt == nil || active.Result == v1.RecoveryResultCompleted) {
		return uncertainVersion(
			"DatabaseServer %q lost the PostgreSQL system identifier recorded at cutover",
			server.Name,
		)
	}
	if active.ClusterUID != "" && server.ClusterUID != "" && active.ClusterUID != server.ClusterUID &&
		(active.CompletedAt == nil || active.Result == v1.RecoveryResultCompleted) {
		return uncertainVersion("DatabaseServer %q records conflicting recovery cluster UIDs", server.Name)
	}
	if active.CompletedAt != nil {
		return nil
	}
	if active.Cluster == "" {
		return uncertainVersion("DatabaseServer %q lost the cluster name of its unfinished recovery", server.Name)
	}
	if cutOver(server) && active.ClusterUID == "" {
		return uncertainVersion("DatabaseServer %q lost the UID of the recovery cluster", server.Name)
	}
	if cutOver(server) || (active.ClusterUID == "" && active.PreviousCluster == "" && active.PreviousClusterUID == "") {
		return nil
	}

	cluster, err := r.clusterOrNil(ctx, server.Namespace, active.Cluster)
	if err != nil {
		return err
	}
	if cluster == nil {
		return uncertainVersion("The recovered Cluster %q is missing", active.Cluster)
	}
	if err := verifyRecoveryCluster(server, cluster, active.ClusterUID, server.SystemIdentifier); err != nil {
		return err
	}
	server.Cluster = cluster.Name

	return nil
}

func (r *Reconciler) recordAppliedIdentity(
	ctx context.Context,
	server *components.Server,
	checked *cnpgv1.Cluster,
	data components.ClusterData,
	clusterErr error,
) error {
	identifier, ok := data.SystemIdentifier.Get()
	// A guard can stop at the ServiceAccount before the cluster extractor runs.
	// Recheck the live identity so archive and monitoring changes can still proceed.
	if !ok && checked != nil && clusterErr == nil && !cutOver(server) {
		_, err := r.confirmCACluster(ctx, server, checked)
		return err
	}
	if !ok || identifier == "" {
		if clusterErr != nil || cutOver(server) || (checked != nil && checked.Status.SystemID != "") {
			return uncertainVersion(
				"Cannot confirm the PostgreSQL system identifier of Cluster %q",
				server.Cluster,
			)
		}
		return nil
	}
	if server.SystemIdentifier != "" && identifier != server.SystemIdentifier {
		return uncertainVersion("Cluster %q changed its PostgreSQL system identifier", server.Cluster)
	}
	server.SystemIdentifier = identifier

	return nil
}

// A new request can replace the record before the last cluster read.
// Verify the active cluster while the previous request still identifies it.
func checkRecordedRecovery(server *components.Server, cluster *cnpgv1.Cluster) error {
	record := server.Recovery
	if record != nil && record.Result == v1.RecoveryResultCompleted {
		if cluster == nil {
			return uncertainVersion("The recovered Cluster %q is missing", record.Cluster)
		}
		if record.ClusterUID != "" || record.PreviousCluster != "" {
			return verifyRecoveryCluster(server, cluster, record.ClusterUID, server.SystemIdentifier)
		}
	}
	if server.ClusterUID != "" && !cutOver(server) {
		if cluster == nil {
			// A pending recovery can still select its replacement. The final read blocks an empty bootstrap.
			if record != nil && record.CompletedAt == nil && record.Cluster != "" {
				return nil
			}
			return uncertainVersion("Cluster %q is missing", server.Cluster)
		}
		if err := verifyRecoveryCluster(server, cluster, server.ClusterUID, server.SystemIdentifier); err != nil {
			return err
		}
	}
	if record == nil || record.CompletedAt == nil {
		return nil
	}
	if record.Result != v1.RecoveryResultFailed || cluster == nil {
		return nil
	}
	// A failed cutover can leave the contract pointing at the rejected
	// cluster until the operator can publish the original endpoint again.
	if (record.ClusterUID != "" && cluster.UID == record.ClusterUID) ||
		(record.PreviousCluster != "" && cluster.Name != record.PreviousCluster) {
		return uncertainVersion("Cluster %q conflicts with the failed recovery", cluster.Name)
	}
	if cluster.Name == record.PreviousCluster {
		return checkDerivedCluster(server, cluster)
	}

	return nil
}

func recordedMajor(server *components.Server, cluster *cnpgv1.Cluster) string {
	version := cmp.Or(
		server.Status.Version, cluster.Annotations[components.ConfirmedVersionAnnotation],
		server.Status.InitialVersion, cluster.Annotations[components.InitialVersionAnnotation],
	)
	return strings.TrimLeft(version, "0")
}

func checkClusterVersion(server *components.Server, cluster *cnpgv1.Cluster, current string) error {
	initial := server.Status.InitialVersion
	saved := cluster.Annotations[components.InitialVersionAnnotation]
	if initial != "" && saved != "" && strings.TrimLeft(initial, "0") != strings.TrimLeft(saved, "0") {
		return uncertainVersion("Cluster %q records a different initial PostgreSQL major", cluster.Name)
	}

	if id := cluster.Status.SystemID; id != "" && server.SystemIdentifier != "" && id != server.SystemIdentifier &&
		cluster.Name == components.ClusterName(server) {
		return uncertainVersion("Cluster %q has a different PostgreSQL system identifier", cluster.Name)
	}

	current = strings.TrimLeft(current, "0")
	if current == "" || strings.TrimLeft(imageTag(cluster.Spec.ImageName), "0") != current {
		return uncertainVersion(
			"Cluster %q has image %q but the server expects PostgreSQL %s",
			cluster.Name, cluster.Spec.ImageName, current,
		)
	}

	data := cluster.Status.PGDataImageInfo
	if server.Status.Version == "" && current != strings.TrimLeft(cmp.Or(initial, saved), "0") &&
		(data == nil || data.MajorVersion == 0) {
		return uncertainVersion("Cluster %q has not confirmed the PostgreSQL major of its data directory", cluster.Name)
	}
	if data != nil && data.MajorVersion != 0 && strconv.Itoa(data.MajorVersion) != current {
		return uncertainVersion(
			"Cluster %q reports PostgreSQL %d for its data directory but the server expects %s",
			cluster.Name, data.MajorVersion, current,
		)
	}

	return nil
}

func imageTag(image string) string {
	if colon := strings.LastIndexByte(image, ':'); colon > 0 {
		return image[colon+1:]
	}

	return ""
}

// A retained claim can outlive its cluster. A recovered cluster can also
// outlive the contract that named it. Neither permits a new default.
func (r *Reconciler) checkNewServer(ctx context.Context, server *components.Server, occupant *cnpgv1.Cluster) error {
	// A failed first apply can record the retention floor before a single backup exists.
	hasArchive := server.Archive != nil && (len(server.Archive.History) > 0 || server.Archive.Boundary != nil)
	if server.Status.Version != "" || server.SystemIdentifier != "" || server.Recovery != nil || hasArchive {
		return uncertainVersion("DatabaseServer %q lacks a verified PostgreSQL major for existing data", server.Name)
	}

	if err := r.checkOtherClusters(ctx, server, ""); err != nil {
		return err
	}

	// The name guard keeps this server off a foreign cluster and its claims.
	if occupant != nil {
		// The original cluster can lose its owner reference. A surviving
		// marker rules out a new choice but cannot prove the old value.
		_, initial := occupant.Annotations[components.InitialVersionAnnotation]
		_, explicit := occupant.Annotations[components.InitialVersionExplicitAnnotation]
		_, confirmed := occupant.Annotations[components.ConfirmedVersionAnnotation]
		if initial || explicit || confirmed {
			return takenEndpoint(occupant)
		}

		return nil
	}

	// A claim can lose its labels or disappear before the server refreshes its status.
	for _, volume := range server.Volumes {
		key := types.NamespacedName{Namespace: server.Namespace, Name: volume.Name}
		err := r.APIReader.Get(ctx, key, &corev1.PersistentVolumeClaim{})
		if err == nil {
			return uncertainVersion("Cannot determine the PostgreSQL major of volume claim %q", volume.Name)
		}
		if !apierrors.IsNotFound(err) {
			return fmt.Errorf("checking the volume claim %s: %w", key, err)
		}
	}

	namespace := client.InNamespace(server.Namespace)
	owner := client.MatchingLabels{labels.DatabaseServerKey: labels.OwnerName(server.Name)}
	for _, match := range []client.MatchingLabels{
		{components.CNPGClusterNameLabel: components.ClusterName(server)}, owner,
	} {
		var claims corev1.PersistentVolumeClaimList
		if err := r.APIReader.List(ctx, &claims, namespace, match, client.Limit(1)); err != nil {
			return fmt.Errorf("checking the volumes of %q: %w", server.Name, err)
		}
		if len(claims.Items) != 0 {
			return uncertainVersion("Cannot determine the PostgreSQL major of volume claim %q", claims.Items[0].Name)
		}
	}

	return nil
}

func (r *Reconciler) checkOtherClusters(ctx context.Context, server *components.Server, known string) error {
	var clusters cnpgv1.ClusterList
	owner := client.MatchingLabels{labels.DatabaseServerKey: labels.OwnerName(server.Name)}
	if err := r.APIReader.List(ctx, &clusters, client.InNamespace(server.Namespace), owner); err != nil {
		return fmt.Errorf("listing the clusters of %q: %w", server.Name, err)
	}

	for i := range clusters.Items {
		cluster := &clusters.Items[i]
		if cluster.Name != known && ownedByServer(server, cluster) {
			return uncertainVersion("DatabaseServer %q still owns Cluster %q", server.Name, cluster.Name)
		}
	}

	return nil
}

func uncertainVersion(format string, args ...any) *conditions.PreCheckFailure {
	return &conditions.PreCheckFailure{
		Reason:  v1.ReasonPostgresVersionUncertain,
		Message: fmt.Sprintf(format, args...) + ". Check the cluster image and data directory before resuming",
	}
}

// runningCluster returns an owned CloudNativePG cluster or nil if it finds
// none. A nil cluster does not rule out existing data.
func (r *Reconciler) runningCluster(
	ctx context.Context,
	server *components.Server,
	contractName string,
) (*cnpgv1.Cluster, error) {
	cluster, err := r.clusterOrNil(ctx, server.Namespace, components.ClusterName(server))
	if err != nil {
		return nil, err
	}
	// A cluster of that name this server does not own holds the data
	// directory of somebody else, and the guard keeps the server off it, so
	// its major is not the major this server runs. Passing over it leaves the
	// contracts below to name the cluster the server does run.
	controlled := cluster != nil && metav1.IsControlledBy(cluster, server)
	// After status loss the provider can name a failed replacement or
	// a completed one whose source is still terminating.
	unconfirmed := controlled && server.Recovery == nil && cluster.Name != server.Name &&
		cluster.DeletionTimestamp.IsZero()
	if controlled {
		if !ownedByServer(server, cluster) {
			return nil, uncertainVersion("Cluster %q lacks the label of DatabaseServer %q", cluster.Name, server.Name)
		}

		if !unconfirmed && recordedClusterIsCurrent(server, cluster) {
			return cluster, nil
		}
	}

	// A lost status write after recovery can leave the recorded name on
	// a deleted cluster. After a rename the old contract can be the only
	// one that still names the recovered cluster.
	contracts, err := r.controlledContracts(ctx, server)
	if err != nil {
		return nil, err
	}

	var endpoint string
	for _, published := range contractsByPreference(server, contractName, contracts) {
		if !ownedByServer(server, &published) {
			continue
		}
		if cluster == nil && bootstrapContract(server, &published) {
			continue
		}

		endpoint = published.Name
		active, err := r.clusterForContract(ctx, server, &published, cluster)
		if err != nil {
			return nil, err
		}
		if active == nil {
			continue
		}
		if unconfirmed && active.Name != cluster.Name {
			return nil, uncertainVersion(
				"DatabaseServerConfig %q conflicts with Cluster %q",
				published.Name,
				cluster.Name,
			)
		}

		return active, nil
	}

	if endpoint == "" {
		if err := r.checkWithdrawalTargets(ctx, server, contracts); err != nil {
			return nil, err
		}
		if controlled {
			return cluster, r.checkOtherClusters(ctx, server, cluster.Name)
		}
	}

	// The name guard must still withdraw a published contract if a foreign
	// cluster takes the name before the first data observation.
	if endpoint != "" &&
		(controlled || server.Status.InitialVersion == "" || (cluster == nil && server.Status.Version == "")) {
		return nil, uncertainVersion("Cannot verify the cluster behind DatabaseServerConfig %q", endpoint)
	}

	return nil, r.checkUnpublishedCluster(ctx, server, cluster)
}

// A blocked rename can leave the only published endpoint under the old name.
func (r *Reconciler) controlledContracts(
	ctx context.Context,
	server *components.Server,
) ([]v1.DatabaseServerConfig, error) {
	var contracts v1.DatabaseServerConfigList
	if err := r.APIReader.List(ctx, &contracts, client.InNamespace(server.Namespace)); err != nil {
		return nil, fmt.Errorf("listing the contracts of %q: %w", server.Name, err)
	}
	contracts.Items = slices.DeleteFunc(contracts.Items, func(contract v1.DatabaseServerConfig) bool {
		return !metav1.IsControlledBy(&contract, server)
	})
	return contracts.Items, nil
}

// A failed status write can lose the cleanup target after a partial withdrawal.
func (r *Reconciler) checkWithdrawalTargets(
	ctx context.Context,
	server *components.Server,
	contracts []v1.DatabaseServerConfig,
) error {
	if server.Recovery != nil && server.Recovery.CompletedAt == nil {
		return nil
	}

	check := func(name string) error {
		if name == "" {
			return nil
		}
		cluster, err := r.clusterOrNil(ctx, server.Namespace, name)
		if err != nil || cluster == nil || metav1.IsControlledBy(cluster, server) {
			return err
		}

		return foreignClusterFailure(server, cluster)
	}

	// A contract without its label can identify a foreign endpoint but cannot authorize adoption.
	for i := range contracts {
		if err := check(components.ClusterFromReadWriteHost(server, contracts[i].Spec.Host)); err != nil {
			return err
		}
	}

	var schedules cnpgv1.ScheduledBackupList
	if err := r.APIReader.List(ctx, &schedules, client.InNamespace(server.Namespace)); err != nil {
		return fmt.Errorf("checking the schedules of %q: %w", server.Name, err)
	}
	for i := range schedules.Items {
		schedule := &schedules.Items[i]
		if schedule.Name == schedule.Spec.Cluster.Name && metav1.IsControlledBy(schedule, server) {
			if err := check(schedule.Name); err != nil {
				return err
			}
		}
	}

	monitor, err := r.ownedPodMonitor(ctx, server)
	if err != nil || monitor == nil {
		return err
	}

	return check(monitor.Spec.Selector.MatchLabels[components.CNPGClusterNameLabel])
}

func (r *Reconciler) checkUnpublishedCluster(
	ctx context.Context,
	server *components.Server,
	occupant *cnpgv1.Cluster,
) error {
	// A schedule or monitor can outlive the contract while the old cluster terminates.
	if occupant != nil && server.Recovery != nil && server.Recovery.CompletedAt != nil {
		return takenEndpoint(occupant)
	}
	if server.Status.InitialVersion == "" {
		return r.checkNewServer(ctx, server, occupant)
	}
	if active := server.Recovery; active != nil && active.CompletedAt == nil {
		if cutOver(server) {
			return nil
		}

		return r.checkOtherClusters(ctx, server, active.Cluster)
	}

	return r.checkOtherClusters(ctx, server, "")
}

func recordedClusterIsCurrent(server *components.Server, cluster *cnpgv1.Cluster) bool {
	if server.Recovery != nil && server.Recovery.CompletedAt == nil {
		return true
	}

	// The source can still exist and share the recovered system identifier.
	completed := server.Recovery != nil && server.Recovery.Result == v1.RecoveryResultCompleted

	return server.SystemIdentifier != "" && cluster.DeletionTimestamp.IsZero() &&
		(!completed || server.Recovery.Cluster == cluster.Name)
}

// The server can publish the original endpoint before any instance
// starts. The storage checks still have to clear a bootstrap retry.
func bootstrapContract(server *components.Server, contract *v1.DatabaseServerConfig) bool {
	return server.Status.InitialVersion != "" && server.Status.Version == "" &&
		server.Recovery == nil && components.ClusterName(server) == server.Name &&
		contract.Spec.Host == components.ReadWriteHost(server) && contract.Status.SystemIdentifier == "" &&
		contract.Spec.Recovery == nil && publishedOutcome(contract) == nil
}

func (r *Reconciler) clusterForContract(
	ctx context.Context,
	server *components.Server,
	contract *v1.DatabaseServerConfig,
	cluster *cnpgv1.Cluster,
) (*cnpgv1.Cluster, error) {
	name := components.ClusterFromReadWriteHost(server, contract.Spec.Host)
	if name == "" {
		return nil, nil
	}

	if name != components.ClusterName(server) {
		var err error
		cluster, err = r.clusterOrNil(ctx, server.Namespace, name)
		if err != nil {
			return nil, err
		}
	}
	if cluster == nil {
		return nil, nil
	}
	if ownedByServer(server, cluster) {
		if !cluster.DeletionTimestamp.IsZero() {
			return nil, uncertainVersion("DatabaseServerConfig %q names a terminating cluster", contract.Name)
		}
		if err := checkProbedIdentity(contract, cluster); err != nil {
			return nil, err
		}

		// The contract moves before the probe confirms the replacement.
		// Without the recovery record, cleanup cannot tell which cluster to keep.
		record := server.Recovery
		if record != nil && record.Cluster != "" {
			recovered := record.Result == v1.RecoveryResultCompleted
			namesReplacement := record.Cluster == name
			if record.CompletedAt != nil && recovered != namesReplacement {
				return nil, uncertainVersion(
					"DatabaseServerConfig %q conflicts with the recovery outcome",
					contract.Name,
				)
			}

			return cluster, nil
		}

		request, outcome := contract.Spec.Recovery, publishedOutcome(contract)
		if phase, failing := cnpgcluster.Failing(cluster); failing && name != components.ClusterName(server) {
			return nil, uncertainVersion("Cannot adopt Cluster %q while CloudNativePG reports %q", name, phase)
		}
		if name != components.ClusterName(server) && request != nil && !request.AnsweredBy(outcome) {
			return nil, uncertainVersion("DatabaseServerConfig %q has an unresolved recovery", contract.Name)
		}
		if (outcome != nil && outcome.Result == v1.RecoveryResultCompleted) ||
			(record != nil && record.Contract == contract.Name && record.Result == v1.RecoveryResultCompleted) {
			return cluster, nil
		}

		return cluster, r.checkOtherClusters(ctx, server, name)
	}
	if metav1.IsControlledBy(cluster, server) {
		return nil, uncertainVersion("Cluster %q lacks the label of DatabaseServer %q", name, server.Name)
	}

	// Recovery needs the contract to switch to a healthy replacement or
	// answer a failed cutover before the name guard withdraws the endpoint.
	if name == components.ClusterName(server) && server.Recovery != nil && server.Recovery.CompletedAt == nil {
		return nil, nil
	}

	return nil, foreignClusterFailure(server, cluster)
}

func foreignClusterFailure(server *components.Server, cluster *cnpgv1.Cluster) *foreignEndpoint {
	if server.Status.InitialVersion != "" && cluster.Name == components.ClusterName(server) {
		return takenEndpoint(cluster)
	}

	failure := uncertainVersion("DatabaseServer %q does not own Cluster %q", server.Name, cluster.Name)

	return &foreignEndpoint{PreCheckFailure: failure, cluster: cluster.Name}
}

func takenEndpoint(cluster *cnpgv1.Cluster) *foreignEndpoint {
	return &foreignEndpoint{
		PreCheckFailure: &conditions.PreCheckFailure{
			Reason:  v1.ReasonClusterTaken,
			Message: components.ClusterTakenMessage(cluster.Name, metav1.GetControllerOf(cluster)),
		},
		cluster: cluster.Name,
	}
}

func (r *Reconciler) withdrawForeignEndpoint(
	ctx context.Context,
	server *components.Server,
	endpoint *foreignEndpoint,
) error {
	// Clients read the contract without checking DatabaseServer readiness.
	contractErr := r.withdrawContracts(ctx, server, endpoint)
	err := errors.Join(contractErr, r.withdrawScheduleAndMonitor(ctx, server, endpoint.cluster))
	if err != nil {
		server.PendingWithdrawal = endpoint.cluster
	}

	return err
}

func (r *Reconciler) withdrawScheduleAndMonitor(ctx context.Context, server *components.Server, cluster string) error {
	scheduleErr := r.withdrawSchedule(ctx, server, cluster)
	withdrawn, monitorErr := r.withdrawPodMonitor(ctx, server, cluster)
	if withdrawn || monitorErr != nil {
		stageWithdrawal(server, v1.ConditionMonitoringReady, monitorErr)
	}
	return errors.Join(scheduleErr, monitorErr)
}

func (r *Reconciler) withdrawSchedule(ctx context.Context, server *components.Server, cluster string) error {
	var schedule cnpgv1.ScheduledBackup
	key := types.NamespacedName{Namespace: server.Namespace, Name: cluster}
	err := r.APIReader.Get(ctx, key, &schedule)
	if err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("reading the base backup schedule %s: %w", key, err)
	}
	if err == nil && metav1.IsControlledBy(&schedule, server) && schedule.Spec.Cluster.Name == cluster {
		if err := r.deleteOwned(ctx, &schedule); err != nil {
			return fmt.Errorf("withdrawing the base backup schedule %s: %w", key, err)
		}
	}

	return nil
}

func (r *Reconciler) withdrawContracts(
	ctx context.Context,
	server *components.Server,
	endpoint *foreignEndpoint,
) error {
	// A rename can leave several contracts, including one that lost its label.
	var contracts v1.DatabaseServerConfigList
	if err := r.APIReader.List(ctx, &contracts, client.InNamespace(server.Namespace)); err != nil {
		stageWithdrawal(server, v1.ConditionContractReady, err)

		return fmt.Errorf("checking the contracts of %q: %w", server.Name, err)
	}

	var errs []error
	current := false
	for i := range contracts.Items {
		contract := &contracts.Items[i]
		named := contract.Name == server.Spec.DatabaseServerConfig
		current = current || named
		if !metav1.IsControlledBy(contract, server) {
			if named {
				message := components.ContractTakenMessage(contract.Name, metav1.GetControllerOf(contract))
				stageFailure(server, v1.ConditionContractReady, v1.ReasonContractTaken, message)
			}

			continue
		}
		if components.ClusterFromReadWriteHost(server, contract.Spec.Host) != endpoint.cluster {
			continue
		}
		var err error
		if contract.DeletionTimestamp.IsZero() {
			err = r.deleteOwned(ctx, contract)
		}
		if named {
			stageWithdrawal(server, v1.ConditionContractReady, err)
		}
		if err != nil {
			errs = append(errs, err)

			continue
		}
		outcome := publishedOutcome(contract)
		if contract.DeletionTimestamp.IsZero() && outcome != nil && outcome.Result == v1.RecoveryResultCompleted &&
			endpoint.cluster != components.ClusterName(server) {
			r.recordForeignRecoveryCluster(server, contract, endpoint.cluster)
		}
	}
	if !current {
		stageWithdrawal(server, v1.ConditionContractReady, nil)
	}

	return errors.Join(errs...)
}

func stageWithdrawal(server *components.Server, kind string, err error) {
	if err != nil {
		stageFailure(server, kind, string(component.Error), err.Error())

		return
	}

	meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
		Type: kind, Status: metav1.ConditionTrue, Reason: string(component.Disabled),
		ObservedGeneration: server.Generation, Message: "The server does not own the cluster",
	})
}

func (r *Reconciler) withdrawPodMonitor(ctx context.Context, server *components.Server, cluster string) (bool, error) {
	monitor, err := r.ownedPodMonitor(ctx, server)
	if err != nil || monitor == nil {
		return true, err
	}
	if monitor.Spec.Selector.MatchLabels[components.CNPGClusterNameLabel] != cluster {
		return false, nil
	}

	return true, r.deleteOwned(ctx, monitor)
}

func (r *Reconciler) ownedPodMonitor(ctx context.Context, server *components.Server) (*monitoringv1.PodMonitor, error) {
	served, err := apikind.Served(r.restMapper, podMonitorKind)
	if err != nil || !served {
		return nil, err
	}

	var monitor monitoringv1.PodMonitor
	key := types.NamespacedName{Namespace: server.Namespace, Name: components.PodMonitorName(server)}
	if err := r.APIReader.Get(ctx, key, &monitor); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("reading the PodMonitor %s: %w", key, err)
	}
	if !metav1.IsControlledBy(&monitor, server) {
		return nil, nil
	}

	return &monitor, nil
}

// contractsByPreference orders published so that the contract a rollback
// answers on comes first, and the one the spec names now comes next. The
// rollback contract names the cluster the rollback moved to, and a contract
// the server published under an earlier name can still name a cluster it has
// replaced since.
func contractsByPreference(
	server *components.Server,
	contractName string,
	published []v1.DatabaseServerConfig,
) []v1.DatabaseServerConfig {
	answering := ""
	if running := server.Recovery; running != nil {
		answering = running.Contract
	}

	rank := func(name string) int {
		switch name {
		case answering:
			return 0
		case contractName:
			return 1
		default:
			return 2
		}
	}

	ordered := slices.Clone(published)
	slices.SortStableFunc(ordered, func(a, b v1.DatabaseServerConfig) int {
		return rank(a.Name) - rank(b.Name)
	})

	return ordered
}

// clusterOrNil reads one CloudNativePG cluster of the server, or nil when it
// does not exist.
func (r *Reconciler) clusterOrNil(
	ctx context.Context,
	namespace, name string,
) (*cnpgv1.Cluster, error) {
	key := types.NamespacedName{Namespace: namespace, Name: name}

	var cluster cnpgv1.Cluster
	if err := r.APIReader.Get(ctx, key, &cluster); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("reading the applied cluster %s: %w", key, err)
	}

	return &cluster, nil
}

func refusedMajorChange(server *v1.DatabaseServer, current string) *conditions.PreCheckFailure {
	requested := strings.TrimLeft(server.Spec.Version, "0")
	if server.Spec.Version == "" || requested == current ||
		(server.Status.InitialVersionExplicit && requested == strings.TrimLeft(server.Status.InitialVersion, "0")) {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason: v1.ReasonVersionChangeRefused,
		Message: fmt.Sprintf(
			"spec.version requests PostgreSQL %s. The server keeps PostgreSQL %s. "+
				"Remove spec.version or set it to %s. Changing the major requires a separate upgrade",
			server.Spec.Version, current, current,
		),
	}
}

// recordRefusedVersionChange records the Warning event for refused, unless
// standing already reports it. standing is the Ready condition as the last
// reconcile left it, because this one stages over it before the event is
// recorded.
func (r *Reconciler) recordRefusedVersionChange(
	server *components.Server,
	standing *metav1.Condition,
	refused *conditions.PreCheckFailure,
) {
	if refused == nil {
		return
	}
	if standing != nil && standing.Reason == refused.Reason &&
		standing.Message == conditions.BoundMessage(refused.Message) {
		return
	}

	r.EventRecorder.Eventf(
		server.DatabaseServer,
		nil,
		corev1.EventTypeWarning,
		v1.ReasonVersionChangeRefused,
		eventActionUpgrade,
		"%s",
		refused.Message,
	)
}
