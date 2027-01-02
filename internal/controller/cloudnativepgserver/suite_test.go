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

package cloudnativepgserver

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/cloudnativepgclass"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/grace"
	"github.com/konsole-is/camunda-operator/pkg/pgbootstrap"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
	"github.com/konsole-is/camunda-operator/test/envtest"
)

// timeout and interval bound the Eventually polling of every envtest assertion.
const (
	timeout  = envtest.Timeout
	interval = envtest.Interval
)

var (
	env       *envtest.Env
	ctx       context.Context
	k8sClient client.Client

	// backupLists counts the base backup reads of the reconciler, so a spec
	// can show that a server without an archive pays for none.
	backupLists *backupListCounter
	liveReads   *trustReader

	// objectStoreApplies is the client the components apply through, with a
	// switch that refuses the ObjectStore of one namespace.
	objectStoreApplies *objectStoreApplyBlocker

	// reconciler is the reconciler that the manager runs. A spec calls it
	// directly to read the result of one reconcile.
	reconciler *Reconciler

	// primaries is the write-ahead log of every server of the suite.
	primaries *fakeWAL

	// postgresSettings is what the PostgreSQL of every server of the suite
	// made of its parameters.
	postgresSettings *fakeSettings
)

// suiteArchiveWait is how long a recovery of the suite waits for its archive.
// A spec that holds the archive back for a moment stays well inside it, and a
// spec that waits it out still ends inside its timeout.
const suiteArchiveWait = 6 * time.Second

// fakeWAL is the write-ahead log of the primary instance of every server in
// the suite. The servers are told apart by the namespace in the host of the
// connection, and every spec runs in a namespace of its own. By default the
// archive of a namespace holds each segment as soon as it is closed.
type fakeWAL struct {
	mu sync.Mutex
	// closed counts the segments that a namespace closed.
	closed map[string]int
	// holding are the namespaces whose archive lacks the last closed segment.
	holding map[string]bool
	// silent are the namespaces whose primary does not answer.
	silent map[string]bool
}

// CloseSegment ends the next segment of the namespace of conn.
func (f *fakeWAL) CloseSegment(_ context.Context, conn pgbootstrap.Connection) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	namespace := hostNamespace(conn.Host)
	if f.silent[namespace] {
		return "", errors.New("the spec silences this primary")
	}
	f.closed[namespace]++

	return walSegment(f.closed[namespace]), nil
}

// LastArchived returns the last segment that the archive of the namespace of
// conn holds.
func (f *fakeWAL) LastArchived(_ context.Context, conn pgbootstrap.Connection) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	namespace := hostNamespace(conn.Host)
	if f.silent[namespace] {
		return "", errors.New("the spec silences this primary")
	}

	archived := f.closed[namespace]
	if f.holding[namespace] {
		archived--
	}
	if archived <= 0 {
		return "", nil
	}

	return walSegment(archived), nil
}

// holdArchive keeps the last segment that namespace closed out of its
// archive, until releaseArchive.
func (f *fakeWAL) holdArchive(namespace string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.holding[namespace] = true
}

// releaseArchive lets the archive of namespace receive every closed segment.
func (f *fakeWAL) releaseArchive(namespace string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.holding, namespace)
}

// silence makes the primary of namespace answer no query.
func (f *fakeWAL) silence(namespace string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.silent[namespace] = true
}

// closedIn returns how many segments the primary of namespace closed.
func (f *fakeWAL) closedIn(namespace string) int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.closed[namespace]
}

// hostNamespace returns the namespace of a read-write host of the form
// <cluster>-rw.<namespace>.svc.
func hostNamespace(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return ""
	}

	return parts[1]
}

// walSegment names the nth segment of timeline 1.
func walSegment(n int) string {
	return fmt.Sprintf("00000001%08X%08X", 0, n)
}

// suiteGracePeriods are longer than any spec, so no condition of the suite
// reaches Degraded or Down.
var suiteGracePeriods = grace.Periods{Workload: time.Hour, Datastore: 2 * time.Hour}

