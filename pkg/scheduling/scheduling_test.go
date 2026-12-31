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

package scheduling_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/scheduling"
)

var (
	brokers = map[string]string{"camunda.io/cluster": "my-cluster", "camunda.io/component": "zeebe"}

	// separateNodes is the rule that the docs promise for each workload.
	separateNodes = &corev1.PodAntiAffinity{
		PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{{
			Weight: 100,
			PodAffinityTerm: corev1.PodAffinityTerm{
				TopologyKey: "kubernetes.io/hostname",
				LabelSelector: &metav1.LabelSelector{MatchLabels: map[string]string{
					"camunda.io/cluster": "my-cluster", "camunda.io/component": "zeebe",
				}},
			},
		}},
	}
)

func TestAWorkloadPrefersSeparateNodes(t *testing.T) {
	t.Parallel()

	toleration := []corev1.Toleration{{Key: "camunda", Operator: corev1.TolerationOpExists}}
	nodeAffinity := &corev1.NodeAffinity{}

	for name, spec := range map[string]*v1.SchedulingSpec{
		"no block":              nil,
		"an empty block":        {},
		"only tolerations":      {Tolerations: toleration},
		"only a node affinity":  {NodeAffinity: nodeAffinity},
		"only a pod affinity":   {PodAffinity: &corev1.PodAffinity{}},
		"only a zone to spread": {TopologySpreadConstraints: []corev1.TopologySpreadConstraint{zoneSpread(nil)}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := scheduling.ForWorkload(spec, brokers)

			require.NotNil(t, got.Affinity)
			assert.Equal(t, separateNodes, got.Affinity.PodAntiAffinity)
			if spec != nil {
				assert.Equal(t, spec.NodeAffinity, got.Affinity.NodeAffinity)
				assert.Equal(t, spec.PodAffinity, got.Affinity.PodAffinity)
				assert.Equal(t, spec.Tolerations, got.Tolerations)
			}
		})
	}
}

func TestAnEmptyPodAntiAffinityTurnsTheDefaultOff(t *testing.T) {
	t.Parallel()

	got := scheduling.ForWorkload(&v1.SchedulingSpec{PodAntiAffinity: &corev1.PodAntiAffinity{}}, brokers)

	require.NotNil(t, got.Affinity)
	assert.Equal(t, &corev1.PodAntiAffinity{}, got.Affinity.PodAntiAffinity)
}

func TestRulesReplaceTheDefault(t *testing.T) {
	t.Parallel()

	other := &metav1.LabelSelector{MatchLabels: map[string]string{"app": "elasticsearch"}}
	rules := &corev1.PodAntiAffinity{
		RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
			{TopologyKey: corev1.LabelHostname, LabelSelector: other},
		},
	}

	got := scheduling.ForWorkload(&v1.SchedulingSpec{PodAntiAffinity: rules}, brokers)

	assert.Equal(t, rules, got.Affinity.PodAntiAffinity)
}

// A preset serves many clusters, so it cannot name the pods of one.
func TestARuleWithoutASelectorSelectsThePodsOfTheWorkload(t *testing.T) {
	t.Parallel()

	everything := &metav1.LabelSelector{}
	spec := &v1.SchedulingSpec{
		PodAntiAffinity: &corev1.PodAntiAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
				{TopologyKey: corev1.LabelHostname},
				{TopologyKey: corev1.LabelTopologyRegion, LabelSelector: everything},
			},
			PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{
				{Weight: 10, PodAffinityTerm: corev1.PodAffinityTerm{TopologyKey: corev1.LabelTopologyZone}},
			},
		},
		TopologySpreadConstraints: []corev1.TopologySpreadConstraint{
			zoneSpread(nil),
			{MaxSkew: 1, TopologyKey: corev1.LabelHostname, LabelSelector: everything},
		},
	}
	before := spec.DeepCopy()

	got := scheduling.ForPods(spec, brokers)

	own := &metav1.LabelSelector{MatchLabels: brokers}
	required := got.Affinity.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution
	preferred := got.Affinity.PodAntiAffinity.PreferredDuringSchedulingIgnoredDuringExecution
	require.Len(t, required, 2)
	require.Len(t, preferred, 1)
	require.Len(t, got.TopologySpreadConstraints, 2)
	assert.Equal(t, own, required[0].LabelSelector)
	assert.Equal(t, everything, required[1].LabelSelector, "an empty selector selects every pod and stays")
	assert.Equal(t, own, preferred[0].PodAffinityTerm.LabelSelector)
	assert.Equal(t, int32(10), preferred[0].Weight)
	assert.Equal(t, zoneSpread(own), got.TopologySpreadConstraints[0])
	assert.Equal(t, everything, got.TopologySpreadConstraints[1].LabelSelector)

	assert.Equal(t, before, spec, "the block of a shared preset must not change")
}

