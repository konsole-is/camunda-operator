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

package camundacluster

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/apikind"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/leaseclaim"
	"github.com/konsole-is/camunda-operator/pkg/mirror"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
)

// eventReasonDumpCredentials is recorded when the backup credentials of the
// database do not resolve. Only dump Jobs consume them, so the cluster warns
// and does not park.
const eventReasonDumpCredentials = "DumpCredentialsUnresolved"

// eventReasonTrustStoreOptions is recorded when a process needs the JVM trust
// store but reads JAVA_TOOL_OPTIONS from a reference. The operator cannot add
// its options to such an entry, and the referenced value can already name a
// trust store, so the cluster warns and does not park.
const eventReasonTrustStoreOptions = "TrustStoreOptionsNotApplied"

// msgSecretKeyInTwoSecrets refuses a file secret store whose Secrets share a
// key: each key is one file of the store, and one file cannot hold the values
// of both.
const msgSecretKeyInTwoSecrets = "key %q is in Secret %s and in Secret %s of spec.secrets.store.file. " +
	"Each key of the store must be in one Secret only"

// mirroredSecrets are the copies of the referenced Secrets that live outside
// the cluster namespace: the copied keys and their data, by purpose.
type mirroredSecrets map[components.MirrorPurpose]map[string][]byte

// resolver accumulates what the pre-checks read: the hash inputs of every
// referenced object and the data of every Secret to mirror. Each resolve
// method fills exactly one part of the render input.
type resolver struct {
	reader client.Reader
	// claims runs the storage claim protocol over the Leases of the operator
	// namespace. Its reads go through the uncached reader, as the protocol
	// demands.
	claims *leaseclaim.Claim[*v1.CamundaCluster]
	// claimNamespace holds the storage claim Leases and the writer Leases.
	claimNamespace string
	scheme         *runtime.Scheme
	cluster        *v1.CamundaCluster
	recorder       events.EventRecorder
	inputs         []string
	mirrors        mirroredSecrets
}

// preCheck resolves every reference of cluster into the render input, in the
// documented order: the preset, the release and the merged spec, the platform
// config and its Secrets, the storage and its chain, the Secrets of the file
// secret store, the object storage references, whether the cluster serves the
// ServiceMonitor kind, the claim on the backend of the storage. Every Secret is
// checked for its keys through the uncached reader. A Secret outside the
// cluster namespace is copied into the returned mirrors, and the input
// references the copy, so the renderer only ever names Secrets of the cluster
// namespace. HashInputs carry a digest of the keys that the workloads read from
// each Secret, except the Secrets of the file secret store, and the generation
// of every CR read, the fingerprint for the preset, sorted, so a change to any
// of them rolls the pods. The inputs of the buckets go to BucketHashInputs
// instead. A failed check returns a *conditions.PreCheckFailure:
// InvalidReference for a dangling reference, an invalid effective spec, or a
// key in two Secrets of the file secret store, ServerVersionUnknown for a
// database server whose version is not known yet, UnsupportedVersion for a
// version that the operator does not support, for spec.secrets below Camunda
// 8.10, or for a server below the floor of the minor, MissingSecret for a
// missing Secret or key. Any other error is a transient API failure.
func (r *CamundaClusterReconciler) preCheck(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) (components.Input, mirroredSecrets, error) {
	res := &resolver{
		reader:         r.APIReader,
		claims:         components.StorageClaimSchema().NewClaim(r.Client, r.APIReader, r.ClaimNamespace),
		claimNamespace: r.ClaimNamespace,
		scheme:         r.Scheme,
		cluster:        cluster,
		recorder:       r.EventRecorder,
		mirrors:        mirroredSecrets{},
	}
	in := components.Input{Cluster: cluster}

	steps := []func(context.Context, *components.Input) error{
		res.resolveEffective,
		res.resolvePlatform,
		res.resolveAuth,
		res.resolveStorage,
		res.resolveSecrets,
		res.warnReferencedJavaToolOptions,
		res.resolveObjectStorage,
		r.resolveServiceMonitor,
		// The claim comes last: a cluster takes a backend only on a pass
		// whose every other input resolved, so a repoint whose later check
		// fails keeps the old backend and takes nothing it cannot render on.
		res.claimStorage,
	}
	for _, step := range steps {
		if err := step(ctx, &in); err != nil {
			return in, nil, err
		}
	}

	slices.Sort(res.inputs)
	in.HashInputs = res.inputs

	return in, res.mirrors, nil
}

