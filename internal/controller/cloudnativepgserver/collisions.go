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
	"slices"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
)

// contractPublication records the name published this pass or why an older contract still needs trust.
type contractPublication struct {
	name            string
	held            bool
	renewRetained   bool
	archiveDisabled bool
	caFailure       *conditions.PreCheckFailure
}

// checkedClient binds component writes to the cluster and contract checked before publication.
type checkedClient struct {
	client.Client
	cluster  *cnpgv1.Cluster
	contract *v1.DatabaseServerConfig
}

// Patch restores the UID and resource version that OCF clears before applying a resource.
func (c checkedClient) Patch(
	ctx context.Context,
	obj client.Object,
	patch client.Patch,
	opts ...client.PatchOption,
) error {
	// Version zero allows creation but rejects updates to custom resources.
	// An unconditional apply can adopt an object created since the last read.
	switch target := obj.(type) {
	case *cnpgv1.Cluster:
		if c.cluster == nil {
			target.ResourceVersion = "0"
		} else {
			target.UID, target.ResourceVersion = c.cluster.UID, c.cluster.ResourceVersion
		}
	case *v1.DatabaseServerConfig:
		if c.contract == nil {
			target.ResourceVersion = "0"
		} else {
			target.UID, target.ResourceVersion = c.contract.UID, c.contract.ResourceVersion
		}
	}
	return c.Client.Patch(ctx, obj, patch, opts...)
}

// publishedContract returns the contract this server controls, or a reason
// to block publication when someone else holds the name.
//
// A contract that exists and carries no controller is taken, the way a
// CloudNativePG cluster of the same shape is: it is the bring-your-own-server
// API, so a person wrote it for a PostgreSQL server the operator does not run.
// The guard of the contract component reads this message, because
// component.BlockOnForeignController blocks on a controller of somebody else
// and that contract carries none.
//
// The read also reaches the holder on a pass where the block never fires: the
// contract sits behind the superuser Secret, and a blocked resource stops
// every resource after it, so a server still waiting for that Secret would
// report the wait and never the holder.
func (r *Reconciler) publishedContract(
	ctx context.Context,
	server *components.Server,
	values components.Resolved,
) (*v1.DatabaseServerConfig, string, error) {
	if values.DatabaseServerConfig == "" {
		return nil, "", nil
	}

	key := types.NamespacedName{Namespace: server.Namespace, Name: values.DatabaseServerConfig}

	var contract v1.DatabaseServerConfig
	if err := r.APIReader.Get(ctx, key, &contract); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, "", nil
		}

		return nil, "", fmt.Errorf("reading DatabaseServerConfig %s: %w", key, err)
	}

	// The controller reference alone, not ownedByServer. A contract that
	// carries our reference and lost its label is ours to repair, and holding
	// it against ourselves would name this server as its own holder.
	holder := metav1.GetControllerOf(&contract)
	if holder != nil && holder.UID == server.UID {
		return &contract, "", nil
	}

	return nil, components.ContractTakenMessage(values.DatabaseServerConfig, holder), nil
}

// archiveTaken says why the Barman Cloud ObjectStore of the name the server
// derives is not this server's to write, and returns the empty string when it
// is: the spec asks for no archive, no object of that name exists, nothing
// controls it, or this server controls it.
//
// An ObjectStore that nothing controls is adopted, where a contract and a
// CloudNativePG cluster of the same shape are refused. It carries the location
// of an archive and the way the plugin reaches it, both of which this server
// resolves from its own ObjectStorageConfig, so the apply takes no data of
// anybody. It is also what component.BlockOnForeignController does with one,
// so a message here names a holder that the apply then writes over on the
// same pass.
//
// The read is what keeps the cluster off the bucket of another owner. The
// archive plugin entry of the cluster names this ObjectStore, so the apply of
// the cluster runs before the block on the ObjectStore is ever reached, and
// CloudNativePG writes the write-ahead log of this server through whatever
// object holds the name.
func (r *Reconciler) archiveTaken(
	ctx context.Context,
	server *components.Server,
	values components.Resolved,
) (string, error) {
	if !components.Archiving(values) {
		return "", nil
	}

	name := components.ObjectStoreName(server)
	key := types.NamespacedName{Namespace: server.Namespace, Name: name}

	var store barmanobjectstore.ObjectStore
	if err := r.APIReader.Get(ctx, key, &store); err != nil {
		if apierrors.IsNotFound(err) {
			return "", nil
		}

		return "", fmt.Errorf("reading the Barman Cloud ObjectStore %s: %w", key, err)
	}

	holder := metav1.GetControllerOf(&store)
	if holder == nil || holder.UID == server.UID {
		return "", nil
	}

	return components.ArchiveTakenMessage(name, *holder), nil
}

