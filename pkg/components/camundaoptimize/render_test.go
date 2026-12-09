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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

// envValueNamed returns the literal value of the named variable.
func envValueNamed(t *testing.T, env []corev1.EnvVar, name string) string {
	t.Helper()

	for _, e := range env {
		if e.Name == name {
			return e.Value
		}
	}
	require.Failf(t, "missing variable", "%s is not in the rendered environment", name)

	return ""
}

// envNames returns the names of every rendered variable.
func envNames(env []corev1.EnvVar) []string {
	names := make([]string, 0, len(env))
	for _, e := range env {
		names = append(names, e.Name)
	}

	return names
}

// The importer imports the exported records; every other Zeebe setting is the
// same on both workloads.
func TestBaseEnvImporterEnablesImport(t *testing.T) {
	t.Parallel()

	env := baseEnv(newInput(t, func(in *Input) { in.Partitions = 3 }), ComponentImporter)

	assert.Equal(t, "true", envValueNamed(t, env, envZeebeEnabled))
	assert.Equal(t, "zeebe-record", envValueNamed(t, env, envZeebeName))
	assert.Equal(t, "3", envValueNamed(t, env, envZeebePartitionCount))
}

// The webapp serves the user interface and must not import, or two instances
// write the same Optimize indices.
func TestBaseEnvWebappDisablesImport(t *testing.T) {
	t.Parallel()

	env := baseEnv(fixtureMinimal(t), ComponentWebapp)

	assert.Equal(t, "false", envValueNamed(t, env, envZeebeEnabled))
	assert.Equal(t, "ccsm", envValueNamed(t, env, "SPRING_PROFILES_ACTIVE"))
	assert.Equal(t, "elasticsearch", envValueNamed(t, env, envDatabase))
}

// Optimize takes the Elasticsearch host and port apart, so the endpoint is
// split and the scheme becomes the TLS switch.
func TestBaseEnvSplitsTheElasticsearchEndpoint(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		endpoint string
		host     string
		port     string
		ssl      string
	}{
		"explicit port": {"http://es.camunda.svc:9200", "es.camunda.svc", "9200", "false"},
		"tls":           {"https://es.example.com:9243", "es.example.com", "9243", "true"},
		"tls no port":   {"https://es.example.com", "es.example.com", "443", "true"},
		"plain no port": {"http://es.example.com", "es.example.com", "80", "false"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			in := newInput(t, func(in *Input) { in.Storage.Endpoint = tc.endpoint })
			env := baseEnv(in, ComponentWebapp)
			assert.Equal(t, tc.host, envValueNamed(t, env, in.Engine.Optimize.Host))
			assert.Equal(t, tc.port, envValueNamed(t, env, in.Engine.Optimize.Port))
			assert.Equal(t, tc.ssl, envValueNamed(t, env, in.Engine.Optimize.SSLEnabled))
		})
	}
}

// The renderer names no search variable of its own: the database value and
// each name come from the engine of the input.
func TestBaseEnvSearchNamesComeFromTheEngine(t *testing.T) {
	t.Parallel()

	names := searchengine.OptimizeEnv{
		Database:               "fake",
		Host:                   "FAKE_HOST",
		Port:                   "FAKE_PORT",
		Username:               "FAKE_USERNAME",
		Password:               "FAKE_PASSWORD",
		SSLEnabled:             "FAKE_SSL_ENABLED",
		CertificateAuthorities: "FAKE_CERTIFICATE_AUTHORITIES",
		SelfSigned:             "FAKE_SELF_SIGNED",
		IndexReplicas:          "FAKE_INDEX_REPLICAS",
	}
	in := fixtureRealistic(t)
	in.Engine.Optimize = names
	env := baseEnv(in, ComponentWebapp)

	assert.Equal(t, "fake", envValueNamed(t, env, envDatabase))
	assert.Equal(t, "elasticsearch.camunda.svc", envValueNamed(t, env, names.Host))
	assert.Equal(t, "9200", envValueNamed(t, env, names.Port))
	assert.Equal(t, "true", envValueNamed(t, env, names.SSLEnabled))
	assert.Equal(t, "/etc/camunda/es-ca/ca.crt", envValueNamed(t, env, names.CertificateAuthorities))
	assert.Equal(t, "false", envValueNamed(t, env, names.SelfSigned))
	assert.Equal(t, "1", envValueNamed(t, env, names.IndexReplicas))
	assert.Contains(t, envNames(env), names.Username)
	assert.Contains(t, envNames(env), names.Password)

	for _, name := range envNames(env) {
		assert.NotContains(t, name, "ELASTICSEARCH")
	}
}

