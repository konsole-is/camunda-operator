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

// Package eckserver reconciles each SearchServer of a class that names the
// ECK controller, and leaves every other server alone. The controller
// resolves the server with the settings of its class and its release, drives
// the external ECK operator through a rendered Elasticsearch resource,
// generates the file-realm credentials, and publishes the SearchConfig that a
// CamundaCluster consumes.
package eckserver

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/apikind"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/credentials"
	"github.com/konsole-is/camunda-operator/pkg/grace"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/eckelasticsearch"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "eckserver"

// defaultRetryInterval is the wait before a failed registration of the
// snapshot repository runs again. No watch reports what it waits on: the
// Secrets that ECK publishes once the server runs, and an Elasticsearch that
// starts to answer.
const defaultRetryInterval = 30 * time.Second

// serviceMonitorKind is the kind of the ServiceMonitor that the metrics
// component applies when the cluster serves it.
var serviceMonitorKind = monitoringv1.SchemeGroupVersion.WithKind(monitoringv1.ServiceMonitorsKind)

// resolvedSpec is everything the pre-checks resolved for one reconcile.
type resolvedSpec struct {
	values eck.Resolved
	// storage is the bucket of the server, nil when the server names none or
	// is suspended on a bucket that does not resolve.
	storage *eck.SnapshotStorage
	// contractTaken says why the SearchConfig that the server names is not
	// its own, and it is empty when the name is free or the server controls
	// it. The storage-contract component blocks while it is set.
	contractTaken string
	// clusterTaken says why the ECK resource of the name the server derives is
	// not its own, and it is empty when the name is free or the server
	// controls it. Reconcile sets it from dataVolumes, not preCheck, because
	// the clamp of the data volumes reads the same resource.
	clusterTaken string
}

// serverComponents are the components of one reconcile. ready are the ones
// that take part in Ready. The metrics component keeps its own MetricsReady
// condition, so a broken exporter never marks the server not ready and a
// disabled one never shows up on it.
type serverComponents struct {
	ready   []*component.Component
	metrics *component.Component
}

// all returns every component in reconcile order.
func (c serverComponents) all() []*component.Component {
	return append(slices.Clone(c.ready), c.metrics)
}

