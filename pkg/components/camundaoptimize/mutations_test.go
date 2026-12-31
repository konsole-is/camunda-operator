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
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	clustercomponents "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/scheduling"
	"github.com/konsole-is/camunda-operator/pkg/workloadmutations"
)

// registeredMutations are the mutations of every component, in registration
// order.
var registeredMutations = []string{
	mutationTokenClaims,
	mutationAudiences,
	mutationCompat89TokenSettings,
	workloadmutations.MutationResources,
	workloadmutations.MutationSchedulingConstraints,
	workloadmutations.MutationPodMetadata,
	workloadmutations.MutationExtraEnv,
	workloadmutations.MutationExtraEnvFrom,
}

// A component without overrides fires no override mutation but
// SchedulingConstraints, which makes its pods prefer separate nodes. On 8.9 the
// compat mutation removes the token claims again.
func TestMutationsAreGatedOffWithoutOverrides(t *testing.T) {
	t.Parallel()

	in := fixtureMinimal(t)
	comps, err := Build(in)
	require.NoError(t, err)

	for _, comp := range comps {
		assert.Equal(t, registeredMutations, comp.RegisteredMutations(), comp.GetName())

		firing, err := comp.FiringSet()
		require.NoError(t, err)
		assert.Equal(
			t,
			[]string{
				mutationTokenClaims,
				mutationCompat89TokenSettings,
				workloadmutations.MutationSchedulingConstraints,
			},
			firing,
			comp.GetName(),
		)

		template := previewedPodTemplate(t, previewObjects(t, comp))
		assert.Equal(t, baseEnv(in, comp.GetName()), template.Spec.Containers[0].Env, comp.GetName())
		assert.Empty(t, template.Spec.Containers[0].Resources, comp.GetName())
		assert.Equal(
			t,
			&corev1.Affinity{
				PodAntiAffinity: scheduling.PreferSeparateNodes(discoveryLabels(in, comp.GetName())),
			},
			template.Spec.Affinity,
			comp.GetName(),
		)
		assert.Empty(t, template.Spec.Tolerations, comp.GetName())
		assert.Empty(t, template.Spec.Containers[0].EnvFrom, comp.GetName())
		assert.Equal(t, podLabels(in, comp.GetName()), template.Labels, comp.GetName())
		assert.Equal(
			t,
			clustercomponents.StorageClaimSchema().LeaseName(fixtureBackend),
			template.Labels[labels.StorageClaimKey],
			"the pods name the storage claim of the backend they write, so a handover waits for them",
		)
		assert.Equal(
			t,
			fixtureClusterUID,
			template.Labels[labels.ClusterUIDKey],
			"the pods name the cluster, so it tells its own pods from those of the previous holder",
		)
		assert.Equal(
			t,
			map[string]string{ConfigHashAnnotation: ConfigHash(in, comp.GetName())},
			template.Annotations,
			comp.GetName(),
		)
	}
}

// Each override but SchedulingConstraints fires only on the component whose
// block sets it. SchedulingConstraints fires on both, because it also sets the default rule.
func TestMutationsFireOnTheirOwnComponent(t *testing.T) {
	t.Parallel()

	comps, err := Build(fixtureRealistic(t))
	require.NoError(t, err)
	firing := map[string][]string{}
	for _, comp := range comps {
		set, err := comp.FiringSet()
		require.NoError(t, err)
		firing[comp.GetName()] = set
	}

	assert.Equal(
		t,
		[]string{
			mutationTokenClaims,
			mutationCompat89TokenSettings,
			workloadmutations.MutationResources,
			workloadmutations.MutationSchedulingConstraints,
			workloadmutations.MutationPodMetadata,
			workloadmutations.MutationExtraEnv,
			workloadmutations.MutationExtraEnvFrom,
		},
		firing[ComponentWebapp],
	)
	assert.Equal(
		t,
		[]string{
			mutationTokenClaims,
			mutationCompat89TokenSettings,
			workloadmutations.MutationResources,
			workloadmutations.MutationSchedulingConstraints,
		},
		firing[ComponentImporter],
	)
}

