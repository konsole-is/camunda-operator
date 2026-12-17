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
	"sync/atomic"
	"time"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/conformance/echoclass"
)

// The class under test of the self-test, and the controller that serves it.
const (
	echoClass      = "echo"
	echoController = "conformance.camunda.io/echo"
)

// classSelfTestTimeout is each timeout of a class self-test run but Quiet. A
// defect spec waits for it once.
const classSelfTestTimeout = 10 * time.Second

// classSelfTestQuiet is the quiet window of a class self-test run.
const classSelfTestQuiet = 3 * time.Second

// classSelfTestClockGap is the wait before the recovery request of a class
// self-test run. The echoclass controller archives nothing, so a second
// keeps the target in the past.
const classSelfTestClockGap = time.Second

// classSelfTestBucket is the ObjectStorageConfig that the server of each
// class self-test run names.
const classSelfTestBucket = "conformance-bucket"

// sizeAdmissionMessage is the message of the admission policy that refuses
// a server named *-size.
const sizeAdmissionMessage = "the self-test refuses a server named *-size"

var classRunSeq atomic.Int32

var _ = ginkgo.Describe("The echoclass controller", func() {
	ginkgo.It("passes every class check", func() {
		got := runAllClass(classRun(echoclass.Options{}))

		for id, o := range got {
			Expect(o.err).NotTo(HaveOccurred(), "check %s", id)
		}
		Expect(skippedIDs(got)).To(ConsistOf(ClassContractReachable))
		Expect(got).To(HaveLen(len(ClassChecks())))
	})

	ginkgo.It("passes every class check when the restore span ends behind now", func() {
		got := runAllClass(classRun(echoclass.Options{RestoreLag: 3 * time.Second}))

		for id, o := range got {
			Expect(o.err).NotTo(HaveOccurred(), "check %s", id)
		}
	})

	ginkgo.It("fails CLASS-OWN-ONLY when a server of another class gets a status inside the quiet window", func() {
		cfg := classRun(echoclass.Options{Defect: echoclass.DefectServesForeign, ForeignDelay: 2 * time.Second})
		s := newClassSuite(cfg, restCfg, k8sClient)
		_, err := s.waitReady(ctx)
		Expect(err).NotTo(HaveOccurred())
		o, err := s.objects(ctx)
		Expect(err).NotTo(HaveOccurred())
		unserved, err := s.server(ctx, o.unservedServer.Name)
		Expect(err).NotTo(HaveOccurred())
		Expect(unserved.Status).To(Equal(v1.DatabaseServerStatus{}), "the foreign status comes after the window starts")

		Expect(checkClassOwnOnly(ctx, s)).To(MatchError(ContainSubstring("has a status")))
		closeClassRun(s)
	})

	ginkgo.DescribeTable(
		"fails exactly the class check of each defect, names the defect, and leaves no object of the run",
		func(opts echoclass.Options, id CheckID, message string) {
			got := runAllClass(classRun(opts))

			Expect(got[id].err).To(MatchError(ContainSubstring(message)))
			for other, o := range got {
				if other != id {
					Expect(o.err).NotTo(HaveOccurred(), "check %s", other)
				}
			}
		},
		sharedDefectEntries(sharedCheckIDs{
			accepted:        ClassAccepted,
			ownOnly:         ClassOwnOnly,
			serverReady:     ClassServerReady,
			sizeForm:        ClassSizeForm,
			settingsMissing: ClassSettingsMissing,
			contract:        ClassContract,
			contractRename:  ClassContractRename,
			suspend:         ClassSuspend,
			finalizer:       ClassFinalizer,
			deleted:         ClassDelete,
		}),
		ginkgo.Entry(
			"a bucket left out of the restore span",
			echoclass.Options{Defect: echoclass.DefectUnlistedBucket},
			ClassRestoreSpan,
			"status.objectStorageRefs does not hold conformance-bucket",
		),
		ginkgo.Entry(
			"a contract replaced by the answer",
			echoclass.Options{Defect: echoclass.DefectReplacesContract},
			ClassRecovery,
			"spec.recovery",
		),
	)

	ginkgo.It(
		"fails CLASS-SIZE-FORM at once with the message of the API server when admission refuses the server",
		func() {
			cfg := classRun(echoclass.Options{})
			refuseSizeServers(cfg.Namespace)
			s := newClassSuite(cfg, restCfg, k8sClient)

			began := time.Now()
			err := checkClassSizeForm(ctx, s)
			took := time.Since(began)

			Expect(err).To(MatchError(ContainSubstring(sizeAdmissionMessage)))
			Expect(took).To(BeNumerically("<", 5*time.Second))
			closeClassRun(s)
		},
	)
})

