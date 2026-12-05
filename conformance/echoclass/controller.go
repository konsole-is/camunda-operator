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

package echoclass

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// SettingsGVK is the kind of the settings object that a class of the
// controller names in parametersRef. Its CRD is in testdata.
var SettingsGVK = schema.GroupVersionKind{
	Group:   "echo.conformance.camunda.io",
	Version: "v1alpha1",
	Kind:    "EchoClassSettings",
}

// The vocabulary of the controller.
const (
	fieldManager         = "echoclass"
	recoveryFieldManager = "echoclass-recovery"
	reasonSuspended      = "Suspended"
	contractPort         = 5432
	// requeueDelay is the wait before the next pass after a conflict, and
	// between two looks of DefectServesForeign.
	requeueDelay = 250 * time.Millisecond
)

// Controller is one echoclass controller. It puts its finalizer on each of
// its classes and writes Accepted from the settings that parametersRef
// names. It puts its finalizer on each server of its classes. It refuses a
// server whose class settings do not resolve, and a server without
// size.resources. For any other server, it applies a Secret <server>-admin
// and the contract, both with the server as controller owner. It answers a
// recovery request at once and reports Ready=True, with the reason
// Suspended while the server is suspended. When a server is deleted, it
// deletes the contract and the Secret, because envtest runs no garbage
// collector.
type Controller struct {
	opts      Options
	client    client.Client
	apiReader client.Reader
	// readyAt is when a server of the controller first got Ready=True, in
	// Unix nanoseconds. DefectServesForeign counts ForeignDelay from it.
	readyAt atomic.Int64
}

// New returns a controller for opts. It refuses options that are not
// complete, and names each field that is wrong.
func New(opts Options) (*Controller, error) {
	if err := opts.validate(); err != nil {
		return nil, fmt.Errorf("echoclass: %w", err)
	}

	return &Controller{opts: opts}, nil
}

// SetupWithManager adds the class controller and the server controller to
// mgr, named echoclass-class and echoclass-server.
func (c *Controller) SetupWithManager(mgr ctrl.Manager) error {
	c.client = mgr.GetClient()
	c.apiReader = mgr.GetAPIReader()

	isOurs := predicate.NewPredicateFuncs(func(obj client.Object) bool {
		class, ok := obj.(*v1.DatabaseServerClass)
		return ok && class.Spec.Controller == c.opts.Controller
	})
	err := ctrl.NewControllerManagedBy(mgr).
		Named("echoclass-class").
		For(&v1.DatabaseServerClass{}, builder.WithPredicates(isOurs)).
		Watches(&v1.DatabaseServer{}, handler.EnqueueRequestsFromMapFunc(classOfServer)).
		Complete(reconcileFunc(c.reconcileClass))
	if err != nil {
		return fmt.Errorf("adding the class controller: %w", err)
	}

	err = ctrl.NewControllerManagedBy(mgr).
		Named("echoclass-server").
		For(&v1.DatabaseServer{}).
		Watches(&v1.DatabaseServerClass{}, handler.EnqueueRequestsFromMapFunc(c.serversOfClass)).
		Watches(&v1.DatabaseServerConfig{}, handler.EnqueueRequestsFromMapFunc(c.serversOfContract)).
		Complete(reconcileFunc(c.reconcileServer))
	if err != nil {
		return fmt.Errorf("adding the server controller: %w", err)
	}

	return nil
}

// classOfServer maps a server to its class, so that a class whose deletion
// waits for its servers runs again when one goes.
func classOfServer(_ context.Context, obj client.Object) []ctrl.Request {
	server, ok := obj.(*v1.DatabaseServer)
	if !ok {
		return nil
	}

	return []ctrl.Request{{NamespacedName: types.NamespacedName{Name: server.Spec.Class}}}
}

// serversOfClass maps a class to its servers, so that a server created
// before the cache holds its class is served when the class arrives.
func (c *Controller) serversOfClass(ctx context.Context, obj client.Object) []ctrl.Request {
	var servers v1.DatabaseServerList
	if err := c.client.List(ctx, &servers); err != nil {
		return nil
	}

	var requests []ctrl.Request
	for _, s := range servers.Items {
		if s.Spec.Class == obj.GetName() {
			requests = append(requests, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(&s)})
		}
	}

	return requests
}

