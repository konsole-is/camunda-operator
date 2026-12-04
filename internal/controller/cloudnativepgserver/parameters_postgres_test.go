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

package cloudnativepgserver

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// CloudNativePG writes the parameters of a cluster into the configuration
// files of PostgreSQL and reloads it. These cases write the same file by hand
// and read it back as the controller does.
func TestPrimarySettingsAgainstPostgres(t *testing.T) {
	container, conn := startArchivingPostgres(t)
	ctx := t.Context()
	settings := primarySettings{}

	inContainer(
		t, container, "sh", "-c",
		`printf "%s\n" "work_mem = 'lots'" "maintenance_work_mem = '64MB'" "max_connections = 150" `+
			`>> "$PGDATA/postgresql.conf"`,
	)
	inContainer(t, container, "gosu", "postgres", "psql", "-h", "/var/run/postgresql", "-c", "SELECT pg_reload_conf()")

	names := []string{"work_mem", "maintenance_work_mem", "max_connections", "statement_timeout"}

	t.Run("names a value that PostgreSQL did not apply", func(t *testing.T) {
		var rejected RejectedSettings
		require.Eventually(
			t, func() bool {
				var err error
				rejected, err = settings.Rejected(ctx, conn, names)

				return err == nil && len(rejected.Parameters) > 0
			}, 30*time.Second, 200*time.Millisecond,
		)

		require.Contains(t, rejected.Parameters, "work_mem")
		assert.Equal(t, "lots", rejected.Parameters["work_mem"].Value, "the value is the one in the file")
		assert.NotEmpty(t, rejected.Parameters["work_mem"].Cause)
		assert.Empty(t, rejected.FileErrors)
	})

	t.Run("leaves out a value that waits for a restart, and a value that applied", func(t *testing.T) {
		// PostgreSQL marks the new max_connections with an error too, so
		// the case holds only while it does.
		pending := inContainer(
			t, container, "gosu", "postgres", "psql", "-h", "/var/run/postgresql", "-At", "-c",
			"SELECT error IS NOT NULL FROM pg_file_settings WHERE name = 'max_connections' ORDER BY seqno DESC LIMIT 1",
		)
		require.Contains(t, pending, "t")

		rejected, err := settings.Rejected(ctx, conn, names)

		require.NoError(t, err)
		assert.NotContains(t, rejected.Parameters, "max_connections")
		assert.NotContains(t, rejected.Parameters, "maintenance_work_mem")
		assert.NotContains(
			t, rejected.Parameters, "statement_timeout", "a name that the files do not set is not rejected",
		)
	})

	t.Run("credentials that the server rejects are an error", func(t *testing.T) {
		wrong := conn
		wrong.Password = "wrong"

		_, err := settings.Rejected(ctx, wrong, names)

		assert.Error(t, err)
	})

	// CloudNativePG 1.29.0 writes a value with a backslash as E'...', which
	// the lexer of the configuration file cannot read. The row of that line
	// names no parameter, and PostgreSQL applies nothing of the file.
	t.Run("reports a line that names no parameter", func(t *testing.T) {
		inContainer(
			t, container, "sh", "-c", `printf "%s\n" "work_mem =  E'1\\\\MB'" >> "$PGDATA/postgresql.conf"`,
		)
		inContainer(
			t, container, "gosu", "postgres", "psql", "-h", "/var/run/postgresql", "-c", "SELECT pg_reload_conf()",
		)

		var rejected RejectedSettings
		require.Eventually(
			t, func() bool {
				var err error
				rejected, err = settings.Rejected(ctx, conn, names)

				return err == nil && len(rejected.FileErrors) > 0
			}, 30*time.Second, 200*time.Millisecond,
		)

		assert.Contains(t, rejected.FileErrors[0], "postgresql.conf line")
		assert.Contains(t, rejected.FileErrors[0], "syntax error")
	})
}
