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
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
	"github.com/konsole-is/camunda-operator/pkg/snapshotrepository"
)

// preCheck resolves the settings of the class and the release, and reduces
// them with the spec to the values of the server. A failed check returns a
// *conditions.PreCheckFailure that carries its Ready reason, in this order:
// ECKNotInstalled for an operator that started without the ECK CRDs,
// EngineNotServed for an engine that the class does not serve,
// ClassNotAccepted for a class whose settings do not resolve,
// InvalidReference for a dangling releaseRef, the reasons of eck.Resolve,
// the reasons of checkReferences for the objects that the settings name, and
// the reasons of resolveSnapshotStorage. A suspended server skips the objects
// that the settings name. It keeps the storage of a bucket that resolves, and
// gets no storage and no failure for a bucket that does not. Any other error
// is a transient API failure. resolvedSpec.contractTaken says why the
// SearchConfig that the server names is not its own, suspended or not.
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
	if err != nil {
		return resolved, err
	}

	// Before the checks that a suspended server skips or forgives: the
	// storage contract is applied during the suspension too.
	resolved.contractTaken, err = r.contractTaken(ctx, server, resolved.values)
	if err != nil {
		return resolved, err
	}

	// A suspended server is deleted and its pods do not run, so a Secret or a
	// bucket that goes away during the suspension must not flap Ready, which
	// reports Suspended. ResolveSettings returns settings only for a class
	// with a parametersRef.
	if !resolved.values.Suspend && settings != nil {
		refs := eck.RequiredReferences(settings)
		if err := r.checkReferences(ctx, server, class.ParametersRef.Name, refs); err != nil {
			return resolved, err
		}
	}

	// A suspended server still resolves its bucket: without it the keystore
	// Secret, the identity of the ServiceAccount, and the bucket parts of the
	// node template go with the suspension.
	resolved.storage, err = r.resolveSnapshotStorage(ctx, server.Namespace, resolved.values)
	var unresolved *conditions.PreCheckFailure
	if resolved.values.Suspend && errors.As(err, &unresolved) {
		return resolved, nil
	}

	return resolved, err
}

// resolveSnapshotStorage resolves the bucket that values.BackupStorageRef
// names in namespace, with the keys of its Secret when the bucket holds
// static credentials. It returns nil when the server names no bucket. A
// bucket that does not exist or that no repository can express is an
// InvalidReference *conditions.PreCheckFailure, and a Secret or key that is
// absent is a MissingSecret one. Any other error is a transient API failure.
func (r *Reconciler) resolveSnapshotStorage(
	ctx context.Context,
	namespace string,
	values eck.Resolved,
) (*eck.SnapshotStorage, error) {
	if values.BackupStorageRef == "" {
		return nil, nil
	}

	bucketKey := types.NamespacedName{Namespace: namespace, Name: values.BackupStorageRef}

	// The cached client: the kind is watched, so the cache is current, and
	// each bucket event brings the server back here.
	var config v1.ObjectStorageConfig
	if err := r.Get(ctx, bucketKey, &config); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidReference,
				Message: fmt.Sprintf("ObjectStorageConfig %s not found", bucketKey),
			}
		}

		return nil, fmt.Errorf("resolving snapshot storage %s: %w", bucketKey, err)
	}

	// A bucket whose settings Elasticsearch cannot express fails the
	// reference, so no repository is registered that does not match it.
	if _, err := snapshotrepository.Resolve(&config); err != nil {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonInvalidReference, Message: err.Error()}
	}

	storage := &eck.SnapshotStorage{Config: &config}

	credentialsSecret := config.CredentialsSecret()
	if credentialsSecret == nil {
		return storage, nil
	}

	// Read live: the Secret informer holds metadata only.
	key := types.NamespacedName{Namespace: credentialsSecret.Namespace, Name: credentialsSecret.Name}
	secret, msg, err := secretref.Get(ctx, r.APIReader, key, credentialsSecret.Keys...)
	if err != nil {
		return nil, fmt.Errorf("reading credentials of snapshot storage %q: %w", config.Name, err)
	}
	if msg != "" {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: msg}
	}

	credentials, err := objectstore.CredentialsFrom(&config, secret.Data)
	if err != nil {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: err.Error()}
	}
	storage.Credentials = credentials

	return storage, nil
}
