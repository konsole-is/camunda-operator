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

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
)

// Existing objects carry these condition types in their status, and users
// match them with kubectl wait. A changed string strands the old condition.
func TestComponentConditionTypesKeepTheirStoredStrings(t *testing.T) {
	cases := []struct{ got, want string }{
		{providersv1.ConditionCredentialsReady, "CredentialsReady"},
		{providersv1.ConditionElasticsearchReady, "ElasticsearchReady"},
		{providersv1.ConditionStorageContractReady, "StorageContractReady"},
		{providersv1.ConditionKeystoreReady, "KeystoreReady"},
		{providersv1.ConditionSnapshotRepositoryReady, "SnapshotRepositoryReady"},
		{providersv1.ConditionMetricsReady, "MetricsReady"},
	}

	for _, c := range cases {
		assert.Equal(t, c.want, c.got)
	}
}
