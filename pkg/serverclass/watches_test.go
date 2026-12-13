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
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// enqueued returns the requests that h enqueues for a create event of o.
func enqueued(t *testing.T, h handler.EventHandler, o client.Object) []reconcile.Request {
	t.Helper()

	q := workqueue.NewTypedRateLimitingQueue(workqueue.DefaultTypedControllerRateLimiter[reconcile.Request]())
	defer q.ShutDown()
	h.Create(t.Context(), event.CreateEvent{Object: o}, q)

	var requests []reconcile.Request
	for q.Len() > 0 {
		request, _ := q.Get()
		requests = append(requests, request)
		q.Done(request)
	}

	return requests
}

func TestEnqueueClassOfAServer(t *testing.T) {
	t.Parallel()

	requests := enqueued(t, testServers.EnqueueClass(), serverOf("camunda", "orders"))

	assert.Equal(t, []reconcile.Request{{NamespacedName: client.ObjectKey{Name: "orders"}}}, requests)
}

func TestEnqueueClassOfAServerWithoutAClass(t *testing.T) {
	t.Parallel()

	assert.Empty(t, enqueued(t, testServers.EnqueueClass(), serverOf("camunda", "")))
}

func TestEnqueueServersOfAClass(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(serverOf("camunda", "orders"), serverOf("billing", "payments")).
		WithIndex(&v1.DatabaseServer{}, testClassField, func(o client.Object) []string {
			return []string{testServers.ClassOf(o)}
		}).
		Build()
	class := &v1.DatabaseServerClass{ObjectMeta: metav1.ObjectMeta{Name: "orders"}}

	requests := enqueued(t, testServers.EnqueueServers(c), class)

	assert.Equal(
		t,
		[]reconcile.Request{{NamespacedName: client.ObjectKey{Namespace: "team-a", Name: "camunda"}}},
		requests,
	)
}