// sharedCheckIDs are the IDs of the checks of one class kind that the
// defects of every kind break.
type sharedCheckIDs struct {
	accepted, ownOnly, serverReady, sizeForm, settingsMissing CheckID
	contract, contractRename, suspend, finalizer, deleted     CheckID
}

// sharedDefectEntries are the table entries of the defects of every kind:
// the defect, the check of ids that it fails, and a part of the message.
func sharedDefectEntries(ids sharedCheckIDs) []ginkgo.TableEntry {
	return []ginkgo.TableEntry{
		ginkgo.Entry(
			"Accepted on missing settings",
			echoclass.Options{Defect: echoclass.DefectAcceptsMissingSettings},
			ids.accepted,
			v1.ReasonInvalidParameters,
		),
		ginkgo.Entry(
			"a status on a server of another class, a second after its own server is Ready",
			echoclass.Options{Defect: echoclass.DefectServesForeign, ForeignDelay: time.Second},
			ids.ownOnly,
			"has a status",
		),
		ginkgo.Entry(
			"a stale status.observedGeneration",
			echoclass.Options{Defect: echoclass.DefectStaleGeneration},
			ids.serverReady,
			"observedGeneration",
		),
		ginkgo.Entry(
			"a server without the size form",
			echoclass.Options{Defect: echoclass.DefectIgnoresSizeForm},
			ids.sizeForm,
			v1.ReasonSizeFormMissing,
		),
		ginkgo.Entry(
			"a server with missing settings",
			echoclass.Options{Defect: echoclass.DefectIgnoresMissingSettings},
			ids.settingsMissing,
			v1.ReasonClassNotAccepted,
		),
		ginkgo.Entry(
			"a contract without owner",
			echoclass.Options{Defect: echoclass.DefectContractWithoutOwner},
			ids.contract,
			"owner",
		),
		ginkgo.Entry(
			"an old contract kept",
			echoclass.Options{Defect: echoclass.DefectKeepsOldContract},
			ids.contractRename,
			"still exists",
		),
		ginkgo.Entry(
			"no reason Suspended",
			echoclass.Options{Defect: echoclass.DefectNoSuspendedReason},
			ids.suspend,
			"not Suspended",
		),
		ginkgo.Entry(
			"no class finalizer",
			echoclass.Options{Defect: echoclass.DefectNoClassFinalizer},
			ids.finalizer,
			"the class is gone",
		),
		ginkgo.Entry(
			"a class finalizer removed while its server is still deleted",
			echoclass.Options{Defect: echoclass.DefectReleasesClassEarly, CleanupDelay: 2 * time.Second},
			ids.finalizer,
			"the class is gone while the server still exists",
		),
		ginkgo.Entry(
			"a contract left after the delete",
			echoclass.Options{Defect: echoclass.DefectLeavesContract},
			ids.deleted,
			"-renamed still exists",
		),
	}
}

// installEchoClass creates the settings default of the echoclass controller
// and the classes echo and echo-search that name them.
func installEchoClass() {
	settings := &unstructured.Unstructured{}
	settings.SetGroupVersionKind(echoclass.SettingsGVK)
	settings.SetName("default")
	Expect(k8sClient.Create(ctx, settings)).To(Succeed())

	Expect(k8sClient.Create(ctx, &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: echoClass},
		Spec: v1.DatabaseServerClassSpec{
			Controller: echoController,
			ParametersRef: &v1.ClassParametersRef{
				Group: echoclass.SettingsGVK.Group,
				Kind:  echoclass.SettingsGVK.Kind,
				Name:  "default",
			},
		},
	})).To(Succeed())

	Expect(k8sClient.Create(ctx, &v1.SearchServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: echoSearchClass},
		Spec: v1.SearchServerClassSpec{
			Controller: echoController,
			ParametersRef: &v1.ClassParametersRef{
				Group: echoclass.SettingsGVK.Group,
				Kind:  echoclass.SettingsGVK.Kind,
				Name:  "default",
			},
		},
	})).To(Succeed())
}

