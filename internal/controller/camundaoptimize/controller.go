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

// Package camundaoptimize reconciles the CamundaOptimize CR. The controller
// attaches one Optimize instance to one CamundaCluster: it resolves the
// references of the cluster, turns on the Elasticsearch exporter that writes
// the records Optimize reads, and converges the webapp and importer
// Deployments. It never reads the internals of the cluster controller, and the
// cluster never knows that an Optimize is attached to it.
//
// One cluster carries one Optimize instance, see attachmentHolder.
package camundaoptimize

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/disruptionbudgets"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/apikind"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundaoptimize"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
	"github.com/konsole-is/camunda-operator/pkg/grace"
	"github.com/konsole-is/camunda-operator/pkg/workloadsuspend"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "camundaoptimize"

// Finalizer keeps the CR alive until the exporter patch is withdrawn. Without
// it a deleted CamundaOptimize would leave the cluster exporting records that
// nothing reads.
const Finalizer = "core.camunda.io/camundaoptimize-exporter"

// defaultRetryInterval is how long the controller waits before it looks again
// at something no watch reports.
const defaultRetryInterval = 30 * time.Second

// The event vocabulary of this controller.
const (
	// eventActionFinalize is the action of the events that the controller
	// records while it deletes a CamundaOptimize.
	eventActionFinalize = "Finalize"
	// eventReasonExporterRemoved is recorded when the finalizer withdraws the
	// exporter patch.
	eventReasonExporterRemoved = "ExporterRemoved"
)

