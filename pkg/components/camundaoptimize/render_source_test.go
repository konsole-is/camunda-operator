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
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

// sourceDirEnv names the local clone of camunda/camunda that the source scan
// reads. The scan is skipped without it. It is the same variable that
// pkg/camundaconfig uses for the unified-configuration keys.
const sourceDirEnv = "CAMUNDA_SOURCE_DIR"

// serviceConfig is the configuration reference of Optimize. Every setting that
// an environment variable can override appears in it as a placeholder,
// "${NAME:default}".
const serviceConfig = "optimize/util/optimize-commons/src/main/resources/service-config.yaml"

// applicationProperties holds the actuator settings of Optimize, which are
// Spring Boot properties rather than Optimize settings.
const applicationProperties = "optimize/backend/src/main/resources/application.properties"

// serviceConfigEnv lists every variable that this package sets for engine and
// that service-config.yaml declares.
func serviceConfigEnv(engine searchengine.Engine) []string {
	names := engine.Optimize

	return []string{
		envContextPath,
		names.Host,
		names.Port,
		names.Username,
		names.Password,
		names.SSLEnabled,
		names.CertificateAuthorities,
		names.SelfSigned,
		names.IndexReplicas,
		envZeebeEnabled,
		envZeebeName,
		envZeebePartitionCount,
		envIdentityIssuerURL,
		envIdentityIssuerBackendURL,
		envIdentityBaseURL,
		envIdentityClientID,
		envIdentityClientSecret,
		envIdentityAudience,
	}
}

// securityEnv lists the variables of the camunda.security keys that this
// package sets from 8.10. pkg/camundaconfig proves each key in the source of
// every minor that declares it.
var securityEnv = []string{
	camundaconfig.KeyOIDCUsernameClaim.Env(),
	camundaconfig.KeyOIDCClientIDClaim.Env(),
	camundaconfig.KeyOIDCAudiences.Env(),
}

// sourceTags are the tags of camunda/camunda that the scan reads, one per
// supported minor. CAMUNDA_SOURCE_REF_<major>_<minor>, such as
// CAMUNDA_SOURCE_REF_8_10, names another ref for one minor.
var sourceTags = map[camundaversion.Minor]string{
	camundaversion.Minor89:  "8.9.31",
	camundaversion.Minor810: "8.10.13",
}

// Every variable that this package sets exists in the Optimize source of each
// supported minor. Spring silently ignores a variable it does not know, so a
// typo would leave the setting at its default with no error anywhere. Run with
// CAMUNDA_SOURCE_DIR pointing at a clone of camunda/camunda that holds the
// tags of sourceTags.
func TestOptimizeEnvExistsInCamundaSource(t *testing.T) {
	t.Parallel()

	dir := os.Getenv(sourceDirEnv)
	if dir == "" {
		t.Skipf("%s is not set", sourceDirEnv)
	}

	for _, m := range camundaversion.Minors() {
		t.Run(string(m), func(t *testing.T) {
			ref := sourceTag(t, m)
			read := func(path string) string {
				t.Helper()

				content, err := showAt(dir, ref, path)
				require.NoError(t, err, "reading %s at %s", path, ref)

				return content
			}
			checkOptimizeSource(t, read)

			// The claims are a setting of 8.10 and later.
			order, err := m.Compare(camundaversion.Minor810)
			require.NoError(t, err)
			if order < 0 {
				return
			}
			for _, name := range securityEnv {
				assert.True(t, camundaconfig.IsDeclaredFor(m, name), "%s is not declared for %s", name, m)
			}
			bridge := read("optimize/backend/src/main/java/io/camunda/optimize/rest/security/csl/" +
				"OptimizeSecurityConfigCompatibilityPostProcessor.java")
			assert.Contains(
				t,
				bridge,
				`OIDC_PREFIX = "camunda.security.authentication.oidc."`,
				"Optimize does not bind the camunda.security OIDC keys",
			)
			// An explicit audience list replaces the one that Optimize
			// derives from this variable, so audiencesMutation repeats it.
			assert.Contains(
				t,
				bridge,
				`addAudience(env, audiences, "`+envIdentityAudience+`")`,
				"Optimize no longer derives its audiences from "+envIdentityAudience,
			)
			// The Identity SDK reads the CAMUNDA_OPTIMIZE_IDENTITY_* variables
			// through camunda.identity.*, so the 8.10 render keeps them.
			assert.Contains(
				t,
				read("optimize/backend/pom.xml"),
				"<artifactId>identity-spring-boot-starter</artifactId>",
			)
			assert.Contains(
				t,
				read("optimize/backend/src/main/resources/application-ccsm.yaml"),
				"${"+envIdentityIssuerURL,
			)
		})
	}
}

// checkOptimizeSource checks the variables of serviceConfigEnv and the
// constants of this package against the Optimize source that read returns.
func checkOptimizeSource(t *testing.T, read func(path string) string) {
	t.Helper()

	engine := searchEngine(t)
	config := read(serviceConfig)
	for _, name := range serviceConfigEnv(engine) {
		assert.Contains(t, config, "${"+name, "%s is not a placeholder of %s", name, serviceConfig)
	}

	// The remaining values are constants of the Java source rather than
	// placeholders of the configuration file.
	assert.Contains(t, config, "ports:", "%s declares no container ports", serviceConfig)
	constants := read("optimize/util/optimize-commons/src/main/java/io/camunda/optimize/" +
		"service/util/configuration/ConfigurationServiceConstants.java")
	assert.Contains(t, constants, `CCSM_PROFILE = "`+profileCCSM+`"`)
	assert.Contains(t, constants, envDatabase+` = "`+envDatabase+`"`)
	assert.Contains(t, constants, `_DATABASE_PROPERTY = "`+engine.Optimize.Database+`"`)
	assert.Contains(
		t,
		read("optimize/backend/src/main/java/io/camunda/optimize/rest/HealthRestService.java"),
		`READYZ_PATH = "`+strings.TrimPrefix(readinessPath, "/api")+`"`,
	)
	properties := read(applicationProperties)
	assert.Contains(t, properties, "management.endpoints.web.base-path=/actuator")
	assert.Contains(t, properties, "prometheus")
	// The liveness probe reads the Spring Boot health endpoint, so Optimize
	// must expose it. Nothing puts an Elasticsearch check into the aggregate:
	// Optimize registers no HealthIndicator, and it depends on the raw
	// Elasticsearch client rather than on spring-boot-starter-data-elasticsearch,
	// which is what would auto-configure one.
	assert.Contains(t, properties, "health")
	assert.NotContains(t, read("optimize/backend/pom.xml"), "spring-boot-starter-data-elasticsearch")
}

// sourceTag returns the ref that the scan reads for the minor m.
func sourceTag(t *testing.T, m camundaversion.Minor) string {
	t.Helper()

	if ref := os.Getenv("CAMUNDA_SOURCE_REF_" + strings.ReplaceAll(string(m), ".", "_")); ref != "" {
		return ref
	}
	ref, ok := sourceTags[m]
	require.True(t, ok, "sourceTags has no tag for the minor %s", m)

	return ref
}

// showAt returns the content of the file path at ref in the clone dir.
func showAt(dir, ref, path string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "show", ref+":"+path).Output()
	return string(out), err
}
