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

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/conformance"
)

// sampleConfig is the library config of testdata/config.yaml.
func sampleConfig() conformance.Config {
	return conformance.Config{
		Registration: "s3-backup-bucket",
		Namespace:    "conformance-s3-backup-bucket",
		Timeouts: conformance.Timeouts{
			OutputsReady: 2 * time.Minute,
			Ready:        5 * time.Minute,
			Deletion:     90 * time.Second,
		},
		Skip: []conformance.Skip{{ID: "ORDER-REGISTRATION-FIRST", Reason: "the plugin has no Deployment"}},
		Cases: []conformance.Case{
			{
				Name:       "default",
				Inputs:     map[string]string{"bucket-region": "eu-west-1"},
				Parameters: &apiextensionsv1.JSON{Raw: []byte(`{"retentionDays":30,"versioning":true}`)},
				Target: pluginsv1alpha1.TargetRef{
					Kind:               "CamundaCluster",
					Name:               "orders",
					ServiceAccountName: "orders-camunda",
				},
			},
			{
				Name:           "orphan",
				Target:         pluginsv1alpha1.TargetRef{Kind: "CamundaCluster", Name: "orders"},
				DeletionPolicy: pluginsv1alpha1.DeletionPolicyOrphan,
			},
		},
	}
}

// assertSampleConfig asserts that got is sampleConfig. Parameters are
// compared as JSON, because the key order of the raw bytes is not part of
// the contract.
func assertSampleConfig(t *testing.T, got conformance.Config) {
	t.Helper()

	want := sampleConfig()
	if assert.Len(t, got.Cases, len(want.Cases)) && assert.NotNil(t, got.Cases[0].Parameters) {
		assert.JSONEq(t, string(want.Cases[0].Parameters.Raw), string(got.Cases[0].Parameters.Raw))
		want.Cases[0].Parameters, got.Cases[0].Parameters = nil, nil
	}

	assert.Equal(t, want, got)
}

func TestParseConfigReadsTheSampleIntoTheLibraryConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "config.yaml"))
	require.NoError(t, err)

	got, err := parseFile(data)
	require.NoError(t, err)

	require.NotNil(t, got.registration)
	assert.Nil(t, got.class)
	assertSampleConfig(t, *got.registration)
}

func TestParseConfigLeavesMissingTimeoutsForTheDefaults(t *testing.T) {
	file, err := parseFile([]byte("registration: echo\ncases:\n  - name: default\n"))
	require.NoError(t, err)

	got := file.registration
	assert.Equal(t, conformance.Timeouts{}, got.Timeouts)
	require.Len(t, got.Cases, 1)
	assert.Nil(t, got.Cases[0].Parameters, "a case without parameters has none")
}

func TestParseConfigRefusesUnknownAndMiscasedKeys(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		key  string
	}{
		{"typo at the top", "registraton: echo\n", "registraton"},
		{"wrong case in a case", "cases:\n  - name: default\n    deletionpolicy: Orphan\n", "deletionpolicy"},
		{"singular of timeouts", "timeout:\n  ready: 5m\n", "timeout"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseFile([]byte(tt.yaml))

			assert.ErrorContains(t, err, tt.key)
		})
	}
}

func TestParseConfigRefusesDuplicateKeys(t *testing.T) {
	_, err := parseFile([]byte("registration: echo\nregistration: other\n"))

	assert.ErrorContains(t, err, "registration")
}

func TestParseConfigRefusesATimeoutThatIsNotADuration(t *testing.T) {
	for _, value := range []string{"300", "5 minutes"} {
		t.Run(value, func(t *testing.T) {
			_, err := parseFile([]byte("timeouts:\n  ready: " + value + "\n"))

			assert.ErrorContains(t, err, "timeouts.ready")
		})
	}
}

// sampleClassConfig is the library config of testdata/class.yaml.
func sampleClassConfig() conformance.ClassConfig {
	return conformance.ClassConfig{
		Class:     "managed-postgres",
		Namespace: "conformance-managed-postgres",
		Server: v1.DatabaseServerSpec{
			Version:       "17",
			Size:          &v1.ServerSize{InstanceClass: "db.t4g.medium"},
			Storage:       &v1.ServerStorage{Size: new(resource.MustParse("20Gi"))},
			PITR:          &v1.DatabaseServerPITR{RetentionDays: 1},
			BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: "conformance-bucket"},
		},
		SizeForm: conformance.SizeFormInstanceClass,
		Timeouts: conformance.ClassTimeouts{Ready: 30 * time.Minute, Recovery: 45 * time.Minute},
		Skip: []conformance.Skip{{
			ID:     conformance.ClassContractReachable,
			Reason: "The cluster of the test cannot reach the database network.",
		}},
	}
}

