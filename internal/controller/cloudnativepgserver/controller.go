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

// Package cloudnativepgserver reconciles each DatabaseServer of a class that names
// the CloudNativePG controller, and leaves every other server alone. The
// controller resolves the server with the settings of its class and its
// release, drives the external CloudNativePG operator through a rendered
// cluster, archives the server to an object storage bucket through the Barman
// Cloud plugin, and publishes the DatabaseServerConfig contract that a
// Database and a PointInTimeRestore consume.
package cloudnativepgserver

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/apikind"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/grace"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "cloudnativepgserver"

// podMonitorKind is the kind of the PodMonitor that the monitoring component
// applies when the cluster serves it.
var podMonitorKind = monitoringv1.SchemeGroupVersion.WithKind(monitoringv1.PodMonitorsKind)

// defaultRetryInterval is the wait for changes no watch reports, such as
// CloudNativePG creating the superuser Secret or another owner freeing a name.
const defaultRetryInterval = 30 * time.Second

// resolvedSpec is everything the pre-checks resolved for one reconcile: the
// values of the server and the archive bucket. Resolving each of them once is
// what keeps the components from re-reading the same objects per method.
type resolvedSpec struct {
	values  components.Resolved
	archive *components.ArchiveStorage
	// archiveLocation is where in object storage the archive of the server is
	// written, rendered from the resolved bucket. status.provider.archive compares
	// intervals by it rather than by the name of the ObjectStorageConfig,
	// which can be edited in place. It is empty when the bucket does not
	// resolve.
	archiveLocation string
	// holdForSuspension says that the archive of a server whose instances are
	// already down did not resolve. The server stays suspended while the
	// controller still checks trust in the published endpoint.
	holdForSuspension bool
	// holdForRecovery says that the spec moved the contract, or moved or
	// removed the archive, that the running recovery depends on. The resolved
	// values then keep what the recovery recorded, and Ready reports why: see
	// preCheck.
	holdForRecovery *conditions.PreCheckFailure
	// holdArchive says that the archive moved under a recovery that still
	// reads it. The archive component then does not reconcile, so the
	// ObjectStore keeps describing the archive the recovery asked for: see
	// recoveryHoldsLocation.
	holdArchive bool
	// contractTaken says why the DatabaseServerConfig that the resolved values
	// name is not this server's to publish, and it is empty when the name is
	// free or the contract is the server's own. The contract component blocks
	// the apply on it and ContractReady reports ContractTaken: see
	// publishedContract.
	contractTaken string
	contract      *v1.DatabaseServerConfig
	// archiveTaken says why the Barman Cloud ObjectStore of the name the
	// server derives is not this server's to write, and it is empty when the
	// name is free or the ObjectStore is the server's own. The cluster then
	// carries no archive plugin, the base backup schedule goes, the contract
	// publishes no point-in-time-recovery capability, a rollback is refused,
	// and ArchiveReady reports ArchiveTaken: see archiveTaken.
	archiveTaken string
	// serviceAccountTaken says why the ServiceAccount of the instance pods is
	// not this server's, and it is empty when the name is free or the account
	// is the server's own. A rollback is refused while it is set: see
	// serviceAccountTaken.
	serviceAccountTaken string
	// clusterTaken says why a CloudNativePG cluster of the name the server
	// derives is not this server's to write, and it is empty when the name is
	// free or the cluster is the server's own. The recovery decides the name,
	// so this is filled in after the recovery and not by preCheck: see
	// clusterTaken.
	clusterTaken string
	// clusterBlocked protects a taken name or a missing database from an empty bootstrap.
	clusterBlocked string
	// contractWithdrawn is why the contract component withdraws the contract.
	// It is clusterTaken, except while a rollback that cut over is unanswered:
	// see contractWithdrawalReason.
	contractWithdrawn string
	ca                *v1.LocalSecretKeyRef
	caExpires         time.Time
	caFailure         *conditions.PreCheckFailure
	caError           error
	// archiveOutage is the stop in the write-ahead log uploads that the server
	// reports on, or nil when it reports on none. It blocks the archive
	// component, it reports ArchiveFailing, and it marks the open archive
	// record: see reportedArchiveOutage.
	archiveOutage *components.ArchiveOutage
	// requested is what the resolved values asked for before
	// keepAppliedStorageSize raised it to the volumes that are there.
	requested components.RequestedStorage
}

