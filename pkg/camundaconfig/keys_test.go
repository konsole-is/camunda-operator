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

package camundaconfig

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
)

func TestDeclaredForHoldsTheKeysOfEveryMinor(t *testing.T) {
	t.Parallel()

	for _, m := range camundaversion.Minors() {
		assert.Contains(t, DeclaredFor(m), KeyDefaultRolesConnectorsClients, m)
		assert.True(t, IsDeclaredFor(m, KeyDefaultRolesConnectorsClients.Env()), m)
		assert.True(t, IsDeclaredFor(m, "CAMUNDA_SECURITY_INITIALIZATION_USERS_3_EMAIL"), m)
		assert.True(t, IsDeclaredFor(m, EnvSpringProfilesActive), m)
		assert.False(t, IsDeclaredFor(m, "CAMUNDA_MODE"), m)
	}
}

func TestDeclaredForIsSorted(t *testing.T) {
	t.Parallel()

	for _, m := range camundaversion.Minors() {
		assert.IsNonDecreasing(t, DeclaredFor(m), m)
	}
}

func TestKeysInHonorsTheRangeOfMinors(t *testing.T) {
	t.Parallel()

	const (
		always Key = "test.always"
		since  Key = "test.since-8-10"
		until  Key = "test.until-8-10"
	)
	keys := []declaredKey{
		{Key: always},
		{Key: since, Since: camundaversion.Minor810},
		{Key: until, Until: camundaversion.Minor810},
	}

	assert.Equal(t, []Key{always, until}, keysIn(keys, camundaversion.Minor89))
	assert.Equal(t, []Key{always, since}, keysIn(keys, camundaversion.Minor810))
	assert.Equal(t, []Key{always, since}, keysIn(keys, "8.11"), "a later minor keeps a key with no end")
}

func TestDeclaredIsEveryKeyOfAnyMinor(t *testing.T) {
	t.Parallel()

	var union []Key
	for _, m := range camundaversion.Minors() {
		for _, k := range DeclaredFor(m) {
			if !slices.Contains(union, k) {
				union = append(union, k)
			}
		}
	}

	assert.ElementsMatch(t, union, Declared())
}

func TestKeysInGivesAMinorThatDoesNotParseOnlyTheKeysOfEveryMinor(t *testing.T) {
	t.Parallel()

	keys := []declaredKey{
		{Key: "test.always"},
		{Key: "test.since-8-10", Since: camundaversion.Minor810},
		{Key: "test.until-8-10", Until: camundaversion.Minor810},
	}

	assert.Equal(t, []Key{"test.always"}, keysIn(keys, "8.x"))
}

func TestDeclaredBoundsAreMinors(t *testing.T) {
	t.Parallel()

	for _, d := range declared {
		for _, bound := range []camundaversion.Minor{d.Since, d.Until} {
			if bound == "" {
				continue
			}
			_, err := bound.Compare(camundaversion.Minor89)
			assert.NoError(t, err, d.Key)
		}
	}
}
