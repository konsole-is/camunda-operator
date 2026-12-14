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

package eckserver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

// A SearchConfig of the name the server publishes is the server's only while
// nothing holds it or the server controls it. One that another owner controls,
// or that nothing controls, is taken. A person writes the second kind for a
// server that the operator does not run.
func TestContractTakenRefusesASearchConfigTheServerDoesNotControl(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: "search-ns", UID: "server-uid"},
	}
	values := eck.Resolved{SearchConfig: "search-config"}

	otherServer := metav1.OwnerReference{
		APIVersion: v1.GroupVersion.String(),
		Kind:       "SearchServer",
		Name:       "other",
		UID:        "other-uid",
		Controller: new(true),
	}

	tests := []struct {
		name   string
		owners []metav1.OwnerReference
		absent bool
		want   string
	}{
		{name: "no object of the name", absent: true},
		{
			name: "controlled by the server",
			owners: []metav1.OwnerReference{
				{Kind: "SearchServer", Name: "search", UID: server.UID, Controller: new(true)},
			},
		},
		{
			name:   "controlled by another owner",
			owners: []metav1.OwnerReference{otherServer},
			want:   eck.ContractTakenMessage(values.SearchConfig, &otherServer),
		},
		{name: "written by a person", want: eck.ContractTakenMessage(values.SearchConfig, nil)},
		{
			name: "owned by the server, but not as its controller",
			owners: []metav1.OwnerReference{
				{Kind: "SearchServer", Name: "search", UID: server.UID, Controller: new(false)},
			},
			want: eck.ContractTakenMessage(values.SearchConfig, nil),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var objects []client.Object
			if !tt.absent {
				objects = append(objects, &v1.SearchConfig{
					ObjectMeta: metav1.ObjectMeta{
						Name:            values.SearchConfig,
						Namespace:       server.Namespace,
						OwnerReferences: tt.owners,
					},
				})
			}
			r := &Reconciler{APIReader: precheckReader(t, objects...)}

			taken, err := r.contractTaken(t.Context(), server, values)

			require.NoError(t, err)
			assert.Equal(t, tt.want, taken)
		})
	}
}
