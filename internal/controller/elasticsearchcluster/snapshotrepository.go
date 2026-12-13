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

package elasticsearchcluster

import (
	"context"
	"errors"
	"fmt"
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	components "github.com/konsole-is/camunda-operator/pkg/components/elasticsearchcluster"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/snapshotrepository"
)

const (
	// elasticUsername is the superuser that ECK provisions. The operator
	// registers the snapshot repository as this user, because registering one
	// needs cluster:admin/repository, which the Camunda user deliberately
	// lacks.
	elasticUsername = "elastic"
	// elasticPasswordKey is the key of that user's password inside the Secret
	// that ECK publishes for it. ECK names the key after the user.
	elasticPasswordKey = "elastic"
	// registrationTimeout bounds one registration attempt. Elasticsearch
	// verifies a repository on every registration, with every data node
	// writing a test blob, and a black-holed endpoint would otherwise hold
	// the one worker for the full HTTP timeout.
	registrationTimeout = 5 * time.Second
)

// resolveSnapshotStorage resolves the snapshot bucket of the merged spec into
// the contract and, for a contract with static credentials, the keys of its
// Secret. The bucket is read from namespace, the namespace of the cluster. It
// returns nil when the spec names no bucket, which means the cluster takes no
// part in backups.
//
// A reference that does not resolve is a pre-check failure, not an error: the
// contract, or the Secret it names, can appear later, and both are watched.
func (r *ElasticsearchClusterReconciler) resolveSnapshotStorage(
	ctx context.Context,
	namespace string,
	merged providersv1.ElasticsearchClusterSpec,
) (*eck.SnapshotStorage, error) {
	if merged.SnapshotStorageRef == "" {
		return nil, nil
	}

	bucketKey := types.NamespacedName{Namespace: namespace, Name: merged.SnapshotStorageRef}

	// The cached client: the type is watched, so the cache is current, and
	// every bucket event lands here again anyway.
	var config v1.ObjectStorageConfig
	if err := r.Get(ctx, bucketKey, &config); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidReference,
				Message: fmt.Sprintf("ObjectStorageConfig %s not found", bucketKey),
			}
		}

		return nil, fmt.Errorf("resolving snapshot storage %s: %w", bucketKey, err)
	}

	// Elasticsearch registers a repository per storage type, and the operator
	// serves all three types of the contract. What it cannot serve is a bucket
	// whose settings Elasticsearch has no way to express, and that fails the
	// reference rather than registering something that does not match the
	// bucket.
	if _, err := snapshotrepository.Resolve(&config); err != nil {
		return nil, &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: err.Error(),
		}
	}

	storage := &eck.SnapshotStorage{Config: &config}

	credentialsSecret := config.CredentialsSecret()
	if credentialsSecret == nil {
		return storage, nil
	}

	// The Secret is read live: the watch on it is metadata-only.
	key := types.NamespacedName{Namespace: credentialsSecret.Namespace, Name: credentialsSecret.Name}
	secret, msg, err := secretref.Get(ctx, r.APIReader, key, credentialsSecret.Keys...)
	if err != nil {
		return nil, fmt.Errorf("reading credentials of snapshot storage %q: %w", config.Name, err)
	}
	if msg != "" {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: msg}
	}

	credentials, err := objectstore.CredentialsFrom(&config, secret.Data)
	if err != nil {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: err.Error()}
	}
	storage.Credentials = credentials

	return storage, nil
}

// checkServiceAccount fails the pre-check when the spec names a ServiceAccount
// that the operator does not create and that does not exist. Without it every
// pod stays unschedulable, which is a slower and less obvious failure than a
// reference that reports itself. The failure is unwatched: a foreign
// ServiceAccount carries no reference back to the cluster, so only a requeue
// notices its creation.
func (r *ElasticsearchClusterReconciler) checkServiceAccount(
	ctx context.Context,
	cluster *providersv1.ElasticsearchCluster,
	merged providersv1.ElasticsearchClusterSpec,
) error {
	if merged.ServiceAccount.Creates() {
		return nil
	}

	name := components.ServiceAccountName(cluster, merged)
	key := types.NamespacedName{Namespace: cluster.Namespace, Name: name}
	if err := r.APIReader.Get(ctx, key, &corev1.ServiceAccount{}); err != nil {
		if apierrors.IsNotFound(err) {
			return conditions.NewUnwatchedFailure(
				v1.ReasonInvalidReference,
				fmt.Sprintf("ServiceAccount %s not found, and serviceAccount.create is false", key),
			)
		}

		return fmt.Errorf("reading ServiceAccount %s: %w", key, err)
	}

	return nil
}

