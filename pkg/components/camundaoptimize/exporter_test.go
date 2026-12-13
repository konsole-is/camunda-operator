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
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

// exporterStorage is the SearchConfig spec that the exporter patch is
// rendered from.
func exporterStorage() v1.SearchConfigSpec {
	return v1.SearchConfigSpec{
		Engine:   v1.SearchEngineElasticsearch,
		Endpoint: "http://elasticsearch.camunda.svc:9200",
		CredentialsSecretRef: v1.LocalCredentialsSecretRef{
			Name:        "es-credentials",
			UsernameKey: "username",
			PasswordKey: "password",
		},
	}
}

// The exporter entries are the unified configuration keys only. A legacy
// zeebe.broker.exporters.* entry next to them stops the broker from starting.
func TestExporterEnvUsesTheUnifiedKeys(t *testing.T) {
	t.Parallel()

	env := ExporterEnv(searchEngine(t), exporterStorage(), nil)

	assert.Equal(
		t,
		[]corev1.EnvVar{
			{
				Name:  "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_CLASSNAME",
				Value: "io.camunda.zeebe.exporter.ElasticsearchExporter",
			},
			{
				Name:  "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_URL",
				Value: "http://elasticsearch.camunda.svc:9200",
			},
			{
				Name:  "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_INDEX_PREFIX",
				Value: "zeebe-record",
			},
			{
				Name: "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_AUTHENTICATION_USERNAME",
				ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: "es-credentials"},
					Key:                  "username",
				}},
			},
			{
				Name: "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_AUTHENTICATION_PASSWORD",
				ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: "es-credentials"},
					Key:                  "password",
				}},
			},
		},
		env,
	)
	for _, e := range env {
		assert.NotContains(t, e.Name, "ZEEBE_BROKER_EXPORTERS", "legacy key in the exporter patch")
	}
}

// ExporterEnv names no key of its own: the class and each key come from the
// engine.
func TestExporterEnvKeysComeFromTheEngine(t *testing.T) {
	t.Parallel()

	keys := searchengine.Exporter{
		ClassName:     "io.example.FakeExporter",
		ClassNameKey:  "fake.exporter.class-name",
		URL:           "fake.exporter.url",
		IndexPrefix:   "fake.exporter.index-prefix",
		Username:      "fake.exporter.username",
		Password:      "fake.exporter.password",
		IndexReplicas: "fake.exporter.index-replicas",
	}
	engine := searchEngine(t)
	engine.Exporter = keys

	env := ExporterEnv(engine, exporterStorage(), new(int32(1)))

	assert.Equal(
		t,
		[]string{
			keys.ClassNameKey.Env(),
			keys.URL.Env(),
			keys.IndexPrefix.Env(),
			keys.Username.Env(),
			keys.Password.Env(),
			keys.IndexReplicas.Env(),
		},
		envNames(env),
	)
	assert.Equal(t, keys.ClassName, envValueNamed(t, env, keys.ClassNameKey.Env()))
}

// A cluster that moves to another contract of the same engine gets entries of
// the same names, so the apply replaces each value and removes no entry.
func TestExporterEnvKeepsTheNamesAcrossContractsOfOneEngine(t *testing.T) {
	t.Parallel()

	other := v1.SearchConfigSpec{
		Engine:   v1.SearchEngineElasticsearch,
		Endpoint: "https://search.other.svc:9243",
		CredentialsSecretRef: v1.LocalCredentialsSecretRef{
			Name:        "other-credentials",
			UsernameKey: "user",
			PasswordKey: "pass",
		},
	}

	assert.Equal(
		t,
		envNames(ExporterEnv(searchEngine(t), exporterStorage(), nil)),
		envNames(ExporterEnv(searchEngine(t), other, nil)),
	)
}

func TestExporterEnvIndexReplicas(t *testing.T) {
	t.Parallel()

	const key = "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_INDEX_NUMBEROFREPLICAS"

	env := ExporterEnv(searchEngine(t), exporterStorage(), new(int32(0)))
	assert.Contains(t, env, corev1.EnvVar{Name: key, Value: "0"})

	for _, e := range ExporterEnv(searchEngine(t), exporterStorage(), nil) {
		assert.NotEqual(t, key, e.Name)
	}
}

