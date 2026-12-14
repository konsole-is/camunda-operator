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

package eckserver

import (
	"context"
	"sync"
	"testing"
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	ocm "github.com/sourcehawk/go-crd-condition-metrics/pkg/crd-condition-metrics"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/eckclass"
	"github.com/konsole-is/camunda-operator/internal/observability"
	"github.com/konsole-is/camunda-operator/pkg/esadmin/esadmintest"
	"github.com/konsole-is/camunda-operator/pkg/grace"
	"github.com/konsole-is/camunda-operator/test/envtest"
)

// timeout and interval bound the Eventually polling of every envtest assertion.
const (
	timeout  = envtest.Timeout
	interval = envtest.Interval
)

var (
	env       *envtest.Env
	ctx       context.Context
	k8sClient client.Client
	// cachedClient reads through the cache of the manager, the one that the
	// reconciler reads, so a spec can wait until the reconciler sees a write.
	cachedClient client.Client

	// reconciler is the reconciler that the manager runs. A spec calls it
	// directly to read the result of one reconcile.
	reconciler *Reconciler

	// series records the owners that the reconciler recorded a condition
	// series for.
	series *seriesRecorder

	// absentElasticsearch runs the step of a spec inside the reconcile that
	// reads an ECK resource as absent, before that reconcile applies it.
	absentElasticsearch = &onAbsentElasticsearch{steps: map[client.ObjectKey]func(){}}

	// elasticsearch fakes the admin API of every server of the suite. A
	// repository name holds the namespace and the name of its server, so one
	// fake serves them all.
	elasticsearch *esadmintest.Server
)

// suiteGracePeriods are longer than any spec, so no condition of the suite
// reaches Degraded or Down. The two periods differ, so a spec can tell which
// one a requeue comes from.
var suiteGracePeriods = grace.Periods{Workload: time.Hour, Datastore: 2 * time.Hour}

// seriesRecorder is the metrics recorder of the operator, with a record of
// each owner that it got a condition series for.
type seriesRecorder struct {
	component.MetricsRecorder

	mu     sync.Mutex
	owners map[types.NamespacedName]bool
}

// RecordConditionFor records the owner and passes the series on.
func (s *seriesRecorder) RecordConditionFor(
	kind string,
	object ocm.ObjectLike,
	conditionType, conditionStatus, conditionReason string,
	lastTransitionTime time.Time,
	extraLabelValues ...string,
) {
	s.mu.Lock()
	s.owners[types.NamespacedName{Namespace: object.GetNamespace(), Name: object.GetName()}] = true
	s.mu.Unlock()

	s.MetricsRecorder.RecordConditionFor(
		kind, object, conditionType, conditionStatus, conditionReason, lastTransitionTime, extraLabelValues...,
	)
}

// recorded reports whether a condition series names the owner at key.
func (s *seriesRecorder) recorded(key types.NamespacedName) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.owners[key]
}

func TestSearchServerController(t *testing.T) {
	RegisterFailHandler(Fail)

	RunSpecs(t, "ECK Server Controller Suite")
}

var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))

	// TLS with a self-signed certificate, as ECK serves Elasticsearch. The
	// specs hand its CA to the reconciler through the fake ECK Secret, so the
	// CA path of the admin client runs as in production.
	elasticsearch = esadmintest.NewTLS()

	env = envtest.Start(func(mgr ctrl.Manager) error {
		series = &seriesRecorder{
			MetricsRecorder: observability.Recorder(controllerName),
			owners:          map[types.NamespacedName]bool{},
		}
		cachedClient = mgr.GetClient()
		reconciler = &Reconciler{
			Client:       cachedClient,
			APIReader:    absentElasticsearch.wrap(mgr.GetAPIReader()),
			Scheme:       mgr.GetScheme(),
			Metrics:      series,
			GracePeriods: suiteGracePeriods,
			EndpointFor:  func(*v1.SearchServer) string { return elasticsearch.URL() },
			// Short, so a failed registration runs again inside the timeout
			// of a spec.
			RetryInterval: 500 * time.Millisecond,
		}
		return reconciler.SetupWithManager(mgr)
	})

	ctx, k8sClient = env.Ctx, env.Client

	// Each server of the specs names the shipped class, unless a spec names a
	// class of its own.
	Expect(eckclass.NewShipped(k8sClient).Apply(ctx)).To(Succeed())
})

var _ = AfterSuite(func() {
	By("tearing down the test environment")
	elasticsearch.Close()
	Eventually(env.Stop, time.Minute, time.Second).Should(Succeed())
})

// onAbsentElasticsearch lets a spec play another writer at a known point of a
// reconcile: a step registered for an ECK resource runs once, right after
// the live read of the reconciler finds that resource absent. The reconciler
// then applies the components over what the step wrote.
type onAbsentElasticsearch struct {
	mu    sync.Mutex
	steps map[client.ObjectKey]func()
}

// once registers step for the ECK resource of key.
func (o *onAbsentElasticsearch) once(key client.ObjectKey, step func()) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.steps[key] = step
}

func (o *onAbsentElasticsearch) wrap(reader client.Reader) client.Reader {
	return &absentElasticsearchReader{Reader: reader, steps: o}
}

type absentElasticsearchReader struct {
	client.Reader
	steps *onAbsentElasticsearch
}

func (r *absentElasticsearchReader) Get(
	ctx context.Context,
	key client.ObjectKey,
	obj client.Object,
	opts ...client.GetOption,
) error {
	err := r.Reader.Get(ctx, key, obj, opts...)
	if _, ok := obj.(*esv1.Elasticsearch); !ok || !apierrors.IsNotFound(err) {
		return err
	}

	r.steps.mu.Lock()
	step := r.steps.steps[key]
	delete(r.steps.steps, key)
	r.steps.mu.Unlock()
	if step != nil {
		step()
	}

	return err
}
