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

package storagewriter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	coordinationv1 "k8s.io/api/coordination/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func backup(name string) Writer {
	return Writer{
		Kind:      "DatabaseBackup",
		Namespace: "apps",
		Name:      name,
		UID:       types.UID("uid-" + name),
		Contract:  "rdbms|apps/pg/camunda",
	}
}

func TestARegisteredReaderIsAReaderOfItsKeyAndItsContract(t *testing.T) {
	ctx := context.Background()
	c := newClient(t)
	require.NoError(t, RegisterReader(ctx, c, c, claimNamespace, backend, claim, backup("dump")))

	byKey, err := Readers(ctx, c, claimNamespace, backend, claim, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"DatabaseBackup apps/dump"}, byKey)

	byContract, err := Readers(ctx, c, claimNamespace, "rdbms|moved:5432/camunda", claim, "rdbms|apps/pg/camunda")
	require.NoError(t, err)
	assert.Equal(t, []string{"DatabaseBackup apps/dump"}, byContract)
}

// A CamundaCluster starts beside a reader, and a backup does not wait for
// another backup.
func TestAReaderIsNoWriter(t *testing.T) {
	ctx := context.Background()
	c := newClient(t)
	reader := backup("dump")
	require.NoError(t, RegisterReader(ctx, c, c, claimNamespace, backend, claim, reader))

	live, err := Live(ctx, c, claimNamespace, backend, claim, reader.Contract, "a-cluster")
	require.NoError(t, err)
	assert.Empty(t, live)

	except, err := LiveExcept(ctx, c, claimNamespace, backend, claim, backup("other"))
	require.NoError(t, err)
	assert.Empty(t, except)

	var leases coordinationv1.LeaseList
	require.NoError(t, c.List(ctx, &leases))
	require.Len(t, leases.Items, 1)
	assert.False(t, IsWriterLease(&leases.Items[0]))
}

func TestAWriterIsNoReader(t *testing.T) {
	ctx := context.Background()
	c := newClient(t)
	require.NoError(t, Register(ctx, c, c, claimNamespace, backend, claim, restore("restore", "")))

	readers, err := Readers(ctx, c, claimNamespace, backend, claim, "")

	require.NoError(t, err)
	assert.Empty(t, readers)
}

func TestReleaseAllReadersEndsEveryReaderRegistrationOfTheUIDAndNoOther(t *testing.T) {
	ctx := context.Background()
	c := newClient(t)
	reader := backup("dump")
	writer := restore("restore", "")
	writer.UID = reader.UID
	require.NoError(t, RegisterReader(ctx, c, c, claimNamespace, backend, claim, reader))
	require.NoError(t, RegisterReader(ctx, c, c, claimNamespace, "rdbms|other:5432/camunda", claim, reader))
	require.NoError(t, RegisterReader(ctx, c, c, claimNamespace, backend, claim, backup("other")))
	require.NoError(t, Register(ctx, c, c, claimNamespace, backend, claim, writer))

	require.NoError(t, ReleaseAllReaders(ctx, c, c, claimNamespace, reader.UID))

	readers, err := Readers(ctx, c, claimNamespace, backend, claim, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"DatabaseBackup apps/other"}, readers)
	var writerLease coordinationv1.Lease
	require.NoError(
		t,
		c.Get(ctx, client.ObjectKey{Namespace: claimNamespace, Name: LeaseName(backend, writer.UID)}, &writerLease),
	)
}
