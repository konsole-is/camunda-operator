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

package camundaoptimize

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	clustercomponents "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundaoptimize"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

// errClusterGone reports that the CamundaCluster of spec.clusterRef does not
// exist. It is the one dangling reference that releases the workloads instead
// of keeping them: their pods carry the storage claim of the backend the
// cluster wrote, and the handover gate of the next cluster on that backend
// counts them. Nothing owns them once the cluster is gone, and the render
// builds them again if it comes back.
var errClusterGone = errors.New("the referenced CamundaCluster does not exist")

// mirroredSecrets are the copies of the referenced Secrets that live outside
// the CamundaOptimize namespace: the copied keys and their data, by purpose.
type mirroredSecrets map[components.MirrorPurpose]map[string][]byte

// resolved is what the pre-checks produce: the render input, the Secrets to
// copy into the CamundaOptimize namespace, and what the exporter patch needs.
type resolved struct {
	// Input renders the Optimize workloads.
	Input components.Input
	// Mirrors are the copies of the referenced Secrets that live elsewhere.
	Mirrors mirroredSecrets
	// ClusterKey is the CamundaCluster that the exporter patch targets.
	ClusterKey client.ObjectKey
	// ClusterUID is the UID that the exporter patch carries as a
	// precondition, so an apply cannot put a deleted cluster back.
	ClusterUID types.UID
	// AwaitsBackendClaim reports that the storage claim of the backend parked
	// the workloads: the cluster does not hold the claim, or pods of another
	// cluster still carry it. Nothing tells this controller when either wait
	// ends, so the reconcile that sets this asks for another pass on its timer.
	AwaitsBackendClaim bool
	// ExporterStorage is the storage contract with the credentials reference
	// as the cluster resolves it. The exporter runs in the broker container,
	// so it reads the copy that the cluster's own controller makes, not the
	// copy that this controller makes for the Optimize pods.
	ExporterStorage v1.SearchConfigSpec
}

// resolver accumulates what the pre-checks read: the data of every Secret to
// copy into the CamundaOptimize namespace.
type resolver struct {
	reader   client.Reader
	scheme   *runtime.Scheme
	optimize *v1.CamundaOptimize
	mirrors  mirroredSecrets
	// inputs are the hash inputs of the objects that this controller reads and
	// never writes: the generation of a custom resource and the data digest
	// of a Secret. They roll the pods when a referenced object changes
	// behind an unchanged reference.
	//
	// An object that this controller writes must never go in. Its own write
	// bumps the generation, the hash changes, the pods roll, and the next
	// reconcile hashes the new generation. The referenced CamundaCluster is
	// such an object, because the exporter patch writes its spec. See exists.
	inputs []string
}

