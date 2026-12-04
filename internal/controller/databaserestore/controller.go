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

// Package databaserestore reconciles a DatabaseRestore. It writes one dump
// back into a logical database with a Job, and reads only the contracts: the
// DatabaseConfig, its DatabaseServerConfig, the ObjectStorageConfig, and the
// DatabaseBackup of the source. It imports no code of a cluster.
//
// A restore without a controller owner of the group core.camunda.io holds
// the database through a writer Lease of pkg/storagewriter from before its
// Job starts until it ends, so no CamundaCluster starts on the database and no
// second restore writes it. A restore with such an owner registers no Lease,
// because its owner holds the database.
//
// The files follow the phases. admit.go resolves the source and the database,
// registers the writer, and starts the restore. restore.go creates and tracks
// the pg_restore Job. finalizer.go stops the Job of an ended restore and
// removes the Job and the writer Lease of a deleted one. This
// file holds what every phase shares: Reconcile, the terminal phases, and the
// wiring.
package databaserestore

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
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/podstate"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "databaserestore"

// Finalizer holds a deleted DatabaseRestore until its Job, the pods of the
// Job, and its writer Lease are gone.
const Finalizer = "core.camunda.io/database-restore"

const (
	// backupRefField indexes restores by the namespace and name of their
	// source.backupRef, so a backup that reaches Completed wakes them.
	backupRefField = "databaserestore.spec.source.backupRef"

	// defaultPollInterval paces a running restore.
	defaultPollInterval = 5 * time.Second
	// defaultRetryInterval paces a restore that waits in Pending.
	defaultRetryInterval = 30 * time.Second
	// defaultMidRunGrace bounds how long a started restore waits on a
	// dependency that stopped resolving before the restore fails.
	defaultMidRunGrace = 10 * time.Minute

	eventReasonStarted   = "RestoreStarted"
	eventReasonCompleted = "RestoreCompleted"
	eventReasonFailed    = "RestoreFailed"
	eventActionRestore   = "Restore"
)

// fieldOwner is the field manager of the Jobs that the controller creates.
var fieldOwner = client.FieldOwner("camunda-operator/databaserestore")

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

// Options tunes a Reconciler. CLIImage and ClaimNamespace are required.
type Options struct {
	// CLIImage is the camunda-operator-cli image that downloads the dump.
	CLIImage string
	// ClaimNamespace holds the writer Leases.
	ClaimNamespace string
	// PollInterval paces a running restore. Zero means five seconds.
	PollInterval time.Duration
	// RetryInterval paces a restore that waits in Pending. Zero means thirty
	// seconds.
	RetryInterval time.Duration
	// MidRunGrace bounds how long a started restore waits on a dependency
	// that stopped resolving. Zero means ten minutes.
	MidRunGrace time.Duration
}

// withDefaults fills the zero fields of o with the production configuration.
// It errors when CLIImage or ClaimNamespace is empty.
func (o Options) withDefaults() (Options, error) {
	if o.CLIImage == "" {
		return o, errors.New("the camunda-operator-cli image is required")
	}
	if o.ClaimNamespace == "" {
		return o, errors.New("the namespace of the storage claim Leases is required")
	}
	if o.PollInterval <= 0 {
		o.PollInterval = defaultPollInterval
	}
	if o.RetryInterval <= 0 {
		o.RetryInterval = defaultRetryInterval
	}
	if o.MidRunGrace <= 0 {
		o.MidRunGrace = defaultMidRunGrace
	}

	return o, nil
}

// Reconciler drives a DatabaseRestore to a terminal phase.
type Reconciler struct {
	client.Client
	// APIReader reads without the cache. A stale writer list or a stale Job
	// lets two restores write one database, or a restore create a second
	// Job.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the lifecycle events of the restore.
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

// +kubebuilder:rbac:groups=core.camunda.io,resources=databaserestores,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaserestores/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaserestores/finalizers,verbs=update
// +kubebuilder:rbac:groups=core.camunda.io,resources=databasebackups;databaseconfigs;databaseserverconfigs;objectstorageconfigs,verbs=get;list;watch
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=pods,verbs=list;watch
// +kubebuilder:rbac:groups=coordination.k8s.io,resources=leases,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// Reconcile advances the restore by at most one phase. It is the only
// function that builds a ctrl.Result. It reads the restore live, because a
// stale read of its status starts a restore again or creates a second Job.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
	var restore v1.DatabaseRestore
	if err := r.APIReader.Get(ctx, req.NamespacedName, &restore); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.DatabaseRestore).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	if !restore.DeletionTimestamp.IsZero() {
		wait, err := r.finalize(ctx, &restore)

		return ctrl.Result{RequeueAfter: wait.after}, err
	}

	if !controllerutil.ContainsFinalizer(&restore, Finalizer) {
		controllerutil.AddFinalizer(&restore, Finalizer)
		if err := r.Update(ctx, &restore); err != nil {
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
		Owner:         &restore,
	}
	defer func() {
		result, err = ownerstatus.Flush(ctx, rec, result, err)
	}()

	if restore.Terminal() {
		// A restore that ends in this look keeps its Lease until the flush
		// makes the terminal phase durable. A later look releases it here,
		// once no pod of the restore writes the database any more.
		r.stageTerminal(&restore)
		stopped, err := r.stopJob(ctx, &restore)
		if err != nil {
			return ctrl.Result{}, err
		}
		if !stopped {
			return ctrl.Result{RequeueAfter: shortly.after}, nil
		}

		return ctrl.Result{}, storagewriter.ReleaseAll(ctx, r.Client, r.APIReader, r.opts.ClaimNamespace, restore.UID)
	}

	var wait hold
	switch restore.Status.Phase {
	case "", v1.DatabaseRestorePending:
		wait, err = r.admit(ctx, &restore)
	case v1.DatabaseRestoreRestoring:
		wait, err = r.restoreDatabase(ctx, &restore)
	default:
		return ctrl.Result{}, fmt.Errorf("unknown phase %q", restore.Status.Phase)
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: wait.after}, nil
}

