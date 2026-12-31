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

	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/util/csaupgrade"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/sourcehawk/operator-component-framework/pkg/component"

	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
)

// Reconcile creates, changes, and deletes the budgets of rec.Owner. A budget
// that fails does not stop the others, and Reconcile returns the errors of all
// of them. It stages v1.ConditionDisruptionBudgetsReady on rec.Owner, with the
// first failure when there is one.
//
// It never writes to a budget that rec.Owner does not control. When such a
// budget has the name of one that rec.Owner needs, that one fails.
//
// rec.Client must read without the cache.
func Reconcile(ctx context.Context, rec component.ReconcileContext, budgets disruptionbudget.Budgets) error {
	owner := rec.Owner
	rec.Client = &ownedClient{Client: rec.Client, owner: owner}

	var (
		errs   []error
		staged *component.Condition
	)
	for _, comp := range budgets.Components {
		// The components report under one condition type, so on one owner each
		// of them would overwrite the condition of the one before.
		reported := owner.DeepCopyObject().(component.OperatorCRD)
		rec.Owner = reported
		if err := comp.Reconcile(ctx, rec); err != nil {
			errs = append(errs, err)
		}

		condition := comp.GetCondition(reported)
		if staged == nil || staged.Status == metav1.ConditionTrue && condition.Status != metav1.ConditionTrue {
			staged = &condition
		}
	}
	if staged != nil {
		meta.SetStatusCondition(owner.GetStatusConditions(), metav1.Condition(*staged))
	}

	return errors.Join(errs...)
}

// ownedClient returns a conflict instead of a change or a delete of a
// PodDisruptionBudget that owner does not control. ocf needs this guard: its
// apply forces every field, and its delete accepts any owner reference.
type ownedClient struct {
	client.Client
	owner client.Object
}

func (c *ownedClient) Patch(
	ctx context.Context,
	obj client.Object,
	patch client.Patch,
	opts ...client.PatchOption,
) error {
	budget, ok := obj.(*policyv1.PodDisruptionBudget)
	if !ok || patch != client.Apply { //nolint:staticcheck // ocf applies through the deprecated client.Apply patch
		return c.Client.Patch(ctx, obj, patch, opts...)
	}
	manager := (&client.PatchOptions{}).ApplyOptions(opts).FieldManager

	var live policyv1.PodDisruptionBudget
	err := c.Get(ctx, client.ObjectKeyFromObject(budget), &live)
	if apierrors.IsNotFound(err) {
		// An apply would change a budget that a user creates after the read. A
		// create fails instead.
		return c.Create(ctx, budget, client.FieldOwner(manager))
	}
	if err != nil {
		return fmt.Errorf("reading PodDisruptionBudget %q: %w", budget.Name, err)
	}
	if err := c.requireOwned(&live); err != nil {
		return err
	}
	if err := c.ownCreatedFields(ctx, &live, manager); err != nil {
		return err
	}
	// The API server refuses the patch when another budget took the name since
	// the read.
	budget.UID = live.UID

	return c.Client.Patch(ctx, budget, patch, opts...)
}

// ownCreatedFields makes the fields that manager created live with count as
// applied. An apply drops a field that manager no longer sets only when
// manager applied it before.
func (c *ownedClient) ownCreatedFields(
	ctx context.Context,
	live *policyv1.PodDisruptionBudget,
	manager string,
) error {
	upgrade, err := csaupgrade.UpgradeManagedFieldsPatch(live, sets.New(manager), manager)
	if err != nil {
		return fmt.Errorf("reading the managed fields of PodDisruptionBudget %q: %w", live.Name, err)
	}
	if upgrade == nil {
		return nil
	}

	// Kubernetes writes the status of a new budget at any time, and the patch
	// then conflicts. The next reconcile tries again.
	err = c.Client.Patch(ctx, live, client.RawPatch(types.JSONPatchType, upgrade))
	if err != nil && !apierrors.IsConflict(err) {
		return fmt.Errorf("taking over the managed fields of PodDisruptionBudget %q: %w", live.Name, err)
	}

	return nil
}

// Delete expects obj as the API server returned it.
func (c *ownedClient) Delete(ctx context.Context, obj client.Object, opts ...client.DeleteOption) error {
	if err := c.requireOwned(obj); err != nil {
		return err
	}

	return c.Client.Delete(ctx, obj, opts...)
}

func (c *ownedClient) requireOwned(live client.Object) error {
	if metav1.IsControlledBy(live, c.owner) {
		return nil
	}

	return apierrors.NewConflict(
		policyv1.Resource("poddisruptionbudgets"),
		live.GetName(),
		errors.New("the operator did not create this PodDisruptionBudget"),
	)
}
