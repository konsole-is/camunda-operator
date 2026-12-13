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

package cloudnativepgclass

import (
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
)

// SetupWithManager registers the controller for the classes of the
// CloudNativePG controller, a watch that enqueues each such class when the
// settings that it points to change, and a watch that enqueues the class of a
// DatabaseServer that changes.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.Metrics == nil {
		r.Metrics = observability.Recorder(controllerName)
	}

	if err := components.Controller.Index(mgr); err != nil {
		return err
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&v1.DatabaseServerClass{}, builder.WithPredicates(components.Controller.ServedClasses())).
		Watches(&providersv1.CloudNativePGSettings{}, components.Controller.EnqueueClassesOfSettings(r.Client)).
		Watches(&v1.DatabaseServer{}, components.Controller.EnqueueClass()).
		Named(controllerName).
		Complete(r)
}
