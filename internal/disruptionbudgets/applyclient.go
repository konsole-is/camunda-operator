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

package disruptionbudgets

import (
	"context"
	"errors"
	"fmt"
	"slices"

	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// NewApplyClient wraps c so that a Server-Side Apply of a PodDisruptionBudget
// changes no field that someone set on a budget of their own. It fails instead.
// Every other call passes through unchanged.
//
// c must read without the cache. A controller that applies budgets must place
// this wrapper in the Client of its ocf ReconcileContext.
func NewApplyClient(c client.Client) client.Client {
	return &applyClient{Client: c}
}

// OnlyBudgetsFailed reports whether each failure in err is the apply or the
// delete of a PodDisruptionBudget through the client of NewApplyClient. A
// component registers its budgets last, so the rest of it is up to date then.
func OnlyBudgetsFailed(err error) bool {
	switch wrapped := err.(type) { //nolint:errorlint // the function walks the tree of err itself
	case *writeError:
		return true
	case interface{ Unwrap() []error }:
		return !slices.ContainsFunc(wrapped.Unwrap(), func(err error) bool { return !OnlyBudgetsFailed(err) })
	case interface{ Unwrap() error }:
		return OnlyBudgetsFailed(wrapped.Unwrap())
	default:
		return false
	}
}

type applyClient struct {
	client.Client
}

type writeError struct {
	err error
}

func (e *writeError) Error() string { return e.err.Error() }

func (e *writeError) Unwrap() error { return e.err }

func (c *applyClient) Patch(
	ctx context.Context,
	obj client.Object,
	patch client.Patch,
	opts ...client.PatchOption,
) error {
	budget, ok := obj.(*policyv1.PodDisruptionBudget)
	if !ok || patch != client.Apply { //nolint:staticcheck // ocf applies through the deprecated client.Apply patch
		return c.Client.Patch(ctx, obj, patch, opts...)
	}

	if err := c.apply(ctx, budget, patch, opts); err != nil {
		return &writeError{err: err}
	}

	return nil
}

func (c *applyClient) Delete(ctx context.Context, obj client.Object, opts ...client.DeleteOption) error {
	err := c.Client.Delete(ctx, obj, opts...)
	if _, ok := obj.(*policyv1.PodDisruptionBudget); ok && err != nil {
		return &writeError{err: err}
	}

	return err
}

func (c *applyClient) apply(
	ctx context.Context,
	budget *policyv1.PodDisruptionBudget,
	patch client.Patch,
	opts []client.PatchOption,
) error {
	var live policyv1.PodDisruptionBudget
	err := c.Get(ctx, client.ObjectKeyFromObject(budget), &live)
	if apierrors.IsNotFound(err) {
		live, err = c.create(ctx, budget, opts)
	}
	if err != nil {
		return fmt.Errorf("claiming PodDisruptionBudget %q: %w", budget.Name, err)
	}

	owner, controller := metav1.GetControllerOf(budget), metav1.GetControllerOf(&live)
	if owner == nil || controller == nil || owner.UID != controller.UID {
		return apierrors.NewConflict(
			policyv1.Resource("poddisruptionbudgets"),
			budget.Name,
			errors.New("the operator did not create this PodDisruptionBudget"),
		)
	}
	// The API server refuses the patch when another budget took the name since
	// the read.
	budget.UID = live.UID

	return c.Client.Patch(ctx, budget, patch, opts...)
}

// create creates a budget with the name and the owner of budget and nothing
// else. It fails when the name is taken.
func (c *applyClient) create(
	ctx context.Context,
	budget *policyv1.PodDisruptionBudget,
	opts []client.PatchOption,
) (policyv1.PodDisruptionBudget, error) {
	// An apply never drops a field that a create set, so the create leaves the
	// labels and the spec to the apply.
	created := policyv1.PodDisruptionBudget{
		ObjectMeta: metav1.ObjectMeta{
			Namespace:       budget.Namespace,
			Name:            budget.Name,
			OwnerReferences: budget.OwnerReferences,
		},
	}
	manager := (&client.PatchOptions{}).ApplyOptions(opts).FieldManager

	err := c.Create(ctx, &created, client.FieldOwner(manager))

	return created, err
}
