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

// stageContractTaken puts ContractTaken and message on StorageContractReady,
// over whatever ocf reported there, and does nothing when message is empty.
// ocf answers the guard with Blocked, which also means that the user Secret
// is not there yet, and a blocked user Secret hides the guard. The reason is
// the one that a DatabaseServer reports for the same case.
func stageContractTaken(server *v1.SearchServer, message string) {
	if message == "" {
		return
	}

	meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
		Type:               v1.ConditionStorageContractReady,
		Status:             metav1.ConditionFalse,
		Reason:             v1.ReasonContractTaken,
		Message:            conditions.BoundMessage(message),
		ObservedGeneration: server.Generation,
	})
}