// serverComponents are the components of one reconcile, in the order they
// reconcile in. They are named rather than indexed, so a reorder cannot
// silently hand one of them to the wrong caller.
type serverComponents struct {
	cluster    *component.Component
	archive    *component.Component
	contract   *component.Component
	monitoring *component.Component
	// ready are the components that take part in Ready: the cluster, the
	// contract, and the archive of a server that asks for one. Monitoring
	// keeps its own MonitoringReady condition, and an archive the spec does
	// not ask for keeps ArchiveReady, so Ready never reports Disabled.
	// Monitoring stays out whether or not it is enabled, because a PodMonitor
	// observes the server rather than runs it.
	ready []*component.Component
	// clusterData holds what the cluster component read off the cluster that
	// it applied: the PostgreSQL system identifier, which the reconcile
	// mirrors to status, and the parameters that the cluster carries.
	clusterData components.ClusterData
	// archiveDestination is the destination path the archive component applied
	// on its ObjectStore: the bucket URL that holds the archives of this
	// server, prefix included. It is unset when that apply did not happen:
	// see components.ArchiveComponent.
	archiveDestination *concepts.Data[string]
}

// Reconciler runs a PostgreSQL server through the external
// CloudNativePG operator. It renders a CloudNativePG cluster, archives it to
// the bucket that spec.backupStorage names, and publishes a DatabaseServerConfig in
// the namespace of the CR.
type Reconciler struct {
	client.Client
	// APIReader reads without the cache. The server itself and the bucket
	// credentials Secret are both read live: the recovery keys its steps on
	// status.recovery, and the Secret is watched with metadata only.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the component lifecycle events. SetupWithManager
	// sets it from the manager.
	EventRecorder events.EventRecorder
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder

	// RetryInterval overrides the delay for changes no watch reports.
	// Zero uses defaultRetryInterval.
	RetryInterval time.Duration
	// ArchiveWait overrides how long a recovery waits for the archive to hold
	// the write-ahead log of the requested point. Zero means
	// defaultArchiveWait; tests shorten it.
	ArchiveWait time.Duration
	// WAL closes and reads the write-ahead log of the primary instance. Nil
	// means the production implementation over pgx. The tests point it at a
	// fake, because envtest runs no PostgreSQL.
	WAL WriteAheadLog
	// Settings reads what PostgreSQL made of the parameters of the cluster.
	// Nil means the production implementation over pgx. The tests point it
	// at a fake, because envtest runs no PostgreSQL.
	Settings PostgresSettings
	// GracePeriods are the grace periods of the cluster component, which uses
	// the datastore period. The zero value keeps ClusterReady on its progress
	// reason.
	GracePeriods grace.Periods

	// componentClient is the uncached client that the ocf components reconcile
	// through. SetupWithManager builds it. The cached client of the manager
	// must not be used here: the typed Gets of ocf start a cluster-wide Secret
	// informer, which breaks the metadata-only Secret posture of the operator.
	componentClient client.Client
	// restMapper resolves whether the cluster serves the CloudNativePG, Barman
	// Cloud, and PodMonitor kinds. SetupWithManager sets it from the manager.
	restMapper meta.RESTMapper
	// cnpgInstalled and barmanInstalled record whether the cluster served the
	// CloudNativePG cluster kind and the Barman Cloud ObjectStore kind when
	// SetupWithManager ran. The watches on those kinds are registered then or
	// never, so the answers are fixed for the life of the process.
	cnpgInstalled   bool
	barmanInstalled bool
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseservers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseservers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseservers/finalizers,verbs=update
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverclasses,verbs=get;list;watch
// +kubebuilder:rbac:groups=providers.camunda.io,resources=cloudnativepgsettings,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundamanagementreleases;camundareleases,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverconfigs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=objectstorageconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=postgresql.cnpg.io,resources=clusters;scheduledbackups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=postgresql.cnpg.io,resources=backups,verbs=get;list;watch
// +kubebuilder:rbac:groups=barmancloud.cnpg.io,resources=objectstores,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.coreos.com,resources=podmonitors,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=pods,verbs=list
// +kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch

// Reconcile converges a DatabaseServer of a class that this controller
// serves. A server of any other class gets no write, no event, and no
// metrics series. For a served server, it resolves the class, the settings,
// and the initial PostgreSQL major. It saves that choice before provisioning.
// Later reconciles maintain the cluster, archive, contract, and monitoring
// on the confirmed major and report Ready even when an explicit change fails.
//
// Status is written once per reconcile. The components and conditions.Stage
// stage conditions on the in-memory server, and the deferred FlushStatus
// persists them together with the state of status.provider.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
	// Live, not cached. A recovery is a state machine whose marker is
	// status.recovery: each step reads it to tell what the last one did, and
	// the steps create and delete CloudNativePG clusters. A stale read of that
	// marker re-enters a step whose side effect already ran.
	var object v1.DatabaseServer
	if err := r.APIReader.Get(ctx, req.NamespacedName, &object); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.DatabaseServer).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	class, served, err := components.Controller.Served(ctx, r.Client, object.Spec.Class)
	if err != nil || !served {
		return ctrl.Result{}, err
	}

	server, err := components.ReadServer(&object)
	if err != nil {
		return ctrl.Result{}, err
	}
	read := server.DeepCopy()

	recCtx := component.ReconcileContext{
		Client:        r.componentClient,
		Scheme:        r.Scheme,
		EventRecorder: r.EventRecorder,
		Metrics:       r.Metrics,
		APIReader:     r.APIReader,
		Owner:         server.DatabaseServer,
	}
	// Every exit stages ParametersReady, the early ones as not checked.
	var parameters parametersStage
	var publication contractPublication
	defer func() {
		// A failure before publication can still leave clients using an obsolete CA.
		if retainedErr := r.reconcileRetainedContracts(ctx, server, publication); retainedErr != nil {
			result, err = ctrl.Result{}, errors.Join(err, retainedErr)
		}
		preserveTransitionTime(server, read, v1.ConditionReady)
		preserveTransitionTime(server, read, v1.ConditionContractReady)
		parameters.finish(server)
		if writeErr := server.WriteStatus(); writeErr != nil {
			result, err = ctrl.Result{}, errors.Join(err, writeErr)
			return
		}
		result, err = ownerstatus.Flush(ctx, recCtx, result, err)
	}()

	// The contract, the archive, and the monitoring all name the cluster, so
	// it is recorded before anything renders and never derived twice.
	if server.Cluster == "" {
		server.Cluster = server.Name
	}

	// Ready as the last reconcile left it. This one stages over it further
	// down, and the version refusal needs to know whether it already stood.
	standingReady := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady).DeepCopy()

	resolved, err := r.preCheck(ctx, server, class)
	if err != nil {
		withdrawn, err := r.handlePreCheckError(ctx, server, err)
		if err != nil {
			return ctrl.Result{}, err
		}
		if withdrawn {
			return ctrl.Result{RequeueAfter: r.retryInterval()}, nil
		}

		// An unrelated configuration error does not prevent rotation on an existing endpoint.
		publication.held = r.cnpgInstalled
		return ctrl.Result{RequeueAfter: r.heldContractRetry(server)}, nil
	}

	// Only a choice read back from the API can authorize provisioning. A failed
	// flush leaves both the provider and the next choice untouched.
	if read.Status.InitialVersion == "" {
		stageInitialVersion(server, resolved.values.Version, &parameters)

		return ctrl.Result{}, nil
	}

	refusedVersion := refusedMajorChange(server.DatabaseServer, resolved.values.Version)

	// Read once and used twice: the clamp below, and status.Volumes further
	// down. Nothing this reconcile applies creates a claim, so the second
	// reader loses nothing by taking the same answer.
	volumes, err := r.volumeClaims(ctx, server)
	if err != nil {
		return ctrl.Result{}, err
	}

	// Before the recovery below: the cluster a rollback builds carries the
	// volume sizes of the resolved values, and it must not come back smaller
	// than the server it replaces.
	r.keepAppliedStorageSize(server, &resolved, volumes)

	// After the clamp above, so the check sees the cluster that the apply
	// sends. Before the recovery below: the cluster that a rollback builds
	// carries the same parameters, and CloudNativePG refuses the whole cluster
	// for one refused parameter.
	r.settleParameters(ctx, server, &resolved, &parameters)

	// Before the hold below: a suspended server refuses a recovery request,
	// and a request nobody answers holds whoever asked for good.
	recovering, recoveryErr := r.reconcileRecovery(ctx, server, resolved)
	recoveryFailure, recoveryErr := recoveryCAStatus(recoveryErr)
	// While the recovery waits for its CA, the active archive still needs rotated credentials.
	if recoveryErr != nil && recoveryFailure == nil {
		if err := r.handleRecoveryError(ctx, recCtx, server, resolved, &publication, recoveryErr); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: r.retryInterval()}, nil
	}

	if resolved.holdContract(read, server) {
		publication.held = true
		return ctrl.Result{RequeueAfter: r.heldContractRetry(server)}, nil
	}
	suspension := resolved.deferSuspension(server, recovering)

	// The move is decided before the components build, and a reconcile that
	// finds one reads no backups at all: the ObjectStore it is about to apply
	// is what puts the archive in the new place, and every backup that exists
	// now began before that. The archive component blocks on a nil start and
	// still applies the ObjectStore, which is registered ahead of the guard.
	//
	// A held archive has moved nowhere. Nothing applies the location the spec
	// resolves to now, so it is decided again on the reconcile after the hold
	// lifts, against the location that is applied by then.
	moved := !resolved.holdArchive && archiveMoved(server, resolved.archiveLocation)

	var archiveStart *metav1.Time
	if !moved {
		archiveStart, err = r.archiveStart(
			ctx, server, resolved.values,
			archiveBoundary(server, resolved.values),
		)
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	pods, err := r.firstBackupPods(ctx, server, resolved)
	if err != nil {
		return ctrl.Result{}, err
	}

	// After the recovery, because the recovery is what moves status.provider.cluster:
	// it moves onto the cluster it built at the cutover, and back onto the
	// previous one when it abandons that cluster. The name every component
	// below renders is the name that has to be free, so the read is here and
	// not in preCheck.
	//
	// It is the last read before the apply. Between the two, an object of that
	// name that goes is built again by the apply, which is what the guard on a
	// rollback that cut over exists to stop, so nothing that reads the API
	// server belongs in between.
	derived, err := r.clusterForApply(ctx, server, &resolved)
	if err != nil {
		if retry := reportPreCheckFailure(server, err); retry != nil {
			return ctrl.Result{}, retry
		}
		return ctrl.Result{RequeueAfter: r.retryInterval()}, nil
	}
	resolved.clusterTaken = derived.taken
	resolved.clusterBlocked = clusterGuardReason(server, derived)
	resolved.contractWithdrawn = contractWithdrawalReason(server, derived)
	resolved.archiveOutage = reportedArchiveOutage(derived.outage, resolved.values)
	resolved.values.FirstBackup = firstBackupState(derived.cluster, pods)

	render := resolved
	render.values.Version = cmp.Or(derived.imageTag, resolved.values.Version)
	built, err := r.buildComponents(server, render, archiveStart)
	if err != nil {
		return ctrl.Result{}, err
	}
	resolved.restartClusterGrace(server)

	recCtx.Client = checkedClient{Client: recCtx.Client, cluster: derived.cluster, contract: resolved.contract}
	clusterErr := built.cluster.Reconcile(ctx, recCtx)
	reconcileErr := errors.Join(recoveryErr, resolved.caError, clusterErr)
	if err := r.recordAppliedIdentity(ctx, server, derived.cluster, built.clusterData, clusterErr); err != nil {
		if err := errors.Join(reconcileErr, reportPreCheckFailure(server, err)); err != nil {
			return ctrl.Result{}, err
		}

		return ctrl.Result{RequeueAfter: r.retryInterval()}, nil
	}
	reconcileErr = errors.Join(reconcileErr, reconcileComponents(ctx, recCtx, built.afterCluster(resolved.holdArchive)))

	// Recording an archive move also persists the component conditions.
	stageCAFailure(server, resolved.caFailure)
	preserveTransitionTime(server, read, v1.ConditionContractReady)
	publication = resolved.publication(server)

	// The clock is read here, after the ObjectStore of the new location is
	// applied. A backup that began while the old one still stood therefore
	// began before the boundary, whatever its start says.
	//
	// A held archive writes no history at all. Every record names where its
	// objects are, and the location the spec resolves to now is nowhere the
	// server has written.
	//
	// A taken cluster writes none either. The archive of that name belongs to
	// whoever holds the cluster, and its base backups carry the label this
	// read counts by, so a record here calls somebody else's archive an
	// archive of this server.
	//
	// A taken ObjectStore writes none for the same reason. The server takes
	// the archive off the cluster while that name is held, so nothing of this
	// server reaches the bucket that a record here names.
	if resolved.canRecordArchive() {
		now := metav1.Now()
		advanceArchiveFloor(server, resolved.values, now)
		reconcileArchiveHistory(
			server, resolved.values, built.archive, archiveStart,
			resolved.archiveLocation, moved, built.archiveDestination.IsSet(), now,
		)
		// A move takes its time from this pass. A later pass that does not
		// find it takes a later time, and leaves out a base backup that began
		// in between. So the archive status of the move is recorded at once,
		// with the conditions of this pass, which say what that archive holds.
		if err := r.recordArchiveMove(ctx, read, server); err != nil {
			return ctrl.Result{}, err
		}
		markArchiveOutage(server, resolved.archiveOutage)
	}

	server.Volumes = volumes.all()

	// Before the aggregate below, which reads the component conditions off
	// the server. A taken name goes last: an ObjectStore that
	// belongs to somebody else takes the archive off the cluster, so there are
	// no uploads of this server to report on.
	stageArchiveOutage(server, resolved.archiveOutage)
	stageTakenNames(server, resolved)

	// After the cluster component reconciled: PostgreSQL is read only on a
	// cluster that is up. ParametersReady takes no part in Ready.
	look := r.lookAtParameters(ctx, server, resolved, built.cluster)
	parametersPending := parameters.stage(server, resolved.values, built.clusterData.Applied, look)

	conditions.Stage(server, conditions.Aggregate(server, built.ready...))

	// A taken name, a refusal, and a hold are the reasons the reader acts
	// on, so each wins over whatever the components report. The hold goes
	// last: a rollback that nobody answers holds whoever asked for good, while
	// a refused version leaves a server that runs.
	stageReadyFailure(server, suspension)
	stageReadyFailure(server, recoveryFailure)
	stageReadyFailure(server, resolved.caFailure)
	stageReadyFailure(server, takenFailure(resolved))
	r.recordRefusedVersionChange(server, standingReady, refusedVersion)
	stageReadyFailure(server, refusedVersion)
	stageReadyFailure(server, resolved.holdForRecovery)

	if reconcileErr != nil {
		return ctrl.Result{}, reconcileErr
	}

	return ctrl.Result{
		RequeueAfter: r.requeueAfter(server, resolved, derived, recovering, parametersPending, built.cluster),
	}, nil
}