// Reconciler runs an Elasticsearch server through the external ECK operator.
// It renders an ECK Elasticsearch resource, generates the file-realm
// credentials, and publishes a SearchConfig in the namespace of the server.
type Reconciler struct {
	client.Client
	// APIReader reads without the cache. The settings, the release, the user
	// Secret, and the Secrets and ConfigMaps that the settings name are read
	// live: Secrets and ConfigMaps are watched with metadata only.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the component lifecycle events. SetupWithManager
	// sets it from the manager when it is nil.
	EventRecorder events.EventRecorder
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder
	// GracePeriods are the grace periods of the elasticsearch component,
	// which uses the datastore period, and of the metrics exporter, which
	// uses the workload period. The zero value keeps both on their progress
	// reason.
	GracePeriods grace.Periods
	// EndpointFor returns the Elasticsearch endpoint of a server. Nil means
	// the in-cluster HTTPS Service that eck.HTTPEndpoint names. Tests point
	// it at a fake, because no Service resolves inside envtest.
	EndpointFor func(*v1.SearchServer) string
	// RetryInterval is the wait before a failed registration of the snapshot
	// repository runs again. SetupWithManager sets defaultRetryInterval when
	// it is zero.
	RetryInterval time.Duration

	// componentClient is the uncached client that the ocf components
	// reconcile through. SetupWithManager builds it. The cached client of the
	// manager must not be used here: the typed Gets of ocf start a
	// cluster-wide Secret informer, which breaks the metadata-only Secret
	// posture of the operator.
	componentClient client.Client
	// restMapper resolves whether the cluster serves the ServiceMonitor and
	// the ECK Elasticsearch kinds. SetupWithManager sets it from the manager.
	restMapper meta.RESTMapper
	// eckInstalled records whether the cluster served the ECK Elasticsearch
	// kind when SetupWithManager ran. The watch on that kind is registered
	// then or never, so the answer is fixed for the life of the process.
	eckInstalled bool
	// registeredRepositories holds, per server, the registration of its
	// snapshot repository that last converged, so an unchanged repository is
	// not verified on every reconcile. It is in memory on purpose: a restart
	// verifies each repository once.
	registeredRepositories sync.Map
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=searchservers,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchservers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchservers/finalizers,verbs=update
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchserverclasses,verbs=get;list;watch
// +kubebuilder:rbac:groups=providers.camunda.io,resources=ecksettings,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundareleases,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchconfigs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=objectstorageconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=elasticsearch.k8s.elastic.co,resources=elasticsearches,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=monitoring.coreos.com,resources=servicemonitors,verbs=get;list;watch;create;update;patch;delete

// Reconcile converges a SearchServer of a class that this controller serves.
// A server of any other class gets no write, no event, and no metrics series.
// For a served server, it lists the fields that the class ignores, runs the
// pre-checks, keeps the size and the class of the data volumes that are
// already there, reconciles the credentials, keystore, elasticsearch,
// storage-contract, and metrics components, registers the snapshot
// repository of a server with a bucket, derives Ready from the first four
// components and the repository, and lists the data volumes in
// status.volumes. An ECK resource of the name of the server that the server
// does not control is left as it is, and the server reports ClusterTaken.
//
// Status is written once per reconcile, by the deferred flush. A failed
// pre-check applies nothing, so the resources of an earlier reconcile stay as
// they are, and it removes the SnapshotRepositoryReady condition. A taken ECK
// resource removes that condition too. A suspended server registers nothing
// and keeps that condition as it is.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
	var server v1.SearchServer
	if err := r.Get(ctx, req.NamespacedName, &server); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.SearchServer).GetKind(), req.NamespacedName)
			r.registeredRepositories.Delete(req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	class, served, err := eck.Controller.Served(ctx, r.Client, server.Spec.Class)
	if err != nil || !served {
		return ctrl.Result{}, err
	}

	recCtx := component.ReconcileContext{
		Client:        r.componentClient,
		Scheme:        r.Scheme,
		EventRecorder: r.EventRecorder,
		Metrics:       r.Metrics,
		APIReader:     r.APIReader,
		Owner:         &server,
	}
	defer func() {
		result, err = ownerstatus.Flush(ctx, recCtx, result, err)
	}()

	server.Status.IgnoredFields = eck.IgnoredFields(server.Spec)

	resolved, err := r.preCheck(ctx, &server, class)
	var failure *conditions.PreCheckFailure
	if errors.As(err, &failure) {
		// A failed pre-check leaves the bucket unresolved, so a True
		// condition asserts a registration that nobody can verify.
		meta.RemoveStatusCondition(server.GetStatusConditions(), v1.ConditionSnapshotRepositoryReady)
		r.forgetSnapshotRepository(&server)
		conditions.Stage(&server, conditions.Failed(&server, failure))
		return ctrl.Result{}, nil
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	server.Status.Version = resolved.values.Version

	existing, err := r.dataVolumes(ctx, &server)
	if err != nil {
		return ctrl.Result{}, err
	}
	resolved.clusterTaken = existing.taken
	// An ECK resource whose name was held gets the whole grace period once
	// the name is free. Otherwise the transition time of the held period ends
	// it at once.
	if resolved.clusterTaken == "" {
		grace.Restart(&server, v1.ConditionElasticsearchReady, v1.ReasonClusterTaken)
	}
	requested := eck.RequestedStorage{
		Size:             r.keepAppliedStorageSize(&server, &resolved.values, existing),
		StorageClassName: r.keepAppliedStorageClass(&server, &resolved.values, existing),
	}

	built, err := r.buildComponents(ctx, &server, resolved, requested)
	if err != nil {
		return ctrl.Result{}, err
	}

	reconcileErr := reconcileComponents(ctx, recCtx, built.all())

	if err := r.removeSupersededContracts(ctx, &server, resolved.values); err != nil {
		return ctrl.Result{}, errors.Join(reconcileErr, err)
	}

	// Read after the components: the registration keys on the UID of the ECK
	// resource that the elasticsearch component applies.
	volumes, err := r.dataVolumes(ctx, &server)
	if err != nil {
		return ctrl.Result{}, errors.Join(reconcileErr, err)
	}
	server.Status.Volumes = volumes.volumes
	// Another owner can create the ECK resource between the two reads.
	if resolved.clusterTaken == "" {
		resolved.clusterTaken = volumes.taken
	}

	// Before Ready, which reads the component conditions off the server.
	stageTakenNames(&server, resolved)

	retryRepository := false
	switch {
	case resolved.clusterTaken != "":
		// An Elasticsearch that the server does not control holds no
		// repository of this server, and the elastic user is not the
		// server's to use.
		meta.RemoveStatusCondition(server.GetStatusConditions(), v1.ConditionSnapshotRepositoryReady)
		r.forgetSnapshotRepository(&server)
		server.Status.SnapshotRepository = ""
		conditions.Stage(&server, conditions.Aggregate(&server, built.ready...))
	case resolved.values.Suspend:
		// A suspended server has no Elasticsearch, so the repository
		// condition stays as the last known state.
		conditions.Stage(&server, conditions.Aggregate(&server, built.ready...))
	default:
		repository := r.registerSnapshotRepository(ctx, &server, resolved.storage, volumes.uid)
		conditions.Stage(&server, eck.ReadyWithRepository(&server, repository, built.ready))
		// No watch reports that a registration became possible: MissingSecret
		// waits on the Secrets that ECK owns, and ConnectionFailed waits on
		// an Elasticsearch that answers.
		retryRepository = repository.Type != "" && repository.Status != metav1.ConditionTrue
	}
	// ocf ranks a reason that it does not know below every reason it reports,
	// so the aggregate hides a taken name behind a component that converges.
	if taken := takenFailure(resolved); taken != nil {
		conditions.Stage(&server, conditions.Failed(&server, taken))
	}

	if reconcileErr != nil {
		return ctrl.Result{}, reconcileErr
	}

	var wait time.Duration
	if retryRepository {
		wait = r.RetryInterval
	}
	if graceWait, ok := grace.Remaining(&server, built.all()...); ok {
		wait = grace.Sooner(wait, graceWait)
	}

	return ctrl.Result{RequeueAfter: wait}, nil
}

// buildComponents builds the components in dependency order: credentials,
// keystore, elasticsearch, and storage contract, which make up Ready, and the
// metrics component apart. The ECK resource carries requested in its
// requested storage annotations. The SearchConfig names the snapshot
// repository only once status.snapshotRepository records a registration that
// converged, because a consumer that reads the name earlier snapshots against
// a repository that does not exist. The password comes from the user Secret
// that exists, so it stays stable after creation. To rotate it, delete the
// Secret.
func (r *Reconciler) buildComponents(
	ctx context.Context,
	server *v1.SearchServer,
	resolved resolvedSpec,
	requested eck.RequestedStorage,
) (serverComponents, error) {
	values, storage := resolved.values, resolved.storage

	password, err := credentials.LookupOrNew(
		ctx, r.APIReader,
		client.ObjectKey{Namespace: server.Namespace, Name: eck.UserSecretName(server)},
		eck.PasswordKey,
	)
	if err != nil {
		return serverComponents{}, err
	}

	credentialsComp, err := eck.CredentialsComponent(server, password, resolved.clusterTaken)
	if err != nil {
		return serverComponents{}, fmt.Errorf("building credentials component: %w", err)
	}

	keystoreComp, err := eck.KeystoreComponent(server, storage, resolved.clusterTaken)
	if err != nil {
		return serverComponents{}, fmt.Errorf("building keystore component: %w", err)
	}

	elasticsearchComp, err := eck.ElasticsearchComponent(
		server, values, requested, storage, resolved.clusterTaken, r.GracePeriods.Datastore,
	)
	if err != nil {
		return serverComponents{}, fmt.Errorf("building elasticsearch component: %w", err)
	}

	contractComp, err := eck.StorageContractComponent(
		server, values, storage, server.Status.SnapshotRepository, resolved.contractTaken, resolved.clusterTaken,
	)
	if err != nil {
		return serverComponents{}, fmt.Errorf("building storage-contract component: %w", err)
	}

	serviceMonitorServed, err := apikind.Served(r.restMapper, serviceMonitorKind)
	if err != nil {
		return serverComponents{}, err
	}

	metricsComp, err := eck.MetricsComponent(
		server, values, password, serviceMonitorServed, resolved.clusterTaken, r.GracePeriods.Workload,
	)
	if err != nil {
		return serverComponents{}, fmt.Errorf("building metrics component: %w", err)
	}

	return serverComponents{
		ready:   []*component.Component{credentialsComp, keystoreComp, elasticsearchComp, contractComp},
		metrics: metricsComp,
	}, nil
}

// reconcileComponents reconciles comps in order. It continues past a failing
// component, so one failure does not stall the rest, and returns the first
// error.
func reconcileComponents(ctx context.Context, recCtx component.ReconcileContext, comps []*component.Component) error {
	var firstErr error
	for _, comp := range comps {
		if err := comp.Reconcile(ctx, recCtx); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}

// SetupWithManager registers the controller and its watches with mgr.
//
// The ECK watch is registered only when the cluster serves the ECK
// Elasticsearch kind. An informer on a kind that the API server does not
// serve fails the cache sync and stops the manager, and the operator must
// start on a cluster that runs no ECK. Without it the controller still runs
// and reports ECKNotInstalled. The decision is made once: install ECK, then
// restart the operator. The ServiceMonitor watch follows the same rule.
// A discovery failure that does not say the kind is absent fails the setup.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.EventRecorder == nil {
		r.EventRecorder = mgr.GetEventRecorder(controllerName)
	}
	if r.Metrics == nil {
		r.Metrics = observability.Recorder(controllerName)
	}
	if r.RetryInterval == 0 {
		r.RetryInterval = defaultRetryInterval
	}
	r.restMapper = mgr.GetRESTMapper()
	eckInstalled, err := apikind.Served(r.restMapper, esv1.GroupVersion.WithKind(esv1.Kind))
	if err != nil {
		return err
	}
	r.eckInstalled = eckInstalled

	if r.componentClient == nil {
		// Uncached: see the componentClient field doc. The ECK apply wrapper
		// sanitizes typed Elasticsearch patches down to the fields that the
		// ECK CRD schema declares. The credentials apply wrapper enforces the
		// precondition of a reused password, so a delete of the user Secret
		// rotates it.
		componentClient, err := client.New(mgr.GetConfig(), client.Options{
			Scheme: mgr.GetScheme(),
			Mapper: mgr.GetRESTMapper(),
		})
		if err != nil {
			return fmt.Errorf("building the component client: %w", err)
		}
		r.componentClient = credentials.NewApplyClient(eckelasticsearch.NewApplyClient(componentClient))
	}

	return r.watches(mgr)
}
