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

// Package cloudnativepgclass serves the DatabaseServerClasses of the
// CloudNativePG controller. It writes the Accepted condition of each class
// whose spec.controller is camunda.io/cloudnative-pg, keeps such a class while
// a server names it, and leaves every other class alone. Its start task
// creates the shipped class and its settings.
package cloudnativepgclass

import (
	"context"
	"errors"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels every metrics series it records.
const controllerName = "cloudnativepgclass"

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

	if !components.ClassOf(&class).Serves(components.ControllerName) {
		return ctrl.Result{}, nil
	}

	accepted, err := r.accepted(ctx, &class)
	if err != nil {
		return ctrl.Result{}, err
	}

	if !class.DeletionTimestamp.IsZero() {
		inUse, err := components.DatabaseServers.InUse(ctx, r.Client, r.APIReader, class.Name)
		if err != nil {
			return ctrl.Result{}, err
		}
		if !inUse {
			return serverclass.SettleFinalizer(
				serverclass.SetFinalizer(ctx, r.Client, &class, components.ControllerName, false),
				ownerstatus.ConflictRequeue,
			)
		}
	} else if err := serverclass.SetFinalizer(ctx, r.Client, &class, components.ControllerName, true); err != nil {
		return serverclass.SettleFinalizer(err, ownerstatus.ConflictRequeue)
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
	_, err := components.AcceptClass(ctx, r.Client, class)
	var failure *conditions.PreCheckFailure
	if err != nil && !errors.As(err, &failure) {
		return metav1.Condition{}, err
	}

	return serverclass.Accepted(components.ControllerName, class.Generation, failure), nil
}