// handlePreCheckError stages the failure and reports whether it withdrew a foreign endpoint.
func (r *Reconciler) handlePreCheckError(
	ctx context.Context,
	server *components.Server,
	err error,
) (bool, error) {
	if retry := reportPreCheckFailure(server, err); retry != nil {
		return false, retry
	}
	var endpoint *foreignEndpoint
	if !errors.As(err, &endpoint) {
		return false, nil
	}
	if err := r.withdrawForeignEndpoint(ctx, server, endpoint); err != nil {
		return false, err
	}

	return true, nil
}

// handleRecoveryError keeps trust current when recovery stops the normal component apply.
func (r *Reconciler) handleRecoveryError(
	ctx context.Context,
	recCtx component.ReconcileContext,
	server *components.Server,
	resolved resolvedSpec,
	publication *contractPublication,
	err error,
) error {
	if retry := reportPreCheckFailure(server, err); retry != nil {
		return retry
	}
	if errors.Is(err, errMissingRecoveryContract) {
		stageCAFailure(server, errMissingRecoveryContract)
		err = r.restoreOriginalContract(ctx, recCtx, server, resolved)
		if retry := reportPreCheckFailure(server, err); retry != nil {
			return retry
		}
		var failure *conditions.PreCheckFailure
		if errors.As(err, &failure) {
			stageCAFailure(server, failure)
		}
	} else {
		// The original cluster can lose its owner watch while the replacement still needs CA rotation.
		publication.held = true
	}

	return nil
}