// startEchoClass runs an echoclass controller for opts in a manager of its
// own until the spec ends. Every spec runs a controller of the same name.
func startEchoClass(opts echoclass.Options) {
	scheme, err := newScheme()
	Expect(err).NotTo(HaveOccurred())

	mgr, err := ctrl.NewManager(restCfg, ctrl.Options{
		Scheme:     scheme,
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true)},
	})
	Expect(err).NotTo(HaveOccurred())

	c, err := echoclass.New(opts)
	Expect(err).NotTo(HaveOccurred())
	Expect(c.SetupWithManager(mgr)).To(Succeed())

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

// classRun starts an echoclass controller for opts, creates a namespace with
// the bucket of the template, and returns the config of a run against the
// class echo in that namespace.
func classRun(opts echoclass.Options) ClassConfig {
	opts.Controller = echoController
	startEchoClass(opts)

	namespace := fmt.Sprintf("class-run-%d", classRunSeq.Add(1))
	Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}})).To(Succeed())
	Expect(k8sClient.Create(ctx, &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: classSelfTestBucket},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3:   &v1.S3Storage{BucketName: "conformance", Region: "eu-west-1"},
		},
	})).To(Succeed())

	return ClassConfig{
		Class:     echoClass,
		Namespace: namespace,
		Server: v1.DatabaseServerSpec{
			Version: "17",
			Size: &v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{
					CPU:    new(resource.MustParse("100m")),
					Memory: new(resource.MustParse("256Mi")),
				},
			}},
			Storage:       &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			PITR:          &v1.DatabaseServerPITR{RetentionDays: 1},
			BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: classSelfTestBucket},
		},
		SizeForm: SizeFormResources,
		Timeouts: ClassTimeouts{
			Status:   classSelfTestTimeout,
			Ready:    classSelfTestTimeout,
			Recovery: classSelfTestTimeout,
			Suspend:  classSelfTestTimeout,
			Deletion: classSelfTestTimeout,
			Quiet:    classSelfTestQuiet,
		},
		Skip:       []Skip{{ID: ClassContractReachable, Reason: "envtest runs no operator"}},
		RESTConfig: restCfg,
	}
}

// runAllClass runs every class check against cfg, and returns the outcome of
// each. It expects that the cleanup of the run succeeds and leaves no object
// of the run.
func runAllClass(cfg ClassConfig) map[CheckID]outcome {
	return runAllServerClass(cfg, classChecks, func(s *classSuite) { s.clockGap = classSelfTestClockGap })
}

// runAllServerClass runs each check of registry against cfg, after tune
// changes the suite, and returns the outcome of each. It expects that the
// cleanup of the run succeeds and leaves no object of the run.
func runAllServerClass[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	cfg Cfg,
	registry []serverClassCheck[Cfg, S, C, K],
	tune func(*serverClassSuite[Cfg, S, C, K]),
) map[CheckID]outcome {
	steps, err := planClass(cfg, registry)
	Expect(err).NotTo(HaveOccurred())

	s := newServerClassSuite[Cfg, S, C, K](cfg, restCfg, k8sClient)
	tune(s)
	got := make(map[CheckID]outcome, len(steps))
	for _, st := range steps {
		if st.skipReason != "" {
			got[st.check.ID] = outcome{skipped: st.skipReason}
			continue
		}

		err := st.check.run(ctx, s)
		if reason, ok := skipReasonOf(err); ok {
			got[st.check.ID] = outcome{skipped: reason}
			continue
		}
		got[st.check.ID] = outcome{err: err}
	}

	closeServerClassRun(s)

	return got
}

