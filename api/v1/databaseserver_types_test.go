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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// A class controller keeps its own state in status.provider, so a JSON object
// there must survive both the wire and the copy that a controller makes.
func TestDatabaseServerStatusRoundTripsProvider(t *testing.T) {
	t.Parallel()

	provider := `{"cluster":"orders-db-r1","archive":{"history":[{"serverName":"orders-db"}]}}`
	server := &v1.DatabaseServer{
		Status: v1.DatabaseServerStatus{Provider: &apiextensionsv1.JSON{Raw: []byte(provider)}},
	}

	data, err := json.Marshal(server)
	require.NoError(t, err)

	var decoded v1.DatabaseServer
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.NotNil(t, decoded.Status.Provider)
	assert.JSONEq(t, provider, string(decoded.Status.Provider.Raw))

	copied := server.DeepCopy()
	require.NotNil(t, copied.Status.Provider)
	assert.JSONEq(t, provider, string(copied.Status.Provider.Raw))

	copied.Status.Provider.Raw[0] = ' '
	assert.JSONEq(t, provider, string(server.Status.Provider.Raw), "the copy shares no memory with the original")
}

// Users match these reasons with kubectl wait, and a class controller outside
// this operator reports them. A changed string strands the old condition.
func TestDatabaseServerReasonVocabularyIsStable(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "ClassNotAccepted", v1.ReasonClassNotAccepted)
	assert.Equal(t, "SizeFormMissing", v1.ReasonSizeFormMissing)
	assert.Equal(t, "StorageSizeMissing", v1.ReasonStorageSizeMissing)
	assert.Equal(t, "BackupStorageMissing", v1.ReasonBackupStorageMissing)
}