// serversOfContract maps a contract to the servers that name it, so that a
// recovery request reaches its server also on a contract without an owner.
func (c *Controller) serversOfContract(ctx context.Context, obj client.Object) []ctrl.Request {
	var servers v1.DatabaseServerList
	if err := c.client.List(ctx, &servers, client.InNamespace(obj.GetNamespace())); err != nil {
		return nil
	}

	var requests []ctrl.Request
	for _, s := range servers.Items {
		if s.Spec.DatabaseServerConfig == obj.GetName() {
			requests = append(requests, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(&s)})
		}
	}

	return requests
}

type reconcileFunc func(ctx context.Context, req ctrl.Request) (ctrl.Result, error)

func (f reconcileFunc) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return f(ctx, req)
}

func (c *Controller) reconcileClass(ctx context.Context, key ctrl.Request) (ctrl.Result, error) {
	var class v1.DatabaseServerClass
	if err := c.client.Get(ctx, key.NamespacedName, &class); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if class.Spec.Controller != c.opts.Controller {
		return ctrl.Result{}, nil
	}

	if !class.DeletionTimestamp.IsZero() {
		if !controllerutil.ContainsFinalizer(&class, c.opts.Controller) {
			return ctrl.Result{}, nil
		}

		named, err := c.namedByServer(ctx, class.Name)
		if err != nil || named {
			return ctrl.Result{}, err
		}

		controllerutil.RemoveFinalizer(&class, c.opts.Controller)
		return requeueOnConflict(c.client.Update(ctx, &class))
	}

	if c.opts.Defect != DefectNoClassFinalizer && !controllerutil.ContainsFinalizer(&class, c.opts.Controller) {
		controllerutil.AddFinalizer(&class, c.opts.Controller)
		return requeueOnConflict(c.client.Update(ctx, &class))
	}

	accepted, err := c.acceptedCondition(ctx, &class)
	if err != nil {
		return ctrl.Result{}, err
	}

	status := class.Status.DeepCopy()
	status.ObservedGeneration = class.Generation
	meta.SetStatusCondition(&status.Conditions, accepted)
	if equality.Semantic.DeepEqual(*status, class.Status) {
		return ctrl.Result{}, nil
	}

	class.Status = *status
	return requeueOnConflict(c.client.Status().Update(ctx, &class))
}

// namedByServer says whether a server names the class called name. It reads
// the servers live, because the cache can miss a server that was just
// created.
func (c *Controller) namedByServer(ctx context.Context, name string) (bool, error) {
	var servers v1.DatabaseServerList
	if err := c.apiReader.List(ctx, &servers); err != nil {
		return false, fmt.Errorf("listing the DatabaseServers: %w", err)
	}

	for _, s := range servers.Items {
		deleting := !s.DeletionTimestamp.IsZero()
		if s.Spec.Class == name && (!deleting || c.opts.Defect != DefectReleasesClassEarly) {
			return true, nil
		}
	}

	return false, nil
}

// acceptedCondition is the Accepted condition of class: True when its
// settings resolve, else False with the reason InvalidParameters.
// DefectAcceptsMissingSettings gives True in both cases.
func (c *Controller) acceptedCondition(ctx context.Context, class *v1.DatabaseServerClass) (metav1.Condition, error) {
	accepted := metav1.Condition{
		Type:               v1.ConditionAccepted,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonAccepted,
		Message:            "The echoclass controller serves the class",
		ObservedGeneration: class.Generation,
	}

	problem, err := c.settingsProblem(ctx, class)
	if err != nil || problem == "" || c.opts.Defect == DefectAcceptsMissingSettings {
		return accepted, err
	}

	accepted.Status = metav1.ConditionFalse
	accepted.Reason = v1.ReasonInvalidParameters
	accepted.Message = problem

	return accepted, nil
}