// preCheck resolves every reference of optimize, in the documented order: the
// referenced cluster, the attachment to it, its secondary storage, the claim of
// the backend, the version gate, the Management Identity contract and its
// client Secret, the platform config of the cluster, the search engine
// credentials, and the exporter settings already on the cluster. A Secret
// outside the CamundaOptimize namespace is copied into the returned mirrors,
// and the input references the copy, so the renderer only ever names Secrets of
// that namespace.
//
// A failed check returns a *conditions.PreCheckFailure: ClusterAlreadyAttached
// when another CamundaOptimize holds the cluster, InvalidReference for a
// dangling reference or an unknown search engine, StorageTypeMismatch for a
// cluster that is not on a search engine, UnsupportedVersion for a Camunda
// minor that the operator does not support or a cluster with spec.secrets
// below 8.10, VersionMismatch for a minor that differs from the cluster's,
// MissingSecret for a missing Secret or key, and ExporterConflict when an
// exporter setting collides with an entry the user owns. Any other error is a
// transient API failure.
func (r *Reconciler) preCheck(ctx context.Context, optimize *v1.CamundaOptimize) (resolved, error) {
	res := &resolver{
		reader:   r.APIReader,
		scheme:   r.Scheme,
		optimize: optimize,
		mirrors:  mirroredSecrets{},
	}
	out := resolved{
		Input:      components.Input{Optimize: optimize, ClusterName: optimize.Spec.ClusterRef.Name},
		ClusterKey: client.ObjectKey{Namespace: optimize.Namespace, Name: optimize.Spec.ClusterRef.Name},
	}

	// The cluster is read first, before the checks that can fail on the
	// attachment. Neither of those needs it, and a failure at one of them still
	// has to follow a suspended cluster: a logical restore of Elasticsearch
	// suspends the cluster to stop every writer, and an importer left running
	// through a handover writes analytics from half-restored indices.
	var cluster v1.CamundaCluster
	if err := res.exists(ctx, out.ClusterKey, &cluster); err != nil {
		var failure *conditions.PreCheckFailure
		if errors.As(err, &failure) {
			return out, fmt.Errorf("%w: %w", errClusterGone, err)
		}

		return out, err
	}
	out.ClusterUID = cluster.UID
	// The Optimize workloads follow the suspension of the cluster they attach
	// to, by spec.suspend or by the storage claim. spec.suspend is the
	// cluster's own field: MergeSpec carries it through unchanged, so no
	// preset can set it.
	out.Input.Suspended = cluster.Suspended()

	holder, err := r.attachmentHolder(ctx, optimize)
	if err != nil {
		return out, err
	}
	if holder != nil && holder.Name != optimize.Name {
		return out, &conditions.PreCheckFailure{
			Reason: v1.ReasonClusterAlreadyAttached,
			Message: fmt.Sprintf(
				"CamundaOptimize %q is already attached to CamundaCluster %q; one cluster carries one Optimize instance",
				holder.Name,
				optimize.Spec.ClusterRef.Name,
			),
		}
	}

	// The attachment moves before the workloads of the previous holder go, on
	// both handover paths: a deposed holder deletes its own, and a deleted one
	// leaves them to the garbage collector. A render at this point starts a
	// second importer against the same indices, which is the state that one
	// Optimize per cluster exists to prevent.
	other, err := r.otherImporter(ctx, optimize)
	if err != nil {
		return out, err
	}
	if other != "" {
		return out, &conditions.PreCheckFailure{
			Reason: v1.ReasonWaitingForHandover,
			Message: fmt.Sprintf(
				"Deployment %q of the previous Optimize instance still exists, waiting for it to go",
				other,
			),
		}
	}

	storage, err := res.resolveStorage(ctx, &cluster)
	if err != nil {
		return out, err
	}
	// The key comes from the same value that the cluster resolves, so this
	// instance and its cluster meet on one claim.
	key, failure := storage.ClaimKey()
	if failure != nil {
		return out, failure.PreCheck(v1.ReasonInvalidReference)
	}
	out.Input.StorageClaim = clustercomponents.StorageClaimSchema().LeaseName(key)
	out.Input.ClusterUID = cluster.UID

	// A cluster that already reports itself suspended keeps the workloads at
	// zero whatever the claim says, so the reads below cannot change the
	// answer.
	if !out.Input.Suspended {
		if err := r.gateOnStorageClaim(ctx, storage, key, &cluster, &out); err != nil {
			return out, err
		}
	}

	effective, err := res.resolveEffective(ctx, &cluster)
	if err != nil {
		return out, err
	}
	out.Input.Partitions = effective.Partitions()

	if err := res.resolveAuth(ctx, &out); err != nil {
		return out, err
	}

	if err := res.resolvePlatform(ctx, &cluster, &out); err != nil {
		return out, err
	}

	if err := res.resolveSearch(ctx, storage, &out); err != nil {
		return out, err
	}

	if err := checkExporterConflicts(&cluster, out.exporterEnv()); err != nil {
		return out, err
	}

	out.Mirrors = res.mirrors
	slices.Sort(res.inputs)
	out.Input.HashInputs = res.inputs

	return out, nil
}

// resolveStorage resolves the storage of the cluster and requires a search
// engine, because Optimize imports the exported records from Elasticsearch.
// A cluster on another kind reports StorageTypeMismatch whatever its chain.
// Each object that the read returned is a hash input.
func (res *resolver) resolveStorage(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) (*clusterstorage.Storage, error) {
	if failure := clusterstorage.Require(cluster, clusterstorage.KindSearch, "Optimize"); failure != nil {
		return nil, failure.PreCheck(v1.ReasonStorageTypeMismatch)
	}

	ref, failure, err := clusterstorage.Lookup(ctx, res.reader, cluster)
	if err != nil {
		return nil, err
	}
	if failure != nil {
		return nil, failure.PreCheck(v1.ReasonInvalidReference)
	}

	storage, failure, err := ref.Resolve(ctx, res.reader)
	if err != nil {
		return nil, err
	}
	if failure != nil {
		return nil, failure.PreCheck(v1.ReasonInvalidReference)
	}
	for _, obj := range storage.ReadObjects() {
		res.recordGeneration(obj)
	}

	return storage, nil
}

