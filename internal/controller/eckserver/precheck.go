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
	"errors"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

// preCheck resolves the settings of the class and the release, and reduces
// them with the spec to the values of the server. A failed check returns a
// *conditions.PreCheckFailure that carries its Ready reason, in this order:
// ECKNotInstalled for an operator that started without the ECK CRDs,
// EngineNotServed for an engine that the class does not serve,
// ClassNotAccepted for a class whose settings do not resolve,
// InvalidReference for a dangling releaseRef, and the reasons of
// eck.Resolve. Any other error is a transient API failure.
func (r *Reconciler) preCheck(
	ctx context.Context,
	server *v1.SearchServer,
	class serverclass.Class,
) (resolvedSpec, error) {
	var resolved resolvedSpec

	if !r.eckInstalled {
		return resolved, &conditions.PreCheckFailure{
			Reason:  v1.ReasonECKNotInstalled,
			Message: "ECK Elasticsearch CRD not found when the operator started. Install ECK, then restart the operator",
		}
	}

	// Before the settings: a class that cannot serve the engine is the answer
	// whatever its settings hold.
	if failure := eck.CheckEngine(server.Spec); failure != nil {
		return resolved, failure
	}

	// Not AcceptClass: a server never reads the size offers of its class, so
	// an offer that the class refuses must not stop the server.
	settings, err := eck.ResolveSettings(ctx, r.APIReader, class)
	var refused *conditions.PreCheckFailure
	if errors.As(err, &refused) {
		return resolved, &conditions.PreCheckFailure{
			Reason:  v1.ReasonClassNotAccepted,
			Message: fmt.Sprintf("SearchServerClass %q is not accepted: %s", server.Spec.Class, refused.Message),
		}
	}
	if err != nil {
		return resolved, err
	}

	var release *v1.CamundaRelease
	if server.Spec.ReleaseRef != "" {
		release = &v1.CamundaRelease{}
		if err := r.APIReader.Get(ctx, types.NamespacedName{Name: server.Spec.ReleaseRef}, release); err != nil {
			if apierrors.IsNotFound(err) {
				return resolved, &conditions.PreCheckFailure{
					Reason:  v1.ReasonInvalidReference,
					Message: fmt.Sprintf("CamundaRelease %q not found", server.Spec.ReleaseRef),
				}
			}

			return resolved, fmt.Errorf("resolving release %q: %w", server.Spec.ReleaseRef, err)
		}
	}

	resolved.values, err = eck.Resolve(server, settings, release)

	return resolved, err
}