func (s resolvedSpec) restartClusterGrace(server *components.Server) {
	// A cluster whose name was held gets the whole grace period once its name
	// is free. Otherwise the transition time of the held period ends it at once.
	if s.clusterTaken == "" {
		grace.Restart(server, v1.ConditionClusterReady, v1.ReasonClusterTaken)
	}
}

func (s resolvedSpec) canRecordArchive() bool {
	return !s.holdArchive && !s.clusterOrArchiveTaken()
}

func (s resolvedSpec) clusterOrArchiveTaken() bool {
	return s.clusterTaken != "" || s.archiveTaken != ""
}

func (s resolvedSpec) publication(server *components.Server) contractPublication {
	// Even if a quota blocks the new name, the previous contract can use the verified CA.
	result := contractPublication{
		renewRetained:   s.contractTaken != "" || s.ca != nil,
		archiveDisabled: !components.Archiving(s.values) || s.archiveTaken != "",
	}
	if s.caError != nil {
		result.caFailure = s.caFailure
	}
	// An archive or monitoring error does not undo a successful contract rename.
	if s.ca != nil && meta.IsStatusConditionTrue(server.Status.Conditions, v1.ConditionContractReady) {
		result.name = s.values.DatabaseServerConfig
	}
	return result
}

// afterCluster returns the components that depend on the cluster identity. It leaves
// the archive out while the server holds it: the ObjectStore is one object,
// and rewriting it while a recovery reads the archive it describes points the
// cluster that is recovering somewhere that archive is not.
//
// A cluster that another owner holds is not a reason to leave a component out.
// The contract, the base backup schedule, and the PodMonitor all name the
// cluster of that name, and the ones the server applied before it lost the
// cluster are still there. They withdraw them while the name is held, the
// contract outside a cut-over rollback, and withdrawing takes a reconcile.
func (c serverComponents) afterCluster(holdArchive bool) []*component.Component {
	if !holdArchive {
		return []*component.Component{c.archive, c.contract, c.monitoring}
	}

	return []*component.Component{c.contract, c.monitoring}
}

