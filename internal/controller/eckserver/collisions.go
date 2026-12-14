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

package eckserver

import (
	"context"
	"fmt"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// contractTaken says why the SearchConfig that the resolved values name is not
// this server's to publish, and returns the empty string when it is: the
// object does not exist, or this server controls it.
//
// A contract that exists and carries no controller is taken. A person wrote it
// for a search engine the operator does not run. The guard of the
// storage-contract component reads this message, because
// component.BlockOnForeignController blocks on a controller of somebody else
// and that contract carries none.
func (r *Reconciler) contractTaken(
	ctx context.Context,
	server *v1.SearchServer,
	values eck.Resolved,
) (string, error) {
	key := types.NamespacedName{Namespace: server.Namespace, Name: values.SearchConfig}

	var contract v1.SearchConfig
	if err := r.APIReader.Get(ctx, key, &contract); err != nil {
		if apierrors.IsNotFound(err) {
			return "", nil
		}

		return "", fmt.Errorf("reading SearchConfig %s: %w", key, err)
	}

	holder := metav1.GetControllerOf(&contract)
	if holder != nil && holder.UID == server.UID {
		return "", nil
	}

	return eck.ContractTakenMessage(values.SearchConfig, holder), nil
}

// clusterTaken says why es, the ECK resource of the name the server derives,
// is not this server's to write, and returns the empty string when this server
// controls it. An ECK resource with no controller is taken: see
// eck.ClusterTakenMessage.
func clusterTaken(server *v1.SearchServer, es *esv1.Elasticsearch) string {
	holder := metav1.GetControllerOf(es)
	if holder != nil && holder.UID == server.UID {
		return ""
	}

	return eck.ClusterTakenMessage(es.Name, holder)
}

// stageTakenNames reports every derived name of the server that somebody else
// holds, on the condition of each component that the name stops, over
// whatever ocf reported there. ocf answers a guard with Blocked and a
// component that the name turns off with Disabled. For the contract, Blocked
// also means that the user Secret is not there yet, and a blocked user Secret
// hides the guard. A component that is off for its own reason keeps it. The
// reasons are the ones that a DatabaseServer reports for the same cases.
func stageTakenNames(server *v1.SearchServer, resolved resolvedSpec) {
	cluster := resolved.clusterTaken
	keystore, metrics, contract := "", "", cluster
	if resolved.storage.Keystore() {
		keystore = cluster
	}
	if eck.MonitoringEnabled(resolved.values) {
		metrics = cluster
	}
	if resolved.contractTaken != "" {
		contract = ""
	}

	taken := []struct {
		conditionType string
		reason        string
		message       string
	}{
		{v1.ConditionStorageContractReady, v1.ReasonContractTaken, resolved.contractTaken},
		{v1.ConditionStorageContractReady, v1.ReasonClusterTaken, contract},
		{v1.ConditionElasticsearchReady, v1.ReasonClusterTaken, cluster},
		{v1.ConditionCredentialsReady, v1.ReasonClusterTaken, cluster},
		{v1.ConditionKeystoreReady, v1.ReasonClusterTaken, keystore},
		{v1.ConditionMetricsReady, v1.ReasonClusterTaken, metrics},
	}

	for _, held := range taken {
		if held.message == "" {
			continue
		}

		meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
			Type:               held.conditionType,
			Status:             metav1.ConditionFalse,
			Reason:             held.reason,
			Message:            conditions.BoundMessage(held.message),
			ObservedGeneration: server.Generation,
		})
	}
}

// takenFailure returns the Ready failure of a derived name of the server that
// somebody else holds, or nil when every name is the server's. A taken ECK
// resource wins over a taken SearchConfig.
func takenFailure(resolved resolvedSpec) *conditions.PreCheckFailure {
	switch {
	case resolved.clusterTaken != "":
		return &conditions.PreCheckFailure{Reason: v1.ReasonClusterTaken, Message: resolved.clusterTaken}
	case resolved.contractTaken != "":
		return &conditions.PreCheckFailure{Reason: v1.ReasonContractTaken, Message: resolved.contractTaken}
	default:
		return nil
	}
}
