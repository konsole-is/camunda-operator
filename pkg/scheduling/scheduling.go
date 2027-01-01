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

// Package scheduling turns the scheduling block of a resource into the
// scheduling fields of its pods. Every component that renders pods from a
// SchedulingSpec uses it, so the block means the same wherever it appears.
package scheduling

import (
	"maps"
	"slices"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// Constraints are the scheduling fields of a pod.
type Constraints struct {
	// Affinity is nil when the block sets no affinity of any kind.
	Affinity                  *corev1.Affinity
	Tolerations               []corev1.Toleration
	TopologySpreadConstraints []corev1.TopologySpreadConstraint
}

// SetOn replaces the scheduling fields of pod with the constraints.
func (c Constraints) SetOn(pod *corev1.PodSpec) {
	pod.Affinity = c.Affinity
	pod.Tolerations = c.Tolerations
	pod.TopologySpreadConstraints = c.TopologySpreadConstraints
}

// ForWorkload returns the constraints of a workload whose pods carry the
// labels selector. A block without a podAntiAffinity, and a nil spec, get
// PreferSeparateNodes. The rest is as ForPods returns it.
func ForWorkload(spec *v1.SchedulingSpec, selector map[string]string) Constraints {
	constraints := ForPods(spec, selector)
	if constraints.Affinity == nil {
		constraints.Affinity = &corev1.Affinity{}
	}
	if constraints.Affinity.PodAntiAffinity == nil {
		constraints.Affinity.PodAntiAffinity = PreferSeparateNodes(selector)
	}

	return constraints
}

// ForOperatorPods returns the constraints of pods that another operator runs
// under a rule for separate nodes of its own, which it drops for a pod with an
// affinity. A spec that sets an affinity but no podAntiAffinity gets
// PreferSeparateNodes. The rest is as ForPods returns it.
func ForOperatorPods(spec *v1.SchedulingSpec, selector map[string]string) Constraints {
	constraints := ForPods(spec, selector)
	if constraints.Affinity != nil && constraints.Affinity.PodAntiAffinity == nil {
		constraints.Affinity.PodAntiAffinity = PreferSeparateNodes(selector)
	}

	return constraints
}

// ForPods returns what spec sets, with no default rule. A podAntiAffinity term
// or a topology spread constraint without a label selector gets the labels
// selector. With an empty selector it stays without one, and Kubernetes then
// matches no pod.
func ForPods(spec *v1.SchedulingSpec, selector map[string]string) Constraints {
	if spec == nil {
		return Constraints{}
	}

	constraints := Constraints{
		Tolerations:               spec.Tolerations,
		TopologySpreadConstraints: selectingSpread(spec.TopologySpreadConstraints, selector),
	}
	if spec.NodeAffinity != nil || spec.PodAffinity != nil || spec.PodAntiAffinity != nil {
		constraints.Affinity = &corev1.Affinity{
			NodeAffinity:    spec.NodeAffinity,
			PodAffinity:     spec.PodAffinity,
			PodAntiAffinity: selectingAntiAffinity(spec.PodAntiAffinity, selector),
		}
	}

	return constraints
}

// PreferSeparateNodes returns the rule that keeps the pods with the labels
// selector on different nodes when the cluster has room. It never leaves a
// pod unscheduled.
func PreferSeparateNodes(selector map[string]string) *corev1.PodAntiAffinity {
	return &corev1.PodAntiAffinity{
		PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{{
			Weight: 100,
			PodAffinityTerm: corev1.PodAffinityTerm{
				TopologyKey:   corev1.LabelHostname,
				LabelSelector: &metav1.LabelSelector{MatchLabels: selector},
			},
		}},
	}
}

func selectingSpread(
	constraints []corev1.TopologySpreadConstraint,
	selector map[string]string,
) []corev1.TopologySpreadConstraint {
	if constraints == nil || len(selector) == 0 {
		return constraints
	}

	selecting := make([]corev1.TopologySpreadConstraint, 0, len(constraints))
	for _, constraint := range constraints {
		if constraint.LabelSelector == nil {
			constraint.LabelSelector = ownPods(selector, constraint.MatchLabelKeys)
		}
		selecting = append(selecting, constraint)
	}

	return selecting
}

func selectingAntiAffinity(rules *corev1.PodAntiAffinity, selector map[string]string) *corev1.PodAntiAffinity {
	if rules == nil || len(selector) == 0 {
		return rules
	}

	// The block can belong to a preset that many clusters share.
	selecting := rules.DeepCopy()
	for i := range selecting.RequiredDuringSchedulingIgnoredDuringExecution {
		selectPods(&selecting.RequiredDuringSchedulingIgnoredDuringExecution[i], selector)
	}
	for i := range selecting.PreferredDuringSchedulingIgnoredDuringExecution {
		selectPods(&selecting.PreferredDuringSchedulingIgnoredDuringExecution[i].PodAffinityTerm, selector)
	}

	return selecting
}

// selectPods sets selector on term when term has no label selector.
func selectPods(term *corev1.PodAffinityTerm, selector map[string]string) {
	if term.LabelSelector == nil {
		term.LabelSelector = ownPods(selector, slices.Concat(term.MatchLabelKeys, term.MismatchLabelKeys))
	}
}

// ownPods returns the selector for a rule on the pods with the labels
// selector. Kubernetes takes the values of matchKeys from the pod, and it
// refuses a rule that also has one of these keys in its label selector.
func ownPods(selector map[string]string, matchKeys []string) *metav1.LabelSelector {
	own := maps.Clone(selector)
	for _, key := range matchKeys {
		delete(own, key)
	}

	return &metav1.LabelSelector{MatchLabels: own}
}
