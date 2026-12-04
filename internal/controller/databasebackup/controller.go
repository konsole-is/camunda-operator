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

// Package databasebackup reconciles a DatabaseBackup. It dumps one logical
// database to a bucket with a Job, and reads only the contracts: the
// DatabaseConfig, its DatabaseServerConfig, and the ObjectStorageConfig. It
// imports no code of a cluster.
//
// Admission and runtime are split. Admission holds the backup in Pending
// until its references resolve and no writer holds the database, with no
// bound. A started backup holds a reader Lease of pkg/storagewriter until no
// pod of its dump runs, so a restore of the database waits for it. A running
// backup resolves its references again before it creates the Job. A
// reference that breaks after the start holds it for the mid-run grace, then
// fails it.
//
// The files follow the steps. admit.go admits and starts a backup. dump.go
// creates and tracks the dump Job. finalizer.go removes the Job and the dump.
// This file holds what every step shares: Reconcile, the terminal phases, and
// the wiring.
package databasebackup

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/podstate"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "databasebackup"

const (
	// defaultRetryInterval paces the requeues of waiting states.
	defaultRetryInterval = 30 * time.Second
	// defaultMidRunGrace bounds how long a running backup waits on a
	// dependency that stopped resolving before the backup fails.
	defaultMidRunGrace = 10 * time.Minute

	eventReasonStarted   = "BackupStarted"
	eventReasonCompleted = "BackupCompleted"
	eventReasonFailed    = "BackupFailed"
	eventReasonCleanup   = "ArtifactCleanupFailed"
	eventActionBackup    = "Backup"
	eventActionFinalize  = "Finalize"
)

// fieldOwner is the field manager of the Jobs that the controller creates.
var fieldOwner = client.FieldOwner("camunda-operator/databasebackup")

// ArtifactBucket is the part of a bucket that the finalizer needs.
type ArtifactBucket interface {
	Delete(ctx context.Context, key string) error
	Close()
}

// hold is the domain result of one reconcile step. It says how long to wait
// before the next look, or nothing when watches carry the wake-up. Only
// Reconcile turns it into a ctrl.Result.
type hold struct {
	after time.Duration
}

var (
	// settle waits on watches alone.
	settle = hold{}
	// shortly re-enters to persist staged status before acting on it.
	shortly = hold{after: time.Second}
)

// Options configures the reconciler at construction. CLIImage and
// ClaimNamespace are required. Every other field has a default that fits
// production.
type Options struct {
	// CLIImage is the camunda-operator-cli image that the upload container
	// of the dump Job and the cleanup Job run.
	CLIImage string
	// ClaimNamespace holds the writer Leases that a backup waits on.
	ClaimNamespace string
	// OpenBucket opens the bucket for the finalizer. Nil means
	// pkg/objectstore.
	OpenBucket func(
		ctx context.Context, cfg *v1.ObjectStorageConfig, creds *objectstore.Credentials,
	) (ArtifactBucket, error)
	// RetryInterval overrides defaultRetryInterval. Zero means the default.
	RetryInterval time.Duration
	// MidRunGrace overrides defaultMidRunGrace. Zero means the default.
	MidRunGrace time.Duration
}

// withDefaults fills the zero fields of o with the production defaults. It
// errors when CLIImage or ClaimNamespace is empty.
func (o Options) withDefaults() (Options, error) {
	if o.CLIImage == "" {
		return o, errors.New("the camunda-operator-cli image is required")
	}
	if o.ClaimNamespace == "" {
		return o, errors.New("the namespace of the storage claim Leases is required")
	}
	if o.OpenBucket == nil {
		o.OpenBucket = func(
			ctx context.Context, cfg *v1.ObjectStorageConfig, creds *objectstore.Credentials,
		) (ArtifactBucket, error) {
			return objectstore.Open(ctx, cfg, creds)
		}
	}
	if o.RetryInterval <= 0 {
		o.RetryInterval = defaultRetryInterval
	}
	if o.MidRunGrace <= 0 {
		o.MidRunGrace = defaultMidRunGrace
	}

	return o, nil
}

// Reconciler drives a DatabaseBackup to a terminal phase.
type Reconciler struct {
	client.Client
	// APIReader reads without the cache. A backup decides on live state: a
	// stale writer list or a stale Job lets it dump a database that a restore
	// rewrites, or create a second Job.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the lifecycle events of the backup.
	// SetupWithManager sets it from the manager when it is nil.
	EventRecorder events.EventRecorder
	// Metrics records the condition gauge of the framework. SetupWithManager
	// sets it when it is nil.
	Metrics component.MetricsRecorder

	opts Options
}

