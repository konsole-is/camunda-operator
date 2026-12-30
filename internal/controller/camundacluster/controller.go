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

// Package camundacluster reconciles the CamundaCluster CR. The controller
// resolves every reference, mirrors the Secrets that live outside the cluster
// namespace, converges one ocf component per process, and manages the broker
// volumes.
package camundacluster

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/disruptionbudgets"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
	"github.com/konsole-is/camunda-operator/pkg/grace"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "camundacluster"

// eventReasonPaused is recorded on every reconcile of a cluster with
// spec.pause set. Nothing else happens on such a reconcile.
const eventReasonPaused = "Paused"

// eventActionReconcile is the action of the events that the controller records
// about the reconcile of the cluster itself.
const eventActionReconcile = "Reconcile"

// CamundaClusterReconciler turns a CamundaCluster into the workloads of a
// Camunda orchestration cluster: the broker StatefulSet, one Deployment per
// standalone process, their Services, the admin Secret of a basic-auth
// cluster, and the copies of referenced Secrets from other namespaces.
type CamundaClusterReconciler struct {
	client.Client
	// APIReader reads without the cache. Secrets are watched metadata-only,
	// so their data and every referenced CR are read live, and so is the
	// cluster itself: the reconcile reports from the status it wrote last,
	// and an informer copy that lags that write makes the next status write
	// conflict. A status write that conflicts writes nothing, so a staged
	// pre-check failure is dropped. The refusal memo keeps the Warning from
	// repeating either way; the live read keeps the condition from dropping.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the component lifecycle events and the events of
	// this controller. SetupWithManager sets it from the manager when it is
	// nil.
	EventRecorder events.EventRecorder
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder
	// ClaimNamespace holds the storage claim Leases of every cluster. One
	// namespace for all of them, so two clusters in two namespaces that
	// resolve one backend meet on one Lease. SetupWithManager refuses an
	// empty value.
	ClaimNamespace string

	// componentClient is the uncached client that the ocf components
	// reconcile through. The cached client of the manager must not be used
	// here: the typed Gets of ocf start a cluster-wide Secret informer,
	// which breaks the metadata-only Secret posture of the operator.
	// SetupWithManager sets it when it is nil.
	componentClient client.Client
	// restMapper resolves whether the cluster serves the ServiceMonitor
	// kind. SetupWithManager sets it from the manager.
	restMapper meta.RESTMapper
	// RetryInterval overrides how long the controller waits on something no
	// watch reports. Zero means defaultRetryInterval; tests shorten it.
	RetryInterval time.Duration
	// RESTEndpoint overrides where the user API of a cluster is called
	// during a password rotation. Nil means components.RESTEndpoint; tests
	// point it at a fake.
	RESTEndpoint func(cluster *v1.CamundaCluster, e components.Effective) string
	// GracePeriods are the grace periods of the process components. The
	// processes use the workload period. The zero value keeps every process
	// on its progress reason.
	GracePeriods grace.Periods

	// refusals remembers the version refusal that the controller recorded
	// for each cluster, so it records the Warning once and not once per
	// reconcile.
	refusals refusalMemo

	// budgets records an event when a PodDisruptionBudget of another owner
	// takes the place of one of this controller.
	budgets disruptionbudgets.Reporter
}

// concurrentReconciles bounds the parallel reconciles. A rotation and an
// admin profile update are synchronous HTTP calls against the gateway of one
// cluster, and adminhttp bounds a call at 30 seconds. One black-holed
// gateway must not hold the only worker and delay every other cluster.
const concurrentReconciles = 4

// defaultRetryInterval is how long the controller waits before it looks again
// at an unwatched dependency, such as a pre-existing ServiceAccount.
const defaultRetryInterval = 30 * time.Second

// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaclusters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaclusters/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaclusters/finalizers,verbs=update
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaclusterpresets,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundareleases,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaplatformconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=objectstorageconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch;patch
// +kubebuilder:rbac:groups="",resources=pods,verbs=list
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=list
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=replicasets,verbs=get;list;watch
// +kubebuilder:rbac:groups=monitoring.coreos.com,resources=servicemonitors,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=policy,resources=poddisruptionbudgets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=coordination.k8s.io,resources=leases,verbs=get;list;watch;create;update;patch;delete

// Reconcile converges a CamundaCluster. A paused cluster that is not being
// deleted records one Paused event and writes nothing else, status included.
//
// Ready is True only when every component the cluster needs is True, and its
// reason otherwise comes from conditions.Aggregate. A cluster with a
// suspension hold reports SuspensionHeld instead. Otherwise, a cluster whose
// backend another cluster holds reports StorageAlreadyAttached, and a cluster
// that holds the backend reports WaitingForHandover while pods of another
// cluster, or a writer for another cluster, still write it.
func (r *CamundaClusterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
	var cluster v1.CamundaCluster
	if err := r.APIReader.Get(ctx, req.NamespacedName, &cluster); err != nil {
		if apierrors.IsNotFound(err) {
			r.refusals.forget(req.NamespacedName)
			r.budgets.Forget(req.NamespacedName)
			observability.Forget(r.Metrics, new(v1.CamundaCluster).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	// A deleted cluster gives its backends back, paused or not: its workloads
	// go with the owner references, and a claim it kept would park every later
	// cluster on that backend.
	if !cluster.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, r.finalizeStorageClaims(ctx, &cluster)
	}

	if cluster.Spec.Pause {
		r.EventRecorder.Eventf(
			&cluster,
			nil,
			corev1.EventTypeNormal,
			eventReasonPaused,
			eventActionReconcile,
			"Reconcile paused by spec.pause",
		)
		return ctrl.Result{}, nil
	}

	// The finalizer must exist before the first claim, which the pre-check
	// takes below. A paused cluster is written by nothing, so it takes no
	// claim either.
	stop, err := r.addClaimFinalizer(ctx, &cluster)
	if stop || err != nil {
		return ctrl.Result{}, err
	}

	rec := component.ReconcileContext{
		Client:        r.componentClient,
		Scheme:        r.Scheme,
		EventRecorder: r.EventRecorder,
		Metrics:       r.Metrics,
		APIReader:     r.APIReader,
		Owner:         &cluster,
	}
	defer func() {
		result, err = ownerstatus.Flush(ctx, rec, result, err)
	}()

	in, mirrors, err := r.preCheck(ctx, &cluster)
	var failure *conditions.PreCheckFailure
	if errors.As(err, &failure) {
		wait, failErr := r.reportFailedPreCheck(ctx, &cluster, in, failure)
		if failErr != nil {
			return ctrl.Result{}, failErr
		}

		// Only an unwatched failure needs a timer; everything else the
		// pre-checks resolve re-enqueues through a watch. A claim held back
		// asks for one of its own, see releaseWait.
		var unwatched *conditions.UnwatchedPreCheckFailure
		if errors.As(err, &unwatched) {
			wait = r.retryInterval()
		}

		return ctrl.Result{RequeueAfter: wait}, nil
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	// A cluster that does not write its backend alone renders suspended: every
	// workload at zero and the volumes kept.
	// The suspension also idles the admin rotation and clears the management
	// binding, as a user suspension does.
	if claimSuspends(in.Storage) {
		in.Effective.Suspend = true
	}

	storage, err := r.readBrokerStorage(ctx, &cluster)
	if err != nil {
		return ctrl.Result{}, err
	}

	if err := r.stampBrokerVersion(ctx, storage); err != nil {
		return ctrl.Result{}, err
	}

	if err := r.consumeDowngradeSanction(ctx, &cluster, in, storage); err != nil {
		return ctrl.Result{}, err
	}

	// A refused version change re-enqueues through the watches on the
	// cluster, the preset, and the owned StatefulSet, so no timer is needed.
	if failure := refuseVersionChange(&cluster, in, storage); failure != nil {
		if !in.Effective.Suspend {
			refused := conditions.Failed(&cluster, failure)
			r.recordRefusedVersion(&cluster, refused)
			conditions.Stage(&cluster, refused)

			// A refused cluster keeps running on the version and the backend
			// it has, and it applies nothing. The backend its pods write is
			// the one it keeps: a claim it took on this pass and renders on
			// nothing goes back, so a cluster that repointed into the refusal
			// blocks no one on a backend it never writes.
			wait, releaseErr := r.releaseRefusedWait(ctx, &cluster, in.Storage.Claim)

			return ctrl.Result{RequeueAfter: wait}, releaseErr
		}

		// A suspended cluster must stop, refused or not, whether the claim or
		// the user suspends it: its brokers write the backend it left, which
		// the next cluster can claim, and a user who set spec.suspend asked
		// for zero. The guard reads its baseline from the applied StatefulSet,
		// so the suspended render carries the running version, with no pinned
		// image over it, and the refusal stands when the cluster resumes.
		in.Effective.Version = storage.runningVersion()
		in.Images = nil
	}
	// Only a reconcile that reached the check and did not report a refusal
	// drops the cluster out of the memo, so a refusal that comes back, or one
	// that a parked cluster meets on release, is recorded again. An earlier
	// return leaves the memo as it is: the refusal may still stand, and the
	// staged Ready condition cannot tell, because a flush that conflicts drops
	// it.
	r.refusals.forget(req.NamespacedName)

	in.AppliedVolumeClaim = storage.appliedVolumeClaim()

	if err := r.growBrokerClaims(ctx, storage, in.Effective.StorageSize()); err != nil {
		return ctrl.Result{}, err
	}
	r.recordIgnoredShrink(&cluster, storage, in.Effective.StorageSize())
	r.recordIgnoredClassChange(&cluster, storage, in.Effective.StorageClassName())
	r.recordUnplaceableReplicas(&cluster, in)

	// Read before the credential: a rotation sets the new password in the
	// cluster, and a failed list after it leaves the old one in the Secret.
	in.OtherBudgets, err = disruptionbudgets.Others(ctx, r.APIReader, &cluster)
	if err != nil {
		return ctrl.Result{}, err
	}

	cred, err := r.resolveAdminCredential(ctx, &cluster, in, storage)
	if err != nil {
		return ctrl.Result{}, err
	}
	in.AdminPasswordHash = components.PasswordHash(cred.published)
	in.GracePeriod = r.GracePeriods.Workload

	built, err := r.buildComponents(&cluster, in, mirrors, cred)
	if err != nil {
		return ctrl.Result{}, err
	}
	r.budgets.Report(r.EventRecorder, &cluster, built.budgetYields)

	// Read before the components stage their own conditions: stageFailure
	// needs the AdminSecretReady that the server holds, not the healthy one
	// that the Secret component is about to write over it.
	priorAdminSecret := meta.FindStatusCondition(cluster.Status.Conditions, v1.ConditionAdminSecretReady).
		DeepCopy()

	failed, reconcileErr := reconcileComponents(ctx, rec, built.all)

	cred.stageFailure(&cluster, priorAdminSecret)
	stageReady(&cluster, in, built.ready, reconcileErr)
	cluster.Status.Volumes = storage.volumes()
	// A refused apply leaves the processes on what they run.
	if !built.anyFailed(failed, components.ManagementComponents(in.Effective)...) {
		cluster.Status.Management = managementBinding(&cluster, in)
	}
	cluster.Status.Gateway = gatewayBinding(&cluster, in)
	// The routes describe Services, which outlive a suspension, so they
	// stand while the two bindings are cleared.
	cluster.Status.Endpoints = components.Endpoints(&cluster, in.Effective)
	// The accounts outlive a suspension, so they stand while the management
	// binding and the gateway binding are cleared.
	cluster.Status.ServiceAccountName = components.PodServiceAccountName(in)
	cluster.Status.ConnectorsServiceAccountName = components.PodConnectorsServiceAccountName(in)
	// A rejected apply leaves the connectors on the version they run.
	if !built.anyFailed(failed, components.ComponentConnectors) {
		cluster.Status.ConnectorsVersion = in.Effective.ConnectorsVersion()
	}
	cred.recordRotation(&cluster)

	if reconcileErr != nil {
		return ctrl.Result{}, reconcileErr
	}

	// The backends this cluster left go back only now, after the apply that
	// stopped writing them. A release before it would leave the old
	// StatefulSet recreating pods into a backend another cluster may take.
	wait, releaseErr := r.releaseWait(ctx, &cluster, in.Storage.Claim)
	if releaseErr != nil {
		return ctrl.Result{}, releaseErr
	}

	// A failed rotation looks again on a timer, because no watch fires when the
	// user API recovers or accepts the credentials again. A cluster the claim
	// suspends looks again for the holder of its backend, or for the pods of
	// another cluster on it, which nothing watches either. A released writer
	// Lease wakes it through enqueueWaitingForHandover.
	if cred.failure != nil || claimSuspends(in.Storage) {
		wait = r.retryInterval()
	}

	if graceWait, ok := grace.Remaining(&cluster, built.all...); ok {
		wait = grace.Sooner(wait, graceWait)
	}

	return ctrl.Result{RequeueAfter: wait}, nil
}

// stageReady stages Ready after an apply of the components: the hold on the
// cluster or on its backend when there is one, and otherwise the aggregate of
// the components in ready. reconcileErr is the error of the apply, or nil.
func stageReady(
	cluster *v1.CamundaCluster,
	in components.Input,
	ready []*component.Component,
	reconcileErr error,
) {
	// The claim reason is the gate that Suspended reports to extensions and
	// backups, so it stays while the apply fails. The message carries the
	// error, and the component conditions carry the state of each workload.
	switch {
	case len(cluster.SuspensionHolds()) > 0:
		conditions.Stage(cluster, suspensionHeld(cluster, reconcileErr))
	case in.Storage.Holder != nil:
		conditions.Stage(cluster, storageHeld(cluster, in.Storage.Holder, reconcileErr))
	case in.Storage.Handover != nil:
		conditions.Stage(cluster, storageHandover(cluster, in.Storage.Handover, reconcileErr))
	default:
		conditions.Stage(cluster, conditions.Aggregate(cluster, ready...))
	}
}

// reportFailedPreCheck stages the failure of a pre-check on Ready, holds at
// zero the workloads that a suspension stopped, and gives back the backends
// that no pod of this cluster writes any more. It returns how long to wait
// before the next pass, which a claim held back earns.
//
// A pass whose claim step did not run, which in.Storage.Claim says, keeps the
// backend its pods write and gives back what no pod and no workload of the
// cluster carries; a cluster with no pod keeps everything, because a failed
// reference tells nothing about the backend it writes, see releaseStaleWait.
func (r *CamundaClusterReconciler) reportFailedPreCheck(
	ctx context.Context,
	cluster *v1.CamundaCluster,
	in components.Input,
	failure *conditions.PreCheckFailure,
) (time.Duration, error) {
	// A running cluster keeps its workloads while its pre-check fails: they run
	// on the configuration of the last pass, and the storage claim keeps its
	// backend for it. Ready reports the failure.
	//
	// spec.suspend is the exception. It is the instruction of the user, and the
	// suspended render is what a failed pre-check skips, so the workloads stop
	// here instead, see suspendExplicitly.
	stopped, suspendErr := r.suspendExplicitly(ctx, cluster)
	if cluster.SuspendRequested() {
		if stopped && suspendErr == nil {
			failure.Message += suspendNote
		}
	} else {
		// The suspension ended while the check still fails. Nothing renders
		// here, so the workloads it stopped stay at zero.
		kept, keptErr := r.keepAtZero(ctx, cluster)
		suspendErr = errors.Join(suspendErr, keptErr)
		if kept && keptErr == nil {
			failure.Message += keptAtZeroNote
		}
	}
	// Only the process that serves them going quiet clears them: a workload
	// whose stop was refused still answers, see endpointsStopped.
	if endpointsStopped(cluster) {
		cluster.Status.Management = nil
		cluster.Status.Gateway = nil
	}
	conditions.Stage(cluster, conditions.Failed(cluster, failure))
	if suspendErr != nil {
		return 0, suspendErr
	}

	// A check that failed before the claim step knows no backend of this
	// cluster, which in.Storage.Claim says. The pods say it instead: the
	// backend they write is kept, and a backend the cluster left goes back
	// once nothing of it writes there, so a broken reference does not block
	// that backend until it is fixed.
	if in.Storage.Claim == "" {
		return r.releaseStaleWait(ctx, cluster)
	}

	// A cluster whose check fails keeps the backend it writes, because the
	// workloads it had keep writing it. The pod gate holds that claim and
	// gives back the ones no pod of this cluster carries any more, which is how
	// a cluster that moved frees the backend it left.
	return r.releaseWait(ctx, cluster, in.Storage.Claim)
}

// releaseWait gives back the backends that this cluster no longer writes and
// returns how long to wait before the next pass. Nothing reports the end of a
// pod drain, so a claim held back asks for the retry interval, and everything
// else asks for no timer of its own.
//
// keep is the claim of the backend the cluster writes now, and it is required:
// a caller that has none knows of no backend to keep, and the deletion path
// gives every claim back through finalizeStorageClaims.
func (r *CamundaClusterReconciler) releaseWait(
	ctx context.Context,
	cluster *v1.CamundaCluster,
	keep string,
) (time.Duration, error) {
	if keep == "" {
		return 0, errors.New("releasing the storage claims of a cluster needs the one it keeps")
	}

	heldBack, err := r.releaseLeftBackends(ctx, cluster, keep)
	if err != nil || len(heldBack) == 0 {
		return 0, err
	}

	return r.retryInterval(), nil
}

// releaseRefusedWait gives back the storage claims of a cluster whose
// version change was refused, and returns the wait for the ones held back. Such a
// cluster applies nothing, so the claim it took on this pass, taken, is not
// the backend it writes. It keeps the claim its pods carry when they carry
// one, and taken goes back with every other claim no pod of it writes, so a
// cluster that repointed into the refusal blocks no one. A cluster with no pod
// keeps taken, because a backend of a running cluster must not be freed over
// a refusal.
func (r *CamundaClusterReconciler) releaseRefusedWait(
	ctx context.Context,
	cluster *v1.CamundaCluster,
	taken string,
) (time.Duration, error) {
	own, err := components.ClaimsOnOwnPods(ctx, r.APIReader, cluster.Namespace, cluster.UID, nil)
	if err != nil {
		return 0, err
	}
	keep := taken
	if len(own) > 0 && !own.Carries(taken) {
		keep = slices.Sorted(maps.Keys(own))[0]
	}

	return r.releaseWait(ctx, cluster, keep)
}

// releaseStaleWait gives back the storage claims of a cluster whose pass
// named no backend, and returns the wait for the ones held back. The pods
// name the backend instead: the cluster keeps the claim they carry and gives
// back every other claim no pod and no workload of it carries. A cluster
// with no pod releases nothing, because giving its backend away at once would
// let a waiting cluster take it over a reference that says nothing about it.
func (r *CamundaClusterReconciler) releaseStaleWait(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) (time.Duration, error) {
	own, err := components.ClaimsOnOwnPods(ctx, r.APIReader, cluster.Namespace, cluster.UID, nil)
	if err != nil || len(own) == 0 {
		return 0, err
	}

	return r.releaseWait(ctx, cluster, slices.Sorted(maps.Keys(own))[0])
}

// retryInterval returns the wait before an unwatched dependency is looked at
// again.
func (r *CamundaClusterReconciler) retryInterval() time.Duration {
	if r.RetryInterval > 0 {
		return r.RetryInterval
	}

	return defaultRetryInterval
}

// clusterComponents are the components of one cluster: all of them are
// reconciled in order, and the ready ones make up Ready.
type clusterComponents struct {
	all          []*component.Component
	ready        []*component.Component
	processes    map[string]*component.Component
	budgetYields []disruptionbudget.Yield
}

// anyFailed reports whether the process component of one of names is in
// failed.
func (c clusterComponents) anyFailed(failed map[*component.Component]bool, names ...string) bool {
	for _, name := range names {
		if failed[c.processes[name]] {
			return true
		}
	}

	return false
}

// buildComponents builds every component of the cluster in reconcile order:
// the admin Secret, the mirrored Secrets, then one component per process.
// Every component is always built, so a switch of the authentication method,
// a reference that went away, or a topology change deletes what is no longer
// needed through its gate. Only the admin Secret of a basic-auth cluster, the
// mirrored Secrets when a referenced Secret lives outside the cluster
// namespace, and the enabled processes take part in Ready, so Ready never
// reports Disabled. The admin credential comes from resolveAdminCredential:
// the password stays stable after creation, a delete of the Secret replaces
// it, and spec.auth.basic.passwordRotation rotates it through the user API.
func (r *CamundaClusterReconciler) buildComponents(
	cluster *v1.CamundaCluster,
	in components.Input,
	mirrors mirroredSecrets,
	cred adminCredential,
) (clusterComponents, error) {
	var comps clusterComponents
	add := func(comp *component.Component, ready bool) {
		comps.all = append(comps.all, comp)
		if ready {
			comps.ready = append(comps.ready, comp)
		}
	}

	basic := components.ResolveAuth(in).Method == v1.AuthenticationMethodBasic
	admin, err := components.AdminSecretComponent(cluster, basic, components.AdminSecretState{
		Password:        cred.password,
		PendingPassword: cred.pending,
		PendingRotation: cred.pendingRotation,
		Rotation:        cred.rotation,
		Email:           cred.email,
		AppliedEmail:    cred.appliedEmail,
	})
	if err != nil {
		return clusterComponents{}, fmt.Errorf("building admin secret component: %w", err)
	}
	add(admin, basic)

	mirrored, err := components.MirroredSecretComponent(cluster, mirrors)
	if err != nil {
		return clusterComponents{}, fmt.Errorf("building mirrored secrets component: %w", err)
	}
	add(mirrored, len(mirrors) > 0)

	processes, err := components.Build(in)
	if err != nil {
		return clusterComponents{}, fmt.Errorf("building process components: %w", err)
	}
	comps.processes = make(map[string]*component.Component, len(processes))
	for _, pc := range processes {
		add(pc.Component, pc.Process.Enabled)
		comps.processes[pc.Process.Component] = pc.Component
		if pc.BudgetYield != nil {
			comps.budgetYields = append(comps.budgetYields, *pc.BudgetYield)
		}
	}

	return comps, nil
}

// reconcileComponents reconciles comps in order. It continues past a failing
// component, so one failure does not stall the rest. It returns the
// components that failed, and the first error. A component that failed only in
// the apply of its budget is not in the map, because its workload is applied.
func reconcileComponents(
	ctx context.Context,
	rec component.ReconcileContext,
	comps []*component.Component,
) (map[*component.Component]bool, error) {
	failed := map[*component.Component]bool{}
	var firstErr error
	for _, comp := range comps {
		if err := comp.Reconcile(ctx, rec); err != nil {
			if !disruptionbudgets.IsApplyError(err) {
				failed[comp] = true
			}
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	return failed, firstErr
}