// buildComponents builds the four components in dependency order: cluster,
// archive, contract, monitoring, and records which of them take part in Ready.
// components.Archiving decides both the gate of the archive component and its
// part in Ready, so the two can never disagree.
func (r *Reconciler) buildComponents(
	server *components.Server,
	resolved resolvedSpec,
	archiveStart *metav1.Time,
) (serverComponents, error) {
	values := resolved.values
	var built serverComponents

	cluster, clusterData, err := components.ClusterComponent(
		server, values, resolved.requested, resolved.archive, resolved.archiveTaken,
		resolved.clusterBlocked, r.GracePeriods.Datastore,
	)
	if err != nil {
		return built, fmt.Errorf("building cluster component: %w", err)
	}
	built.cluster = cluster
	built.clusterData = clusterData

	archive, destination, err := components.ArchiveComponent(
		server, values, resolved.archive, archiveStart, resolved.archiveOutage,
		resolved.clusterTaken, resolved.archiveTaken,
	)
	if err != nil {
		return built, fmt.Errorf("building archive component: %w", err)
	}
	built.archive = archive
	built.archiveDestination = destination

	state := components.ContractState{
		CA:        resolved.ca,
		Withdrawn: resolved.contractWithdrawn, Taken: resolved.contractTaken, ArchiveTaken: resolved.archiveTaken,
	}
	if resolved.caFailure != nil {
		state.Held = resolved.contract
	}
	built.contract, err = components.ContractComponent(server, values, state)
	if err != nil {
		return built, fmt.Errorf("building contract component: %w", err)
	}

	podMonitorServed, err := apikind.Served(r.restMapper, podMonitorKind)
	if err != nil {
		return built, err
	}

	built.monitoring, err = components.MonitoringComponent(
		server, values, podMonitorServed, resolved.clusterTaken,
	)
	if err != nil {
		return built, fmt.Errorf("building monitoring component: %w", err)
	}

	built.ready = []*component.Component{built.cluster, built.contract}
	if components.Archiving(values) {
		built.ready = append(built.ready, built.archive)
	}

	return built, nil
}

