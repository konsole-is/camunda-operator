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

// Package elasticsearchcluster reconciles the ElasticsearchCluster CR. The
// controller merges the preset and the release into the spec, drives the ECK
// operator through a rendered Elasticsearch CR, generates the file-realm
// credentials, and publishes the SearchConfig.
package elasticsearchcluster

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	components "github.com/konsole-is/camunda-operator/pkg/components/elasticsearchcluster"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/credentials"
	"github.com/konsole-is/camunda-operator/pkg/grace"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/eckelasticsearch"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "elasticsearchcluster"

// elasticsearchClusterPresetRefField indexes ElasticsearchClusters by
// spec.presetRef, so a preset edit enqueues every cluster that references it.
const elasticsearchClusterPresetRefField = "elasticsearchcluster.spec.presetRef"

// elasticsearchClusterReleaseRefField indexes ElasticsearchClusters by
// spec.releaseRef, so a release edit enqueues every cluster that references it.
const elasticsearchClusterReleaseRefField = "elasticsearchcluster.spec.releaseRef"

// eventReasonStorageShrinkIgnored is the Warning event that the controller
// records when the merged storageSize is below the data volume size and the
// ECK CR that it applies does not carry that request yet. It keeps the
// volume size, because Elasticsearch data volumes cannot be reduced in place.
const eventReasonStorageShrinkIgnored = "StorageShrinkIgnored"

// eventActionResize is the action of the events that the controller records
// about the size of the data volumes.
const eventActionResize = "Resize"

// eventReasonStorageClassChangeIgnored is the Warning event for a requested
// storageClassName that the data volume claim of the applied ECK CR does not
// take.
const eventReasonStorageClassChangeIgnored = "StorageClassChangeIgnored"

const eventActionApply = "Apply"

// defaultRetryInterval is how long the controller waits before it looks again
// at something that no watch reports. Three things need it: a foreign
// ServiceAccount, the Secrets that ECK publishes once the cluster serves, and
// an Elasticsearch that does not answer yet. The first two are objects that
// this controller does not own, so a watch on them needs an explicit mapping
// back to the cluster, and nobody has wired one. An Elasticsearch that does
// not answer is no object, so there is nothing to watch.
const defaultRetryInterval = 30 * time.Second

// ElasticsearchClusterReconciler provisions an Elasticsearch cluster through
// the external ECK operator. It renders an ECK Elasticsearch CR, generates the
// file-realm credentials, and publishes a SearchConfig in the namespace of
// the CR.
type ElasticsearchClusterReconciler struct {
	client.Client
	// APIReader reads without the cache. The credential Secrets must be read
	// live.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the component lifecycle events. SetupWithManager
	// sets it from the manager.
	EventRecorder events.EventRecorder
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder

	// componentClient is the uncached client that the ocf components
	// reconcile through, wrapped for ECK apply sanitization. SetupWithManager
	// builds it. The cached client of the manager must not be used here: the
	// typed Gets of ocf start a cluster-wide Secret informer, which breaks
	// the metadata-only Secret posture of the operator.
	componentClient client.Client
	// restMapper resolves whether the cluster serves the ServiceMonitor and
	// the ECK Elasticsearch kinds. SetupWithManager sets it from the manager.
	restMapper meta.RESTMapper
	// eckInstalled records whether the cluster served the ECK Elasticsearch
	// kind when SetupWithManager ran. The watch on that kind is registered
	// then or never, so the answer is fixed for the life of the process: a
	// reconcile without ECK reports ECKNotInstalled instead of applying a
	// resource that nothing watches.
	eckInstalled bool

	// EndpointFor returns the Elasticsearch endpoint of a cluster. Nil means
	// the in-cluster HTTPS Service that components.HTTPEndpoint names. Tests
	// point it at a fake, because no Service resolves inside envtest.
	EndpointFor func(*providersv1.ElasticsearchCluster) string

	// RetryInterval overrides how long the controller waits on something no
	// watch reports. Zero means defaultRetryInterval; tests shorten it.
	RetryInterval time.Duration

	// GracePeriods are the grace periods of the elasticsearch component,
	// which uses the datastore period, and of the metrics exporter, which
	// uses the workload period. The zero value keeps both on their progress
	// reason.
	GracePeriods grace.Periods

	// registeredRepositories remembers, per cluster, a fingerprint of the
	// last repository registration that converged, so an unchanged repository
	// is not re-verified on every reconcile. In-memory on purpose: a restart
	// re-verifies each repository once.
	registeredRepositories sync.Map
}

