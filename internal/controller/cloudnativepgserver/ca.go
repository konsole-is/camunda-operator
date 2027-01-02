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

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
)

const caManager client.FieldOwner = "camunda-operator/cloudnativepgserver-ca"

var errRecoveryCA = errors.New("publishing the recovery CA")

// clusterForApply keeps the last ownership check next to the cluster apply.
// A recovery can lose its cluster while the public Secret is being published.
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

	source, err := r.readDerivedCluster(ctx, server)
	if err != nil || source.taken != "" || resolved.contractTaken != "" {
		return source, err
	}

	resolved.ca, err = r.publishServerCA(ctx, server, source.cluster, resolved.contract)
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

	current, err := r.readDerivedCluster(ctx, server)
	if err != nil {
		return derivedCluster{}, err
	}
	if current.cluster == nil || current.cluster.UID != source.cluster.UID ||
		current.cluster.Status.Certificates.ServerCASecret != source.cluster.Status.Certificates.ServerCASecret ||
		current.cluster.Status.Certificates.ServerTLSSecret != source.cluster.Status.Certificates.ServerTLSSecret {
		return derivedCluster{}, fmt.Errorf(
			"cluster %s or its certificate references changed during CA publication",
			client.ObjectKeyFromObject(source.cluster),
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
	report bool,
) error {
	values := components.Resolved{DatabaseServerConfig: name}
	published, _, err := r.publishedContract(ctx, server, values)
	if err != nil || published == nil {
		return err
	}
	// The withdrawal can succeed while the status write loses a conflict.
	if published.Spec.CASecretRef == nil &&
		!meta.IsStatusConditionTrue(server.Status.Conditions, v1.ConditionContractReady) {
		return nil
	}
	err = r.verifyHeldCA(ctx, server, published)
	var failure *conditions.PreCheckFailure
	if !errors.As(err, &failure) {
		return err
	}

	if report {
		stageCAFailure(server, failure)
		if !meta.IsStatusConditionFalse(server.Status.Conditions, v1.ConditionReady) {
			stageReadyFailure(server, failure)
		}
	}

	if published.Spec.CASecretRef == nil {
		return nil
	}
	return r.withdrawCA(ctx, published)
}

// Omitting the field from an apply leaves it in place when another manager also owns it.
// Apply an explicit null to the exact contract whose ownership we checked.
func (r *Reconciler) withdrawCA(ctx context.Context, published *v1.DatabaseServerConfig) error {
	patch := &unstructured.Unstructured{Object: map[string]any{
		"spec": map[string]any{"caSecretRef": nil},
	}}
	patch.SetGroupVersionKind(v1.GroupVersion.WithKind(published.GetKind()))
	patch.SetNamespace(published.Namespace)
	patch.SetName(published.Name)
	patch.SetUID(published.UID)
	patch.SetResourceVersion(published.ResourceVersion)
	if err := r.Apply(
		ctx,
		client.ApplyConfigurationFromUnstructured(patch),
		caManager,
		client.ForceOwnership,
	); err != nil {
		return fmt.Errorf(
			"withdrawing the CA from DatabaseServerConfig %s: %w",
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
	source, err := r.readDerivedCluster(ctx, active)
	if err != nil {
		return err
	}
	desired, err := r.serverCA(ctx, active, source.cluster)
	if err != nil {
		return err
	}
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

// recoveryCA keeps the current cluster active until the replacement has credentials and a verified public CA.
func (r *Reconciler) recoveryCA(
	ctx context.Context,
	server *components.Server,
	cluster *cnpgv1.Cluster,
) (*v1.LocalSecretKeyRef, error) {
	ca, err := r.publishServerCA(ctx, server, cluster, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errRecoveryCA, err)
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
) (*v1.LocalSecretKeyRef, error) {
	desired, err := r.serverCA(ctx, server, cluster)
	if err != nil {
		return nil, err
	}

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

	return &v1.LocalSecretKeyRef{Name: desired.Name, Key: components.CAKey}, nil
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
) (*corev1.Secret, error) {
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

	secret, err := components.PublicCASecret(server, ca, leaf)
	if err != nil {
		return nil, &conditions.PreCheckFailure{
			Reason: v1.ReasonInvalidReference,
			Message: fmt.Sprintf(
				"Check the CA Secret %q and server Secret %q for %s: %v",
				certs.ServerCASecret, certs.ServerTLSSecret, host, err,
			),
		}
	}

	return secret, nil
}

func (r *Reconciler) certificate(
	ctx context.Context, server *components.Server, name, key string,
) ([]byte, error) {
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

	return secret.Data[key], nil
}