// standalone reports whether restore has no controller owner of the group
// core.camunda.io. Only a standalone restore holds the database itself. An
// owner of that group holds the database for it. The rule reads the group of
// the owner reference, never its kind, and an owner of any other group does
// not hold a database.
func standalone(restore *v1.DatabaseRestore) bool {
	owner := metav1.GetControllerOf(restore)
	if owner == nil {
		return true
	}
	gv, err := schema.ParseGroupVersion(owner.APIVersion)

	return err != nil || gv.Group != v1.GroupVersion.Group
}

func (r *Reconciler) complete(restore *v1.DatabaseRestore) {
	now := metav1.Now()
	restore.Status.Phase = v1.DatabaseRestoreCompleted
	restore.Status.CompletionTime = &now
	r.stageTerminal(restore)
	r.EventRecorder.Eventf(
		restore,
		nil,
		corev1.EventTypeNormal,
		eventReasonCompleted,
		eventActionRestore,
		"The database holds the dump %s",
		restore.Status.ObjectKey,
	)
}

// fail ends the restore with message, bounded before it reaches the status.
func (r *Reconciler) fail(restore *v1.DatabaseRestore, message string) {
	now := metav1.Now()
	message = conditions.BoundMessage(message)
	restore.Status.Phase = v1.DatabaseRestoreFailed
	restore.Status.CompletionTime = &now
	restore.Status.FailureMessage = message
	r.stageTerminal(restore)
	r.EventRecorder.Eventf(
		restore,
		nil,
		corev1.EventTypeWarning,
		eventReasonFailed,
		eventActionRestore,
		"The restore failed: %s",
		message,
	)
}

// stageTerminal stages the Ready condition of a terminal phase. It is
// idempotent, so a terminal restore stages it again on every look.
func (r *Reconciler) stageTerminal(restore *v1.DatabaseRestore) {
	switch restore.Status.Phase {
	case v1.DatabaseRestoreCompleted:
		conditions.Stage(restore, conditions.Ready(
			metav1.ConditionTrue, v1.ReasonCompleted, "the database holds the data of the dump", restore.Generation,
		))
	case v1.DatabaseRestoreFailed:
		conditions.Stage(restore, conditions.Ready(
			metav1.ConditionFalse, v1.ReasonFailed, restore.Status.FailureMessage, restore.Generation,
		))
	}
}

func progressing(restore *v1.DatabaseRestore, message string) metav1.Condition {
	return conditions.Ready(metav1.ConditionFalse, v1.ReasonProgressing, message, restore.Generation)
}

// SetupWithManager applies the options and registers the controller, the
// index of the backup reference, and the watches: the restores, the Jobs they
// own, the pods of those Jobs, and the DatabaseBackups they read.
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

	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(),
		&v1.DatabaseRestore{},
		backupRefField,
		func(obj client.Object) []string {
			restore := obj.(*v1.DatabaseRestore)
			if restore.Spec.Source.BackupRef == nil {
				return nil
			}

			return []string{refindex.NamespacedKey(restore.Namespace, restore.Spec.Source.BackupRef.Name)}
		},
	); err != nil {
		return fmt.Errorf("indexing DatabaseRestore by source.backupRef: %w", err)
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&v1.DatabaseRestore{}).
		Owns(&batchv1.Job{}).
		// A Job reports nothing about a pod of its own that cannot start,
		// so the pods are watched next to the Jobs.
		Watches(
			&corev1.Pod{},
			podstate.EnqueueJobOwner(mgr.GetClient(), v1.GroupVersion.WithKind("DatabaseRestore").GroupKind()),
		).
		Watches(
			&v1.DatabaseBackup{},
			refindex.Enqueue(mgr.GetClient(), &v1.DatabaseRestoreList{}, backupRefField, refindex.ObjectNamespacedName),
		).
		Named(controllerName).
		Complete(r)
}