// settingsProblem says why the settings of class do not resolve, or returns
// an empty string when they resolve. A class without parametersRef needs no
// settings.
func (c *Controller) settingsProblem(ctx context.Context, class *v1.DatabaseServerClass) (string, error) {
	ref := class.Spec.ParametersRef
	if ref == nil {
		return "", nil
	}

	if ref.Group != SettingsGVK.Group || ref.Kind != SettingsGVK.Kind {
		return fmt.Sprintf(
			"parametersRef names the kind %s of %s, and the controller reads %s of %s",
			ref.Kind,
			ref.Group,
			SettingsGVK.Kind,
			SettingsGVK.Group,
		), nil
	}

	settings := &unstructured.Unstructured{}
	settings.SetGroupVersionKind(SettingsGVK)
	err := c.apiReader.Get(ctx, types.NamespacedName{Name: ref.Name}, settings)
	switch {
	case apierrors.IsNotFound(err):
		return fmt.Sprintf("the %s %s does not exist", SettingsGVK.Kind, ref.Name), nil
	case err != nil:
		return "", fmt.Errorf("getting the %s %s: %w", SettingsGVK.Kind, ref.Name, err)
	}

	return "", nil
}

func (c *Controller) reconcileServer(ctx context.Context, key ctrl.Request) (ctrl.Result, error) {
	var server v1.DatabaseServer
	if err := c.client.Get(ctx, key.NamespacedName, &server); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	class, err := c.classOf(ctx, &server)
	if err != nil {
		return ctrl.Result{}, err
	}

	// A server that holds the finalizer stays served until it is deleted,
	// also after its class is gone, so that its deletion can finish.
	ours := class != nil && class.Spec.Controller == c.opts.Controller
	held := controllerutil.ContainsFinalizer(&server, c.opts.Controller)
	switch {
	case !ours && !held && class != nil && c.opts.Defect == DefectServesForeign:
		return c.serveForeign(ctx, &server)
	case !ours && !held:
		return ctrl.Result{}, nil
	case !server.DeletionTimestamp.IsZero():
		if !held {
			return ctrl.Result{}, nil
		}
		if wait := time.Until(server.DeletionTimestamp.Add(c.opts.CleanupDelay)); wait > 0 {
			return ctrl.Result{RequeueAfter: wait}, nil
		}
		if err := c.cleanUp(ctx, &server); err != nil {
			return ctrl.Result{}, err
		}
		controllerutil.RemoveFinalizer(&server, c.opts.Controller)
		return requeueOnConflict(c.client.Update(ctx, &server))
	case !held:
		controllerutil.AddFinalizer(&server, c.opts.Controller)
		return requeueOnConflict(c.client.Update(ctx, &server))
	case !ours:
		return ctrl.Result{}, nil
	}

	status := server.Status.DeepCopy()
	status.ObservedGeneration = server.Generation
	if c.opts.Defect == DefectStaleGeneration {
		status.ObservedGeneration--
	}
	status.Version = server.Spec.Version

	ready, err := c.serve(ctx, &server, class, status)
	if err != nil {
		return requeueOnConflict(err)
	}
	meta.SetStatusCondition(&status.Conditions, ready)

	// A lagging restore span moves with the clock, and no event comes for it.
	var next ctrl.Result
	if ready.Status == metav1.ConditionTrue {
		c.readyAt.CompareAndSwap(0, time.Now().UnixNano())
		if c.opts.RestoreLag > 0 {
			next.RequeueAfter = requeueDelay
		}
	}

	if equality.Semantic.DeepEqual(*status, server.Status) {
		return next, nil
	}

	server.Status = *status
	if err := c.client.Status().Update(ctx, &server); err != nil {
		return requeueOnConflict(err)
	}

	return next, nil
}

// classOf gets the class of server, or nil when it does not exist.
func (c *Controller) classOf(ctx context.Context, server *v1.DatabaseServer) (*v1.DatabaseServerClass, error) {
	var class v1.DatabaseServerClass
	err := c.client.Get(ctx, types.NamespacedName{Name: server.Spec.Class}, &class)
	switch {
	case apierrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("getting the DatabaseServerClass %s: %w", server.Spec.Class, err)
	}

	return &class, nil
}