// objectStoreApplyBlocker refuses the apply of a Barman Cloud ObjectStore in
// the namespaces a spec named, and passes every other write on. It is how a
// spec shows what the server records while the archive is still in the place
// it was: a rejected apply leaves the ObjectStore describing the bucket the
// server came from.
//
// It also stands in for the webhook of CloudNativePG, which envtest does not
// run: it refuses each apply of a cluster, the dry run too, that carries a
// parameter that a spec named in its namespace.
type objectStoreApplyBlocker struct {
	client.Client

	mu              sync.Mutex
	refusing        map[string]bool
	blockedContract client.ObjectKey
	blockedCutover  client.ObjectKey
	cutoverAttempt  chan struct{}
	beforeCluster   func(client.ObjectKey)
	// beforeApply runs before each ObjectStore apply that passes, when a spec
	// set it.
	beforeApply func(store *barmanobjectstore.ObjectStore)
	// fixedParameters holds, by namespace, the parameters that the stand-in
	// webhook refuses.
	fixedParameters map[string][]string
	// dryRunManagers records, by namespace, the field manager of each dry run
	// of a cluster.
	dryRunManagers map[string][]string
}

func (c *objectStoreApplyBlocker) blockCutover(key client.ObjectKey) <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.blockedCutover = key
	c.cutoverAttempt = make(chan struct{}, 1)
	return c.cutoverAttempt
}

// Status lets a spec refuse the first status that names the recovered cluster.
func (c *objectStoreApplyBlocker) Status() client.SubResourceWriter {
	return &cutoverStatusWriter{SubResourceWriter: c.Client.Status(), c: c}
}

type cutoverStatusWriter struct {
	client.SubResourceWriter
	c *objectStoreApplyBlocker
}

// Update leaves the source in status until the spec releases the conflict.
func (w *cutoverStatusWriter) Update(
	ctx context.Context,
	obj client.Object,
	opts ...client.SubResourceUpdateOption,
) error {
	w.c.mu.Lock()
	key, attempted := w.c.blockedCutover, w.c.cutoverAttempt
	w.c.mu.Unlock()
	if owner, ok := obj.(*v1.DatabaseServer); ok && key == client.ObjectKeyFromObject(owner) {
		state, err := components.ReadServer(owner)
		if err != nil {
			return err
		}
		if cutOver(state) {
			select {
			case attempted <- struct{}{}:
			default:
			}
			return apierrors.NewConflict(
				v1.GroupVersion.WithResource("databaseservers").GroupResource(),
				owner.Name, errors.New("cutover status changed"),
			)
		}
	}
	return w.SubResourceWriter.Update(ctx, obj, opts...)
}

// refuseParameter makes the stand-in webhook refuse a cluster in namespace
// that carries the parameter name.
func (c *objectStoreApplyBlocker) refuseParameter(namespace, name string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.fixedParameters[namespace] = append(c.fixedParameters[namespace], name)
}

// dryRunsIn returns the field managers of the dry runs of a cluster in
// namespace.
func (c *objectStoreApplyBlocker) dryRunsIn(namespace string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.dryRunManagers[namespace])
}

// refusedParameters returns the answer of the CloudNativePG webhook to an
// apply of cluster with opts, or nil when it lets the apply through. Like
// that webhook, it names each refused parameter in a cause.
func (c *objectStoreApplyBlocker) refusedParameters(cluster *cnpgv1.Cluster, opts []client.PatchOption) error {
	options := &client.PatchOptions{}
	options.ApplyOptions(opts)

	c.mu.Lock()
	defer c.mu.Unlock()

	if len(options.DryRun) > 0 {
		c.dryRunManagers[cluster.Namespace] = append(c.dryRunManagers[cluster.Namespace], options.FieldManager)
	}

	var errs field.ErrorList
	parameters := field.NewPath("spec", "postgresql", "parameters")
	for _, name := range c.fixedParameters[cluster.Namespace] {
		if value, ok := cluster.Spec.PostgresConfiguration.Parameters[name]; ok {
			errs = append(errs, field.Invalid(parameters.Child(name), value, "Can't set fixed configuration parameter"))
		}
	}
	if len(errs) == 0 {
		return nil
	}

	return apierrors.NewInvalid(cnpgv1.SchemeGroupVersion.WithKind("Cluster").GroupKind(), cluster.Name, errs)
}

