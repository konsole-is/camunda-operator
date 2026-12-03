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

	t.Run("names a value that PostgreSQL did not apply", func(t *testing.T) {
		var rejected map[string]components.RejectedParameter
		require.Eventually(
			t, func() bool {
				var err error
				rejected, err = settings.Rejected(ctx, conn, names)

				return err == nil && len(rejected) > 0
			}, 30*time.Second, 200*time.Millisecond,
		)

		require.Contains(t, rejected, "work_mem")
		assert.Equal(t, "lots", rejected["work_mem"].Value, "the value is the one in the file")
		assert.NotEmpty(t, rejected["work_mem"].Cause)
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
		assert.NotContains(t, rejected, "max_connections")
		assert.NotContains(t, rejected, "maintenance_work_mem")
		assert.NotContains(t, rejected, "statement_timeout", "a name that the files do not set is not rejected")
	})

	t.Run("credentials that the server rejects are an error", func(t *testing.T) {
		wrong := conn
		wrong.Password = "wrong"

		_, err := settings.Rejected(ctx, wrong, names)

		assert.Error(t, err)
	})
}
