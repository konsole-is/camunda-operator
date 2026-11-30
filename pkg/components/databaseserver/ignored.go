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
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// IgnoredFields returns the fields of spec that are set and that the
// CloudNativePG controller does not use, sorted, as paths from spec. A field
// that is not set is never listed.
func IgnoredFields(spec v1.DatabaseServerSpec) []string {
	var ignored []string
	if spec.BackupStorage != nil && spec.PITR == nil {
		ignored = append(ignored, "backupStorage")
	}
	if spec.Size != nil && spec.Size.InstanceClass != "" {
		ignored = append(ignored, "size.instanceClass")
	}
	if spec.Storage != nil && spec.Storage.Encryption != nil {
		ignored = append(ignored, "storage.encryption")
	}

	return ignored
}
