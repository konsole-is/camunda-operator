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

package camundaadmin

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
)

// sourceDirEnv names a local clone of camunda/camunda that holds the tags of
// sourceTags. The scan is skipped without it.
const sourceDirEnv = "CAMUNDA_SOURCE_DIR"

// sourceTags are the tags of camunda/camunda that the scan reads, one per
// supported minor. CAMUNDA_SOURCE_REF_<major>_<minor>, such as
// CAMUNDA_SOURCE_REF_8_10, names another ref for one minor.
var sourceTags = map[camundaversion.Minor]string{
	camundaversion.Minor89:  "8.9.31",
	camundaversion.Minor810: "8.10.13",
}

// The two answers of 409 of the runtime backup endpoints: a scaling cluster,
// with a literal message, and an id conflict, with the message of the
// exception.
const (
	backupEndpoint = "dist/src/main/java/io/camunda/zeebe/shared/management/BackupEndpoint.java"
	idConflict     = "zeebe/backup/src/main/java/io/camunda/zeebe/backup/client/api/BackupAlreadyExistException.java"
)

// The client tells a scaling cluster from an id conflict by the start of the
// message of the 409. The scan fails when Camunda moves that text, or when the
// id conflict starts to answer with it too.
func TestScalingRejectionMatchesTheCamundaSource(t *testing.T) {
	t.Parallel()

	dir := os.Getenv(sourceDirEnv)
	if dir == "" {
		t.Skipf("%s is not set", sourceDirEnv)
	}

	for _, m := range camundaversion.Minors() {
		t.Run(string(m), func(t *testing.T) {
			ref := sourceTag(t, m)
			read := func(path string) string {
				t.Helper()

				out, err := exec.Command("git", "-C", dir, "show", ref+":"+path).Output()
				require.NoError(t, err, "reading %s at %s", path, ref)

				return string(out)
			}

			assert.Contains(t, read(backupEndpoint), `"`+scalingRejection+`.`)
			assert.NotContains(t, read(idConflict), scalingRejection)
		})
	}
}

// sourceTag returns the ref that the scan reads for the minor m.
func sourceTag(t *testing.T, m camundaversion.Minor) string {
	t.Helper()

	if ref := os.Getenv("CAMUNDA_SOURCE_REF_" + strings.ReplaceAll(string(m), ".", "_")); ref != "" {
		return ref
	}
	ref, ok := sourceTags[m]
	require.True(t, ok, "sourceTags has no tag for the minor %s", m)

	return ref
}