func TestParseFileReadsTheClassSampleIntoTheClassConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "class.yaml"))
	require.NoError(t, err)

	got, err := parseFile(data)
	require.NoError(t, err)

	assert.Nil(t, got.registration)
	require.NotNil(t, got.class)
	assert.Equal(t, "managed-postgres", got.name())

	// A quantity keeps the text it was parsed from, which is not part of
	// the contract.
	want := sampleClassConfig()
	cfg := *got.class
	if assert.NotNil(t, cfg.Server.Storage) && assert.NotNil(t, cfg.Server.Storage.Size) {
		assert.Zero(t, want.Server.Storage.Size.Cmp(*cfg.Server.Storage.Size))
		want.Server.Storage, cfg.Server.Storage = nil, nil
	}
	assert.Equal(t, want, cfg)
}

func TestParseFileRefusesAFileWithMoreThanOneMode(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{"registration and class", "registration: echo\nclass: managed-postgres\n"},
		{"registration and searchClass", "registration: echo\nsearchClass: managed-search\n"},
		{"class and searchClass", "class: managed-postgres\nsearchClass: managed-search\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseFile([]byte(tt.yaml))

			assert.EqualError(t, err, "set exactly one of registration, class, and searchClass")
		})
	}
}

func TestParseFileRefusesTheKeysOfTheOtherMode(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		key  string
	}{
		{"cases in a class file", "class: managed-postgres\ncases:\n  - name: default\n", "cases"},
		{"server in a registration file", "registration: echo\nserver:\n  version: \"17\"\n", "server"},
		{"a timeout of the other mode", "class: managed-postgres\ntimeouts:\n  outputsReady: 5m\n", "outputsReady"},
		{"an unknown field of the server", "class: managed-postgres\nserver:\n  major: \"17\"\n", "major"},
		{"pitr in a search class file", "searchClass: x\nserver:\n  pitr:\n    retentionDays: 1\n", "pitr"},
		{"a recovery timeout in a search class file", "searchClass: x\ntimeouts:\n  recovery: 5m\n", "recovery"},
		{
			"databaseServerConfig in a search class file",
			"searchClass: x\nserver:\n  databaseServerConfig: c\n",
			"databaseServerConfig",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseFile([]byte(tt.yaml))

			assert.ErrorContains(t, err, tt.key)
		})
	}
}

func TestParseFileRefusesAClassTimeoutThatIsNotADuration(t *testing.T) {
	_, err := parseFile([]byte("class: managed-postgres\ntimeouts:\n  quiet: 30\n"))

	assert.ErrorContains(t, err, "timeouts.quiet")
}

// sampleSearchClassConfig is the library config of testdata/search-class.yaml.
func sampleSearchClassConfig() conformance.SearchClassConfig {
	return conformance.SearchClassConfig{
		Class:     "managed-search",
		Namespace: "conformance-managed-search",
		Server: v1.SearchServerSpec{
			Engine:        v1.SearchEngineElasticsearch,
			Version:       "9.2.4",
			Size:          &v1.ServerSize{InstanceClass: "search.m5.large"},
			Storage:       &v1.ServerStorage{Size: new(resource.MustParse("20Gi"))},
			BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: "conformance-bucket"},
		},
		SizeForm: conformance.SizeFormInstanceClass,
		Timeouts: conformance.ClassTimeouts{Ready: 30 * time.Minute},
		Skip: []conformance.Skip{
			{
				ID:     conformance.SearchClassContractReachable,
				Reason: "The cluster of the test cannot reach the search network.",
			},
			{
				ID:     conformance.SearchClassSnapshotRepository,
				Reason: "The cluster of the test cannot reach the search network.",
			},
		},
	}
}

func TestParseFileReadsTheSearchClassSampleIntoTheSearchClassConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "search-class.yaml"))
	require.NoError(t, err)

	got, err := parseFile(data)
	require.NoError(t, err)

	assert.Nil(t, got.registration)
	assert.Nil(t, got.class)
	require.NotNil(t, got.searchClass)
	assert.Equal(t, "managed-search", got.name())

	// A quantity keeps the text it was parsed from, which is not part of
	// the contract.
	want := sampleSearchClassConfig()
	cfg := *got.searchClass
	if assert.NotNil(t, cfg.Server.Storage) && assert.NotNil(t, cfg.Server.Storage.Size) {
		assert.Zero(t, want.Server.Storage.Size.Cmp(*cfg.Server.Storage.Size))
		want.Server.Storage, cfg.Server.Storage = nil, nil
	}
	assert.Equal(t, want, cfg)
}

func TestParseFileRefusesASearchClassTimeoutThatIsNotADuration(t *testing.T) {
	_, err := parseFile([]byte("searchClass: managed-search\ntimeouts:\n  quiet: 30\n"))

	assert.ErrorContains(t, err, "timeouts.quiet")
}