// resolveEffective reads the preset that spec.presetRef names and the
// release that spec.releaseRef names, merges them under the cluster spec,
// validates the result, and sets in.Effective and in.Images. A version that
// the operator does not support, and spec.secrets below Camunda 8.10, map to
// UnsupportedVersion. An invalid merged spec maps to InvalidReference with
// the fields named.
func (res *resolver) resolveEffective(ctx context.Context, in *components.Input) error {
	var preset *v1.CamundaClusterPresetSpec
	if res.cluster.Spec.PresetRef != "" {
		var obj v1.CamundaClusterPreset
		key := client.ObjectKey{Name: res.cluster.Spec.PresetRef}
		if err := res.exists(ctx, key, &obj); err != nil {
			return err
		}

		// The fingerprint, not the generation: the generation moves for
		// every spec change, and this input is hashed into every process, so
		// a passwordRotation set on a preset would restart the brokers of
		// every cluster that inherits it. Only connectors follow the admin
		// password, through Input.AdminPasswordHash.
		fingerprint, err := components.PresetFingerprint(obj.Spec)
		if err != nil {
			return err
		}
		res.inputs = append(res.inputs, res.objectKind(&obj)+"/"+objectPath(key)+"="+fingerprint)

		preset = &obj.Spec
	}

	var release *v1.CamundaReleaseSpec
	if res.cluster.Spec.ReleaseRef != "" {
		var obj v1.CamundaRelease
		if err := res.get(ctx, client.ObjectKey{Name: res.cluster.Spec.ReleaseRef}, &obj); err != nil {
			return err
		}
		release = &obj.Spec
	}

	merged := components.MergeSpec(res.cluster.Spec, preset, release)
	if failure := components.CheckSupportedVersion(merged); failure != nil {
		return failure
	}
	if err := components.ValidateMerged(merged); err != nil {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: "invalid effective spec: " + err.Error(),
		}
	}
	in.Effective = components.NewEffective(merged)
	if res.cluster.SuspendRequested() {
		in.Effective.Suspend = true
	}
	in.Images = components.ReleaseImages(merged, release)

	return nil
}

// resolvePlatform reads the CamundaPlatformConfig that spec.platformConfigRef
// names into in.Platform and points the license reference at its local copy.
func (res *resolver) resolvePlatform(ctx context.Context, in *components.Input) error {
	var cfg v1.CamundaPlatformConfig
	if err := res.get(ctx, client.ObjectKey{Name: res.cluster.Spec.PlatformConfigRef}, &cfg); err != nil {
		return err
	}
	in.Platform = *cfg.Spec.DeepCopy()

	if in.Platform.LicenseSecretRef != nil {
		return res.localize(ctx, in.Platform.LicenseSecretRef, components.MirrorPurposeLicense)
	}

	return nil
}

// resolveAuth checks the client secret of the effective authentication. It
// needs in.Effective and in.Platform. Under oidc the effective client secret
// is the cluster one when the cluster (or its preset) sets it, otherwise the
// platform one. A cluster reference names a Secret of the cluster namespace.
// The platform config is cluster-scoped, so its Secret gets a local copy.
func (res *resolver) resolveAuth(ctx context.Context, in *components.Input) error {
	if auth := in.Effective.Auth; auth != nil && auth.ClientSecretRef != nil {
		return res.checkLocalSecret(ctx, auth.ClientSecretRef.Name, auth.ClientSecretRef.Key)
	}
	if components.ResolveAuth(*in).Method != v1.AuthenticationMethodOIDC {
		return nil
	}
	if in.Platform.Auth != nil && in.Platform.Auth.OIDC != nil {
		return res.localize(ctx, &in.Platform.Auth.OIDC.ClientSecretRef, components.MirrorPurposeOIDCClient)
	}

	return nil
}

