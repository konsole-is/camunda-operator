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
	"fmt"
	"maps"
	"slices"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// ProviderStatus is the state that the CloudNativePG controller keeps in
// status.provider of a server. No reader outside this controller depends on
// it.
type ProviderStatus struct {
	// Cluster names the selected CloudNativePG cluster. During recovery
	// the contract can still point at the previous cluster.
	Cluster string `json:"cluster,omitempty"`
	// ClusterUID identifies the active cluster across recovery requests.
	ClusterUID types.UID `json:"clusterUID,omitempty"`
	// PendingWithdrawal names a foreign cluster whose endpoint still needs cleanup.
	PendingWithdrawal string `json:"pendingWithdrawal,omitempty"`
	// SystemIdentifier is the PostgreSQL identity that CloudNativePG
	// reports for Cluster. A replacement can have a different identity.
	SystemIdentifier string `json:"systemIdentifier,omitempty"`
	// Archive is the state of the continuous archive. It is nil until the
	// server writes an archive, and the removal of spec.pitr keeps it.
	Archive *ArchiveState `json:"archive,omitempty"`
	// Volumes lists the bound PersistentVolumeClaims of the current cluster
	// and the capacity that each one reports, sorted by name.
	Volumes []v1.VolumeStatus `json:"volumes,omitempty"`
	// Recovery is the progress of the recovery that status.recovery names.
	Recovery *RecoveryProgress `json:"recovery,omitempty"`
	// RejectedParameters holds, by name, each PostgreSQL parameter whose
	// value PostgreSQL did not apply. The cluster leaves it out while the
	// resolved value stays the same.
	RejectedParameters map[string]RejectedParameter `json:"rejectedParameters,omitempty"`
}

// RejectedParameter is a value of a PostgreSQL parameter that PostgreSQL did
// not apply.
type RejectedParameter struct {
	// Value is the value that PostgreSQL did not apply.
	Value string `json:"value"`
	// Major is the PostgreSQL major version that did not apply it. Another
	// major can take the same value.
	Major string `json:"major,omitempty"`
	// Cause is what PostgreSQL reported, for ParametersReady.
	Cause string `json:"cause"`
}

// ArchiveState is the state of the continuous archive of a server.
type ArchiveState struct {
	// History lists every archive that the server wrote, oldest first. A
	// recovery uses the record whose interval holds the requested point. No
	// record is ever removed.
	History []ArchiveRecord `json:"history,omitempty"`
	// Boundary is the last move of the archive that no record holds yet. It
	// prevents a base backup of the old location from opening the interval
	// of the new location, and it is cleared when that interval opens.
	Boundary *ArchiveBoundary `json:"boundary,omitempty"`
	// ReachableFrom is the oldest point that the objects in the bucket still
	// cover, rounded down to the minute. The retention removes older objects,
	// and a longer retention does not bring them back.
	ReachableFrom *metav1.Time `json:"reachableFrom,omitempty"`
}

// ArchiveRecord is one continuous archive that a server wrote. A recovery
// replays it from a base backup up to the requested point. A restore can
// reach only a point inside the interval of a record.
type ArchiveRecord struct {
	// ServerName is the archive directory in the bucket, equal to the name of
	// the CloudNativePG cluster that wrote it.
	ServerName string `json:"serverName"`
	// ObjectStorageRef is the ObjectStorageConfig, in the namespace of the
	// server, that holds this archive.
	ObjectStorageRef string `json:"objectStorageRef,omitempty"`
	// Location is where in object storage the server wrote this archive: the
	// provider, the bucket, and the path, as one URL. Two intervals hold the
	// same archive only when their locations are equal.
	Location string `json:"location,omitempty"`
	// From is the earliest point that a recovery from this archive can reach:
	// the time when its first base backup completed.
	From metav1.Time `json:"from"`
	// To is the latest point that a recovery from this archive can reach. It
	// is nil while the server still writes to this archive.
	To *metav1.Time `json:"to,omitempty"`
	// UnverifiedFrom is the point after which this archive can miss parts of
	// the write-ahead log, while CloudNativePG reports that the uploads fail.
	// A restore cannot reach a point after it.
	UnverifiedFrom *metav1.Time `json:"unverifiedFrom,omitempty"`
}

// ArchiveBoundary is the moment when a server moved its archive to another
// location while no interval was open. Only a base backup that began after
// this moment belongs to the current archive.
type ArchiveBoundary struct {
	// At is when the server moved.
	At metav1.Time `json:"at"`
	// Location is the new location, in the form of ArchiveRecord.Location.
	Location string `json:"location"`
	// ObjectStorageRef is the ObjectStorageConfig of that location.
	ObjectStorageRef string `json:"objectStorageRef,omitempty"`
}

