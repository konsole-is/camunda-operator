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

package elasticsearchcluster

import (
	"context"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/konsole-is/camunda-operator/pkg/esadmin/esadmintest"
	"github.com/konsole-is/camunda-operator/pkg/grace"
	"github.com/konsole-is/camunda-operator/test/envtest"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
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

	// elasticsearch fakes the admin surface of every cluster in the suite.
	// Repository names are cluster names, and cluster names are unique, so
	// one fake serves them all.
	elasticsearch *esadmintest.Server

	// reconciler is the reconciler that the manager runs. A spec calls it
	// directly to read the result of one reconcile.
	reconciler *ElasticsearchClusterReconciler
)

// suiteGracePeriods are longer than any spec, so no condition of the suite
// reaches Degraded or Down. The two periods differ, so a spec can tell which
// one a requeue comes from.
var suiteGracePeriods = grace.Periods{Workload: time.Hour, Datastore: 2 * time.Hour}

func TestElasticsearchClusterController(t *testing.T) {
	RegisterFailHandler(Fail)

	RunSpecs(t, "ElasticsearchCluster Controller Suite")
}

var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))

	// TLS with a self-signed certificate, the way ECK serves Elasticsearch;
	// the tests hand its CA to the reconciler through the fake ECK Secret, so
	// the CA path of the admin client runs exactly as in production.
	elasticsearch = esadmintest.NewTLS()

	env = envtest.Start(func(mgr ctrl.Manager) error {
		reconciler = &ElasticsearchClusterReconciler{
			Client:      mgr.GetClient(),
			APIReader:   mgr.GetAPIReader(),
			Scheme:      mgr.GetScheme(),
			EndpointFor: func(*providersv1.ElasticsearchCluster) string { return elasticsearch.URL() },
			// Short, so the tests exercise the unwatched-dependency requeue
			// (ECK Secrets, foreign ServiceAccounts) inside their timeout.
			RetryInterval: 500 * time.Millisecond,
			GracePeriods:  suiteGracePeriods,
		}
		return reconciler.SetupWithManager(mgr)
	})

	ctx, k8sClient = env.Ctx, env.Client
})

var _ = AfterSuite(func() {
	By("tearing down the test environment")
	elasticsearch.Close()
	Eventually(env.Stop, time.Minute, time.Second).Should(Succeed())
})