// +kubebuilder:rbac:groups=providers.camunda.io,resources=elasticsearchclusters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=providers.camunda.io,resources=elasticsearchclusters/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=providers.camunda.io,resources=elasticsearchclusters/finalizers,verbs=update
// +kubebuilder:rbac:groups=providers.camunda.io,resources=elasticsearchclusterpresets,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundareleases,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchconfigs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=objectstorageconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=elasticsearch.k8s.elastic.co,resources=elasticsearches,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=monitoring.coreos.com,resources=servicemonitors,verbs=get;list;watch;create;update;patch;delete

// Reconcile converges an ElasticsearchCluster. It resolves the preset and the
// release, runs the pre-checks, reconciles the credentials, elasticsearch,
// storage-contract, and metrics components in dependency order, and derives
// the CR-level Ready condition.
//
// Status is written once per reconcile. The components and conditions.Stage
// stage conditions on the in-memory cluster, and the deferred FlushStatus
// persists them together.
func (r *ElasticsearchClusterReconciler) Reconcile(
	ctx context.Context,
	req ctrl.Request,
) (result ctrl.Result, err error) {
	var cluster providersv1.ElasticsearchCluster
	if err := r.Get(ctx, req.NamespacedName, &cluster); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(providersv1.ElasticsearchCluster).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	recCtx := component.ReconcileContext{
		Client:        r.componentClient,
		Scheme:        r.Scheme,
		EventRecorder: r.EventRecorder,
		Metrics:       r.Metrics,
		APIReader:     r.APIReader,
		Owner:         &cluster,
	}
	defer func() {
		result, err = ownerstatus.Flush(ctx, recCtx, result, err)
	}()

	merged, storage, err := r.preCheck(ctx, &cluster)
	var failure *conditions.PreCheckFailure
	if errors.As(err, &failure) {
		// The repository condition cannot be trusted through a failed
		// pre-check: the bucket resolution it depends on just failed, and a
		// True left standing would assert a registration nobody can verify.
		meta.RemoveStatusCondition(cluster.GetStatusConditions(), providersv1.ConditionSnapshotRepositoryReady)
		r.forgetSnapshotRepository(&cluster)
		conditions.Stage(&cluster, conditions.Failed(&cluster, failure))

		// Only an unwatched failure needs a timer; everything else the
		// pre-checks resolve re-enqueues through a watch.
		var unwatched *conditions.UnwatchedPreCheckFailure
		if errors.As(err, &unwatched) {
			return ctrl.Result{RequeueAfter: r.retryInterval()}, nil
		}
		return ctrl.Result{}, nil
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	cluster.Status.Version = merged.Version

	existing, err := r.dataVolumes(ctx, &cluster)
	if err != nil {
		return ctrl.Result{}, err
	}
	requested := components.RequestedStorage{
		Size:             r.keepAppliedStorageSize(&cluster, &merged, existing),
		StorageClassName: r.keepAppliedStorageClass(&cluster, &merged, existing),
	}

	core, metrics, err := r.buildComponents(ctx, &cluster, merged, requested, storage)
	if err != nil {
		return ctrl.Result{}, err
	}
	comps := append(core, metrics)

	// The metrics exporter is auxiliary: it keeps its own MetricsReady
	// condition and stays out of Ready, so a broken exporter never marks the
	// cluster not ready and a disabled one never shows up on it.
	reconcileErr := reconcileComponents(ctx, recCtx, comps)

	// Registration runs after the components, because it needs the cluster
	// that the elasticsearch component applies to be serving. A suspended
	// cluster is deleted: there is nothing to register, nothing to assert,
	// and the existing repository condition stays as the last known state.
	retryRepository := false
	if merged.Suspend {
		conditions.Stage(&cluster, conditions.Aggregate(&cluster, core...))
	} else {
		repository := r.registerSnapshotRepository(ctx, &cluster, storage)
		conditions.Stage(&cluster, readyWithRepository(&cluster, repository, core))
		// Nothing reports that registration became possible, so a failed
		// registration retries until it succeeds. The two failures it can
		// report are both unwatched. MissingSecret waits on the Secrets
		// that ECK owns, and Owns does not report those. ConnectionFailed
		// waits on Elasticsearch answering, which is not an object at all.
		//
		// The default is deliberately to retry. A cluster that stays broken
		// costs one registration attempt per interval, which is ordinary. A
		// missed retry leaves the cluster not ready until something
		// unrelated writes its status. Narrow this only for a reason that a
		// watch really re-enqueues, and name that watch here.
		retryRepository = repository.Type != "" && repository.Status != metav1.ConditionTrue
	}

	volumes, err := r.dataVolumes(ctx, &cluster)
	if err != nil {
		return ctrl.Result{}, errors.Join(reconcileErr, err)
	}
	cluster.Status.Volumes = volumes.volumes

	if reconcileErr != nil {
		return ctrl.Result{}, reconcileErr
	}

	var wait time.Duration
	if retryRepository {
		wait = r.retryInterval()
	}

	if graceWait, ok := grace.Remaining(&cluster, comps...); ok {
		wait = grace.Sooner(wait, graceWait)
	}

	return ctrl.Result{RequeueAfter: wait}, nil
}

// preCheck resolves the preset and the release and validates the merged spec.
// It returns the merged spec. A failed check returns a
// *conditions.PreCheckFailure that carries its Ready reason. An operator that
// started without the ECK CRDs reports ECKNotInstalled. A dangling presetRef
// or releaseRef, an incomplete merge, and a version below the floor all report
// InvalidReference. Any other error is a transient API failure.
func (r *ElasticsearchClusterReconciler) preCheck(
	ctx context.Context,
	cluster *providersv1.ElasticsearchCluster,
) (providersv1.ElasticsearchClusterSpec, *components.SnapshotStorage, error) {
	merged := cluster.Spec

	if !r.eckInstalled {
		return merged, nil, &conditions.PreCheckFailure{
			Reason:  providersv1.ReasonECKNotInstalled,
			Message: "ECK Elasticsearch CRD not found when the operator started. Install ECK, then restart the operator",
		}
	}

	var presetSpec *providersv1.ElasticsearchClusterPresetSpec
	if cluster.Spec.PresetRef != "" {
		var preset providersv1.ElasticsearchClusterPreset
		if err := r.APIReader.Get(ctx, types.NamespacedName{Name: cluster.Spec.PresetRef}, &preset); err != nil {
			if apierrors.IsNotFound(err) {
				return merged, nil, &conditions.PreCheckFailure{
					Reason:  v1.ReasonInvalidReference,
					Message: fmt.Sprintf("ElasticsearchClusterPreset %q not found", cluster.Spec.PresetRef),
				}
			}
			return merged, nil, fmt.Errorf("resolving preset %q: %w", cluster.Spec.PresetRef, err)
		}
		presetSpec = &preset.Spec
	}

	var releaseSpec *v1.CamundaReleaseSpec
	if cluster.Spec.ReleaseRef != "" {
		var release v1.CamundaRelease
		if err := r.APIReader.Get(ctx, types.NamespacedName{Name: cluster.Spec.ReleaseRef}, &release); err != nil {
			if apierrors.IsNotFound(err) {
				return merged, nil, &conditions.PreCheckFailure{
					Reason:  v1.ReasonInvalidReference,
					Message: fmt.Sprintf("CamundaRelease %q not found", cluster.Spec.ReleaseRef),
				}
			}
			return merged, nil, fmt.Errorf("resolving release %q: %w", cluster.Spec.ReleaseRef, err)
		}
		releaseSpec = &release.Spec
	}

	merged = components.MergeSpec(cluster.Spec, presetSpec, releaseSpec)

	if err := components.ValidateMerged(merged); err != nil {
		return merged, nil, &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: err.Error(),
		}
	}

	// A suspended cluster is deleted and its pods do not run, so neither the
	// bucket nor the ServiceAccount is consulted: a Secret deleted during
	// suspension must not flap Ready, which reports Suspended by design.
	if merged.Suspend {
		return merged, nil, nil
	}

	if err := r.checkServiceAccount(ctx, cluster, merged); err != nil {
		return merged, nil, err
	}

	storage, err := r.resolveSnapshotStorage(ctx, cluster.Namespace, merged)
	if err != nil {
		return merged, nil, err
	}

	return merged, storage, nil
}

