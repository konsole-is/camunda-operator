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

// Package databaseserverclass serves the DatabaseServerClasses of the
// CloudNativePG controller. It writes the Accepted condition of each class
// whose spec.controller is camunda.io/cloudnative-pg, keeps such a class while
// a server names it, and leaves every other class alone. Its start task
// creates the shipped class and its settings.
package databaseserverclass

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels every metrics series it records.
const controllerName = "databaseserverclass"

// Reconciler maintains the Accepted condition of the classes that name the
// CloudNativePG controller.
type Reconciler struct {
	client.Client
	// APIReader reads without the cache. The finalizer of a deleted class
	// goes only when a read through it finds no server of the class, because
	// the cache can miss a server that was just created.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// Metrics records the condition gauge of the framework. SetupWithManager
	// sets it when it is nil.
	Metrics component.MetricsRecorder
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverclasses,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverclasses/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverclasses/finalizers,verbs=update
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseservers,verbs=get;list;watch
// +kubebuilder:rbac:groups=providers.camunda.io,resources=cloudnativepgsettings,verbs=get;list;watch

// Reconcile writes the Accepted condition of a class whose spec.controller is
// components.ControllerName, from components.AcceptClass. Every such class
// gets the finalizer components.ControllerName, whatever Accepted says,
// because the servers of a class that is not accepted can still run on it. A
// deleted class keeps the finalizer while a DatabaseServer names the class. A class of another controller gets
// no write. A finalizer write that loses a conflict asks for a new pass after
// ownerstatus.ConflictRequeue. Reconcile returns an error only when a read or
// a write fails.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var class v1.DatabaseServerClass
	if err := r.Get(ctx, req.NamespacedName, &class); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.DatabaseServerClass).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	if class.Spec.Controller != components.ControllerName {
		return ctrl.Result{}, nil
	}

	accepted, err := r.accepted(ctx, &class)
	if err != nil {
		return ctrl.Result{}, err
	}

	if !class.DeletionTimestamp.IsZero() {
		inUse, err := r.inUse(ctx, &class)
		if err != nil {
			return ctrl.Result{}, err
		}
		if !inUse {
			return settleFinalizer(r.setFinalizer(ctx, &class, false))
		}
	} else if err := r.setFinalizer(ctx, &class, true); err != nil {
		return settleFinalizer(err)
	}

	conditions.Stage(&class, accepted)

	return ownerstatus.Flush(
		ctx,
		component.ReconcileContext{Client: r.Client, Metrics: r.Metrics, Owner: &class},
		ctrl.Result{},
		nil,
	)
}

func (r *Reconciler) accepted(ctx context.Context, class *v1.DatabaseServerClass) (metav1.Condition, error) {
	condition := metav1.Condition{
		Type:               v1.ConditionAccepted,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonAccepted,
		Message:            "The controller " + components.ControllerName + " serves the class",
		ObservedGeneration: class.Generation,
	}

	_, err := components.AcceptClass(ctx, r.Client, class)
	var failure *conditions.PreCheckFailure
	switch {
	case errors.As(err, &failure):
		condition.Status = metav1.ConditionFalse
		condition.Reason = failure.Reason
		condition.Message = failure.Message
	case err != nil:
		return metav1.Condition{}, err
	}

	return condition, nil
}

// inUse reports whether a DatabaseServer names class. It answers no only
// after a live read.
func (r *Reconciler) inUse(ctx context.Context, class *v1.DatabaseServerClass) (bool, error) {
	var cached v1.DatabaseServerList
	if err := r.List(
		ctx, &cached, client.MatchingFields{refindex.DatabaseServerClassField: class.Name}, client.Limit(1),
	); err != nil {
		return false, fmt.Errorf("listing the DatabaseServers of class %q: %w", class.Name, err)
	}
	if len(cached.Items) > 0 {
		return true, nil
	}

	// The API server serves no field selector on spec.class, so the live
	// read lists every server.
	var live v1.DatabaseServerList
	if err := r.APIReader.List(ctx, &live); err != nil {
		return false, fmt.Errorf("listing the DatabaseServers of class %q live: %w", class.Name, err)
	}

	return slices.ContainsFunc(live.Items, func(server v1.DatabaseServer) bool {
		return server.Spec.Class == class.Name
	}), nil
}

// settleFinalizer returns the result of a pass that ends on the finalizer
// write err.
func settleFinalizer(err error) (ctrl.Result, error) {
	if apierrors.IsConflict(err) {
		return ctrl.Result{RequeueAfter: ownerstatus.ConflictRequeue}, nil
	}

	return ctrl.Result{}, err
}

// setFinalizer adds the finalizer components.ControllerName to class, or
// removes it, and writes the change when there is one. class carries the
// written object afterwards. When the class changed since class was read,
// the write fails with a conflict and changes nothing.
func (r *Reconciler) setFinalizer(ctx context.Context, class *v1.DatabaseServerClass, keep bool) error {
	original := class.DeepCopy()

	var changed bool
	if keep {
		changed = controllerutil.AddFinalizer(class, components.ControllerName)
	} else {
		changed = controllerutil.RemoveFinalizer(class, components.ControllerName)
	}
	if !changed {
		return nil
	}

	// A merge patch replaces the whole list of finalizers, so without the
	// lock a stale read drops a finalizer that another party added since.
	patch := client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{})
	if err := r.Patch(ctx, class, patch); err != nil {
		return fmt.Errorf("writing the finalizer of DatabaseServerClass %q: %w", class.Name, err)
	}

	return nil
}