// gateOnStorageClaim parks the workloads of out and sets out.AwaitsBackendClaim,
// which no watch clears, unless cluster holds the storage claim of the backend
// that key names and nothing but cluster and this instance still writes it.
// key is the claim key of storage.
func (r *Reconciler) gateOnStorageClaim(
	ctx context.Context,
	storage *clusterstorage.Storage,
	key string,
	cluster *v1.CamundaCluster,
	out *resolved,
) error {
	held, err := clustercomponents.StorageClaimSchema().
		NewClaim(r.Client, r.APIReader, r.ClaimNamespace).
		Holds(ctx, key, cluster)
	if err != nil {
		return err
	}
	if !held {
		out.Input.Suspended = true
		out.AwaitsBackendClaim = true

		return nil
	}

	// An importer of this instance on that backend says the gate passed
	// before, and only the render at zero holds the pods of another cluster
	// away. A webapp pod says less, because it can be up while the importer is
	// still pending. The importer of a deleted instance of the same cluster
	// says nothing either: it carries the cluster UID as well, and it may still
	// be stopping, so the instance UID keeps it out of this read and the list
	// below waits for it. That list covers every namespace, so the cheap
	// namespaced read comes first.
	own, err := clustercomponents.ClaimsOnOwnPods(
		ctx,
		r.APIReader,
		out.Input.Optimize.Namespace,
		cluster.UID,
		map[string]string{
			labels.ComponentKey:   components.ComponentImporter,
			labels.OptimizeUIDKey: string(out.Input.Optimize.UID),
		},
	)
	if err != nil {
		return err
	}
	if own.Carries(out.Input.StorageClaim) {
		return nil
	}

	// The cluster's Ready lags its claim by a pass, so a held claim does not
	// mean the handover is over.
	//
	// The pods of the cluster are its own, and so are the pods of this
	// instance. A pod of a deleted instance of the same cluster is neither:
	// it carries the cluster UID and an instance UID of its own, it may
	// still be stopping, and its importer writes the analytics indices this
	// one would write.
	writing, err := clustercomponents.OtherPodsOnClaim(
		ctx, r.APIReader, out.Input.StorageClaim, func(podLabels map[string]string) bool {
			if podLabels[labels.ClusterUIDKey] != string(cluster.UID) {
				return false
			}
			instance, ok := podLabels[labels.OptimizeUIDKey]

			return !ok || instance == string(out.Input.Optimize.UID)
		},
	)
	if err != nil {
		return err
	}
	// A writer for another cluster, such as a restore, writes the backend with
	// no pod of that cluster, so the pods alone do not show it.
	writers, err := storagewriter.Live(
		ctx,
		r.APIReader,
		r.ClaimNamespace,
		key,
		out.Input.StorageClaim,
		storage.Contract(),
		cluster.UID,
	)
	if err != nil {
		return err
	}
	if len(writing) > 0 || len(writers) > 0 {
		out.Input.Suspended = true
		out.AwaitsBackendClaim = true
	}

	return nil
}