// resolveStorage resolves the storage of the cluster into in.Storage, records
// each object that it read as a hash input, and checks the Secrets that the
// pods read. It needs in.Effective. A SearchConfig or a DatabaseServerConfig
// that does not report the version of the server that its spec names yet
// maps to ServerVersionUnknown. A server below the floor of the minor of the
// cluster maps to UnsupportedVersion.
func (res *resolver) resolveStorage(ctx context.Context, in *components.Input) error {
	storage, failure, err := clusterstorage.Resolve(ctx, res.reader, res.cluster)
	if err != nil {
		return err
	}
	if failure != nil {
		return failure.PreCheck(v1.ReasonInvalidReference)
	}
	for _, obj := range storage.ReadObjects() {
		res.recordGeneration(obj)
	}
	in.Storage.Storage = *storage

	if es := storage.Search; es != nil {
		credentials := es.CredentialsSecretRef
		if err := res.checkLocalSecret(
			ctx, credentials.Name, credentials.UsernameKey, credentials.PasswordKey,
		); err != nil {
			return err
		}
		if ca := es.CASecretRef; ca != nil {
			if err := res.checkLocalSecret(ctx, ca.Name, ca.Key); err != nil {
				return err
			}
		}

		contract, ok := storage.Object.(*v1.SearchConfig)
		if !ok {
			return fmt.Errorf("the search storage %s holds no SearchConfig", storage.Key)
		}
		if failure := serverVersionUnknown(contract); failure != nil {
			return failure
		}

		version := contract.Status.ServerVersion
		if minor, facts, ok := floorFacts(in.Effective.Version); ok && !storage.Engine.AllowsVersion(facts, version) {
			return belowFloor(minor, storage.Engine.FloorText(facts), version)
		}

		return nil
	}

	server := storage.Read.DatabaseServerConfig
	if failure := serverVersionUnknown(server); failure != nil {
		return failure
	}

	version := server.Status.ServerVersion
	if minor, facts, ok := floorFacts(in.Effective.Version); ok && !facts.PostgresMajor.AllowsVersion(version) {
		return belowFloor(minor, fmt.Sprintf("PostgreSQL %d or later", facts.PostgresMajor), version)
	}

	creds := storage.Database.Credentials
	if err := res.checkLocalSecret(ctx, creds.Name, creds.UsernameKey, creds.PasswordKey); err != nil {
		return err
	}

	return res.checkDumpCredentials(ctx, storage.Read.DatabaseConfig.Spec.BackupCredentialsSecretRef)
}

// resolveSecrets checks that every Secret of the file secret store exists in
// the cluster namespace, and that no key is in two of them. It needs
// in.Effective. A missing Secret maps to MissingSecret, and a key in two
// Secrets maps to InvalidReference. It records no hash input: the store reads
// its files on each call, so a changed value must not roll the pods.
func (res *resolver) resolveSecrets(ctx context.Context, in *components.Input) error {
	if in.Effective.Secrets == nil || in.Effective.Secrets.Store.File == nil {
		return nil
	}

	holders := map[string]string{}
	for _, ref := range in.Effective.Secrets.Store.File.SecretRefs {
		key := client.ObjectKey{Namespace: res.cluster.Namespace, Name: ref.Name}
		secret, msg, err := secretref.Get(ctx, res.reader, key)
		if err != nil {
			return fmt.Errorf("reading Secret %q: %w", key, err)
		}
		if msg != "" {
			return &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: msg}
		}

		for _, k := range slices.Sorted(maps.Keys(secret.Data)) {
			if holder, held := holders[k]; held {
				return &conditions.PreCheckFailure{
					Reason:  v1.ReasonInvalidReference,
					Message: fmt.Sprintf(msgSecretKeyInTwoSecrets, k, holder, objectPath(key)),
				}
			}
			holders[k] = objectPath(key)
		}
	}

	return nil
}

