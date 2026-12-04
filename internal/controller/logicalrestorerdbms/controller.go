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

// Package logicalrestorerdbms reconciles a LogicalRestoreRDBMS. One resource
// restores one completed LogicalBackupRDBMS into one suspended
// CamundaCluster, and runs once.
//
// The phase is the resume marker, and it is persisted before the side effect
// it names. Pending holds the restore until its references resolve, the
// target is suspended, and no other operation holds the cluster.
// ValidatingCompatibility refuses a target that cannot hold the backup.
// RestoringSecondaryStorage writes the dump back into the logical database of
// the target through an owned DatabaseRestore. RestoringPrimaryStorage gives
// the brokers empty data volumes and runs the Camunda restore application on
// them, once per broker.
//
// Admission prepares the target: it claims the cluster, suspends it, waits
// for the brokers to stop, and sets spec.version to the Camunda version of the
// backup. The controller withdraws the suspension when the restore completes,
// and only when it applied that suspension itself. Every phase after
// admission reads spec.suspend again, because a target that is unsuspended
// mid-run starts its workloads over storage that the restore is rewriting.
//
// The files follow the phases. admit.go resolves the references, holds the
// restore in Pending, and takes the claim on the cluster. compatibility.go
// compares the backup against the target. secondary.go creates and mirrors
// the DatabaseRestore that rebuilds the logical database. primary.go runs the
// shared primary-storage phase of pkg/restore. finalizer.go removes the
// DatabaseRestore of a deleted restore and stops the one of an ended restore.
// This file holds what every phase shares: Reconcile, the terminal
// transitions, and the wiring.
//
// The machinery that every restore kind shares lives in pkg/restore. This
// package holds the phase vocabulary of this kind, its own rules, and the
// mapping of a driver outcome onto its phase.
package logicalrestorerdbms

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

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	"github.com/konsole-is/camunda-operator/pkg/clusterclaim"
	"github.com/konsole-is/camunda-operator/pkg/components/databaserestore"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
	"github.com/konsole-is/camunda-operator/pkg/podstate"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/restore"
)

// controllerName is the name the controller registers with controller-runtime.
// It labels its events and every metrics series it records.
const controllerName = "logicalrestorerdbms"

const consumer = "a relational restore"

const (
	// clusterRefField indexes restores by the namespace and name of their
	// targetClusterRef, so an event on a cluster wakes the restores that wait
	// for it, for example on the flip of spec.suspend.
	clusterRefField = "logicalrestorerdbms.spec.targetClusterRef"
	// backupRefField indexes restores by the namespace and name of their
	// backupRef, so a backup that reaches Completed wakes them.
	backupRefField = "logicalrestorerdbms.spec.backupRef"

	// defaultPollInterval paces a running phase.
	defaultPollInterval = 5 * time.Second
	// defaultRetryInterval paces a hold that no watch resolves.
	defaultRetryInterval = 30 * time.Second
	// defaultMidRunGrace bounds how long a started restore waits on a
	// dependency that stopped resolving before the restore fails. A restore
	// that already rewrote the logical database or deleted a broker volume
	// must reach a terminal phase, so that whoever owns the cluster learns
	// that it has to act.
	defaultMidRunGrace = 10 * time.Minute

	eventReasonWaitingForChild = "WaitingForChild"
	eventActionFinalize        = "Finalize"
)

// Options tunes a Reconciler. ClaimNamespace is required.
type Options struct {
	// ClaimNamespace holds the storage claim Leases of every CamundaCluster.
	ClaimNamespace string
	// PollInterval paces a running phase. Zero means five seconds.
	PollInterval time.Duration
	// RetryInterval paces a hold that no watch resolves. Zero means thirty
	// seconds.
	RetryInterval time.Duration
	// MidRunGrace bounds how long a started restore waits on a dependency
	// that stopped resolving. Zero means ten minutes.
	MidRunGrace time.Duration
}

