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

// Package disruptionbudgets holds what the controllers share to follow the
// PodDisruptionBudgets of other owners: the list, the watch, and the event
// that names a budget that takes the place of one of the operator.
package disruptionbudgets

import (
	"context"
	"fmt"
	"slices"
	"sync"

	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

const (
	// EventReasonSkipped is the Normal event for a workload that gets no
	// PodDisruptionBudget from the operator, because another one takes its
	// place.
	EventReasonSkipped = "PodDisruptionBudgetSkipped"

	eventActionReconcile = "Reconcile"
)

// Others returns the PodDisruptionBudgets in the namespace of owner that owner
// does not control.
//
// reader must read without the cache. An apply takes over a budget that has the
// name of a workload, so a budget that a user just created must be in the list.
func Others(
	ctx context.Context,
	reader client.Reader,
	owner client.Object,
) ([]policyv1.PodDisruptionBudget, error) {
	var budgets policyv1.PodDisruptionBudgetList
	if err := reader.List(ctx, &budgets, client.InNamespace(owner.GetNamespace())); err != nil {
		return nil, fmt.Errorf("listing the PodDisruptionBudgets of namespace %q: %w", owner.GetNamespace(), err)
	}

	return slices.DeleteFunc(budgets.Items, func(budget policyv1.PodDisruptionBudget) bool {
		return metav1.IsControlledBy(&budget, owner)
	}), nil
}

// WatchOptions are the options of a watch on PodDisruptionBudgets.
func WatchOptions() []builder.WatchesOption {
	return []builder.WatchesOption{builder.OnlyMetadata, builder.WithPredicates(changed())}
}

// changed passes the changes of the spec of every budget, and the status writes
// of the budgets of the operator. A status write between the read and the delete
// of such a budget makes ocf skip the delete without an error, and only the
// event of that write starts another try.
func changed() predicate.Predicate {
	managed := labels.ManagedSelector()

	return predicate.Or(
		predicate.GenerationChangedPredicate{},
		predicate.NewPredicateFuncs(func(budget client.Object) bool {
			return managed.Matches(k8slabels.Set(budget.GetLabels()))
		}),
	)
}

// Reporter records an event when another budget takes the place of one of the
// operator. One controller uses one Reporter for every owner that it
// reconciles. The zero value is ready to use. It starts empty, so a restart of
// the operator records each event once more.
type Reporter struct {
	mu       sync.Mutex
	reported map[client.ObjectKey]report
}

// report is what the Reporter last recorded for one owner. The UID tells an
// owner from a deleted one of the same name.
type report struct {
	uid    types.UID
	yields []disruptionbudget.Yield
}

// Report records one event on owner for each entry of yields that the last
// call for owner did not have.
func (r *Reporter) Report(recorder events.EventRecorder, owner client.Object, yields []disruptionbudget.Yield) {
	for _, yield := range r.added(owner, yields) {
		because := "has the name of the workload"
		if yield.SelectsPods {
			because = "selects its pods"
		}
		recorder.Eventf(
			owner,
			&policyv1.PodDisruptionBudget{
				TypeMeta: metav1.TypeMeta{
					APIVersion: policyv1.SchemeGroupVersion.String(),
					Kind:       "PodDisruptionBudget",
				},
				ObjectMeta: metav1.ObjectMeta{Namespace: owner.GetNamespace(), Name: yield.Budget},
			},
			corev1.EventTypeNormal,
			EventReasonSkipped,
			eventActionReconcile,
			"The operator creates no PodDisruptionBudget for %q, because the existing PodDisruptionBudget %q %s",
			yield.Workload,
			yield.Budget,
			because,
		)
	}
}

// added stores yields as the report of owner, and returns the ones that the
// stored report did not have.
func (r *Reporter) added(owner client.Object, yields []disruptionbudget.Yield) []disruptionbudget.Yield {
	key := client.ObjectKeyFromObject(owner)

	r.mu.Lock()
	defer r.mu.Unlock()

	last := r.reported[key]
	if last.uid != owner.GetUID() {
		last = report{}
	}
	if r.reported == nil {
		r.reported = map[client.ObjectKey]report{}
	}
	r.reported[key] = report{uid: owner.GetUID(), yields: yields}

	return slices.DeleteFunc(slices.Clone(yields), func(yield disruptionbudget.Yield) bool {
		return slices.Contains(last.yields, yield)
	})
}

// Forget drops what the Reporter holds for a deleted owner.
func (r *Reporter) Forget(owner client.ObjectKey) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.reported, owner)
}
