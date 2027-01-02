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
	fieldManager    = "echoclass"
	reasonSuspended = "Suspended"
	// requeueDelay is the wait before the next pass after a conflict, and
	// between two looks of DefectServesForeign.
	requeueDelay = 250 * time.Millisecond
)

// Controller is one echoclass controller for the classes of one server kind.
// It puts its finalizer on each of its classes and writes Accepted from the
// settings that parametersRef names. It puts its finalizer on each server of
// its classes. It refuses a server whose class settings do not resolve, and a
// server without size.resources. For any other server, it applies a Secret
// <server>-admin and the contract, both with the server as controller owner,
// and reports Ready=True, with the reason Suspended while the server is
// suspended. When a server is deleted, it deletes the contract and the
// Secret, because envtest runs no garbage collector. These duties are the
// same for each kind. The GoDoc of each Kind names the duties of that kind.
type Controller struct {
	opts Options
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
// mgr. For KindDatabase, they are named echoclass-class and
// echoclass-server. For KindSearch, they are named echoclass-search-class and
// echoclass-search-server.
func (c *Controller) SetupWithManager(mgr ctrl.Manager) error {
	switch c.opts.Kind {
	case KindSearch:
		return setup(mgr, &reconciler[*v1.SearchServer, *v1.SearchServerClass, *v1.SearchConfig]{
			kind: searchKind{},
			opts: c.opts,
		})
	default:
		return setup(mgr, &reconciler[*v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig]{
			kind: databaseKind{},
			opts: c.opts,
		})
	}
}

// reconciler holds the duties that each server kind shares, for the servers
// S, the classes C, and the contracts K of kind.
type reconciler[S, C, K object] struct {
	kind      serverKind[S, C, K]
	opts      Options
	client    client.Client
	apiReader client.Reader
	// readyAt is when a server of the controller first got Ready=True, in
	// Unix nanoseconds. DefectServesForeign counts ForeignDelay from it.
	readyAt atomic.Int64
}

func setup[S, C, K object](mgr ctrl.Manager, r *reconciler[S, C, K]) error {
	r.client = mgr.GetClient()
	r.apiReader = mgr.GetAPIReader()

	isOurs := predicate.NewPredicateFuncs(func(obj client.Object) bool {
		class, ok := obj.(C)
		return ok && r.kind.classController(class) == r.opts.Controller
	})
	err := ctrl.NewControllerManagedBy(mgr).
		Named(r.kind.prefix()+"-class").
		For(r.kind.newClass(), builder.WithPredicates(isOurs)).
		Watches(r.kind.newServer(), handler.EnqueueRequestsFromMapFunc(r.classOfServer)).
		Complete(reconcileFunc(r.reconcileClass))
	if err != nil {
		return fmt.Errorf("adding the class controller: %w", err)
	}

	err = ctrl.NewControllerManagedBy(mgr).
		Named(r.kind.prefix()+"-server").
		For(r.kind.newServer()).
		Watches(r.kind.newClass(), handler.EnqueueRequestsFromMapFunc(r.serversOfClass)).
		Watches(r.kind.newContract(), handler.EnqueueRequestsFromMapFunc(r.serversOfContract)).
		Complete(reconcileFunc(r.reconcileServer))
	if err != nil {
		return fmt.Errorf("adding the server controller: %w", err)
	}

	return nil
}

// classOfServer maps a server to its class, so that a class whose deletion
// waits for its servers runs again when one goes.
func (r *reconciler[S, C, K]) classOfServer(_ context.Context, obj client.Object) []ctrl.Request {
	server, ok := obj.(S)
	if !ok {
		return nil
	}

	return []ctrl.Request{{NamespacedName: types.NamespacedName{Name: r.kind.serverSpec(server).Class}}}
}

// serversOfClass maps a class to its servers, so that a server created
// before the cache holds its class is served when the class arrives.
func (r *reconciler[S, C, K]) serversOfClass(ctx context.Context, obj client.Object) []ctrl.Request {
	return r.serversWhere(ctx, func(spec serverSpec) bool { return spec.Class == obj.GetName() })
}

// serversOfContract maps a contract to the servers that name it, so that a
// change of a contract without an owner reaches its server.
func (r *reconciler[S, C, K]) serversOfContract(ctx context.Context, obj client.Object) []ctrl.Request {
	return r.serversWhere(
		ctx,
		func(spec serverSpec) bool { return spec.Contract == obj.GetName() },
		client.InNamespace(obj.GetNamespace()),
	)
}

// serversWhere returns a request for each server in the cache whose spec
// matches.
func (r *reconciler[S, C, K]) serversWhere(
	ctx context.Context,
	matches func(serverSpec) bool,
	opts ...client.ListOption,
) []ctrl.Request {
	servers, err := r.kind.listServers(ctx, r.client, opts...)
	if err != nil {
		return nil
	}

	var requests []ctrl.Request
	for _, s := range servers {
		if matches(r.kind.serverSpec(s)) {
			requests = append(requests, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(s)})
		}
	}

	return requests
}

