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

package conformance

import (
	"context"
	"errors"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// waitReady waits within the Ready timeout for Ready=True for its generation
// on the server of the template, and returns the server as it read it last.
// When the first wait of the run fails, every later call fails at once with
// that failure.
func (s *serverClassSuite[Cfg, S, C, K]) waitReady(ctx context.Context) (S, error) {
	var server S
	if s.neverReady != nil {
		return server, s.neverReady
	}

	o, err := s.objects(ctx)
	if err != nil {
		return server, err
	}

	if err := o.need(o.server); err != nil {
		return server, err
	}

	what := fmt.Sprintf("Ready=True for its generation on %s", describe(o.server))
	err = waitFor(ctx, s.settings.Timeouts.Ready, what, func(ctx context.Context) error {
		var err error
		if server, err = s.server(ctx, o.server.GetName()); err != nil {
			return err
		}

		return readyForGeneration(server)
	})

	switch {
	case err == nil:
		s.everReady = true
	case !s.everReady && ctx.Err() == nil:
		s.neverReady = fmt.Errorf("the server of the run never got Ready: %w", err)
	}

	return server, err
}

// readyForGeneration says whether server has Ready=True for its generation.
func readyForGeneration[S statusObject](server S) error {
	ready := meta.FindStatusCondition(*server.GetStatusConditions(), v1.ConditionReady)
	switch {
	case ready == nil:
		return errors.New("the server has no Ready condition")
	case ready.Status != metav1.ConditionTrue:
		return fmt.Errorf("the server has Ready=%s with the reason %s: %s", ready.Status, ready.Reason, ready.Message)
	case ready.ObservedGeneration != server.GetGeneration():
		return fmt.Errorf(
			"the Ready condition has observedGeneration %d, and the server has generation %d",
			ready.ObservedGeneration,
			server.GetGeneration(),
		)
	}

	return nil
}

// contractReadyForGeneration says whether contract has Ready=True for its
// generation.
func contractReadyForGeneration[K statusObject](contract K) error {
	ready := meta.FindStatusCondition(*contract.GetStatusConditions(), v1.ConditionReady)
	switch {
	case ready == nil:
		return errors.New("the contract has no Ready condition")
	case ready.Status != metav1.ConditionTrue:
		return fmt.Errorf("the contract has Ready=%s with the reason %s: %s", ready.Status, ready.Reason, ready.Message)
	case ready.ObservedGeneration != contract.GetGeneration():
		return fmt.Errorf(
			"the Ready condition of the contract has observedGeneration %d, and the contract has generation %d",
			ready.ObservedGeneration,
			contract.GetGeneration(),
		)
	}

	return nil
}

// credentialsProblems lists what secret lacks as the Secret of ref, the
// credentials field called field of a contract. A nil secret is a Secret
// that does not exist.
func credentialsProblems(ref v1.LocalCredentialsSecretRef, field string, secret *corev1.Secret) []string {
	if secret == nil {
		return []string{fmt.Sprintf("the Secret %s of %s does not exist", ref.Name, field)}
	}

	var problems []string
	for _, key := range []string{keyOr(ref.UsernameKey, "username"), keyOr(ref.PasswordKey, "password")} {
		if len(secret.Data[key]) == 0 {
			problems = append(problems, fmt.Sprintf("the Secret %s has no value under the key %s", ref.Name, key))
		}
	}

	return problems
}

// keyOr returns key, or def when key is empty, as the API server defaults a
// key of a credentials Secret reference.
func keyOr(key, def string) string {
	if key == "" {
		return def
	}

	return key
}

// server gets the server called name in the namespace of the run.
func (s *serverClassSuite[Cfg, S, C, K]) server(ctx context.Context, name string) (S, error) {
	server := s.kind.newServer()
	if err := s.client.Get(ctx, client.ObjectKey{Namespace: s.settings.Namespace, Name: name}, server); err != nil {
		var none S
		return none, fmt.Errorf("getting the %s %s/%s: %w", server.GetKind(), s.settings.Namespace, name, err)
	}

	return server, nil
}

// class gets the class called name.
func (s *serverClassSuite[Cfg, S, C, K]) class(ctx context.Context, name string) (C, error) {
	class := s.kind.newClass()
	if err := s.client.Get(ctx, client.ObjectKey{Name: name}, class); err != nil {
		var none C
		return none, fmt.Errorf("getting the %s %s: %w", class.GetKind(), name, err)
	}

	return class, nil
}

// contract gets the contract called name in the namespace of the run.
func (s *serverClassSuite[Cfg, S, C, K]) contract(ctx context.Context, name string) (K, error) {
	contract := s.kind.newContract()
	if err := s.client.Get(ctx, client.ObjectKey{Namespace: s.settings.Namespace, Name: name}, contract); err != nil {
		var none K
		return none, fmt.Errorf("getting the %s %s/%s: %w", contract.GetKind(), s.settings.Namespace, name, err)
	}

	return contract, nil
}

// ownedByServer says whether server is the controller owner of obj.
func ownedByServer(obj, server client.Object) error {
	owner := metav1.GetControllerOf(obj)
	switch {
	case owner == nil:
		return fmt.Errorf("%s has no controller owner reference", describe(obj))
	case owner.UID != server.GetUID():
		return fmt.Errorf(
			"the controller owner of %s is the %s %s with the UID %s, not %s with the UID %s",
			describe(obj),
			owner.Kind,
			owner.Name,
			owner.UID,
			describe(server),
			server.GetUID(),
		)
	}

	return nil
}

// deleteExact deletes obj when it still has its UID.
func (s *serverClassSuite[Cfg, S, C, K]) deleteExact(ctx context.Context, obj client.Object) error {
	uid := obj.GetUID()
	if err := s.client.Delete(ctx, obj, client.Preconditions{UID: &uid}); err != nil {
		return fmt.Errorf("deleting %s: %w", describe(obj), err)
	}

	return nil
}

// gone says whether obj is deleted, or replaced by an object of the same name
// with another UID.
func (s *serverClassSuite[Cfg, S, C, K]) gone(ctx context.Context, obj client.Object) (bool, error) {
	current, ok := obj.DeepCopyObject().(client.Object)
	if !ok {
		return false, fmt.Errorf("%s is not a client.Object", describe(obj))
	}

	err := s.client.Get(ctx, client.ObjectKeyFromObject(obj), current)
	switch {
	case apierrors.IsNotFound(err):
		return true, nil
	case err != nil:
		return false, fmt.Errorf("getting %s: %w", describe(obj), err)
	}

	return current.GetUID() != obj.GetUID(), nil
}

// mergeFrom returns a merge patch from the state that obj has now, for a
// change that the caller makes to obj after the call.
func mergeFrom(obj client.Object) (client.Patch, error) {
	base, ok := obj.DeepCopyObject().(client.Object)
	if !ok {
		return nil, fmt.Errorf("%s is not a client.Object", describe(obj))
	}

	return client.MergeFrom(base), nil
}

// describe names obj with its kind, and with its namespace when it has one,
// for example "the DatabaseServer orders/conformance-x7k2p".
func describe(obj client.Object) string {
	kind := "object"
	switch obj := obj.(type) {
	case interface{ GetKind() string }:
		kind = obj.GetKind()
	case *corev1.Secret:
		kind = "Secret"
	}

	if obj.GetNamespace() == "" {
		return "the " + kind + " " + obj.GetName()
	}

	return "the " + kind + " " + obj.GetNamespace() + "/" + obj.GetName()
}
