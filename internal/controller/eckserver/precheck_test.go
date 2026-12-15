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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// precheckReader returns a reader that holds objects.
func precheckReader(t *testing.T, objects ...client.Object) client.Reader {
	t.Helper()

	s := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(s))
	require.NoError(t, providersv1.AddToScheme(s))

	return fake.NewClientBuilder().WithScheme(s).WithObjects(objects...).Build()
}

// The schema refuses every engine but elasticsearch, so the server here is
// built by hand. The engine is the answer whatever the class holds, so a class
// whose settings are missing still reports EngineNotServed.
func TestPreCheckRefusesAnEngineTheClassDoesNotServe(t *testing.T) {
	t.Parallel()

	settings := &providersv1.ECKSettings{ObjectMeta: metav1.ObjectMeta{Name: "search"}}

	tests := []struct {
		name    string
		objects []client.Object
	}{
		{name: "a class with its settings", objects: []client.Object{settings}},
		{name: "a class that lacks its settings"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := &Reconciler{APIReader: precheckReader(t, tt.objects...), eckInstalled: true}
			server := &v1.SearchServer{
				ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: "search-ns"},
				Spec: v1.SearchServerSpec{
					Class:   "search",
					Engine:  "opensearch",
					Version: "3.1.0",
					Size: &v1.ServerSize{Resources: &v1.ServerResources{
						Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
					}},
					Storage:      &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
					SearchConfig: "search",
				},
			}
			class := eck.ClassOf(&v1.SearchServerClass{
				ObjectMeta: metav1.ObjectMeta{Name: "search"},
				Spec: v1.SearchServerClassSpec{
					Controller: eck.ControllerName,
					ParametersRef: &v1.ClassParametersRef{
						Group: providersv1.GroupVersion.Group,
						Kind:  eck.SettingsKind,
						Name:  settings.Name,
					},
				},
			})

			_, err := r.preCheck(t.Context(), server, class)

			var failure *conditions.PreCheckFailure
			require.True(t, errors.As(err, &failure), "preCheck returned %v", err)
			assert.Equal(t, v1.ReasonEngineNotServed, failure.Reason)
		})
	}
}