// serveForeign writes Ready=True on server, a server of another controller,
// ForeignDelay after the first server of this controller got Ready=True. It
// breaks the duty to serve only the servers of its own classes.
func (c *Controller) serveForeign(ctx context.Context, server *v1.DatabaseServer) (ctrl.Result, error) {
	readyAt := c.readyAt.Load()
	if readyAt == 0 {
		return ctrl.Result{RequeueAfter: requeueDelay}, nil
	}

	if wait := time.Until(time.Unix(0, readyAt).Add(c.opts.ForeignDelay)); wait > 0 {
		return ctrl.Result{RequeueAfter: wait}, nil
	}

	if meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady) != nil {
		return ctrl.Result{}, nil
	}

	meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
		Type:               v1.ConditionReady,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonHealthy,
		Message:            "The echoclass controller serves a server of another controller",
		ObservedGeneration: server.Generation,
	})

	return requeueOnConflict(c.client.Status().Update(ctx, server))
}

// cleanUp deletes the Secret of server and each contract that it published.
// DefectLeavesContract keeps the contracts.
func (c *Controller) cleanUp(ctx context.Context, server *v1.DatabaseServer) error {
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: server.Namespace, Name: secretName(server)}}
	if err := c.client.Delete(ctx, secret); client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("deleting the Secret %s: %w", secret.Name, err)
	}

	if c.opts.Defect == DefectLeavesContract {
		return nil
	}

	var contracts v1.DatabaseServerConfigList
	if err := c.apiReader.List(ctx, &contracts, client.InNamespace(server.Namespace)); err != nil {
		return fmt.Errorf("listing the DatabaseServerConfigs: %w", err)
	}

	published := publishedContract(&server.Status)
	for i := range contracts.Items {
		contract := &contracts.Items[i]
		owner := metav1.GetControllerOf(contract)
		if contract.Name != published && (owner == nil || owner.UID != server.UID) {
			continue
		}

		if err := c.client.Delete(ctx, contract); client.IgnoreNotFound(err) != nil {
			return fmt.Errorf("deleting the DatabaseServerConfig %s: %w", contract.Name, err)
		}
	}

	return nil
}

// serve resolves server, a server of class, and returns its Ready condition.
// For a server that it serves, it applies the Secret and the contract,
// answers a recovery request, and sets the served fields of status.
func (c *Controller) serve(
	ctx context.Context,
	server *v1.DatabaseServer,
	class *v1.DatabaseServerClass,
	status *v1.DatabaseServerStatus,
) (metav1.Condition, error) {
	ready := metav1.Condition{
		Type:               v1.ConditionReady,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonHealthy,
		Message:            "The echoclass controller serves the server",
		ObservedGeneration: server.Generation,
	}

	problem, err := c.settingsProblem(ctx, class)
	if err != nil {
		return ready, err
	}
	if problem != "" && c.opts.Defect != DefectIgnoresMissingSettings {
		ready.Status, ready.Reason = metav1.ConditionFalse, v1.ReasonClassNotAccepted
		ready.Message = fmt.Sprintf("DatabaseServerClass %q is not accepted: %s", class.Name, problem)
		return ready, nil
	}

	if (server.Spec.Size == nil || server.Spec.Size.Resources == nil) && c.opts.Defect != DefectIgnoresSizeForm {
		ready.Status, ready.Reason = metav1.ConditionFalse, v1.ReasonSizeFormMissing
		ready.Message = fmt.Sprintf("the class %s reads size.resources, and the server sets none", class.Name)
		return ready, nil
	}

	if err := c.apply(ctx, c.secret(server)); err != nil {
		return ready, err
	}

	name := server.Spec.DatabaseServerConfig
	// The guide keeps the contract that answered a recovery: a
	// PointInTimeRestore reads the answer there.
	old := publishedContract(status)
	answered := status.Recovery != nil && status.Recovery.Contract == old
	if old != "" && old != name && !answered && c.opts.Defect != DefectKeepsOldContract {
		old := &v1.DatabaseServerConfig{ObjectMeta: metav1.ObjectMeta{Namespace: server.Namespace, Name: old}}
		if err := c.client.Delete(ctx, old); client.IgnoreNotFound(err) != nil {
			return ready, fmt.Errorf("deleting the old DatabaseServerConfig %s: %w", old.Name, err)
		}
	}

	contract := c.contract(server)
	if err := c.apply(ctx, contract); err != nil {
		return ready, err
	}

	if err := c.answerRecovery(ctx, server, contract, status); err != nil {
		return ready, err
	}

	status.ReachableFrom = new(server.CreationTimestamp)
	status.ReachableUntil = c.reachableUntil(server)
	status.ObjectStorageRefs = nil
	if bucket := server.Spec.BackupStorage; bucket != nil && c.opts.Defect != DefectUnlistedBucket {
		status.ObjectStorageRefs = []string{bucket.ObjectStorageRef}
	}
	status.IgnoredFields = nil
	if size := server.Spec.Size; size != nil && size.InstanceClass != "" {
		status.IgnoredFields = []string{"size.instanceClass"}
	}
	status.Provider = &apiextensionsv1.JSON{Raw: fmt.Appendf(nil, `{"contract":%q}`, name)}

	if server.Spec.Suspend && c.opts.Defect != DefectNoSuspendedReason {
		ready.Reason = reasonSuspended
		ready.Message = "The server is suspended"
	}

	return ready, nil
}

