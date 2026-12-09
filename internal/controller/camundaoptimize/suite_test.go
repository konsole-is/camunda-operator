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

package camundaoptimize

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

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/camundacluster"
	"github.com/konsole-is/camunda-operator/internal/controller/camundaplatformconfig"
	"github.com/konsole-is/camunda-operator/internal/controller/managementauthconfig"
	"github.com/konsole-is/camunda-operator/internal/controller/searchconfig"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
	"github.com/konsole-is/camunda-operator/pkg/grace"
	"github.com/konsole-is/camunda-operator/test/envtest"
)

// timeout and interval bound the Eventually polling of every envtest assertion.
const (
	timeout  = envtest.Timeout
	interval = envtest.Interval
)

// testClaimNamespace holds the storage claim Leases of this suite. In a
// cluster this is the namespace of the operator, which always exists, like
// this one.
const testClaimNamespace = "default"

// searchVersion is what the probe of every SearchConfig of the suite answers.
// The suite runs no Elasticsearch, and a cluster waits until its SearchConfig
// reports a version.
const searchVersion = "9.4.10"

var (
	env       *envtest.Env
	ctx       context.Context
	k8sClient client.Client

	// reconciler is the reconciler that the manager runs. A spec calls it
	// directly to read the result of one reconcile.
	reconciler *Reconciler
)

// suiteGracePeriods are longer than any spec, so no condition of the suite
// reaches Degraded or Down.
var suiteGracePeriods = grace.Periods{Workload: time.Hour, Datastore: 2 * time.Hour}

func TestCamundaOptimizeController(t *testing.T) {
	RegisterFailHandler(Fail)

	RunSpecs(t, "CamundaOptimize Controller Suite")
}

var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))

	// The cluster and contract controllers are registered too: the Secret and
	// storage watches of this controller list clusters, SearchConfigs, platform
	// configs, and Management Identity contracts through the indexes that
	// those controllers own.
	env = envtest.Start(func(mgr ctrl.Manager) error {
		if err := (&camundacluster.CamundaClusterReconciler{
			Client:         mgr.GetClient(),
			APIReader:      mgr.GetAPIReader(),
			Scheme:         mgr.GetScheme(),
			ClaimNamespace: testClaimNamespace,
			// The handover spec waits for the cluster to look at the pods of
			// the previous holder again, which happens on this timer.
			RetryInterval: time.Second,
		}).SetupWithManager(mgr); err != nil {
			return err
		}
		if err := (&camundaplatformconfig.CamundaPlatformConfigReconciler{
			Client:    mgr.GetClient(),
			APIReader: mgr.GetAPIReader(),
			Scheme:    mgr.GetScheme(),
		}).SetupWithManager(mgr); err != nil {
			return err
		}
		if err := (&searchconfig.SearchConfigReconciler{
			Client:    mgr.GetClient(),
			APIReader: mgr.GetAPIReader(),
			Scheme:    mgr.GetScheme(),
			Probe:     probeSearch,
		}).SetupWithManager(mgr); err != nil {
			return err
		}
		if err := (&managementauthconfig.ManagementAuthConfigReconciler{
			Client:    mgr.GetClient(),
			APIReader: mgr.GetAPIReader(),
			Scheme:    mgr.GetScheme(),
		}).SetupWithManager(mgr); err != nil {
			return err
		}

		reconciler = &Reconciler{
			Client:         mgr.GetClient(),
			APIReader:      mgr.GetAPIReader(),
			Scheme:         mgr.GetScheme(),
			ClaimNamespace: testClaimNamespace,
			// The handover spec waits for this instance to look at the pods on
			// the backend again, which happens on this timer.
			RetryInterval: time.Second,
			GracePeriods:  suiteGracePeriods,
		}
		return reconciler.SetupWithManager(mgr)
	})

	ctx, k8sClient = env.Ctx, env.Client
})

// probeSearch answers the probe of the SearchConfig controller with
// searchVersion.
func probeSearch(context.Context, *v1.SearchConfig, *esadmin.Client) (string, error) {
	return searchVersion, nil
}

var _ = AfterSuite(func() {
	By("tearing down the test environment")
	Eventually(env.Stop, time.Minute, time.Second).Should(Succeed())
})
