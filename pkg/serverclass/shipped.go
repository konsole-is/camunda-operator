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

package serverclass

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// maxRetryDelay bounds the wait between two tries of Start.
const maxRetryDelay = time.Minute

// Shipped creates the objects of a class controller that the operator
// ships, when they do not exist. It never updates one that exists. It is a
// manager Runnable.
type Shipped struct {
	client     client.Client
	name       string
	objects    func() []client.Object
	retryDelay time.Duration
}

// NewShipped returns a Shipped that creates objects in the order given.
// name is the name in its log lines. Each call of objects returns new
// objects, because a create writes to the object it gets.
func NewShipped(c client.Client, name string, objects func() []client.Object) *Shipped {
	return &Shipped{client: c, name: name, objects: objects, retryDelay: time.Second}
}

// Start calls Apply. When Apply fails, Start logs the error and tries again,
// after a delay of at most maxRetryDelay. It returns nil once Apply succeeds
// or when ctx ends, so a failed write never stops the manager.
func (s *Shipped) Start(ctx context.Context) error {
	log := logf.FromContext(ctx).WithName(s.name)
	kinds := s.kinds()
	delay := s.retryDelay

	for {
		err := s.Apply(ctx)
		if err == nil {
			log.Info("Created the shipped " + kinds + " where absent")
			return nil
		}
		log.Error(err, "Failed to create the shipped "+kinds, "retryAfter", delay)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		delay = min(2*delay, maxRetryDelay)
	}
}

// kinds names the kinds of the objects, the last one first: the objects come
// in the order they are created, and the class that names the others comes
// last.
func (s *Shipped) kinds() string {
	var kinds []string
	for _, obj := range slices.Backward(s.objects()) {
		kinds = append(kinds, kindOf(obj))
	}

	return strings.Join(kinds, " and ")
}

// NeedLeaderElection reports true, so that only the leader replica creates
// the objects.
func (s *Shipped) NeedLeaderElection() bool {
	return true
}

// Apply creates each object in order, only when no object of its name
// exists. It never changes an existing object, so an edit by a person stays.
// It stops at the first error.
func (s *Shipped) Apply(ctx context.Context) error {
	for _, obj := range s.objects() {
		if err := s.createIfAbsent(ctx, obj); err != nil {
			return fmt.Errorf("creating %s %q: %w", kindOf(obj), obj.GetName(), err)
		}
	}

	return nil
}

func (s *Shipped) createIfAbsent(ctx context.Context, obj client.Object) error {
	live := obj.DeepCopyObject().(client.Object)
	err := s.client.Get(ctx, client.ObjectKeyFromObject(obj), live)
	if !apierrors.IsNotFound(err) {
		return err
	}

	// Another replica, or a person, can create the object between the read
	// and the create.
	if err := s.client.Create(ctx, obj); err != nil && !apierrors.IsAlreadyExists(err) {
		return err
	}

	return nil
}

// kindOf names the kind of obj by its Go type, which is the name of the kind.
// A new object carries no kind of its own.
func kindOf(obj client.Object) string {
	return reflect.Indirect(reflect.ValueOf(obj)).Type().Name()
}
