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

package serverclass_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

const testClassField = "server.spec.class"

// testServers names DatabaseServer as the server kind of a class kind.
var testServers = serverclass.Servers{
	List:  func() client.ObjectList { return &v1.DatabaseServerList{} },
	Field: testClassField,
	ClassOf: func(o client.Object) string {
		server, ok := o.(*v1.DatabaseServer)
		if !ok {
			return ""
		}
		return server.Spec.Class
	},
}

// serverOf returns a server called name in team-a that names the class
// called class.
func serverOf(name, class string) *v1.DatabaseServer {
	return &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "team-a"},
		Spec:       v1.DatabaseServerSpec{Class: class},
	}
}

// readers returns a cache that holds cached, with the class index, and a
// live reader that holds live.
func readers(t *testing.T, cached, live []client.Object) (client.Reader, client.Reader) {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	cache := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(cached...).
		WithIndex(&v1.DatabaseServer{}, testClassField, func(o client.Object) []string {
			return []string{testServers.ClassOf(o)}
		}).
		Build()

	return cache, fake.NewClientBuilder().WithScheme(scheme).WithObjects(live...).Build()
}

func TestInUseFindsAServerInTheCache(t *testing.T) {
	t.Parallel()

	cached, live := readers(t, []client.Object{serverOf("camunda", "orders")}, nil)

	inUse, err := testServers.InUse(t.Context(), cached, live, "orders")
	require.NoError(t, err)
	assert.True(t, inUse)
}

// The cache can miss a server that was just created.
func TestInUseFindsAServerOnlyInTheLiveRead(t *testing.T) {
	t.Parallel()

	cached, live := readers(t, nil, []client.Object{serverOf("camunda", "orders")})

	inUse, err := testServers.InUse(t.Context(), cached, live, "orders")
	require.NoError(t, err)
	assert.True(t, inUse)
}

func TestInUseOfAnUnusedClass(t *testing.T) {
	t.Parallel()

	others := []client.Object{serverOf("camunda", "payments")}
	cached, live := readers(t, others, others)

	inUse, err := testServers.InUse(t.Context(), cached, live, "orders")
	require.NoError(t, err)
	assert.False(t, inUse)
}
