//go:build e2e
// +build e2e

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

package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/test/utils"
)

// The environment of one matrix entry: the file test/e2e/matrix/<minor>.env
// that make test-e2e exports before it runs the suite, and the minor of that
// file. The minor and the versions are required, and the suite fails at
// start when one is unset. The label list is optional. It names the spec
// flows that run for the minor in the syntax of utils.LabelFilter, and an
// empty or absent list runs them all.
const (
	envCamundaMinor         = "E2E_CAMUNDA_MINOR"
	envCamundaVersion       = "CAMUNDA_VERSION"
	envConnectorsVersion    = "CAMUNDA_CONNECTORS_VERSION"
	envOptimizeVersion      = "CAMUNDA_OPTIMIZE_VERSION"
	envElasticsearchVersion = "ELASTICSEARCH_VERSION"
	envIdentityVersion      = "CAMUNDA_IDENTITY_VERSION"
	envConsoleVersion       = "CAMUNDA_CONSOLE_VERSION"
	envWebModelerVersion    = "CAMUNDA_WEB_MODELER_VERSION"
	envHubVersion           = "CAMUNDA_HUB_VERSION"
	envKeycloakVersion      = "KEYCLOAK_VERSION"
	envPostgresVersion      = "POSTGRES_VERSION"
	envLabels               = "E2E_LABELS"
)

// sharedVersionEnv is every version variable that each matrix entry holds:
// the images of the Camunda minor, the PostgreSQL major of the DatabaseServer
// flow, and the third-party operator releases the suite installs.
var sharedVersionEnv = []string{
	envCamundaVersion,
	envConnectorsVersion,
	envOptimizeVersion,
	envElasticsearchVersion,
	envIdentityVersion,
	envKeycloakVersion,
	envPostgresVersion,
	utils.EnvCNPGVersion,
	utils.EnvBarmanPluginVersion,
}

// managementVersionEnv holds the version variables of the web applications
// of each management plane.
var managementVersionEnv = map[camundaversion.ManagementComponents][]string{
	camundaversion.ConsoleAndWebModeler: {envConsoleVersion, envWebModelerVersion},
	camundaversion.Hub:                  {envHubVersion},
}

// versionEnv returns every version variable of the matrix entry of minor. It
// fails for a minor that the operator does not support.
func versionEnv(minor string) ([]string, error) {
	facts, ok := camundaversion.FactsFor(camundaversion.Minor(minor))
	if !ok {
		return nil, fmt.Errorf("the operator does not support Camunda %q", minor)
	}

	return slices.Concat(sharedVersionEnv, managementVersionEnv[facts.Management]), nil
}

// matrixEnv returns the variables of the matrix entry of minor, as the file
// test/e2e/matrix/<minor>.env holds them. A flow that crosses two minors
// reads the versions of the other minor with it.
func matrixEnv(minor camundaversion.Minor) (map[string]string, error) {
	dir, err := utils.GetProjectDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, "test", "e2e", "matrix", string(minor)+".env")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading the matrix entry of %s: %w", minor, err)
	}

	env := map[string]string{}
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		name, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s: line %q is not NAME=VALUE", path, line)
		}
		env[name] = value
	}

	return env, nil
}

// previousMinor returns the supported minor before m, the minor that a
// cluster of m upgrades from. It reports false for the oldest supported minor
// and for a minor that the operator does not support.
func previousMinor(m camundaversion.Minor) (camundaversion.Minor, bool) {
	minors := camundaversion.Minors()
	i := slices.Index(minors, m)
	if i <= 0 {
		return "", false
	}

	return minors[i-1], true
}

// runsHub reports whether the management planes of the run serve Hub in place
// of Console and Web Modeler, by the minor of the run.
func runsHub() bool {
	facts, _ := camundaversion.FactsFor(camundaversion.Minor(os.Getenv(envCamundaMinor)))

	return facts.Management == camundaversion.Hub
}

// matrixEntry returns the variables of test/e2e/matrix/<minor>.env, by name.
// A journey that starts on another minor than the one of the run reads its
// start versions here, because make test-e2e exports the file of the run
// alone.
func matrixEntry(minor string) (map[string]string, error) {
	dir, err := utils.GetProjectDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, "test", "e2e", "matrix", minor+".env")
	content, err := os.ReadFile(path) // nolint:gosec // a path of this repository
	if err != nil {
		return nil, fmt.Errorf("reading the matrix entry of Camunda %s: %w", minor, err)
	}

	entry := map[string]string{}
	for line := range strings.Lines(string(content)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s: the line %q is no NAME=value", path, line)
		}
		entry[name] = value
	}

	return entry, nil
}