// retryInterval returns the wait before an unwatched dependency is looked at
// again.
func (r *ElasticsearchClusterReconciler) retryInterval() time.Duration {
	if r.RetryInterval > 0 {
		return r.RetryInterval
	}

	return defaultRetryInterval
}

// keepAppliedStorageSize guards against the shrinks that admission cannot
// see: a preset baseline lowered under a cluster, or an inline storageSize set
// below a size that a preset provided before. It compares the merged size
// against the largest data volume in volumes. If the merged size is smaller,
// it keeps the existing size in merged, because Elasticsearch data volumes
// cannot be reduced in place. It records a Warning event while the applied ECK
// CR does not carry the request, except while the cluster is suspended or the
// CR has another owner. It returns the size for the requested size annotation.
func (r *ElasticsearchClusterReconciler) keepAppliedStorageSize(
	cluster *providersv1.ElasticsearchCluster,
	merged *providersv1.ElasticsearchClusterSpec,
	volumes dataVolumes,
) *resource.Quantity {
	requested := merged.StorageSize
	largest := volumes.largest()
	if largest == nil || requested == nil || requested.Cmp(*largest) >= 0 {
		return requested
	}
	merged.StorageSize = largest

	// A CR that another owner controls never takes the request.
	if volumes.foreign || volumes.requestApplied(*requested) {
		return requested
	}

	// A suspension can be cancelled before it deletes the CR. The CR then
	// keeps its old request, so the next reconcile records the event.
	if merged.Suspend {
		return volumes.requestedSize()
	}

	r.EventRecorder.Eventf(
		cluster,
		nil,
		corev1.EventTypeWarning,
		eventReasonStorageShrinkIgnored,
		eventActionResize,
		"storageSize %s is below the existing data volume size %s; keeping %s, Elasticsearch data volumes cannot be reduced",
		requested,
		largest,
		largest,
	)

	return requested
}

