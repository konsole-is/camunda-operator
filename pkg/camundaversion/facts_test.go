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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFactsPerMinor(t *testing.T) {
	f89, ok := FactsFor(Minor89)
	require.True(t, ok)
	assert.Equal(t, Minor89, f89.Minor)
	assert.Equal(t, ESFloor{Major8Minor: 19, Major9Minor: 2}, f89.Elasticsearch)
	assert.Equal(t, PostgresFloor(14), f89.PostgresMajor)
	assert.Equal(t, "26.0.0", f89.KeycloakFloor)
	assert.Equal(t, "27.0.0", f89.KeycloakCeil)
	assert.Equal(t, ConsoleAndWebModeler, f89.Management)

	f810, ok := FactsFor(Minor810)
	require.True(t, ok)
	assert.Equal(t, Minor810, f810.Minor)
	assert.Equal(t, ESFloor{Major8Minor: 19, Major9Minor: 4}, f810.Elasticsearch)
	assert.Equal(t, PostgresFloor(15), f810.PostgresMajor)
	assert.Equal(t, "26.0.0", f810.KeycloakFloor)
	assert.Equal(t, "27.0.0", f810.KeycloakCeil)
	assert.Equal(t, Hub, f810.Management)
}

func TestFactsForUnknownMinor(t *testing.T) {
	for _, m := range []Minor{"8.8", "8.11", ""} {
		_, ok := FactsFor(m)
		assert.False(t, ok, m)
	}
}

func TestMinorsAscending(t *testing.T) {
	assert.Equal(t, []Minor{Minor89, Minor810}, Minors())
}

func TestMinorsReturnsACopy(t *testing.T) {
	Minors()[0] = "9.9"
	assert.Equal(t, []Minor{Minor89, Minor810}, Minors())
}

func TestLowestFloorsAcrossMinors(t *testing.T) {
	assert.Equal(t, ESFloor{Major8Minor: 19, Major9Minor: 2}, LowestElasticsearchFloor())
	assert.Equal(t, PostgresFloor(14), LowestPostgresMajor())
}

func TestMinorOf(t *testing.T) {
	for version, want := range map[string]Minor{
		"8.9.0":         Minor89,
		"8.9.31":        Minor89,
		"8.10.13":       Minor810,
		"8.11.0":        "8.11",
		"8.10.0-alpha1": Minor810,
	} {
		got, err := MinorOf(version)
		require.NoError(t, err, version)
		assert.Equal(t, want, got, version)
	}
}

func TestMinorOfRejectsAVersionThatIsNotMajorMinorPatch(t *testing.T) {
	for _, version := range []string{"", "8.10", "8", "v8.10.4", "latest", "8.10.x"} {
		_, err := MinorOf(version)
		assert.Error(t, err, version)
	}
}

func TestSupported(t *testing.T) {
	for v, ok := range map[string]bool{
		"8.9.0": true, "8.9.23": true, "8.10.4": true, "8.10.13": true,
		"8.8.9": false, "8.11.0": false, "9.0.0": false, "8.10": false, "": false,
	} {
		assert.Equal(t, ok, Supported(v) == nil, v)
	}
}

func TestSupportedNamesTheVersionAndTheSupportedMinors(t *testing.T) {
	err := Supported("8.11.0")
	require.Error(t, err)
	assert.Equal(t, "Camunda 8.11.0 is not supported: the operator supports 8.9 and 8.10", err.Error())
}

func TestESFloorAllowsVersion(t *testing.T) {
	f := ESFloor{Major8Minor: 19, Major9Minor: 4}
	for version, want := range map[string]bool{
		"8.19.0": true, "8.20.1": true, "8.18.3": false,
		"9.2.8": false, "9.3.0": false, "9.4.0": true, "9.5.2": true,
		"10.0.0": true, "7.17.0": false,
		"9.4": false, "v9.4.0": false, "latest": false, "": false,
	} {
		assert.Equal(t, want, f.AllowsVersion(version), version)
	}
}

func TestPostgresFloorAllowsVersion(t *testing.T) {
	f := PostgresFloor(15)
	for version, want := range map[string]bool{
		"15": true, "17": true, "14": false,
		"15.2": false, "latest": false, "": false,
	} {
		assert.Equal(t, want, f.AllowsVersion(version), version)
	}
}

func TestMinorCompare(t *testing.T) {
	for _, tt := range []struct {
		a, b Minor
		want int
	}{
		{Minor89, Minor810, -1},
		{Minor810, Minor89, 1},
		{Minor810, Minor810, 0},
		{"8.10", "9.0", -1},
		{"8.11", Minor810, 1},
	} {
		got, err := tt.a.Compare(tt.b)
		require.NoError(t, err, tt.a+" "+tt.b)
		assert.Equal(t, tt.want, got, tt.a+" "+tt.b)
	}
}

func TestMinorCompareRefusesAMinorThatDoesNotParse(t *testing.T) {
	for _, bad := range []Minor{"", "8", "8.x", "8.10.1", "v8.10", "8.-1"} {
		_, err := bad.Compare(Minor89)
		assert.Error(t, err, bad)

		_, err = Minor89.Compare(bad)
		assert.Error(t, err, bad)
	}
}
