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

// Package camundamanagementclusterclaim expands a
// CamundaManagementClusterClaim into one PluginRequest for each selection
// and, once the requests supply their outputs and accept the release, a
// CamundaManagementCluster named after the claim. It refuses a claim that
// its Environment does not allow, or from which no valid plane can be
// written, and records the policy of the Environment on the claim before it
// writes anything. A deleted claim writes its deletion policy on its
// requests, then deletes what it generated.
package camundamanagementclusterclaim

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	fleetv1alpha1 "github.com/konsole-is/camunda-operator/api/fleet/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/claimpolicy"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementclusterclaim"
	"github.com/konsole-is/camunda-operator/pkg/components/claimrequests"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "camundamanagementclusterclaim"

// Reconciler turns a CamundaManagementClusterClaim into its PluginRequests
// and its CamundaManagementCluster.
type Reconciler struct {
	client.Client
	// APIReader bypasses the cache for the claim, namespace, environments, plane and release.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the component lifecycle events.
	// SetupWithManager sets it from the manager when it is nil.
	EventRecorder events.EventRecorder
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder

	// componentClient is the uncached client that the components apply
	// through, wrapped so that an apply sends only the fields that the claim
	// and the outputs set. SetupWithManager sets it when it is nil.
	componentClient client.Client
}

