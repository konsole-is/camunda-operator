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

package searchengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
)

func TestForElasticsearch(t *testing.T) {
	engine, err := For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)

	want := Engine{
		Name:        v1.SearchEngineElasticsearch,
		DisplayName: "Elasticsearch",
		CamundaType: "elasticsearch",
		Storage: StorageKeys{
			URL:                     camundaconfig.KeyElasticsearchURL,
			Username:                camundaconfig.KeyElasticsearchUsername,
			Password:                camundaconfig.KeyElasticsearchPassword,
			IndexReplicas:           camundaconfig.KeyElasticsearchIndexReplicas,
			SecurityEnabled:         camundaconfig.KeyElasticsearchSecurityEnabled,
			SecurityCertificatePath: camundaconfig.KeyElasticsearchSecurityCertificatePath,
			SecurityVerifyHostname:  camundaconfig.KeyElasticsearchSecurityVerifyHostname,
			SecuritySelfSigned:      camundaconfig.KeyElasticsearchSecuritySelfSigned,
			BackupRepositoryName:    camundaconfig.KeyBackupRepositoryName,
		},
		Exporter: Exporter{
			ClassName:     "io.camunda.zeebe.exporter.ElasticsearchExporter",
			ClassNameKey:  camundaconfig.KeyExporterElasticsearchClassName,
			URL:           camundaconfig.KeyExporterElasticsearchURL,
			IndexPrefix:   camundaconfig.KeyExporterElasticsearchIndexPrefix,
			Username:      camundaconfig.KeyExporterElasticsearchUsername,
			Password:      camundaconfig.KeyExporterElasticsearchPassword,
			IndexReplicas: camundaconfig.KeyExporterElasticsearchIndexReplicas,
		},
		Optimize: OptimizeEnv{
			Database:               "elasticsearch",
			Host:                   "OPTIMIZE_ELASTICSEARCH_HOST",
			Port:                   "OPTIMIZE_ELASTICSEARCH_HTTP_PORT",
			Username:               "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_USERNAME",
			Password:               "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_PASSWORD",
			SSLEnabled:             "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SSL_ENABLED",
			CertificateAuthorities: "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_SSL_CERTIFICATE_AUTHORITIES",
			SelfSigned:             "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_SSL_SELF_SIGNED",
			IndexReplicas:          "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SETTINGS_INDEX_NUMBER_OF_REPLICAS",
		},
	}
	assert.Equal(t, want, engine)
}

func TestForUnknownEngine(t *testing.T) {
	for _, name := range []v1.SearchEngine{"opensearch", ""} {
		_, err := For(name)
		require.Error(t, err, name)
		assert.Contains(t, err.Error(), `"`+string(name)+`"`)
	}
}

func TestAllowsVersion(t *testing.T) {
	engine, err := For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)

	// The 8.9 floor is 8.19 and 9.2, and the 8.10 floor is 8.19 and 9.4.
	for minor, cases := range map[camundaversion.Minor]map[string]bool{
		camundaversion.Minor89: {
			"8.19.0": true, "8.20.1": true, "8.18.3": false,
			"9.1.4": false, "9.2.8": true, "9.3.0": true, "9.4.0": true, "9.5.2": true,
			"10.0.0": true, "7.17.0": false,
			"9.4": false, "v9.4.0": false, "latest": false, "": false,
		},
		camundaversion.Minor810: {
			"8.19.0": true, "8.20.1": true, "8.18.3": false,
			"9.2.8": false, "9.3.0": false, "9.4.0": true, "9.5.2": true,
			"10.0.0": true, "7.17.0": false,
			"9.4": false, "v9.4.0": false, "latest": false, "": false,
		},
	} {
		facts, ok := camundaversion.FactsFor(minor)
		require.True(t, ok, minor)

		for version, want := range cases {
			assert.Equal(t, want, engine.AllowsVersion(facts, version), "%s: %s", minor, version)
		}
	}
}

func TestFloorText(t *testing.T) {
	engine, err := For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)

	for minor, want := range map[camundaversion.Minor]string{
		camundaversion.Minor89:  "Elasticsearch 8.19 or later, or 9.2 or later",
		camundaversion.Minor810: "Elasticsearch 8.19 or later, or 9.4 or later",
	} {
		facts, ok := camundaversion.FactsFor(minor)
		require.True(t, ok, minor)

		assert.Equal(t, want, engine.FloorText(facts), minor)
	}
}

func TestAllowsLowestVersion(t *testing.T) {
	engine, err := For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)

	// 8.9 accepts 8.19 and 9.2, and 8.10 accepts 8.19 and 9.4, so the lowest
	// floor is 8.19 and 9.2.
	for version, want := range map[string]bool{
		"8.19.0": true, "8.20.1": true, "8.18.9": false,
		"9.0.0": false, "9.1.4": false, "9.2.0": true, "9.3.1": true, "9.4.0": true,
		"10.0.0": true, "7.17.0": false,
		"9.2": false, "v9.2.0": false, "": false,
	} {
		assert.Equal(t, want, engine.AllowsLowestVersion(version), version)
	}
}

func TestLowestFloorText(t *testing.T) {
	engine, err := For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)

	assert.Equal(t, "Elasticsearch 8.19 or later, or 9.2 or later", engine.LowestFloorText())
}

func TestNames(t *testing.T) {
	assert.Equal(t, []v1.SearchEngine{v1.SearchEngineElasticsearch}, Names())

	for _, name := range Names() {
		_, err := For(name)
		assert.NoError(t, err, name)
	}
}

func TestFloor(t *testing.T) {
	engine, err := For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)

	for minor, want := range map[camundaversion.Minor]camundaversion.ESFloor{
		camundaversion.Minor89:  {Major8Minor: 19, Major9Minor: 2},
		camundaversion.Minor810: {Major8Minor: 19, Major9Minor: 4},
	} {
		facts, ok := camundaversion.FactsFor(minor)
		require.True(t, ok, minor)

		assert.Equal(t, want, engine.Floor(facts), minor)
	}
}

func TestLowestFloor(t *testing.T) {
	engine, err := For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)

	assert.Equal(t, camundaversion.ESFloor{Major8Minor: 19, Major9Minor: 2}, engine.LowestFloor())
}