// fakeSettings stands in for PostgreSQL on what its configuration files hold.
// It answers by the namespace of the host. Its files hold the parameters of
// the CloudNativePG cluster that the host names, as CloudNativePG writes
// them, unless a spec froze them.
type fakeSettings struct {
	mu sync.Mutex
	// reader reads the CloudNativePG clusters.
	reader client.Reader
	// rejected holds, by namespace, the value of each parameter that the fake
	// PostgreSQL does not apply.
	rejected map[string]map[string]string
	// frozen holds, by namespace, the files that the fake PostgreSQL keeps
	// whatever the cluster carries, as before CloudNativePG writes a change.
	frozen map[string]map[string]string
	// failing holds the namespaces whose fake PostgreSQL does not answer.
	failing map[string]bool
	// asked counts, by namespace, the looks at the fake PostgreSQL.
	asked map[string]int
}

// Read implements PostgresSettings.
func (f *fakeSettings) Read(ctx context.Context, conn pgbootstrap.Connection, names []string) (FileSettings, error) {
	namespace := hostNamespace(conn.Host)

	f.mu.Lock()
	f.asked[namespace]++
	failing, frozen, rejected := f.failing[namespace], maps.Clone(
		f.frozen[namespace],
	), maps.Clone(
		f.rejected[namespace],
	)
	f.mu.Unlock()

	if failing {
		return FileSettings{}, errors.New("the spec silences this primary")
	}

	file := frozen
	if file == nil {
		var cluster cnpgv1.Cluster
		key := client.ObjectKey{Namespace: namespace, Name: strings.TrimSuffix(strings.Split(conn.Host, ".")[0], "-rw")}
		if err := f.reader.Get(ctx, key, &cluster); err != nil {
			return FileSettings{}, err
		}
		file = cluster.Spec.PostgresConfiguration.Parameters
	}

	files := FileSettings{Parameters: map[string]components.FileSetting{}}
	for _, name := range names {
		value, ok := file[name]
		if !ok {
			continue
		}
		entry := components.FileSetting{Value: value}
		if bad, ok := rejected[name]; ok && bad == value {
			entry.Error = "setting could not be applied"
		}
		files.Parameters[name] = entry
	}

	return files, nil
}

// reject makes the fake PostgreSQL of namespace refuse value of the parameter
// name.
func (f *fakeSettings) reject(namespace, name, value string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.rejected[namespace] == nil {
		f.rejected[namespace] = map[string]string{}
	}
	f.rejected[namespace][name] = value
}

// freeze makes the files of namespace hold file whatever the cluster carries,
// and a nil file lets them follow the cluster again.
func (f *fakeSettings) freeze(namespace string, file map[string]string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.frozen[namespace] = file
}

// fail makes the fake PostgreSQL of namespace stop or start answering.
func (f *fakeSettings) fail(namespace string, failing bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.failing[namespace] = failing
}

// askedIn returns how often the server of namespace looked at the fake
// PostgreSQL.
func (f *fakeSettings) askedIn(namespace string) int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.asked[namespace]
}

func (c *objectStoreApplyBlocker) refuseContract(key client.ObjectKey) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.blockedContract = key
}

func (c *objectStoreApplyBlocker) onClusterApply(hook func(client.ObjectKey)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.beforeCluster = hook
}

