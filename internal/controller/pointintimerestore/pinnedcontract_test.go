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

package pointintimerestore

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
)

// A DatabaseConfig that was deleted and created again with the same name is
// another contract, so the chain that the restore validated no longer holds.
func TestPinnedChainFailsForADatabaseConfigCreatedAgain(t *testing.T) {
	storageWith := func(uid types.UID) *clusterstorage.Storage {
		config := &v1.DatabaseConfig{
			ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: "orders-db", UID: uid},
			Spec:       v1.DatabaseConfigSpec{ServerRef: "orders-pg", DatabaseName: "camunda"},
		}
		server := &v1.DatabaseServerConfig{
			ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: "orders-pg", UID: "server-uid"},
			Spec:       v1.DatabaseServerConfigSpec{Host: "orders-pg-rw", Port: 5432},
		}

		return &clusterstorage.Storage{
			Ref: clusterstorage.Ref{
				Kind:   clusterstorage.KindDatabase,
				Key:    types.NamespacedName{Namespace: "ns", Name: "orders-db"},
				Object: config,
			},
			Read: clusterstorage.Objects{DatabaseConfig: config, DatabaseServerConfig: server},
		}
	}
	pitr := &v1.PointInTimeRestore{
		Status: v1.PointInTimeRestoreStatus{Storage: pinnedChain(storageWith("first-uid"))},
	}

	require.NoError(t, pinnedChainCurrent(pitr, storageWith("first-uid"), pinExact))

	err := pinnedChainCurrent(pitr, storageWith("second-uid"), pinExact)
	assert.True(t, errors.Is(err, errChainChanged), "%v", err)
}

func TestPinnedContractKeysLeaveOutFinishedRestores(t *testing.T) {
	restoreIn := func(phase v1.PointInTimeRestorePhase, storage *v1.PointInTimeRestoreStorage) *v1.PointInTimeRestore {
		return &v1.PointInTimeRestore{
			ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: "pitr"},
			Status:     v1.PointInTimeRestoreStatus{Phase: phase, Storage: storage},
		}
	}
	pinned := &v1.PointInTimeRestoreStorage{DatabaseServerConfig: "server"}
	key := refindex.NamespacedKey("ns", "server")

	cases := []struct {
		name  string
		pitr  *v1.PointInTimeRestore
		wants []string
	}{
		{"a running restore", restoreIn(v1.PointInTimeRestoreRestoringDatabase, pinned), []string{key}},
		{"a completed restore", restoreIn(v1.PointInTimeRestoreCompleted, pinned), nil},
		{"a failed restore", restoreIn(v1.PointInTimeRestoreFailed, pinned), nil},
		{"a restore that pinned nothing", restoreIn(v1.PointInTimeRestorePending, nil), nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.wants, pinnedContractKeys(c.pitr))
		})
	}
}
