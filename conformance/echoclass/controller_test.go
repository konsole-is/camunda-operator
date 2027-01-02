/*
Copyright 2027.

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

package echoclass

import (
	"testing"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// TestPublicCANameCollision protects a preexisting Secret during publication and cleanup.
func TestPublicCANameCollision(t *testing.T) {
	t.Parallel()
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	unrelated := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "tenant", Name: "db-ca", UID: "other"},
		Data:       map[string][]byte{"keep": []byte("untouched")},
	}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(unrelated).Build()
	r := reconciler[*v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig]{
		client: c, apiReader: c, kind: databaseKind{}, opts: Options{Kind: KindDatabase},
	}
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Namespace: "tenant", Name: "db", UID: "server"},
		Spec: v1.DatabaseServerSpec{
			Size:                 &v1.ServerSize{Resources: &v1.ServerResources{}},
			DatabaseServerConfig: "contract",
		},
	}
	_, err := r.serve(t.Context(), server, &v1.DatabaseServerClass{})
	assert.ErrorContains(t, err, "db-ca")
	key := client.ObjectKeyFromObject(unrelated)
	var live corev1.Secret
	require.NoError(t, c.Get(t.Context(), key, &live))
	assert.Equal(t, unrelated.Data, live.Data)
	assert.Empty(t, live.OwnerReferences)
	assert.Nil(t, live.Immutable)
	require.NoError(t, r.cleanUp(t.Context(), server))
	require.NoError(t, c.Get(t.Context(), key, &live))
	assert.Equal(t, unrelated.Data, live.Data)
}
