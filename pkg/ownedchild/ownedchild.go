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

// Package ownedchild handles the child that a parent resource creates under
// its own name and in its own namespace, as its controller. A child of that
// name that the parent does not control belongs to someone else. These
// functions never delete it, and they report it as absent.
//
// Every read goes through a reader that reads the API server directly.
package ownedchild

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/konsole-is/camunda-operator/pkg/podstate"
)

// Child is the kind of a child resource.
type Child interface {
	client.Object
	// GetKind returns the kind of the resource.
	GetKind() string
	// Terminal reports whether the resource reached a phase it never leaves.
	Terminal() bool
}

// Of is the pointer type of a child kind T.
type Of[T any] interface {
	*T
	Child
}

// Read returns the resource of kind T under the name of parent, or nil when
// none exists. controlled reports whether parent is its controller.
func Read[T any, P Of[T]](
	ctx context.Context,
	reader client.Reader,
	parent client.Object,
) (child P, controlled bool, err error) {
	child = P(new(T))
	if err := reader.Get(ctx, client.ObjectKeyFromObject(parent), child); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, false, nil
		}

		return nil, false, fmt.Errorf("reading the %s: %w", child.GetKind(), err)
	}

	return child, metav1.IsControlledBy(child, parent), nil
}

// Live returns the child of kind T that parent controls, or nil.
func Live[T any, P Of[T]](ctx context.Context, reader client.Reader, parent client.Object) (P, error) {
	child, controlled, err := Read[T, P](ctx, reader, parent)
	if err != nil || !controlled {
		return nil, err
	}

	return child, nil
}

// DeleteExact deletes child with a UID precondition, so a resource of the
// same name that lands in between answers Conflict and stays.
func DeleteExact(ctx context.Context, c client.Writer, child Child) error {
	uid := child.GetUID()
	if err := c.Delete(
		ctx, child, client.Preconditions{UID: &uid},
	); err != nil && !apierrors.IsNotFound(err) && !apierrors.IsConflict(err) {
		return fmt.Errorf("deleting the %s: %w", child.GetKind(), err)
	}

	return nil
}

// Delete deletes the child of kind T that parent controls. It reports
// whether the child is gone, and whether it was in deletion already before
// this call.
func Delete[T any, P Of[T]](
	ctx context.Context,
	c client.Writer,
	reader client.Reader,
	parent client.Object,
) (gone, waiting bool, err error) {
	child, err := Live[T, P](ctx, reader, parent)
	switch {
	case err != nil:
		return false, false, err
	case child == nil:
		return true, false, nil
	case !child.GetDeletionTimestamp().IsZero():
		return false, true, nil
	}

	return false, false, DeleteExact(ctx, c, child)
}

// Settled reports whether the child of kind T that parent controls can start
// no pod and runs none. A child that has not ended is deleted, and it counts
// until it is gone. A child that ended counts while an unfinished Job or a
// running pod carries its UID under uidLabel. No child counts as settled.
func Settled[T any, P Of[T]](
	ctx context.Context,
	c client.Writer,
	reader client.Reader,
	parent client.Object,
	uidLabel string,
) (bool, error) {
	child, err := Live[T, P](ctx, reader, parent)
	switch {
	case err != nil:
		return false, err
	case child == nil:
		return true, nil
	case !child.Terminal():
		if child.GetDeletionTimestamp().IsZero() {
			return false, DeleteExact(ctx, c, child)
		}

		return false, nil
	}

	// A child can report its end before it stops its Job.
	stopped, err := podstate.Stopped(
		ctx, reader, child.GetNamespace(), client.MatchingLabels{uidLabel: string(child.GetUID())},
	)
	if err != nil {
		return false, fmt.Errorf(
			"checking the pods of %s %s: %w",
			child.GetKind(),
			client.ObjectKeyFromObject(child),
			err,
		)
	}

	return stopped, nil
}