// dataVolumes are the data volumes that the cluster has: one entry per data
// PersistentVolumeClaim that reports a capacity, sorted by name, and the spec
// of the data claim and the requested storage annotations of the applied ECK
// CR when that CR exists. requestedClass is nil when the CR has no requested class
// annotation. foreign is true for a CR that another owner controls.
type dataVolumes struct {
	volumes        []v1.VolumeStatus
	applied        *corev1.PersistentVolumeClaimSpec
	requested      string
	requestedClass *string
	foreign        bool
}

// largest returns the largest of the claim capacities and the applied claim
// size, or nil when neither exists. It is the size that a rendered claim must
// not go below.
func (d dataVolumes) largest() *resource.Quantity {
	var largest *resource.Quantity
	if d.applied != nil {
		if size, ok := d.applied.Resources.Requests[corev1.ResourceStorage]; ok {
			largest = &size
		}
	}
	for i := range d.volumes {
		if largest == nil || d.volumes[i].Capacity.Cmp(*largest) > 0 {
			largest = &d.volumes[i].Capacity
		}
	}
	return largest
}

// requestedSize returns the requested storage size that the applied ECK CR
// carries, or nil when there is no CR or it carries none.
func (d dataVolumes) requestedSize() *resource.Quantity {
	requested, err := resource.ParseQuantity(d.requested)
	if err != nil {
		return nil
	}
	return &requested
}

// requestApplied reports whether the applied ECK CR already carries size as
// its requested storage size.
func (d dataVolumes) requestApplied(size resource.Quantity) bool {
	requested := d.requestedSize()
	return requested != nil && requested.Cmp(size) == 0
}

