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

package conformance

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestSearchClassConfigTemplateServerSetsTheClassTheContractAndTheSize(t *testing.T) {
	cfg := validSearchClassConfig()
	meta := metav1.ObjectMeta{Namespace: cfg.Namespace, Name: "conformance-x7k2p"}
	size := &v1.ServerSize{InstanceClass: "search.m5.large"}

	got := cfg.templateServer(meta, "k", "c", size)

	assert.Equal(t, meta, got.ObjectMeta)
	assert.Equal(t, "k", got.Spec.Class)
	assert.Equal(t, "c", got.Spec.SearchConfig)
	assert.Equal(t, size, got.Spec.Size)
	assert.Equal(t, cfg.Server.Engine, got.Spec.Engine)
	assert.Equal(t, cfg.Server.Version, got.Spec.Version)
	assert.Equal(t, cfg.Server.Storage, got.Spec.Storage)
	assert.Equal(t, cfg.Server.BackupStorage, got.Spec.BackupStorage)
	assert.Equal(t, validSearchClassConfig(), cfg, "the template stays as it was")
	assert.Empty(t, cfg.Server.Class)
}

func TestSearchClassConfigSettingsHoldTheSharedFields(t *testing.T) {
	cfg := validSearchClassConfig()
	cfg.Skip = []Skip{{ID: "SEARCH-CLASS-CONTRACT-REACHABLE", Reason: "no network path"}}
	cfg.Timeouts.Quiet = time.Second
	cfg.RESTConfig = &rest.Config{Host: "https://cluster.example"}

	want := runSettings{
		Class:         cfg.Class,
		Namespace:     cfg.Namespace,
		Version:       cfg.Server.Version,
		SizeForm:      cfg.SizeForm,
		Size:          cfg.Server.Size,
		BackupStorage: cfg.Server.BackupStorage,
		Timeouts:      cfg.Timeouts,
		Skip:          cfg.Skip,
		RESTConfig:    cfg.RESTConfig,
	}
	assert.Equal(t, want, cfg.settings())
}

func TestSearchClassConfigWithTimeoutDefaultsFillsTheTimeouts(t *testing.T) {
	cfg := validSearchClassConfig()
	cfg.Timeouts.Ready = time.Minute

	got := cfg.withTimeoutDefaults()

	assert.Equal(t, cfg.Timeouts.withDefaults(), got.Timeouts)
	assert.Equal(t, time.Duration(0), cfg.Timeouts.Status, "the config stays as it was")
}

func TestSearchClassConfigKindIsTheSearchKind(t *testing.T) {
	assert.Equal(t, searchKind{}, validSearchClassConfig().kind())
}

func TestSearchClassConfigValidateAcceptsTheValidConfig(t *testing.T) {
	assert.NoError(t, validSearchClassConfig().validate())
}

func TestSearchClassConfigValidateRefusesEachBrokenField(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(c *SearchClassConfig)
		message string
	}{
		{"an empty class", func(c *SearchClassConfig) { c.Class = "" }, "class is empty"},
		{"an empty namespace", func(c *SearchClassConfig) { c.Namespace = "" }, "namespace is empty"},
		{
			"server.class set",
			func(c *SearchClassConfig) { c.Server.Class = "other" },
			"the run sets server.class and server.searchConfig, so leave them empty",
		},
		{
			"server.searchConfig set",
			func(c *SearchClassConfig) { c.Server.SearchConfig = "other" },
			"the run sets server.class and server.searchConfig, so leave them empty",
		},
		{
			"server.suspend set",
			func(c *SearchClassConfig) { c.Server.Suspend = true },
			"set server.suspend to false: the run suspends the server itself",
		},
		{
			"an empty version",
			func(c *SearchClassConfig) { c.Server.Version = "" },
			"server.version is empty, and SEARCH-CLASS-SERVER-READY needs the version",
		},
		{
			"an empty engine",
			func(c *SearchClassConfig) { c.Server.Engine = "" },
			"server.engine is empty, and the API server refuses a SearchServer without it",
		},
		{
			"a size form the template does not set",
			func(c *SearchClassConfig) { c.SizeForm = SizeFormInstanceClass },
			"sizeForm is instanceClass, and server.size.instanceClass is unset",
		},
		{
			"a negative timeout",
			func(c *SearchClassConfig) { c.Timeouts.Quiet = -time.Second },
			"timeout Quiet is negative: -1s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validSearchClassConfig()
			tt.mutate(&cfg)

			assert.ErrorContains(t, cfg.validate(), tt.message)
		})
	}
}

func TestSearchClassConfigValidateAcceptsAReleaseRefNextToTheVersion(t *testing.T) {
	cfg := validSearchClassConfig()
	cfg.Server.ReleaseRef = "camunda-8-8"

	assert.NoError(t, cfg.validate())
}
