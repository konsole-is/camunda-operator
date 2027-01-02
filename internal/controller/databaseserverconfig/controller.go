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

// Package databaseserverconfig validates DatabaseServerConfig contracts and
// maintains their Ready condition. It never provisions anything.
package databaseserverconfig

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"time"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/validation"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/pgbootstrap"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "databaseserverconfig"

const databaseServerConfigSecretRefsField = "databaseserverconfig.spec.secretRefs"

const (
	// connectionRetryInterval is the wait before the controller retries a
	// server that it did not reach. The controller cannot watch the external
	// server, so a timed requeue is the only trigger.
	connectionRetryInterval = 30 * time.Second
	// probeInterval is how often the controller probes a reachable server
	// again. A major upgrade behind the same endpoint then reaches status
	// without a spec change.
	probeInterval = 10 * time.Minute
	// probeTimeout bounds one probe, the connection and the query together.
	// The reconcile context carries no deadline, and connect_timeout bounds
	// only the handshake. A server that accepts the connection and then
	// stalls must not hold the worker, because one stalled server would
	// then block every other DatabaseServerConfig.
	probeTimeout = 30 * time.Second
)

// DatabaseServerConfigReconciler validates DatabaseServerConfig contracts. It
// checks the CA bundle and admin credentials, reaches the server with those
// credentials, and publishes the major version and the system identifier that
// the server reports. It never provisions anything.
type DatabaseServerConfigReconciler struct {
	client.Client
	// APIReader reads directly from the API server and bypasses the cache.
	// The contract and the Secret data both need it: Secrets are watched
	// metadata-only, and a status write from a cached contract conflicts.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder

	// probe reaches the server and reads its major version and its system
	// identifier. Nil means probeServer. The tests count and stub it.
	probe func(
		ctx context.Context, cfg *v1.DatabaseServerConfig, user, password string,
	) (version, systemIdentifier string, err error)
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverconfigs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile validates the contract against the live server and maintains its
// Ready condition and the probed status fields. It never creates or mutates
// other resources. It checks the CA even when the last probe is fresh.
// If the CA cannot be read, it reports the failure and returns the read error.
func (r *DatabaseServerConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	// Live, not cached. A cached copy can carry a resourceVersion that the
	// server has moved past, and the status write of that copy conflicts.
	var cfg v1.DatabaseServerConfig
	if err := r.APIReader.Get(ctx, req.NamespacedName, &cfg); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.DatabaseServerConfig).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	cond, next, err := r.validate(ctx, &cfg)
	if err != nil && cond.Type == "" {
		return ctrl.Result{}, err
	}

	conditions.Stage(&cfg, cond)

	return ownerstatus.Flush(
		ctx,
		component.ReconcileContext{Client: r.Client, Metrics: r.Metrics, Owner: &cfg},
		ctrl.Result{RequeueAfter: next},
		err,
	)
}

// validate returns the Ready condition and the time until the next check.
// A missing CA reference or an unreadable or invalid bundle reports InvalidReference.
// MissingSecret means a Secret or key is missing or the CA Secret is being deleted.
// A failed connection reports ConnectionFailed and retries after connectionRetryInterval.
// A successful probe reports Healthy and records the version and system identifier on cfg.
// A fresh probe keeps its Ready condition while the CA remains valid.
// A Secret read error other than NotFound goes back to the caller.
func (r *DatabaseServerConfigReconciler) validate(
	ctx context.Context,
	cfg *v1.DatabaseServerConfig,
) (metav1.Condition, time.Duration, error) {
	// A spec that names another server describes another server until the next
	// probe says otherwise. The recorded version and identity belong to the
	// server the old spec named, and a consumer that keyed on the identity
	// would place the database on a server nothing reached. The whole record
	// of the probe goes, so status reads as no probe for this spec rather than
	// a probe of a server this contract no longer describes.
	//
	// The test is the endpoint and the admin credentials, not the generation.
	// Every field of this spec is writable, and the ones that carry a recovery
	// request and its answer are written on a live contract while a rollback
	// runs. Clearing the identity for those takes the contract, and every
	// Database on it, out of Ready for a write that cannot move the server.
	if probedAnotherServer(cfg) {
		cfg.Status.ServerVersion = ""
		cfg.Status.SystemIdentifier = ""
		cfg.Status.ProbedAt = nil
		cfg.Status.ProbedEndpoint = ""
		cfg.Status.ProbedSecretName = ""
		cfg.Status.ProbedSecretKeys = ""
		cfg.Status.ProbedSecretVersion = ""
	}

	failure, checkAt, err := r.validateCA(ctx, cfg)
	if failure != nil {
		var next time.Duration
		if !checkAt.IsZero() {
			next = max(time.Second, time.Until(checkAt))
		}
		return conditions.Failed(cfg, failure), next, err
	}

	ready, next, err := r.validateCredentials(ctx, cfg)
	if err != nil {
		return ready, 0, err
	}
	// A missing credential waits for a watch event, but the CA still has an expiry.
	if expiry := max(time.Second, time.Until(checkAt)); next == 0 || expiry < next {
		next = expiry
	}
	return ready, next, nil
}