type reconcileFunc func(ctx context.Context, req ctrl.Request) (ctrl.Result, error)

func (f reconcileFunc) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return f(ctx, req)
}

func (r *reconciler[S, C, K]) reconcileClass(ctx context.Context, key ctrl.Request) (ctrl.Result, error) {
	class := r.kind.newClass()
	if err := r.client.Get(ctx, key.NamespacedName, class); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if r.kind.classController(class) != r.opts.Controller {
		return ctrl.Result{}, nil
	}

	if !class.GetDeletionTimestamp().IsZero() {
		if !controllerutil.ContainsFinalizer(class, r.opts.Controller) {
			return ctrl.Result{}, nil
		}

		named, err := r.namedByServer(ctx, class.GetName())
		if err != nil || named {
			return ctrl.Result{}, err
		}

		controllerutil.RemoveFinalizer(class, r.opts.Controller)
		return requeueOnConflict(r.client.Update(ctx, class))
	}

	if r.opts.Defect != DefectNoClassFinalizer && !controllerutil.ContainsFinalizer(class, r.opts.Controller) {
		controllerutil.AddFinalizer(class, r.opts.Controller)
		return requeueOnConflict(r.client.Update(ctx, class))
	}

	accepted, err := r.acceptedCondition(ctx, class)
	if err != nil {
		return ctrl.Result{}, err
	}

	updated, ok := class.DeepCopyObject().(C)
	if !ok {
		return ctrl.Result{}, fmt.Errorf("copying the %s %s", class.GetKind(), class.GetName())
	}
	observedGeneration, conditions := r.kind.classStatus(updated)
	*observedGeneration = class.GetGeneration()
	meta.SetStatusCondition(conditions, accepted)
	if equality.Semantic.DeepEqual(updated, class) {
		return ctrl.Result{}, nil
	}

	return requeueOnConflict(r.client.Status().Update(ctx, updated))
}

// namedByServer says whether a server names the class called name. It reads
// the servers live, because the cache can miss a server that was just
// created.
func (r *reconciler[S, C, K]) namedByServer(ctx context.Context, name string) (bool, error) {
	servers, err := r.kind.listServers(ctx, r.apiReader)
	if err != nil {
		return false, fmt.Errorf("listing the %ss: %w", r.kind.newServer().GetKind(), err)
	}

	for _, s := range servers {
		deleting := !s.GetDeletionTimestamp().IsZero()
		if r.kind.serverSpec(s).Class == name && (!deleting || r.opts.Defect != DefectReleasesClassEarly) {
			return true, nil
		}
	}

	return false, nil
}

