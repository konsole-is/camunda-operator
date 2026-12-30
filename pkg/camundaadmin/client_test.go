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

// exportingCalls are the two calls of the exporting endpoints.
var exportingCalls = map[string]func(context.Context, *camundaadmin.Client) error{
	"pause": func(ctx context.Context, c *camundaadmin.Client) error {
		return c.PauseExporting(ctx, true)
	},
	"resume": func(ctx context.Context, c *camundaadmin.Client) error {
		return c.ResumeExporting(ctx)
	},
}

// answeringClient builds a client of a cluster that gives every call the same
// answer.
func answeringClient(t *testing.T, status int, body string) *camundaadmin.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		if body != "" {
			_, _ = w.Write([]byte(body))
		}
	}))
	t.Cleanup(server.Close)

	client, err := camundaadmin.New(camundaadmin.Binding{Endpoint: server.URL, Version: "8.10.13"})
	require.NoError(t, err)

	return client
}

func TestExportingSucceedsInBothAnswerForms(t *testing.T) {
	answers := map[string]struct {
		status int
		body   string
	}{
		"envelope up to 8.10.13":   {http.StatusOK, `{"body":null,"status":204,"contentType":null}`},
		"HTTP status from 8.10.14": {http.StatusNoContent, ""},
	}

	for name, answer := range answers {
		for operation, call := range exportingCalls {
			t.Run(name+"/"+operation, func(t *testing.T) {
				client := answeringClient(t, answer.status, answer.body)

				assert.NoError(t, call(context.Background(), client))
			})
		}
	}
}

// The cluster reports a partial pause like every other failure, so each
// failure form must reach the caller as a rejection with the reason.
func TestExportingFailuresAreRejectedInEveryAnswerForm(t *testing.T) {
	const reason = "Expected 3 members of partition 1 but found 2"
	answers := map[string]struct {
		status int
		body   string
		want   string
	}{
		"envelope with the exception, as 8.9.0 answers": {
			http.StatusOK,
			`{"body":{"cause":null,"message":"` + reason + `"},"status":500,"contentType":null}`,
			"reported status 500: " + reason,
		},
		"envelope with the text, as 8.10.13 answers": {
			http.StatusOK,
			`{"body":"` + reason + `","status":500,"contentType":null}`,
			"reported status 500: " + reason,
		},
		"envelope without a reason": {
			http.StatusOK,
			`{"body":null,"status":500,"contentType":null}`,
			`reported status 500: {"body":null,"status":500,"contentType":null}`,
		},
		"HTTP status with the text, as 8.10.14 answers": {
			http.StatusInternalServerError,
			reason,
			"returned 500: " + reason,
		},
	}

	for name, answer := range answers {
		for operation, call := range exportingCalls {
			t.Run(name+"/"+operation, func(t *testing.T) {
				client := answeringClient(t, answer.status, answer.body)

				err := call(context.Background(), client)
				require.ErrorIs(t, err, camundaadmin.ErrRejected)
				assert.True(t, strings.HasSuffix(err.Error(), answer.want), err.Error())
			})
		}
	}
}

// An HTTP 200 proves nothing without the outcome in an envelope, so an answer
// that carries none is never a success.
func TestExportingOKWithoutAnOutcomeIsAFailure(t *testing.T) {
	for name, body := range map[string]string{
		"empty body":      "",
		"not JSON":        "<html></html>",
		"no status field": `{}`,
	} {
		for operation, call := range exportingCalls {
			t.Run(name+"/"+operation, func(t *testing.T) {
				client := answeringClient(t, http.StatusOK, body)

				assert.Error(t, call(context.Background(), client))
			})
		}
	}
}

// A pause that fails may still have paused some partitions, so the caller
// must see the failure and resume.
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

// runtimeCalls calls each runtime backup operation of the fake for the backup
// id, by the operation name of the fake.
func runtimeCalls(id int64) map[string]func(context.Context, *camundaadmin.Client) error {
	return map[string]func(context.Context, *camundaadmin.Client) error{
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
}

// A 503 while a partition is in recovery and a 409 while the cluster scales
// end by themselves, so each is a call to wait out, never an id conflict.
func TestRuntimeCallsThatTheClusterCannotTakeNowAreUnavailable(t *testing.T) {
	answers := map[string]struct {
		inject func(server *camundaadmintest.Server, op string)
		text   string
	}{
		"partition in recovery": {
			inject: func(server *camundaadmintest.Server, op string) { server.RecoverNext(op, 1) },
			text:   "returned 503",
		},
		"scaling": {
			inject: func(server *camundaadmintest.Server, op string) { server.ScaleNext(op, 1) },
			text:   "returned 409: Cannot take backup while scaling is in progress",
		},
	}

	for name, answer := range answers {
		for op, call := range runtimeCalls(11) {
			t.Run(name+"/"+op, func(t *testing.T) {
				ctx := context.Background()
				client, server := newClient(t)
				answer.inject(server, op)

				err := call(ctx, client)
				require.ErrorIs(t, err, camundaadmin.ErrUnavailable)
				assert.ErrorIs(t, err, camundaadmin.ErrRejected)
				assert.NotErrorIs(t, err, camundaadmin.ErrConflict)
				assert.NotErrorIs(t, err, camundaadmin.ErrUnreachable)
				assert.Contains(t, err.Error(), answer.text)

				assert.NoError(t, call(ctx, client), "the call succeeds once the cluster can take it")
			})
		}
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
	reason := strings.Repeat("x", 100_000)
	answers := map[string]struct {
		status int
		body   string
	}{
		"HTTP status": {http.StatusInternalServerError, reason},
		"envelope":    {http.StatusOK, `{"body":"` + reason + `","status":500,"contentType":null}`},
	}

	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			client := answeringClient(t, answer.status, answer.body)

			err := client.ResumeExporting(context.Background())
			require.ErrorIs(t, err, camundaadmin.ErrRejected)
			assert.Less(t, len(err.Error()), 2_000)
			assert.Contains(t, err.Error(), "(truncated, 100000 bytes)")
		})
	}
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
