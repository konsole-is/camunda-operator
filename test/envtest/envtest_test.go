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

package envtest_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ctrl "sigs.k8s.io/controller-runtime"
	crenvtest "sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/konsole-is/camunda-operator/test/envtest"
	"github.com/konsole-is/camunda-operator/test/utils"
)

// refusedCRD is a CRD that the API server refuses: its name is not
// <plural>.<group>.
const refusedCRD = `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: refused.example.com
spec:
  group: example.com
  names:
    kind: Widget
    plural: widgets
  scope: Namespaced
  versions:
  - name: v1
    served: true
    storage: true
    schema:
      openAPIV3Schema:
        type: object
`

// TestStartControlPlaneStopsTheServersOfAFailedStart proves that a start that
// fails at the CRD install leaves no etcd and no kube-apiserver running.
// envtest starts both before it installs the CRDs.
func TestStartControlPlaneStopsTheServersOfAFailedStart(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the test finds the servers in /proc, which only Linux has")
	}

	crdDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(crdDir, "refused.yaml"), []byte(refusedCRD), 0o600))

	control := &crenvtest.Environment{
		CRDDirectoryPaths:        []string{crdDir},
		BinaryAssetsDirectory:    utils.EnvtestBinaryDir(),
		ControlPlaneStartTimeout: 2 * time.Minute,
	}
	// When StartControlPlane leaves the servers running, this stop ends them,
	// so a failed test leaves nothing behind. A second stop does nothing.
	t.Cleanup(func() { _ = control.Stop() })

	_, err := envtest.StartControlPlane(control)
	require.ErrorContains(t, err, "unable to install CRDs")

	gone := func(c *assert.CollectT) {
		assert.Empty(c, ownServers(), "servers of the failed start still run")
	}
	assert.EventuallyWithT(t, gone, 30*time.Second, 100*time.Millisecond)
}

func TestStartWith(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the specs find the servers in /proc, which only Linux has")
	}

	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "envtest StartWith")
}

var _ = ginkgo.Describe("StartWith", func() {
	ginkgo.It("stops the control plane when a step after its start fails", func() {
		// When StartWith leaves the servers running, this kill ends them, so
		// a failed spec leaves nothing behind.
		ginkgo.DeferCleanup(func() {
			for pid := range ownServers() {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		})

		failure := gomega.InterceptGomegaFailure(func() {
			envtest.StartWith(envtest.Options{}, func(ctrl.Manager) error {
				return errors.New("the register callback failed")
			})
		})
		gomega.Expect(failure).To(gomega.MatchError(gomega.ContainSubstring("the register callback failed")))

		gomega.Eventually(ownServers).
			WithTimeout(30*time.Second).
			WithPolling(100*time.Millisecond).
			Should(gomega.BeEmpty(), "servers of the failed start still run")
	})
})

// ownServers returns the command line of each etcd and kube-apiserver that
// this test binary started and that still runs, by process id. It does not
// see a server of another test binary or session.
func ownServers() map[int]string {
	// Glob fails only on a bad pattern.
	dirs, _ := filepath.Glob("/proc/[0-9]*")

	self := strconv.Itoa(os.Getpid())
	found := map[int]string{}
	for _, dir := range dirs {
		// A process can exit between the glob and the reads.
		status, err := os.ReadFile(filepath.Join(dir, "status"))
		if err != nil || !strings.Contains(string(status), "\nPPid:\t"+self+"\n") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, "cmdline"))
		if err != nil {
			continue
		}
		args := strings.Split(string(raw), "\x00")
		if name := filepath.Base(args[0]); name != "etcd" && name != "kube-apiserver" {
			continue
		}
		pid, err := strconv.Atoi(filepath.Base(dir))
		if err != nil {
			continue
		}
		found[pid] = strings.Join(args, " ")
	}
	return found
}
