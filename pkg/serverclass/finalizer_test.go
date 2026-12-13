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
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

const (
	testFinalizer = "example.com/server"
	testRequeue   = 7 * time.Second
)

// classClient returns a client that holds a class called orders with the
// given finalizers, and that class as the client read it.
func classClient(t *testing.T, finalizers ...string) (client.WithWatch, *v1.DatabaseServerClass) {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(&v1.DatabaseServerClass{ObjectMeta: metav1.ObjectMeta{Name: "orders", Finalizers: finalizers}}).
		Build()

	var class v1.DatabaseServerClass
	require.NoError(t, c.Get(t.Context(), client.ObjectKey{Name: "orders"}, &class))

	return c, &class
}

// stored returns the finalizers of the class called orders in c.
func stored(t *testing.T, c client.Client) []string {
	t.Helper()

	var class v1.DatabaseServerClass
	require.NoError(t, c.Get(t.Context(), client.ObjectKey{Name: "orders"}, &class))

	return class.Finalizers
}

func TestSetFinalizerAddsAndRemoves(t *testing.T) {
	t.Parallel()

	c, class := classClient(t, "example.com/other")

	require.NoError(t, serverclass.SetFinalizer(t.Context(), c, class, testFinalizer, true))
	assert.ElementsMatch(t, []string{"example.com/other", testFinalizer}, stored(t, c))
	assert.Equal(t, stored(t, c), class.Finalizers)

	require.NoError(t, serverclass.SetFinalizer(t.Context(), c, class, testFinalizer, false))
	assert.Equal(t, []string{"example.com/other"}, stored(t, c))
}

func TestSetFinalizerWritesNothingWithoutAChange(t *testing.T) {
	t.Parallel()

	c, class := classClient(t, testFinalizer)
	patched := interceptor.NewClient(c, interceptor.Funcs{
		Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
			return errors.New("unexpected patch")
		},
	})

	require.NoError(t, serverclass.SetFinalizer(t.Context(), patched, class, testFinalizer, true))
}

// A write from a stale read must not drop a finalizer that another party
// added after the read.
func TestSetFinalizerConflictsOnAStaleRead(t *testing.T) {
	t.Parallel()

	c, class := classClient(t, testFinalizer)
	latest := class.DeepCopy()
	latest.Finalizers = append(latest.Finalizers, "example.com/other")
	require.NoError(t, c.Update(t.Context(), latest))

	err := serverclass.SetFinalizer(t.Context(), c, class, testFinalizer, false)
	assert.True(t, apierrors.IsConflict(err), "got %v", err)
	assert.ElementsMatch(t, []string{testFinalizer, "example.com/other"}, stored(t, c))
}

func TestSettleFinalizerRequeuesOnAConflict(t *testing.T) {
	t.Parallel()

	conflict := apierrors.NewConflict(schema.GroupResource{Resource: "classes"}, "orders", errors.New("changed"))

	res, err := serverclass.SettleFinalizer(conflict, testRequeue)
	require.NoError(t, err)
	assert.Equal(t, ctrl.Result{RequeueAfter: testRequeue}, res)
}

func TestSettleFinalizerReturnsAnyOtherError(t *testing.T) {
	t.Parallel()

	failed := errors.New("failed")

	res, err := serverclass.SettleFinalizer(failed, testRequeue)
	require.ErrorIs(t, err, failed)
	assert.Equal(t, ctrl.Result{}, res)
}

func TestSettleFinalizerOfNoError(t *testing.T) {
	t.Parallel()

	res, err := serverclass.SettleFinalizer(nil, testRequeue)
	require.NoError(t, err)
	assert.Equal(t, ctrl.Result{}, res)
}
