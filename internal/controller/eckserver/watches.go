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

package eckserver

import (
	"context"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
)

// searchServerReleaseRefField indexes SearchServers by spec.releaseRef, so a
// release edit enqueues every server that references it.
const searchServerReleaseRefField = "searchserver.spec.releaseRef"

// watches registers the controller with every watch it needs.
func (r *Reconciler) watches(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(), &v1.SearchServer{},
		searchServerReleaseRefField, func(o client.Object) []string {
			if ref := o.(*v1.SearchServer).Spec.ReleaseRef; ref != "" {
				return []string{ref}
			}
			return nil
		},
	); err != nil {
		return err
	}

	if err := eck.Controller.Index(mgr); err != nil {
		return err
	}

	controller := ctrl.NewControllerManagedBy(mgr).
		For(&v1.SearchServer{})

	if r.eckInstalled {
		controller = controller.Owns(&esv1.Elasticsearch{})
	} else {
		mgr.GetLogger().Info(
			"ECK Elasticsearch CRD not found, every SearchServer of an ECK class reports ECKNotInstalled " +
				"until ECK is installed and the operator restarts",
		)
	}

	return controller.
		Owns(&corev1.Secret{}, builder.OnlyMetadata).
		Owns(&v1.SearchConfig{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Watches(&v1.SearchServerClass{}, eck.Controller.EnqueueServers(mgr.GetClient())).
		Watches(&providersv1.ECKSettings{}, eck.Controller.EnqueueServersOfSettings(r.Client)).
		Watches(
			&v1.CamundaRelease{},
			refindex.Enqueue(
				mgr.GetClient(), &v1.SearchServerList{},
				searchServerReleaseRefField, refindex.ObjectName,
			),
		).
		Named(controllerName).
		Complete(r)
}
