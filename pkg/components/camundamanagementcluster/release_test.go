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

package camundamanagementcluster

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/images"
)

func TestReleaseDefaultsOnlyEnabledApps(t *testing.T) {
	spec := v1.CamundaManagementClusterSpec{
		Hub:              &v1.HubSpec{Version: "8.10.10"},
		IdentityProvider: v1.IdentityProviderSpec{Keycloak: &v1.ManagedKeycloakSpec{}},
	}
	spec.Identity.ExtraEnv = []corev1.EnvVar{{Name: "B", Value: "plane"}}
	spec.Identity.ExtraEnvFrom = []corev1.EnvFromSource{{Prefix: "plane"}}
	release := &v1.CamundaManagementReleaseSpec{
		Identity: v1.ManagementAppRelease{Version: "8.10.7", ReleaseEnvSpec: v1.ReleaseEnvSpec{
			ExtraEnv:     []corev1.EnvVar{{Name: "A"}, {Name: "B", Value: "default"}},
			ExtraEnvFrom: []corev1.EnvFromSource{{Prefix: "release"}}}},
		Console: &v1.ManagementAppRelease{Version: "8.9.133"},
		Keycloak: &v1.ManagementKeycloakRelease{
			Version: "26.6.4",
			ExtraEnv: []corev1.EnvVar{
				{Name: "KC_LOG_LEVEL", Value: "debug"},
				{Name: "KC_EMPTY", Value: ""},
				{
					Name:      "KC_SECRET",
					ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{Key: "value"}},
				},
			},
		},
		Hub: &v1.ManagementWebRelease{
			Version: "8.10.9",
			Restapi: &v1.ReleaseEnvSpec{ExtraEnv: []corev1.EnvVar{{Name: "H"}}},
		},
		Images: &v1.ManagementReleaseImages{Identity: "mirror/identity:1", HubRestapi: "mirror/hub:1"},
	}
	before := release.DeepCopy()
	resolved, settings, failure := ResolveRelease(spec, release)
	require.Nil(t, failure)
	assert.Equal(t, v1.ManagementVersions{Identity: "8.10.7", Keycloak: "26.6.4", Hub: "8.10.10"}, Versions(resolved))
	assert.Nil(t, resolved.Console)
	assert.Equal(t, []corev1.EnvVar{{Name: "A"}, {Name: "B", Value: "plane"}}, resolved.Identity.ExtraEnv)
	assert.Equal(t, []corev1.EnvFromSource{{Prefix: "release"}, {Prefix: "plane"}}, resolved.Identity.ExtraEnvFrom)
	require.NotNil(t, resolved.Hub.Restapi)
	assert.Equal(t, "H", resolved.Hub.Restapi.ExtraEnv[0].Name)
	assert.Nil(t, resolved.Hub.Websockets)
	in := Input{Release: settings, Platform: &v1.CamundaPlatformConfigSpec{}}
	assert.Equal(t, "mirror/identity:1", in.image(images.Identity, resolved.Identity.Version))
	assert.Equal(
		t,
		images.Resolve(in.Platform, images.HubRestapi, "8.10.10"),
		in.image(images.HubRestapi, resolved.Hub.Version),
	)
	env, err := json.Marshal(settings.KeycloakEnv)
	require.NoError(t, err)
	assert.JSONEq(
		t, `[
		{"name":"KC_LOG_LEVEL","value":"debug"},
		{"name":"KC_EMPTY","value":""},
		{"name":"KC_SECRET","secret":{"key":"value"}}
	]`, string(env),
	)
	assert.Equal(t, before, release)
	assert.Nil(t, spec.Hub.Restapi)
	assert.Empty(t, spec.Identity.Version)
}

func TestReleaseKeepsPlaneEnvDependenciesInOrder(t *testing.T) {
	var spec v1.CamundaManagementClusterSpec
	spec.Identity.ExtraEnv = []corev1.EnvVar{
		{Name: "APP_HOST", Value: "internal"},
		{Name: "APP_URL", Value: "https://$(APP_HOST)"},
	}
	var release v1.CamundaManagementReleaseSpec
	release.Identity.Version = "8.10.7"
	release.Identity.ExtraEnv = []corev1.EnvVar{
		{Name: "APP_URL", Value: "https://default"},
		{Name: "LOG_LEVEL", Value: "info"},
	}

	resolved, _, failure := ResolveRelease(spec, &release)
	require.Nil(t, failure)

	assert.Equal(
		t, []corev1.EnvVar{
			{Name: "LOG_LEVEL", Value: "info"},
			{Name: "APP_HOST", Value: "internal"},
			{Name: "APP_URL", Value: "https://$(APP_HOST)"},
		}, resolved.Identity.ExtraEnv,
	)
}

func TestReleaseOrdersInheritedEnvAfterPlaneOverrides(t *testing.T) {
	var spec v1.CamundaManagementClusterSpec
	spec.Identity.ExtraEnv = []corev1.EnvVar{{Name: "APP_HOST", Value: "custom"}}
	var release v1.CamundaManagementReleaseSpec
	release.Identity.Version = "8.10.7"
	release.Identity.ExtraEnv = []corev1.EnvVar{
		{Name: "APP_HOST", Value: "default"},
		{Name: "APP_URL", Value: "https://$(APP_HOST)"},
	}

	resolved, _, failure := ResolveRelease(spec, &release)
	require.Nil(t, failure)

	assert.Equal(
		t, []corev1.EnvVar{
			{Name: "APP_HOST", Value: "custom"},
			{Name: "APP_URL", Value: "https://$(APP_HOST)"},
		}, resolved.Identity.ExtraEnv,
	)
}