// probedContract is the contract of a storage server whose status records the
// version that the server reported.
type probedContract interface {
	client.Object
	GetKind() string
	ProbedForCurrentSpec() bool
	ProbedBefore() bool
}

// serverVersionUnknown returns the failure for a contract whose status does
// not describe the server that its spec names, or nil.
func serverVersionUnknown(contract probedContract) *conditions.PreCheckFailure {
	if contract.ProbedForCurrentSpec() {
		return nil
	}

	message := fmt.Sprintf(
		"%s %s has not reported the version of its server yet. Wait until it reports Ready",
		contract.GetKind(), client.ObjectKeyFromObject(contract),
	)
	if contract.ProbedBefore() {
		message = fmt.Sprintf(
			"%s %s has not reached the server that its spec names now, so the version "+
				"that it reports belongs to the server before that change. Wait until it reports Ready",
			contract.GetKind(), client.ObjectKeyFromObject(contract),
		)
	}

	return &conditions.PreCheckFailure{Reason: v1.ReasonServerVersionUnknown, Message: message}
}

// checkDumpCredentials reports the backup user of the database as a Warning
// event when it does not resolve. Only dump Jobs consume it, so the cluster
// neither parks nor rolls its pods on it, and the backup that needs it parks
// on its own pre-check. The Secret is no hash input. A nil reference means
// that the database takes no dumps.
func (res *resolver) checkDumpCredentials(
	ctx context.Context,
	ref *v1.LocalCredentialsSecretRef,
) error {
	if ref == nil {
		return nil
	}

	key := client.ObjectKey{Namespace: res.cluster.Namespace, Name: ref.Name}
	msg, err := secretref.CheckKeys(ctx, res.reader, key, ref.UsernameKey, ref.PasswordKey)
	if err != nil {
		return fmt.Errorf("reading Secret %q: %w", key, err)
	}
	if msg != "" {
		res.recorder.Eventf(
			res.cluster,
			nil,
			corev1.EventTypeWarning,
			eventReasonDumpCredentials,
			eventActionReconcile,
			"The dump credentials do not resolve, so backups of this cluster will park: %s",
			msg,
		)
	}

	return nil
}

// warnReferencedJavaToolOptions warns about every process that needs the JVM
// trust store but reads JAVA_TOOL_OPTIONS from a reference. It needs
// in.Effective and in.Storage, and it never fails: the referenced value can
// already name a trust store that holds the certificate authority, so the
// combination is legal and only the operator options are lost.
func (res *resolver) warnReferencedJavaToolOptions(_ context.Context, in *components.Input) error {
	referenced := components.ReferencedJavaToolOptions(*in)
	if len(referenced) == 0 {
		return nil
	}

	res.recorder.Eventf(
		res.cluster,
		nil,
		corev1.EventTypeWarning,
		eventReasonTrustStoreOptions,
		eventActionReconcile,
		"Processes %s read JAVA_TOOL_OPTIONS from a reference, "+
			"so the operator cannot add the trust store options. "+
			"The operator builds the trust store at %s. "+
			"If the referenced value does not name it, the %s export fails",
		strings.Join(referenced, ", "),
		components.TrustStorePath,
		in.Storage.Engine.DisplayName,
	)

	return nil
}

// get reads the referenced object without the cache and records its
// generation as a hash input. A missing object maps to InvalidReference,
// naming the kind and the reference.
func (res *resolver) get(ctx context.Context, key client.ObjectKey, obj client.Object) error {
	if err := res.exists(ctx, key, obj); err != nil {
		return err
	}
	res.recordGeneration(obj)

	return nil
}

// recordGeneration records the generation of obj as a hash input.
func (res *resolver) recordGeneration(obj client.Object) {
	res.inputs = append(
		res.inputs,
		res.objectKind(obj)+"/"+objectPath(client.ObjectKeyFromObject(obj))+"="+
			strconv.FormatInt(obj.GetGeneration(), 10),
	)
}