// Kubernetes takes the value of such a key from the pod, and it refuses a rule
// that also has the key in its labelSelector.
func TestTheDefaultSelectorLeavesOutTheMatchLabelKeysOfTheRule(t *testing.T) {
	t.Parallel()

	spread := zoneSpread(nil)
	spread.MatchLabelKeys = []string{"camunda.io/component"}
	spec := &v1.SchedulingSpec{
		PodAntiAffinity: &corev1.PodAntiAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
				{TopologyKey: corev1.LabelHostname, MatchLabelKeys: []string{"camunda.io/component", "team"}},
				{
					TopologyKey:       corev1.LabelHostname,
					MatchLabelKeys:    []string{"camunda.io/component"},
					MismatchLabelKeys: []string{"camunda.io/cluster"},
				},
			},
			PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{{
				Weight: 10,
				PodAffinityTerm: corev1.PodAffinityTerm{
					TopologyKey:       corev1.LabelTopologyZone,
					MismatchLabelKeys: []string{"camunda.io/cluster"},
				},
			}},
		},
		TopologySpreadConstraints: []corev1.TopologySpreadConstraint{spread},
	}

	got := scheduling.ForPods(spec, brokers)

	required := got.Affinity.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution
	preferred := got.Affinity.PodAntiAffinity.PreferredDuringSchedulingIgnoredDuringExecution
	cluster := &metav1.LabelSelector{MatchLabels: map[string]string{"camunda.io/cluster": "my-cluster"}}
	component := &metav1.LabelSelector{MatchLabels: map[string]string{"camunda.io/component": "zeebe"}}
	assert.Equal(t, cluster, required[0].LabelSelector)
	assert.Equal(t, []string{"camunda.io/component", "team"}, required[0].MatchLabelKeys)
	require.NotNil(t, required[1].LabelSelector, "Kubernetes refuses these keys without a labelSelector")
	assert.Empty(t, required[1].LabelSelector.MatchLabels)
	assert.Equal(t, component, preferred[0].PodAffinityTerm.LabelSelector)
	assert.Equal(t, cluster, got.TopologySpreadConstraints[0].LabelSelector)
	assert.Len(t, brokers, 2, "the labels of the caller must not change")
}

func TestForOperatorPodsAddsTheRuleBesideAnotherAffinityOnly(t *testing.T) {
	t.Parallel()

	node := &corev1.NodeAffinity{}
	off := &corev1.PodAntiAffinity{}
	tolerations := []corev1.Toleration{{Key: "dedicated"}}

	assert.Empty(t, scheduling.ForOperatorPods(nil, brokers))
	assert.Nil(t, scheduling.ForOperatorPods(&v1.SchedulingSpec{Tolerations: tolerations}, brokers).Affinity)
	assert.Equal(
		t,
		&corev1.Affinity{NodeAffinity: node, PodAntiAffinity: scheduling.PreferSeparateNodes(brokers)},
		scheduling.ForOperatorPods(&v1.SchedulingSpec{NodeAffinity: node}, brokers).Affinity,
	)
	assert.Equal(
		t,
		&corev1.Affinity{NodeAffinity: node, PodAntiAffinity: off},
		scheduling.ForOperatorPods(&v1.SchedulingSpec{NodeAffinity: node, PodAntiAffinity: off}, brokers).Affinity,
	)
}

func TestForPodsAddsNothing(t *testing.T) {
	t.Parallel()

	assert.Empty(t, scheduling.ForPods(nil, brokers))
	assert.Nil(
		t,
		scheduling.ForPods(&v1.SchedulingSpec{
			TopologySpreadConstraints: []corev1.TopologySpreadConstraint{zoneSpread(nil)},
		}, brokers).Affinity,
	)

	spec := &v1.SchedulingSpec{
		PodAntiAffinity: &corev1.PodAntiAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
				{TopologyKey: corev1.LabelHostname},
			},
		},
		TopologySpreadConstraints: []corev1.TopologySpreadConstraint{zoneSpread(nil)},
	}
	got := scheduling.ForPods(spec, nil)
	assert.Equal(t, spec.PodAntiAffinity, got.Affinity.PodAntiAffinity, "no selector to fill in")
	assert.Equal(t, spec.TopologySpreadConstraints, got.TopologySpreadConstraints)
}

func zoneSpread(selector *metav1.LabelSelector) corev1.TopologySpreadConstraint {
	return corev1.TopologySpreadConstraint{
		MaxSkew:           1,
		TopologyKey:       corev1.LabelTopologyZone,
		WhenUnsatisfiable: corev1.DoNotSchedule,
		LabelSelector:     selector,
	}
}