// Patch can refuse a contract, an ObjectStore or a cluster parameter.
func (c *objectStoreApplyBlocker) Patch(
	ctx context.Context,
	obj client.Object,
	patch client.Patch,
	opts ...client.PatchOption,
) error {
	if contract, ok := obj.(*v1.DatabaseServerConfig); ok {
		c.mu.Lock()
		refused := c.blockedContract == client.ObjectKeyFromObject(contract)
		c.mu.Unlock()
		if refused {
			return apierrors.NewForbidden(
				v1.GroupVersion.WithResource("databaseserverconfigs").GroupResource(),
				contract.Name,
				errors.New("contract quota exhausted"),
			)
		}
	}
	if cluster, ok := obj.(*cnpgv1.Cluster); ok {
		c.mu.Lock()
		hook := c.beforeCluster
		c.mu.Unlock()
		if hook != nil && len((&client.PatchOptions{}).ApplyOptions(opts).DryRun) == 0 {
			hook(client.ObjectKeyFromObject(cluster))
		}
		if err := c.refusedParameters(cluster, opts); err != nil {
			return err
		}
	}
	if store, ok := obj.(*barmanobjectstore.ObjectStore); ok {
		if c.refuses(obj.GetNamespace()) {
			return apierrors.NewInternalError(errors.New("the spec refuses this ObjectStore apply"))
		}
		if hook := c.applyHook(); hook != nil {
			hook(store)
		}
	}

	return c.Client.Patch(ctx, obj, patch, opts...)
}

// onApply makes hook run before each ObjectStore apply that passes. A nil
// hook removes it.
func (c *objectStoreApplyBlocker) onApply(hook func(store *barmanobjectstore.ObjectStore)) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.beforeApply = hook
}

func (c *objectStoreApplyBlocker) applyHook() func(store *barmanobjectstore.ObjectStore) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.beforeApply
}

// refuse makes every later ObjectStore apply in namespace fail.
func (c *objectStoreApplyBlocker) refuse(namespace string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.refusing[namespace] = true
}

// allow lets the ObjectStore applies of namespace through again.
func (c *objectStoreApplyBlocker) allow(namespace string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.refusing, namespace)
}

// refuses reports whether the ObjectStore applies of namespace fail.
func (c *objectStoreApplyBlocker) refuses(namespace string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.refusing[namespace]
}

type trustReader struct {
	client.Reader
	mu             sync.Mutex
	denied         client.ObjectKey
	deniedContract client.ObjectKey
}

func (r *trustReader) deny(key client.ObjectKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.denied = key
}

func (r *trustReader) denyContract(key client.ObjectKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deniedContract = key
}

// Get can deny a certificate, Cluster or contract read while still allowing writes.
func (r *trustReader) Get(
	ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption,
) error {
	r.mu.Lock()
	denied := key == r.denied
	contractDenied := key == r.deniedContract
	r.mu.Unlock()
	if _, contract := obj.(*v1.DatabaseServerConfig); contract && contractDenied {
		return apierrors.NewForbidden(
			v1.GroupVersion.WithResource("databaseserverconfigs").GroupResource(),
			key.Name,
			errors.New("contract read denied"),
		)
	}
	if denied {
		switch obj.(type) {
		case *corev1.Secret:
			return apierrors.NewForbidden(corev1.Resource("secrets"), key.Name, errors.New("certificate read denied"))
		case *cnpgv1.Cluster:
			return apierrors.NewForbidden(
				cnpgv1.SchemeGroupVersion.WithResource("clusters").GroupResource(),
				key.Name,
				errors.New("cluster read denied"),
			)
		}
	}
	return r.Reader.Get(ctx, key, obj, opts...)
}

// backupListCounter is the client of the manager with a counter over the
// CloudNativePG backup reads, keyed by the namespace each read is scoped to.
// Every spec runs in a namespace of its own, so the counts never cross.
type backupListCounter struct {
	client.Client

	mu     sync.Mutex
	counts map[string]int
	// beforeOutcome runs once, before the next recovery outcome that the
	// reconciler publishes, when a spec set it.
	beforeOutcome func()
	// failStatusPatch makes the next status patch fail, when a spec set it.
	failStatusPatch    bool
	fullNamespace      string
	refuseCAIn         string
	refuseWithdrawalIn string
	deniedPublicCA     client.ObjectKey
	protectedContract  client.ObjectKey
	deletionRefused    chan struct{}
	afterWithdrawal    func()
}

