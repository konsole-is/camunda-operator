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
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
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

func TestPreCheckReturnsADiscoveryErrorOfTheServiceMonitorKind(t *testing.T) {
	const namespace = "apps"

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	platform := &v1.CamundaPlatformConfig{ObjectMeta: metav1.ObjectMeta{Name: "platform"}}
	search := &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-search"},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "https://orders-es-http.apps.svc:9200",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name: "orders-es-user", UsernameKey: "username", PasswordKey: "password",
			},
		},
		Status: v1.SearchConfigStatus{
			ServerVersion:  "9.4.10",
			ProbedAt:       new(metav1.Now()),
			ProbedEndpoint: "https://orders-es-http.apps.svc:9200",
		},
	}
	esUser := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-es-user"},
		Data:       map[string][]byte{"username": []byte("camunda"), "password": []byte("s3cret")},
	}
	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders", UID: "orders-uid"},
		Spec: v1.CamundaClusterSpec{
			Version:           "8.10.13",
			PlatformConfigRef: platform.Name,
			Storage:           &v1.ClusterStorage{Search: search.Name},
		},
	}
	c := storageClaimPodClient(t, scheme, platform, cluster, search, esUser)
	discovery := errors.New("discovery failed")
	r := &CamundaClusterReconciler{
		Client:         c,
		APIReader:      c,
		Scheme:         scheme,
		EventRecorder:  events.NewFakeRecorder(10),
		ClaimNamespace: "camunda-system",
		restMapper:     discoveryFailingMapper{err: discovery},
	}

	_, _, err := r.preCheck(t.Context(), cluster)

	assert.ErrorIs(t, err, discovery)
}