// reachableUntil is the end of the restore span of server: RestoreLag before
// now, but not before the creation of the server. It is nil without
// RestoreLag.
func (c *Controller) reachableUntil(server *v1.DatabaseServer) *metav1.Time {
	if c.opts.RestoreLag == 0 {
		return nil
	}

	until := time.Now().Add(-c.opts.RestoreLag)
	if until.Before(server.CreationTimestamp.Time) {
		until = server.CreationTimestamp.Time
	}

	return new(metav1.NewTime(until.Truncate(time.Second)))
}

// secret is the Secret with the admin credentials of server.
func (c *Controller) secret(server *v1.DatabaseServer) *corev1.Secret {
	return &corev1.Secret{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{
			Namespace:       server.Namespace,
			Name:            secretName(server),
			OwnerReferences: []metav1.OwnerReference{serverOwner(server)},
		},
		Data: map[string][]byte{
			"username": []byte("postgres"),
			"password": []byte("echo-" + string(server.UID)),
		},
	}
}

func secretName(server *v1.DatabaseServer) string {
	return server.Name + "-admin"
}

func serverOwner(server *v1.DatabaseServer) metav1.OwnerReference {
	return *metav1.NewControllerRef(server, v1.GroupVersion.WithKind("DatabaseServer"))
}

// contract is the contract of server, at a host that does not exist.
// DefectContractWithoutOwner leaves out the owner reference while the
// contract has the name of the server.
func (c *Controller) contract(server *v1.DatabaseServer) *v1.DatabaseServerConfig {
	contract := &v1.DatabaseServerConfig{
		TypeMeta: metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "DatabaseServerConfig"},
		ObjectMeta: metav1.ObjectMeta{
			Namespace:       server.Namespace,
			Name:            server.Spec.DatabaseServerConfig,
			OwnerReferences: []metav1.OwnerReference{serverOwner(server)},
		},
		Spec: v1.DatabaseServerConfigSpec{
			Engine: v1.DatabaseEnginePostgres,
			Host:   server.Name + ".invalid",
			Port:   contractPort,
			AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        secretName(server),
				UsernameKey: "username",
				PasswordKey: "password",
			},
			PITR: &v1.PITRCapability{Recovery: v1.RecoveryModeExternal},
		},
	}

	if pitr := server.Spec.PITR; pitr != nil {
		contract.Spec.PITR = &v1.PITRCapability{
			Enabled:             true,
			RetentionPeriodDays: new(pitr.RetentionDays),
			Recovery:            v1.RecoveryModeOperator,
		}
	}

	if c.opts.Defect == DefectContractWithoutOwner && contract.Name == server.Name {
		contract.OwnerReferences = nil
	}

	return contract
}