// Apply lets a spec refuse a CA update or cause a status conflict after withdrawal.
func (c *backupListCounter) Apply(
	ctx context.Context,
	obj runtime.ApplyConfiguration,
	opts ...client.ApplyOption,
) error {
	if new(client.ApplyOptions).ApplyOptions(opts).FieldManager != string(caManager) {
		return c.Client.Apply(ctx, obj, opts...)
	}
	patch := obj.(runtime.Unstructured).UnstructuredContent()
	ns, _, _ := unstructured.NestedString(patch, "metadata", "namespace")
	_, setting, _ := unstructured.NestedString(patch, "spec", "caSecretRef", "name")
	c.mu.Lock()
	refuse := setting && ns == c.refuseCAIn
	withdrawalDenied := !setting && ns == c.refuseWithdrawalIn
	c.mu.Unlock()
	if withdrawalDenied {
		return errors.New("the spec refuses CA withdrawal")
	}
	if refuse {
		return errors.New("the spec refuses the new CA reference")
	}
	if err := c.Client.Apply(ctx, obj, opts...); err != nil {
		return err
	}
	if !setting {
		c.mu.Lock()
		hook := c.afterWithdrawal
		c.afterWithdrawal = nil
		c.mu.Unlock()
		if hook != nil {
			hook()
		}
	}
	return nil
}

func (c *backupListCounter) refuseCA(namespace string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refuseCAIn = namespace
}

func (c *backupListCounter) refuseWithdrawal(namespace string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refuseWithdrawalIn = namespace
}

func (c *backupListCounter) onWithdrawal(hook func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.afterWithdrawal = hook
}

func (c *backupListCounter) protectContract(key client.ObjectKey) <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.protectedContract = key
	c.deletionRefused = make(chan struct{})
	return c.deletionRefused
}

// Delete lets a spec deny removal of a superseded contract while allowing updates.
func (c *backupListCounter) Delete(ctx context.Context, obj client.Object, opts ...client.DeleteOption) error {
	if contract, ok := obj.(*v1.DatabaseServerConfig); ok {
		c.mu.Lock()
		refused := c.protectedContract == client.ObjectKeyFromObject(contract)
		if refused && c.deletionRefused != nil {
			close(c.deletionRefused)
			c.deletionRefused = nil
		}
		c.mu.Unlock()
		if refused {
			return errors.New("the spec refuses contract deletion")
		}
	}
	return c.Client.Delete(ctx, obj, opts...)
}

// Create models a namespace that has reached its Secret quota.
func (c *backupListCounter) Create(ctx context.Context, obj client.Object, opts ...client.CreateOption) error {
	c.mu.Lock()
	refuse := c.fullNamespace == obj.GetNamespace() && c.fullNamespace != ""
	c.mu.Unlock()
	if _, ok := obj.(*corev1.Secret); ok && refuse {
		return apierrors.NewForbidden(corev1.Resource("secrets"), obj.GetName(), errors.New("Secret quota exhausted"))
	}
	return c.Client.Create(ctx, obj, opts...)
}

func (c *backupListCounter) refuseSecrets(namespace string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fullNamespace = namespace
}

// Status refuses the next status patch when a spec asked for it, and passes
// every other status write on.
func (c *backupListCounter) Status() client.SubResourceWriter {
	return &refusingStatusWriter{SubResourceWriter: c.Client.Status(), c: c}
}

// refusingStatusWriter is the status writer of backupListCounter.
type refusingStatusWriter struct {
	client.SubResourceWriter
	c *backupListCounter
}

// Patch fails once after failNextStatusPatch.
func (w *refusingStatusWriter) Patch(
	ctx context.Context,
	obj client.Object,
	patch client.Patch,
	opts ...client.SubResourcePatchOption,
) error {
	w.c.mu.Lock()
	refuse := w.c.failStatusPatch
	w.c.failStatusPatch = false
	w.c.mu.Unlock()
	if refuse {
		return apierrors.NewInternalError(errors.New("the spec refuses this status patch"))
	}

	return w.SubResourceWriter.Patch(ctx, obj, patch, opts...)
}

// failNextStatusPatch makes the next status patch of the reconciler fail.
func (c *backupListCounter) failNextStatusPatch() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.failStatusPatch = true
}

func (c *backupListCounter) refusePublicCA(key client.ObjectKey) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deniedPublicCA = key
}

