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
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestIndexKeysEachServerByItsClassOnce(t *testing.T) {
	t.Parallel()

	mgr := &indexManager{indexer: &recordingIndexer{indexes: map[string][]client.IndexerFunc{}}}

	require.NoError(t, testController.Index(mgr))
	require.NoError(t, testController.Index(mgr))

	require.Len(t, mgr.indexer.indexes[testClassField], 1)
	index := mgr.indexer.indexes[testClassField][0]
	assert.Equal(t, []string{"orders"}, index(serverOf("camunda", "orders")))
	assert.Empty(t, index(serverOf("camunda", "")), "a server that names no class")
	assert.Empty(t, index(&v1.DatabaseServerClass{}), "an object of another kind")
}