func (d dataVolumes) classRequestApplied(class *string) bool {
	return ptr.Equal(d.requestedClass, class)
}

// keepAppliedStorageClass keeps in merged the class of the data volume claim
// of the applied ECK CR. It records a Warning event while that CR does not
// carry the request, except while the cluster is suspended or the CR has
// another owner. It returns the class for the requested class annotation.
func (r *ElasticsearchClusterReconciler) keepAppliedStorageClass(
	cluster *providersv1.ElasticsearchCluster,
	merged *providersv1.ElasticsearchClusterSpec,
	volumes dataVolumes,
) *string {
	requested := merged.StorageClassName
	if volumes.applied == nil || ptr.Equal(volumes.applied.StorageClassName, requested) {
		return requested
	}
	// The ECK validation webhook refuses every change of a claim except its
	// storage request.
	merged.StorageClassName = volumes.applied.StorageClassName

	// A CR that another owner controls never takes the request.
	if volumes.foreign || volumes.classRequestApplied(requested) {
		return requested
	}

	// A suspension can be cancelled before it deletes the CR. The CR then
	// keeps its old request, so the next reconcile records the event.
	if merged.Suspend {
		return volumes.requestedClass
	}

	r.EventRecorder.Eventf(
		cluster,
		nil,
		corev1.EventTypeWarning,
		eventReasonStorageClassChangeIgnored,
		eventActionApply,
		"requested storageClassName %s is not applied: the data volume claim of the Elasticsearch resource keeps the class %s, because ECK cannot change it",
		className(requested),
		className(volumes.applied.StorageClassName),
	)

	return requested
}

func className(class *string) string {
	if class == nil {
		return "(none, so the default StorageClass)"
	}

	return fmt.Sprintf("%q", *class)
}

// buildComponents builds the components in dependency order: the ones that
// make up Ready (credentials, keystore, elasticsearch, storage-contract), and
// the metrics component apart. It reads the password from the existing user
// Secret without the cache, so the password stays stable after creation. To
// rotate it, delete the Secret.
func (r *ElasticsearchClusterReconciler) buildComponents(
	ctx context.Context,
	cluster *providersv1.ElasticsearchCluster,
	merged providersv1.ElasticsearchClusterSpec,
	requested components.RequestedStorage,
	storage *components.SnapshotStorage,
) (core []*component.Component, metrics *component.Component, err error) {
	// The contract publishes the repository name only once a registration has
	// converged: a consumer that read the name earlier would snapshot against
	// a repository that does not exist. status.snapshotRepository is the
	// persisted record of that convergence. It names the repository rather
	// than counting it, so a cluster whose name this operator derives
	// differently than the one that registered it publishes nothing until the
	// new repository exists. The record also keeps the name through a
	// suspension.
	registeredName := cluster.Status.SnapshotRepository
	password, err := credentials.LookupOrNew(
		ctx, r.APIReader, client.ObjectKey{
			Namespace: cluster.Namespace, Name: components.UserSecretName(cluster),
		}, components.PasswordKey,
	)
	if err != nil {
		return nil, nil, err
	}

	credentialsComp, err := components.CredentialsComponent(cluster, password)
	if err != nil {
		return nil, nil, fmt.Errorf("building credentials component: %w", err)
	}

	keystoreComp, err := components.KeystoreComponent(cluster, storage)
	if err != nil {
		return nil, nil, fmt.Errorf("building keystore component: %w", err)
	}

	elasticsearchComp, err := components.ElasticsearchComponent(
		cluster, merged, requested, storage, r.GracePeriods.Datastore,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("building elasticsearch component: %w", err)
	}

	storageContractComp, err := components.StorageContractComponent(cluster, merged, storage, registeredName)
	if err != nil {
		return nil, nil, fmt.Errorf("building storage-contract component: %w", err)
	}

	metricsComp, err := components.MetricsComponent(
		cluster, merged, r.serviceMonitorSupported(), r.GracePeriods.Workload,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("building metrics component: %w", err)
	}

	return []*component.Component{
		credentialsComp, keystoreComp, elasticsearchComp, storageContractComp,
	}, metricsComp, nil
}

