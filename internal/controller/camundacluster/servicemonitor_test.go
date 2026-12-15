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

package camundacluster

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"

	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
)

// discoveryFailingMapper fails every mapping with err.
type discoveryFailingMapper struct {
	meta.RESTMapper
	err error
}

func (m discoveryFailingMapper) RESTMapping(schema.GroupKind, ...string) (*meta.RESTMapping, error) {
	return nil, m.err
}

func TestServiceMonitorSupportedWhenServed(t *testing.T) {
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(
		schema.GroupVersionKind{Group: "monitoring.coreos.com", Version: "v1", Kind: "ServiceMonitor"},
		meta.RESTScopeNamespace,
	)

	var in components.Input
	err := (&CamundaClusterReconciler{restMapper: mapper}).resolveServiceMonitor(t.Context(), &in)

	require.NoError(t, err)
	assert.True(t, in.ServiceMonitorSupported)
}

func TestServiceMonitorNotSupportedOnNoMatch(t *testing.T) {
	r := &CamundaClusterReconciler{restMapper: meta.NewDefaultRESTMapper(nil)}

	in := components.Input{ServiceMonitorSupported: true}
	err := r.resolveServiceMonitor(t.Context(), &in)

	require.NoError(t, err)
	assert.False(t, in.ServiceMonitorSupported)
}

// A failed discovery is not an absent kind: read as one, it drops the
// ServiceMonitors of the cluster from its components for one reconcile.
func TestServiceMonitorSupportedReturnsADiscoveryError(t *testing.T) {
	discovery := errors.New("discovery failed")
	r := &CamundaClusterReconciler{restMapper: discoveryFailingMapper{err: discovery}}

	err := r.resolveServiceMonitor(t.Context(), &components.Input{})

	assert.ErrorIs(t, err, discovery)
}
