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

package cloudnativepg

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// fullProviderStatus sets every field of ProviderStatus.
func fullProviderStatus() ProviderStatus {
	return ProviderStatus{
		Cluster:           "orders-db-r1",
		ClusterUID:        "active",
		PendingWithdrawal: "orders-db-r2",
		SystemIdentifier:  "7412345678901234567",
		Archive: &ArchiveState{
			History: []ArchiveRecord{{
				ServerName:       "orders-db",
				ObjectStorageRef: "orders-backups",
				Location:         "s3://backups/orders-db",
				From:             atTime("2026-08-01T00:00:00Z"),
				To:               new(atTime("2026-08-10T00:00:00Z")),
				UnverifiedFrom:   new(atTime("2026-08-09T00:00:00Z")),
			}},
			Boundary: &ArchiveBoundary{
				At:               atTime("2026-08-11T00:00:00Z"),
				Location:         "s3://other/orders-db",
				ObjectStorageRef: "other-backups",
			},
			ReachableFrom: new(atTime("2026-08-02T00:00:00Z")),
		},
		Volumes: []v1.VolumeStatus{{Name: "orders-db-r1-1", Capacity: resource.MustParse("20Gi")}},
		Recovery: &RecoveryProgress{
			RequestID:                "request-1",
			Cluster:                  "orders-db-r1",
			ClusterUID:               "recovered",
			PreviousCluster:          "orders-db",
			PreviousClusterUID:       "original",
			PreviousSystemIdentifier: "7412345678901234566",
			Archive: &RecoveryArchiveRef{
				ServerName:          "orders-db",
				ObjectStorageRef:    "orders-backups",
				Location:            "s3://backups/orders-db",
				RetentionPeriodDays: 7,
				BaseBackupSchedule:  DefaultBaseBackupSchedule,
				Identity: &RecoveryArchiveIdentity{
					Annotations: map[string]string{"eks.amazonaws.com/role-arn": "arn"},
					PodLabels:   map[string]string{"azure.workload.identity/use": "true"},
				},
			},
			ClosedSegment: "000000010000000000000003",
		},
		RejectedParameters: map[string]RejectedParameter{
			"work_mem": {Value: "lots", Major: "17", Cause: "setting could not be applied"},
		},
	}
}

func TestProviderStatusRoundTrips(t *testing.T) {
	t.Parallel()

	server := &v1.DatabaseServer{}
	state := fullProviderStatus()
	require.NoError(t, WriteProviderStatus(server, state))

	read, err := ReadProviderStatus(server)
	require.NoError(t, err)
	assert.True(t, equality.Semantic.DeepEqual(state, read), "want %+v, got %+v", state, read)

	// The keys are what an older status of the controller holds, so a rename
	// loses the state of each running server.
	var keys map[string]any
	require.NoError(t, json.Unmarshal(server.Status.Provider.Raw, &keys))
	assert.ElementsMatch(
		t, []string{
			"cluster",
			"clusterUID",
			"pendingWithdrawal",
			"systemIdentifier",
			"archive",
			"volumes",
			"recovery",
			"rejectedParameters",
		},
		mapKeys(keys),
	)
	assert.ElementsMatch(
		t, []string{"value", "major", "cause"},
		mapKeys(keys["rejectedParameters"].(map[string]any)["work_mem"].(map[string]any)),
	)
	assert.ElementsMatch(
		t, []string{"history", "boundary", "reachableFrom"}, mapKeys(keys["archive"].(map[string]any)),
	)
	assert.ElementsMatch(
		t, []string{
			"requestID", "cluster", "clusterUID", "previousCluster", "previousClusterUID",
			"previousSystemIdentifier", "archive", "closedSegment",
		},
		mapKeys(keys["recovery"].(map[string]any)),
	)
}

// mapKeys returns the keys of m.
func mapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}

	return keys
}

func TestReadProviderStatusOfAnEmptyServer(t *testing.T) {
	t.Parallel()

	state, err := ReadProviderStatus(&v1.DatabaseServer{})
	require.NoError(t, err)
	assert.Equal(t, ProviderStatus{}, state)
}

func TestReadProviderStatusRefusesAnUnknownShape(t *testing.T) {
	t.Parallel()

	server := &v1.DatabaseServer{}
	server.Status.Provider = &apiextensionsv1.JSON{Raw: []byte(`{"archive":"none"}`)}

	_, err := ReadProviderStatus(server)
	require.Error(t, err)

	_, err = ReadServer(server)
	require.Error(t, err)
}