func TestReleaseOrdersEnvAcrossBothLayers(t *testing.T) {
	var spec v1.CamundaManagementClusterSpec
	spec.Identity.ExtraEnv = []corev1.EnvVar{
		{Name: "REGION", ValueFrom: &corev1.EnvVarSource{
			ConfigMapKeyRef: &corev1.ConfigMapKeySelector{Key: "region"},
		}},
		{Name: "APP_HOST", Value: "$(REGION).$(DOMAIN)"},
		{Name: "ENDPOINT", Value: "$(APP_URL)/status"},
	}
	var release v1.CamundaManagementReleaseSpec
	release.Identity.Version = "8.10.7"
	release.Identity.ExtraEnv = []corev1.EnvVar{
		{Name: "DOMAIN", Value: "example.com"},
		{Name: "LITERAL", Value: "$$(APP_HOST)"},
		{Name: "PATH", Value: "$(PATH):/opt/bin"},
		{Name: "APP_HOST", Value: "default"},
		{Name: "APP_URL", Value: "https://$(APP_HOST):$(SERVICE_PORT)"},
	}

	resolved, _, failure := ResolveRelease(spec, &release)
	require.Nil(t, failure)

	assert.Equal(
		t, []corev1.EnvVar{
			release.Identity.ExtraEnv[0], release.Identity.ExtraEnv[1], release.Identity.ExtraEnv[2],
			spec.Identity.ExtraEnv[0], spec.Identity.ExtraEnv[1],
			release.Identity.ExtraEnv[4], spec.Identity.ExtraEnv[2],
		}, resolved.Identity.ExtraEnv,
	)
}

func TestReleaseOrdersPlaneEnvWithoutLiteralDefaults(t *testing.T) {
	for _, tc := range []struct {
		name string
		from []corev1.EnvFromSource
	}{
		{name: "version only"},
		{name: "sources only", from: []corev1.EnvFromSource{{ConfigMapRef: &corev1.ConfigMapEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{Name: "shared"},
		}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var release v1.CamundaManagementReleaseSpec
			release.Identity.Version = "8.10.7"
			release.Identity.ExtraEnvFrom = tc.from
			var spec v1.CamundaManagementClusterSpec
			spec.Identity.ExtraEnv = []corev1.EnvVar{{Name: "A", Value: "$(B)"}, {Name: "B", Value: "host"}}

			resolved, _, failure := ResolveRelease(spec, &release)
			require.Nil(t, failure)
			assert.Equal(
				t,
				[]corev1.EnvVar{{Name: "B", Value: "host"}, {Name: "A", Value: "$(B)"}},
				resolved.Identity.ExtraEnv,
			)
			assert.Equal(t, tc.from, resolved.Identity.ExtraEnvFrom)

			spec.Identity.ExtraEnv[1].Value = "$(A)"
			_, _, failure = ResolveRelease(spec, &release)
			require.NotNil(t, failure)
			assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
			assert.Contains(t, failure.Message, "spec.identity.extraEnv")
		})
	}
}

func TestReleaseChecksPlaneEnvForOmittedProcesses(t *testing.T) {
	var release v1.CamundaManagementReleaseSpec
	release.Identity.Version = "8.10.7"
	release.Hub = &v1.ManagementWebRelease{Version: "8.10.9"}
	var spec v1.CamundaManagementClusterSpec
	spec.Hub = &v1.HubSpec{Version: "8.10.9", Websockets: &v1.WorkloadSpec{
		ExtraEnv: []corev1.EnvVar{{Name: "A", Value: "$(B)"}, {Name: "B", Value: "$(A)"}},
	}}
	for _, app := range []*v1.ManagementWebRelease{release.Hub, nil} {
		release.Hub = app
		_, _, failure := ResolveRelease(spec, &release)
		require.NotNil(t, failure)
		assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
		assert.Contains(t, failure.Message, "spec.hub.websockets.extraEnv")
	}
}

func TestMissingReleaseVersion(t *testing.T) {
	mc := &v1.CamundaManagementCluster{Spec: v1.CamundaManagementClusterSpec{Hub: &v1.HubSpec{}}}
	mc.Spec.Identity.Version = "8.10.7"
	failure := ValidateSpec(mc)
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Contains(t, failure.Message, "spec.hub.version")
}

func TestReleaseRequiresAStableHubMigrationAddress(t *testing.T) {
	mc := newCluster(func(mc *v1.CamundaManagementCluster) {
		mc.Spec.ReleaseRef = "plane"
		mc.Spec.Identity.Version = "8.10.7"
		mc.Spec.Hub = hub("hub-db")
	})
	release := &v1.CamundaManagementReleaseSpec{
		Hub: &v1.ManagementWebRelease{
			Version: "8.10.9",
			Restapi: &v1.ReleaseEnvSpec{
				ExtraEnv: []corev1.EnvVar{{
					Name: "SPRING_DATASOURCE_URL", Value: "jdbc:postgresql://$(DB_HOST):5432/modeler",
				}},
				ExtraEnvFrom: []corev1.EnvFromSource{{
					ConfigMapRef: &corev1.ConfigMapEnvSource{
						LocalObjectReference: corev1.LocalObjectReference{Name: "new-host"},
					},
				}},
			},
		},
	}
	spec := mc.Spec
	resolved, _, failure := ResolveRelease(spec, release)
	require.Nil(t, failure)
	mc.Spec = resolved
	failure = ValidateSpec(mc)
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
	assert.Contains(t, failure.Message, "SPRING_DATASOURCE_URL")
	spec.Hub.Restapi = &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{{
		Name: "SPRING_DATASOURCE_URL", Value: "jdbc:postgresql://fixed:5432/modeler",
	}}}
	mc.Spec, _, failure = ResolveRelease(spec, release)
	require.Nil(t, failure)
	assert.Nil(t, ValidateSpec(mc))
}