// acceptedCondition is the Accepted condition of class: True when its
// settings resolve, else False with the reason InvalidParameters.
// DefectAcceptsMissingSettings gives True in both cases.
func (r *reconciler[S, C, K]) acceptedCondition(ctx context.Context, class C) (metav1.Condition, error) {
	accepted := metav1.Condition{
		Type:               v1.ConditionAccepted,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonAccepted,
		Message:            "The echoclass controller serves the class",
		ObservedGeneration: class.GetGeneration(),
	}

	problem, err := r.settingsProblem(ctx, class)
	if err != nil || problem == "" || r.opts.Defect == DefectAcceptsMissingSettings {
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
func (r *reconciler[S, C, K]) settingsProblem(ctx context.Context, class C) (string, error) {
	ref := r.kind.classParametersRef(class)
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
	err := r.apiReader.Get(ctx, types.NamespacedName{Name: ref.Name}, settings)
	switch {
	case apierrors.IsNotFound(err):
		return fmt.Sprintf("the %s %s does not exist", SettingsGVK.Kind, ref.Name), nil
	case err != nil:
		return "", fmt.Errorf("getting the %s %s: %w", SettingsGVK.Kind, ref.Name, err)
	}

	return "", nil
}

func (r *reconciler[S, C, K]) reconcileServer(ctx context.Context, key ctrl.Request) (ctrl.Result, error) {
	server := r.kind.newServer()
	if err := r.client.Get(ctx, key.NamespacedName, server); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	class, err := r.classOf(ctx, server)
	if err != nil {
		return ctrl.Result{}, err
	}

	// A server that holds the finalizer stays served until it is deleted,
	// also after its class is gone, so that its deletion can finish.
	var none C
	ours := class != none && r.kind.classController(class) == r.opts.Controller
	held := controllerutil.ContainsFinalizer(server, r.opts.Controller)
	switch {
	case !ours && !held && class != none && r.opts.Defect == DefectServesForeign:
		return r.serveForeign(ctx, server)
	case !ours && !held:
		return ctrl.Result{}, nil
	case !server.GetDeletionTimestamp().IsZero():
		if !held {
			return ctrl.Result{}, nil
		}
		if wait := time.Until(server.GetDeletionTimestamp().Add(r.opts.CleanupDelay)); wait > 0 {
			return ctrl.Result{RequeueAfter: wait}, nil
		}
		if err := r.cleanUp(ctx, server); err != nil {
			return ctrl.Result{}, err
		}
		controllerutil.RemoveFinalizer(server, r.opts.Controller)
		return requeueOnConflict(r.client.Update(ctx, server))
	case !held:
		controllerutil.AddFinalizer(server, r.opts.Controller)
		return requeueOnConflict(r.client.Update(ctx, server))
	case !ours:
		return ctrl.Result{}, nil
	}

	updated, ok := server.DeepCopyObject().(S)
	if !ok {
		return ctrl.Result{}, fmt.Errorf("copying the %s %s", server.GetKind(), server.GetName())
	}
	status := r.kind.serverStatus(updated)
	*status.ObservedGeneration = server.GetGeneration()
	if r.opts.Defect == DefectStaleGeneration {
		*status.ObservedGeneration--
	}
	version := r.kind.serverSpec(server).Version
	if status.InitialVersion != nil {
		if *status.InitialVersion == "" {
			*status.InitialVersion = version
			*status.InitialVersionExplicit = true

			return requeueOnConflict(r.client.Status().Update(ctx, updated))
		}
		version = *status.InitialVersion
	}
	*status.Version = version

	ready, err := r.serve(ctx, updated, class)
	if err != nil {
		return requeueOnConflict(err)
	}
	meta.SetStatusCondition(status.Conditions, ready)

	// A lagging restore span moves with the clock, and no event comes for it.
	var next ctrl.Result
	if ready.Status == metav1.ConditionTrue {
		r.readyAt.CompareAndSwap(0, time.Now().UnixNano())
		if r.opts.RestoreLag > 0 {
			next.RequeueAfter = requeueDelay
		}
	}

	if equality.Semantic.DeepEqual(updated, server) {
		return next, nil
	}

	if err := r.client.Status().Update(ctx, updated); err != nil {
		return requeueOnConflict(err)
	}

	return next, nil
}

// classOf gets the class of server, or the zero C when it does not exist.
func (r *reconciler[S, C, K]) classOf(ctx context.Context, server S) (C, error) {
	class := r.kind.newClass()
	name := r.kind.serverSpec(server).Class
	err := r.client.Get(ctx, types.NamespacedName{Name: name}, class)
	switch {
	case apierrors.IsNotFound(err):
		var none C
		return none, nil
	case err != nil:
		var none C
		return none, fmt.Errorf("getting the %s %s: %w", class.GetKind(), name, err)
	}

	return class, nil
}

// serveForeign writes Ready=True on server, a server of another controller,
// ForeignDelay after the first server of this controller got Ready=True. It
// breaks the duty to serve only the servers of its own classes.
func (r *reconciler[S, C, K]) serveForeign(ctx context.Context, server S) (ctrl.Result, error) {
	readyAt := r.readyAt.Load()
	if readyAt == 0 {
		return ctrl.Result{RequeueAfter: requeueDelay}, nil
	}

	if wait := time.Until(time.Unix(0, readyAt).Add(r.opts.ForeignDelay)); wait > 0 {
		return ctrl.Result{RequeueAfter: wait}, nil
	}

	conditions := r.kind.serverStatus(server).Conditions
	if meta.FindStatusCondition(*conditions, v1.ConditionReady) != nil {
		return ctrl.Result{}, nil
	}

	meta.SetStatusCondition(conditions, metav1.Condition{
		Type:               v1.ConditionReady,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonHealthy,
		Message:            "The echoclass controller serves a server of another controller",
		ObservedGeneration: server.GetGeneration(),
	})

	return requeueOnConflict(r.client.Status().Update(ctx, server))
}

// cleanUp deletes the Secrets of server and each contract that it published.
// DefectLeavesContract keeps the contracts.
func (r *reconciler[S, C, K]) cleanUp(ctx context.Context, server S) error {
	for _, secret := range r.secrets(server) {
		key := client.ObjectKeyFromObject(secret)
		var live corev1.Secret
		if err := r.apiReader.Get(ctx, key, &live); err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			return fmt.Errorf("reading the Secret %s: %w", key, err)
		}
		if !metav1.IsControlledBy(&live, server) {
			continue
		}
		guard := client.Preconditions{UID: &live.UID, ResourceVersion: &live.ResourceVersion}
		if err := r.client.Delete(ctx, secret, guard); client.IgnoreNotFound(err) != nil {
			return fmt.Errorf("deleting the Secret %s: %w", secret.Name, err)
		}
	}

	if r.opts.Defect == DefectLeavesContract {
		return nil
	}

	contracts, err := r.kind.listContracts(ctx, r.apiReader, server.GetNamespace())
	if err != nil {
		return fmt.Errorf("listing the %ss: %w", r.kind.newContract().GetKind(), err)
	}

	published := publishedContract(*r.kind.serverStatus(server).Provider)
	for _, contract := range contracts {
		owner := metav1.GetControllerOf(contract)
		if contract.GetName() != published && (owner == nil || owner.UID != server.GetUID()) {
			continue
		}

		if err := r.client.Delete(ctx, contract); client.IgnoreNotFound(err) != nil {
			return fmt.Errorf("deleting the %s %s: %w", contract.GetKind(), contract.GetName(), err)
		}
	}

	return nil
}

// serve resolves server, a server of class, and returns its Ready condition.
// For a server that it serves, it applies the Secret and the contract, does
// the duties of the kind, and sets the served fields of the status of
// server.
func (r *reconciler[S, C, K]) serve(ctx context.Context, server S, class C) (metav1.Condition, error) {
	ready := metav1.Condition{
		Type:               v1.ConditionReady,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonHealthy,
		Message:            "The echoclass controller serves the server",
		ObservedGeneration: server.GetGeneration(),
	}

	problem, err := r.settingsProblem(ctx, class)
	if err != nil {
		return ready, err
	}
	if problem != "" && r.opts.Defect != DefectIgnoresMissingSettings {
		ready.Status, ready.Reason = metav1.ConditionFalse, v1.ReasonClassNotAccepted
		ready.Message = fmt.Sprintf("%s %q is not accepted: %s", class.GetKind(), class.GetName(), problem)
		return ready, nil
	}

	spec := r.kind.serverSpec(server)
	if (spec.Size == nil || spec.Size.Resources == nil) && r.opts.Defect != DefectIgnoresSizeForm {
		ready.Status, ready.Reason = metav1.ConditionFalse, v1.ReasonSizeFormMissing
		ready.Message = fmt.Sprintf("the class %s reads size.resources, and the server sets none", class.GetName())
		return ready, nil
	}

	for _, secret := range r.secrets(server) {
		if err := r.applySecret(ctx, server, secret); err != nil {
			return ready, err
		}
	}

	status := r.kind.serverStatus(server)
	if err := r.deleteOldContract(ctx, server, publishedContract(*status.Provider), spec.Contract); err != nil {
		return ready, err
	}

	contract := r.kind.contract(server, serverOwner(server), secretName(server))
	if r.opts.Defect == DefectContractWithoutOwner && contract.GetName() == server.GetName() {
		contract.SetOwnerReferences(nil)
	}
	if err := r.apply(ctx, contract); err != nil {
		return ready, err
	}

	if err := r.kind.serveKind(ctx, r.client, r.opts, server, contract); err != nil {
		return ready, err
	}

	*status.IgnoredFields = nil
	if spec.Size != nil && spec.Size.InstanceClass != "" {
		*status.IgnoredFields = []string{"size.instanceClass"}
	}
	*status.Provider = &apiextensionsv1.JSON{Raw: fmt.Appendf(nil, `{"contract":%q}`, spec.Contract)}

	if spec.Suspend && r.opts.Defect != DefectNoSuspendedReason {
		ready.Reason = reasonSuspended
		ready.Message = "The server is suspended"
	}

	return ready, nil
}

// deleteOldContract deletes the contract called old after a rename to the
// name current, unless the kind keeps it. DefectKeepsOldContract keeps it.
func (r *reconciler[S, C, K]) deleteOldContract(ctx context.Context, server S, old, current string) error {
	if old == "" || old == current || r.kind.keepsContract(server, old) || r.opts.Defect == DefectKeepsOldContract {
		return nil
	}

	contract := r.kind.newContract()
	contract.SetNamespace(server.GetNamespace())
	contract.SetName(old)
	if err := r.client.Delete(ctx, contract); client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("deleting the old %s %s: %w", contract.GetKind(), old, err)
	}

	return nil
}

