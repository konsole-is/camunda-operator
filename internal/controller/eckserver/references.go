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

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
)

// checkReferences checks that each object of refs exists in the namespace of
// server with its keys, in the order of refs, and reports the first one that
// does not. A missing Secret or key is a MissingSecret
// *conditions.PreCheckFailure, and a missing ConfigMap or key is an
// InvalidReference one. Both messages name the settings called settingsName.
// Any other error is a transient API failure.
func (r *Reconciler) checkReferences(
	ctx context.Context,
	server *v1.SearchServer,
	settingsName string,
	refs []eck.Reference,
) error {
	for _, ref := range refs {
		key := types.NamespacedName{Namespace: server.Namespace, Name: ref.Name}

		// Read live: the Secret and ConfigMap informers hold metadata only.
		var msg, reason string
		var err error
		switch ref.Kind {
		case eck.ReferenceKindSecret:
			reason = v1.ReasonMissingSecret
			msg, err = secretref.CheckKeys(ctx, r.APIReader, key, ref.Keys...)
		case eck.ReferenceKindConfigMap:
			reason = v1.ReasonInvalidReference
			msg, err = r.checkConfigMap(ctx, key, ref.Keys)
		default:
			return fmt.Errorf("checking ECKSettings %q: unknown reference kind %q", settingsName, ref.Kind)
		}
		if err != nil {
			return fmt.Errorf("reading %s %s of ECKSettings %q: %w", ref.Kind, key, settingsName, err)
		}

		if msg != "" {
			return &conditions.PreCheckFailure{
				Reason:  reason,
				Message: fmt.Sprintf("ECKSettings %q: %s", settingsName, msg),
			}
		}
	}

	return nil
}

// checkConfigMap returns a failure message when the ConfigMap at key does not
// exist or lacks one of keys in its data, and "" when it holds every key. Only
// data counts: a pod reads an environment variable from data, never from
// binaryData.
func (r *Reconciler) checkConfigMap(ctx context.Context, key types.NamespacedName, keys []string) (string, error) {
	var configMap corev1.ConfigMap
	if err := r.APIReader.Get(ctx, key, &configMap); err != nil {
		if apierrors.IsNotFound(err) {
			return fmt.Sprintf("ConfigMap %s not found", key), nil
		}

		return "", err
	}

	for _, k := range keys {
		if _, ok := configMap.Data[k]; !ok {
			return fmt.Sprintf("ConfigMap %s has no key %q", key, k), nil
		}
	}

	return "", nil
}