// Reconciler turns a CamundaOptimize into the Optimize workloads of one
// CamundaCluster: the webapp Deployment, the importer Deployment, their
// Services and ServiceMonitors, and the copies of referenced Secrets from
// other namespaces. It also patches the exporter settings onto the cluster.
type Reconciler struct {
	client.Client
	// APIReader reads without the cache. Secrets are watched metadata-only,
	// so their data and every referenced custom resource are read live.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the component lifecycle events and the events of
	// this controller. SetupWithManager sets it from the manager when it is
	// nil.
	EventRecorder events.EventRecorder
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder
	// ClaimNamespace holds the storage claim Leases of every cluster. This
	// controller reads them to learn whether the cluster it attaches to holds
	// the backend its importer writes. SetupWithManager refuses an empty
	// value.
	ClaimNamespace string
	// RetryInterval overrides how long the controller waits on something no
	// watch reports. Zero means defaultRetryInterval; tests shorten it.
	RetryInterval time.Duration
	// GracePeriods are the grace periods of the two workloads, which use the
	// workload period. The zero value keeps them on their progress reason.
	GracePeriods grace.Periods

	// componentClient is the uncached client that the ocf components
	// reconcile through. The cached client of the manager must not be used
	// here: the typed Gets of ocf start a cluster-wide Secret informer, which
	// breaks the metadata-only Secret posture of the operator.
	// SetupWithManager sets it when it is nil.
	componentClient client.Client
	// restMapper resolves whether the cluster serves the ServiceMonitor kind.
	// SetupWithManager sets it from the manager.
	restMapper meta.RESTMapper

	// budgets records an event when a PodDisruptionBudget of another owner
	// takes the place of one of this controller.
	budgets disruptionbudgets.Reporter
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaoptimizes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaoptimizes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaoptimizes/finalizers,verbs=update
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaclusters,verbs=get;list;watch;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaclusterpresets,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundareleases,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaplatformconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=managementauthconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=pods,verbs=list
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=list
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=replicasets;statefulsets,verbs=list
// +kubebuilder:rbac:groups=monitoring.coreos.com,resources=servicemonitors,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=policy,resources=poddisruptionbudgets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=coordination.k8s.io,resources=leases,verbs=get;list;watch

// Reconcile converges a CamundaOptimize. A CR under deletion withdraws the
// exporter patch and releases the finalizer. Otherwise the finalizer is added
// before the first side effect, the pre-checks resolve every reference into
// the render input, and a failed pre-check reports its Ready reason and
// returns. The webapp and the importer keep the configuration of the last pass,
// with two exceptions. A suspended referenced cluster scales them to zero, so
// the importer does not read Elasticsearch while that cluster is down. A
// CamundaOptimize that lost the attachment, or whose cluster is gone, deletes
// them: they belong to the instance that holds the cluster now, or to no
// cluster at all.
// Then the exporter patch turns the Elasticsearch exporter of the referenced
// cluster on, and the components converge: the copies of referenced Secrets,
// the webapp, the importer. Ready is True only when every component that takes
// part in it is True.
//
// Status is written once per reconcile: the components and conditions.Stage
// stage conditions on the in-memory CR, and the deferred FlushStatus persists
// them together.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
	var optimize v1.CamundaOptimize
	if err := r.APIReader.Get(ctx, req.NamespacedName, &optimize); err != nil {
		if apierrors.IsNotFound(err) {
			r.budgets.Forget(req.NamespacedName)
			observability.Forget(r.Metrics, new(v1.CamundaOptimize).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	if !optimize.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, r.finalize(ctx, &optimize)
	}

	// The finalizer must exist before the exporter patch. A deletion between
	// the patch and the next write would leave the cluster exporting.
	if controllerutil.AddFinalizer(&optimize, Finalizer) {
		if err := r.Update(ctx, &optimize); err != nil {
			// A deletion that races this write is fine. The deletion path owns
			// the object from here.
			if apierrors.IsNotFound(err) {
				return ctrl.Result{}, nil
			}
			return ctrl.Result{}, fmt.Errorf("adding the finalizer: %w", err)
		}
	}

	rec := component.ReconcileContext{
		Client:        r.componentClient,
		Scheme:        r.Scheme,
		EventRecorder: r.EventRecorder,
		Metrics:       r.Metrics,
		APIReader:     r.APIReader,
		Owner:         &optimize,
	}
	// announce records the event of a suspension change. It runs only after
	// the status write that records the change landed.
	var announce func()
	defer func() {
		flushErr := component.FlushStatus(ctx, rec)
		if flushErr == nil && announce != nil {
			announce()
		}
		result, err = ownerstatus.Settle(result, err, flushErr)
	}()

	prior := readSuspension(&optimize)

	res, err := r.preCheck(ctx, &optimize)
	var failure *conditions.PreCheckFailure
	if errors.As(err, &failure) {
		// A CamundaOptimize that lost the attachment, or whose cluster is
		// gone, must not keep the workloads it built, see releaseWorkloads.
		// Every other failed check keeps them on the configuration of the
		// last pass and reports on Ready.
		if failure.Reason == v1.ReasonClusterAlreadyAttached || errors.Is(err, errClusterGone) {
			conditions.Stage(&optimize, conditions.Failed(&optimize, failure))
			// The component conditions describe workloads that the next call
			// deletes. A parked CamundaOptimize renders nothing, so it reports
			// nothing about what it used to render.
			removeComponentConditions(&optimize)
			optimize.Status.SuspendedBy = ""
			// The release deletes the webapp Service, so no route is left.
			optimize.Status.Endpoints = nil
			optimize.Status.Version = ""
			optimize.Status.ExternalURL = ""
			optimize.Status.ManagementAuthRef = ""

			return ctrl.Result{}, r.releaseWorkloads(ctx, &optimize)
		}

		// A cluster that holds these workloads at zero is the exception: they
		// follow it, and the render that does that never runs on this path,
		// see followSuspension. Either wait counts, the suspension of the
		// cluster or the claim of its backend, and waitFor says which one
		// to report. Suspended is false unless the pre-check read the cluster,
		// so a failure before that leaves the workloads alone. The pre-check
		// reads the cluster first, so its suspension is known on every failure
		// that reaches here. The one failure that comes before that read is the
		// cluster being gone, which the branch above returns on.
		var suspendErr error
		if now := suspendedBy(res); now != "" {
			held := waitFor(now)
			var outcome workloadsuspend.Result
			outcome, suspendErr = r.followSuspension(ctx, &optimize, held)
			if outcome.Found && suspendErr == nil {
				failure.Message += fmt.Sprintf(held.failureNote, optimize.Spec.ClusterRef.Name)
			}
			// A stopped workload proves that the instance rendered one, whatever
			// the conditions carried in.
			if outcome.Stopped {
				prior.rendered = true
				announce = r.stageSuspensionChange(&optimize, prior, now)
			}
		} else {
			// The cluster resumed while the check still fails. Nothing renders
			// here, so the workloads it stopped stay at zero, and
			// status.suspendedBy keeps the suspension that stopped them.
			kept, keptErr := r.keepAtZero(ctx, &optimize)
			suspendErr = keptErr
			if kept && keptErr == nil {
				failure.Message += keptAtZeroNote
			}
		}
		conditions.Stage(&optimize, conditions.Failed(&optimize, failure))

		return ctrl.Result{}, suspendErr
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	res.Input.ServiceMonitorSupported, err = r.serviceMonitorSupported()
	if err != nil {
		return ctrl.Result{}, err
	}
	res.Input.GracePeriod = r.GracePeriods.Workload

	res.Input.OtherBudgets, err = disruptionbudgets.Others(ctx, r.APIReader, &optimize)
	if err != nil {
		return ctrl.Result{}, err
	}

	if err := r.patchExporter(ctx, res); err != nil {
		return ctrl.Result{}, err
	}
	r.recordUnplaceableReplicas(&optimize, res)

	built, err := r.buildComponents(res)
	if err != nil {
		return ctrl.Result{}, err
	}
	r.budgets.Report(r.EventRecorder, &optimize, built.budgets.Yields)

	failed, reconcileErr := reconcileComponents(ctx, rec, built.all)
	reconcileErr = errors.Join(reconcileErr, disruptionbudgets.Reconcile(ctx, rec, built.budgets))
	conditions.Stage(&optimize, conditions.Aggregate(&optimize, built.ready...))
	optimize.Status.Endpoints = components.Endpoints(&optimize)
	// A rejected apply leaves the webapp, which a management plane links, on
	// the version, the URL, and the contract it runs with.
	if !failed[built.webapp] {
		optimize.Status.Version = optimize.Spec.Version
		optimize.Status.ExternalURL = optimize.Spec.ExternalURL
		optimize.Status.ManagementAuthRef = optimize.Spec.ManagementAuthRef
	}
	announce = r.stageSuspensionChange(&optimize, prior, suspendedBy(res))

	if reconcileErr != nil {
		return ctrl.Result{}, reconcileErr
	}

	var wait time.Duration

	// No watch reports the storage claim of the backend, or the pods of
	// another cluster on it, so the workloads they park start again on this
	// timer.
	if res.AwaitsBackendClaim {
		wait = r.retryInterval()
	}

	if graceWait, ok := grace.Remaining(&optimize, built.all...); ok {
		wait = grace.Sooner(wait, graceWait)
	}

	return ctrl.Result{RequeueAfter: wait}, nil
}

// retryInterval returns the wait before an unwatched dependency is looked at
// again.
func (r *Reconciler) retryInterval() time.Duration {
	if r.RetryInterval > 0 {
		return r.RetryInterval
	}

	return defaultRetryInterval
}

// optimizeComponents are the components of one CamundaOptimize: all of them
// are reconciled in order, and the ready ones make up Ready. The components in
// the field budgets are also in the field ready, but not in the field all.
type optimizeComponents struct {
	all     []*component.Component
	ready   []*component.Component
	webapp  *component.Component
	budgets disruptionbudget.Budgets
}

// buildComponents builds every component in reconcile order. The copies
// component is always built, so a reference that moved into this namespace
// has its copy deleted, and it takes part in Ready only when there is a copy
// to make.
func (r *Reconciler) buildComponents(res resolved) (optimizeComponents, error) {
	mirrored, err := components.MirroredSecretComponent(res.Input.Optimize, res.Mirrors)
	if err != nil {
		return optimizeComponents{}, fmt.Errorf("building mirrored secrets component: %w", err)
	}

	workloads, err := components.Build(res.Input)
	if err != nil {
		return optimizeComponents{}, fmt.Errorf("building workload components: %w", err)
	}

	budgets, err := components.Budgets(res.Input)
	if err != nil {
		return optimizeComponents{}, err
	}

	comps := optimizeComponents{
		all:     append([]*component.Component{mirrored}, workloads...),
		ready:   slices.Concat(workloads, budgets.Components),
		budgets: budgets,
	}
	for _, workload := range workloads {
		if workload.GetName() == components.ComponentWebapp {
			comps.webapp = workload
		}
	}
	if len(res.Mirrors) > 0 {
		comps.ready = append([]*component.Component{mirrored}, comps.ready...)
	}

	return comps, nil
}

// reconcileComponents reconciles comps in order. It continues past a failing
// component, so one failure does not stall the rest. It returns the
// components that failed, and the first error.
func reconcileComponents(
	ctx context.Context,
	rec component.ReconcileContext,
	comps []*component.Component,
) (map[*component.Component]bool, error) {
	failed := map[*component.Component]bool{}
	var firstErr error
	for _, comp := range comps {
		if err := comp.Reconcile(ctx, rec); err != nil {
			failed[comp] = true
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	return failed, firstErr
}

// serviceMonitorSupported reports whether the Kubernetes cluster serves the
// ServiceMonitor kind. On a cluster without the prometheus-operator CRDs the
// components then omit the resource instead of failing every reconcile.
func (r *Reconciler) serviceMonitorSupported() (bool, error) {
	return apikind.Served(r.restMapper, monitoringv1.SchemeGroupVersion.WithKind(monitoringv1.ServiceMonitorsKind))
}
