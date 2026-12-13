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
	"slices"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

// Finalize adds the finalizer k.Name to a live class, and removes it from a
// deleted class that no server names, read through c and then live. done
// reports that the pass ends with res and err. A write that loses a conflict
// ends it with a requeue after requeue. class carries the written object
// afterwards.
func (k Controller) Finalize(
	ctx context.Context,
	c client.Client,
	live client.Reader,
	class client.Object,
	requeue time.Duration,
) (res ctrl.Result, done bool, err error) {
	if class.GetDeletionTimestamp().IsZero() {
		if err := setFinalizer(ctx, c, class, k.Name, true); err != nil {
			res, err := settle(err, requeue)
			return res, true, err
		}

		return ctrl.Result{}, false, nil
	}

	inUse, err := k.Servers.inUse(ctx, c, live, class.GetName())
	if err != nil {
		return ctrl.Result{}, true, err
	}
	if inUse {
		return ctrl.Result{}, false, nil
	}

	res, err = settle(setFinalizer(ctx, c, class, k.Name, false), requeue)

	return res, true, err
}

func setFinalizer(ctx context.Context, c client.Client, class client.Object, finalizer string, keep bool) error {
	original := class.DeepCopyObject().(client.Object)

	var changed bool
	if keep {
		changed = controllerutil.AddFinalizer(class, finalizer)
	} else {
		changed = controllerutil.RemoveFinalizer(class, finalizer)
	}
	if !changed {
		return nil
	}

	// A merge patch replaces the whole list of finalizers, so without the
	// lock a stale read drops a finalizer that another party added since.
	patch := client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{})
	if err := c.Patch(ctx, class, patch); err != nil {
		return fmt.Errorf("writing the finalizer of class %q: %w", class.GetName(), err)
	}

	return nil
}

func settle(err error, requeue time.Duration) (ctrl.Result, error) {
	if apierrors.IsConflict(err) {
		return ctrl.Result{RequeueAfter: requeue}, nil
	}

	return ctrl.Result{}, err
}

// inUse reads the cache by the index first and then every server live,
// because the API server has no field selector for the class of a server.
func (s Servers) inUse(ctx context.Context, cached, live client.Reader, class string) (bool, error) {
	indexed := s.List()
	if err := cached.List(ctx, indexed, client.MatchingFields{s.Field: class}, client.Limit(1)); err != nil {
		return false, fmt.Errorf("listing the servers of class %q: %w", class, err)
	}
	if meta.LenList(indexed) > 0 {
		return true, nil
	}

	all := s.List()
	if err := live.List(ctx, all); err != nil {
		return false, fmt.Errorf("listing the servers of class %q live: %w", class, err)
	}

	items, err := meta.ExtractList(all)
	if err != nil {
		return false, fmt.Errorf("reading the servers of class %q: %w", class, err)
	}

	return slices.ContainsFunc(items, func(o runtime.Object) bool {
		server, ok := o.(client.Object)
		return ok && s.ClassOf(server) == class
	}), nil
}
