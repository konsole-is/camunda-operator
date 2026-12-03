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
	"slices"
	"strings"
)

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

// deniedPostgresParametersList is the denied names as a CEL list literal.
var deniedPostgresParametersList = "['" + strings.Join(deniedPostgresParameters, "', '") + "']"

// DeniedPostgresParametersRule is the CEL rule of a map of PostgreSQL
// parameters that refuses each name of DeniedPostgresParameters. The markers
// on DatabaseServerSpec.Parameters and on the settings of the CloudNativePG
// class state the same literal.
//
// The rule compares the keys with fixed names only. A key has no length
// limit, so a rule that reads each character of a key does not fit the cost
// budget of the API server.
var DeniedPostgresParametersRule = "!self.exists(k, k in " + deniedPostgresParametersList + ")"

// DeniedPostgresParametersMessage is the CEL message expression that goes
// with DeniedPostgresParametersRule. It names the first denied key of the map.
var DeniedPostgresParametersMessage = "'parameter ' + self.filter(k, k in " + deniedPostgresParametersList +
	")[0] + ' belongs to the operator or the provider and cannot be set'"

// DeniedPostgresParameters returns the names of the PostgreSQL parameters
// that no DatabaseServer and no class settings can set, sorted. The result is
// a copy.
func DeniedPostgresParameters() []string {
	return slices.Clone(deniedPostgresParameters)
}
