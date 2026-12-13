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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

const (
	otherFinalizer = "example.com/other"
	testRequeue    = 7 * time.Second
)

// finalizerCase is the class and the clients of one call of Finalize.
type finalizerCase struct {
	cache client.WithWatch
	live  client.Reader
	class *v1.DatabaseServerClass
}

// newFinalizerCase returns a class called orders with the given finalizers,
// deleted when deleted is true, as the cache read it. The cache holds the
// class and cached, and the live reader holds live.
func newFinalizerCase(
	t *testing.T,
	deleted bool,
	finalizers []string,
	cached []client.Object,
	live []client.Object,
	funcs interceptor.Funcs,
) finalizerCase {
	t.Helper()

	stored := classObject("orders", controller, "default")
	stored.Finalizers = finalizers
	if deleted {
		stored.DeletionTimestamp = new(metav1.Now())
	}

	cache := indexedClient(t, append([]client.Object{stored}, cached...)...).
		WithInterceptorFuncs(funcs).
		Build()

	var class v1.DatabaseServerClass
	require.NoError(t, cache.Get(t.Context(), client.ObjectKey{Name: "orders"}, &class))

	return finalizerCase{cache: cache, live: indexedClient(t, live...).Build(), class: &class}
}

// finalize calls Finalize of testController on the class of fc.
func (fc finalizerCase) finalize(t *testing.T) (ctrl.Result, bool, error) {
	t.Helper()

	return testController.Finalize(t.Context(), fc.cache, fc.live, fc.class, testRequeue)
}

// stored returns the finalizers of the class called orders in the cache.
func (fc finalizerCase) stored(t *testing.T) []string {
	t.Helper()

	var class v1.DatabaseServerClass
	require.NoError(t, fc.cache.Get(t.Context(), client.ObjectKey{Name: "orders"}, &class))

	return class.Finalizers
}

// staleRead makes the class of fc older than the stored one.
func (fc finalizerCase) staleRead() finalizerCase {
	fc.class.ResourceVersion = "1"
	fc.class.Finalizers = []string{controller}

	return fc
}

// failPatch is an interceptor whose patch fails with err.
func failPatch(err error) interceptor.Funcs {
	return interceptor.Funcs{
		Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
			return err
		},
	}
}

func TestFinalizeAddsTheFinalizerToALiveClass(t *testing.T) {
	t.Parallel()

	fc := newFinalizerCase(t, false, []string{otherFinalizer}, nil, nil, interceptor.Funcs{})

	res, done, err := fc.finalize(t)
	require.NoError(t, err)
	assert.False(t, done)
	assert.Equal(t, ctrl.Result{}, res)
	assert.ElementsMatch(t, []string{otherFinalizer, controller}, fc.stored(t))
	assert.Equal(t, fc.stored(t), fc.class.Finalizers, "the class carries the written object")
}

func TestFinalizeWritesNothingWhenALiveClassHoldsTheFinalizer(t *testing.T) {
	t.Parallel()

	fc := newFinalizerCase(t, false, []string{controller}, nil, nil, failPatch(errors.New("unexpected patch")))

	res, done, err := fc.finalize(t)
	require.NoError(t, err)
	assert.False(t, done)
	assert.Equal(t, ctrl.Result{}, res)
}

// A write from a stale read must not drop a finalizer that another party
// added after the read.
func TestFinalizeRequeuesWhenALiveClassChangedSinceTheRead(t *testing.T) {
	t.Parallel()

	fc := newFinalizerCase(t, false, []string{otherFinalizer}, nil, nil, interceptor.Funcs{})
	fc.class.ResourceVersion = "1"
	fc.class.Finalizers = nil

	res, done, err := fc.finalize(t)
	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, ctrl.Result{RequeueAfter: testRequeue}, res)
	assert.Equal(t, []string{otherFinalizer}, fc.stored(t))
}

func TestFinalizeReturnsAFailedWriteOfALiveClass(t *testing.T) {
	t.Parallel()

	failed := errors.New("forbidden")
	fc := newFinalizerCase(t, false, nil, nil, nil, failPatch(failed))

	res, done, err := fc.finalize(t)
	require.ErrorIs(t, err, failed)
	assert.True(t, done)
	assert.Equal(t, ctrl.Result{}, res)
}

func TestFinalizeKeepsADeletedClassThatACachedServerNames(t *testing.T) {
	t.Parallel()

	fc := newFinalizerCase(
		t, true, []string{controller},
		[]client.Object{serverOf("camunda", "orders")}, nil,
		failPatch(errors.New("unexpected patch")),
	)

	res, done, err := fc.finalize(t)
	require.NoError(t, err)
	assert.False(t, done)
	assert.Equal(t, ctrl.Result{}, res)
	assert.Equal(t, []string{controller}, fc.stored(t))
}

// The cache can miss a server that was just created.
func TestFinalizeKeepsADeletedClassThatOnlyALiveReadFindsAServerOf(t *testing.T) {
	t.Parallel()

	fc := newFinalizerCase(
		t, true, []string{controller},
		nil, []client.Object{serverOf("camunda", "orders")},
		failPatch(errors.New("unexpected patch")),
	)

	res, done, err := fc.finalize(t)
	require.NoError(t, err)
	assert.False(t, done)
	assert.Equal(t, ctrl.Result{}, res)
}

func TestFinalizeRemovesTheFinalizerOfAnUnusedDeletedClass(t *testing.T) {
	t.Parallel()

	others := []client.Object{serverOf("camunda", "payments")}
	fc := newFinalizerCase(t, true, []string{controller, otherFinalizer}, others, others, interceptor.Funcs{})

	res, done, err := fc.finalize(t)
	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, ctrl.Result{}, res)
	assert.Equal(t, []string{otherFinalizer}, fc.stored(t))
}

func TestFinalizeRequeuesWhenADeletedClassChangedSinceTheRead(t *testing.T) {
	t.Parallel()

	fc := newFinalizerCase(t, true, []string{controller, otherFinalizer}, nil, nil, interceptor.Funcs{}).staleRead()

	res, done, err := fc.finalize(t)
	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, ctrl.Result{RequeueAfter: testRequeue}, res)
	assert.ElementsMatch(t, []string{controller, otherFinalizer}, fc.stored(t))
}

func TestFinalizeReturnsAFailedCachedListOfADeletedClass(t *testing.T) {
	t.Parallel()

	failed := errors.New("cache not synced")
	fc := newFinalizerCase(t, true, []string{controller}, nil, nil, interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return failed
		},
	})

	res, done, err := fc.finalize(t)
	require.ErrorIs(t, err, failed)
	assert.True(t, done)
	assert.Equal(t, ctrl.Result{}, res)
	assert.Equal(t, []string{controller}, fc.stored(t))
}

func TestFinalizeReturnsAFailedLiveListOfADeletedClass(t *testing.T) {
	t.Parallel()

	failed := errors.New("connection refused")
	fc := newFinalizerCase(t, true, []string{controller}, nil, nil, interceptor.Funcs{})
	fc.live = indexedClient(t).WithInterceptorFuncs(interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return failed
		},
	}).Build()

	res, done, err := fc.finalize(t)
	require.ErrorIs(t, err, failed)
	assert.True(t, done)
	assert.Equal(t, ctrl.Result{}, res)
	assert.Equal(t, []string{controller}, fc.stored(t))
}
