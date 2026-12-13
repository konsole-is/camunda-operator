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
	"errors"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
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

// settingsObject returns a settings object called name.
func settingsObject(name string) client.Object {
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: name}}
}

// settingsClient returns a client that holds a class of testController and a
// server of it for each of the settings default and other, a class of another
// controller that points to default, and a server of that class.
func settingsClient(t *testing.T, funcs interceptor.Funcs) client.Client {
	t.Helper()

	return indexedClient(
		t,
		classObject("orders", controller, "default"),
		classObject("payments", controller, "other"),
		classObject("foreign", "example.com/other", "default"),
		serverOf("camunda", "orders"),
		serverOf("billing", "payments"),
		serverOf("alien", "foreign"),
	).WithInterceptorFuncs(funcs).Build()
}

// failList is an interceptor whose list fails for the type of list.
func failList(list client.ObjectList) interceptor.Funcs {
	return interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if reflect.TypeOf(l) == reflect.TypeOf(list) {
				return errors.New("list failed")
			}
			return c.List(ctx, l, opts...)
		},
	}
}

func TestEnqueueClassOfAServer(t *testing.T) {
	t.Parallel()

	requests := enqueued(t, testController.EnqueueClass(), serverOf("camunda", "orders"))

	assert.Equal(t, []reconcile.Request{{NamespacedName: client.ObjectKey{Name: "orders"}}}, requests)
}

func TestEnqueueClassOfAServerWithoutAClass(t *testing.T) {
	t.Parallel()

	assert.Empty(t, enqueued(t, testController.EnqueueClass(), serverOf("camunda", "")))
}

func TestEnqueueServersOfAClass(t *testing.T) {
	t.Parallel()

	c := indexedClient(t, serverOf("camunda", "orders"), serverOf("billing", "payments")).Build()
	class := &v1.DatabaseServerClass{ObjectMeta: metav1.ObjectMeta{Name: "orders"}}

	requests := enqueued(t, testController.EnqueueServers(c), class)

	assert.Equal(
		t,
		[]reconcile.Request{{NamespacedName: client.ObjectKey{Namespace: "team-a", Name: "camunda"}}},
		requests,
	)
}

func TestEnqueueClassesOfSettingsEnqueuesEachOwnClassThatNamesThem(t *testing.T) {
	t.Parallel()

	c := settingsClient(t, interceptor.Funcs{})

	requests := enqueued(t, testController.EnqueueClassesOfSettings(c), settingsObject("default"))

	assert.Equal(t, []reconcile.Request{{NamespacedName: client.ObjectKey{Name: "orders"}}}, requests)
}

func TestEnqueueClassesOfSettingsDropsTheEventWhenTheListFails(t *testing.T) {
	t.Parallel()

	c := settingsClient(t, failList(&v1.DatabaseServerClassList{}))

	assert.Empty(t, enqueued(t, testController.EnqueueClassesOfSettings(c), settingsObject("default")))
}

func TestEnqueueServersOfSettingsEnqueuesEachServerOfAnOwnClassThatNamesThem(t *testing.T) {
	t.Parallel()

	c := settingsClient(t, interceptor.Funcs{})

	requests := enqueued(t, testController.EnqueueServersOfSettings(c), settingsObject("default"))

	assert.Equal(
		t,
		[]reconcile.Request{{NamespacedName: client.ObjectKey{Namespace: "team-a", Name: "camunda"}}},
		requests,
	)
}

func TestEnqueueServersOfSettingsDropsTheEventWhenAListFails(t *testing.T) {
	t.Parallel()

	for name, list := range map[string]client.ObjectList{
		"classes": &v1.DatabaseServerClassList{},
		"servers": &v1.DatabaseServerList{},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := settingsClient(t, failList(list))

			assert.Empty(t, enqueued(t, testController.EnqueueServersOfSettings(c), settingsObject("default")))
		})
	}
}

func TestServedClassesPassesOnlyOwnClasses(t *testing.T) {
	t.Parallel()

	served := testController.ServedClasses()

	assert.True(t, served.Generic(event.GenericEvent{Object: classObject("orders", controller, "default")}))
	assert.False(t, served.Generic(event.GenericEvent{Object: classObject("foreign", "example.com/other", "default")}))
	assert.False(t, served.Generic(event.GenericEvent{Object: serverOf("camunda", "orders")}), "a server")
}
