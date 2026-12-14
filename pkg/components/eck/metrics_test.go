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

package eck

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestMonitoringFollowsTheServiceMonitorSwitch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		monitoring *providersv1.MonitoringSpec
		want       bool
	}{
		{name: "no monitoring"},
		{name: "no ServiceMonitor", monitoring: &providersv1.MonitoringSpec{}},
		{
			name:       "a disabled ServiceMonitor",
			monitoring: &providersv1.MonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{}},
		},
		{
			name:       "an enabled ServiceMonitor",
			monitoring: &providersv1.MonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true}},
			want:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, MonitoringEnabled(Resolved{Monitoring: tt.monitoring}))
		})
	}
}

// A cluster without the ServiceMonitor CRD renders none, also when monitoring
// is enabled. The exporter still runs.
func TestMetricsComponentOmitsUnsupportedServiceMonitor(t *testing.T) {
	t.Parallel()

	f := goldenRealistic()
	comp, err := MetricsComponent(f.server, f.resolve(t), goldenCredentials, false, "", 0)

	// Typed objects carry no TypeMeta until serialized, so compare Go types.
	objects := previewObjects(t, comp, err)
	types := make([]string, 0, len(objects))
	for _, obj := range objects {
		types = append(types, fmt.Sprintf("%T", obj))
	}
	assert.ElementsMatch(t, []string{"*v1.Deployment", "*v1.Service"}, types)
}

// The exporter talks to the published endpoint with the Camunda user, and
// trusts the CA that ECK publishes.
func TestExporterReadsTheEndpointAndTheUserOfTheServer(t *testing.T) {
	t.Parallel()

	f := goldenRealistic()
	comp, err := MetricsComponent(f.server, f.resolve(t), goldenCredentials, true, "", 0)
	objects := previewObjects(t, comp, err)

	pod := findObject[*appsv1.Deployment](t, objects).Spec.Template.Spec
	container := pod.Containers[0]
	assert.Contains(t, container.Args, "--es.uri="+HTTPEndpoint(f.server))
	assert.Equal(t, UserSecretName(f.server), container.Env[0].ValueFrom.SecretKeyRef.Name)
	assert.Equal(t, CACertSecretName(f.server), pod.Volumes[0].Secret.SecretName)
}
