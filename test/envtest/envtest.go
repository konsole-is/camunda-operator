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

// Package envtest boots the envtest control plane that the controller suites
// share. Each controller package owns its own Ginkgo suite. This package owns
// the bootstrap that is common to all suites: CRD loading, scheme
// registration, and a running manager. A suite then only declares which
// reconcilers it exercises.
package envtest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"time"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	crenvtest "sigs.k8s.io/controller-runtime/pkg/envtest"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/konsole-is/camunda-operator/internal/manager"
	"github.com/konsole-is/camunda-operator/test/utils"
)

// Timeout and Interval bound the Eventually polling of every envtest assertion.
const (
	Timeout  = 10 * time.Second
	Interval = 250 * time.Millisecond
)

// Env is a running envtest control plane with a manager started against it.
// Stop stops the manager and tears the control plane down.
type Env struct {
	// Ctx is the context that every spec must use for API calls. Stop cancels
	// it, so in-flight work unwinds with the suite.
	Ctx context.Context
	// Cfg is the client configuration of the control plane.
	Cfg *rest.Config
	// Client reads and writes against the control plane. It bypasses the cache
	// of the manager.
	Client client.Client

	cancel  context.CancelFunc
	control *crenvtest.Environment
}

// Options tunes the control plane that StartWith boots.
type Options struct {
	// WithoutECK leaves the ECK CRDs out of the control plane, so a suite
	// can show what the operator does on a cluster that does not serve them.
	WithoutECK bool
	// WithoutKeycloak leaves the Keycloak Operator CRD out of the control
	// plane, so a suite can show what the operator does on a cluster where
	// the Keycloak Operator is not installed.
	WithoutKeycloak bool
	// WithoutCNPG leaves the CloudNativePG and Barman Cloud CRDs out of the
	// control plane, so a suite can show what the operator does on a cluster
	// where CloudNativePG is not installed.
	WithoutCNPG bool
	// WithoutBarmanPlugin leaves the Barman Cloud CRD out of the control
	// plane and keeps the CloudNativePG ones, so a suite can show what the
	// operator does on a cluster that runs CloudNativePG without the archive
	// plugin.
	WithoutBarmanPlugin bool
}

// Start boots a control plane that carries the CRDs of the operator, of ECK,
// of the Keycloak Operator, of CloudNativePG, and of the Barman Cloud plugin,
// registers the reconcilers of the caller through register, and starts the
// manager in the background. register runs before the manager starts and must
// not block.
//
// Start asserts through Gomega. Call it from a Ginkgo node that has a fail
// handler installed, normally BeforeSuite. When a step fails, Start stops the
// control plane before the node fails, so the suite has nothing to stop.
func Start(register func(mgr ctrl.Manager) error) *Env {
	ginkgo.GinkgoHelper()

	return StartWith(Options{}, register)
}

// StartWith is Start with options.
func StartWith(opts Options, register func(mgr ctrl.Manager) error) *Env {
	ginkgo.GinkgoHelper()

	gomega.Expect(manager.AddToScheme(scheme.Scheme)).To(gomega.Succeed())

	control, err := ControlPlane(opts)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())

	ginkgo.By("bootstrapping test environment")
	cfg, err := StartControlPlane(control)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())

	// A failed expectation below panics before the suite has an Env to stop.
	started := false
	defer func() {
		if started {
			return
		}
		if err := control.Stop(); err != nil {
			_, _ = fmt.Fprintf(ginkgo.GinkgoWriter, "stopping the control plane: %v\n", err)
		}
	}()

	gomega.Expect(cfg).NotTo(gomega.BeNil())

	apiClient, err := client.New(cfg, client.Options{Scheme: scheme.Scheme})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(apiClient).NotTo(gomega.BeNil())

	ginkgo.By("starting the manager with the suite's controllers")
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme: scheme.Scheme,
		// The suites read through the scoped informers of the operator. An
		// informer that hides a fixture of a suite hides the same object in
		// production.
		Cache:   manager.CacheOptions(),
		Metrics: metricsserver.Options{BindAddress: "0"},
	})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(register(mgr)).To(gomega.Succeed(), "registering the suite's controllers")

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		defer ginkgo.GinkgoRecover()
		gomega.Expect(mgr.Start(ctx)).To(gomega.Succeed())
	}()

	started = true
	return &Env{Ctx: ctx, Cfg: cfg, Client: apiClient, cancel: cancel, control: control}
}

