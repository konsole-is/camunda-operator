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
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

	// The two directories are unique to this test, and each server has one of
	// them on its command line. So the test finds its own servers and no
	// server of another test or session.
	etcdDir, apiServerDir := t.TempDir(), t.TempDir()
	control := &crenvtest.Environment{
		CRDDirectoryPaths:     []string{crdDir},
		BinaryAssetsDirectory: utils.EnvtestBinaryDir(),
		ControlPlane: crenvtest.ControlPlane{
			Etcd:      &crenvtest.Etcd{DataDir: etcdDir},
			APIServer: &crenvtest.APIServer{CertDir: apiServerDir},
		},
		ControlPlaneStartTimeout: 2 * time.Minute,
	}
	// When StartControlPlane leaves the servers running, this stop ends them,
	// so a failed test leaves nothing behind. A second stop does nothing.
	t.Cleanup(func() { _ = control.Stop() })

	_, err := envtest.StartControlPlane(control)
	require.ErrorContains(t, err, "unable to install CRDs")

	gone := func(c *assert.CollectT) {
		assert.Empty(c, processesWith(etcdDir, apiServerDir), "servers of the failed start still run")
	}
	assert.EventuallyWithT(t, gone, 30*time.Second, 100*time.Millisecond)
}

// processesWith returns the command line of each process whose command line
// holds one of the directories dirs.
func processesWith(dirs ...string) []string {
	// Glob fails only on a bad pattern.
	cmdlines, _ := filepath.Glob("/proc/[0-9]*/cmdline")

	var found []string
	for _, path := range cmdlines {
		// A process can exit between the glob and the read.
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		cmdline := strings.ReplaceAll(string(raw), "\x00", " ")
		for _, dir := range dirs {
			if strings.Contains(cmdline, dir) {
				found = append(found, cmdline)
				break
			}
		}
	}
	return found
}
