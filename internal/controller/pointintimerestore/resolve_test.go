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

package pointintimerestore

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// A point-in-time restore exists only for a relational database. A cluster on
// a search engine is a reference that the user corrects, so it reports
// InvalidReference and says why, before it reads the SearchConfig.
func TestResolveKeepsInvalidReferenceForASearchCluster(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))

	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders", UID: "orders-uid"},
		Spec: v1.CamundaClusterSpec{
			Storage:          &v1.ClusterStorage{Search: "orders-search"},
			BackupStorageRef: "orders-bucket",
		},
	}
	contract := &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "orders-search"},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "https://orders-es-http.apps.svc:9200",
		},
	}
	pitr := &v1.PointInTimeRestore{
		ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "yesterday"},
		Spec:       v1.PointInTimeRestoreSpec{ClusterRef: v1.ClusterRef{Name: "orders"}},
	}
	reader := &countingReader{Reader: fake.NewClientBuilder().WithScheme(scheme).WithObjects(cluster, contract).Build()}
	r := &Reconciler{APIReader: reader}

	resolved, failure, err := r.resolve(context.Background(), pitr, pinExact)

	require.NoError(t, err)
	assert.Nil(t, resolved)
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Contains(t, failure.Message, "SearchConfig apps/orders-search stores the data")
	assert.Contains(t, failure.Message, "point-in-time restore")
	assert.Contains(t, failure.Message, "in elasticsearch")
	assert.Empty(t, reader.gets)
}