// serviceAccountTaken says why the ServiceAccount of the instance pods is not
// this server's, and returns the empty string when no object of that name
// exists, nothing controls it, or this server controls it.
func (r *Reconciler) serviceAccountTaken(
	ctx context.Context,
	server *components.Server,
) (string, error) {
	key := types.NamespacedName{Namespace: server.Namespace, Name: components.ServiceAccountName(server.DatabaseServer)}

	var account corev1.ServiceAccount
	if err := r.APIReader.Get(ctx, key, &account); err != nil {
		if apierrors.IsNotFound(err) {
			return "", nil
		}

		return "", fmt.Errorf("reading the ServiceAccount %s: %w", key, err)
	}

	holder := metav1.GetControllerOf(&account)
	if holder == nil || holder.UID == server.UID {
		return "", nil
	}

	return fmt.Sprintf("ServiceAccount %q is controlled by %s %q", key.Name, holder.Kind, holder.Name), nil
}

// reconcileRetainedContracts checks trust on contracts still in use and removes superseded ones.
//
// spec.databaseServerConfig can be renamed. The contract of the name before it
// keeps its owner reference and its pitr.recovery: operator declaration, so a
// PointInTimeRestore that resolves through it writes a request on an object
// that this controller never reads again. That restore waits for an answer
// that never comes.
//
// Deletion waits for the new contract, so a blocked rename keeps the old one.
//
// The contract that status.recovery names is never swept. It carries the
// request while the recovery runs, and it carries the answer afterwards:
// spec.pitr.lastRecovery on that object is the only place a PointInTimeRestore
// reads the result from. Sweeping it the moment the answer lands fails a
// rollback that succeeded. It goes when the next recovery answers on another
// contract, and status.recovery names that one instead.
//
// The list is cached: the contract is owned and watched.
func (r *Reconciler) reconcileRetainedContracts(
	ctx context.Context, server *components.Server, publication contractPublication,
) error {
	// A failed rotation still needs to withdraw trust on every contract that names the endpoint.
	var failures []error
	current := publication.name
	canRemove := current != ""
	if current == "" {
		current = server.Spec.DatabaseServerConfig
		check := heldCheck{report: true, renew: publication.held, publicationFailure: publication.caFailure}
		if err := r.checkHeldCA(ctx, server, current, check); err != nil {
			failures = append(failures, err)
		}
	}
	answering := ""
	if running := server.Recovery; running != nil {
		canRemove = canRemove && running.CompletedAt != nil
		answering = running.Contract
	}

	var contracts v1.DatabaseServerConfigList
	if err := r.List(
		ctx, &contracts,
		client.InNamespace(server.Namespace),
		client.MatchingFields{contractOwnerField: string(server.UID)},
	); err != nil {
		failures = append(failures, fmt.Errorf("listing the contracts of %q: %w", server.Name, err))
		return errors.Join(failures...)
	}

	// The replacement goes in first. The contract component blocks while the
	// superuser Secret is missing and it publishes nothing then, so a sweep
	// on that look leaves the server with no contract at all.
	hasCurrent := slices.ContainsFunc(contracts.Items, func(published v1.DatabaseServerConfig) bool {
		return published.Name == current && metav1.IsControlledBy(&published, server)
	})
	canRemove = canRemove && hasCurrent
	for i := range contracts.Items {
		superseded := &contracts.Items[i]
		if !metav1.IsControlledBy(superseded, server) || superseded.Name == current {
			continue
		}
		if canRemove && superseded.Name != answering && ownedByServer(server, superseded) {
			if err := r.deleteOwned(ctx, superseded); err != nil {
				failures = append(failures, fmt.Errorf("deleting the superseded contract %q: %w", superseded.Name, err))
			}
		}

		// A held rename leaves the last published contract serving the active endpoint.
		report := !publication.renewRetained && !hasCurrent &&
			superseded.Spec.Host == components.ReadWriteHost(server) &&
			(publication.held || meta.IsStatusConditionTrue(server.Status.Conditions, v1.ConditionContractReady))
		// A refused delete or a finalizer can leave the old contract readable.
		check := heldCheck{
			report: report, renew: publication.held || publication.renewRetained,
			publicationFailure: publication.caFailure,
		}
		if err := r.checkHeldCA(ctx, server, superseded.Name, check); err != nil {
			failures = append(failures, err)
		}
		// A restore checks for operator recovery before reading the answer on its original contract.
		if publication.archiveDisabled && superseded.Name != answering &&
			superseded.Spec.PITR != nil && superseded.Spec.PITR.Enabled {
			if err := r.disableRetainedRecovery(ctx, server, superseded.Name); err != nil {
				failures = append(failures, err)
			}
		}
	}

	return errors.Join(failures...)
}