// serviceMonitorSupported reports whether the cluster serves the
// ServiceMonitor kind. On a cluster without the prometheus-operator CRDs the
// metrics component then omits the resource instead of failing every
// reconcile.
func (r *ElasticsearchClusterReconciler) serviceMonitorSupported() bool {
	if r.restMapper == nil {
		return false
	}

	_, err := r.restMapper.RESTMapping(
		schema.GroupKind{Group: "monitoring.coreos.com", Kind: "ServiceMonitor"}, "v1",
	)
	return err == nil
}

// readyWithRepository derives Ready from the components and lets a failed
// snapshot-repository registration override a True result. The repository is
// not a component, so conditions.Aggregate cannot see it, and a cluster whose
// backups cannot be written is not ready.
func readyWithRepository(
	cluster *providersv1.ElasticsearchCluster,
	repository metav1.Condition,
	core []*component.Component,
) metav1.Condition {
	ready := conditions.Aggregate(cluster, core...)
	if repository.Type == "" {
		// The cluster has no repository, now or any more. Drop a condition
		// left over from a bucket that the spec used to reference, so status
		// never asserts something the spec no longer asks for.
		meta.RemoveStatusCondition(cluster.GetStatusConditions(), providersv1.ConditionSnapshotRepositoryReady)
		return ready
	}

	meta.SetStatusCondition(cluster.GetStatusConditions(), repository)
	if repository.Status == metav1.ConditionTrue || ready.Status != metav1.ConditionTrue {
		return ready
	}

	return conditions.Ready(metav1.ConditionFalse, repository.Reason, repository.Message, cluster.Generation)
}

// dataVolumes lists the data volumes of cluster. ECK labels the claims with
// the cluster name, and the data claims carry the data volume claim name as
// prefix.
func (r *ElasticsearchClusterReconciler) dataVolumes(
	ctx context.Context,
	cluster *providersv1.ElasticsearchCluster,
) (dataVolumes, error) {
	var claims corev1.PersistentVolumeClaimList
	if err := r.List(
		ctx, &claims,
		client.InNamespace(cluster.Namespace),
		client.MatchingLabels{components.ECKClusterNameLabel: cluster.Name},
	); err != nil {
		return dataVolumes{}, fmt.Errorf("listing data volume claims of %q: %w", cluster.Name, err)
	}

	var volumes dataVolumes
	for i := range claims.Items {
		claim := &claims.Items[i]
		if !strings.HasPrefix(claim.Name, components.DataVolumeClaimName+"-") {
			continue
		}
		if capacity, ok := claim.Status.Capacity[corev1.ResourceStorage]; ok {
			volumes.volumes = append(volumes.volumes, v1.VolumeStatus{Name: claim.Name, Capacity: capacity})
		}
	}
	slices.SortFunc(volumes.volumes, func(a, b v1.VolumeStatus) int { return strings.Compare(a.Name, b.Name) })

	// Read live: a cache that missed the last apply holds an old request, and
	// the clamp reports the same shrink again.
	var es esv1.Elasticsearch
	if err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(cluster), &es); err != nil {
		// The claims count on their own during suspension, when the ECK CR
		// is deleted and the volumes stay.
		if apierrors.IsNotFound(err) {
			return volumes, nil
		}
		return dataVolumes{}, fmt.Errorf("reading applied Elasticsearch %q: %w", cluster.Name, err)
	}
	volumes.applied = appliedDataClaim(&es)
	volumes.requested = es.Annotations[components.RequestedStorageSizeAnnotation]
	if class, ok := es.Annotations[components.RequestedStorageClassAnnotation]; ok {
		volumes.requestedClass = &class
	}
	volumes.foreign = metav1.GetControllerOf(&es) != nil && !metav1.IsControlledBy(&es, cluster)

	return volumes, nil
}