// The overrides land on the previewed workload, and a user pod label never
// overrides a discovery label.
func TestMutationsApplyTheOverrides(t *testing.T) {
	t.Parallel()

	in := fixtureRealistic(t)
	in.Optimize.Spec.Webapp.PodLabels["camunda.io/component"] = "not-optimize"
	comps, err := Build(in)
	require.NoError(t, err)

	webapp := previewedPodTemplate(t, previewObjects(t, comps[0]))
	assert.Equal(t, "optimize-webapp", webapp.Labels["camunda.io/component"])
	assert.Equal(t, "platform", webapp.Labels["team"])
	assert.Equal(t, "true", webapp.Annotations["prometheus.io/scrape"])
	assert.NotEmpty(t, webapp.Annotations[ConfigHashAnnotation])
	assert.Equal(
		t,
		resource.MustParse("1Gi"),
		webapp.Spec.Containers[0].Resources.Requests[corev1.ResourceMemory],
	)
	assert.Contains(
		t,
		webapp.Spec.Containers[0].Env,
		corev1.EnvVar{Name: "OPTIMIZE_JAVA_OPTS", Value: "-Xmx2048m"},
	)
	require.Len(t, webapp.Spec.Containers[0].EnvFrom, 1)
	assert.Equal(t, "optimize-extra", webapp.Spec.Containers[0].EnvFrom[0].ConfigMapRef.Name)

	importer := previewedPodTemplate(t, previewObjects(t, comps[1]))
	require.Len(t, importer.Spec.Tolerations, 1)
	assert.Equal(t, "camunda", importer.Spec.Tolerations[0].Key)
}

// An extraEnv entry with the name of a rendered variable replaces it, so a
// user can override a setting the operator renders.
func TestExtraEnvOverridesARenderedVariable(t *testing.T) {
	t.Parallel()

	in := newInput(t, func(in *Input) {
		in.Optimize.Spec.Webapp = &v1.WorkloadSpec{
			ExtraEnv: []corev1.EnvVar{{Name: envZeebePartitionCount, Value: "9"}},
		}
	})
	comps, err := Build(in)
	require.NoError(t, err)

	template := previewedPodTemplate(t, previewObjects(t, comps[0]))
	assert.Equal(t, "9", envValueNamed(t, template.Spec.Containers[0].Env, envZeebePartitionCount))
	assert.Len(t, filterEnv(template.Spec.Containers[0].Env, envZeebePartitionCount), 1)
}

