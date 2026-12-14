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

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// dataClaim returns a claim called name with the storage capacity capacity, or
// with no capacity for an empty capacity.
func dataClaim(name, capacity string) corev1.PersistentVolumeClaim {
	c := corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: name}}
	if capacity != "" {
		c.Status.Capacity = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(capacity)}
	}

	return c
}

func TestDataVolumes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		claims []corev1.PersistentVolumeClaim
		want   []v1.VolumeStatus
	}{
		{name: "no claims"},
		{
			name: "data claims sorted by name",
			claims: []corev1.PersistentVolumeClaim{
				dataClaim("elasticsearch-data-es-es-default-1", "1Gi"),
				dataClaim("elasticsearch-data-es-es-default-0", "2Gi"),
			},
			want: []v1.VolumeStatus{
				{Name: "elasticsearch-data-es-es-default-0", Capacity: resource.MustParse("2Gi")},
				{Name: "elasticsearch-data-es-es-default-1", Capacity: resource.MustParse("1Gi")},
			},
		},
		{
			name:   "a data claim with no capacity yet",
			claims: []corev1.PersistentVolumeClaim{dataClaim("elasticsearch-data-es-es-default-0", "")},
		},
		{
			name: "a claim of another volume",
			claims: []corev1.PersistentVolumeClaim{
				dataClaim("elasticsearch-logs-es-es-default-0", "1Gi"),
				dataClaim("elasticsearch-data", "1Gi"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, DataVolumes(tt.claims))
		})
	}
}

func TestAppliedDataClaim(t *testing.T) {
	t.Parallel()

	data := corev1.PersistentVolumeClaimSpec{StorageClassName: new("class-a")}
	withClaims := func(claims ...corev1.PersistentVolumeClaim) *esv1.Elasticsearch {
		return &esv1.Elasticsearch{Spec: esv1.ElasticsearchSpec{
			NodeSets: []esv1.NodeSet{{Name: NodeSetName, VolumeClaimTemplates: claims}},
		}}
	}

	logs := corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: "logs"},
		Spec:       corev1.PersistentVolumeClaimSpec{StorageClassName: new("class-b")},
	}
	dataClaim := corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: DataVolumeClaimName}, Spec: data}

	assert.Nil(t, AppliedDataClaim(&esv1.Elasticsearch{}), "no node set")
	assert.Nil(t, AppliedDataClaim(withClaims(logs)), "no data claim")
	assert.Equal(t, &data, AppliedDataClaim(withClaims(logs, dataClaim)))
}