// registerSnapshotRepository converges the snapshot repository of the cluster
// in Elasticsearch and returns the condition that reports the outcome. It
// returns a zero condition when the cluster references no bucket, so nothing
// is reported for a cluster that takes no part in backups. The caller skips
// it entirely while the cluster is suspended.
//
// It records the converged name in status.snapshotRepository, which is what
// the contract publishes, and clears it for a cluster that references no
// bucket. A registration that fails leaves the record alone: the repository
// that Elasticsearch already holds is still there, and a consumer of the
// contract keeps a name it can use.
//
// A repository that already converged is not re-registered while the cluster
// and its settings are unchanged: Elasticsearch verifies a repository on every
// registration, with every data node writing a test blob. The fingerprints
// live in memory, so an operator restart re-verifies each repository once.
//
// The operator registers the repository itself, with the elastic user of ECK,
// because registering one needs cluster:admin/repository. Giving that to the
// Camunda user would defeat the narrow role it holds.
func (r *ElasticsearchClusterReconciler) registerSnapshotRepository(
	ctx context.Context,
	cluster *providersv1.ElasticsearchCluster,
	storage *eck.SnapshotStorage,
) metav1.Condition {
	if storage == nil || storage.Config == nil {
		r.forgetSnapshotRepository(cluster)
		cluster.Status.SnapshotRepository = ""

		return metav1.Condition{}
	}

	name := snapshotrepository.RepositoryName(cluster)
	config := snapshotrepository.RepositoryConfig(cluster, storage.Config)

	// The cache can hold the cluster from before the status write of the last
	// registration, so the condition of this read does not tell whether it
	// converged. The UID tells apart a cluster that was created again under the
	// same name.
	fingerprint := fmt.Sprintf("%s|%s|%+v", cluster.UID, name, config)
	key := client.ObjectKeyFromObject(cluster)
	if previous, ok := r.registeredRepositories.Load(key); ok && previous == fingerprint {
		cluster.Status.SnapshotRepository = name

		return r.repositoryCondition(
			cluster, metav1.ConditionTrue, v1.ReasonHealthy,
			fmt.Sprintf("snapshot repository %q is registered", name),
		)
	}

	admin, err := r.elasticsearchAdmin(ctx, cluster)
	if err != nil {
		var failure *conditions.PreCheckFailure
		if errors.As(err, &failure) {
			return r.repositoryCondition(cluster, metav1.ConditionFalse, failure.Reason, failure.Message)
		}

		return r.repositoryCondition(
			cluster, metav1.ConditionFalse, v1.ReasonConnectionFailed, err.Error(),
		)
	}

	registerCtx, cancel := context.WithTimeout(ctx, registrationTimeout)
	defer cancel()
	if err := admin.EnsureSnapshotRepository(registerCtx, name, config); err != nil {
		r.registeredRepositories.Delete(key)
		return r.repositoryCondition(
			cluster, metav1.ConditionFalse, v1.ReasonConnectionFailed,
			fmt.Sprintf("registering snapshot repository %q: %v", name, err),
		)
	}
	r.registeredRepositories.Store(key, fingerprint)
	cluster.Status.SnapshotRepository = name

	return r.repositoryCondition(
		cluster, metav1.ConditionTrue, v1.ReasonHealthy,
		fmt.Sprintf("snapshot repository %q is registered", name),
	)
}

// forgetSnapshotRepository drops the fingerprint of the last registration of
// cluster, so the next registerSnapshotRepository registers again.
func (r *ElasticsearchClusterReconciler) forgetSnapshotRepository(cluster *providersv1.ElasticsearchCluster) {
	r.registeredRepositories.Delete(client.ObjectKeyFromObject(cluster))
}

// repositoryCondition builds the SnapshotRepositoryReady condition of cluster.
func (r *ElasticsearchClusterReconciler) repositoryCondition(
	cluster *providersv1.ElasticsearchCluster,
	status metav1.ConditionStatus,
	reason, message string,
) metav1.Condition {
	return metav1.Condition{
		Type:               providersv1.ConditionSnapshotRepositoryReady,
		Status:             status,
		Reason:             reason,
		Message:            message,
		ObservedGeneration: cluster.Generation,
	}
}