// RecoveryProgress is the progress of a recovery that only the CloudNativePG
// controller reads.
type RecoveryProgress struct {
	// RequestID is the request that this progress belongs to.
	RequestID string `json:"requestID"`
	// Cluster is the CloudNativePG cluster that the recovery builds.
	Cluster string `json:"cluster,omitempty"`
	// ClusterUID identifies the recovered cluster at cutover.
	ClusterUID types.UID `json:"clusterUID,omitempty"`
	// PreviousCluster is the cluster that the contract pointed at before the
	// recovery moved it.
	PreviousCluster string `json:"previousCluster,omitempty"`
	// PreviousClusterUID limits cleanup to the original cluster.
	PreviousClusterUID types.UID `json:"previousClusterUID,omitempty"`
	// PreviousSystemIdentifier belongs to PreviousCluster if the cutover fails.
	PreviousSystemIdentifier string `json:"previousSystemIdentifier,omitempty"`
	// Archive is the archive that the recovery reads.
	Archive *RecoveryArchiveRef `json:"archive,omitempty"`
	// ClosedSegment is the write-ahead log file that the server closed after
	// it took the request.
	ClosedSegment string `json:"closedSegment,omitempty"`
}

// RecoveryArchiveRef names the archive that a recovery reads: the directory in
// the bucket, the location of that bucket, and the bucket contract that names
// it. It also holds the archive settings of the server at that moment, which
// the server keeps until the rollback has an answer.
type RecoveryArchiveRef struct {
	// ServerName is the archive directory, equal to the name of the
	// CloudNativePG cluster that wrote it.
	ServerName string `json:"serverName"`
	// ObjectStorageRef is the ObjectStorageConfig, in the namespace of the
	// server, that the archive lives in.
	ObjectStorageRef string `json:"objectStorageRef"`
	// Location is where in object storage the archive is, in the form of
	// ArchiveRecord.Location.
	Location string `json:"location,omitempty"`
	// RetentionPeriodDays is the retention of the server when the rollback
	// started.
	RetentionPeriodDays int32 `json:"retentionPeriodDays,omitempty"`
	// BaseBackupSchedule is the base backup schedule of the server when the
	// rollback started.
	BaseBackupSchedule string `json:"baseBackupSchedule,omitempty"`
	// Identity is the workload identity of that bucket when the rollback
	// started. It is nil for a bucket with static credentials, and for a
	// bucket that names no identity.
	Identity *RecoveryArchiveIdentity `json:"identity,omitempty"`
}

// RecoveryArchiveIdentity is the workload identity of a bucket: what the pods
// of a consumer use to read the objects in it.
type RecoveryArchiveIdentity struct {
	// Annotations are the annotations of the ServiceAccount of the pods.
	Annotations map[string]string `json:"annotations,omitempty"`
	// PodLabels are the labels that the pods need. Only Azure needs one.
	PodLabels map[string]string `json:"podLabels,omitempty"`
}

// Recovery is the recovery request that a server works on now, or the last
// one that it answered: the fields of v1.DatabaseServerRecoveryStatus and of
// RecoveryProgress in one value. A new request replaces it whole, so no
// progress of an older request stays.
type Recovery struct {
	RequestID                string
	Contract                 string
	RequestedBy              string
	TargetTime               string
	Cluster                  string
	ClusterUID               types.UID
	PreviousCluster          string
	PreviousClusterUID       types.UID
	PreviousSystemIdentifier string
	Archive                  *RecoveryArchiveRef
	StartedAt                *metav1.Time
	ClosedSegment            string
	Result                   v1.RecoveryResult
	Message                  string
	CompletedAt              *metav1.Time
}

// Server is a DatabaseServer of the CloudNativePG controller with the state
// of status.provider and status.recovery decoded. The controller reads and
// changes the decoded fields, and WriteStatus puts them back on the
// DatabaseServer. Pass the embedded DatabaseServer, never the Server, to an
// API call or an event.
type Server struct {
	*v1.DatabaseServer

	// Cluster, ClusterUID, PendingWithdrawal, SystemIdentifier, Archive and
	// Volumes come from ProviderStatus.
	Cluster           string
	ClusterUID        types.UID
	PendingWithdrawal string
	SystemIdentifier  string
	Archive           *ArchiveState
	Volumes           []v1.VolumeStatus
	// Recovery is the recovery of status.recovery with its progress, or nil
	// when the server has none.
	Recovery *Recovery
	// RejectedParameters is the field of ProviderStatus.
	RejectedParameters map[string]RejectedParameter
}