// appliedDataClaim returns the spec of the data volume claim of the applied
// ECK CR, or nil when the CR has none.
func appliedDataClaim(es *esv1.Elasticsearch) *corev1.PersistentVolumeClaimSpec {
	for _, nodeSet := range es.Spec.NodeSets {
		for _, claim := range nodeSet.VolumeClaimTemplates {
			if claim.Name == components.DataVolumeClaimName {
				return &claim.Spec
			}
		}
	}

	return nil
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

// SetupWithManager registers the controller, ownership watches on the ECK CR,
// the user Secret, and the SearchConfig, a preset watch through a
// field index on spec.presetRef, and a watch on the data volume claims that
// ECK labels with the cluster name.
//
// The ECK watch is registered only when the cluster serves the ECK
// Elasticsearch kind. An informer on a kind that the API server does not
// serve fails the cache sync and stops the manager, and the operator must
// start on a cluster that uses only RDBMS storage. Without ECK the controller
// still runs and reports ECKNotInstalled on every ElasticsearchCluster. The
// decision is made once: install ECK, then restart the operator.
func (r *ElasticsearchClusterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.EventRecorder == nil {
		r.EventRecorder = mgr.GetEventRecorder(controllerName)
	}
	if r.Metrics == nil {
		r.Metrics = observability.Recorder(controllerName)
	}
	r.restMapper = mgr.GetRESTMapper()
	r.eckInstalled = r.eckSupported()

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
		r.componentClient = credentials.NewApplyClient(
			eckelasticsearch.NewApplyClient(componentClient),
		)
	}

	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(), &providersv1.ElasticsearchCluster{},
		elasticsearchClusterPresetRefField, func(o client.Object) []string {
			if ref := o.(*providersv1.ElasticsearchCluster).Spec.PresetRef; ref != "" {
				return []string{ref}
			}
			return nil
		},
	); err != nil {
		return err
	}

	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(), &providersv1.ElasticsearchCluster{},
		elasticsearchClusterReleaseRefField, func(o client.Object) []string {
			if ref := o.(*providersv1.ElasticsearchCluster).Spec.ReleaseRef; ref != "" {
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

	controller := ctrl.NewControllerManagedBy(mgr).
		For(&providersv1.ElasticsearchCluster{})
	if r.eckInstalled {
		controller = controller.Owns(&esv1.Elasticsearch{})
	} else {
		mgr.GetLogger().Info(
			"ECK Elasticsearch CRD not found, every ElasticsearchCluster reports ECKNotInstalled until ECK is installed and the operator restarts",
		)
	}

	return controller.
		Owns(&corev1.Secret{}, builder.OnlyMetadata).
		Owns(&v1.SearchConfig{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Watches(
			&providersv1.ElasticsearchClusterPreset{},
			refindex.Enqueue(
				mgr.GetClient(), &providersv1.ElasticsearchClusterList{},
				elasticsearchClusterPresetRefField, refindex.ObjectName,
			),
		).
		Watches(
			&v1.CamundaRelease{},
			refindex.Enqueue(
				mgr.GetClient(), &providersv1.ElasticsearchClusterList{},
				elasticsearchClusterReleaseRefField, refindex.ObjectName,
			),
		).
		Watches(&v1.ObjectStorageConfig{}, r.enqueueForSnapshotStorage()).
		Watches(&corev1.Secret{}, r.enqueueForBucketSecret(), builder.OnlyMetadata).
		Watches(&corev1.PersistentVolumeClaim{}, enqueueForDataClaim()).
		Named(controllerName).
		Complete(r)
}

// eckSupported reports whether the cluster serves the ECK Elasticsearch
// kind.
func (r *ElasticsearchClusterReconciler) eckSupported() bool {
	_, err := r.restMapper.RESTMapping(
		schema.GroupKind{Group: esv1.GroupVersion.Group, Kind: esv1.Kind}, esv1.GroupVersion.Version,
	)
	return err == nil
}

// enqueueForDataClaim maps a PersistentVolumeClaim event to the cluster that
// ECK labels it with, so a resize outside the spec updates status.volumes.
func enqueueForDataClaim() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
		name, ok := o.GetLabels()[components.ECKClusterNameLabel]
		if !ok {
			return nil
		}
		return []reconcile.Request{{NamespacedName: types.NamespacedName{Namespace: o.GetNamespace(), Name: name}}}
	})
}
