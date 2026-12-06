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

package databaserestore

import (
	"context"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/konsole-is/camunda-operator/test/envtest"
)

// timeout and interval bound the Eventually polling of every envtest assertion.
const (
	timeout  = envtest.Timeout
	interval = envtest.Interval
)

// claimNamespace holds the writer Leases of the suite.
const claimNamespace = "camunda-operator-claims"

// midRunGrace is the grace of the suite. The specs that outwait it stay
// fast, and the windows that they assert within stay well inside it.
const midRunGrace = 8 * time.Second

var (
	env       *envtest.Env
	ctx       context.Context
	k8sClient client.Client
)

func TestDatabaseRestoreController(t *testing.T) {
	RegisterFailHandler(Fail)

	RunSpecs(t, "DatabaseRestore Controller Suite")
}

// Only the restore controller runs. The specs write the status of each
// DatabaseBackup and DatabaseServerConfig themselves, so the suite tests the
// restore against the contracts, not their producers.
var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))

	env = envtest.Start(func(mgr ctrl.Manager) error {
		return New(mgr.GetClient(), mgr.GetAPIReader(), mgr.GetScheme(), Options{
			CLIImage:       "ghcr.io/konsole-is/camunda-operator-cli:test",
			ClaimNamespace: claimNamespace,
			PollInterval:   time.Second,
			RetryInterval:  time.Second,
			MidRunGrace:    midRunGrace,
		}).SetupWithManager(mgr)
	})

	ctx, k8sClient = env.Ctx, env.Client
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: claimNamespace},
	})).To(Succeed())
})

var _ = AfterSuite(func() {
	By("tearing down the test environment")
	Eventually(env.Stop, time.Minute, time.Second).Should(Succeed())
})