// reconcileComponents reconciles comps in order. It continues past a failing
// component, so one failure does not stall the rest, and returns the first
// error.
func reconcileComponents(ctx context.Context, recCtx component.ReconcileContext, comps []*component.Component) error {
	var firstErr error
	for _, comp := range comps {
		if err := comp.Reconcile(ctx, recCtx); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}

// Removing an unrelated Secret that blocked a public copy does not trigger a watch.
func (r *Reconciler) heldContractRetry(server *components.Server) time.Duration {
	contract := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionContractReady)
	if r.cnpgInstalled && (cutOver(server) || contract != nil) {
		return r.retryInterval()
	}
	return 0
}

// requeueAfter returns the shortest wait this reconcile asks for, or zero when
// it asks for none.
func (r *Reconciler) requeueAfter(
	server *components.Server,
	resolved resolvedSpec,
	derived derivedCluster,
	recovering bool,
	parametersPending bool,
	cluster *component.Component,
) time.Duration {
	var waits []time.Duration
	// An expired chain does not produce a Secret event.
	if !resolved.caExpires.IsZero() {
		waits = append(waits, max(time.Second, time.Until(resolved.caExpires)))
	}

	// No watch reports the superuser Secret that CloudNativePG creates.
	// A running recovery waits on that same Secret, one cluster further on.
	// The manager's pod cache also excludes the instance pods, so it cannot
	// report when Barman starts on the primary.
	//
	// Nothing reports that a taken cluster name became free either, for the
	// same reason: the object of that name belongs to somebody else, so no
	// watch of this controller carries its deletion. ContractReady is True
	// while the name is held, because the component withdrew the contract on
	// purpose, so that test cannot stand in for this one. A taken ObjectStore
	// name asks for a look of its own for the same reason: the object belongs
	// to somebody else, and its deletion reaches no watch of this controller
	// either.
	//
	// Each of these repeats: nothing carries the moment the thing it waits for
	// arrives, so the look runs again until it does.
	if recovering || resolved.values.FirstBackup == components.FirstBackupWaiting ||
		resolved.clusterOrArchiveTaken() ||
		!meta.IsStatusConditionTrue(server.Status.Conditions, v1.ConditionContractReady) {
		waits = append(waits, r.retryInterval())
	}

	// Parameters that PostgreSQL has not confirmed yet ask for another look.
	// CloudNativePG writes them to the configuration files of PostgreSQL after
	// the apply, and nothing that this controller watches reports that write
	// or a read of PostgreSQL that failed.
	if parametersPending {
		waits = append(waits, r.retryInterval())
	}

	// Failing write-ahead log uploads ask for one look, when the grace period
	// of the outage ends. CloudNativePG writes that condition once and leaves
	// it, so nothing carries that moment either. Uploads that run again before
	// it comes rewrite the condition on the cluster, which this controller
	// owns, so that arrives on a watch and needs no look of its own.
	if wait := pendingArchiveOutageWait(derived.outage, resolved.values, time.Now()); wait > 0 {
		waits = append(waits, wait)
	}

	if wait, ok := grace.Remaining(server, cluster); ok {
		waits = append(waits, wait)
	}

	if len(waits) == 0 {
		return 0
	}

	return slices.Min(waits)
}

