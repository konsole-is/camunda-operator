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
	"fmt"
	"strconv"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// Minor is a Camunda minor in the form "8.10".
type Minor string

// Compare returns -1 when m comes before other, 0 when they are the same
// minor, and 1 when m comes after other: "8.9" comes before "8.10". It
// returns an error when one of the two is not of the form major.minor.
func (m Minor) Compare(other Minor) (int, error) {
	a, err := m.parse()
	if err != nil {
		return 0, err
	}
	b, err := other.parse()
	if err != nil {
		return 0, err
	}

	return a.Compare(b), nil
}

func (m Minor) parse() (*semver.Version, error) {
	v, err := semver.StrictNewVersion(string(m) + ".0")
	if err != nil || v.Prerelease() != "" {
		return nil, fmt.Errorf("parsing Camunda minor %q: it is not of the form major.minor", string(m))
	}

	return v, nil
}

// The minors that the operator supports.
const (
	Minor89  Minor = "8.9"
	Minor810 Minor = "8.10"
)

// ESFloor is the lowest Elasticsearch version that a Camunda minor supports,
// per Elasticsearch major. Major8Minor 19 means 8.19, and Major9Minor 2 means
// 9.2.
type ESFloor struct {
	Major8Minor int
	Major9Minor int
}

// PostgresFloor is the lowest PostgreSQL major version that a Camunda minor
// supports, such as 15.
type PostgresFloor int

// AllowsVersion reports whether a PostgreSQL major version, such as "15",
// meets the floor. A version that is not a whole number, such as "15.2", does
// not meet it.
func (f PostgresFloor) AllowsVersion(version string) bool {
	major, err := strconv.Atoi(version)

	return err == nil && major >= int(f)
}

// ManagementComponents names the web applications of the management plane of
// a Camunda minor, next to Identity.
type ManagementComponents int

const (
	// ConsoleAndWebModeler is Console and Web Modeler, up to 8.9.
	ConsoleAndWebModeler ManagementComponents = iota
	// Hub replaces Console and Web Modeler from 8.10.
	Hub
)

// Facts are the facts of one Camunda minor.
type Facts struct {
	// Minor is the minor that these facts describe.
	Minor Minor
	// Elasticsearch is the lowest Elasticsearch version of the minor.
	Elasticsearch ESFloor
	// PostgresMajor is the lowest PostgreSQL major of the orchestration
	// cluster of the minor.
	PostgresMajor PostgresFloor
	// KeycloakFloor is the lowest Keycloak version of the management plane,
	// as a semver version.
	KeycloakFloor string
	// KeycloakCeil is the first Keycloak version that the management plane
	// does not support.
	KeycloakCeil string
	// Management names the components that a management plane of the minor
	// runs.
	Management ManagementComponents
}

// table holds one row per supported minor, in ascending order. Camunda 8.9
// supports Keycloak 26 only
// (https://docs.camunda.io/docs/reference/announcements-release-notes/890/890-announcements/#supported-environments).
var table = []Facts{
	{
		Minor:         Minor89,
		Elasticsearch: ESFloor{Major8Minor: 19, Major9Minor: 2},
		PostgresMajor: 14,
		KeycloakFloor: "26.0.0",
		KeycloakCeil:  "27.0.0",
		Management:    ConsoleAndWebModeler,
	},
	{
		Minor:         Minor810,
		Elasticsearch: ESFloor{Major8Minor: 19, Major9Minor: 4},
		PostgresMajor: 15,
		KeycloakFloor: "26.0.0",
		KeycloakCeil:  "27.0.0",
		Management:    Hub,
	},
}

// Supported returns an error when the minor of a Camunda version in the form
// major.minor.patch is not in the table. The error text names the version and
// the supported minors, and is fit for a condition message.
func Supported(version string) error {
	minor, err := MinorOf(version)
	if err == nil {
		if _, ok := FactsFor(minor); ok {
			return nil
		}
	}

	minors := make([]string, 0, len(table))
	for _, m := range Minors() {
		minors = append(minors, string(m))
	}

	return fmt.Errorf( //nolint:staticcheck // the text is a condition message, and Camunda is a name
		"Camunda %s is not supported: the operator supports %s", version, strings.Join(minors, " and "),
	)
}

// MinorOf returns the minor of a version in the form major.minor.patch, with
// an optional prerelease, such as "8.10.4" or "8.10.0-alpha1". It returns an
// error for any other form, such as "8.10" or "v8.10.4". The minor does not
// have to be supported.
func MinorOf(version string) (Minor, error) {
	v, err := semver.StrictNewVersion(version)
	if err != nil {
		return "", fmt.Errorf("parsing Camunda version %q: %w", version, err)
	}

	return Minor(fmt.Sprintf("%d.%d", v.Major(), v.Minor())), nil
}

// FactsFor returns the facts of a minor, and false when the operator does not
// support the minor.
func FactsFor(m Minor) (Facts, bool) {
	for _, f := range table {
		if f.Minor == m {
			return f, true
		}
	}

	return Facts{}, false
}

// Minors returns the supported minors in ascending order.
func Minors() []Minor {
	minors := make([]Minor, 0, len(table))
	for _, f := range table {
		minors = append(minors, f.Minor)
	}

	return minors
}

// LowestElasticsearchFloor returns the lowest Elasticsearch floor of all
// supported minors, per Elasticsearch major. A server that can serve a
// cluster of any supported minor must meet it.
func LowestElasticsearchFloor() ESFloor {
	lowest := table[0].Elasticsearch
	for _, f := range table[1:] {
		lowest.Major8Minor = min(lowest.Major8Minor, f.Elasticsearch.Major8Minor)
		lowest.Major9Minor = min(lowest.Major9Minor, f.Elasticsearch.Major9Minor)
	}

	return lowest
}

// LowestPostgresMajor returns the lowest PostgreSQL major of all supported
// minors. A server that can serve a cluster of any supported minor must meet
// it.
func LowestPostgresMajor() PostgresFloor {
	lowest := table[0].PostgresMajor
	for _, f := range table[1:] {
		lowest = min(lowest, f.PostgresMajor)
	}

	return lowest
}

// AllowsVersion reports whether an Elasticsearch version in the form
// major.minor.patch, such as "9.4.10", meets the floor. Each major before 8
// is below the floor, and each major after 9 meets it. A version that is not
// strict semantic versioning, such as "9.4", does not meet it.
func (f ESFloor) AllowsVersion(version string) bool {
	v, err := semver.StrictNewVersion(version)
	if err != nil {
		return false
	}

	switch {
	case v.Major() < 8:
		return false
	case v.Major() == 8:
		return v.Minor() >= uint64(f.Major8Minor)
	case v.Major() == 9:
		return v.Minor() >= uint64(f.Major9Minor)
	default:
		return true
	}
}