// ReadServer decodes the state of server. The result shares the
// DatabaseServer, and nothing else, with server. A status.provider that is
// not the shape of ProviderStatus returns an error.
func ReadServer(server *v1.DatabaseServer) (*Server, error) {
	state, err := ReadProviderStatus(server)
	if err != nil {
		return nil, err
	}

	return &Server{
		DatabaseServer:     server,
		Cluster:            state.Cluster,
		ClusterUID:         state.ClusterUID,
		PendingWithdrawal:  state.PendingWithdrawal,
		SystemIdentifier:   state.SystemIdentifier,
		Archive:            state.Archive,
		Volumes:            state.Volumes,
		Recovery:           joinRecovery(server.Status.Recovery, state.Recovery),
		RejectedParameters: state.RejectedParameters,
	}, nil
}

// joinRecovery joins the neutral recovery status and its progress. Progress
// of another request is dropped.
func joinRecovery(neutral *v1.DatabaseServerRecoveryStatus, progress *RecoveryProgress) *Recovery {
	if neutral == nil {
		return nil
	}

	recovery := &Recovery{
		RequestID:   neutral.RequestID,
		Contract:    neutral.Contract,
		RequestedBy: neutral.RequestedBy,
		TargetTime:  neutral.TargetTime,
		StartedAt:   neutral.StartedAt,
		Result:      neutral.Result,
		Message:     neutral.Message,
		CompletedAt: neutral.CompletedAt,
	}
	if progress != nil && progress.RequestID == neutral.RequestID {
		recovery.Cluster = progress.Cluster
		recovery.ClusterUID = progress.ClusterUID
		recovery.PreviousCluster = progress.PreviousCluster
		recovery.PreviousClusterUID = progress.PreviousClusterUID
		recovery.PreviousSystemIdentifier = progress.PreviousSystemIdentifier
		recovery.Archive = progress.Archive
		recovery.ClosedSegment = progress.ClosedSegment
	}

	return recovery
}

// WriteStatus writes the decoded state back to the status of the
// DatabaseServer: status.provider, status.recovery, status.reachableFrom,
// status.reachableUntil, status.objectStorageRefs, and status.ignoredFields.
func (s *Server) WriteStatus() error {
	state := ProviderStatus{
		Cluster:            s.Cluster,
		ClusterUID:         s.ClusterUID,
		PendingWithdrawal:  s.PendingWithdrawal,
		SystemIdentifier:   s.SystemIdentifier,
		Archive:            s.Archive,
		Volumes:            s.Volumes,
		RejectedParameters: s.RejectedParameters,
	}

	s.Status.Recovery = nil
	if r := s.Recovery; r != nil {
		s.Status.Recovery = &v1.DatabaseServerRecoveryStatus{
			RequestID:   r.RequestID,
			Contract:    r.Contract,
			RequestedBy: r.RequestedBy,
			TargetTime:  r.TargetTime,
			StartedAt:   r.StartedAt,
			Result:      r.Result,
			Message:     r.Message,
			CompletedAt: r.CompletedAt,
		}
		if r.Cluster != "" || r.PreviousCluster != "" || r.Archive != nil || r.ClosedSegment != "" {
			state.Recovery = &RecoveryProgress{
				RequestID:                r.RequestID,
				Cluster:                  r.Cluster,
				ClusterUID:               r.ClusterUID,
				PreviousCluster:          r.PreviousCluster,
				PreviousClusterUID:       r.PreviousClusterUID,
				PreviousSystemIdentifier: r.PreviousSystemIdentifier,
				Archive:                  r.Archive,
				ClosedSegment:            r.ClosedSegment,
			}
		}
	}

	s.Status.ReachableFrom, s.Status.ReachableUntil, s.Status.ObjectStorageRefs = NeutralArchive(state)
	s.Status.IgnoredFields = IgnoredFields(s.Spec)

	return WriteProviderStatus(s.DatabaseServer, state)
}

// DeepCopy returns a copy of s whose DatabaseServer and state share no memory
// with s.
func (s *Server) DeepCopy() *Server {
	out := &Server{
		DatabaseServer:     s.DatabaseServer.DeepCopy(),
		Cluster:            s.Cluster,
		ClusterUID:         s.ClusterUID,
		PendingWithdrawal:  s.PendingWithdrawal,
		SystemIdentifier:   s.SystemIdentifier,
		Archive:            s.Archive.DeepCopy(),
		Volumes:            slices.Clone(s.Volumes),
		RejectedParameters: maps.Clone(s.RejectedParameters),
	}
	if s.Recovery != nil {
		recovery := *s.Recovery
		recovery.Archive = s.Recovery.Archive.DeepCopy()
		recovery.StartedAt = s.Recovery.StartedAt.DeepCopy()
		recovery.CompletedAt = s.Recovery.CompletedAt.DeepCopy()
		out.Recovery = &recovery
	}

	return out
}

