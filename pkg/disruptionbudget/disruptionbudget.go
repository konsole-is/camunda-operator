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

// Package disruptionbudget renders the PodDisruptionBudget of a workload that
// the operator runs, and decides when another budget takes its place.
package disruptionbudget

import (
	"fmt"
	"maps"
	"slices"

	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/pdb"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// ComponentName is the name of the ocf component of the budgets.
const ComponentName = "disruption-budgets"

const (
	// minReplicas is the smallest workload that gets a budget. The smallest
	// maxUnavailable is 1, and a workload of one pod then allows every
	// eviction.
	minReplicas = 2

	defaultMaxUnavailable = 1
)

// Workload is what a budget needs to know about its workload.
type Workload struct {
	// Namespace and Name are those of the workload. The budget takes both.
	Namespace, Name string
	// Labels are the labels of the budget object.
	Labels map[string]string
	// Selector are the labels that select the pods of the workload and of
	// nothing else.
	Selector map[string]string
	// PodLabels are all labels of the pods, the ones that the user adds
	// included.
	PodLabels map[string]string
	// Runs reports whether the spec runs the workload.
	Runs bool
	// Replicas is the replica count of the spec. A suspension does not lower
	// it, so the budget stays while the workload is suspended.
	Replicas int32
	// Spec is the podDisruptionBudget block of the workload.
	Spec *v1.PodDisruptionBudgetSpec
}

// Budgets are the budgets of every workload of one owner.
type Budgets struct {
	// Component applies the budgets under v1.ConditionDisruptionBudgetsReady.
	// It is not suspended with the workloads, so their budgets stay.
	Component *component.Component
	// Yields are the budgets that take the place of one in Component.
	Yields []Yield
}

// Yield names the budget that takes the place of the one that the operator
// creates for a workload.
type Yield struct {
	// Workload is the name of the workload.
	Workload string
	// Budget is the name of the other PodDisruptionBudget.
	Budget string
	// SelectsPods reports whether the other budget selects the pods of the
	// workload. When false, it only has the name of the workload.
	SelectsPods bool
}

// Build renders the budgets of workloads, which one owner has. others are the
// budgets of its namespace that this owner does not control.
func Build(workloads []Workload, others []policyv1.PodDisruptionBudget) (Budgets, error) {
	var budgets Budgets
	builder := component.NewComponentBuilder().
		WithName(ComponentName).
		WithConditionType(component.ConditionType(v1.ConditionDisruptionBudgetsReady))

	for _, w := range workloads {
		resource, err := pdb.NewBuilder(render(w)).Build()
		if err != nil {
			return Budgets{}, fmt.Errorf("building the PodDisruptionBudget of %q: %w", w.Name, err)
		}

		yield := yieldFor(w, others)
		if yield != nil {
			budgets.Yields = append(budgets.Yields, *yield)
		}
		// ocf deletes an object that names the owner in any owner reference.
		// Another budget can do so without the owner as its controller, so a
		// budget whose name is taken is not registered at all.
		builder = builder.IncludeWhen(
			!nameTaken(w, others),
			func() component.Resource { return resource },
			component.GatedBy(feature.NewBooleanGate(wanted(w) && yield == nil)),
			component.DeleteOnlyIfOwned(),
		)
	}

	comp, err := builder.Build()
	if err != nil {
		return Budgets{}, fmt.Errorf("building the %s component: %w", ComponentName, err)
	}
	budgets.Component = comp

	return budgets, nil
}

func render(w Workload) *policyv1.PodDisruptionBudget {
	maxUnavailable := int32(defaultMaxUnavailable)
	if w.Spec != nil && w.Spec.MaxUnavailable != nil {
		maxUnavailable = *w.Spec.MaxUnavailable
	}

	return &policyv1.PodDisruptionBudget{
		ObjectMeta: metav1.ObjectMeta{
			Name:      w.Name,
			Namespace: w.Namespace,
			Labels:    maps.Clone(w.Labels),
		},
		Spec: policyv1.PodDisruptionBudgetSpec{
			MaxUnavailable: new(intstr.FromInt32(maxUnavailable)),
			Selector:       &metav1.LabelSelector{MatchLabels: maps.Clone(w.Selector)},
			// The default policy keeps a pod that is not ready, so a workload
			// that cannot start blocks the drain of its nodes.
			UnhealthyPodEvictionPolicy: new(policyv1.AlwaysAllow),
		},
	}
}

// yieldFor returns the budget in others that takes the place of the budget of
// w, or nil. It is nil too for a workload that gets no budget.
//
// A budget that selects the pods comes first, because Kubernetes refuses to
// evict a pod that two budgets match. A budget with the name of the workload
// counts too, because the budget of the operator needs that name.
func yieldFor(w Workload, others []policyv1.PodDisruptionBudget) *Yield {
	if !wanted(w) {
		return nil
	}

	var sameName *Yield
	for i := range others {
		other := &others[i]
		if other.Namespace != w.Namespace {
			continue
		}
		if selects(other, w.PodLabels) {
			return &Yield{Workload: w.Name, Budget: other.Name, SelectsPods: true}
		}
		if other.Name == w.Name {
			sameName = &Yield{Workload: w.Name, Budget: other.Name}
		}
	}

	return sameName
}

// nameTaken reports whether a budget in others has the name of the budget of w.
func nameTaken(w Workload, others []policyv1.PodDisruptionBudget) bool {
	return slices.ContainsFunc(others, func(other policyv1.PodDisruptionBudget) bool {
		return other.Namespace == w.Namespace && other.Name == w.Name
	})
}

// wanted reports whether the spec asks for a budget of w.
func wanted(w Workload) bool {
	return w.Runs && w.Replicas >= minReplicas && w.Spec.IsEnabled()
}

// selects reports whether budget selects a pod with podLabels. Kubernetes
// ignores a budget with a selector that it cannot read, so this does too.
func selects(budget *policyv1.PodDisruptionBudget, podLabels map[string]string) bool {
	selector, err := metav1.LabelSelectorAsSelector(budget.Spec.Selector)
	if err != nil {
		return false
	}

	return selector.Matches(k8slabels.Set(podLabels))
}