func (r *DatabaseServerConfigReconciler) validateCredentials(
	ctx context.Context,
	cfg *v1.DatabaseServerConfig,
) (metav1.Condition, time.Duration, error) {
	ref := cfg.Spec.AdminCredentialsSecretRef

	secret, msg, err := secretref.Get(
		ctx, r.APIReader,
		types.NamespacedName{
			Namespace: cfg.Namespace,
			Name:      ref.Name,
		},
		ref.UsernameKey, ref.PasswordKey,
	)
	if err != nil {
		return metav1.Condition{}, 0, err
	}
	if msg != "" {
		return conditions.Ready(metav1.ConditionFalse, v1.ReasonMissingSecret, msg, cfg.Generation), 0, nil
	}

	if fresh, remaining := probeIsFresh(cfg, secret.ResourceVersion, time.Now()); fresh {
		// The recorded answer stands for this spec too, so it is re-stated for
		// the generation of this spec. A consumer that waits on Ready reads
		// the generation to tell an answer about the spec it holds from an
		// answer about the one before it.
		stands := *meta.FindStatusCondition(cfg.Status.Conditions, v1.ConditionReady)
		stands.ObservedGeneration = cfg.Generation

		return stands, remaining, nil
	}

	major, systemIdentifier, err := r.probeServer(
		ctx, cfg, string(secret.Data[ref.UsernameKey]), string(secret.Data[ref.PasswordKey]),
	)
	if err != nil {
		return conditions.Ready(
			metav1.ConditionFalse,
			v1.ReasonConnectionFailed,
			fmt.Sprintf("Connecting to %s:%d: %v", cfg.Spec.Host, cfg.Spec.Port, err),
			cfg.Generation,
		), connectionRetryInterval, nil
	}

	now := metav1.Now()
	cfg.Status.ServerVersion = major
	cfg.Status.SystemIdentifier = systemIdentifier
	cfg.Status.ProbedAt = &now
	cfg.Status.ProbedEndpoint = probedEndpoint(cfg)
	cfg.Status.ProbedSecretName = ref.Name
	cfg.Status.ProbedSecretKeys = probedSecretKeys(cfg)
	cfg.Status.ProbedSecretVersion = secret.ResourceVersion

	return conditions.Ready(
		metav1.ConditionTrue,
		v1.ReasonHealthy,
		"Reached the server. It runs PostgreSQL "+major,
		cfg.Generation,
	), probeInterval, nil
}

func (r *DatabaseServerConfigReconciler) validateCA(
	ctx context.Context,
	cfg *v1.DatabaseServerConfig,
) (*conditions.PreCheckFailure, time.Time, error) {
	ref := cfg.Spec.CASecretRef
	endpoint := probedEndpoint(cfg)
	if ref == nil {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: "Set spec.caSecretRef to the Secret and key with the CA certificates for " + endpoint,
		}, time.Time{}, nil
	}

	if len(validation.IsDNS1123Subdomain(ref.Name)) > 0 || len(validation.IsConfigMapKey(ref.Key)) > 0 {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: "Set spec.caSecretRef to a valid local Secret name and key for " + endpoint,
		}, time.Time{}, nil
	}

	key := client.ObjectKey{Namespace: cfg.Namespace, Name: ref.Name}
	secret, msg, err := secretref.Get(ctx, r.APIReader, key, ref.Key)
	if err != nil {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: fmt.Sprintf("Cannot read the CA for %s. Check access to Secret %s key %q", endpoint, key, ref.Key),
		}, time.Time{}, fmt.Errorf("reading the server CA Secret %s: %w", key, err)
	}
	if msg == "" && !secret.DeletionTimestamp.IsZero() {
		msg = fmt.Sprintf("Secret %s is being deleted", key)
	}
	if msg != "" {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonMissingSecret,
			Message: "CA for " + endpoint + ": " + msg,
		}, time.Time{}, nil
	}

	roots, err := v1.ParsePostgresCA(secret.Data[ref.Key])
	if err != nil {
		// The Secret does not change when a CA becomes valid.
		var next time.Time
		var invalid x509.CertificateInvalidError
		if errors.As(err, &invalid) && invalid.Reason == x509.Expired {
			next = invalid.Cert.NotBefore
		}
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: fmt.Sprintf("CA for %s in Secret %s key %q: %v", endpoint, key, ref.Key, err),
		}, next, nil
	}

	// A later expiry can belong to a CA that only permits client authentication.
	now := time.Now()
	var expires time.Time
	for _, root := range roots {
		if !now.Before(root.NotBefore) && !now.After(root.NotAfter) &&
			(expires.IsZero() || root.NotAfter.Before(expires)) {
			expires = root.NotAfter
		}
	}
	return nil, expires, nil
}