// exists reads the referenced object without the cache. A missing object maps
// to InvalidReference, naming the kind and the reference (with its namespace
// for a namespaced kind). Any other error is a transient API failure.
func (res *resolver) exists(ctx context.Context, key client.ObjectKey, obj client.Object) error {
	if err := res.reader.Get(ctx, key, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidReference,
				Message: fmt.Sprintf("%s %q not found", res.objectKind(obj), objectPath(key)),
			}
		}
		return fmt.Errorf("reading %s %q: %w", res.objectKind(obj), key, err)
	}

	return nil
}

// localize checks the Secret of ref through secret and rewrites ref to its
// local key.
func (res *resolver) localize(ctx context.Context, ref *v1.SecretKeyRef, purpose components.MirrorPurpose) error {
	local, err := res.secret(ctx, client.ObjectKey{Namespace: ref.Namespace, Name: ref.Name}, purpose, ref.Key)
	if err != nil {
		return err
	}
	ref.Name, ref.Namespace = local.Name, local.Namespace

	return nil
}

// checkLocalSecret checks that the Secret named name in the cluster namespace
// carries keys, and records a digest of their values as a render input. Every
// reference of a namespaced kind resolves here, so no copy is involved.
func (res *resolver) checkLocalSecret(ctx context.Context, name string, keys ...string) error {
	_, err := res.secret(ctx, client.ObjectKey{Namespace: res.cluster.Namespace, Name: name}, "", keys...)

	return err
}

// secret checks that the Secret at key carries every one of keys and records
// a digest of their values as a hash input. When purpose is set and the Secret
// lives outside the cluster namespace, it copies the keys into the mirror of
// that purpose and returns the key of the copy in the cluster namespace, the
// key that pkg/mirror resolves for a reader; otherwise it returns key
// unchanged. A missing Secret or key maps to MissingSecret.
func (res *resolver) secret(
	ctx context.Context,
	key client.ObjectKey,
	purpose components.MirrorPurpose,
	keys ...string,
) (client.ObjectKey, error) {
	secret, msg, err := secretref.Get(ctx, res.reader, key, keys...)
	if err != nil {
		return client.ObjectKey{}, fmt.Errorf("reading Secret %q: %w", key, err)
	}
	if msg != "" {
		return client.ObjectKey{}, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: msg}
	}
	res.inputs = append(res.inputs, "Secret/"+objectPath(key)+"="+secretref.DataDigest(secret, keys...))

	if purpose == "" || !mirror.Needed(res.cluster, key.Namespace) {
		return key, nil
	}

	data := make(map[string][]byte, len(keys))
	for _, k := range keys {
		data[k] = secret.Data[k]
	}
	res.mirrors[purpose] = data

	return client.ObjectKey{
		Namespace: res.cluster.Namespace,
		Name:      mirror.LocalSecretName(res.cluster, key.Namespace, key.Name, purpose),
	}, nil
}

// objectPath returns "<namespace>/<name>" for a namespaced key and "<name>"
// for a cluster-scoped one.
func objectPath(key client.ObjectKey) string {
	if key.Namespace == "" {
		return key.Name
	}
	return key.Namespace + "/" + key.Name
}

// objectKind returns the kind of obj from the scheme. A typed read leaves
// TypeMeta empty, so the object cannot tell.
func (res *resolver) objectKind(obj client.Object) string {
	gvk, err := apiutil.GVKForObject(obj, res.scheme)
	if err != nil {
		return fmt.Sprintf("%T", obj)
	}
	return gvk.Kind
}

// resolveServiceMonitor sets in.ServiceMonitorSupported to whether the
// Kubernetes cluster serves the ServiceMonitor kind. On a cluster without the
// prometheus-operator CRDs the components then omit the resource instead of
// failing every reconcile.
func (r *CamundaClusterReconciler) resolveServiceMonitor(_ context.Context, in *components.Input) error {
	served, err := apikind.Served(
		r.restMapper, monitoringv1.SchemeGroupVersion.WithKind(monitoringv1.ServiceMonitorsKind),
	)
	in.ServiceMonitorSupported = served

	return err
}