// A server keeps its state through a write and a read: the neutral recovery
// fields land in status.recovery, the progress in status.provider, and the
// two join again.
func TestServerRoundTripsThroughTheStatus(t *testing.T) {
	t.Parallel()

	state := fullProviderStatus()
	server := &Server{
		DatabaseServer:     resolveServer(),
		Cluster:            state.Cluster,
		ClusterUID:         state.ClusterUID,
		PendingWithdrawal:  state.PendingWithdrawal,
		SystemIdentifier:   state.SystemIdentifier,
		Archive:            state.Archive,
		Volumes:            state.Volumes,
		RejectedParameters: state.RejectedParameters,
		Recovery: &Recovery{
			RequestID:                "request-1",
			Contract:                 "orders-db",
			RequestedBy:              "orders/pitr-1",
			TargetTime:               "2026-08-05T00:00:00Z",
			Cluster:                  state.Recovery.Cluster,
			ClusterUID:               state.Recovery.ClusterUID,
			PreviousCluster:          state.Recovery.PreviousCluster,
			PreviousClusterUID:       state.Recovery.PreviousClusterUID,
			PreviousSystemIdentifier: state.Recovery.PreviousSystemIdentifier,
			Archive:                  state.Recovery.Archive,
			StartedAt:                new(atTime("2026-08-12T00:00:00Z")),
			ClosedSegment:            state.Recovery.ClosedSegment,
		},
	}
	require.NoError(t, server.WriteStatus())

	assert.Equal(
		t, &v1.DatabaseServerRecoveryStatus{
			RequestID:   "request-1",
			Contract:    "orders-db",
			RequestedBy: "orders/pitr-1",
			TargetTime:  "2026-08-05T00:00:00Z",
			StartedAt:   new(atTime("2026-08-12T00:00:00Z")),
		}, server.Status.Recovery, "status.recovery holds the neutral fields only",
	)

	read, err := ReadServer(server.DatabaseServer)
	require.NoError(t, err)
	assert.True(t, equality.Semantic.DeepEqual(server, read), "want %+v, got %+v", server, read)
}

func TestNewRecoveryClearsProgress(t *testing.T) {
	t.Parallel()

	server := &Server{
		DatabaseServer: resolveServer(),
		Recovery:       &Recovery{RequestID: "old", Cluster: "orders-db-r1", ClosedSegment: "000000010000000000000003"},
	}
	require.NoError(t, server.WriteStatus())

	// The next request takes the neutral status, and the progress of the old
	// one must not attach to it.
	server.Status.Recovery = &v1.DatabaseServerRecoveryStatus{RequestID: "new", Contract: "orders-db"}

	read, err := ReadServer(server.DatabaseServer)
	require.NoError(t, err)
	require.NotNil(t, read.Recovery)
	assert.Equal(t, "new", read.Recovery.RequestID)
	assert.Empty(t, read.Recovery.Cluster)
	assert.Empty(t, read.Recovery.ClosedSegment)
}

func TestWriteStatusListsTheIgnoredFields(t *testing.T) {
	t.Parallel()

	server := &Server{DatabaseServer: resolveServer()}
	server.Spec.Size.InstanceClass = "db.t4g.medium"
	require.NoError(t, server.WriteStatus())

	assert.Equal(t, []string{"size.instanceClass"}, server.Status.IgnoredFields)
}

func TestServerDeepCopySharesNoMemory(t *testing.T) {
	t.Parallel()

	state := fullProviderStatus()
	server := &Server{
		DatabaseServer:     resolveServer(),
		ClusterUID:         state.ClusterUID,
		PendingWithdrawal:  state.PendingWithdrawal,
		Archive:            state.Archive,
		Recovery:           &Recovery{RequestID: "request-1", Archive: state.Recovery.Archive},
		RejectedParameters: state.RejectedParameters,
	}

	copied := server.DeepCopy()
	assert.Equal(t, server.ClusterUID, copied.ClusterUID)
	assert.Equal(t, server.PendingWithdrawal, copied.PendingWithdrawal)
	copied.RejectedParameters["max_connections"] = RejectedParameter{Value: "x"}
	assert.NotContains(t, server.RejectedParameters, "max_connections")
	copied.Name = "changed"
	copied.Archive.History[0].To.Time = copied.Archive.History[0].To.AddDate(1, 0, 0)
	copied.Archive.Boundary.Location = "changed"
	copied.Recovery.Archive.Identity.Annotations["eks.amazonaws.com/role-arn"] = "changed"

	assert.Equal(t, "orders-db", server.Name)
	assert.Equal(t, atTime("2026-08-10T00:00:00Z"), *server.Archive.History[0].To)
	assert.Equal(t, "s3://other/orders-db", server.Archive.Boundary.Location)
	assert.Equal(t, "arn", server.Recovery.Archive.Identity.Annotations["eks.amazonaws.com/role-arn"])
}

