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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

// shippedObjects returns a settings object and a class, in the order that a
// class controller creates them.
func shippedObjects() []client.Object {
	return []client.Object{
		&corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: "settings", Namespace: "default"},
			Data:       map[string]string{"size": "small"},
		},
		&v1.DatabaseServerClass{
			ObjectMeta: metav1.ObjectMeta{Name: "shipped"},
			Spec:       v1.DatabaseServerClassSpec{Controller: "example.com/server"},
		},
	}
}

// shippedClient returns a fake client that holds objs and that the funcs
// intercept.
func shippedClient(t *testing.T, funcs interceptor.Funcs, objs ...client.Object) client.WithWatch {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objs...).
		WithInterceptorFuncs(funcs).
		Build()
}

func TestApplyCreatesEachObjectInOrder(t *testing.T) {
	var created []string
	c := shippedClient(t, interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			created = append(created, obj.GetName())
			return c.Create(ctx, obj, opts...)
		},
	})

	require.NoError(t, serverclass.NewShipped(c, "shipped", shippedObjects).Apply(t.Context()))

	assert.Equal(t, []string{"settings", "shipped"}, created)

	var settings corev1.ConfigMap
	require.NoError(t, c.Get(t.Context(), client.ObjectKey{Name: "settings", Namespace: "default"}, &settings))
	assert.Equal(t, map[string]string{"size": "small"}, settings.Data)

	var class v1.DatabaseServerClass
	require.NoError(t, c.Get(t.Context(), client.ObjectKey{Name: "shipped"}, &class))
	assert.Equal(t, "example.com/server", class.Spec.Controller)
}

func TestApplyKeepsAnObjectThatExists(t *testing.T) {
	changed := &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "shipped"},
		Spec: v1.DatabaseServerClassSpec{
			Controller: "example.com/server",
			Sizes:      []v1.ServerSizeOffer{{Name: "small", Size: v1.ServerSize{InstanceClass: "db.t4g.small"}}},
		},
	}
	c := shippedClient(t, interceptor.Funcs{}, changed)

	require.NoError(t, serverclass.NewShipped(c, "shipped", shippedObjects).Apply(t.Context()))

	var class v1.DatabaseServerClass
	require.NoError(t, c.Get(t.Context(), client.ObjectKey{Name: "shipped"}, &class))
	assert.Equal(t, changed.Spec, class.Spec)
	settings := client.ObjectKey{Name: "settings", Namespace: "default"}
	require.NoError(t, c.Get(t.Context(), settings, &corev1.ConfigMap{}))
}

func TestApplyToleratesAnObjectCreatedInBetween(t *testing.T) {
	c := shippedClient(t, interceptor.Funcs{
		Create: func(_ context.Context, _ client.WithWatch, obj client.Object, _ ...client.CreateOption) error {
			return apierrors.NewAlreadyExists(schema.GroupResource{}, obj.GetName())
		},
	})

	assert.NoError(t, serverclass.NewShipped(c, "shipped", shippedObjects).Apply(t.Context()))
}

func TestApplyStopsAtTheFirstError(t *testing.T) {
	var creates int
	c := shippedClient(t, interceptor.Funcs{
		Create: func(_ context.Context, _ client.WithWatch, obj client.Object, _ ...client.CreateOption) error {
			creates++
			return apierrors.NewForbidden(schema.GroupResource{}, obj.GetName(), nil)
		},
	})

	err := serverclass.NewShipped(c, "shipped", shippedObjects).Apply(t.Context())

	require.Error(t, err)
	assert.True(t, apierrors.IsForbidden(err))
	assert.ErrorContains(t, err, `creating ConfigMap "settings"`)
	assert.Equal(t, 1, creates)
}

func TestApplyStopsAtAFailedRead(t *testing.T) {
	var creates int
	c := shippedClient(t, interceptor.Funcs{
		Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return apierrors.NewForbidden(schema.GroupResource{}, "settings", nil)
		},
		Create: func(context.Context, client.WithWatch, client.Object, ...client.CreateOption) error {
			creates++
			return nil
		},
	})

	err := serverclass.NewShipped(c, "shipped", shippedObjects).Apply(t.Context())

	assert.True(t, apierrors.IsForbidden(err), "got %v", err)
	assert.Zero(t, creates)
}

func TestApplyNamesTheKindOfATypeThatTheSchemeLacks(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).Build()

	err := serverclass.NewShipped(c, "shipped", shippedObjects).Apply(t.Context())

	assert.ErrorContains(t, err, `creating ConfigMap "settings"`)
}

func TestApplyNamesTheKindOfTheScheme(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	scheme.AddKnownTypeWithName(corev1.SchemeGroupVersion.WithKind("Settings"), &corev1.ConfigMap{})
	c := fake.NewClientBuilder().WithScheme(scheme).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(context.Context, client.WithWatch, client.Object, ...client.CreateOption) error {
			return errors.New("refused")
		},
	}).Build()

	err := serverclass.NewShipped(c, "shipped", shippedObjects).Apply(t.Context())

	assert.ErrorContains(t, err, `creating Settings "settings"`)
}

func TestStartTriesAgainAfterAFailedApply(t *testing.T) {
	var creates int
	c := shippedClient(t, interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			creates++
			if creates == 1 {
				return errors.New("refused")
			}
			return c.Create(ctx, obj, opts...)
		},
	})
	shipped := serverclass.NewShipped(c, "shipped", shippedObjects)
	serverclass.SetRetryDelay(shipped, time.Millisecond)

	require.NoError(t, shipped.Start(t.Context()))

	assert.Equal(t, 1+len(shippedObjects()), creates)
	require.NoError(t, c.Get(t.Context(), client.ObjectKey{Name: "shipped"}, &v1.DatabaseServerClass{}))
}

func TestStartReturnsWhenTheContextEnds(t *testing.T) {
	var creates int
	c := shippedClient(t, interceptor.Funcs{
		Create: func(context.Context, client.WithWatch, client.Object, ...client.CreateOption) error {
			creates++
			return errors.New("refused")
		},
	})
	shipped := serverclass.NewShipped(c, "shipped", shippedObjects)
	serverclass.SetRetryDelay(shipped, time.Millisecond)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	assert.NoError(t, shipped.Start(ctx))
	assert.Greater(t, creates, 1, "Start tried only once")
}

func TestShippedNeedsLeaderElection(t *testing.T) {
	c := shippedClient(t, interceptor.Funcs{})

	assert.True(t, serverclass.NewShipped(c, "shipped", shippedObjects).NeedLeaderElection())
}
