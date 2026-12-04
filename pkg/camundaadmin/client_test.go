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

package camundaadmin_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/konsole-is/camunda-operator/pkg/camundaadmin"
	"github.com/konsole-is/camunda-operator/pkg/camundaadmin/camundaadmintest"
)

// newClient builds a client against a fresh fake.
func newClient(t *testing.T) (*camundaadmin.Client, *camundaadmintest.Server) {
	t.Helper()

	server := camundaadmintest.New()
	t.Cleanup(server.Close)

	client, err := camundaadmin.New(camundaadmin.Binding{Endpoint: server.URL(), Version: "8.9.9"})
	require.NoError(t, err)

	return client, server
}

func TestNewAcceptsTheSupportedMinorsOnly(t *testing.T) {
	tests := []struct {
		version string
		wantErr bool
	}{
		{"8.9.9", false},
		{"8.10.13", false},
		{"8.9", true},
		{"8.11.0", true},
		{"8.8.3", true},
		{"", true},
	}

	for _, tt := range tests {
		t.Run("version "+tt.version, func(t *testing.T) {
			_, err := camundaadmin.New(camundaadmin.Binding{Endpoint: "http://cluster:9600", Version: tt.version})
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.version)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNewRejectsEmptyEndpoint(t *testing.T) {
	_, err := camundaadmin.New(camundaadmin.Binding{Version: "8.9.9"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "endpoint")
}

func TestExportingPauseAndResume(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	require.NoError(t, client.PauseExporting(ctx, true))
	assert.Equal(t, "softPaused", server.Exporting())

	// Pausing again is success: the server-side operation is idempotent.
	require.NoError(t, client.PauseExporting(ctx, true))
	assert.Equal(t, 2, server.PauseCalls())

	require.NoError(t, client.ResumeExporting(ctx))
	assert.Equal(t, "running", server.Exporting())
}

// The exporting endpoints always answer HTTP 200. The outcome is the status
// field of the body: 204 succeeded, 500 failed. A client that reads the HTTP
// status alone reports every call as a success.
func TestExportingErrorsAreRejected(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	server.FailNext("resume", 1)
	err := client.ResumeExporting(ctx)
	require.ErrorIs(t, err, camundaadmin.ErrRejected)
	assert.Contains(t, err.Error(), "injected resume failure")
}

// A pause that fails may still have paused some partitions, so the caller
// must see the failure and resume. The cluster reports it as HTTP 200 with an
// envelope status of 500.
func TestExportingPartialPauseIsAFailure(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	server.FailNext("pause", 1)
	err := client.PauseExporting(ctx, true)

	require.ErrorIs(t, err, camundaadmin.ErrRejected)
	assert.Contains(t, err.Error(), "injected pause failure")
	// The cluster kept exporting. A caller that read the failure as success
	// would take a backup that log compaction can invalidate.
	assert.Equal(t, "running", server.Exporting())
}

func TestUnreachableEndpoint(t *testing.T) {
	ctx := context.Background()

	client, err := camundaadmin.New(camundaadmin.Binding{
		Endpoint: "http://127.0.0.1:1",
		Version:  "8.9.9",
	})
	require.NoError(t, err)

	err = client.PauseExporting(ctx, true)
	require.ErrorIs(t, err, camundaadmin.ErrUnreachable)
}

// The start answer names the scheduled snapshots. The documentation requires
// the caller to persist them with the backup id, so the client returns them
// instead of discarding the body.
func TestStartHistoryBackupReturnsTheScheduledSnapshots(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	scheduled, err := client.StartHistoryBackup(ctx, 42)
	require.NoError(t, err)
	assert.Equal(t, []string{camundaadmintest.HistorySnapshotName(42)}, scheduled)
	assert.Equal(t, 1, server.HistoryStarts(42))
}

// A duplicate history start is a conflict, not success. The client cannot
// know whether the existing backup is the caller's own with a lost response
// or another actor's under a reused id. If the client resolved it as
// success, it adopted a backup without ownership evidence. The caller
// decides from its own recorded state, like it does for the runtime start.
func TestStartHistoryBackupSurfacesTheDuplicateAsAConflict(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	_, err := client.StartHistoryBackup(ctx, 42)
	require.NoError(t, err)

	_, err = client.StartHistoryBackup(ctx, 42)
	require.ErrorIs(t, err, camundaadmin.ErrConflict)
	assert.Equal(t, 1, server.HistoryStarts(42))
}

func TestHistoryBackupStatus(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	status, err := client.HistoryBackupStatus(ctx, 42)
	require.NoError(t, err)
	assert.Equal(t, camundaadmin.StateDoesNotExist, status.State)

	_, err = client.StartHistoryBackup(ctx, 42)
	require.NoError(t, err)
	server.SetHistoryState(42, "COMPLETED", "")

	status, err = client.HistoryBackupStatus(ctx, 42)
	require.NoError(t, err)
	assert.Equal(t, camundaadmin.StateCompleted, status.State)
	require.NotEmpty(t, status.Details)
	assert.Equal(t, "COMPLETED", status.Details[0].State)
}

// The supplied id is what the snapshots and the status key on, so it is the
// id the client reports — even though the cluster echoes an id of its own.
func TestStartRuntimeBackupWithExplicitID(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	id := int64(1700000000)
	got, err := client.StartRuntimeBackup(ctx, &id)

	require.NoError(t, err)
	assert.Equal(t, id, got)
	assert.Equal(t, 1, server.RuntimeStarts(id))
}

// A conflict is never resolved by the client. An id "with the same or a
// higher id" already exists, and only the caller knows whether that id is its
// own — a backup re-entering on its recorded id may poll it, while one that
// just allocated a fresh id must fail instead of adopting another backup's
// artifacts.
func TestStartRuntimeBackupSurfacesConflict(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	id := int64(1700000000)
	_, err := client.StartRuntimeBackup(ctx, &id)
	require.NoError(t, err)

	_, err = client.StartRuntimeBackup(ctx, &id)
	require.ErrorIs(t, err, camundaadmin.ErrConflict)
	assert.Equal(t, 1, server.RuntimeStarts(id), "the conflicting call started nothing")
}

func TestStartRuntimeBackupConflictWithHigherIDFails(t *testing.T) {
	ctx := context.Background()
	client, _ := newClient(t)

	high := int64(2000)
	_, err := client.StartRuntimeBackup(ctx, &high)
	require.NoError(t, err)

	low := int64(1000)
	_, err = client.StartRuntimeBackup(ctx, &low)
	require.ErrorIs(t, err, camundaadmin.ErrConflict)
}

func TestStartRuntimeBackupGeneratesID(t *testing.T) {
	ctx := context.Background()
	client, _ := newClient(t)

	first, err := client.StartRuntimeBackup(ctx, nil)
	require.NoError(t, err)
	second, err := client.StartRuntimeBackup(ctx, nil)
	require.NoError(t, err)

	assert.Greater(t, second, first)
}

func TestRuntimeBackupStatus(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	id := int64(7)
	_, err := client.StartRuntimeBackup(ctx, &id)
	require.NoError(t, err)

	server.SetRuntimeState(id, "FAILED", "partition 1 lost quorum")

	status, err := client.RuntimeBackupStatus(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, camundaadmin.StateFailed, status.State)
	assert.Equal(t, "partition 1 lost quorum", status.FailureReason)
	require.NotEmpty(t, status.Details)
	assert.Equal(t, "1", status.Details[0].Name)
}

// Camunda 8.10 adds the physical tenant fields to the runtime answers. The
// client reads the same fields from them as from the 8.9 answers.
func TestRuntimeBackupOn810ReadsTheAnswersWithPhysicalTenants(t *testing.T) {
	ctx := context.Background()
	server := camundaadmintest.New()
	t.Cleanup(server.Close)
	server.ReportPhysicalTenants()
	client, err := camundaadmin.New(camundaadmin.Binding{Endpoint: server.URL(), Version: "8.10.13"})
	require.NoError(t, err)

	generated, err := client.StartRuntimeBackup(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, server.RuntimeStarts(generated))

	id := generated + 100
	got, err := client.StartRuntimeBackup(ctx, &id)
	require.NoError(t, err)
	assert.Equal(t, id, got)

	server.SetRuntimeState(id, "FAILED", "partition 1 lost quorum")
	status, err := client.RuntimeBackupStatus(ctx, id)
	require.NoError(t, err)
	want := camundaadmin.BackupStatus{
		ID:            id,
		State:         camundaadmin.StateFailed,
		FailureReason: "partition 1 lost quorum",
		Details:       []camundaadmin.Detail{{Name: "1", State: "FAILED", Reason: "partition 1 lost quorum"}},
	}
	assert.Equal(t, want, status)
}

// From 8.10 the runtime endpoints answer 503 while a partition is in
// recovery. The partition comes back by itself, so the call is one to wait
// out like an unreachable cluster, not a rejection that fails the backup.
func TestRuntimeCallsWhileAPartitionRecoversAreUnreachable(t *testing.T) {
	id := int64(11)
	calls := map[string]func(context.Context, *camundaadmin.Client) error{
		"runtimeStart": func(ctx context.Context, c *camundaadmin.Client) error {
			_, err := c.StartRuntimeBackup(ctx, &id)
			return err
		},
		"runtimeStatus": func(ctx context.Context, c *camundaadmin.Client) error {
			_, err := c.RuntimeBackupStatus(ctx, id)
			return err
		},
		"runtimeDelete": func(ctx context.Context, c *camundaadmin.Client) error {
			return c.DeleteRuntimeBackup(ctx, id)
		},
	}

	for op, call := range calls {
		t.Run(op, func(t *testing.T) {
			ctx := context.Background()
			client, server := newClient(t)
			server.RecoverNext(op, 1)

			err := call(ctx, client)
			require.ErrorIs(t, err, camundaadmin.ErrUnreachable)
			assert.NotErrorIs(t, err, camundaadmin.ErrRejected)
			assert.Contains(t, err.Error(), "returned 503")
			assert.Contains(t, err.Error(), "Partition 1 is currently in recovery mode.")

			assert.NoError(t, call(ctx, client), "the call succeeds once the partition recovered")
		})
	}
}

// The runtime endpoints answer 409 with a fixed message while the cluster
// scales, the same status as a real id conflict. The scaling ends by itself,
// so the call is one to wait out, and never ErrConflict.
func TestRuntimeCallsWhileTheClusterScalesAreUnreachable(t *testing.T) {
	id := int64(12)
	calls := map[string]func(context.Context, *camundaadmin.Client) error{
		"runtimeStart": func(ctx context.Context, c *camundaadmin.Client) error {
			_, err := c.StartRuntimeBackup(ctx, &id)
			return err
		},
		"runtimeStatus": func(ctx context.Context, c *camundaadmin.Client) error {
			_, err := c.RuntimeBackupStatus(ctx, id)
			return err
		},
		"runtimeDelete": func(ctx context.Context, c *camundaadmin.Client) error {
			return c.DeleteRuntimeBackup(ctx, id)
		},
	}

	for op, call := range calls {
		t.Run(op, func(t *testing.T) {
			ctx := context.Background()
			client, server := newClient(t)
			server.ScaleNext(op, 1)

			err := call(ctx, client)
			require.ErrorIs(t, err, camundaadmin.ErrUnreachable)
			assert.NotErrorIs(t, err, camundaadmin.ErrConflict)
			assert.NotErrorIs(t, err, camundaadmin.ErrRejected)
			assert.Contains(t, err.Error(), "scaling is in progress")

			assert.NoError(t, call(ctx, client), "the call succeeds once the scaling is done")
		})
	}
}

func TestDeleteRuntimeBackupIsIdempotent(t *testing.T) {
	ctx := context.Background()
	client, server := newClient(t)

	id := int64(9)
	_, err := client.StartRuntimeBackup(ctx, &id)
	require.NoError(t, err)

	// A backup in progress cannot be deleted; the finalizer waits for a
	// terminal state first.
	require.ErrorIs(t, client.DeleteRuntimeBackup(ctx, id), camundaadmin.ErrRejected)

	server.SetRuntimeState(id, "COMPLETED", "")
	require.NoError(t, client.DeleteRuntimeBackup(ctx, id))
	assert.Nil(t, server.RuntimeBackup(id))

	// Deleting an absent backup is success for the re-entrant finalizer.
	assert.NoError(t, client.DeleteRuntimeBackup(ctx, id))

	// The id of a deleted backup is never reusable.
	_, err = client.StartRuntimeBackup(ctx, &id)
	require.ErrorIs(t, err, camundaadmin.ErrConflict)
}

// A rejection carries the response body so the operator can read why. A body
// that is far larger than a condition allows must not travel whole into the
// error, or every status flush that carries it is refused.
func TestRejectedErrorBoundsTheBody(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write(bytes.Repeat([]byte("x"), 100_000))
	}))
	t.Cleanup(server.Close)
	client, err := camundaadmin.New(camundaadmin.Binding{Endpoint: server.URL, Version: "8.9.9"})
	require.NoError(t, err)

	err = client.ResumeExporting(ctx)
	require.ErrorIs(t, err, camundaadmin.ErrRejected)
	assert.Less(t, len(err.Error()), 2_000)
	assert.Contains(t, err.Error(), "(truncated, 100000 bytes)")
}

func TestRejectedErrorKeepsASmallBodyWhole(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("  the exporter is not ready  "))
	}))
	t.Cleanup(server.Close)
	client, err := camundaadmin.New(camundaadmin.Binding{Endpoint: server.URL, Version: "8.9.9"})
	require.NoError(t, err)

	err = client.ResumeExporting(ctx)
	require.ErrorIs(t, err, camundaadmin.ErrRejected)
	assert.True(t, strings.HasSuffix(err.Error(), "returned 500: the exporter is not ready"), err.Error())
	assert.NotContains(t, err.Error(), "truncated")
}
