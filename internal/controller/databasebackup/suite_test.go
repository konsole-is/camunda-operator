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

package databasebackup

import (
	"context"
	"sync"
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

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/test/envtest"
)

// timeout and interval bound the Eventually polling of every envtest assertion.
const (
	timeout  = envtest.Timeout
	interval = envtest.Interval
)

// claimNamespace holds the writer Leases that the specs register.
const claimNamespace = "camunda-operator-claims"

// midRunGrace is the grace of the suite. The specs that outwait it stay
// fast, and the windows that they assert within stay well inside it.
const midRunGrace = 8 * time.Second

var (
	env       *envtest.Env
	ctx       context.Context
	k8sClient client.Client
	bucket    *fakeBucket
)

// fakeBucket records the deletes of the finalizer. It stands in for the
// bucket.
type fakeBucket struct {
	mu      sync.Mutex
	deleted []string
}

func (b *fakeBucket) Delete(_ context.Context, key string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.deleted = append(b.deleted, key)

	return nil
}

func (b *fakeBucket) Close() {}

func (b *fakeBucket) Deleted() []string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return append([]string(nil), b.deleted...)
}

func TestDatabaseBackupController(t *testing.T) {
	RegisterFailHandler(Fail)

	RunSpecs(t, "DatabaseBackup Controller Suite")
}

// No controller of a contract runs. The specs publish the probed version of
// the server themselves, so the suite tests the backup controller against the
// contracts, not their producers.
var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))

	bucket = &fakeBucket{}

	env = envtest.Start(func(mgr ctrl.Manager) error {
		return New(mgr.GetClient(), mgr.GetAPIReader(), mgr.GetScheme(), Options{
			CLIImage:       "ghcr.io/konsole-is/camunda-operator-cli:test",
			ClaimNamespace: claimNamespace,
			RetryInterval:  time.Second,
			MidRunGrace:    midRunGrace,
			OpenBucket: func(
				context.Context, *v1.ObjectStorageConfig, *objectstore.Credentials,
			) (ArtifactBucket, error) {
				return bucket, nil
			},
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
