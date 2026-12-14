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

package eck

import (
	"testing"

	"github.com/stretchr/testify/assert"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestIgnoredFieldsListsTheFormsTheClassDoesNotRead(t *testing.T) {
	t.Parallel()

	spec := resolveServer().Spec
	spec.Size.InstanceClass = "m6g.large.search"
	spec.Storage.Encryption = &v1.ServerStorageEncryption{KeyRef: "arn:aws:kms:eu-west-1:1:key/orders"}

	assert.Equal(t, []string{"size.instanceClass", "storage.encryption"}, IgnoredFields(spec))
}

// The class registers a snapshot repository in the bucket of backupStorage,
// so the field is read and never listed.
func TestIgnoredFieldsNeverListsAFieldTheClassReads(t *testing.T) {
	t.Parallel()

	spec := resolveServer().Spec
	spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: "orders-backups"}
	spec.Identity = &v1.ServerIdentity{ServiceAccountName: "orders-es"}
	spec.Instances = new(int32(3))
	spec.ReleaseRef = "camunda-8-10"
	spec.Suspend = true

	assert.Empty(t, IgnoredFields(spec))
}

func TestIgnoredFieldsNeverListsAnUnsetField(t *testing.T) {
	t.Parallel()

	assert.Empty(t, IgnoredFields(resolveServer().Spec))
	assert.Empty(t, IgnoredFields(v1.SearchServerSpec{}))
}
