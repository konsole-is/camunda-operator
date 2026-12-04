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

package logicalbackuprdbms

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

	"github.com/konsole-is/camunda-operator/pkg/camundaadmin/camundaadmintest"
	"github.com/konsole-is/camunda-operator/test/envtest"
)

// timeout and interval bound the Eventually polling of every envtest assertion.
const (
	timeout  = envtest.Timeout
	interval = envtest.Interval
)

var (
	env           *envtest.Env
	ctx           context.Context
	k8sClient     client.Client
	managementAPI *camundaadmintest.Server
	reconciler    *LogicalBackupRDBMSReconciler
)

func TestLogicalBackupRDBMSController(t *testing.T) {
	RegisterFailHandler(Fail)

	RunSpecs(t, "LogicalBackupRDBMS Controller Suite")
}

// The CamundaCluster and DatabaseBackup controllers are deliberately absent.
// The specs publish the management binding and the status of the
// DatabaseBackup themselves, so the suite tests the backup controller against
// the contract, not the producer.
var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))

	managementAPI = camundaadmintest.New()

	env = envtest.Start(func(mgr ctrl.Manager) error {
		reconciler = &LogicalBackupRDBMSReconciler{
			Client:    mgr.GetClient(),
			APIReader: mgr.GetAPIReader(),
			Scheme:    mgr.GetScheme(),
		}

		return reconciler.SetupWithManager(mgr, Options{
			RetryInterval: time.Second,
			// Small graces, so the specs that outwait them stay fast. The
			// windows that the specs assert within must stay well inside these.
			// The grace must exceed the settle budget of the harness: a
			// hand-staged status waits 2 s per pass, and a spec can hold
			// for 2 s more before it recovers the dependency.
			MidRunGrace:       8 * time.Second,
			RegistrationGrace: 4 * time.Second,
		})
	})

	ctx, k8sClient = env.Ctx, env.Client
})

var _ = AfterSuite(func() {
	By("tearing down the test environment")
	managementAPI.Close()
	Eventually(env.Stop, time.Minute, time.Second).Should(Succeed())
})