// +kubebuilder:rbac:groups=fleet.camunda.io,resources=camundamanagementclusterclaims,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=fleet.camunda.io,resources=camundamanagementclusterclaims/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=fleet.camunda.io,resources=camundamanagementclusterclaims/finalizers,verbs=update
// +kubebuilder:rbac:groups=fleet.camunda.io,resources=environments,verbs=get;list;watch
// +kubebuilder:rbac:groups=plugins.camunda.io,resources=pluginrequests,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=plugins.camunda.io,resources=pluginsections;pluginregistrations,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundamanagementclusters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundamanagementreleases;camundaplatformconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=namespaces,verbs=get;list;watch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// Reconcile converges a CamundaManagementClusterClaim. Before the precheck, a
// pass of a live claim that recorded its policy adds the finalizer back when
// it is missing, and writes the deletion policy on the requests. When the
// policy is Orphan and a selected registration does not support it or does
// not exist, the pass reports NotAllowed instead of writing the policy,
// before every precheck refusal. A failed precheck reports its reason on
// Ready and allows suspension. The first accepted pass adds the finalizer and
// records status.environment and status.resolvedPolicy, or reports NotAllowed
// for an unsupported deletion policy. It applies no request and no plane.
// Later passes apply the requests, then the plane, and set Ready from
// RequestsReady and ManagementClusterReady. A deleted claim reports
// Ready=False with reason Deleting until nothing that it generated is left,
// or with reason NotAllowed while a selected registration does not support
// its deletion policy. Status is written at most once per reconcile.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
	var claim fleetv1alpha1.CamundaManagementClusterClaim
	if err := r.APIReader.Get(ctx, req.NamespacedName, &claim); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, claim.GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	rec := component.ReconcileContext{
		Client:        r.componentClient,
		Scheme:        r.Scheme,
		EventRecorder: r.EventRecorder,
		Metrics:       r.Metrics,
		APIReader:     r.APIReader,
		Owner:         &claim,
	}
	// A claim whose finalizer this pass removed is gone, and so is its
	// status.
	finalized := false
	defer func() {
		if finalized {
			return
		}
		result, err = ownerstatus.Flush(ctx, rec, result, err)
	}()

	if !claim.DeletionTimestamp.IsZero() {
		remaining, err := r.finalize(ctx, &claim)
		var failure *conditions.PreCheckFailure
		if errors.As(err, &failure) {
			conditions.Stage(&claim, conditions.Failed(&claim, failure))
			return ctrl.Result{}, nil
		}
		if err != nil {
			return ctrl.Result{}, err
		}
		if len(remaining) == 0 {
			finalized = true
			return ctrl.Result{}, nil
		}

		conditions.Stage(&claim, conditions.Ready(
			metav1.ConditionFalse,
			fleetv1alpha1.ReasonDeleting,
			claimrequests.WaitingMessage(remaining),
			claim.Generation,
		))
		return ctrl.Result{}, nil
	}

	// When a claim is deleted with foreground propagation, the garbage
	// collector can delete its requests before this controller sees the
	// delete. So the requests get the current policy before a check can
	// stop the pass.
	var failure *conditions.PreCheckFailure
	if claim.Status.ResolvedPolicy != nil {
		err := r.prepareDeletion(ctx, &claim)
		switch {
		case apierrors.IsConflict(err):
			return ctrl.Result{RequeueAfter: ownerstatus.ConflictRequeue}, nil
		case errors.As(err, &failure):
			conditions.Stage(&claim, conditions.Failed(&claim, failure))
			return ctrl.Result{}, nil
		case err != nil:
			return ctrl.Result{}, err
		}
	}

	res, err := r.preCheck(ctx, &claim)
	if errors.As(err, &failure) {
		conditions.Stage(&claim, conditions.Failed(&claim, failure))
		return ctrl.Result{}, r.reconcileSuspension(ctx, &claim, res.live, true)
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	// Record, then act: the flush of this pass writes the policy, and the
	// next pass reads it back before it writes a request.
	if claim.Status.ResolvedPolicy == nil {
		err := claimpolicy.CheckDeletionPolicy(
			claimpolicy.DeletionPolicy(claim.Spec.DeletionPolicy, &res.resolution.Policy),
			claim.Spec.Plugins,
			res.registrations,
			claimpolicy.MissingPasses,
		)
		if errors.As(err, &failure) {
			conditions.Stage(&claim, conditions.Failed(&claim, failure))
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, r.recordSnapshot(ctx, &claim, res)
	}

	in := components.Input{
		Claim:             &claim,
		PlatformConfigRef: res.platformConfig,
		ReleaseRef:        res.release.Name,
		Release:           &res.release.Spec,
		Order:             res.order,
		Parameters:        res.parameters,
		Sections:          res.sections,
		Registrations:     res.registrations,
		Requests:          res.requests,
		Live:              res.live,
	}
	comps, err := components.Build(in)
	if err != nil {
		return ctrl.Result{}, err
	}

	var reconcileErr error
	for _, comp := range []*component.Component{comps.Requests, comps.ManagementCluster} {
		if err := comp.Reconcile(ctx, rec); err != nil && reconcileErr == nil {
			reconcileErr = err
		}
	}

	if reconcileErr == nil {
		reconcileErr = r.reconcileSuspension(ctx, &claim, res.live, comps.PlaneBlocked)
	}

	// A component joins the messages of its requests, and the claim schema
	// caps the message of a condition.
	conditions.BoundMessages(claim.Status.Conditions)

	requests := components.RequestsInput(in)
	// The plane wins ties so a claim waiting for outputs reports
	// PrerequisiteNotMet with the message of RequestsReady.
	ready := conditions.Aggregate(&claim, comps.ManagementCluster, comps.Requests)
	if ready.Status == metav1.ConditionTrue {
		if failure := claimrequests.DatabaseFailure(&claim, requests); failure != nil {
			ready = conditions.Ready(metav1.ConditionFalse, failure.Reason, failure.Message, claim.Generation)
		}
	}
	conditions.Stage(&claim, ready)
	claim.Status.Requests = claimrequests.Statuses(&claim, requests)
	claim.Status.ManagementCluster = nil
	if res.live != nil && metav1.IsControlledBy(res.live, &claim) {
		claim.Status.ManagementCluster = &fleetv1alpha1.ManagementClusterRef{Name: claim.Name}
	}

	return ctrl.Result{}, reconcileErr
}

// A blocked release move must still let the owner stop the current plane.
// A separate manager can give up suspend once the full apply resumes.
func (r *Reconciler) reconcileSuspension(
	ctx context.Context,
	claim *fleetv1alpha1.CamundaManagementClusterClaim,
	live *v1.CamundaManagementCluster,
	blocked bool,
) error {
	if live == nil || !live.DeletionTimestamp.IsZero() || !metav1.IsControlledBy(live, claim) {
		return nil
	}

	manager := fleetv1alpha1.FieldManagerPrefixPlaneClaim + "suspend/" + string(claim.UID)
	patch := &unstructured.Unstructured{Object: map[string]any{}}
	switch {
	case blocked && claim.Spec.Suspend && !live.Spec.Suspend:
		patch.Object["spec"] = map[string]any{"suspend": true}
	case !blocked && !claim.Spec.Suspend && live.Spec.Suspend:
		if !slices.ContainsFunc(live.ManagedFields, func(entry metav1.ManagedFieldsEntry) bool {
			return entry.Manager == manager
		}) {
			return nil
		}
	default:
		return nil
	}
	patch.SetGroupVersionKind(v1.GroupVersion.WithKind("CamundaManagementCluster"))
	patch.SetName(live.Name)
	patch.SetNamespace(live.Namespace)
	patch.SetUID(live.UID)
	patch.SetResourceVersion(live.ResourceVersion)
	if err := r.Apply(
		ctx, client.ApplyConfigurationFromUnstructured(patch),
		client.FieldOwner(manager), client.ForceOwnership,
	); err != nil {
		return fmt.Errorf("applying suspension on CamundaManagementCluster %s: %w", live.Name, err)
	}

	return nil
}

// recordSnapshot adds the finalizer to claim with an update, then stages
// status.environment and status.resolvedPolicy from res for the flush.
func (r *Reconciler) recordSnapshot(
	ctx context.Context,
	claim *fleetv1alpha1.CamundaManagementClusterClaim,
	res resolved,
) error {
	// The response of the update replaces the claim in memory, so the
	// finalizer goes on before the policy is staged.
	if controllerutil.AddFinalizer(claim, fleetv1alpha1.FinalizerCleanup) {
		if err := r.Update(ctx, claim); err != nil {
			return fmt.Errorf("adding the finalizer: %w", err)
		}
	}

	claim.Status.Environment = ""
	if res.environment != nil {
		claim.Status.Environment = res.environment.Name
	}
	claim.Status.ResolvedPolicy = &res.resolution.Policy

	return nil
}
