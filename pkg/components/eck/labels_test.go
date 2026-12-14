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
	"testing"

	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
)

// docs/architecture.md promises these labels to selectors outside this
// repository: the pods and the data claims that ECK runs from the template
// carry the owner and the component, and no manager label.
func TestNodesAndClaimsCarryTheDiscoveryLabels(t *testing.T) {
	t.Parallel()

	_, es := renderElasticsearch(t, goldenMinimal(), RequestedStorage{}, nil)

	want := map[string]string{
		"camunda.io/search-server": "my-cluster-es",
		"camunda.io/component":     "elasticsearch",
	}
	nodeSet := es.Spec.NodeSets[0]
	assert.Equal(t, want, nodeSet.PodTemplate.Labels)
	assert.Equal(t, want, nodeSet.VolumeClaimTemplates[0].Labels)
}

func TestExporterCarriesItsComponentLabel(t *testing.T) {
	t.Parallel()

	f := goldenRealistic()
	comp, err := MetricsComponent(f.server, f.resolve(t), goldenCredentials, true, "", 0)
	exporter := findObject[*appsv1.Deployment](t, previewObjects(t, comp, err))

	selector := map[string]string{
		"camunda.io/search-server": "my-cluster-es",
		"camunda.io/component":     "elasticsearch-exporter",
	}
	assert.Equal(t, selector, exporter.Spec.Selector.MatchLabels)
	for key, value := range selector {
		assert.Equal(t, value, exporter.Labels[key], key)
		assert.Equal(t, value, exporter.Spec.Template.Labels[key], key)
	}
}