// The index prefix of the exporter is the prefix that Optimize reads. The two
// must agree, so both come from one constant.
func TestExporterEnvPrefixMatchesTheOptimizeImportPrefix(t *testing.T) {
	t.Parallel()

	env := ExporterEnv(searchEngine(t), exporterStorage(), nil)
	prefix := ""
	for _, e := range env {
		if e.Name == "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_INDEX_PREFIX" {
			prefix = e.Value
		}
	}

	assert.Equal(t, envValueNamed(t, baseEnv(fixtureMinimal(t), ComponentImporter), envZeebeName), prefix)
}

// The patch object carries the identity of the cluster and its exporter
// entries, and nothing else. Any other field would take ownership of that
// field away from whoever set it.
//
// The identity includes the UID. Server-side apply creates what it does not
// find, so the UID is the precondition that makes the apply fail rather than
// put a deleted cluster back.
func TestExporterPatchCarriesNothingElse(t *testing.T) {
	t.Parallel()

	patch := ExporterPatch(
		types.NamespacedName{Namespace: "camunda", Name: "my-cluster"},
		types.UID("9f1d6f4e-1c2b-4a7d-9d3e-0b5a6c7d8e9f"),
		ExporterEnv(searchEngine(t), exporterStorage(), nil),
	)

	raw, err := json.Marshal(patch)
	require.NoError(t, err)

	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Equal(t, []string{"apiVersion", "kind", "metadata", "spec"}, sortedKeys(fields))
	assert.Equal(
		t,
		map[string]any{
			"name":      "my-cluster",
			"namespace": "camunda",
			"uid":       "9f1d6f4e-1c2b-4a7d-9d3e-0b5a6c7d8e9f",
		},
		fields["metadata"],
	)

	spec, ok := fields["spec"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, []string{"zeebe"}, sortedKeys(spec))

	zeebe, ok := spec["zeebe"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, []string{"extraEnv"}, sortedKeys(zeebe))
	assert.Len(t, zeebe["extraEnv"], 5)
}

// A user entry that supplies its value the other way is the collision that
// server-side apply merges into one entry with both a value and a valueFrom,
// which a container rejects.
func TestExporterConflictsFindsTheMergeHazard(t *testing.T) {
	t.Parallel()

	desired := ExporterEnv(searchEngine(t), exporterStorage(), nil)

	assert.Empty(t, ExporterConflicts(desired, nil))
	assert.Empty(t, ExporterConflicts(desired, []corev1.EnvVar{{Name: "USER_MARKER", Value: "keep-me"}}))

	// The operator sets this one from a Secret; a literal on the same name
	// collides.
	assert.Equal(
		t,
		[]string{"CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_AUTHENTICATION_PASSWORD"},
		ExporterConflicts(desired, []corev1.EnvVar{{
			Name:  "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_AUTHENTICATION_PASSWORD",
			Value: "plain",
		}}),
	)

	// The operator sets this one to a literal; a Secret reference on the same
	// name collides the other way.
	assert.Equal(
		t,
		[]string{"CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_URL"},
		ExporterConflicts(desired, []corev1.EnvVar{{
			Name: "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_URL",
			ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: "es"}, Key: "url",
			}},
		}}),
	)

	// The same name supplied the same way is not a conflict: the apply takes
	// ownership of that entry.
	assert.Empty(t, ExporterConflicts(desired, []corev1.EnvVar{{
		Name:  "CAMUNDA_DATA_EXPORTERS_ELASTICSEARCH_ARGS_URL",
		Value: "http://elsewhere:9200",
	}}))

	// The entries the operator applied itself must never read as a conflict,
	// or the second reconcile of an untouched cluster would report one.
	assert.Empty(t, ExporterConflicts(desired, desired))
}

// The finalizer applies the same object with no entries, which removes the
// entries this field manager owns and leaves every other entry alone.
func TestExporterPatchWithoutEntriesCarriesAnEmptyList(t *testing.T) {
	t.Parallel()

	patch := ExporterPatch(
		types.NamespacedName{Namespace: "camunda", Name: "my-cluster"}, types.UID("some-uid"), nil,
	)

	require.NotNil(t, patch.Spec.Zeebe)
	assert.Empty(t, patch.Spec.Zeebe.ExtraEnv)
	assert.Equal(t, "CamundaCluster", patch.Kind)
	assert.Equal(t, v1.GroupVersion.String(), patch.APIVersion)
}

// sortedKeys returns the keys of a decoded JSON object, sorted.
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	return keys
}
