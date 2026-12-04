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
func (s *classSuite) waitReady(ctx context.Context) (*v1.DatabaseServer, error) {
	if s.neverReady != nil {
		return nil, s.neverReady
	}

	o, err := s.objects(ctx)
	if err != nil {
		return nil, err
	}

	if err := o.need(o.server); err != nil {
		return nil, err
	}

	var server *v1.DatabaseServer
	what := fmt.Sprintf("Ready=True for its generation on %s", describe(o.server))
	err = waitFor(ctx, s.cfg.Timeouts.Ready, what, func(ctx context.Context) error {
		var err error
		if server, err = s.server(ctx, o.server.Name); err != nil {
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
func readyForGeneration(server *v1.DatabaseServer) error {
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	switch {
	case ready == nil:
		return errors.New("the server has no Ready condition")
	case ready.Status != metav1.ConditionTrue:
		return fmt.Errorf("the server has Ready=%s with the reason %s: %s", ready.Status, ready.Reason, ready.Message)
	case ready.ObservedGeneration != server.Generation:
		return fmt.Errorf(
			"the Ready condition has observedGeneration %d, and the server has generation %d",
			ready.ObservedGeneration,
			server.Generation,
		)
	}

	return nil
}

// server gets the DatabaseServer called name in the namespace of the run.
func (s *classSuite) server(ctx context.Context, name string) (*v1.DatabaseServer, error) {
	var server v1.DatabaseServer
	if err := s.client.Get(ctx, client.ObjectKey{Namespace: s.cfg.Namespace, Name: name}, &server); err != nil {
		return nil, fmt.Errorf("getting the DatabaseServer %s/%s: %w", s.cfg.Namespace, name, err)
	}

	return &server, nil
}

// class gets the DatabaseServerClass called name.
func (s *classSuite) class(ctx context.Context, name string) (*v1.DatabaseServerClass, error) {
	var class v1.DatabaseServerClass
	if err := s.client.Get(ctx, client.ObjectKey{Name: name}, &class); err != nil {
		return nil, fmt.Errorf("getting the DatabaseServerClass %s: %w", name, err)
	}

	return &class, nil
}

// contract gets the DatabaseServerConfig called name in the namespace of the
// run.
func (s *classSuite) contract(ctx context.Context, name string) (*v1.DatabaseServerConfig, error) {
	var contract v1.DatabaseServerConfig
	if err := s.client.Get(ctx, client.ObjectKey{Namespace: s.cfg.Namespace, Name: name}, &contract); err != nil {
		return nil, fmt.Errorf("getting the DatabaseServerConfig %s/%s: %w", s.cfg.Namespace, name, err)
	}

	return &contract, nil
}

// ownedByServer says whether server is the controller owner of obj.
func ownedByServer(obj client.Object, server *v1.DatabaseServer) error {
	owner := metav1.GetControllerOf(obj)
	switch {
	case owner == nil:
		return fmt.Errorf("%s has no controller owner reference", describe(obj))
	case owner.UID != server.UID:
		return fmt.Errorf(
			"the controller owner of %s is the %s %s with the UID %s, not %s with the UID %s",
			describe(obj),
			owner.Kind,
			owner.Name,
			owner.UID,
			describe(server),
			server.UID,
		)
	}

	return nil
}

// deleteExact deletes obj when it still has its UID.
func (s *classSuite) deleteExact(ctx context.Context, obj client.Object) error {
	uid := obj.GetUID()
	if err := s.client.Delete(ctx, obj, client.Preconditions{UID: &uid}); err != nil {
		return fmt.Errorf("deleting %s: %w", describe(obj), err)
	}

	return nil
}

// gone says whether obj is deleted, or replaced by an object of the same name
// with another UID.
func (s *classSuite) gone(ctx context.Context, obj client.Object) (bool, error) {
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

// describe names obj with its kind, and with its namespace when it has one,
// for example "the DatabaseServer orders/conformance-x7k2p".
func describe(obj client.Object) string {
	kind := "object"
	switch obj.(type) {
	case *v1.DatabaseServerClass:
		kind = "DatabaseServerClass"
	case *v1.DatabaseServer:
		kind = "DatabaseServer"
	case *v1.DatabaseServerConfig:
		kind = "DatabaseServerConfig"
	case *corev1.Secret:
		kind = "Secret"
	}

	if obj.GetNamespace() == "" {
		return "the " + kind + " " + obj.GetName()
	}

	return "the " + kind + " " + obj.GetNamespace() + "/" + obj.GetName()
}