// A storage contract with a CA mounts it and points Optimize at the mounted
// file. Without one, neither the variables nor the volume are rendered.
func TestBaseEnvTrustsTheMountedCA(t *testing.T) {
	t.Parallel()

	in := fixtureRealistic(t)
	env := baseEnv(in, ComponentWebapp)
	names := in.Engine.Optimize
	assert.Equal(t, "/etc/camunda/es-ca/ca.crt", envValueNamed(t, env, names.CertificateAuthorities))
	assert.Equal(t, "false", envValueNamed(t, env, names.SelfSigned))
	require.Len(t, caVolumes(in), 1)
	assert.Equal(t, "es-ca", caVolumes(in)[0].Secret.SecretName)
	require.Len(t, caMounts(in), 1)
	assert.Equal(t, "/etc/camunda/es-ca", caMounts(in)[0].MountPath)

	minimal := fixtureMinimal(t)
	assert.NotContains(t, envNames(baseEnv(minimal, ComponentWebapp)), names.CertificateAuthorities)
	assert.Empty(t, caVolumes(minimal))
	assert.Empty(t, caMounts(minimal))
}

func TestBaseEnvIndexReplicas(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		nodeCount *int32
		requested *int32
		want      string
	}{
		"one node gets no replica":             {nodeCount: new(int32(1)), want: "0"},
		"two nodes get one replica":            {nodeCount: new(int32(2)), want: "1"},
		"the instance setting wins":            {nodeCount: new(int32(1)), requested: new(int32(1)), want: "1"},
		"no node count and no setting renders": {},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			in := newInput(t, func(in *Input) {
				in.Storage.NodeCount = tc.nodeCount
				in.Optimize.Spec.IndexReplicas = tc.requested
			})
			env := baseEnv(in, ComponentWebapp)

			if tc.want == "" {
				assert.NotContains(t, envNames(env), in.Engine.Optimize.IndexReplicas)
				return
			}
			assert.Equal(t, tc.want, envValueNamed(t, env, in.Engine.Optimize.IndexReplicas))
		})
	}
}

// The backend issuer URL is what the container reaches from inside the
// Kubernetes cluster; the contract lets it fall back to the browser issuer.
func TestIssuerBackendURLDefaultsToIssuer(t *testing.T) {
	t.Parallel()

	env := baseEnv(fixtureMinimal(t), ComponentWebapp)
	assert.Equal(
		t, "https://identity.example.com/realms/camunda", envValueNamed(t, env, envIdentityIssuerBackendURL),
	)

	env = baseEnv(fixtureRealistic(t), ComponentWebapp)
	assert.Equal(
		t, "http://identity.camunda.svc:8080/realms/camunda", envValueNamed(t, env, envIdentityIssuerBackendURL),
	)
}

// Every credential arrives through a Secret reference, never as a literal.
func TestBaseEnvReadsCredentialsFromSecrets(t *testing.T) {
	t.Parallel()

	in := fixtureRealistic(t)
	env := baseEnv(in, ComponentWebapp)
	sources := map[string]*corev1.SecretKeySelector{}
	for _, e := range env {
		if e.ValueFrom != nil {
			sources[e.Name] = e.ValueFrom.SecretKeyRef
		}
	}

	assert.Equal(
		t,
		&corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: "es-credentials"}, Key: "password",
		},
		sources[in.Engine.Optimize.Password],
	)
	assert.Equal(
		t,
		&corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: "optimize-client"}, Key: "client-secret",
		},
		sources[envIdentityClientSecret],
	)
	assert.Equal(
		t,
		&corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: "camunda-license"}, Key: "license",
		},
		sources["CAMUNDA_LICENSE_KEY"],
	)
}

// A platform without a license leaves the license variable out; an images
// entry renames the repository.
func TestImageUsesTheImagesRename(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "camunda/optimize:8.9.4", Image(fixtureMinimal(t)))
	assert.NotContains(t, envNames(baseEnv(fixtureMinimal(t), ComponentWebapp)), "CAMUNDA_LICENSE_KEY")

	assert.Equal(t, "registry.example.com/mirror/camunda/optimize:8.9.4", Image(fixtureRealistic(t)))

	trailing := newInput(t, func(in *Input) {
		in.Platform = v1.CamundaPlatformConfigSpec{
			Images: &v1.ImagesSpec{Optimize: "registry.example.com/camunda/optimize/"},
		}
	})
	assert.Equal(t, "registry.example.com/camunda/optimize:8.9.4", Image(trailing))
}

// The workload names come from the CamundaOptimize, so two instances on one
// cluster never collide.
func TestWorkloadName(t *testing.T) {
	t.Parallel()

	in := fixtureMinimal(t)
	assert.Equal(t, "my-optimize-webapp", WorkloadName(in.Optimize, ComponentWebapp))
	assert.Equal(t, "my-optimize-importer", WorkloadName(in.Optimize, ComponentImporter))
}

// The webapp replica count follows the spec; the importer is always one.
func TestReplicas(t *testing.T) {
	t.Parallel()

	minimal := fixtureMinimal(t)
	assert.Equal(t, int32(1), minimal.replicas(ComponentWebapp))
	assert.Equal(t, int32(1), minimal.replicas(ComponentImporter))

	realistic := fixtureRealistic(t)
	assert.Equal(t, int32(2), realistic.replicas(ComponentWebapp))
	assert.Equal(t, int32(1), realistic.replicas(ComponentImporter))
}
