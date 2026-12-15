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

package eck

import (
	"slices"
	"strings"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// DataVolumes returns the data volumes among claims, the claims that carry
// ECKClusterNameLabel for one ECK resource: one entry for each data claim
// that reports a capacity, sorted by name. It leaves out the claims of other
// volumes.
func DataVolumes(claims []corev1.PersistentVolumeClaim) []v1.VolumeStatus {
	var volumes []v1.VolumeStatus
	for i := range claims {
		claim := &claims[i]
		// ECK names the claim of each node after the claim template.
		if !strings.HasPrefix(claim.Name, DataVolumeClaimName+"-") {
			continue
		}
		if capacity, ok := claim.Status.Capacity[corev1.ResourceStorage]; ok {
			volumes = append(volumes, v1.VolumeStatus{Name: claim.Name, Capacity: capacity})
		}
	}
	slices.SortFunc(volumes, func(a, b v1.VolumeStatus) int { return strings.Compare(a.Name, b.Name) })

	return volumes
}

// AppliedDataClaim returns the spec of the data volume claim template of es,
// or nil when es has none.
func AppliedDataClaim(es *esv1.Elasticsearch) *corev1.PersistentVolumeClaimSpec {
	for _, nodeSet := range es.Spec.NodeSets {
		for _, claim := range nodeSet.VolumeClaimTemplates {
			if claim.Name == DataVolumeClaimName {
				return &claim.Spec
			}
		}
	}

	return nil
}
