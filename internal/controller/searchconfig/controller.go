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

// Package searchconfig validates SearchConfig contracts and maintains their
// Ready condition, and their SnapshotRepositoryReady condition when the
// contract names a snapshot repository. It never provisions anything.
package searchconfig

import (
	"context"
	"fmt"
	"time"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "searchconfig"

// SecretRefsField is the index field that lists SearchConfigs by the Secrets
// they reference, keyed with refindex.NamespacedKey. Other controllers look
// SearchConfigs up by it when a Secret changes.
const SecretRefsField = "searchconfig.spec.secretRefs"

const (
	// connectionRetryInterval is the wait before the controller retries a
	// server that it did not reach, or asks again for a snapshot repository
	// that the server did not report as registered. The controller cannot
	// watch the external server, so a timed requeue is the only trigger.
	connectionRetryInterval = 30 * time.Second
	// probeInterval is how often the controller probes a reachable server
	// again. An upgrade behind the same endpoint then reaches status without
	// a spec change.
	probeInterval = 10 * time.Minute
)

// SearchConfigReconciler validates SearchConfig contracts. It checks the
// Secrets of the contract, reaches the server with them, and publishes the
// version that the server reports and whether the server has the snapshot
// repository of the contract.
type SearchConfigReconciler struct {
	client.Client
	// APIReader reads directly from the API server and bypasses the cache.
	// The contract and the Secret data both need it: Secrets are watched
	// metadata-only, and a status write from a cached contract conflicts.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder
	// Probe reads the version of the server that cfg names, through admin.
	// Nil means admin.ServerVersion. A test or a scenario that runs no
	// Elasticsearch sets it.
	Probe func(ctx context.Context, cfg *v1.SearchConfig, admin *esadmin.Client) (string, error)
	// RepositoryProbe reports whether the server that cfg names has the
	// snapshot repository of cfg.Spec.SnapshotRepository, through admin. It
	// returns false with no error only for a repository that the server
	// does not have. Nil means admin.SnapshotRepositoryExists. A test or a
	// scenario that runs no Elasticsearch sets it.
	RepositoryProbe func(ctx context.Context, cfg *v1.SearchConfig, admin *esadmin.Client) (bool, error)
}

// reachedServer is a server that answered the version probe.
type reachedServer struct {
	admin *esadmin.Client
	// engine is the name of the search engine in a condition message.
	engine string
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=searchconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchconfigs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile validates the contract against the live server and maintains its
// Ready condition, its SnapshotRepositoryReady condition, and the probed
// status fields. It never creates or mutates other resources.
func (r *SearchConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	// Live, not cached. A cached copy can carry a resourceVersion that the
	// server has moved past, and the status write of that copy conflicts.
	var cfg v1.SearchConfig
	if err := r.APIReader.Get(ctx, req.NamespacedName, &cfg); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.SearchConfig).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	hadRepository := meta.FindStatusCondition(cfg.Status.Conditions, v1.ConditionSnapshotRepositoryReady) != nil
	cond, next, err := r.validate(ctx, &cfg)
	if err != nil {
		return ctrl.Result{}, err
	}

	conditions.Stage(&cfg, cond)

	// The flush records a series for each condition that the contract has,
	// and drops none. Without this, the series of the removed condition stays
	// on /metrics until the manager restarts.
	if hadRepository && meta.FindStatusCondition(cfg.Status.Conditions, v1.ConditionSnapshotRepositoryReady) == nil {
		observability.Forget(r.Metrics, cfg.GetKind(), req.NamespacedName)
	}

	return ownerstatus.Flush(
		ctx,
		component.ReconcileContext{Client: r.Client, Metrics: r.Metrics, Owner: &cfg},
		ctrl.Result{RequeueAfter: next},
		nil,
	)
}

// validate runs the documented checks of the contract and returns the Ready
// condition and the time until the next check. If the engine is unknown or
// the CA Secret holds no usable bundle, the reason is InvalidReference. If a
// Secret does not resolve, the reason is MissingSecret. If the server does
// not answer, the reason is ConnectionFailed, the next check is after
// connectionRetryInterval, and the record of the last probe stays. When the
// server answers, the reason is Healthy and validate records the version on
// cfg.
//
// validate also sets SnapshotRepositoryReady on cfg when
// cfg.Spec.SnapshotRepository is set, and removes it when the field is
// empty. The repository never changes the Ready condition. While the server
// answers and the repository is not Registered, the next check is after
// connectionRetryInterval. validate returns an error only for transient API
// failures.
func (r *SearchConfigReconciler) validate(
	ctx context.Context,
	cfg *v1.SearchConfig,
) (metav1.Condition, time.Duration, error) {
	ready, next, reached, err := r.validateServer(ctx, cfg)
	if err != nil {
		return metav1.Condition{}, 0, err
	}

	if cfg.Spec.SnapshotRepository == "" {
		setRepositoryCondition(cfg, nil)
		return ready, next, nil
	}

	repository := r.repositoryCondition(ctx, cfg, reached)
	setRepositoryCondition(cfg, &repository)
	if reached != nil && repository.Reason != v1.ReasonSnapshotRepositoryRegistered {
		next = connectionRetryInterval
	}

	return ready, next, nil
}

// validateServer returns the Ready condition of the contract, the time until
// the next check, and the server when it answered the version probe. The
// server is nil on every other path.
func (r *SearchConfigReconciler) validateServer(
	ctx context.Context,
	cfg *v1.SearchConfig,
) (metav1.Condition, time.Duration, *reachedServer, error) {
	// The record of a probe of another endpoint describes another server. A
	// consumer that compared its version would check a server that nothing
	// reached, so status reads as no probe for this spec.
	if cfg.ProbedBefore() && !cfg.ProbedForCurrentSpec() {
		cfg.Status.ServerVersion = ""
		cfg.Status.ProbedAt = nil
		cfg.Status.ProbedEndpoint = ""
	}

	storage, unknown := clusterstorage.NewSearchStorage(cfg)
	if unknown != nil {
		return conditions.Ready(
			metav1.ConditionFalse,
			v1.ReasonInvalidReference,
			unknown.Message,
			cfg.Generation,
		), 0, nil, nil
	}

	admin, failure, err := clusterstorage.SearchAdmin(ctx, r.APIReader, storage)
	if err != nil {
		return metav1.Condition{}, 0, nil, err
	}
	if failure != nil {
		return conditions.Ready(
			metav1.ConditionFalse, failure.Reason, failure.Message, cfg.Generation,
		), 0, nil, nil
	}

	version, err := r.probe(ctx, cfg, admin)
	if err != nil {
		return conditions.Ready(
			metav1.ConditionFalse,
			v1.ReasonConnectionFailed,
			fmt.Sprintf("Connecting to %s: %v", cfg.Spec.Endpoint, err),
			cfg.Generation,
		), connectionRetryInterval, nil, nil
	}

	now := metav1.Now()
	cfg.Status.ServerVersion = version
	cfg.Status.ProbedAt = &now
	cfg.Status.ProbedEndpoint = cfg.Spec.Endpoint

	return conditions.Ready(
		metav1.ConditionTrue,
		v1.ReasonHealthy,
		"Reached the server. It runs "+storage.Engine.DisplayName+" "+version,
		cfg.Generation,
	), probeInterval, &reachedServer{admin: admin, engine: storage.Engine.DisplayName}, nil
}

// repositoryCondition returns the SnapshotRepositoryReady condition for the
// repository of cfg.Spec.SnapshotRepository. A nil server means that the
// operator did not reach the server, and the reason is NotProbed. Only an
// answer that the repository does not exist is Missing: a failed question is
// NotProbed too.
func (r *SearchConfigReconciler) repositoryCondition(
	ctx context.Context,
	cfg *v1.SearchConfig,
	server *reachedServer,
) metav1.Condition {
	name := cfg.Spec.SnapshotRepository
	condition := metav1.Condition{
		Type:               v1.ConditionSnapshotRepositoryReady,
		Status:             metav1.ConditionUnknown,
		Reason:             v1.ReasonSnapshotRepositoryNotProbed,
		Message:            "The operator did not reach the server, so it did not check snapshot repository " + name,
		ObservedGeneration: cfg.Generation,
	}
	if server == nil {
		return condition
	}

	registered, err := r.repositoryProbe(ctx, cfg, server.admin)
	switch {
	case err != nil:
		condition.Message = conditions.BoundMessage(fmt.Sprintf("Checking snapshot repository %s: %v", name, err))
	case registered:
		condition.Status = metav1.ConditionTrue
		condition.Reason = v1.ReasonSnapshotRepositoryRegistered
		condition.Message = "Snapshot repository " + name + " is registered in " + server.engine
	default:
		condition.Status = metav1.ConditionFalse
		condition.Reason = v1.ReasonSnapshotRepositoryMissing
		condition.Message = server.engine + " has no snapshot repository " + name +
			". Register it, or correct spec.snapshotRepository"
	}

	return condition
}

// repositoryProbe asks through the injected RepositoryProbe, or the default.
func (r *SearchConfigReconciler) repositoryProbe(
	ctx context.Context, cfg *v1.SearchConfig, admin *esadmin.Client,
) (bool, error) {
	if r.RepositoryProbe != nil {
		return r.RepositoryProbe(ctx, cfg, admin)
	}

	return admin.SnapshotRepositoryExists(ctx, cfg.Spec.SnapshotRepository)
}

// setRepositoryCondition sets the SnapshotRepositoryReady condition of cfg to
// condition, or removes it when condition is nil.
func setRepositoryCondition(cfg *v1.SearchConfig, condition *metav1.Condition) {
	if condition == nil {
		meta.RemoveStatusCondition(&cfg.Status.Conditions, v1.ConditionSnapshotRepositoryReady)
		return
	}

	meta.SetStatusCondition(&cfg.Status.Conditions, *condition)
}

// probe reads the server version through the injected Probe, or the default.
func (r *SearchConfigReconciler) probe(
	ctx context.Context, cfg *v1.SearchConfig, admin *esadmin.Client,
) (string, error) {
	if r.Probe != nil {
		return r.Probe(ctx, cfg, admin)
	}

	return admin.ServerVersion(ctx)
}

// SetupWithManager registers the controller, an index of contracts by
// referenced Secret, and a metadata-only Secret watch.
func (r *SearchConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.Metrics == nil {
		r.Metrics = observability.Recorder(controllerName)
	}

	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(), &v1.SearchConfig{},
		SecretRefsField, func(o client.Object) []string {
			cfg := o.(*v1.SearchConfig)
			keys := []string{refindex.NamespacedKey(cfg.Namespace, cfg.Spec.CredentialsSecretRef.Name)}
			if cfg.Spec.CASecretRef != nil {
				keys = append(keys, refindex.NamespacedKey(cfg.Namespace, cfg.Spec.CASecretRef.Name))
			}
			return keys
		},
	); err != nil {
		return err
	}

	// Status-only updates of the contract wake nothing, its own flushes
	// included. The controller reads the spec and the Secrets, and the
	// requeue sets its probe cadence.
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1.SearchConfig{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Watches(
			&corev1.Secret{},
			refindex.Enqueue(
				mgr.GetClient(), &v1.SearchConfigList{},
				SecretRefsField, refindex.ObjectNamespacedName,
			),
			builder.OnlyMetadata,
		).
		Named(controllerName).
		Complete(r)
}
