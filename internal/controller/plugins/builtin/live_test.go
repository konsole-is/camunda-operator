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

package builtin

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/plugins/builtin/adapter"
	"github.com/konsole-is/camunda-operator/internal/controller/plugins/builtin/existing"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
)

func TestReadBackingReturnsTheLiveObjectsAndLeavesOutAMissingOne(t *testing.T) {
	request := requestFor(pluginstartup.RegistrationExistingObjectStorage, `{"name":"bucket"}`)
	h := &recordingHandler{refs: []adapter.BackingRef{
		serverRef("orders-search", request.Namespace),
		serverRef("gone-search", request.Namespace),
	}}
	r := &Reconciler{APIReader: fakeReader(t, storedServer("orders-search", request.Namespace, "50Gi"))}

	live, err := r.readBacking(t.Context(), request, h)

	require.NoError(t, err)
	got, ok := adapter.LiveAs[*v1.SearchServer](live, "SearchServer", "orders-search")
	require.True(t, ok)
	assert.Equal(t, "50Gi", got.Spec.Storage.Size.String())
	_, ok = adapter.LiveAs[*v1.SearchServer](live, "SearchServer", "gone-search")
	assert.False(t, ok)
}

func TestReadBackingReadsAClusterScopedObject(t *testing.T) {
	request := requestFor(pluginstartup.RegistrationExistingObjectStorage, `{"name":"bucket"}`)
	h := &recordingHandler{refs: []adapter.BackingRef{{
		Kind:   "SearchServerClass",
		Object: &v1.SearchServerClass{ObjectMeta: metav1.ObjectMeta{Name: "small"}},
	}}}
	stored := &v1.SearchServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "small"},
		Spec: v1.SearchServerClassSpec{
			Sizes: []v1.ServerSizeOffer{{Name: "medium", Size: v1.ServerSize{InstanceClass: "m6g.large.search"}}},
		},
	}
	r := &Reconciler{APIReader: fakeReader(t, stored)}

	live, err := r.readBacking(t.Context(), request, h)

	require.NoError(t, err)
	got, ok := adapter.LiveAs[*v1.SearchServerClass](live, "SearchServerClass", "small")
	require.True(t, ok)
	require.Len(t, got.Spec.Sizes, 1)
	assert.Equal(t, "medium", got.Spec.Sizes[0].Name)
}

func TestBuildGivesTheHandlerTheLiveObjects(t *testing.T) {
	request := requestFor(pluginstartup.RegistrationExistingObjectStorage, `{"name":"bucket"}`)
	schema, err := newParameterSchema(schemaOf(t, pluginstartup.RegistrationExistingObjectStorage))
	require.NoError(t, err)
	h := &recordingHandler{refs: []adapter.BackingRef{serverRef("orders-search", request.Namespace)}}
	r := &Reconciler{
		APIReader: fakeReader(t, storedServer("orders-search", request.Namespace, "50Gi")),
		schemas:   map[string]*parameterSchema{pluginstartup.RegistrationExistingObjectStorage: schema},
	}

	_, err = r.build(t.Context(), request, h)

	require.NoError(t, err)
	got, ok := adapter.LiveAs[*v1.SearchServer](h.builtWith, "SearchServer", "orders-search")
	require.True(t, ok)
	assert.Equal(t, "50Gi", got.Spec.Storage.Size.String())
}

func TestLiveAsReportsAnObjectOfAnotherType(t *testing.T) {
	live := adapter.LiveObjects{
		{Kind: "SearchServer", Name: "orders-search"}: &v1.SearchConfig{},
	}

	_, ok := adapter.LiveAs[*v1.SearchServer](live, "SearchServer", "orders-search")

	assert.False(t, ok)
}

// recordingHandler names refs as its backing objects and keeps the live
// objects that build gets.
type recordingHandler struct {
	existing.Handler

	refs      []adapter.BackingRef
	builtWith adapter.LiveObjects
}

func (h *recordingHandler) Build(_ *pluginsv1alpha1.PluginRequest, live adapter.LiveObjects) (adapter.Served, error) {
	h.builtWith = live
	return adapter.Served{}, nil
}

func (h *recordingHandler) Backing(*pluginsv1alpha1.PluginRequest) []adapter.BackingRef {
	return h.refs
}

func serverRef(name, namespace string) adapter.BackingRef {
	return adapter.BackingRef{
		Kind:   "SearchServer",
		Object: &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace}},
	}
}

func storedServer(name, namespace, size string) *v1.SearchServer {
	return &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec:       v1.SearchServerSpec{Storage: &v1.ServerStorage{Size: new(resource.MustParse(size))}},
	}
}