// resolveEffective merges the preset and the release of the cluster under
// its spec and checks the version gate. The operator must support the minor
// of the cluster and the minor of spec.version. Camunda supports Optimize
// only on a matching minor, so the two minors must be equal. The gate checks
// no patch, so a patch upgrade of the cluster does not stop Optimize before
// spec.version follows it.
func (res *resolver) resolveEffective(
	ctx context.Context,
	cluster *v1.CamundaCluster,
) (clustercomponents.Effective, error) {
	var preset *v1.CamundaClusterPresetSpec
	if cluster.Spec.PresetRef != "" {
		var obj v1.CamundaClusterPreset
		if err := res.get(ctx, client.ObjectKey{Name: cluster.Spec.PresetRef}, &obj); err != nil {
			return clustercomponents.Effective{}, err
		}
		preset = &obj.Spec
	}

	var release *v1.CamundaReleaseSpec
	if cluster.Spec.ReleaseRef != "" {
		var obj v1.CamundaRelease
		if err := res.get(ctx, client.ObjectKey{Name: cluster.Spec.ReleaseRef}, &obj); err != nil {
			return clustercomponents.Effective{}, err
		}
		release = &obj.Spec
	}

	merged := clustercomponents.MergeSpec(cluster.Spec, preset, release)
	// The rules that admission cannot enforce, because a release can supply
	// the values, are checked by the cluster controller and not by the API
	// server.
	// A cluster on a minor that the operator does not support is therefore
	// accepted by the API server and never reconciled. An attachment to one
	// deploys Optimize against a cluster that never comes up.
	if failure := clustercomponents.CheckSupportedVersion(merged); failure != nil {
		failure.Message = fmt.Sprintf("CamundaCluster %q is not reconciled: %s", cluster.Name, failure.Message)
		return clustercomponents.Effective{}, failure
	}
	if err := clustercomponents.ValidateMerged(merged); err != nil {
		return clustercomponents.Effective{}, &conditions.PreCheckFailure{
			Reason: v1.ReasonInvalidReference,
			Message: fmt.Sprintf(
				"CamundaCluster %q has an invalid effective spec and is not reconciled: %s",
				cluster.Name, err,
			),
		}
	}

	effective := clustercomponents.NewEffective(merged)
	if err := camundaversion.Supported(res.optimize.Spec.Version); err != nil {
		return effective, &conditions.PreCheckFailure{
			Reason:  v1.ReasonUnsupportedVersion,
			Message: "spec.version: " + err.Error(),
		}
	}

	// Supported accepted both versions, so both parse.
	want, _ := camundaversion.MinorOf(effective.Version)
	got, _ := camundaversion.MinorOf(res.optimize.Spec.Version)
	if want != got {
		return effective, &conditions.PreCheckFailure{
			Reason: v1.ReasonVersionMismatch,
			Message: fmt.Sprintf(
				"spec.version %q is on minor %s; CamundaCluster %q runs %s, on minor %s",
				res.optimize.Spec.Version, got, cluster.Name, effective.Version, want,
			),
		}
	}

	return effective, nil
}

// resolveAuth reads the cluster-scoped ManagementAuthConfig that
// spec.managementAuthRef names and points its client secret reference at the
// local copy.
func (res *resolver) resolveAuth(ctx context.Context, out *resolved) error {
	var auth v1.ManagementAuthConfig
	key := client.ObjectKey{Name: res.optimize.Spec.ManagementAuthRef}
	if err := res.get(ctx, key, &auth); err != nil {
		return err
	}

	spec := auth.Spec.DeepCopy()
	if err := res.localize(ctx, &spec.ClientSecretRef, components.MirrorPurposeAuthClient); err != nil {
		return err
	}
	auth.Spec = *spec
	out.Input.Auth = &auth

	return nil
}

// resolvePlatform reads the CamundaPlatformConfig that the cluster names and
// points the license reference at its local copy. A cluster that names none
// leaves the platform spec empty, so Optimize runs from the public registry
// without a license.
func (res *resolver) resolvePlatform(ctx context.Context, cluster *v1.CamundaCluster, out *resolved) error {
	if cluster.Spec.PlatformConfigRef == "" {
		return nil
	}

	var cfg v1.CamundaPlatformConfig
	if err := res.get(ctx, client.ObjectKey{Name: cluster.Spec.PlatformConfigRef}, &cfg); err != nil {
		return err
	}
	out.Input.Platform = *cfg.Spec.DeepCopy()

	if out.Input.Platform.LicenseSecretRef != nil {
		return res.localize(ctx, out.Input.Platform.LicenseSecretRef, components.MirrorPurposeLicense)
	}

	return nil
}

