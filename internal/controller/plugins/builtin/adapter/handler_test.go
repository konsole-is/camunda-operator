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

package adapter

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
)

func TestStorageContractRefValue(t *testing.T) {
	ref := StorageContractRef(clusterstorage.KindDatabase, KindDatabaseConfig, "orders")

	assert.Equal(t, pluginstartup.OutputStorage, ref.Output)
	assert.Equal(t, KindDatabaseConfig, ref.Kind)
	assert.Equal(t, "orders", ref.Name)
	assert.JSONEq(t, `{"database":"orders"}`, ref.OutputValue())
}

func TestOutputValueIsTheNameWithoutAValue(t *testing.T) {
	ref := ContractRef{Output: pluginstartup.OutputObjectStorageConfig, Kind: KindObjectStorageConfig, Name: "backups"}

	assert.Equal(t, "backups", ref.OutputValue())
}
