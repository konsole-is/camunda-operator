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

package v1

import (
	"regexp"
	"slices"
	"strings"
)

// MaxPostgresParameters is the most PostgreSQL parameters that a
// DatabaseServer and the CloudNativePG settings each hold. The markers on
// both fields state the same number. The limit is per field: a server runs
// the parameters of both, so status.parameters has no limit.
const MaxPostgresParameters = 64

// PostgresParameterNamePattern is the pattern that the name of a PostgreSQL
// parameter must match, as PostgresParameterNameMessage says. The
// configuration file of PostgreSQL reads no other name, and a key
// that holds a space or a line break can write a line of its own there.
const PostgresParameterNamePattern = `^[a-z_][a-z0-9_]*([.][a-z_][a-z0-9_]*)?$`

// PostgresParameterNameRule is the CEL rule of a map of PostgreSQL parameters
// that refuses a name that does not match PostgresParameterNamePattern. The
// CRDs cannot carry it: a map key has no length limit, so the cost of the rule
// exceeds the budget of the API server.
const PostgresParameterNameRule = "self.all(k, k.matches('" + PostgresParameterNamePattern + "'))"

// PostgresParameterNameMessage is the message of PostgresParameterNameRule.
const PostgresParameterNameMessage = "a parameter name holds only lower-case letters, digits, and _, " +
	"with at most one dot, and starts with a letter or _, also after the dot"

// PostgresParameterValueRule is the CEL rule of a map of PostgreSQL
// parameters that refuses a value with a control character, such as a line
// break, or a backslash. A line break in a value can write a line of its own
// in the configuration file of PostgreSQL. CloudNativePG 1.29.0 writes a
// value with a backslash in a form that PostgreSQL cannot read, and then
// PostgreSQL applies nothing of the file. The CRDs cannot carry the rule for
// the same reason as PostgresParameterNameRule.
const PostgresParameterValueRule = `self.all(k, !self[k].matches('[[:cntrl:]\\\\]'))`

// PostgresParameterValuePattern is the pattern that a PostgreSQL parameter
// value matches, as PostgresParameterValueRule requires. It refuses the same
// characters as the class [[:cntrl:]] of the rule, in a syntax that Go and
// JavaScript both read.
const PostgresParameterValuePattern = `^[^\x00-\x1f\x7f\\]*$`

// PostgresParameterValueMessage is the message of PostgresParameterValueRule.
const PostgresParameterValueMessage = "a parameter value must not hold a control character, " +
	"such as a line break, or a backslash"

// ReservedPostgresParameterPrefix starts the names that CloudNativePG keeps
// for itself in the configuration file of PostgreSQL. No parameter of a
// server can start with it.
const ReservedPostgresParameterPrefix = "cnpg."

// deniedPostgresParameters are the PostgreSQL parameters that the contract,
// the archive, the replication, and the rollback of a server depend on.
var deniedPostgresParameters = []string{
	"archive_command",
	"archive_library",
	"archive_mode",
	"hot_standby",
	"listen_addresses",
	"port",
	"primary_conninfo",
	"primary_slot_name",
	"recovery_target",
	"recovery_target_action",
	"recovery_target_inclusive",
	"recovery_target_lsn",
	"recovery_target_name",
	"recovery_target_time",
	"recovery_target_timeline",
	"recovery_target_xid",
	"restore_command",
	"ssl",
	"ssl_ca_file",
	"ssl_cert_file",
	"ssl_key_file",
	"synchronous_standby_names",
	"wal_level",
}

// deniedPostgresParametersTest is the CEL test of a key k that the denylist
// refuses.
var deniedPostgresParametersTest = "k in ['" + strings.Join(deniedPostgresParameters, "', '") +
	"'] || k.startsWith('" + ReservedPostgresParameterPrefix + "')"

// DeniedPostgresParametersRule is the CEL rule of a map of PostgreSQL
// parameters that refuses each name that the operator or the provider sets
// itself, and each name with ReservedPostgresParameterPrefix. The markers on
// DatabaseServerSpec.Parameters and on the settings of the CloudNativePG
// class state the same literal.
var DeniedPostgresParametersRule = "!self.exists(k, " + deniedPostgresParametersTest + ")"

// DeniedPostgresParametersMessage is the CEL message expression that goes
// with DeniedPostgresParametersRule. It names the first denied key of the map.
var DeniedPostgresParametersMessage = "'parameter ' + self.filter(k, " + deniedPostgresParametersTest +
	")[0] + ' belongs to the operator or the provider and cannot be set'"

var (
	postgresParameterName  = regexp.MustCompile(PostgresParameterNamePattern)
	postgresParameterValue = regexp.MustCompile(PostgresParameterValuePattern)
)

// DeniedPostgresParameters returns the names that DeniedPostgresParametersRule
// refuses, sorted, without the names of ReservedPostgresParameterPrefix. The
// caller owns the slice.
func DeniedPostgresParameters() []string {
	return slices.Clone(deniedPostgresParameters)
}

// DeniedPostgresParameter reports whether DeniedPostgresParametersRule
// refuses the parameter name.
func DeniedPostgresParameter(name string) bool {
	return slices.Contains(deniedPostgresParameters, name) || strings.HasPrefix(name, ReservedPostgresParameterPrefix)
}

// ValidPostgresParameterName reports whether name matches
// PostgresParameterNamePattern.
func ValidPostgresParameterName(name string) bool {
	return postgresParameterName.MatchString(name)
}

// ValidPostgresParameterValue reports whether value matches
// PostgresParameterValuePattern: no control character and no backslash.
func ValidPostgresParameterValue(value string) bool {
	return postgresParameterValue.MatchString(value)
}
