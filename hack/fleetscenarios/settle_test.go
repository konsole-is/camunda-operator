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

package main

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/konsole-is/camunda-operator/test/envtest"
)

func TestSettle(t *testing.T) {
	plane, err := envtest.ControlPlane(envtest.Options{})
	require.NoError(t, err)
	cfg, err := envtest.StartControlPlane(plane)
	require.NoError(t, err)
	t.Cleanup(func() { _ = plane.Stop() })

	ctx := t.Context()
	c, err := client.New(cfg, client.Options{})
	require.NoError(t, err)
	sc, err := newScope(ctx, cfg)
	require.NoError(t, err)
	require.NoError(t, c.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "fight"}}))
	sc.add("fight")
	sim := newSimulator(c)
	sim.watch("fight")
	before, _, err := controllerActivity()
	require.NoError(t, err)

	t.Run("returns once the scenario is quiet", func(t *testing.T) {
		start := time.Now()
		require.NoError(t, settle(ctx, sim, sc, 10*time.Second, before))
		assert.Less(t, time.Since(start), 10*time.Second)
	})

	// On a loaded machine a read of the full scope took more than 3 seconds.
	// A quiet scenario must settle after the first read and one tick.
	t.Run("returns after one slow tick once the scenario is quiet", func(t *testing.T) {
		slow := rest.CopyConfig(cfg)
		slow.WrapTransport = func(rt http.RoundTripper) http.RoundTripper {
			return delayed{next: rt, delay: 2500 * time.Millisecond}
		}
		slowClient, err := dynamic.NewForConfig(slow)
		require.NoError(t, err)
		// One request for each read: the Namespace alone.
		namespace := &scope{client: slowClient, observed: sc.observed, namespaces: []string{"fight"}}

		require.NoError(t, settle(ctx, sim, namespace, 6500*time.Millisecond, before))
	})

	t.Run("fails within its timeout and names an object that keeps changing", func(t *testing.T) {
		flapping := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "fight", Name: "flapping"}}
		require.NoError(t, c.Create(ctx, flapping))
		writerCtx, stop := context.WithCancel(ctx)
		defer stop()
		go keepChanging(writerCtx, c, flapping)

		// settle names an object only after a tick read the whole scope. A
		// tick of the full scope sends about 80 requests, and on a loaded
		// machine it took more than the timeout.
		configMaps := &scope{
			client:     sc.client,
			namespaced: []schema.GroupVersionResource{{Version: "v1", Resource: "configmaps"}},
			observed:   sc.observed,
			namespaces: []string{"fight"},
		}

		const timeout = 3 * time.Second
		start := time.Now()
		err := settle(ctx, sim, configMaps, timeout, before)
		require.Error(t, err)
		assert.ErrorContains(t, err, "ConfigMap fight/flapping")
		assert.Less(t, time.Since(start), timeout+time.Second)
	})

	t.Run("fails within its timeout when one request is slower than the timeout", func(t *testing.T) {
		slow := rest.CopyConfig(cfg)
		slow.WrapTransport = func(rt http.RoundTripper) http.RoundTripper {
			return delayed{next: rt, delay: 5 * time.Second}
		}
		// The discovery of the REST mapper takes no context, so it goes
		// through the client of c.
		slowClient, err := client.New(slow, client.Options{Mapper: c.RESTMapper()})
		require.NoError(t, err)
		slowSim := newSimulator(slowClient)
		slowSim.watch("fight")

		const timeout = time.Second
		start := time.Now()
		err = settle(ctx, slowSim, sc, timeout, before)
		require.Error(t, err)
		assert.EqualError(t, err, "the scenario did not settle within 1s: no tick read the whole scenario")
		assert.Less(t, time.Since(start), timeout+time.Second)
	})

	t.Run("fails with its timeout error when the client rate limiter would wait past it", func(t *testing.T) {
		throttled := rest.CopyConfig(cfg)
		throttled.QPS, throttled.Burst = 0.1, 1
		throttledClient, err := client.New(throttled, client.Options{Mapper: c.RESTMapper()})
		require.NoError(t, err)
		throttledSim := newSimulator(throttledClient)
		throttledSim.watch("fight")

		const timeout = time.Second
		start := time.Now()
		err = settle(ctx, throttledSim, sc, timeout, before)
		require.Error(t, err)
		assert.ErrorContains(t, err, "did not settle within 1s")
		assert.Less(t, time.Since(start), timeout+time.Second)
	})

	t.Run("names the last write of the simulator that lost a race", func(t *testing.T) {
		labels := map[string]string{"app": "racing"}
		racing := &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Namespace: "fight", Name: "racing"},
			Spec: appsv1.DeploymentSpec{
				Selector: &metav1.LabelSelector{MatchLabels: labels},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: labels},
					Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "app:1"}}},
				},
			},
		}
		require.NoError(t, c.Create(ctx, racing))
		t.Cleanup(func() { _ = c.Delete(context.Background(), racing) })

		// Each status write of the Deployment loses, as against a controller
		// that never agrees with the simulator.
		watching, err := client.NewWithWatch(cfg, client.Options{Mapper: c.RESTMapper()})
		require.NoError(t, err)
		losing := interceptor.NewClient(watching, interceptor.Funcs{
			SubResourceUpdate: func(
				ctx context.Context,
				c client.Client,
				subResource string,
				obj client.Object,
				opts ...client.SubResourceUpdateOption,
			) error {
				if _, ok := obj.(*appsv1.Deployment); ok {
					return apierrors.NewConflict(
						schema.GroupResource{Group: "apps", Resource: "deployments"}, obj.GetName(), nil,
					)
				}
				return c.SubResource(subResource).Update(ctx, obj, opts...)
			},
		})
		losingSim := newSimulator(losing)
		losingSim.watch("fight")
		deployments := &scope{
			client:     sc.client,
			namespaced: []schema.GroupVersionResource{{Group: "apps", Version: "v1", Resource: "deployments"}},
			observed:   sc.observed,
			namespaces: []string{"fight"},
		}

		err = settle(ctx, losingSim, deployments, 3*time.Second, before)
		require.Error(t, err)
		assert.ErrorContains(
			t,
			err,
			"the last write of the simulator that lost a race: simulating Deployment fight/racing: writing the status: "+
				`Operation cannot be fulfilled on deployments.apps "racing"`,
		)
	})
}

