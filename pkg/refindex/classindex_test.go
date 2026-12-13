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

package refindex

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// recordingIndexer records the index functions registered on it, by field.
type recordingIndexer struct {
	indexes map[string][]client.IndexerFunc
}

func (r *recordingIndexer) IndexField(_ context.Context, _ client.Object, field string, fn client.IndexerFunc) error {
	r.indexes[field] = append(r.indexes[field], fn)
	return nil
}

// indexManager is a manager that serves only its field indexer.
type indexManager struct {
	ctrl.Manager
	indexer *recordingIndexer
}

func (m *indexManager) GetFieldIndexer() client.FieldIndexer { return m.indexer }

func newIndexManager() *indexManager {
	return &indexManager{indexer: &recordingIndexer{indexes: map[string][]client.IndexerFunc{}}}
}

func TestEnsureClassIndexRegistersEachFieldOnce(t *testing.T) {
	mgr := newIndexManager()

	for range 2 {
		require.NoError(t, EnsureClassIndex(mgr, &v1.DatabaseServer{}, "a.spec.class", DatabaseServerClass))
		require.NoError(t, EnsureClassIndex(mgr, &v1.DatabaseServer{}, "b.spec.class", DatabaseServerClass))
	}

	assert.Len(t, mgr.indexer.indexes["a.spec.class"], 1)
	assert.Len(t, mgr.indexer.indexes["b.spec.class"], 1)
}

func TestEnsureClassIndexRegistersEachServerTypeOfOneField(t *testing.T) {
	mgr := newIndexManager()
	configMapClass := func(o client.Object) string { return o.GetLabels()["class"] }

	require.NoError(t, EnsureClassIndex(mgr, &v1.DatabaseServer{}, "spec.class", DatabaseServerClass))
	require.NoError(t, EnsureClassIndex(mgr, &corev1.ConfigMap{}, "spec.class", configMapClass))

	assert.Len(t, mgr.indexer.indexes["spec.class"], 2)
}

func TestEnsureClassIndexKeysAServerByItsClass(t *testing.T) {
	mgr := newIndexManager()
	require.NoError(t, EnsureClassIndex(mgr, &v1.DatabaseServer{}, DatabaseServerClassField, DatabaseServerClass))
	require.Len(t, mgr.indexer.indexes[DatabaseServerClassField], 1)
	index := mgr.indexer.indexes[DatabaseServerClassField][0]

	named := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda"},
		Spec:       v1.DatabaseServerSpec{Class: "orders"},
	}
	assert.Equal(t, []string{"orders"}, index(named))
	assert.Empty(t, index(&v1.DatabaseServer{}))
}
