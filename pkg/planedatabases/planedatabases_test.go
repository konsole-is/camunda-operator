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

package planedatabases

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestComponentsKeepTheOrderOfAll(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []Component{Keycloak, Identity, WebModeler, Hub}, Components())
}

// Two components with one name would publish one output or fill one field
// twice.
func TestEachComponentHasNamesOfItsOwn(t *testing.T) {
	t.Parallel()

	columns := map[string]func(Database) string{
		"component":  func(d Database) string { return string(d.Component) },
		"title":      func(d Database) string { return d.Title },
		"output":     func(d Database) string { return d.Output },
		"field path": func(d Database) string { return d.FieldPath },
	}

	for column, value := range columns {
		assertUnique(t, All, column, value)
	}
}

// Two Databases with one name or one logical database would write one
// object or one database twice.
func TestEachDatabaseHasNamesOfItsOwn(t *testing.T) {
	t.Parallel()

	var databases []Database
	for _, c := range Distinct() {
		databases = append(databases, Of(c))
	}

	assertUnique(t, databases, "name suffix", func(d Database) string { return d.NameSuffix })
	assertUnique(t, databases, "logical name", func(d Database) string { return d.LogicalName })
}

func assertUnique(t *testing.T, databases []Database, column string, value func(Database) string) {
	t.Helper()

	seen := map[string]bool{}
	for _, d := range databases {
		v := value(d)
		assert.NotEmpty(t, v, "%s of %s", column, d.Component)
		assert.False(t, seen[v], "%s %q of %s is not unique", column, v, d.Component)
		seen[v] = true
	}
}

// A plane that moves from Web Modeler to Hub keeps the data of Web Modeler.
func TestHubUsesTheDatabaseOfWebModeler(t *testing.T) {
	t.Parallel()

	hub, webModeler := Of(Hub), Of(WebModeler)

	assert.True(t, Shares(Hub, WebModeler))
	assert.Equal(t, webModeler.NameSuffix, hub.NameSuffix)
	assert.Equal(t, webModeler.LogicalName, hub.LogicalName)
	assert.Equal(t, "hubDatabaseConfig", hub.Output)
	assert.Equal(t, "spec.hub.databaseConfigRef", hub.FieldPath)
}

func TestSharesOnlyTheDatabaseOfOneName(t *testing.T) {
	t.Parallel()

	assert.True(t, Shares(Identity, Identity))
	assert.False(t, Shares(Identity, WebModeler))
	assert.False(t, Shares(Hub, Keycloak))
	assert.False(t, Shares("console", "console"), "a component that is not in All shares none")
}

func TestDistinctNamesTheFirstComponentOfEachDatabase(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []Component{Keycloak, Identity, WebModeler}, Distinct())
}

func TestOfReturnsTheDatabaseOfTheComponent(t *testing.T) {
	t.Parallel()

	d := Of(WebModeler)

	assert.Equal(t, WebModeler, d.Component)
	assert.Equal(t, "webModelerDatabaseConfig", d.Output)
	assert.Equal(t, "web-modeler", d.NameSuffix)
	assert.Equal(t, "web_modeler", d.LogicalName)
	assert.Equal(t, "spec.webModeler.databaseConfigRef", d.FieldPath)
}

func TestOfAnUnknownComponentIsTheZeroDatabase(t *testing.T) {
	t.Parallel()

	assert.Equal(t, Database{}, Of("console"))
}

func TestOutputDescriptionNamesTheTitle(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "The name of the DatabaseConfig of Management Identity.", Of(Identity).OutputDescription())
}
