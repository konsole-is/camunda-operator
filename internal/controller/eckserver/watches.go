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
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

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
		Watches(&corev1.ServiceAccount{}, r.enqueueForServiceAccount(), builder.OnlyMetadata).
		Watches(&corev1.PersistentVolumeClaim{}, enqueueForDataClaim()).
		Named(controllerName).
		Complete(r)
}

// enqueueForServiceAccount maps a ServiceAccount event to each server of its
// namespace that runs its pods under that account name, whoever controls the
// account. A server blocked on an account that another owner holds hears of
// its removal only this way.
func (r *Reconciler) enqueueForServiceAccount() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		var servers v1.SearchServerList
		if err := r.List(ctx, &servers, client.InNamespace(o.GetNamespace())); err != nil {
			logf.FromContext(ctx).Error(
				err, "Could not list SearchServers for a ServiceAccount event",
				"serviceAccount", client.ObjectKeyFromObject(o),
			)
			return nil
		}

		var requests []reconcile.Request
		for i := range servers.Items {
			if eck.ServiceAccountName(&servers.Items[i]) == o.GetName() {
				requests = append(requests, reconcile.Request{
					NamespacedName: client.ObjectKeyFromObject(&servers.Items[i]),
				})
			}
		}

		return requests
	})
}

// enqueueForDataClaim maps a PersistentVolumeClaim event to the server that
// ECK labels it with, so a resize outside the spec updates status.volumes.
// The ECK resource carries the name of its server.
func enqueueForDataClaim() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
		name, ok := o.GetLabels()[eck.ECKClusterNameLabel]
		if !ok {
			return nil
		}

		return []reconcile.Request{{NamespacedName: types.NamespacedName{Namespace: o.GetNamespace(), Name: name}}}
	})
}
