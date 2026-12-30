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

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestManagementRelease(t *testing.T) {
	t.Parallel()
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	obj, err := scheme.New(v1.GroupVersion.WithKind("CamundaManagementRelease"))
	require.NoError(t, err)
	const raw = `{"spec":{"identity":{"version":"8.10.7"},"hub":{"version":"8.10.9","restapi":{"extraEnv":[{"name":"LOG_LEVEL","value":"INFO"}]}},"databaseServer":{"version":"17"}}}`
	require.NoError(t, json.Unmarshal([]byte(raw), obj))
	data, err := json.Marshal(obj.DeepCopyObject())
	require.NoError(t, err)
	assert.JSONEq(t, raw, string(data))
}

func TestManagementReleaseReferences(t *testing.T) {
	t.Parallel()
	for _, obj := range []any{&v1.CamundaManagementClusterSpec{}, &v1.DatabaseServerSpec{}} {
		key := "releaseRef"
		if _, ok := obj.(*v1.DatabaseServerSpec); ok {
			key = "managementReleaseRef"
		}
		require.NoError(t, json.Unmarshal([]byte(`{"`+key+`":"plane-8-10"}`), obj))
		data, err := json.Marshal(obj)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"`+key+`":"plane-8-10"`)
	}
}
