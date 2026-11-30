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

package databaseserver

import (
	"context"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
)

// databaseServerReleaseRefField indexes DatabaseServers by spec.releaseRef, so
// a release edit enqueues every server that references it.
const databaseServerReleaseRefField = "databaseserver.spec.releaseRef"

// watches registers the controller with every watch it needs.
func (r *DatabaseServerReconciler) watches(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(), &v1.DatabaseServer{},
		databaseServerReleaseRefField, func(o client.Object) []string {
			if ref := o.(*v1.DatabaseServer).Spec.ReleaseRef; ref != "" {
				return []string{ref}
			}
			return nil
		},
	); err != nil {
		return err
	}

	if err := refindex.EnsureObjectStorageConfigSecretIndex(mgr); err != nil {
		return err
	}

	if err := refindex.EnsureDatabaseServerClassIndex(mgr); err != nil {
		return err
	}

	controller := ctrl.NewControllerManagedBy(mgr).
		For(&v1.DatabaseServer{})

	if r.cnpgInstalled {
		controller = controller.
			Owns(&cnpgv1.Cluster{}).
			Owns(&cnpgv1.ScheduledBackup{}).
			// A base backup is what makes the archive recoverable, so its
			// completion is what turns ArchiveReady True. CloudNativePG owns
			// the Backup, so the event is mapped back by the cluster it names.
			Watches(&cnpgv1.Backup{}, r.enqueueForBaseBackup())
	} else {
		mgr.GetLogger().Info(
			"CloudNativePG Cluster CRD not found, every DatabaseServer reports CNPGNotInstalled " +
				"until CloudNativePG is installed and the operator restarts",
		)
	}

	if r.barmanInstalled {
		controller = controller.Owns(&barmanobjectstore.ObjectStore{})
	} else {
		mgr.GetLogger().Info(
			"Barman Cloud ObjectStore CRD not found, every DatabaseServer with an archive reports " +
				"BarmanPluginNotInstalled until the plugin is installed and the operator restarts",
		)
	}

	if r.podMonitorSupported() {
		controller = controller.Owns(&monitoringv1.PodMonitor{})
	}

	return controller.
		Owns(&corev1.Secret{}, builder.OnlyMetadata).
		Owns(&v1.DatabaseServerConfig{}).
		Watches(
			&v1.DatabaseServerClass{},
			refindex.Enqueue(
				mgr.GetClient(), &v1.DatabaseServerList{},
				refindex.DatabaseServerClassField, refindex.ObjectName,
			),
		).
		Watches(&providersv1.CloudNativePGSettings{}, r.enqueueForSettings()).
		Watches(
			&v1.CamundaRelease{},
			refindex.Enqueue(
				mgr.GetClient(), &v1.DatabaseServerList{},
				databaseServerReleaseRefField, refindex.ObjectName,
			),
		).
		Watches(&v1.ObjectStorageConfig{}, r.enqueueForArchiveStorage()).
		Watches(&corev1.Secret{}, r.enqueueForBucketSecret(), builder.OnlyMetadata).
		Watches(&corev1.PersistentVolumeClaim{}, r.enqueueForDataClaim()).
		Watches(&corev1.ServiceAccount{}, r.enqueueForServiceAccount(), builder.OnlyMetadata).
		Named(controllerName).
		Complete(r)
}

// enqueueForBaseBackup maps a base backup event to the server whose current
// cluster the backup names.
func (r *DatabaseServerReconciler) enqueueForBaseBackup() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		backup, ok := o.(*cnpgv1.Backup)
		if !ok {
			return nil
		}

		return r.serversMatching(ctx, backup.Namespace, func(server *components.Server) bool {
			return components.ClusterName(server) == backup.Spec.Cluster.Name
		})
	})
}

// enqueueForDataClaim maps a data volume claim event to the server whose
// current cluster CloudNativePG labelled it with, so a resize outside the spec
// updates status.provider.volumes.
func (r *DatabaseServerReconciler) enqueueForDataClaim() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		cluster, ok := o.GetLabels()[components.CNPGClusterNameLabel]
		if !ok {
			return nil
		}

		return r.serversMatching(ctx, o.GetNamespace(), func(server *components.Server) bool {
			return components.ClusterName(server) == cluster
		})
	})
}

// enqueueForServiceAccount maps a ServiceAccount event to the server that
// derives its name, whoever controls it. A server blocked on an account that
// another owner holds hears of its removal only this way.
func (r *DatabaseServerReconciler) enqueueForServiceAccount() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		return r.serversMatching(ctx, o.GetNamespace(), func(server *components.Server) bool {
			return components.ServiceAccountName(server.DatabaseServer) == o.GetName()
		})
	})
}