// resolveSearch fills both storage views and the engine that names their
// variables: the one the Optimize pods read and the one the exporter patch
// carries. The contract lives in the namespace of the Optimize instance and of
// its cluster, so both views name the Secrets of that namespace and the two
// agree.
func (res *resolver) resolveSearch(
	ctx context.Context,
	storage *clusterstorage.Storage,
	out *resolved,
) error {
	search := storage.Search.DeepCopy()

	credentials := search.CredentialsSecretRef
	if err := res.checkLocalSecret(
		ctx, credentials.Name, credentials.UsernameKey, credentials.PasswordKey,
	); err != nil {
		return err
	}
	if ca := search.CASecretRef; ca != nil {
		if err := res.checkLocalSecret(ctx, ca.Name, ca.Key); err != nil {
			return err
		}
	}
	out.Input.Storage = *search
	out.Input.Engine = storage.Engine
	out.ExporterStorage = *search

	return nil
}

// checkLocalSecret checks that the Secret named name in the namespace of the
// Optimize instance carries keys, and records a digest of their values as a
// render input. Every reference of a namespaced kind resolves here, so no copy is
// involved.
func (res *resolver) checkLocalSecret(ctx context.Context, name string, keys ...string) error {
	_, err := res.secret(ctx, client.ObjectKey{Namespace: res.optimize.Namespace, Name: name}, "", keys...)

	return err
}

// checkExporterConflicts refuses to apply the exporter settings when the
// cluster already carries an entry of the same name that supplies its value
// the other way. Server-side apply would merge the two into one entry with
// both a value and a valueFrom, which a container rejects, so the rollout of
// the cluster would stall while the CamundaCluster still looked healthy.
func checkExporterConflicts(cluster *v1.CamundaCluster, desired []corev1.EnvVar) error {
	if cluster.Spec.Zeebe == nil {
		return nil
	}

	conflicts := components.ExporterConflicts(desired, cluster.Spec.Zeebe.ExtraEnv)
	if len(conflicts) == 0 {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason: v1.ReasonExporterConflict,
		Message: fmt.Sprintf(
			"spec.zeebe.extraEnv of CamundaCluster %q carries %s with the other kind of value; "+
				"remove the entries or let the operator own them",
			cluster.Name, strings.Join(conflicts, ", "),
		),
	}
}

// get reads the referenced object through exists and records its generation as
// a hash input, so a change to that object rolls the pods.
//
// Use it only for an object that this controller never writes. The referenced
// CamundaCluster goes through exists instead.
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

// exists reads the referenced object without the cache and records no hash
// input. A missing object maps to InvalidReference, naming the kind and the
// reference (with its namespace for a namespaced kind). Any other error is a
// transient API failure.
//
// The referenced CamundaCluster is read through exists, not through get. This
// controller writes that object: the exporter patch sets spec.zeebe.extraEnv on
// it, which bumps its generation. A hash over that generation would roll the
// pods in answer to the controller's own write, and again on every unrelated
// edit of the cluster, such as a replica count or a label. Nothing is lost. The
// pods read no field of the cluster spec: the partition count and the version
// are already in the rendered environment and the image, which the hash covers
// through the rendered output, and the preset that can supply the partition
// count is hashed through get.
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

// secret checks that the Secret at key carries every one of keys and records
// a digest of their values as a hash input. When the Secret lives outside the
// CamundaOptimize namespace, it copies the keys into the mirror of that
// purpose and returns the key of the copy in the CamundaOptimize namespace;
// otherwise it returns key unchanged. A missing Secret or key maps to
// MissingSecret.
func (res *resolver) secret(
	ctx context.Context,
	key client.ObjectKey,
	purpose components.MirrorPurpose,
	keys ...string,
) (client.ObjectKey, error) {
	found, msg, err := secretref.Get(ctx, res.reader, key, keys...)
	if err != nil {
		return client.ObjectKey{}, fmt.Errorf("reading Secret %q: %w", key, err)
	}
	if msg != "" {
		return client.ObjectKey{}, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: msg}
	}
	// The hash input is the Secret that was read, never the copy that this
	// controller applies. Hashing the copy would feed the controller's own
	// write back into the hash.
	res.inputs = append(res.inputs, "Secret/"+objectPath(key)+"="+secretref.DataDigest(found, keys...))

	if key.Namespace == res.optimize.Namespace {
		return key, nil
	}

	data := make(map[string][]byte, len(keys))
	for _, k := range keys {
		data[k] = found.Data[k]
	}
	res.mirrors[purpose] = data

	return client.ObjectKey{
		Namespace: res.optimize.Namespace,
		Name:      components.MirroredSecretName(res.optimize, purpose),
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