// A blocked rename can leave the old endpoint in use after archiving stops.
// Read its version after the CA update and leave the last recovery outcome untouched.
func (r *Reconciler) disableRetainedRecovery(ctx context.Context, server *components.Server, name string) error {
	held, _, err := r.publishedContract(ctx, server, components.Resolved{DatabaseServerConfig: name})
	if err != nil || held == nil || !held.DeletionTimestamp.IsZero() || !matchesEndpoint(server, held.Spec) {
		return err
	}
	if held.Spec.PITR == nil || !held.Spec.PITR.Enabled {
		return nil
	}
	return r.applyContractFields(ctx, held, "camunda-operator/cloudnativepgserver-retained", map[string]any{
		"pitr": map[string]any{"enabled": false, "recovery": string(v1.RecoveryModeExternal)},
	})
}

// stageTakenNames reports every derived name of the server that somebody else
// holds, on the condition of the component that writes that object.
func stageTakenNames(server *components.Server, resolved resolvedSpec) {
	taken := []struct {
		conditionType string
		reason        string
		message       string
	}{
		{v1.ConditionContractReady, v1.ReasonContractTaken, resolved.contractTaken},
		{v1.ConditionClusterReady, v1.ReasonClusterTaken, resolved.clusterTaken},
		{v1.ConditionArchiveReady, v1.ReasonArchiveTaken, resolved.archiveTaken},
	}

	for _, held := range taken {
		if held.message != "" {
			stageFailure(server, held.conditionType, held.reason, held.message)
		}
	}
}

// takenFailure returns the Ready failure of a derived name of the server that
// somebody else holds, or nil when every name is the server's. A taken
// cluster wins over a taken contract, and both win over a taken archive.
func takenFailure(resolved resolvedSpec) *conditions.PreCheckFailure {
	switch {
	case resolved.clusterTaken != "":
		return &conditions.PreCheckFailure{Reason: v1.ReasonClusterTaken, Message: resolved.clusterTaken}
	case resolved.contractTaken != "":
		return &conditions.PreCheckFailure{Reason: v1.ReasonContractTaken, Message: resolved.contractTaken}
	case resolved.archiveTaken != "":
		return &conditions.PreCheckFailure{Reason: v1.ReasonArchiveTaken, Message: resolved.archiveTaken}
	default:
		return nil
	}
}

// stageReadyFailure stages failure on Ready, over whatever the components
// report, and does nothing when failure is nil.
func stageReadyFailure(server *components.Server, failure *conditions.PreCheckFailure) {
	if failure != nil {
		conditions.Stage(server, conditions.Failed(server, failure))
	}
}

// stageFailure puts a reason and a remedy on the condition of one component,
// over whatever ocf reported there. ocf answers a blocked apply with Blocked
// and the object it stopped at, which carries no remedy and reads the same as
// every other wait. The callers here name what happened and what to do about
// it, which is what the user acts on.
func stageFailure(server *components.Server, conditionType, reason, message string) {
	meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
		Type:               conditionType,
		Status:             metav1.ConditionFalse,
		Reason:             reason,
		Message:            conditions.BoundMessage(message),
		ObservedGeneration: server.Generation,
	})
}