func (r *reconciler[S, C, K]) applySecret(ctx context.Context, server S, desired *corev1.Secret) error {
	key := client.ObjectKeyFromObject(desired)
	var live corev1.Secret
	err := r.apiReader.Get(ctx, key, &live)
	switch {
	case apierrors.IsNotFound(err):
		live = *desired.DeepCopy()
		if err := r.client.Create(ctx, &live, client.FieldOwner(fieldManager)); err != nil {
			return fmt.Errorf("reserving the Secret %s: %w", key, err)
		}
	case err != nil:
		return fmt.Errorf("reading the Secret %s: %w", key, err)
	case !metav1.IsControlledBy(&live, server):
		return fmt.Errorf("the server does not control Secret %s", key)
	}
	desired.UID, desired.ResourceVersion = live.UID, live.ResourceVersion

	return r.apply(ctx, desired)
}

func (r *reconciler[S, C, K]) secrets(server S) []*corev1.Secret {
	admin := &corev1.Secret{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{
			Namespace:       server.GetNamespace(),
			Name:            secretName(server),
			OwnerReferences: []metav1.OwnerReference{serverOwner(server)},
		},
		Data: r.kind.secretData(server),
	}
	if r.opts.Kind != KindDatabase {
		return []*corev1.Secret{admin}
	}

	ca := admin.DeepCopy()
	ca.Name = caName(server)
	ca.Data = map[string][]byte{caKey: publicCA}
	ca.Immutable = new(true)

	return []*corev1.Secret{admin, ca}
}

func caName(server client.Object) string {
	return server.GetName() + "-ca"
}

func secretName(server client.Object) string {
	return server.GetName() + "-admin"
}

func serverOwner[S object](server S) metav1.OwnerReference {
	return *metav1.NewControllerRef(server, v1.GroupVersion.WithKind(server.GetKind()))
}

// publishedContract returns the name of the contract that the provider
// status records as published, or an empty string.
func publishedContract(provider *apiextensionsv1.JSON) string {
	if provider == nil {
		return ""
	}

	var published struct {
		Contract string `json:"contract"`
	}
	if err := json.Unmarshal(provider.Raw, &published); err != nil {
		return ""
	}

	return published.Contract
}

// apply applies obj with server-side apply, and updates obj to the result.
func (r *reconciler[S, C, K]) apply(ctx context.Context, obj client.Object) error {
	//nolint:staticcheck // the repository applies through the deprecated client.Apply patch
	err := r.client.Patch(ctx, obj, client.Apply, client.FieldOwner(fieldManager), client.ForceOwnership)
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