// The neutral fields depend on the state alone. A field that moved with the
// clock would write the status on each pass, and each write would enqueue the
// server again.
func TestReachableFromIsStableBetweenPasses(t *testing.T) {
	t.Parallel()

	state := ProviderStatus{Archive: &ArchiveState{
		History: []ArchiveRecord{
			{ServerName: "orders-db", ObjectStorageRef: "old-backups", Location: "s3://old/orders-db",
				From: atTime("2026-07-01T00:00:00Z"), To: new(atTime("2026-07-20T00:00:00Z"))},
			{ServerName: "orders-db", ObjectStorageRef: "orders-backups", Location: "s3://backups/orders-db",
				From: atTime("2026-08-01T00:00:00Z"), To: new(atTime("2026-08-10T00:00:00Z"))},
			{ServerName: "orders-db-r1", ObjectStorageRef: "orders-backups", Location: "s3://backups/orders-db",
				From: atTime("2026-08-10T00:00:00Z")},
		},
	}}

	first, until, buckets := NeutralArchive(state)
	second, _, _ := NeutralArchive(state)
	require.NotNil(t, first)
	assert.Equal(t, first, second)
	assert.Equal(t, atTime("2026-08-01T00:00:00Z"), *first, "the span runs through the recovery on 2026-08-10")
	assert.Nil(t, until)
	assert.Equal(t, []string{"old-backups", "orders-backups"}, buckets)

	// The bucket removed older objects, so the floor of the bucket wins.
	state.Archive.ReachableFrom = new(atTime("2026-08-03T00:00:00Z"))
	floor, _, _ := NeutralArchive(state)
	assert.Equal(t, atTime("2026-08-03T00:00:00Z"), *floor)
}