// delayed holds each request for delay before it sends it, or until the
// context of the request ends.
type delayed struct {
	next  http.RoundTripper
	delay time.Duration
}

func (d delayed) RoundTrip(req *http.Request) (*http.Response, error) {
	select {
	case <-req.Context().Done():
		return nil, req.Context().Err()
	case <-time.After(d.delay):
	}
	return d.next.RoundTrip(req)
}

// keepChanging writes a new label value on obj every 100 ms until ctx ends,
// like two writers that fight over one field.
func keepChanging(ctx context.Context, c client.Client, obj *corev1.ConfigMap) {
	for i := 0; ; i++ {
		var latest corev1.ConfigMap
		if err := c.Get(ctx, client.ObjectKeyFromObject(obj), &latest); err == nil {
			latest.Labels = map[string]string{"round": strconv.Itoa(i)}
			_ = c.Update(ctx, &latest)
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func TestRoseIgnoresACounterThatAControllerAddsAtZero(t *testing.T) {
	before := map[string]float64{"database success": 2}
	after := map[string]float64{"database success": 2, "camundacluster error": 0, "camundacluster success": 1}

	assert.Equal(t, []string{"camundacluster success"}, rose(before, after))
}

func TestUpdateRetryingKeepsAControllerWhoseLastReconcileFailed(t *testing.T) {
	retrying := map[string]bool{}

	updateRetrying(retrying, []string{"camundacluster error", "database success"})
	assert.Equal(t, map[string]bool{"camundacluster": true}, retrying, "an error leaves a retry queued")

	updateRetrying(retrying, []string{"database requeue_after"})
	assert.Equal(t, map[string]bool{"camundacluster": true}, retrying, "another controller does not clear it")

	updateRetrying(retrying, []string{"camundacluster error", "camundacluster success"})
	assert.Equal(t, map[string]bool{"camundacluster": true}, retrying, "a success can be of another object")

	updateRetrying(retrying, []string{"camundacluster success"})
	assert.Empty(t, retrying, "a later success clears it")

	updateRetrying(retrying, []string{"database requeue"})
	assert.Equal(t, map[string]bool{"database": true}, retrying, "a requeue without a delay leaves a retry queued")

	mixed := map[string]bool{}
	updateRetrying(mixed, []string{"logicalbackupelasticsearch error", "logicalbackupelasticsearch success"})
	assert.Equal(t, map[string]bool{"logicalbackupelasticsearch": true}, mixed, "a first tick with both results")
}

func TestSettleTimeoutIsOneMinute(t *testing.T) {
	assert.Equal(t, time.Minute, settleTimeout, "the issue bounds a settle at 60 seconds")
}
