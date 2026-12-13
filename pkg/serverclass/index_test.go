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
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

type recordingIndexer struct {
	indexes map[string][]client.IndexerFunc
}

func (r *recordingIndexer) IndexField(_ context.Context, _ client.Object, field string, fn client.IndexerFunc) error {
	r.indexes[field] = append(r.indexes[field], fn)
	return nil
}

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

func TestIndexRefusesAnIncompleteController(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(*serverclass.Controller){
		"no name":          func(k *serverclass.Controller) { k.Name = "" },
		"no settings kind": func(k *serverclass.Controller) { k.Settings.Kind = "" },
		"no Classes.New":   func(k *serverclass.Controller) { k.Classes.New = nil },
		"no Classes.List":  func(k *serverclass.Controller) { k.Classes.List = nil },
		"no Classes.Of":    func(k *serverclass.Controller) { k.Classes.Of = nil },
		"no Servers.New":   func(k *serverclass.Controller) { k.Servers.New = nil },
		"no Servers.List":  func(k *serverclass.Controller) { k.Servers.List = nil },
		"no Servers.Field": func(k *serverclass.Controller) { k.Servers.Field = "" },
		"no ClassOf":       func(k *serverclass.Controller) { k.Servers.ClassOf = nil },
		"Of refuses New": func(k *serverclass.Controller) {
			k.Classes.New = func() client.Object { return &v1.DatabaseServer{} }
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mgr := &indexManager{indexer: &recordingIndexer{indexes: map[string][]client.IndexerFunc{}}}
			k := testController
			change(&k)

			require.Error(t, k.Index(mgr))
			assert.Empty(t, mgr.indexer.indexes)
		})
	}
}

func TestIndexNamesTheFirstUnsetFieldInDeclaredOrder(t *testing.T) {
	t.Parallel()

	mgr := &indexManager{indexer: &recordingIndexer{indexes: map[string][]client.IndexerFunc{}}}
	k := testController
	k.Servers.Field = ""
	k.Classes.List = nil

	for range 10 {
		assert.ErrorContains(t, k.Index(mgr), "Classes.List is not set")
	}
}
