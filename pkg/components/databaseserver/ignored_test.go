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

package databaseserver

import (
	"testing"

	"github.com/stretchr/testify/assert"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestIgnoredFieldsListsTheFormsTheClassDoesNotRead(t *testing.T) {
	t.Parallel()

	spec := resolveServer().Spec
	spec.Size.InstanceClass = "db.t4g.medium"
	spec.Storage.Encryption = &v1.DatabaseServerEncryption{KeyRef: "arn:aws:kms:eu-west-1:1:key/orders"}

	assert.Equal(t, []string{"size.instanceClass", "storage.encryption"}, IgnoredFields(spec))
}

func TestIgnoredFieldsListsBackupStorageWithoutPITR(t *testing.T) {
	t.Parallel()

	spec := resolveServer().Spec
	spec.BackupStorage = &v1.DatabaseServerBackupStorage{ObjectStorageRef: "orders-backups"}
	assert.Equal(t, []string{"backupStorage"}, IgnoredFields(spec))

	spec.PITR = &v1.DatabaseServerPITR{RetentionDays: 7}
	assert.Empty(t, IgnoredFields(spec), "pitr reads the bucket")
}

func TestIgnoredFieldsNeverListsAnUnsetField(t *testing.T) {
	t.Parallel()

	assert.Empty(t, IgnoredFields(resolveServer().Spec))
	assert.Empty(t, IgnoredFields(v1.DatabaseServerSpec{}))
}