// retryInterval returns the configured wait for changes no watch reports.
func (r *Reconciler) retryInterval() time.Duration {
	if r.RetryInterval > 0 {
		return r.RetryInterval
	}

	return defaultRetryInterval
}

// SetupWithManager registers the controller and its watches with mgr.
//
// The CloudNativePG and Barman Cloud watches are registered only when the
// cluster serves those kinds. An informer on a kind that the API server does
// not serve fails the cache sync and stops the manager, and the operator must
// start on a cluster that runs no PostgreSQL of its own. Without them the
// controller still runs and reports CNPGNotInstalled or
// BarmanPluginNotInstalled. The decision is made once: install the missing
// operator, then restart this one.
// A discovery failure that does not say the kind is absent fails the setup.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.EventRecorder == nil {
		r.EventRecorder = mgr.GetEventRecorder(controllerName)
	}
	if r.Metrics == nil {
		r.Metrics = observability.Recorder(controllerName)
	}
	r.restMapper = mgr.GetRESTMapper()
	cnpgInstalled, err := apikind.Served(r.restMapper, cnpgv1.SchemeGroupVersion.WithKind("Cluster"))
	if err != nil {
		return err
	}
	r.cnpgInstalled = cnpgInstalled

	barmanInstalled, err := apikind.Served(r.restMapper, barmanobjectstore.GroupVersion.WithKind("ObjectStore"))
	if err != nil {
		return err
	}
	r.barmanInstalled = barmanInstalled

	if r.componentClient == nil {
		// Uncached: see the componentClient field doc.
		componentClient, err := client.New(mgr.GetConfig(), client.Options{
			Scheme: mgr.GetScheme(),
			Mapper: mgr.GetRESTMapper(),
		})
		if err != nil {
			return fmt.Errorf("building the component client: %w", err)
		}
		r.componentClient = componentClient
	}

	return r.watches(mgr)
}

// recordStatus writes the status that server changed since before at once,
// through ownerstatus.Record. before is a copy of server that the caller made
// before it changed the state.
func (r *Reconciler) recordStatus(ctx context.Context, before, server *components.Server) error {
	if err := before.WriteStatus(); err != nil {
		return err
	}
	if err := server.WriteStatus(); err != nil {
		return err
	}

	return ownerstatus.Record(ctx, r.Client, r.APIReader, before.DatabaseServer, server.DatabaseServer)
}
