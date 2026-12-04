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
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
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

	t.Run("gives the value in the file and why PostgreSQL did not apply it", func(t *testing.T) {
		var files FileSettings
		require.Eventually(
			t, func() bool {
				var err error
				files, err = settings.Read(ctx, conn, names)

				return err == nil && files.Parameters["work_mem"].Error != ""
			}, 30*time.Second, 200*time.Millisecond,
		)

		assert.Equal(t, "lots", files.Parameters["work_mem"].Value, "the value is the one in the file")
		assert.False(t, files.Parameters["work_mem"].PendingRestart)
		assert.Empty(t, files.FileErrors)
	})

	t.Run("marks a value that waits for a restart, and a value that applied", func(t *testing.T) {
		files, err := settings.Read(ctx, conn, names)

		require.NoError(t, err)
		// PostgreSQL marks the new max_connections with an error too, so
		// the case holds only while it does.
		assert.NotEmpty(t, files.Parameters["max_connections"].Error)
		assert.True(t, files.Parameters["max_connections"].PendingRestart)
		assert.Equal(t, components.FileSetting{Value: "64MB"}, files.Parameters["maintenance_work_mem"])
		assert.NotContains(t, files.Parameters, "statement_timeout", "the files do not set it")

		rejected, written := components.CheckFileSettings(
			map[string]string{"work_mem": "lots", "max_connections": "150", "maintenance_work_mem": "64MB"},
			files.Parameters,
		)
		assert.True(t, written)
		assert.Equal(t, []string{"work_mem"}, slices.Collect(maps.Keys(rejected)))
	})

	t.Run("credentials that the server rejects are an error", func(t *testing.T) {
		wrong := conn
		wrong.Password = "wrong"

		_, err := settings.Read(ctx, wrong, names)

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

		var rejected FileSettings
		require.Eventually(
			t, func() bool {
				var err error
				rejected, err = settings.Read(ctx, conn, names)

				return err == nil && len(rejected.FileErrors) > 0
			}, 30*time.Second, 200*time.Millisecond,
		)

		assert.Contains(t, rejected.FileErrors[0], "postgresql.conf line")
		assert.Contains(t, rejected.FileErrors[0], "syntax error")
	})
}
