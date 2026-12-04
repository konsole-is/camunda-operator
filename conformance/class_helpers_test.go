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

package conformance

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// preparedCluster returns the objects that a run of validClassConfig needs
// before it starts: the class, the namespace, and the bucket.
func preparedCluster(cfg ClassConfig) []client.Object {
	return []client.Object{
		managedClass(true),
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: cfg.Namespace}},
		&v1.ObjectStorageConfig{ObjectMeta: metav1.ObjectMeta{
			Namespace: cfg.Namespace,
			Name:      cfg.Server.BackupStorage.ObjectStorageRef,
		}},
	}
}

func TestWaitReadyFailsAtOnceAfterAFirstWaitThatTimedOut(t *testing.T) {
	cfg := validClassConfig()
	cfg.Timeouts.Ready = time.Second
	s := newClassTestSuite(t, cfg, interceptor.Funcs{}, preparedCluster(cfg)...)

	_, first := s.waitReady(t.Context())
	start := time.Now()
	_, second := s.waitReady(t.Context())

	assert.ErrorContains(t, first, "within 1s: the server has no Ready condition")
	assert.ErrorContains(t, second, "the server of the run never got Ready")
	assert.ErrorContains(t, second, "the server has no Ready condition")
	assert.Less(t, time.Since(start), 500*time.Millisecond)
}

func TestObjectsFailsAtOnceWhenTheBucketOfTheTemplateIsMissing(t *testing.T) {
	cfg := validClassConfig()
	objs := preparedCluster(cfg)
	s := newClassTestSuite(t, cfg, interceptor.Funcs{}, objs[:2]...)

	_, err := s.objects(t.Context())

	want := "server.backupStorage names the ObjectStorageConfig " + cfg.Namespace + "/conformance-bucket"
	assert.ErrorContains(t, err, want+", which does not exist")
	var servers v1.DatabaseServerList
	require.NoError(t, s.client.List(t.Context(), &servers))
	assert.Empty(t, servers.Items, "the run creates no object")
}