// New returns a Reconciler with the given options. SetupWithManager applies
// their defaults and rejects an incomplete set.
func New(c client.Client, reader client.Reader, scheme *runtime.Scheme, options Options) *Reconciler {
	return &Reconciler{Client: c, APIReader: reader, Scheme: scheme, opts: options}
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=databasebackups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=databasebackups/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databasebackups/finalizers,verbs=update
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseconfigs;databaseserverconfigs;objectstorageconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=pods,verbs=list;watch
// +kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get
// +kubebuilder:rbac:groups=coordination.k8s.io,resources=leases,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// Reconcile drives one backup to a terminal phase. It is the only function
// that builds a ctrl.Result.
//
// Reconcile reads the backup live, not from the cache. A requeue that arrives
// before the informer caught up with the last flush must not start a backup
// again or create a second Job.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
	var backup v1.DatabaseBackup
	if err := r.APIReader.Get(ctx, req.NamespacedName, &backup); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.DatabaseBackup).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	if !backup.DeletionTimestamp.IsZero() {
		wait, err := r.finalize(ctx, &backup)

		return ctrl.Result{RequeueAfter: wait.after}, err
	}

	if !controllerutil.ContainsFinalizer(&backup, logicalbackup.Finalizer) {
		controllerutil.AddFinalizer(&backup, logicalbackup.Finalizer)
		if err := r.Update(ctx, &backup); err != nil {
			if apierrors.IsConflict(err) {
				return ctrl.Result{RequeueAfter: shortly.after}, nil
			}

			return ctrl.Result{}, fmt.Errorf("adding the finalizer: %w", err)
		}
	}

	rec := component.ReconcileContext{
		Client:        r.Client,
		Scheme:        r.Scheme,
		EventRecorder: r.EventRecorder,
		Metrics:       r.Metrics,
		APIReader:     r.APIReader,
		Owner:         &backup,
	}
	defer func() {
		result, err = ownerstatus.Flush(ctx, rec, result, err)
	}()

	if backup.Terminal() {
		// A backup that ends in this look keeps its reader registration until
		// the flush makes the terminal phase durable. A later look releases
		// it here, once no pod of the dump reads the database any more.
		r.stageTerminal(&backup)
		if backup.Status.Phase == v1.DatabaseBackupCompleted {
			if err := r.releaseJob(ctx, &backup); err != nil {
				return ctrl.Result{}, err
			}
		}
		stopped, err := r.stopJob(ctx, &backup)
		if err != nil {
			return ctrl.Result{}, err
		}
		if !stopped {
			return ctrl.Result{RequeueAfter: shortly.after}, nil
		}

		return ctrl.Result{}, storagewriter.ReleaseAllReaders(
			ctx, r.Client, r.APIReader, r.opts.ClaimNamespace, backup.UID,
		)
	}

	var wait hold
	switch backup.Status.Phase {
	case "", v1.DatabaseBackupPending:
		wait, err = r.admit(ctx, &backup)
	case v1.DatabaseBackupRunning:
		wait, err = r.dump(ctx, &backup)
	default:
		return ctrl.Result{}, fmt.Errorf("unknown phase %q", backup.Status.Phase)
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: wait.after}, nil
}

func (r *Reconciler) complete(backup *v1.DatabaseBackup) {
	now := metav1.Now()
	backup.Status.Phase = v1.DatabaseBackupCompleted
	backup.Status.CompletionTime = &now
	r.stageTerminal(backup)
	r.EventRecorder.Eventf(
		backup,
		nil,
		corev1.EventTypeNormal,
		eventReasonCompleted,
		eventActionBackup,
		"The dump of the database is at %s",
		backup.Status.ObjectKey,
	)
}

// fail ends the backup with message. The message often carries an external
// error of a size that the controller cannot know, such as the waiting
// message of a pod, so fail bounds it before it reaches the status.
func (r *Reconciler) fail(backup *v1.DatabaseBackup, message string) {
	now := metav1.Now()
	message = conditions.BoundMessage(message)
	backup.Status.Phase = v1.DatabaseBackupFailed
	backup.Status.CompletionTime = &now
	backup.Status.FailureMessage = message
	r.stageTerminal(backup)
	r.EventRecorder.Eventf(
		backup,
		nil,
		corev1.EventTypeWarning,
		eventReasonFailed,
		eventActionBackup,
		"The backup failed: %s",
		message,
	)
}

// stageTerminal stages the Ready condition of a terminal phase. It is
// idempotent, so a terminal backup stages it again on every look.
func (r *Reconciler) stageTerminal(backup *v1.DatabaseBackup) {
	switch backup.Status.Phase {
	case v1.DatabaseBackupCompleted:
		conditions.Stage(backup, conditions.Ready(
			metav1.ConditionTrue, v1.ReasonCompleted, "the dump is in the bucket", backup.Generation,
		))
	case v1.DatabaseBackupFailed:
		conditions.Stage(backup, conditions.Ready(
			metav1.ConditionFalse, v1.ReasonFailed, backup.Status.FailureMessage, backup.Generation,
		))
	}
}

func progressing(backup *v1.DatabaseBackup, message string) metav1.Condition {
	return conditions.Ready(metav1.ConditionFalse, v1.ReasonProgressing, message, backup.Generation)
}

// SetupWithManager applies the options and registers the controller with the
// watches: the backups, the Jobs they own, and the pods of those Jobs. A
// backup that waits on a contract or a writer looks again on a timer.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	resolved, err := r.opts.withDefaults()
	if err != nil {
		return err
	}
	r.opts = resolved

	if r.EventRecorder == nil {
		r.EventRecorder = mgr.GetEventRecorder(controllerName)
	}
	if r.Metrics == nil {
		r.Metrics = observability.Recorder(controllerName)
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&v1.DatabaseBackup{}).
		Owns(&batchv1.Job{}).
		// A Job reports nothing about a pod of its own that cannot start,
		// so the pods are watched next to the Jobs.
		Watches(
			&corev1.Pod{},
			podstate.EnqueueJobOwner(mgr.GetClient(), v1.GroupVersion.WithKind("DatabaseBackup").GroupKind()),
		).
		Named(controllerName).
		Complete(r)
}