// A reader takes status.reachableFrom and status.reachableUntil as one span,
// so no point inside it may lie in a stretch that a recovery refuses.
func TestReachableSpanHoldsNoRefusedPoint(t *testing.T) {
	t.Parallel()

	const (
		bucketA = "s3://a/orders-db"
		bucketB = "s3://b/orders-db"
	)
	record := func(server, location, from, to string) ArchiveRecord {
		r := ArchiveRecord{ServerName: server, Location: location, From: atTime(from)}
		if to != "" {
			r.To = new(atTime(to))
		}

		return r
	}

	tests := []struct {
		name      string
		history   []ArchiveRecord
		boundary  *ArchiveBoundary
		floor     string
		wantFrom  string
		wantUntil string
	}{
		{
			name:     "one open record",
			history:  []ArchiveRecord{record("orders-db", bucketA, "2026-08-01T00:00:00Z", "")},
			wantFrom: "2026-08-01T00:00:00Z",
		},
		{
			name: "one open record while the uploads fail",
			history: []ArchiveRecord{func() ArchiveRecord {
				r := record("orders-db", bucketA, "2026-08-01T00:00:00Z", "")
				r.UnverifiedFrom = new(atTime("2026-08-04T00:00:00Z"))

				return r
			}()},
			wantFrom:  "2026-08-01T00:00:00Z",
			wantUntil: "2026-08-04T00:00:00Z",
		},
		{
			name: "back at a location after another one",
			history: []ArchiveRecord{
				record("orders-db", bucketA, "2026-08-01T00:00:00Z", "2026-08-05T00:00:00Z"),
				record("orders-db", bucketB, "2026-08-05T00:00:00Z", "2026-08-10T00:00:00Z"),
				record("orders-db", bucketA, "2026-08-10T00:00:00Z", ""),
			},
			wantFrom: "2026-08-10T00:00:00Z",
		},
		{
			name: "a recovery that adjoins the record it replaces",
			history: []ArchiveRecord{
				record("orders-db", bucketA, "2026-08-01T00:00:00Z", "2026-08-10T00:00:00Z"),
				record("orders-db-r1", bucketA, "2026-08-10T00:00:00Z", ""),
			},
			wantFrom: "2026-08-01T00:00:00Z",
		},
		{
			name: "a recovery whose record starts before the one it replaces ends",
			history: []ArchiveRecord{
				record("orders-db", bucketA, "2026-08-01T00:00:00Z", "2026-08-10T00:00:00Z"),
				record("orders-db-r1", bucketA, "2026-08-08T00:00:00Z", ""),
			},
			wantFrom: "2026-08-01T00:00:00Z",
		},
		{
			name: "a gap at one location",
			history: []ArchiveRecord{
				record("orders-db", bucketA, "2026-08-01T00:00:00Z", "2026-08-05T00:00:00Z"),
				record("orders-db", bucketA, "2026-08-07T00:00:00Z", ""),
			},
			wantFrom: "2026-08-07T00:00:00Z",
		},
		{
			name: "no open record, and a boundary back at an earlier location",
			history: []ArchiveRecord{
				record("orders-db", bucketA, "2026-08-01T00:00:00Z", "2026-08-05T00:00:00Z"),
				record("orders-db", bucketB, "2026-08-05T00:00:00Z", "2026-08-10T00:00:00Z"),
			},
			boundary:  &ArchiveBoundary{At: atTime("2026-08-11T00:00:00Z"), Location: bucketA},
			wantFrom:  "2026-08-01T00:00:00Z",
			wantUntil: "2026-08-05T00:00:00Z",
		},
		{
			name: "no open record, and a chain at the location of the boundary",
			history: []ArchiveRecord{
				record("orders-db", bucketA, "2026-08-01T00:00:00Z", "2026-08-03T00:00:00Z"),
				record("orders-db-r1", bucketA, "2026-08-03T00:00:00Z", "2026-08-05T00:00:00Z"),
				record("orders-db-r1", bucketB, "2026-08-05T00:00:00Z", "2026-08-10T00:00:00Z"),
			},
			boundary:  &ArchiveBoundary{At: atTime("2026-08-11T00:00:00Z"), Location: bucketA},
			wantFrom:  "2026-08-01T00:00:00Z",
			wantUntil: "2026-08-05T00:00:00Z",
		},
		{
			name:     "the floor of the bucket above the start",
			history:  []ArchiveRecord{record("orders-db", bucketA, "2026-08-01T00:00:00Z", "")},
			floor:    "2026-08-03T00:00:00Z",
			wantFrom: "2026-08-03T00:00:00Z",
		},
		{
			name: "the floor of the bucket below the start",
			history: []ArchiveRecord{
				record("orders-db", bucketB, "2026-08-01T00:00:00Z", "2026-08-05T00:00:00Z"),
				record("orders-db", bucketA, "2026-08-05T00:00:00Z", ""),
			},
			floor:    "2026-08-02T00:00:00Z",
			wantFrom: "2026-08-05T00:00:00Z",
		},
		{
			name: "the floor of the bucket at the end of the span",
			history: []ArchiveRecord{
				record("orders-db", bucketA, "2026-08-01T00:00:00Z", "2026-08-05T00:00:00Z"),
				record("orders-db", bucketB, "2026-08-05T00:00:00Z", "2026-08-10T00:00:00Z"),
			},
			boundary: &ArchiveBoundary{At: atTime("2026-08-11T00:00:00Z"), Location: bucketA},
			floor:    "2026-08-05T00:00:00Z",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			archive := &ArchiveState{History: tt.history, Boundary: tt.boundary}
			if tt.floor != "" {
				archive.ReachableFrom = new(atTime(tt.floor))
			}

			from, until, _ := NeutralArchive(ProviderStatus{Archive: archive})
			assert.Equal(t, optionalTime(tt.wantFrom), from, "reachableFrom")
			assert.Equal(t, optionalTime(tt.wantUntil), until, "reachableUntil")
		})
	}
}

// optionalTime parses an RFC 3339 time, or gives nil for an empty one.
func optionalTime(value string) *metav1.Time {
	if value == "" {
		return nil
	}

	return new(atTime(value))
}

func TestReachableFromIsUnsetWithoutAnOpenArchive(t *testing.T) {
	t.Parallel()

	reachable, until, buckets := NeutralArchive(ProviderStatus{})
	assert.Nil(t, reachable)
	assert.Nil(t, until)
	assert.Empty(t, buckets)

	closed := ProviderStatus{Archive: &ArchiveState{History: []ArchiveRecord{{
		ServerName: "orders-db", ObjectStorageRef: "orders-backups", Location: "s3://backups/orders-db",
		From: atTime("2026-08-01T00:00:00Z"), To: new(atTime("2026-08-10T00:00:00Z")),
	}}}}
	reachable, until, buckets = NeutralArchive(closed)
	assert.Nil(t, reachable, "a server that archives nothing now serves no restore")
	assert.Nil(t, until)
	assert.Equal(t, []string{"orders-backups"}, buckets, "the bucket still holds the archive")

	// After a move and before the first base backup of the new location, the
	// boundary names a location that holds nothing yet.
	closed.Archive.Boundary = &ArchiveBoundary{
		At: metav1.Now(), Location: "s3://other/orders-db", ObjectStorageRef: "other-backups",
	}
	reachable, until, buckets = NeutralArchive(closed)
	assert.Nil(t, reachable)
	assert.Nil(t, until)
	assert.Equal(t, []string{"orders-backups", "other-backups"}, buckets)
}