// withDefaults fills the zero fields of o with the production configuration.
// It errors when ClaimNamespace is empty.
func (o Options) withDefaults() (Options, error) {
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

// Reconciler drives a LogicalRestoreRDBMS to a terminal phase.
type Reconciler struct {
	client.Client
	// APIReader reads without the cache. Every decision that rewrites the
	// logical database or deletes a broker volume reads live state. A stale
	// suspend flag, a stale claim, or a stale Job each let a restore act on a
	// cluster that moved on.
	APIReader client.Reader
	Scheme    *runtime.Scheme
	// EventRecorder publishes the lifecycle events of the restore.
	// SetupWithManager sets it from the manager when it is nil.
	EventRecorder events.EventRecorder
	// Metrics records the condition gauge and the apply counters of the
	// framework. SetupWithManager sets it when it is nil.
	Metrics component.MetricsRecorder

	opts Options
}

// New returns a Reconciler with the given options. SetupWithManager applies
// their defaults and rejects an incomplete set.
func New(c client.Client, reader client.Reader, scheme *runtime.Scheme, options Options) *Reconciler {
	return &Reconciler{Client: c, APIReader: reader, Scheme: scheme, opts: options}
}

// +kubebuilder:rbac:groups=core.camunda.io,resources=logicalrestorerdbmses,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=logicalrestorerdbmses/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=logicalrestorerdbmses/finalizers,verbs=update
// The restore prepares its own cluster: it suspends the cluster, sets the
// Camunda version of the backup, and withdraws the suspension when it
// completes. Each write is a server-side apply of one field under a field
// manager of its own, so patch is the only verb it needs on a CamundaCluster.
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaclusters,verbs=get;list;watch;patch
// +kubebuilder:rbac:groups=core.camunda.io,resources=camundaclusterpresets;searchconfigs;databaseconfigs;databaseserverconfigs;objectstorageconfigs;logicalbackuprdbmses,verbs=get;list;watch
// +kubebuilder:rbac:groups=core.camunda.io,resources=databaserestores,verbs=get;list;watch;create;delete
// +kubebuilder:rbac:groups=core.camunda.io,resources=databasebackups,verbs=get;list;watch
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch
// +kubebuilder:rbac:groups=apps,resources=replicasets;deployments,verbs=list
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=pods,verbs=list;watch
// +kubebuilder:rbac:groups=coordination.k8s.io,resources=leases,verbs=get;list;watch;create;update;patch;delete
// The cluster claim reads the resource of whichever kind holds the Lease,
// to decide whether that holder still needs the cluster. The list names every
// kind in clusterclaim.holderKinds, including the kind of this controller, so
// that it stays readable next to that map.
// +kubebuilder:rbac:groups=core.camunda.io,resources=logicalbackupelasticsearches;logicalbackuprdbmses;logicalrestoreelasticsearches;logicalrestorerdbmses;pointintimerestores,verbs=get
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// Reconcile advances the restore by at most one phase. The phase is the
// resume marker: it is persisted before the side effect it names, so a
// restore that re-enters after a crash continues where it stopped.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
	// The restore is its own state machine. A stale cached read of its status
	// re-enters a phase whose side effect already ran, and the side effects of
	// this controller erase data.
	var lrr v1.LogicalRestoreRDBMS
	if err := r.APIReader.Get(ctx, req.NamespacedName, &lrr); err != nil {
		if apierrors.IsNotFound(err) {
			observability.Forget(r.Metrics, new(v1.LogicalRestoreRDBMS).GetKind(), req.NamespacedName)
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	// The Jobs of a restore carry a controller reference to it, so the garbage
	// collector removes them with the restore.
	if !lrr.DeletionTimestamp.IsZero() {
		finalized, err := r.finalize(ctx, &lrr)

		return ctrl.Result{RequeueAfter: finalized.Wait}, err
	}
	if err := restore.AddHoldFinalizer(ctx, r.Client, &lrr); err != nil {
		return ctrl.Result{}, err
	}

	rec := component.ReconcileContext{
		Client:        r.Client,
		Scheme:        r.Scheme,
		EventRecorder: r.EventRecorder,
		Metrics:       r.Metrics,
		APIReader:     r.APIReader,
		Owner:         &lrr,
	}
	defer func() {
		result, err = ownerstatus.Flush(ctx, rec, result, err)
	}()

	if lrr.Terminal() {
		// The terminal branch that every restore kind shares. It stages the
		// recorded outcome again, and it gives the Jobs, the suspension, and
		// the claim back in the one order that frees the broker volumes. The
		// Jobs of a completed restore take more than one look to go, so an
		// answer that is not Done holds the two steps behind them.
		//
		// The writer Lease and the claim stay while the DatabaseRestore can
		// still write the database. It holds no Lease of its own.
		settled, err := ownedchild.Settled[v1.DatabaseRestore](
			ctx, r.Client, r.APIReader, &lrr, databaserestore.RestoreUIDLabel,
		)
		if err != nil {
			return ctrl.Result{}, err
		}
		if !settled {
			restore.StageTerminal(&lrr, &lrr.Status.RestoreProgress)
			conditions.AppendNote(&lrr, fmt.Sprintf(
				"The restore keeps the cluster and the database until DatabaseRestore %s has stopped", lrr.Name,
			))

			// A child that stops is polled at the pace of a running phase.
			return ctrl.Result{RequeueAfter: r.opts.PollInterval}, nil
		}
		if err := clusterclaim.KeepClaim(ctx, r.Client, &lrr, false); err != nil {
			return ctrl.Result{}, err
		}
		if err := restore.ReleaseWriters(ctx, r.Client, r.APIReader, r.opts.ClaimNamespace, &lrr); err != nil {
			return ctrl.Result{}, err
		}
		finished, err := restore.Finish(
			ctx,
			r.Client,
			r.APIReader,
			&lrr,
			labels.LogicalRestoreRDBMS(lrr.Name),
			&lrr.Status.RestoreProgress,
			lrr.Spec.TargetClusterRef.Name,
		)

		return ctrl.Result{RequeueAfter: finished.Wait}, err
	}

	if lrr.Status.Backend != "" {
		err := restore.RegisterWriter(
			ctx,
			r.Client,
			r.APIReader,
			r.opts.ClaimNamespace,
			lrr.Status.Backend,
			lrr.Status.Contract,
			&lrr,
			lrr.Status.TargetClusterUID,
		)
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	var outcome restore.Outcome
	switch lrr.Status.Phase {
	case "", v1.LogicalRestorePending:
		outcome, err = r.admit(ctx, &lrr)
	case v1.LogicalRestoreValidatingCompatibility:
		outcome, err = r.validate(ctx, &lrr)
	case v1.LogicalRestoreRestoringSecondaryStorage:
		outcome, err = r.restoreDatabase(ctx, &lrr)
	case v1.LogicalRestoreRestoringPrimaryStorage:
		outcome, err = r.restorePrimaryStorage(ctx, &lrr)
	default:
		return ctrl.Result{}, fmt.Errorf("unknown phase %q", lrr.Status.Phase)
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	// A restore in Pending without a backend writes nothing. A writer Lease of it
	// is left over from a look that crashed before its status write.
	if lrr.Status.Phase == v1.LogicalRestorePending && lrr.Status.Backend == "" {
		if err := restore.ReleaseWriters(ctx, r.Client, r.APIReader, r.opts.ClaimNamespace, &lrr); err != nil {
			return ctrl.Result{}, err
		}
	}

	// A restore that reached its terminal phase in this look keeps the claim
	// until the flush of this reconcile makes that phase durable. The look
	// that the flush wakes releases it through the branch above. A Lease that
	// outlives the phase by one look costs nothing, because the claim reports
	// a terminal holder without clusterclaim.KeepClaimAnnotation inactive. A
	// release before that point lets a second
	// operation start against a cluster whose restore the API still reports
	// as running.
	return ctrl.Result{RequeueAfter: outcome.Wait}, nil
}

// complete ends the restore. The logical database and the broker volumes now
// hold the state of the backup, and whoever owns the cluster can unsuspend it.
func (r *Reconciler) complete(lrr *v1.LogicalRestoreRDBMS) {
	lrr.Status.Phase = v1.LogicalRestoreCompleted
	restore.Complete(&lrr.Status.RestoreProgress, metav1.Now())
	restore.StageTerminal(lrr, &lrr.Status.RestoreProgress)
	r.EventRecorder.Eventf(
		lrr,
		nil,
		corev1.EventTypeNormal,
		restore.EventReasonCompleted,
		restore.EventActionRestore,
		"The restore of backup %d into CamundaCluster %s/%s finished",
		lrr.Status.BackupID,
		lrr.Namespace,
		lrr.Spec.TargetClusterRef.Name,
	)
}

// progressing stages that a phase of the restore runs.
func (r *Reconciler) progressing(lrr *v1.LogicalRestoreRDBMS, message string) {
	conditions.Stage(lrr, conditions.Ready(
		metav1.ConditionFalse, v1.ReasonProgressing, message, lrr.Generation,
	))
}

// waiting stages a pre-check failure that holds the restore in Pending. The
// restore has touched nothing, so it goes back to waiting and recovers on its
// own once the cause is gone. Nothing bounds this hold.
func (r *Reconciler) waiting(
	lrr *v1.LogicalRestoreRDBMS,
	failure *conditions.PreCheckFailure,
) restore.Outcome {
	lrr.Status.Phase = v1.LogicalRestorePending
	restore.Recovered(&lrr.Status.RestoreProgress)
	conditions.Stage(lrr, conditions.Failed(lrr, failure))

	// The watches on the cluster and on the backup resolve every hold that
	// admission reports. The timer is the safety net.
	return restore.Outcome{Wait: r.opts.RetryInterval}
}

// holdStarted holds a started restore on a dependency that stopped resolving,
// and ends it once the mid-run grace is over. The phase of this kind is the
// controller's to write, so the terminal transition happens here.
func (r *Reconciler) holdStarted(
	lrr *v1.LogicalRestoreRDBMS,
	failure *conditions.PreCheckFailure,
) restore.Outcome {
	outcome := restore.HoldRunning(
		lrr,
		&lrr.Status.RestoreProgress,
		failure,
		metav1.Now(),
		r.opts.MidRunGrace,
		r.opts.PollInterval,
	)
	if outcome.Failure != nil {
		r.fail(lrr, outcome.Failure.Reason, outcome.Failure.Message)

		return restore.Outcome{}
	}

	return outcome
}

// fail ends the restore with reason and message. Status keeps the reason, so
// every terminal look stages the same one again.
func (r *Reconciler) fail(lrr *v1.LogicalRestoreRDBMS, reason, message string) {
	lrr.Status.Phase = v1.LogicalRestoreFailed
	restore.Fail(&lrr.Status.RestoreProgress, reason, message, metav1.Now())
	restore.StageTerminal(lrr, &lrr.Status.RestoreProgress)
	r.EventRecorder.Eventf(
		lrr,
		nil,
		corev1.EventTypeWarning,
		restore.EventReasonFailed,
		restore.EventActionRestore,
		"The restore failed: %s",
		lrr.Status.FailureMessage,
	)
}

// SetupWithManager applies the options, registers the controller, the two
// field indexes, and the watches: the restores, the DatabaseRestores and the
// Jobs they own, the pods of those Jobs, the target clusters, and the backups
// they read. A suspend flip and a backup that reaches Completed both wake a
// waiting restore without a timer.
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
		&v1.LogicalRestoreRDBMS{},
		clusterRefField,
		func(obj client.Object) []string {
			lrr := obj.(*v1.LogicalRestoreRDBMS)

			return []string{refindex.NamespacedKey(lrr.Namespace, lrr.Spec.TargetClusterRef.Name)}
		},
	); err != nil {
		return fmt.Errorf("indexing LogicalRestoreRDBMS by targetClusterRef: %w", err)
	}

	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(),
		&v1.LogicalRestoreRDBMS{},
		backupRefField,
		func(obj client.Object) []string {
			lrr := obj.(*v1.LogicalRestoreRDBMS)

			return []string{refindex.NamespacedKey(lrr.Namespace, lrr.Spec.BackupRef.Name)}
		},
	); err != nil {
		return fmt.Errorf("indexing LogicalRestoreRDBMS by backupRef: %w", err)
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&v1.LogicalRestoreRDBMS{}).
		Owns(&v1.DatabaseRestore{}).
		Owns(&batchv1.Job{}).
		// A Job reports nothing about a pod of its own that cannot start,
		// so the pods are watched next to the Jobs.
		Watches(
			&corev1.Pod{},
			podstate.EnqueueJobOwner(
				mgr.GetClient(), v1.GroupVersion.WithKind("LogicalRestoreRDBMS").GroupKind(),
			),
		).
		Watches(
			&v1.CamundaCluster{},
			refindex.Enqueue(
				mgr.GetClient(),
				&v1.LogicalRestoreRDBMSList{},
				clusterRefField,
				refindex.ObjectNamespacedName,
			),
		).
		Watches(
			&v1.LogicalBackupRDBMS{},
			refindex.Enqueue(
				mgr.GetClient(),
				&v1.LogicalRestoreRDBMSList{},
				backupRefField,
				refindex.ObjectNamespacedName,
			),
		).
		Named(controllerName).
		Complete(r)
}
