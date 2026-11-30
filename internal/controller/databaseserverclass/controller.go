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
// whose spec.controller is camunda.io/cloudnative-pg, and leaves every other
// class alone. Its start task creates the shipped class and its settings.
package databaseserverclass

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
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels every metrics series it records.
const controllerName = "databaseserverclass"

// Reconciler maintains the Accepted condition of the classes that name the
// CloudNativePG controller.
type Reconciler struct {
	client.Client
	Scheme *runtime.Scheme
	// Metrics records the condition gauge of the framework. SetupWithManager
	// sets it when it is nil.
	Metrics component.MetricsRecorder
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverclasses,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverclasses/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=providers.camunda.io,resources=cloudnativepgsettings,verbs=get;list;watch

// Reconcile writes the Accepted condition of a class whose spec.controller is
// components.ControllerName. Accepted is True when the settings that the
// class points to resolve, and False with reason InvalidParameters when they
// do not. A class of another controller gets no write. Reconcile returns an
// error only when a read fails.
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

	_, err := components.ResolveSettings(ctx, r.Client, class)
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