// DeepCopy returns a copy of a that shares no memory with a. A nil a gives
// nil.
func (a *ArchiveState) DeepCopy() *ArchiveState {
	if a == nil {
		return nil
	}

	out := &ArchiveState{ReachableFrom: a.ReachableFrom.DeepCopy()}
	for _, record := range a.History {
		record.From = *record.From.DeepCopy()
		record.To = record.To.DeepCopy()
		record.UnverifiedFrom = record.UnverifiedFrom.DeepCopy()
		out.History = append(out.History, record)
	}
	if a.Boundary != nil {
		boundary := *a.Boundary
		boundary.At = *a.Boundary.At.DeepCopy()
		out.Boundary = &boundary
	}

	return out
}

// DeepCopy returns a copy of r that shares no memory with r. A nil r gives
// nil.
func (r *RecoveryArchiveRef) DeepCopy() *RecoveryArchiveRef {
	if r == nil {
		return nil
	}

	out := *r
	if r.Identity != nil {
		out.Identity = &RecoveryArchiveIdentity{
			Annotations: maps.Clone(r.Identity.Annotations),
			PodLabels:   maps.Clone(r.Identity.PodLabels),
		}
	}

	return &out
}

// ReadProviderStatus decodes status.provider of server. An empty
// status.provider gives the zero value. A status.provider that is not the
// shape of ProviderStatus returns an error.
func ReadProviderStatus(server *v1.DatabaseServer) (ProviderStatus, error) {
	var state ProviderStatus
	if server.Status.Provider == nil || len(server.Status.Provider.Raw) == 0 {
		return state, nil
	}

	if err := json.Unmarshal(server.Status.Provider.Raw, &state); err != nil {
		return ProviderStatus{}, fmt.Errorf("reading status.provider of DatabaseServer %q: %w", server.Name, err)
	}

	return state, nil
}

// WriteProviderStatus encodes state into status.provider of server.
func WriteProviderStatus(server *v1.DatabaseServer, state ProviderStatus) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("writing status.provider of DatabaseServer %q: %w", server.Name, err)
	}

	server.Status.Provider = &apiextensionsv1.JSON{Raw: raw}

	return nil
}

// NeutralArchive returns what state says about the backups of a server in
// the neutral fields of the status: the span that a restore can reach without
// a break, and the sorted ObjectStorageConfigs whose buckets hold an archive
// of the server. A restore reaches the points from from up to, but not
// including, until. until is nil when the span runs up to now, and both are
// nil when the span is empty. The result depends on state alone, so it does
// not move between two passes that change nothing.
func NeutralArchive(state ProviderStatus) (from, until *metav1.Time, buckets []string) {
	archive := state.Archive
	if archive == nil {
		return nil, nil, nil
	}

	for _, record := range archive.History {
		if record.ObjectStorageRef != "" {
			buckets = append(buckets, record.ObjectStorageRef)
		}
	}
	if archive.Boundary != nil && archive.Boundary.ObjectStorageRef != "" {
		buckets = append(buckets, archive.Boundary.ObjectStorageRef)
	}
	slices.Sort(buckets)
	buckets = slices.Compact(buckets)

	from, until = reachableSpan(archive)

	return from, until, buckets
}

// reachableSpan returns the span of the records that end in the current
// record with no gap, as NeutralArchive gives it. A recovery reads only the
// current location, so a record at another location ends the span, also when
// an older record at the current location lies before it.
func reachableSpan(archive *ArchiveState) (from, until *metav1.Time) {
	current := currentRecord(archive)
	if current < 0 {
		return nil, nil
	}

	history := archive.History
	start := current
	for start > 0 && reaches(history[start-1], history[start]) {
		start--
	}

	from = history[start].From.DeepCopy()
	if floor := archive.ReachableFrom; floor != nil && floor.After(from.Time) {
		from = floor.DeepCopy()
	}

	last := history[current]
	switch {
	case last.To != nil:
		until = last.To.DeepCopy()
	case last.UnverifiedFrom != nil:
		until = last.UnverifiedFrom.DeepCopy()
	}

	if until != nil && !from.Before(until) {
		return nil, nil
	}

	return from, until
}

// currentRecord returns the index in the history of the open record, or of
// the latest record at the location of the boundary while no record is open.
// It returns -1 when there is neither.
func currentRecord(archive *ArchiveState) int {
	for i, record := range slices.Backward(archive.History) {
		if record.To == nil {
			return i
		}
	}

	if archive.Boundary == nil {
		return -1
	}

	for i, record := range slices.Backward(archive.History) {
		if record.Location == archive.Boundary.Location {
			return i
		}
	}

	return -1
}

// reaches reports whether earlier and later form one span that a recovery can
// read. A recovery that replaces the cluster closes the record of the old
// cluster where the new one starts, or after it, so an overlap is one span.
func reaches(earlier, later ArchiveRecord) bool {
	return earlier.Location == later.Location && (earlier.To == nil || !earlier.To.Before(&later.From))
}