// Patch can deny a write to a public CA or run a hook before a recovery outcome.
func (c *backupListCounter) Patch(
	ctx context.Context,
	obj client.Object,
	patch client.Patch,
	opts ...client.PatchOption,
) error {
	if _, ok := obj.(*corev1.Secret); ok {
		c.mu.Lock()
		denied := c.deniedPublicCA == client.ObjectKeyFromObject(obj)
		c.mu.Unlock()
		if denied {
			return apierrors.NewForbidden(corev1.Resource("secrets"), obj.GetName(), errors.New("patch denied"))
		}
	}
	patchOptions := &client.PatchOptions{}
	patchOptions.ApplyOptions(opts)
	if patchOptions.FieldManager == string(components.RecoveryFieldManager) {
		c.mu.Lock()
		hook := c.beforeOutcome
		c.beforeOutcome = nil
		c.mu.Unlock()
		if hook != nil {
			hook()
		}
	}

	return c.Client.Patch(ctx, obj, patch, opts...)
}

// onNextOutcome makes hook run once, before the next recovery outcome.
func (c *backupListCounter) onNextOutcome(hook func()) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.beforeOutcome = hook
}

// List counts a read of the CloudNativePG backups and passes every read on.
func (c *backupListCounter) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if _, ok := list.(*cnpgv1.BackupList); ok {
		options := &client.ListOptions{}
		for _, opt := range opts {
			opt.ApplyToList(options)
		}
		c.mu.Lock()
		c.counts[options.Namespace]++
		c.mu.Unlock()
	}

	return c.Client.List(ctx, list, opts...)
}

// countIn returns how often the reconciler has read the backups of namespace.
func (c *backupListCounter) countIn(namespace string) int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.counts[namespace]
}

func TestDatabaseServerController(t *testing.T) {
	RegisterFailHandler(Fail)

	RunSpecs(t, "CloudNativePG Server Controller Suite")
}

var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))

	env = envtest.Start(func(mgr ctrl.Manager) error {
		backupLists = &backupListCounter{Client: mgr.GetClient(), counts: map[string]int{}}
		primaries = &fakeWAL{closed: map[string]int{}, holding: map[string]bool{}, silent: map[string]bool{}}

		// Uncached, as SetupWithManager builds it: see the componentClient
		// field. The spec keeps a handle on it to refuse one apply.
		applies, err := client.New(mgr.GetConfig(), client.Options{
			Scheme: mgr.GetScheme(),
			Mapper: mgr.GetRESTMapper(),
		})
		if err != nil {
			return err
		}
		objectStoreApplies = &objectStoreApplyBlocker{
			Client:          applies,
			refusing:        map[string]bool{},
			fixedParameters: map[string][]string{},
			dryRunManagers:  map[string][]string{},
		}
		postgresSettings = &fakeSettings{
			reader:   mgr.GetAPIReader(),
			rejected: map[string]map[string]string{},
			frozen:   map[string]map[string]string{},
			failing:  map[string]bool{},
			asked:    map[string]int{},
		}

		liveReads = &trustReader{Reader: mgr.GetAPIReader()}
		reconciler = &Reconciler{
			Client:          backupLists,
			APIReader:       liveReads,
			Scheme:          mgr.GetScheme(),
			componentClient: objectStoreApplies,
			// Short, so the specs exercise the requeue that waits on the
			// superuser Secret inside their timeout.
			RetryInterval: 500 * time.Millisecond,
			ArchiveWait:   suiteArchiveWait,
			WAL:           primaries,
			Settings:      postgresSettings,
			GracePeriods:  suiteGracePeriods,
		}
		return reconciler.SetupWithManager(mgr)
	})

	ctx, k8sClient = env.Ctx, env.Client

	// Each server of the specs names the shipped class, unless a spec names a
	// class of its own.
	Expect(cloudnativepgclass.NewShipped(k8sClient).Apply(ctx)).To(Succeed())
})

var _ = AfterSuite(func() {
	By("tearing down the test environment")
	Eventually(env.Stop, time.Minute, time.Second).Should(Succeed())
})