// From 8.10, Optimize classifies a bearer token as a user's or an API
// client's by two claims, and answers 401 on its public API to a token that it
// cannot classify as a client's. Both workloads get the claims of the
// contract.
func TestOptimize810ClassifiesTokensByTheClaimsOfTheContract(t *testing.T) {
	t.Parallel()

	in := on810(fixtureMinimal(t))
	in.Auth.Spec.UsernameClaim = "unique_name"
	in.Auth.Spec.ClientIDClaim = "azp"
	comps, err := Build(in)
	require.NoError(t, err)

	for _, comp := range comps {
		env := previewedPodTemplate(t, previewObjects(t, comp)).Spec.Containers[0].Env
		assert.Equal(
			t,
			"unique_name",
			envValueNamed(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_USERNAMECLAIM"),
			comp.GetName(),
		)
		assert.Equal(
			t,
			"azp",
			envValueNamed(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_CLIENTIDCLAIM"),
			comp.GetName(),
		)
	}
}

// A claim that the contract leaves empty keeps the default of Optimize, so
// the operator renders nothing for it.
func TestOptimize810RendersNoClaimThatTheContractLeavesEmpty(t *testing.T) {
	t.Parallel()

	in := on810(fixtureMinimal(t))
	in.Auth.Spec.UsernameClaim = ""
	in.Auth.Spec.ClientIDClaim = ""
	comps, err := Build(in)
	require.NoError(t, err)

	for _, comp := range comps {
		env := previewedPodTemplate(t, previewObjects(t, comp)).Spec.Containers[0].Env
		assertNoEnv(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_USERNAMECLAIM")
		assertNoEnv(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_CLIENTIDCLAIM")
	}
}

// Optimize 8.10 keeps reading the CAMUNDA_OPTIMIZE_IDENTITY_* variables: at
// 8.10.13, OptimizeCcsmComponentAccessPolicy checks the Optimize permission
// through the Identity SDK, which binds camunda.identity.*, and
// optimize/backend/src/main/resources/application-ccsm.yaml fills that block
// from these variables. The claims come on top of them and replace none.
func TestOptimize810KeepsTheIdentityConnection(t *testing.T) {
	t.Parallel()

	in := on810(fixtureRealistic(t))
	comps, err := Build(in)
	require.NoError(t, err)

	for _, comp := range comps {
		env := previewedPodTemplate(t, previewObjects(t, comp)).Spec.Containers[0].Env
		for _, want := range identityEnv(in) {
			assert.Contains(t, env, want, comp.GetName())
		}
	}
}

// The claims are a setting of 8.10. An 8.9 Optimize gets none of them.
func TestOptimize89RendersNoTokenClaims(t *testing.T) {
	t.Parallel()

	comps, err := Build(fixtureRealistic(t))
	require.NoError(t, err)

	for _, comp := range comps {
		env := previewedPodTemplate(t, previewObjects(t, comp)).Spec.Containers[0].Env
		assertNoEnv(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_USERNAMECLAIM")
		assertNoEnv(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_CLIENTIDCLAIM")
	}
}

// Hub calls the API of Optimize 8.10 with the token of the person who is
// signed in to Hub. Both workloads accept the audiences of the contract next
// to the Optimize audience, and keep the variable that the Identity SDK reads.
func TestOptimize810AcceptsTheAdditionalAudiencesOfTheContract(t *testing.T) {
	t.Parallel()

	in := withHubAudience(on810(fixtureMinimal(t)))
	comps, err := Build(in)
	require.NoError(t, err)

	for _, comp := range comps {
		env := previewedPodTemplate(t, previewObjects(t, comp)).Spec.Containers[0].Env
		assert.Equal(
			t,
			"optimize-api,web-modeler-api",
			envValueNamed(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_AUDIENCES"),
			comp.GetName(),
		)
		assert.Equal(t, "optimize-api", envValueNamed(t, env, envIdentityAudience), comp.GetName())
	}
}

// The Optimize audience is named once, also when the contract repeats it.
func TestOptimize810NamesTheOptimizeAudienceOnce(t *testing.T) {
	t.Parallel()

	in := on810(fixtureMinimal(t))
	in.Auth.Spec.AdditionalAudiences = []string{"web-modeler-api", "optimize-api"}
	comps, err := Build(in)
	require.NoError(t, err)

	env := previewedPodTemplate(t, previewObjects(t, comps[0])).Spec.Containers[0].Env
	assert.Equal(
		t,
		"optimize-api,web-modeler-api",
		envValueNamed(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_AUDIENCES"),
	)
}

// Without an additional audience, Optimize derives its list from the
// Optimize audience alone, so the operator renders no list.
func TestOptimize810RendersNoAudienceListWithoutAnAdditionalAudience(t *testing.T) {
	t.Parallel()

	comps, err := Build(on810(fixtureRealistic(t)))
	require.NoError(t, err)

	for _, comp := range comps {
		env := previewedPodTemplate(t, previewObjects(t, comp)).Spec.Containers[0].Env
		assertNoEnv(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_AUDIENCES")
	}
}

// The audience list is a setting of 8.10. An 8.9 Optimize gets none, also
// when the contract names an additional audience.
func TestOptimize89RendersNoAudienceList(t *testing.T) {
	t.Parallel()

	comps, err := Build(withHubAudience(fixtureRealistic(t)))
	require.NoError(t, err)

	for _, comp := range comps {
		env := previewedPodTemplate(t, previewObjects(t, comp)).Spec.Containers[0].Env
		assertNoEnv(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_AUDIENCES")
	}
}

// An identity provider that is not Keycloak names its claims differently. An
// extraEnv entry replaces the claim that the operator renders.
func TestExtraEnvOverridesATokenClaim(t *testing.T) {
	t.Parallel()

	const claim = "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_CLIENTIDCLAIM"
	in := on810(newInput(t, func(in *Input) {
		in.Optimize.Spec.Webapp = &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{{Name: claim, Value: "azp"}}}
	}))
	comps, err := Build(in)
	require.NoError(t, err)

	env := previewedPodTemplate(t, previewObjects(t, comps[0])).Spec.Containers[0].Env
	assert.Equal(t, "azp", envValueNamed(t, env, claim))
	assert.Len(t, filterEnv(env, claim), 1)
}

// An 8.9 Optimize reads no token claim from the operator, but an extraEnv
// entry with the name of a claim or of the audience list still reaches it.
func TestExtraEnvKeepsATokenSettingOn89(t *testing.T) {
	t.Parallel()

	const (
		claim     = "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_CLIENTIDCLAIM"
		audiences = "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_AUDIENCES"
	)
	in := withHubAudience(newInput(t, func(in *Input) {
		in.Optimize.Spec.Webapp = &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{
			{Name: claim, Value: "azp"},
			{Name: audiences, Value: "optimize-api"},
		}}
	}))
	comps, err := Build(in)
	require.NoError(t, err)

	env := previewedPodTemplate(t, previewObjects(t, comps[0])).Spec.Containers[0].Env
	assert.Equal(t, "azp", envValueNamed(t, env, claim))
	assert.Len(t, filterEnv(env, claim), 1)
	assert.Equal(t, "optimize-api", envValueNamed(t, env, audiences))
	assert.Len(t, filterEnv(env, audiences), 1)
	assertNoEnv(t, env, "CAMUNDA_SECURITY_AUTHENTICATION_OIDC_USERNAMECLAIM")
}

// filterEnv returns every entry with the given name.
func filterEnv(env []corev1.EnvVar, name string) []corev1.EnvVar {
	var found []corev1.EnvVar
	for _, e := range env {
		if e.Name == name {
			found = append(found, e)
		}
	}

	return found
}
