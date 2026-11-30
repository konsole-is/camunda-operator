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

package databaseserverclass

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
)

// SetupWithManager registers the controller for the classes of the
// CloudNativePG controller, and a watch that enqueues each such class when
// the settings that it points to change.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.Metrics == nil {
		r.Metrics = observability.Recorder(controllerName)
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&v1.DatabaseServerClass{}, builder.WithPredicates(predicate.NewPredicateFuncs(served))).
		Watches(&providersv1.CloudNativePGSettings{}, handler.EnqueueRequestsFromMapFunc(r.classesOf)).
		Named(controllerName).
		Complete(r)
}

// served reports whether o is a class of the CloudNativePG controller.
func served(o client.Object) bool {
	class, ok := o.(*v1.DatabaseServerClass)
	return ok && class.Spec.Controller == components.ControllerName
}

// classesOf returns a request for each class of the CloudNativePG controller
// whose parametersRef names settings. A cluster holds few classes, so it
// lists all of them.
func (r *Reconciler) classesOf(ctx context.Context, settings client.Object) []reconcile.Request {
	var classes v1.DatabaseServerClassList
	if err := r.List(ctx, &classes); err != nil {
		logf.FromContext(ctx).Error(err, "Failed to list DatabaseServerClasses", "settings", settings.GetName())
		return nil
	}

	var requests []reconcile.Request
	for i := range classes.Items {
		class := &classes.Items[i]
		ref := class.Spec.ParametersRef
		if !served(class) || ref == nil || ref.Group != providersv1.GroupVersion.Group ||
			ref.Kind != components.SettingsKind || ref.Name != settings.GetName() {
			continue
		}

		requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(class)})
	}

	return requests
}