// ControlPlane returns the control plane that StartWith boots, not yet
// started: the CRDs of the operator, the CRDs of the third-party operators
// that opts keeps, and the start budgets of a loaded machine.
// hack/fleetscenarios boots the same control plane, so a page scenario sees
// the CRDs that the controller suites see.
func ControlPlane(opts Options) (*crenvtest.Environment, error) {
	root, err := utils.ModuleRoot()
	if err != nil {
		return nil, err
	}

	crdPaths := []string{filepath.Join(root, "config", "crd", "bases")}
	var resolvers []func() (string, error)
	if !opts.WithoutECK {
		// The ECK CRDs come from the resolved module, so the rendered
		// Elasticsearch CR applies against the API server. ECK itself does
		// not run in envtest.
		resolvers = append(resolvers, utils.ECKCRDPath)
	}
	if !opts.WithoutKeycloak {
		// The Keycloak Operator publishes no Go module, so its CRD is
		// vendored. The Keycloak Operator itself does not run in envtest.
		resolvers = append(resolvers, utils.KeycloakCRDPath)
	}
	if !opts.WithoutCNPG {
		// The CloudNativePG and Barman Cloud Go modules ship no CRD
		// manifests, so both schemas are vendored. Neither operator runs in
		// envtest. WithoutCNPG leaves both out, because a cluster that does
		// not serve CloudNativePG cannot serve its plugin either.
		// WithoutBarmanPlugin leaves out the plugin alone.
		resolvers = append(resolvers, utils.CNPGCRDPath)
		if !opts.WithoutBarmanPlugin {
			resolvers = append(resolvers, utils.BarmanCRDPath)
		}
	}
	for _, resolve := range resolvers {
		path, err := resolve()
		if err != nil {
			return nil, err
		}
		crdPaths = append(crdPaths, path)
	}

	control := &crenvtest.Environment{
		CRDDirectoryPaths:     crdPaths,
		ErrorIfCRDPathMissing: true,
		BinaryAssetsDirectory: utils.EnvtestBinaryDir(),
		// A full run starts one control plane per suite, and several of them
		// boot at once on one machine. Two budgets of envtest are too small
		// under that load, and a boot that is slow is not a defect of the
		// suite that reports it. The control plane gets twenty seconds by
		// default, and the wait for the CRDs to appear as API resources gets
		// ten. ControlPlaneStartTimeout wins over
		// KUBEBUILDER_CONTROLPLANE_START_TIMEOUT, which nothing in this
		// repository sets. Start merges CRDDirectoryPaths and
		// ErrorIfCRDPathMissing into CRDInstallOptions, so naming the struct
		// here keeps both.
		ControlPlaneStartTimeout: 2 * time.Minute,
		CRDInstallOptions:        crenvtest.CRDInstallOptions{MaxTime: time.Minute},
	}
	// The plane suite creates more than 254 Services. Envtest has no namespace
	// controller to reclaim their addresses between cases.
	control.ControlPlane.GetAPIServer().Configure().Set("service-cluster-ip-range", "10.0.0.0/20")
	return control, nil
}

// StartControlPlane starts the control plane control and returns its client
// configuration. When the start fails, StartControlPlane stops the control
// plane, so the caller has nothing to stop. The error is then the start
// error, joined with the stop error when the stop fails too.
func StartControlPlane(control *crenvtest.Environment) (*rest.Config, error) {
	cfg, err := control.Start()
	if err != nil {
		// envtest starts etcd and kube-apiserver before it installs the CRDs,
		// and it does not stop them when a later step fails.
		return nil, errors.Join(err, control.Stop())
	}
	return cfg, nil
}

// Stop cancels the context of the manager and tears the control plane down.
// It is safe to retry. Callers retry it because the shutdown of envtest is
// sometimes slow to release its ports.
//
// Stop tolerates a nil receiver. AfterSuite still runs when BeforeSuite failed
// and the Env of the suite was never assigned. Without this guard the teardown
// panics and hides the failure that matters.
func (e *Env) Stop() error {
	if e == nil {
		return nil
	}

	e.cancel()
	return e.control.Stop()
}

// PodOfJob returns the pod that the Job controller creates from the template
// of job: the labels of that template, the job-name label that a Job stamps
// on its pods, and a controller reference to the Job. envtest runs no Job
// controller, so a suite that needs the pods of a Job creates them itself.
//
// The pod runs container alone. The caller writes the pod status after it
// creates the pod, because envtest runs no kubelet either.
func PodOfJob(job *batchv1.Job, name string, container corev1.Container) *corev1.Pod {
	podLabels := maps.Clone(job.Spec.Template.Labels)
	if podLabels == nil {
		podLabels = map[string]string{}
	}
	podLabels[batchv1.JobNameLabel] = job.Name

	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: job.Namespace,
			Labels:    podLabels,
			OwnerReferences: []metav1.OwnerReference{
				*metav1.NewControllerRef(job, batchv1.SchemeGroupVersion.WithKind("Job")),
			},
		},
		Spec: corev1.PodSpec{
			RestartPolicy: corev1.RestartPolicyNever,
			Containers:    []corev1.Container{container},
		},
	}
}
