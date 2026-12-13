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

package v1_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// Users match these reasons with kubectl wait, and a class controller outside
// this operator reports them. A changed string strands the old condition.
func TestDatabaseServerReasonVocabularyIsStable(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "ClassNotAccepted", v1.ReasonClassNotAccepted)
	assert.Equal(t, "SizeFormMissing", v1.ReasonSizeFormMissing)
	assert.Equal(t, "StorageSizeMissing", v1.ReasonStorageSizeMissing)
	assert.Equal(t, "BackupStorageMissing", v1.ReasonBackupStorageMissing)
}