// closeClassRun runs the cleanups of s, and expects that no server, class,
// contract, or Secret of the run is left.
func closeClassRun(s *classSuite) {
	closeServerClassRun(s)
}

// closeServerClassRun runs the cleanups of s, and expects that no server,
// contract, or Secret is left in the namespace of the run, and no class of
// the run.
func closeServerClassRun[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	s *serverClassSuite[Cfg, S, C, K],
) {
	Expect(s.close(ctx)).To(Succeed())

	inRun := client.InNamespace(s.settings.Namespace)
	for _, kind := range []string{s.kind.newServer().GetKind(), s.kind.newContract().GetKind()} {
		Expect(listOf(kind, inRun)).To(BeEmpty(), "the %ss of the run", kind)
	}

	var secrets corev1.SecretList
	Expect(k8sClient.List(ctx, &secrets, inRun)).To(Succeed())
	Expect(secrets.Items).To(BeEmpty())

	if s.prepared != nil && s.prepared.run != "" {
		classes := listOf(s.kind.newClass().GetKind(), client.MatchingLabels{labelClassRun: s.prepared.run})
		Expect(classes).To(BeEmpty())
	}
}

// listOf lists the objects of the kind called kind in the group of the api
// module (core.camunda.io/v1).
func listOf(kind string, opts ...client.ListOption) []unstructured.Unstructured {
	var list unstructured.UnstructuredList
	list.SetGroupVersionKind(v1.GroupVersion.WithKind(kind + "List"))
	Expect(k8sClient.List(ctx, &list, opts...)).To(Succeed())

	return list.Items
}

// refuseSizeServers installs an admission policy that refuses each server
// named *-size in namespace, and waits until it acts.
func refuseSizeServers(namespace string) {
	policy := &admissionregistrationv1.ValidatingAdmissionPolicy{
		ObjectMeta: metav1.ObjectMeta{Name: namespace + "-refuse-size"},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicySpec{
			FailurePolicy: new(admissionregistrationv1.Fail),
			MatchConstraints: &admissionregistrationv1.MatchResources{
				ResourceRules: []admissionregistrationv1.NamedRuleWithOperations{{
					RuleWithOperations: admissionregistrationv1.RuleWithOperations{
						Operations: []admissionregistrationv1.OperationType{admissionregistrationv1.Create},
						Rule: admissionregistrationv1.Rule{
							APIGroups:   []string{v1.GroupVersion.Group},
							APIVersions: []string{v1.GroupVersion.Version},
							Resources:   []string{"databaseservers"},
						},
					},
				}},
			},
			Validations: []admissionregistrationv1.Validation{{
				Expression: "!object.metadata.name.endsWith('-size')",
				Message:    sizeAdmissionMessage,
			}},
		},
	}
	binding := &admissionregistrationv1.ValidatingAdmissionPolicyBinding{
		ObjectMeta: metav1.ObjectMeta{Name: policy.Name},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicyBindingSpec{
			PolicyName:        policy.Name,
			ValidationActions: []admissionregistrationv1.ValidationAction{admissionregistrationv1.Deny},
			MatchResources: &admissionregistrationv1.MatchResources{
				NamespaceSelector: &metav1.LabelSelector{
					MatchLabels: map[string]string{corev1.LabelMetadataName: namespace},
				},
			},
		},
	}
	Expect(k8sClient.Create(ctx, policy)).To(Succeed())
	Expect(k8sClient.Create(ctx, binding)).To(Succeed())
	ginkgo.DeferCleanup(func() {
		Expect(k8sClient.Delete(ctx, binding)).To(Succeed())
		Expect(k8sClient.Delete(ctx, policy)).To(Succeed())
	})

	// The policy acts a short time after it is created.
	probe := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "probe-size"},
		Spec: v1.DatabaseServerSpec{
			Class:                echoClass,
			Version:              "17",
			DatabaseServerConfig: "probe-size",
		},
	}
	Eventually(func() error {
		return k8sClient.Create(ctx, probe.DeepCopy(), client.DryRunAll)
	}, time.Minute).Should(MatchError(ContainSubstring(sizeAdmissionMessage)))
}