// answerRecovery answers the recovery request on contract, as applied, and
// records the answer in status. It answers Completed at once, or Failed
// while the server is suspended. An answer that is already on the contract
// is recorded in status only.
func (c *Controller) answerRecovery(
	ctx context.Context,
	server *v1.DatabaseServer,
	contract *v1.DatabaseServerConfig,
	status *v1.DatabaseServerStatus,
) error {
	req := contract.Spec.Recovery
	if req == nil || !contract.OperatorRecovers() {
		return nil
	}

	if answer := contract.Spec.PITR.LastRecovery; req.AnsweredBy(answer) {
		if recorded := status.Recovery; recorded == nil || recorded.RequestID != req.RequestID {
			status.Recovery = recoveryStatus(contract.Name, *answer)
		}
		return nil
	}

	answer := v1.RecoveryOutcome{
		RequestID:   req.RequestID,
		RequestedBy: req.RequestedBy,
		TargetTime:  req.TargetTime,
		CompletedAt: metav1.Now(),
		Result:      v1.RecoveryResultCompleted,
	}
	target, err := time.Parse(time.RFC3339, req.TargetTime)
	if err != nil {
		return fmt.Errorf("reading the targetTime of the recovery request: %w", err)
	}

	until := c.reachableUntil(server)
	switch {
	case server.Spec.Suspend:
		answer.Result = v1.RecoveryResultFailed
		answer.Message = "The server is suspended, so it cannot roll back"
	case until != nil && !target.Before(until.Time):
		answer.Result = v1.RecoveryResultUnavailable
		answer.Message = "The server can restore only up to " + until.UTC().Format(time.RFC3339)
	}

	if err := c.publishAnswer(ctx, contract, answer); err != nil {
		return err
	}
	status.Recovery = recoveryStatus(contract.Name, answer)

	return nil
}

// recoveryStatus is status.recovery for answer on the contract called
// contract.
func recoveryStatus(contract string, answer v1.RecoveryOutcome) *v1.DatabaseServerRecoveryStatus {
	return &v1.DatabaseServerRecoveryStatus{
		RequestID:   answer.RequestID,
		Contract:    contract,
		RequestedBy: answer.RequestedBy,
		TargetTime:  answer.TargetTime,
		StartedAt:   new(answer.CompletedAt),
		Result:      answer.Result,
		Message:     answer.Message,
		CompletedAt: new(answer.CompletedAt),
	}
}

// publishAnswer writes answer in spec.pitr.lastRecovery of contract with
// server-side apply under a field manager of its own.
// DefectReplacesContract updates the whole contract instead, without
// spec.recovery.
func (c *Controller) publishAnswer(
	ctx context.Context,
	contract *v1.DatabaseServerConfig,
	answer v1.RecoveryOutcome,
) error {
	if c.opts.Defect == DefectReplacesContract {
		replaced := contract.DeepCopy()
		replaced.Spec.Recovery = nil
		replaced.Spec.PITR.LastRecovery = &answer
		if err := c.client.Update(ctx, replaced); err != nil {
			return fmt.Errorf("updating the DatabaseServerConfig %s: %w", contract.Name, err)
		}
		return nil
	}

	fields, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&answer)
	if err != nil {
		return fmt.Errorf("converting the answer to a recovery request: %w", err)
	}

	apply := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": v1.GroupVersion.String(),
		"kind":       "DatabaseServerConfig",
		"metadata":   map[string]any{"namespace": contract.Namespace, "name": contract.Name},
		"spec":       map[string]any{"pitr": map[string]any{"lastRecovery": fields}},
	}}

	//nolint:staticcheck // the repository applies through the deprecated client.Apply patch
	err = c.client.Patch(ctx, apply, client.Apply, client.FieldOwner(recoveryFieldManager), client.ForceOwnership)
	if err != nil {
		return fmt.Errorf("applying the answer on the DatabaseServerConfig %s: %w", contract.Name, err)
	}

	return nil
}

// publishedContract returns the name of the contract that status records as
// published, or an empty string.
func publishedContract(status *v1.DatabaseServerStatus) string {
	if status.Provider == nil {
		return ""
	}

	var provider struct {
		Contract string `json:"contract"`
	}
	if err := json.Unmarshal(status.Provider.Raw, &provider); err != nil {
		return ""
	}

	return provider.Contract
}

// apply applies obj with server-side apply, and updates obj to the result.
func (c *Controller) apply(ctx context.Context, obj client.Object) error {
	//nolint:staticcheck // the repository applies through the deprecated client.Apply patch
	err := c.client.Patch(ctx, obj, client.Apply, client.FieldOwner(fieldManager), client.ForceOwnership)
	if err != nil {
		return fmt.Errorf("applying the %s %s: %w", obj.GetObjectKind().GroupVersionKind().Kind, obj.GetName(), err)
	}

	return nil
}

func requeueOnConflict(err error) (ctrl.Result, error) {
	if apierrors.IsConflict(err) {
		return ctrl.Result{RequeueAfter: requeueDelay}, nil
	}

	return ctrl.Result{}, err
}
