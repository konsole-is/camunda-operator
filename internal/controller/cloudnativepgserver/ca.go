/*
Copyright 2027.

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
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/cnpgcluster"
)

const caManager client.FieldOwner = "camunda-operator/cloudnativepgserver-ca"

var errRecoveryCA = errors.New("publishing the recovery CA")

var errMissingRecoveryContract = &conditions.PreCheckFailure{
	Reason:  string(component.GuardBlocked),
	Message: "Waiting to restore the original endpoint after the recovery cluster failed",
}

// heldCheck controls trust renewal and whether this contract determines server readiness.
type heldCheck struct {
	report             bool
	renew              bool
	publicationFailure *conditions.PreCheckFailure
}

// verifiedCA binds the public copy to the Secret versions used for verification.
type verifiedCA struct {
	public   *corev1.Secret
	expires  time.Time
	ca, leaf metav1.ObjectMeta
}

// clusterForApply refreshes the contract in resolved and can publish the
// public Secret. Check resolved.caFailure and resolved.caError even when
// the cluster is safe to apply.
func (r *Reconciler) clusterForApply(
	ctx context.Context, server *components.Server, resolved *resolvedSpec,
) (derivedCluster, error) {
	// Publishing the recovery outcome changes the contract's resource version.
	// Read it after recovery so the next apply uses that version.
	contract, taken, err := r.publishedContract(ctx, server, resolved.values)
	if err != nil {
		return derivedCluster{}, err
	}
	resolved.contract, resolved.contractTaken = contract, taken
	derived, err := r.clusterWithCA(ctx, server, resolved)
	if err != nil {
		return derivedCluster{}, err
	}
	if cutOver(server) && derived.cluster != nil && !cnpgcluster.Converged(derived.cluster) &&
		(contract == nil || contract.Spec.Host != components.ReadWriteHost(server)) {
		if resolved.caError != nil {
			return derivedCluster{}, resolved.caError
		}
		return derivedCluster{}, &conditions.PreCheckFailure{
			Reason:  string(component.GuardBlocked),
			Message: "Waiting for CloudNativePG to report a healthy recovery cluster before switching the endpoint",
		}
	}

	return derived, nil
}

// clusterWithCA can publish the public Secret and sets the CA fields in resolved.
// A nil error still allows a CA failure so suspension and archiving can proceed.
// Report resolved.caFailure and return resolved.caError for retry.
func (r *Reconciler) clusterWithCA(
	ctx context.Context, server *components.Server, resolved *resolvedSpec,
) (derivedCluster, error) {
	source, err := r.readDerivedCluster(ctx, server)
	if err != nil || source.taken != "" || resolved.contractTaken != "" {
		return source, err
	}

	resolved.ca, resolved.caExpires, err = r.publishServerCA(ctx, server, source.cluster, resolved.contract)
	if err != nil && !errors.As(err, &resolved.caFailure) {
		// A refused Secret must not stop suspension or changes to the archive.
		resolved.caError = err
		resolved.caFailure = &conditions.PreCheckFailure{
			Reason: v1.ReasonInvalidReference,
			Message: "Could not publish the CA for " + components.ReadWriteHost(server) +
				". Check the certificate Secrets, permissions and namespace quota",
		}
	}
	if source.cluster == nil {
		return source, nil
	}

	return r.confirmCACluster(ctx, server, source.cluster)
}

// A cluster can fail or start terminating without changing its certificate references.
// Recovery must still have the cluster version it checked before it retires the original.
func (r *Reconciler) confirmCACluster(
	ctx context.Context, server *components.Server, source *cnpgv1.Cluster,
) (derivedCluster, error) {
	current, err := r.readDerivedCluster(ctx, server)
	if err != nil {
		return derivedCluster{}, err
	}
	if current.cluster == nil || current.cluster.UID != source.UID ||
		current.cluster.ResourceVersion != source.ResourceVersion {
		return derivedCluster{}, fmt.Errorf(
			"cluster %s changed during CA publication",
			client.ObjectKeyFromObject(source),
		)
	}

	return current, nil
}

func stageCAFailure(server *components.Server, failure *conditions.PreCheckFailure) {
	if failure != nil {
		stageFailure(server, v1.ConditionContractReady, failure.Reason, failure.Message)
	}
}

// A component can stage a different status before a CA failure overrides it.
// Only a change from the last published status counts as a transition.
func preserveTransitionTime(server, read *components.Server, conditionType string) {
	previous := meta.FindStatusCondition(read.Status.Conditions, conditionType)
	current := meta.FindStatusCondition(server.Status.Conditions, conditionType)
	if previous != nil && current != nil && previous.Status == current.Status {
		current.LastTransitionTime = previous.LastTransitionTime
	}
}

// checkHeldCA withdraws trust even when a failed precheck stops normal publication.
func (r *Reconciler) checkHeldCA(
	ctx context.Context,
	server *components.Server,
	name string,
	check heldCheck,
) error {
	values := components.Resolved{DatabaseServerConfig: name}
	published, _, err := r.publishedContract(ctx, server, values)
	if err != nil {
		if check.report {
			stageHeldCA(server, &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidReference,
				Message: "Cannot check the published CA. Check read access to DatabaseServerConfig " + name,
			})
		}
		return err
	}
	if published == nil {
		return nil
	}
	// A readable copy does not prove that the server could publish it.
	if check.publicationFailure != nil && published.Spec.Host == components.ReadWriteHost(server) {
		return r.withdrawHeldCA(ctx, server, published, check.report, check.publicationFailure)
	}
	if published.DeletionTimestamp.IsZero() {
		if check.renew && matchesEndpoint(server, published.Spec) {
			return r.renewHeldCA(ctx, server, published, check.report)
		}
		// Selection can precede publication. The original still serves clients during that hold.
		if r.cnpgInstalled && cutOver(server) && server.Recovery.PreviousCluster != "" {
			original := originalEndpoint(server)
			if matchesEndpoint(original, published.Spec) {
				return r.renewHeldCA(ctx, original, published, check.report)
			}
		}
	}
	// The withdrawal can succeed while the status write loses a conflict.
	if published.Spec.CASecretRef == nil &&
		!meta.IsStatusConditionTrue(server.Status.Conditions, v1.ConditionContractReady) {
		return nil
	}
	if err := r.verifyHeldCA(ctx, server, published); err != nil {
		return r.withdrawHeldCA(ctx, server, published, check.report, err)
	}
	return nil
}

func (r *Reconciler) withdrawHeldCA(
	ctx context.Context,
	server *components.Server,
	published *v1.DatabaseServerConfig,
	report bool,
	err error,
) error {
	var failure *conditions.PreCheckFailure
	if errors.As(err, &failure) {
		err = nil
	} else {
		// A read failure can outlast a rotation. Withdraw trust and return the error for retry.
		failure = &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: "Could not verify the CA for " + published.Spec.Host + ". Check access to the cluster and certificate Secrets",
		}
	}

	if report {
		stageHeldCA(server, failure)
	}

	if published.Spec.CASecretRef != nil {
		err = errors.Join(err, r.applyCAReference(ctx, published, nil))
	}
	return err
}

func matchesEndpoint(server *components.Server, spec v1.DatabaseServerConfigSpec) bool {
	ref := spec.AdminCredentialsSecretRef
	return spec.Engine == v1.DatabaseEnginePostgres && spec.Host == components.ReadWriteHost(server) &&
		spec.Port == components.PostgresPort &&
		ref.Name == components.SuperuserSecretName(server) && ref.UsernameKey == components.SuperuserUsernameKey &&
		ref.PasswordKey == components.SuperuserPasswordKey
}

// A retained contract keeps its endpoint, credentials and recovery outcome.
func (r *Reconciler) renewHeldCA(
	ctx context.Context, server *components.Server, published *v1.DatabaseServerConfig, report bool,
) error {
	resolved := resolvedSpec{contract: published}
	source, err := r.clusterWithCA(ctx, server, &resolved)
	if err != nil {
		return r.withdrawHeldCA(ctx, server, published, report, err)
	}
	if source.taken != "" {
		resolved.caFailure = &conditions.PreCheckFailure{Reason: v1.ReasonInvalidReference, Message: source.taken}
	}
	if !ptr.Equal(published.Spec.CASecretRef, resolved.ca) {
		if err := r.applyCAReference(ctx, published, resolved.ca); err != nil {
			if resolved.caFailure == nil {
				resolved.caFailure = &conditions.PreCheckFailure{
					Reason:  v1.ReasonInvalidReference,
					Message: "Could not update the CA reference on DatabaseServerConfig " + published.Name,
				}
			}
			if resolved.ca != nil && published.Spec.CASecretRef != nil {
				err = errors.Join(err, r.applyCAReference(ctx, published, nil))
			}
			resolved.caError = errors.Join(resolved.caError, err)
		}
	}
	if report {
		stageHeldCA(server, resolved.caFailure)
	}
	return resolved.caError
}

func stageHeldCA(server *components.Server, failure *conditions.PreCheckFailure) {
	contract := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionContractReady)
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	// Preserve a failure that the contract did not cause.
	restore := instancesAreDown(server) && contract != nil && ready != nil && ready.Status == metav1.ConditionFalse &&
		ready.Reason == contract.Reason && ready.Message == contract.Message
	if failure != nil {
		if restore || ready == nil || ready.Status != metav1.ConditionFalse {
			stageReadyFailure(server, failure)
		}
		stageCAFailure(server, failure)
		return
	}
	if contract != nil {
		switch contract.Reason {
		case v1.ReasonMissingSecret,
			v1.ReasonPostgresVersionUncertain,
			v1.ReasonInvalidReference,
			v1.ReasonCNPGNotInstalled,
			string(component.GuardBlocked):
		default:
			return
		}
	}
	meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
		Type: v1.ConditionContractReady, Status: metav1.ConditionTrue, Reason: string(component.Healthy),
		Message: "The contract is published", ObservedGeneration: server.Generation,
	})
	if restore {
		cluster := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionClusterReady)
		conditions.Stage(server, conditions.Ready(cluster.Status, cluster.Reason, cluster.Message, server.Generation))
	}
}

// Omitting the field from an apply leaves it in place when another manager also owns it.
// An explicit null withdraws it on the exact contract whose ownership we checked.
func (r *Reconciler) applyCAReference(
	ctx context.Context, published *v1.DatabaseServerConfig, ref *v1.LocalSecretKeyRef,
) error {
	var value any
	if ref != nil {
		value = map[string]any{"name": ref.Name, "key": ref.Key}
	}
	return r.applyContractFields(ctx, published, caManager, map[string]any{"caSecretRef": value})
}

// Separate field managers let the provider update the CA and recovery capability independently.
func (r *Reconciler) applyContractFields(
	ctx context.Context,
	published *v1.DatabaseServerConfig,
	manager client.FieldOwner,
	spec map[string]any,
) error {
	patch := &unstructured.Unstructured{Object: map[string]any{"spec": spec}}
	patch.SetGroupVersionKind(v1.GroupVersion.WithKind(published.GetKind()))
	patch.SetNamespace(published.Namespace)
	patch.SetName(published.Name)
	patch.SetUID(published.UID)
	patch.SetResourceVersion(published.ResourceVersion)
	if err := r.Apply(
		ctx,
		client.ApplyConfigurationFromUnstructured(patch),
		manager,
		client.ForceOwnership,
	); err != nil {
		return fmt.Errorf(
			"updating DatabaseServerConfig %s: %w",
			client.ObjectKeyFromObject(published),
			err,
		)
	}
	return nil
}

func (r *Reconciler) verifyHeldCA(
	ctx context.Context,
	server *components.Server,
	published *v1.DatabaseServerConfig,
) error {
	if !r.cnpgInstalled {
		return cnpgNotInstalled()
	}
	active := server.DeepCopy()
	active.Cluster = components.ClusterFromReadWriteHost(server, published.Spec.Host)
	if active.Cluster == "" {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: "The contract does not name a read-write Service of this server",
		}
	}
	record := server.Recovery
	if record != nil && active.Cluster == record.PreviousCluster {
		active.ClusterUID = record.PreviousClusterUID
		active.SystemIdentifier = record.PreviousSystemIdentifier
	}
	source, err := r.readDerivedCluster(ctx, active)
	if err != nil {
		return err
	}
	verified, err := r.serverCA(ctx, active, source.cluster)
	if err != nil {
		return err
	}
	desired := verified.public
	ref := published.Spec.CASecretRef
	if ref == nil || ref.Name != desired.Name || ref.Key != components.CAKey {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: "The published CA no longer matches " + published.Spec.Host,
		}
	}
	live, err := r.readPublicCA(ctx, active, desired)
	if err != nil {
		return err
	}
	if live == nil {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonMissingSecret,
			Message: fmt.Sprintf("Public CA Secret %s not found", client.ObjectKeyFromObject(desired)),
		}
	}
	return nil
}

// originalEndpoint shares the condition updates of the server but keeps its saved identity intact.
func originalEndpoint(server *components.Server) *components.Server {
	original := *server
	original.Cluster = server.Recovery.PreviousCluster
	original.ClusterUID = server.Recovery.PreviousClusterUID
	original.SystemIdentifier = server.Recovery.PreviousSystemIdentifier
	return &original
}

// restoreOriginalContract recreates the endpoint where the next reconcile
// can publish the failure. Keep the saved cutover until that answer succeeds.
func (r *Reconciler) restoreOriginalContract(
	ctx context.Context,
	recCtx component.ReconcileContext,
	server *components.Server,
	resolved resolvedSpec,
) error {
	original := originalEndpoint(server)
	derived, err := r.clusterForApply(ctx, original, &resolved)
	if err != nil {
		return err
	}
	if resolved.contractTaken != "" {
		return &conditions.PreCheckFailure{Reason: v1.ReasonContractTaken, Message: resolved.contractTaken}
	}
	if derived.taken != "" {
		return &conditions.PreCheckFailure{Reason: v1.ReasonClusterTaken, Message: derived.taken}
	}
	if resolved.caError != nil {
		return resolved.caError
	}
	if resolved.caFailure != nil {
		return resolved.caFailure
	}
	if derived.cluster == nil || !cnpgcluster.Converged(derived.cluster) || resolved.ca == nil {
		return errMissingRecoveryContract
	}

	contract, err := components.ContractComponent(original, resolved.values, components.ContractState{
		CA: resolved.ca, ArchiveTaken: resolved.archiveTaken,
	})
	if err != nil {
		return err
	}
	recCtx.Client = checkedClient{Client: recCtx.Client, contract: resolved.contract}
	return contract.Reconcile(ctx, recCtx)
}

// recoveryCA keeps the current cluster active until the replacement has credentials and a verified public CA.
func (r *Reconciler) recoveryCA(
	ctx context.Context,
	server *components.Server,
	cluster *cnpgv1.Cluster,
) (*v1.LocalSecretKeyRef, error) {
	ca, _, err := r.publishServerCA(ctx, server, cluster, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errRecoveryCA, err)
	}
	if ca != nil {
		current, err := r.confirmCACluster(ctx, server, cluster)
		if err != nil {
			return nil, err
		}
		if !hasRecoveryIdentity(current.cluster) {
			return nil, uncertainVersion(
				"Cannot verify the identity or data directory of recovery Cluster %q",
				cluster.Name,
			)
		}
	}
	return ca, nil
}

// recoveryCAStatus separates a CA failure that holds cutover from errors that stop the entire reconcile.
func recoveryCAStatus(err error) (*conditions.PreCheckFailure, error) {
	if !errors.Is(err, errRecoveryCA) {
		return nil, err
	}
	var failure *conditions.PreCheckFailure
	if errors.As(err, &failure) {
		return &conditions.PreCheckFailure{
			Reason:  failure.Reason,
			Message: "Recovery is waiting for the server CA. " + failure.Message,
		}, nil
	}
	return &conditions.PreCheckFailure{
		Reason:  v1.ReasonInvalidReference,
		Message: "Could not publish the recovery CA. Check the certificate Secrets, permissions and namespace quota",
	}, err
}

func (r *Reconciler) publishServerCA(
	ctx context.Context,
	server *components.Server,
	cluster *cnpgv1.Cluster,
	held *v1.DatabaseServerConfig,
) (*v1.LocalSecretKeyRef, time.Time, error) {
	verified, err := r.serverCA(ctx, server, cluster)
	if err != nil {
		return nil, time.Time{}, err
	}

	ref, err := r.publishVerifiedCA(ctx, server, verified, held)
	return ref, verified.expires, err
}

func (r *Reconciler) publishVerifiedCA(
	ctx context.Context,
	server *components.Server,
	verified *verifiedCA,
	held *v1.DatabaseServerConfig,
) (*v1.LocalSecretKeyRef, error) {
	desired := verified.public
	credentials := client.ObjectKey{Namespace: server.Namespace, Name: components.SuperuserSecretName(server)}
	admin, msg, err := secretref.Get(
		ctx,
		r.APIReader,
		credentials,
		components.SuperuserUsernameKey,
		components.SuperuserPasswordKey,
	)
	if err != nil {
		return nil, err
	}
	if msg != "" || !admin.DeletionTimestamp.IsZero() ||
		len(admin.Data[components.SuperuserUsernameKey]) == 0 || len(admin.Data[components.SuperuserPasswordKey]) == 0 {
		if held == nil {
			return nil, nil
		}
		return r.heldCA(ctx, server, held, desired)
	}

	live, err := r.readPublicCA(ctx, server, desired)
	if err != nil {
		return nil, err
	}
	key := client.ObjectKeyFromObject(desired)
	if live == nil {
		// Apply alone can adopt an unowned Secret created between the read and the write.
		// Reserve the name atomically, then bind the apply to that exact object.
		live = desired.DeepCopy()
		if err := r.Create(ctx, live, caManager); err != nil {
			return nil, fmt.Errorf("reserving public CA Secret %s: %w", key, err)
		}
	}

	desired.UID, desired.ResourceVersion = live.UID, live.ResourceVersion
	//nolint:staticcheck // the operator applies typed resources through the client.Apply patch
	if err := r.Patch(ctx, desired, client.Apply, caManager, client.ForceOwnership); err != nil {
		return nil, fmt.Errorf("publishing public CA Secret %s: %w", key, err)
	}

	if err := r.confirmCASecrets(ctx, verified.ca, verified.leaf, admin.ObjectMeta, desired.ObjectMeta); err != nil {
		return nil, err
	}
	return &v1.LocalSecretKeyRef{Name: desired.Name, Key: components.CAKey}, nil
}

// CloudNativePG can replace the server certificate in place without updating the Cluster.
func (r *Reconciler) confirmCASecrets(ctx context.Context, secrets ...metav1.ObjectMeta) error {
	for i := range secrets {
		source := &secrets[i]
		var live metav1.PartialObjectMetadata
		live.SetGroupVersionKind(corev1.SchemeGroupVersion.WithKind("Secret"))
		key := client.ObjectKey{Namespace: source.Namespace, Name: source.Name}
		if err := r.APIReader.Get(ctx, key, &live); err != nil {
			return fmt.Errorf("confirming Secret %s during CA publication: %w", key, err)
		}
		if live.UID != source.UID || live.ResourceVersion != source.ResourceVersion ||
			!live.DeletionTimestamp.IsZero() {
			return fmt.Errorf("the Secret %s changed during CA publication", key)
		}
	}
	return nil
}

// A missing credential blocks publication but the current contract still needs archive updates.
// Keep its CA only when the public copy still matches the active cluster.
func (r *Reconciler) heldCA(
	ctx context.Context,
	server *components.Server,
	held *v1.DatabaseServerConfig,
	desired *corev1.Secret,
) (*v1.LocalSecretKeyRef, error) {
	blocked := &conditions.PreCheckFailure{
		Reason:  string(component.GuardBlocked),
		Message: "Check the username and password in Secret " + components.SuperuserSecretName(server),
	}
	ref := held.Spec.CASecretRef
	if ref == nil || ref.Name != desired.Name || ref.Key != components.CAKey {
		return nil, blocked
	}
	live, err := r.readPublicCA(ctx, server, desired)
	if err != nil {
		return nil, err
	}
	if live == nil {
		return nil, blocked
	}
	return ref, blocked
}

func (r *Reconciler) readPublicCA(
	ctx context.Context,
	server *components.Server,
	desired *corev1.Secret,
) (*corev1.Secret, error) {
	key := client.ObjectKeyFromObject(desired)
	var live corev1.Secret
	err := r.APIReader.Get(ctx, key, &live)
	switch {
	case apierrors.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("reading public CA Secret %s: %w", key, err)
	case !metav1.IsControlledBy(&live, server) || !live.DeletionTimestamp.IsZero() ||
		live.Immutable == nil || !*live.Immutable || len(live.Data) != 1 ||
		!bytes.Equal(live.Data[components.CAKey], desired.Data[components.CAKey]):
		return nil, &conditions.PreCheckFailure{
			Reason: v1.ReasonInvalidReference,
			Message: fmt.Sprintf(
				"Secret %s is not the immutable public CA of %s. Free the name to publish it.",
				key, components.ReadWriteHost(server),
			),
		}
	}
	return &live, nil
}

func (r *Reconciler) serverCA(
	ctx context.Context,
	server *components.Server,
	cluster *cnpgv1.Cluster,
) (*verifiedCA, error) {
	host := components.ReadWriteHost(server)
	if cluster == nil || !metav1.IsControlledBy(cluster, server) || !cluster.DeletionTimestamp.IsZero() ||
		cluster.Name != components.ClusterName(server) || cluster.Namespace != server.Namespace {
		return nil, &conditions.PreCheckFailure{
			Reason:  v1.ReasonMissingSecret,
			Message: "Waiting for the CloudNativePG cluster to report certificates for " + host,
		}
	}

	certs := cluster.Status.Certificates
	ca, err := r.certificate(ctx, server, certs.ServerCASecret, components.CAKey)
	if err != nil {
		return nil, err
	}
	leaf, err := r.certificate(ctx, server, certs.ServerTLSSecret, corev1.TLSCertKey)
	if err != nil {
		return nil, err
	}

	secret, expires, err := components.PublicCASecret(server, ca.Data[components.CAKey], leaf.Data[corev1.TLSCertKey])
	if err != nil {
		return nil, &conditions.PreCheckFailure{
			Reason: v1.ReasonInvalidReference,
			Message: fmt.Sprintf(
				"Check the CA Secret %q and server Secret %q for %s: %v",
				certs.ServerCASecret, certs.ServerTLSSecret, host, err,
			),
		}
	}

	return &verifiedCA{public: secret, expires: expires, ca: ca.ObjectMeta, leaf: leaf.ObjectMeta}, nil
}

func (r *Reconciler) certificate(
	ctx context.Context, server *components.Server, name, key string,
) (*corev1.Secret, error) {
	host := components.ReadWriteHost(server)
	if name == "" {
		return nil, &conditions.PreCheckFailure{
			Reason:  v1.ReasonMissingSecret,
			Message: fmt.Sprintf("Waiting for CloudNativePG to report the Secret with %s for %s", key, host),
		}
	}

	ref := client.ObjectKey{Namespace: server.Namespace, Name: name}
	secret, msg, err := secretref.Get(ctx, r.APIReader, ref, key)
	if err != nil {
		return nil, fmt.Errorf("reading certificate Secret %s: %w", ref, err)
	}
	if msg != "" || !secret.DeletionTimestamp.IsZero() {
		if msg == "" {
			msg = fmt.Sprintf("Secret %s is being deleted", ref)
		}
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: host + ": " + msg}
	}

	return secret, nil
}
