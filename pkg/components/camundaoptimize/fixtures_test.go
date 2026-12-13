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

package camundaoptimize

import (
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	clustercomponents "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

// The fixture identities. Every value is fixed, so the golden manifests stay
// deterministic.
const (
	fixtureName       = "my-optimize"
	fixtureNamespace  = "camunda"
	fixtureCluster    = "my-cluster"
	fixtureClusterUID = "my-cluster-uid"
	fixtureVersion    = "8.9.4"
	fixtureVersion810 = "8.10.13"
	fixtureBackend    = "elasticsearch|http://elasticsearch.camunda.svc:9200"
	fixturePathURL    = "https://camunda.example.com/optimize"
)

// newInput returns the minimal render input, with mutate applied to it.
func newInput(t *testing.T, mutate func(in *Input)) Input {
	t.Helper()

	in := Input{
		Optimize: &v1.CamundaOptimize{
			ObjectMeta: metav1.ObjectMeta{Name: fixtureName, Namespace: fixtureNamespace},
			Spec: v1.CamundaOptimizeSpec{
				Version:           fixtureVersion,
				ManagementAuthRef: "management-auth",
				ClusterRef:        v1.ClusterRef{Name: fixtureCluster},
			},
		},
		ClusterName:  fixtureCluster,
		ClusterUID:   fixtureClusterUID,
		StorageClaim: clustercomponents.StorageClaimSchema().LeaseName(fixtureBackend),
		Partitions:   1,
		Engine:       searchEngine(t),
		Storage: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "http://elasticsearch.camunda.svc:9200",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        "es-credentials",
				UsernameKey: "username",
				PasswordKey: "password",
			},
		},
		Auth: &v1.ManagementAuthConfig{
			ObjectMeta: metav1.ObjectMeta{Name: "management-auth"},
			Spec: v1.ManagementAuthConfigSpec{
				BaseURL:       "http://identity.camunda.svc:8080",
				IssuerURL:     "https://identity.example.com/realms/camunda",
				AuthURL:       "https://identity.example.com/realms/camunda/protocol/openid-connect/auth",
				TokenURL:      "https://identity.example.com/realms/camunda/protocol/openid-connect/token",
				JwksURL:       "https://identity.example.com/realms/camunda/protocol/openid-connect/certs",
				ClientID:      "optimize",
				Audience:      "optimize-api",
				ClientIDClaim: "client_id",
				ClientSecretRef: v1.SecretKeyRef{
					Name:      "optimize-client",
					Namespace: fixtureNamespace,
					Key:       "client-secret",
				},
			},
		},
	}
	if mutate != nil {
		mutate(&in)
	}

	return in
}

// searchEngine returns the engine of the fixture storage.
func searchEngine(t *testing.T) searchengine.Engine {
	t.Helper()

	engine, err := searchengine.For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)

	return engine
}

// fixtureMinimal is a CamundaOptimize with nothing but the required fields.
func fixtureMinimal(t *testing.T) Input {
	t.Helper()

	return newInput(t, nil)
}

// fixtureRealistic exercises every override surface.
func fixtureRealistic(t *testing.T) Input {
	t.Helper()

	return newInput(t, func(in *Input) {
		in.Partitions = 3
		in.ServiceMonitorSupported = true
		in.Platform = v1.CamundaPlatformConfigSpec{
			Images:           &v1.ImagesSpec{Optimize: "registry.example.com/mirror/camunda/optimize"},
			LicenseSecretRef: &v1.SecretKeyRef{Name: "camunda-license", Namespace: fixtureNamespace, Key: "license"},
		}
		in.Storage.Endpoint = "https://elasticsearch.camunda.svc:9200"
		in.Storage.CASecretRef = &v1.LocalSecretKeyRef{
			Name: "es-ca",
			Key:  "ca.crt",
		}
		in.Storage.NodeCount = new(int32(3))
		in.Auth.Spec.IssuerBackendURL = "http://identity.camunda.svc:8080/realms/camunda"
		in.Optimize.Spec.ExternalURL = "https://optimize.example.com"
		in.Optimize.Spec.Webapp = &v1.WorkloadSpec{
			Replicas: new(int32(2)),
			Resources: &corev1.ResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("1Gi")},
			},
			ExtraEnv: []corev1.EnvVar{{Name: "OPTIMIZE_JAVA_OPTS", Value: "-Xmx2048m"}},
			ExtraEnvFrom: []corev1.EnvFromSource{{ConfigMapRef: &corev1.ConfigMapEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{Name: "optimize-extra"},
			}}},
			PodLabels:      map[string]string{"team": "platform"},
			PodAnnotations: map[string]string{"prometheus.io/scrape": "true"},
		}
		in.Optimize.Spec.Importer = &v1.WorkloadSpec{
			Resources: &corev1.ResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("2Gi")},
			},
			Scheduling: &v1.SchedulingSpec{
				Tolerations: []corev1.Toleration{{Key: "camunda", Operator: corev1.TolerationOpExists}},
			},
		}
		in.Optimize.Spec.Monitoring = &v1.OptimizeMonitoringSpec{
			ServiceMonitor: &v1.ServiceMonitorSpec{
				Enabled: true,
				Labels:  map[string]string{"prometheus": "platform"},
			},
		}
	})
}

// fixtureUnderPath is a minimal CamundaOptimize under a path of a shared host.
func fixtureUnderPath(t *testing.T) Input {
	t.Helper()

	return newInput(t, func(in *Input) {
		in.Optimize.Spec.ExternalURL = fixturePathURL
	})
}

// on810 returns a fixture moved to Camunda 8.10.
func on810(in Input) Input {
	in.Optimize.Spec.Version = fixtureVersion810

	return in
}

// withHubAudience returns a fixture whose contract names the audience of the
// Hub API, as a management plane that runs Hub writes it.
func withHubAudience(in Input) Input {
	in.Auth.Spec.AdditionalAudiences = []string{"web-modeler-api"}

	return in
}

// matrixFixtures are the fixtures that the version matrix renders at every
// version of matrixVersions, by name.
func matrixFixtures(t *testing.T) map[string]Input {
	t.Helper()

	return map[string]Input{
		"minimal":    fixtureMinimal(t),
		"realistic":  fixtureRealistic(t),
		"under-path": fixtureUnderPath(t),
		"hub":        withHubAudience(fixtureMinimal(t)),
	}
}
