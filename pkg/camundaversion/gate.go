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

package camundaversion

import (
	"github.com/Masterminds/semver/v3"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
)

// Gate returns an ocf gate that is on when a Camunda version satisfies a
// constraint in the syntax of github.com/Masterminds/semver/v3, such as
// ">= 8.10.0-0". The "-0" lets a prerelease of 8.10 satisfy it. Enabled of
// the gate returns an error for a version that MinorOf refuses. Gate panics
// on a malformed constraint, which is a programming error.
func Gate(version, expr string) *feature.VersionGate {
	c, err := semver.NewConstraint(expr)
	if err != nil {
		panic(err)
	}

	return feature.NewVersionGate(version, []feature.VersionConstraint{constraint{c}})
}

type constraint struct{ c *semver.Constraints }

func (c constraint) Enabled(version string) (bool, error) {
	v, err := semver.StrictNewVersion(version)
	if err != nil {
		return false, err
	}

	return c.c.Check(v), nil
}