// probeIsFresh reports whether the recorded probe still stands for cfg as it
// is now, and for how long. A probe stands when it succeeded within the
// interval, against the endpoint and the Secret that the spec names now. In
// every other case the controller probes the server again. That is the case
// when there is no probe yet, or the last probe failed (a failed probe records
// no ProbedAt). It is also the case when the probe is stale, the spec names
// another server or another user, or the Secret changed.
func probeIsFresh(cfg *v1.DatabaseServerConfig, secretVersion string, now time.Time) (bool, time.Duration) {
	ready := meta.FindStatusCondition(cfg.Status.Conditions, v1.ConditionReady)
	if cfg.Status.ProbedAt == nil || ready == nil || ready.Status != metav1.ConditionTrue {
		return false, 0
	}
	if probedAnotherServer(cfg) {
		return false, 0
	}
	if cfg.Status.ProbedSecretVersion != secretVersion {
		return false, 0
	}
	age := now.Sub(cfg.Status.ProbedAt.Time)
	if age >= probeInterval {
		return false, 0
	}

	return true, probeInterval - age
}

// probeServer reaches the server through the injected probe, or the default.
func (r *DatabaseServerConfigReconciler) probeServer(
	ctx context.Context, cfg *v1.DatabaseServerConfig, user, password string,
) (version, systemIdentifier string, err error) {
	if r.probe != nil {
		return r.probe(ctx, cfg, user, password)
	}

	return probe(ctx, cfg, user, password)
}

// probe opens the admin connection to the server that cfg describes and reads
// the major version and the system identifier that it reports. Any failure
// means that the server, as declared, is not usable with these credentials.
// The whole probe ends within probeTimeout.
func probe(
	ctx context.Context, cfg *v1.DatabaseServerConfig, user, password string,
) (version, systemIdentifier string, err error) {
	return probeWithin(ctx, probeTimeout, cfg, user, password)
}

// probeWithin is probe with an explicit deadline for the connection and the
// queries together.
func probeWithin(
	ctx context.Context,
	timeout time.Duration,
	cfg *v1.DatabaseServerConfig,
	user, password string,
) (version, systemIdentifier string, err error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	admin, err := pgbootstrap.Connect(ctx, pgbootstrap.Connection{
		Host:     cfg.Spec.Host,
		Port:     cfg.Spec.Port,
		User:     user,
		Password: password,
	})
	if err != nil {
		return "", "", err
	}
	defer admin.Close()

	version, err = admin.ServerVersion(ctx)
	if err != nil {
		return "", "", err
	}

	systemIdentifier, err = admin.SystemIdentifier(ctx)
	if err != nil {
		return "", "", err
	}

	return version, systemIdentifier, nil
}

// probedEndpoint renders the endpoint of the spec as status records it.
func probedEndpoint(cfg *v1.DatabaseServerConfig) string {
	return fmt.Sprintf("%s:%d", cfg.Spec.Host, cfg.Spec.Port)
}

// probedSecretKeys renders the credential keys of the spec as status records
// them. One Secret can hold the credentials of more than one user, so a spec
// that reads other keys of one Secret reads another user.
func probedSecretKeys(cfg *v1.DatabaseServerConfig) string {
	ref := cfg.Spec.AdminCredentialsSecretRef

	return ref.UsernameKey + "/" + ref.PasswordKey
}

// probedAnotherServer reports whether the record of the last probe describes a
// server, or a user on it, that this spec no longer names. A contract that has
// never been probed has nothing to clear.
func probedAnotherServer(cfg *v1.DatabaseServerConfig) bool {
	return cfg.Status.ProbedAt != nil && !cfg.ProbedForCurrentSpec()
}

// SetupWithManager registers the controller, an index of CRs by referenced
// Secret, and a metadata-only Secret watch.
func (r *DatabaseServerConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.Metrics == nil {
		r.Metrics = observability.Recorder(controllerName)
	}

	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(), &v1.DatabaseServerConfig{},
		databaseServerConfigSecretRefsField, func(o client.Object) []string {
			cfg := o.(*v1.DatabaseServerConfig)
			keys := []string{refindex.NamespacedKey(cfg.Namespace, cfg.Spec.AdminCredentialsSecretRef.Name)}
			if ref := cfg.Spec.CASecretRef; ref != nil {
				keys = append(keys, refindex.NamespacedKey(cfg.Namespace, ref.Name))
			}

			return keys
		},
	); err != nil {
		return err
	}

	// Status-only updates of the contract wake nothing, its own flushes
	// included. The controller reads the spec and the Secret, and the requeue
	// sets its probe cadence.
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1.DatabaseServerConfig{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Watches(
			&corev1.Secret{},
			refindex.Enqueue(
				mgr.GetClient(), &v1.DatabaseServerConfigList{},
				databaseServerConfigSecretRefsField, refindex.ObjectNamespacedName,
			),
			builder.OnlyMetadata,
		).
		Named(controllerName).
		Complete(r)
}
