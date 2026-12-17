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

package conformance

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/conformance/echoclass"
)

// echoSearchClass is the search class under test of the self-test.
const echoSearchClass = "echo-search"

var _ = ginkgo.Describe("The echoclass controller of a search class", func() {
	ginkgo.It("passes every search class check", func() {
		got := runAllSearchClass(searchClassRun(echoclass.Options{}))

		for id, o := range got {
			Expect(o.err).NotTo(HaveOccurred(), "check %s", id)
		}
		Expect(skippedIDs(got)).To(ConsistOf(SearchClassContractReachable))
		Expect(got).To(HaveLen(len(SearchClassChecks())))
	})

	ginkgo.It("skips SEARCH-CLASS-SNAPSHOT-REPOSITORY for a template without backupStorage", func() {
		cfg := searchClassRun(echoclass.Options{})
		cfg.Server.BackupStorage = nil

		got := runAllSearchClass(cfg)

		Expect(got[SearchClassSnapshotRepository].skipped).To(Equal("the template sets no backupStorage"))
		for id, o := range got {
			Expect(o.err).NotTo(HaveOccurred(), "check %s", id)
		}
	})

	ginkgo.DescribeTable(
		"fails exactly the search check of each defect, names the defect, and leaves no object of the run",
		func(opts echoclass.Options, id CheckID, message string) {
			got := runAllSearchClass(searchClassRun(opts))

			Expect(got[id].err).To(MatchError(ContainSubstring(message)))
			for other, o := range got {
				if other != id {
					Expect(o.err).NotTo(HaveOccurred(), "check %s", other)
				}
			}
		},
		sharedDefectEntries(sharedCheckIDs{
			accepted:        SearchClassAccepted,
			ownOnly:         SearchClassOwnOnly,
			serverReady:     SearchClassServerReady,
			sizeForm:        SearchClassSizeForm,
			settingsMissing: SearchClassSettingsMissing,
			contract:        SearchClassContract,
			contractRename:  SearchClassContractRename,
			suspend:         SearchClassSuspend,
			finalizer:       SearchClassFinalizer,
			deleted:         SearchClassDelete,
		}),
		ginkgo.Entry(
			"a repository name published without the registration",
			echoclass.Options{Defect: echoclass.DefectUnregisteredRepository},
			SearchClassSnapshotRepository,
			"with the reason Missing",
		),
		ginkgo.Entry(
			"a repository without the namespace",
			echoclass.Options{Defect: echoclass.DefectRepositoryWithoutNamespace},
			SearchClassSnapshotRepository,
			"and the repository of the server is",
		),
	)
})

// repositorySet holds the names of the snapshot repositories that the
// echoclass controller of a search class registered.
type repositorySet struct {
	names sync.Map
}

func (r *repositorySet) register(_ context.Context, name string) error {
	r.names.Store(name, true)
	return nil
}

func (r *repositorySet) has(name string) bool {
	_, ok := r.names.Load(name)
	return ok
}

// startRepositoryProbe runs the controller selftest-repository-probe in a
// manager of its own until the spec ends. It stands in for the probe of the
// operator, which envtest does not run: it writes SnapshotRepositoryReady on
// each SearchConfig with spec.snapshotRepository, True when set holds the
// name and False with the reason Missing when it does not. It removes the
// condition when the field is empty.
func startRepositoryProbe(set *repositorySet) {
	scheme, err := newScheme()
	Expect(err).NotTo(HaveOccurred())

	mgr, err := ctrl.NewManager(restCfg, ctrl.Options{
		Scheme:     scheme,
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true)},
	})
	Expect(err).NotTo(HaveOccurred())

	c := mgr.GetClient()
	probe := reconcile.Func(func(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
		var contract v1.SearchConfig
		if err := c.Get(ctx, req.NamespacedName, &contract); err != nil {
			return reconcile.Result{}, client.IgnoreNotFound(err)
		}

		conditions := &contract.Status.Conditions
		changed := false
		if name := contract.Spec.SnapshotRepository; name == "" {
			changed = meta.RemoveStatusCondition(conditions, v1.ConditionSnapshotRepositoryReady)
		} else {
			condition := metav1.Condition{
				Type:               v1.ConditionSnapshotRepositoryReady,
				Status:             metav1.ConditionTrue,
				Reason:             v1.ReasonSnapshotRepositoryRegistered,
				Message:            fmt.Sprintf("The repository %s is registered", name),
				ObservedGeneration: contract.Generation,
			}
			if !set.has(name) {
				condition.Status = metav1.ConditionFalse
				condition.Reason = v1.ReasonSnapshotRepositoryMissing
				condition.Message = fmt.Sprintf("The engine has no repository %s", name)
			}
			changed = meta.SetStatusCondition(conditions, condition)
		}

		if !changed {
			return reconcile.Result{}, nil
		}

		err := c.Status().Update(ctx, &contract)
		if apierrors.IsConflict(err) {
			return reconcile.Result{RequeueAfter: 250 * time.Millisecond}, nil
		}

		return reconcile.Result{}, err
	})
	Expect(ctrl.NewControllerManagedBy(mgr).
		Named("selftest-repository-probe").
		For(&v1.SearchConfig{}).
		Complete(probe)).To(Succeed())

	mgrCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer ginkgo.GinkgoRecover()
		defer close(done)
		Expect(mgr.Start(mgrCtx)).To(Succeed())
	}()

	ginkgo.DeferCleanup(func() {
		stop()
		Eventually(done, time.Minute).Should(BeClosed())
	})
}

// searchClassRun starts an echoclass controller of a search class for opts
// and the repository probe, creates a namespace with the bucket of the
// template, and returns the config of a run against the class echo-search in
// that namespace.
func searchClassRun(opts echoclass.Options) SearchClassConfig {
	set := &repositorySet{}
	opts.Kind = echoclass.KindSearch
	opts.RegisterRepository = set.register
	opts.Controller = echoController
	startEchoClass(opts)
	startRepositoryProbe(set)

	namespace := fmt.Sprintf("search-class-run-%d", classRunSeq.Add(1))
	Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}})).To(Succeed())
	Expect(k8sClient.Create(ctx, &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: classSelfTestBucket},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3:   &v1.S3Storage{BucketName: "conformance", Region: "eu-west-1"},
		},
	})).To(Succeed())

	return SearchClassConfig{
		Class:     echoSearchClass,
		Namespace: namespace,
		Server: v1.SearchServerSpec{
			Engine:  v1.SearchEngineElasticsearch,
			Version: "9.2.4",
			Size: &v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{
					CPU:    new(resource.MustParse("100m")),
					Memory: new(resource.MustParse("256Mi")),
				},
			}},
			Storage:       &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: classSelfTestBucket},
		},
		SizeForm: SizeFormResources,
		Timeouts: ClassTimeouts{
			Status:   classSelfTestTimeout,
			Ready:    classSelfTestTimeout,
			Suspend:  classSelfTestTimeout,
			Deletion: classSelfTestTimeout,
			Quiet:    classSelfTestQuiet,
		},
		Skip:       []Skip{{ID: SearchClassContractReachable, Reason: "envtest runs no operator"}},
		RESTConfig: restCfg,
	}
}

// runAllSearchClass runs every search class check against cfg, and returns
// the outcome of each. It expects that the cleanup of the run succeeds and
// leaves no object of the run.
func runAllSearchClass(cfg SearchClassConfig) map[CheckID]outcome {
	return runAllServerClass(cfg, searchClassChecks, func(*searchClassSuite) {})
}
