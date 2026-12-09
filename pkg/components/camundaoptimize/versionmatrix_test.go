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
	"fmt"
	"path/filepath"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/testing/goldengen"
	"github.com/stretchr/testify/assert"

	"github.com/konsole-is/camunda-operator/pkg/workloadmutations"
)

// matrixVersions are the versions that the version matrix renders, in
// ascending order, so each golden is named after the lowest version of its
// regime.
var matrixVersions = []string{fixtureVersion, fixtureVersion810}

// matrixCase is one workload of one fixture of the version matrix.
type matrixCase struct {
	in   Input
	comp string
}

// TestOptimizeVersionMatrix pins each workload of each fixture at every
// supported minor against testdata/version_matrix/<fixture>/<component>/,
// one golden per set of firing mutations. It also asserts where the
// compat mutation of 8.9 fires, and that every registered mutation is
// required by a fixture.
func TestOptimizeVersionMatrix(t *testing.T) {
	t.Parallel()

	gen := goldengen.New(versionMatrix(t)).WithUpdate(*updateGolden)
	gen.Run(t)

	assert.Zero(t, gen.AssertComplete(0), "a registered mutation is neither required by a fixture nor excluded")
}

// versionMatrix declares the fixtures of the version matrix and what fires
// for each.
func versionMatrix(t *testing.T) goldengen.Config[matrixCase] {
	t.Helper()

	fixtures := matrixFixtures(t)
	scheme := goldenScheme(t)
	// Every fixture runs on 8.9 with the token settings removed, and on 8.10
	// with them.
	compat := goldengen.Expect{Name: mutationCompat89TokenSettings, For: fixtureVersion}
	noCompat := goldengen.Expect{Name: mutationCompat89TokenSettings, For: fixtureVersion810}
	claims := goldengen.Expect{Name: mutationTokenClaims}
	audiences := goldengen.Expect{Name: mutationAudiences}

	cases := []struct {
		fixture  string
		comp     string
		requires []goldengen.Expect
		forbids  []goldengen.Expect
	}{
		{"minimal", ComponentWebapp, []goldengen.Expect{claims}, []goldengen.Expect{audiences}},
		{"minimal", ComponentImporter, []goldengen.Expect{claims}, []goldengen.Expect{audiences}},
		{
			"realistic",
			ComponentWebapp,
			[]goldengen.Expect{
				claims,
				{Name: workloadmutations.MutationResources},
				{Name: workloadmutations.MutationPodMetadata},
				{Name: workloadmutations.MutationExtraEnv},
				{Name: workloadmutations.MutationExtraEnvFrom},
			},
			[]goldengen.Expect{audiences, {Name: workloadmutations.MutationSchedulingConstraints}},
		},
		{
			"realistic",
			ComponentImporter,
			[]goldengen.Expect{
				claims,
				{Name: workloadmutations.MutationResources},
				{Name: workloadmutations.MutationSchedulingConstraints},
			},
			[]goldengen.Expect{audiences, {Name: workloadmutations.MutationExtraEnv}},
		},
		{"under-path", ComponentWebapp, []goldengen.Expect{claims}, []goldengen.Expect{audiences}},
		{"under-path", ComponentImporter, []goldengen.Expect{claims}, []goldengen.Expect{audiences}},
		{"hub", ComponentWebapp, []goldengen.Expect{claims, audiences}, nil},
		{"hub", ComponentImporter, []goldengen.Expect{claims, audiences}, nil},
	}

	cfg := goldengen.Config[matrixCase]{
		Dir:      filepath.Join("testdata", "version_matrix"),
		Versions: matrixVersions,
		Build: func(version string, c matrixCase) (goldengen.Unit, error) {
			comps, err := Build(atVersion(c.in, version))
			if err != nil {
				return nil, err
			}
			for _, comp := range comps {
				if comp.GetName() == c.comp {
					return goldengen.Component(comp, scheme), nil
				}
			}
			return nil, fmt.Errorf("no component %q", c.comp)
		},
	}
	for _, c := range cases {
		cfg.Fixtures = append(cfg.Fixtures, goldengen.Fixture[matrixCase]{
			Name:     c.fixture + "/" + c.comp,
			Spec:     matrixCase{in: fixtures[c.fixture], comp: c.comp},
			Requires: append(c.requires, compat),
			Forbids:  append(c.forbids, noCompat),
		})
	}

	return cfg
}

// atVersion returns a copy of in at the given version. The fixture stays as
// it was, so the matrix can render it at every version.
func atVersion(in Input, version string) Input {
	in.Optimize = in.Optimize.DeepCopy()
	in.Optimize.Spec.Version = version

	return in
}