// enqueueForSettings maps a settings event to every server of each class that
// points to those settings.
func (r *DatabaseServerReconciler) enqueueForSettings() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		var classes v1.DatabaseServerClassList
		if err := r.List(ctx, &classes); err != nil {
			logf.FromContext(ctx).Error(err, "Could not list classes for a settings event", "settings", o.GetName())
			return nil
		}

		var requests []reconcile.Request
		for i := range classes.Items {
			class := &classes.Items[i]
			if !components.PointsTo(class, o.GetName()) {
				continue
			}

			var servers v1.DatabaseServerList
			if err := r.List(
				ctx, &servers, client.MatchingFields{refindex.DatabaseServerClassField: class.Name},
			); err != nil {
				logf.FromContext(ctx).Error(err, "Could not list servers for a settings event", "class", class.Name)
				return nil
			}
			for j := range servers.Items {
				requests = append(requests, reconcile.Request{
					NamespacedName: client.ObjectKeyFromObject(&servers.Items[j]),
				})
			}
		}

		return requests
	})
}

// enqueueForArchiveStorage maps a bucket event to every server of the bucket
// namespace whose archive names it.
func (r *DatabaseServerReconciler) enqueueForArchiveStorage() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		return r.serversMatching(ctx, o.GetNamespace(), func(server *components.Server) bool {
			return specArchiveRef(server.Spec) == o.GetName()
		})
	})
}

// enqueueForBucketSecret maps a Secret event to every server of the Secret
// namespace whose effective bucket holds its static credentials in that
// Secret. A bucket names a Secret of its own namespace, so no server of
// another namespace can match. The bucket's Secret carries no owner reference
// to any server, so without this watch a rotated credential reaches the
// archive only when something unrelated triggers a reconcile.
func (r *DatabaseServerReconciler) enqueueForBucketSecret() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		key := refindex.ObjectNamespacedName(o)

		var buckets v1.ObjectStorageConfigList
		if err := r.List(
			ctx, &buckets,
			client.MatchingFields{refindex.ObjectStorageConfigSecretField: key},
		); err != nil {
			logf.FromContext(ctx).Error(err, "Could not list buckets for a Secret event", "secret", key)
			return nil
		}
		if len(buckets.Items) == 0 {
			return nil
		}

		named := make(map[string]bool, len(buckets.Items))
		for i := range buckets.Items {
			named[refindex.ObjectNamespacedName(&buckets.Items[i])] = true
		}

		return r.serversMatching(ctx, o.GetNamespace(), func(server *components.Server) bool {
			ref := specArchiveRef(server.Spec)
			return ref != "" && named[refindex.NamespacedKey(server.Namespace, ref)]
		})
	})
}

// serversMatching returns a request for every server in namespace that match
// accepts. The servers are listed in full, and fleets are small enough for
// that. A server whose status.provider does not decode is matched on its spec
// and an empty state.
func (r *DatabaseServerReconciler) serversMatching(
	ctx context.Context,
	namespace string,
	match func(*components.Server) bool,
) []reconcile.Request {
	var servers v1.DatabaseServerList
	if err := r.List(ctx, &servers, client.InNamespace(namespace)); err != nil {
		logf.FromContext(ctx).Error(err, "Could not list database servers for a referenced object event")
		return nil
	}

	var requests []reconcile.Request
	for i := range servers.Items {
		server, err := components.ReadServer(&servers.Items[i])
		if err != nil {
			server = &components.Server{DatabaseServer: &servers.Items[i]}
		}
		if match(server) {
			requests = append(requests, reconcile.Request{
				NamespacedName: client.ObjectKeyFromObject(&servers.Items[i]),
			})
		}
	}

	return requests
}

// archiveRef returns the bucket that values archive to, or the empty string
// when they archive nowhere.
func archiveRef(values components.Resolved) string {
	if values.Archive == nil {
		return ""
	}

	return values.Archive.ObjectStorageRef
}

// specArchiveRef returns the bucket that spec archives to, or the empty string
// when it asks for no point-in-time recovery or names no bucket.
func specArchiveRef(spec v1.DatabaseServerSpec) string {
	if spec.PITR == nil || spec.BackupStorage == nil {
		return ""
	}

	return spec.BackupStorage.ObjectStorageRef
}
