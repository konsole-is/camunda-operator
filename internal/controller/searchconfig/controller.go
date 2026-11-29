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
// Ready condition. It never provisions anything.
package searchconfig

import (
	"context"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "searchconfig"

// SecretRefsField is the index field that lists SearchConfigs by the Secrets
// they reference, keyed with refindex.NamespacedKey. Other controllers look
// SearchConfigs up by it when a Secret changes.
const SecretRefsField = "searchconfig.spec.secretRefs"

// SearchConfigReconciler validates SearchConfig contracts and maintains their
// Ready condition.
type SearchConfigReconciler struct {
	client.Client
	// APIReader reads directly from the API server and bypasses the cache.
	// Secret data needs it, because Secrets are watched metadata-only.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=searchconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=searchconfigs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile checks the Secrets of the contract and maintains its Ready
// condition. It never creates or mutates other resources.
func (r *SearchConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var cfg v1.SearchConfig
	if err := r.Get(ctx, req.NamespacedName, &cfg); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.SearchConfig).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	cond, err := r.validate(ctx, &cfg)
	if err != nil {
		return ctrl.Result{}, err
	}

	conditions.Stage(&cfg, cond)

	return ownerstatus.Flush(
		ctx,
		component.ReconcileContext{Client: r.Client, Metrics: r.Metrics, Owner: &cfg},
		ctrl.Result{},
		nil,
	)
}

// validate checks the credentials Secret and, when set, the CA Secret.
func (r *SearchConfigReconciler) validate(ctx context.Context, cfg *v1.SearchConfig) (metav1.Condition, error) {
	creds := cfg.Spec.CredentialsSecretRef
	msg, err := secretref.CheckKeys(
		ctx, r.APIReader,
		types.NamespacedName{Namespace: cfg.Namespace, Name: creds.Name},
		creds.UsernameKey, creds.PasswordKey,
	)
	if err != nil {
		return metav1.Condition{}, err
	}
	if msg != "" {
		return conditions.Ready(metav1.ConditionFalse, v1.ReasonMissingSecret, msg, cfg.Generation), nil
	}

	if ca := cfg.Spec.CASecretRef; ca != nil {
		msg, err := secretref.CheckKeys(
			ctx, r.APIReader,
			types.NamespacedName{Namespace: cfg.Namespace, Name: ca.Name}, ca.Key,
		)
		if err != nil {
			return metav1.Condition{}, err
		}
		if msg != "" {
			return conditions.Ready(metav1.ConditionFalse, v1.ReasonMissingSecret, msg, cfg.Generation), nil
		}
	}

	return conditions.Ready(metav1.ConditionTrue, v1.ReasonHealthy, "All checks passed", cfg.Generation), nil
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

	return ctrl.NewControllerManagedBy(mgr).
		For(&v1.SearchConfig{}).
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