// elasticsearchAdmin builds a client for the cluster, authenticated as the
// elastic user that ECK provisions and verified against the CA that ECK
// publishes. Both Secrets appear only once ECK has created the cluster, so a
// missing one is a pre-check failure and the reconcile retries.
func (r *ElasticsearchClusterReconciler) elasticsearchAdmin(
	ctx context.Context,
	cluster *providersv1.ElasticsearchCluster,
) (*esadmin.Client, error) {
	password, err := r.eckSecretValue(
		ctx,
		types.NamespacedName{Namespace: cluster.Namespace, Name: esv1.ElasticUserSecret(cluster.Name)},
		elasticPasswordKey,
	)
	if err != nil {
		return nil, err
	}

	ca, err := r.eckSecretValue(
		ctx,
		types.NamespacedName{Namespace: cluster.Namespace, Name: components.CACertSecretName(cluster)},
		components.CACertKey,
	)
	if err != nil {
		return nil, err
	}

	endpoint := components.HTTPEndpoint(cluster)
	if r.EndpointFor != nil {
		endpoint = r.EndpointFor(cluster)
	}

	admin, err := esadmin.New(endpoint, elasticUsername, string(password), ca)
	if err != nil {
		return nil, fmt.Errorf("building the Elasticsearch client of %q: %w", cluster.Name, err)
	}

	return admin, nil
}

// eckSecretValue reads one key of a Secret that ECK publishes, without the
// cache. A Secret or key that is absent is a pre-check failure: it appears
// once ECK has created the cluster, and nothing but a requeue notices when.
func (r *ElasticsearchClusterReconciler) eckSecretValue(
	ctx context.Context,
	key types.NamespacedName,
	dataKey string,
) ([]byte, error) {
	secret, msg, err := secretref.Get(ctx, r.APIReader, key, dataKey)
	if err != nil {
		return nil, fmt.Errorf("reading Secret %s: %w", key, err)
	}
	if msg != "" {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: msg}
	}

	return secret.Data[dataKey], nil
}

// enqueueForSnapshotStorage maps a bucket event to every cluster of the bucket
// namespace whose effective reference names it, preset-provided references
// included.
func (r *ElasticsearchClusterReconciler) enqueueForSnapshotStorage() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		return r.clustersReferencingBuckets(
			ctx, o.GetNamespace(), map[string]bool{refindex.ObjectNamespacedName(o): true},
		)
	})
}

// enqueueForBucketSecret maps a Secret event to every cluster of the Secret
// namespace whose effective bucket holds its static credentials in that
// Secret. A bucket names a Secret of its own namespace, so no cluster of
// another namespace can match. The bucket's Secret
// carries no owner reference to any cluster, so without this watch a rotated
// credential reaches the node keystore only when something unrelated triggers
// a reconcile.
func (r *ElasticsearchClusterReconciler) enqueueForBucketSecret() handler.EventHandler {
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

		return r.clustersReferencingBuckets(ctx, o.GetNamespace(), named)
	})
}

// clustersReferencingBuckets returns a request for every cluster of namespace
// whose effective bucket reference is one of buckets, keyed
// "<namespace>/<name>". A cluster resolves its bucket in its own namespace, so
// every key of buckets carries the one namespace, and no cluster outside it
// can match. The clusters of that namespace are listed in full, because the
// effective reference can come from a preset and a field index cannot resolve
// one. Fleets are small enough for that.
func (r *ElasticsearchClusterReconciler) clustersReferencingBuckets(
	ctx context.Context,
	namespace string,
	buckets map[string]bool,
) []reconcile.Request {
	var clusters providersv1.ElasticsearchClusterList
	if err := r.List(ctx, &clusters, client.InNamespace(namespace)); err != nil {
		logf.FromContext(ctx).Error(err, "Could not list clusters for a bucket event")
		return nil
	}

	var requests []reconcile.Request
	for i := range clusters.Items {
		cluster := &clusters.Items[i]
		ref := r.effectiveSnapshotStorageRef(ctx, cluster)
		if ref != "" && buckets[refindex.NamespacedKey(cluster.Namespace, ref)] {
			requests = append(requests, reconcile.Request{
				NamespacedName: client.ObjectKeyFromObject(cluster),
			})
		}
	}

	return requests
}

// effectiveSnapshotStorageRef resolves the bucket reference of cluster the
// way the reconcile does: the inline value, or the preset's when the inline
// one is unset. The watches must see through the preset, or a fleet cluster
// that inherits its bucket never hears about a credential rotation.
func (r *ElasticsearchClusterReconciler) effectiveSnapshotStorageRef(
	ctx context.Context,
	cluster *providersv1.ElasticsearchCluster,
) string {
	if cluster.Spec.SnapshotStorageRef != "" {
		return cluster.Spec.SnapshotStorageRef
	}
	if cluster.Spec.PresetRef == "" {
		return ""
	}

	var preset providersv1.ElasticsearchClusterPreset
	if err := r.Get(ctx, types.NamespacedName{Name: cluster.Spec.PresetRef}, &preset); err != nil {
		return ""
	}

	return preset.Spec.Cluster.SnapshotStorageRef
}
