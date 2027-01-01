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

// Package camundaadmintest fakes the Camunda management API for tests.
// It serves the endpoints that pkg/camundaadmin calls with the status codes
// and body shapes of the real API, tracks every call, and lets a test drive
// backup states and inject failures.
package camundaadmintest

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/konsole-is/camunda-operator/pkg/adminhttp/adminhttptest"
)

// defaultPhysicalTenant is the one physical tenant of a cluster that
// configures none.
const defaultPhysicalTenant = "default"

// Backup is the fake's record of one backup on either endpoint.
type Backup struct {
	// ID of the backup.
	ID int64
	// State in the vocabulary of the real API, for example IN_PROGRESS.
	State string
	// FailureReason reported when State is FAILED.
	FailureReason string
}

// Server fakes the management API. Every exported method is safe for
// concurrent use.
//
// The operations that the inherited FailNext and DropNext name are "pause",
// "resume", "historyStart", "historyStatus", "runtimeStart",
// "runtimeStatus", and "runtimeDelete". A failing operation answers 500; a
// dropped one closes the connection.
type Server struct {
	adminhttptest.Fake

	// Exporting is the exporting state: "running", "softPaused", or
	// "paused". It starts as "running".
	exporting string

	pauseCalls  int
	resumeCalls int
	// resumeAttempts counts every resume request, the injected failures
	// included; resumeCalls counts the ones that resumed.
	resumeAttempts int

	conflictRuntimeStarts int

	history map[int64]*Backup
	runtime map[int64]*Backup
	// deletedRuntime holds the ids of deleted runtime backups. An id is never
	// reusable, deleted or not, so the conflict check consults both.
	deletedRuntime map[int64]bool

	historyStarts map[int64]int
	runtimeStarts map[int64]int

	// hiddenRuntimeStatus is how many more runtime status queries answer 404
	// for a backup that the fake holds. It fakes the registration lag of the
	// real cluster after it accepted a start.
	hiddenRuntimeStatus int
	// hiddenHistoryStatus is the same for history status queries.
	hiddenHistoryStatus int

	nextGeneratedID int64

	// beforeHistoryAnswer and beforeRuntimeAnswer run once, before the
	// answer to the next start that succeeds.
	beforeHistoryAnswer func(id int64)
	beforeRuntimeAnswer func(id int64)

	// recovering counts, per runtime operation, the calls left that answer
	// 503 for a partition in recovery.
	recovering map[string]int
	// scaling counts, per runtime operation, the calls left that answer 409
	// for a scaling in progress.
	scaling map[string]int
	// partialTakes is how many more runtime starts with an explicit id take
	// the backup on some partitions only and answer 503.
	partialTakes int
	// physicalTenants makes the runtime answers carry the physical tenant
	// fields of Camunda 8.10.
	physicalTenants bool
	// exportingHTTPStatus makes the exporting answers carry their outcome in
	// the HTTP status.
	exportingHTTPStatus bool
}

// New starts the fake. Close it with Close.
func New() *Server {
	s := &Server{
		exporting:       "running",
		history:         map[int64]*Backup{},
		runtime:         map[int64]*Backup{},
		deletedRuntime:  map[int64]bool{},
		historyStarts:   map[int64]int{},
		runtimeStarts:   map[int64]int{},
		recovering:      map[string]int{},
		scaling:         map[string]int{},
		nextGeneratedID: 1,
	}
	s.Start(s.handle)

	return s
}

// Exporting reports the exporting state: "running", "softPaused", or
// "paused".
func (s *Server) Exporting() string {
	s.Lock()
	defer s.Unlock()
	return s.exporting
}

// PauseCalls and ResumeCalls report how often the exporting endpoints were
// called, so a test can assert that a re-entrant caller does not repeat a
// POST.
func (s *Server) PauseCalls() int {
	s.Lock()
	defer s.Unlock()
	return s.pauseCalls
}

// ResumeAttempts reports how often resume was requested, injected failures
// included. A test paces itself on the retries of a caller with it.
func (s *Server) ResumeAttempts() int {
	s.Lock()
	defer s.Unlock()
	return s.resumeAttempts
}

// ResumeCalls reports the number of resume calls that resumed exporting.
func (s *Server) ResumeCalls() int {
	s.Lock()
	defer s.Unlock()
	return s.resumeCalls
}

// HistoryStarts reports how often a history backup start was accepted for
// id.
func (s *Server) HistoryStarts(id int64) int {
	s.Lock()
	defer s.Unlock()
	return s.historyStarts[id]
}

// RuntimeStarts reports how often a runtime backup start was accepted for
// id.
func (s *Server) RuntimeStarts(id int64) int {
	s.Lock()
	defer s.Unlock()
	return s.runtimeStarts[id]
}

// HideRuntimeStatus makes the next n runtime status queries answer 404 for a
// backup that exists. The real cluster registers a runtime backup
// asynchronously and can report it absent for a moment after it accepted the
// start. A second start for the same id conflicts during that moment.
func (s *Server) HideRuntimeStatus(n int) {
	s.Lock()
	defer s.Unlock()
	s.hiddenRuntimeStatus = n
}

// HideHistoryStatus makes the next n history status queries answer 404 for
// a backup that exists, the way the web applications report an accepted
// history backup absent while it registers.
func (s *Server) HideHistoryStatus(n int) {
	s.Lock()
	defer s.Unlock()
	s.hiddenHistoryStatus = n
}

// RecoverNext makes the next n calls of the runtime operation op answer 503,
// the way Camunda 8.10 answers while a partition is in recovery. op is
// "runtimeStart", "runtimeStatus", or "runtimeDelete".
func (s *Server) RecoverNext(op string, n int) {
	s.Lock()
	defer s.Unlock()
	s.recovering[op] = n
}

// ScaleNext makes the next n calls of the runtime operation op answer 409
// with the message that Camunda answers while the cluster scales. op takes
// the values of RecoverNext.
func (s *Server) ScaleNext(op string, n int) {
	s.Lock()
	defer s.Unlock()
	s.scaling[op] = n
}

// TakePartiallyNext makes the next n runtime starts with an explicit id take
// the backup on some partitions only: the status reports the backup as
// INCOMPLETE, and the start answers 503 like a partition in recovery. A later
// start with the same id completes the take and is accepted.
func (s *Server) TakePartiallyNext(n int) {
	s.Lock()
	defer s.Unlock()
	s.partialTakes = n
}

// ReportPhysicalTenants makes the runtime answers carry the fields that
// Camunda 8.10 adds for physical tenants: backupIds on a start, and
// physicalTenants and a physicalTenantId per partition on a status. The fake
// has one physical tenant, default.
func (s *Server) ReportPhysicalTenants() {
	s.Lock()
	defer s.Unlock()
	s.physicalTenants = true
}

// AnswerExportingWithHTTPStatus makes the exporting endpoints answer the way
// Camunda 8.10.14 does: 204 without a body, or 500 with the reason as plain
// text. Without it they answer the envelope of Camunda 8.9 and of 8.10 up to
// 8.10.13.
func (s *Server) AnswerExportingWithHTTPStatus() {
	s.Lock()
	defer s.Unlock()
	s.exportingHTTPStatus = true
}

// HistorySnapshotName is the name of the one snapshot that the fake schedules
// for the history backup id. The start answer and the status report both
// name it, the way the web applications name their snapshots.
func HistorySnapshotName(id int64) string {
	return "camunda_webapps_" + strconv.FormatInt(id, 10) + "_8.9_part_1_of_1"
}

// SetHistoryState sets the state of the history backup id, creating it when
// absent.
func (s *Server) SetHistoryState(id int64, state, failureReason string) {
	s.Lock()
	defer s.Unlock()
	s.history[id] = &Backup{ID: id, State: state, FailureReason: failureReason}
}

// SetRuntimeState sets the state of the runtime backup id, creating it when
// absent.
func (s *Server) SetRuntimeState(id int64, state, failureReason string) {
	s.Lock()
	defer s.Unlock()
	s.runtime[id] = &Backup{ID: id, State: state, FailureReason: failureReason}
}

// RuntimeBackup returns the runtime backup id, or nil.
func (s *Server) RuntimeBackup(id int64) *Backup {
	s.Lock()
	defer s.Unlock()
	if b, ok := s.runtime[id]; ok {
		copied := *b
		return &copied
	}
	return nil
}

// ConflictNextRuntimeStart answers the next n runtime-backup starts with a
// conflict, the way a cluster does when a higher id landed between the
// generation and the registration of one.
func (s *Server) ConflictNextRuntimeStart(n int) {
	s.Lock()
	defer s.Unlock()
	s.conflictRuntimeStarts = n
}

// BeforeNextHistoryAnswer runs hook once, with the backup id, after the next
// history-backup start succeeds and before the fake answers it. The caller
// of the start waits for the answer while hook runs. hook runs under the lock
// of the fake, so it must not call the fake.
func (s *Server) BeforeNextHistoryAnswer(hook func(id int64)) {
	s.Lock()
	defer s.Unlock()
	s.beforeHistoryAnswer = hook
}

// BeforeNextRuntimeAnswer is BeforeNextHistoryAnswer for the next
// runtime-backup start.
func (s *Server) BeforeNextRuntimeAnswer(hook func(id int64)) {
	s.Lock()
	defer s.Unlock()
	s.beforeRuntimeAnswer = hook
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/actuator")

	if strings.HasPrefix(path, "/exporting/") && r.Method == http.MethodPost {
		s.handleExporting(w, r, strings.TrimPrefix(path, "/exporting/"))
		return
	}

	switch {
	case r.Method == http.MethodPost && path == "/backupHistory":
		if s.Dropping(w, "historyStart") {
			return
		}
		if s.Failing("historyStart") {
			errorBody(w, http.StatusInternalServerError, "injected history start failure")
			return
		}
		id := decodeBackupID(r)
		if _, exists := s.history[id]; exists {
			errorBody(w, http.StatusBadRequest, "a backup with ID "+strconv.FormatInt(id, 10)+" already exists")
			return
		}
		s.history[id] = &Backup{ID: id, State: "IN_PROGRESS"}
		s.historyStarts[id]++
		if hook := s.beforeHistoryAnswer; hook != nil {
			s.beforeHistoryAnswer = nil
			hook(id)
		}
		adminhttptest.WriteJSON(
			w,
			http.StatusOK,
			map[string]any{"scheduledSnapshots": []string{HistorySnapshotName(id)}},
		)

	case r.Method == http.MethodGet && strings.HasPrefix(path, "/backupHistory/"):
		if s.Dropping(w, "historyStatus") {
			return
		}
		if s.Failing("historyStatus") {
			errorBody(w, http.StatusInternalServerError, "injected history status failure")
			return
		}
		id, _ := strconv.ParseInt(strings.TrimPrefix(path, "/backupHistory/"), 10, 64)
		backup, ok := s.history[id]
		if ok && s.hiddenHistoryStatus > 0 {
			s.hiddenHistoryStatus--
			ok = false
		}
		if !ok {
			errorBody(w, http.StatusNotFound, "backup does not exist")
			return
		}
		adminhttptest.WriteJSON(w, http.StatusOK, map[string]any{
			"backupId":      backup.ID,
			"state":         backup.State,
			"failureReason": backup.FailureReason,
			"details": []map[string]any{{
				"snapshotName": HistorySnapshotName(id),
				"state":        backup.State,
			}},
		})

	case r.Method == http.MethodPost && path == "/backupRuntime":
		s.handleRuntimeStart(w, r)

	case r.Method == http.MethodGet && strings.HasPrefix(path, "/backupRuntime/"):
		s.handleRuntimeStatus(w, path)

	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/backupRuntime/"):
		if s.Dropping(w, "runtimeDelete") {
			return
		}
		if s.Failing("runtimeDelete") {
			errorBody(w, http.StatusInternalServerError, "injected runtime delete failure")
			return
		}
		if s.inRecovery(w, "runtimeDelete") || s.whileScaling(w, "runtimeDelete") {
			return
		}
		id, _ := strconv.ParseInt(strings.TrimPrefix(path, "/backupRuntime/"), 10, 64)
		backup, ok := s.runtime[id]
		if !ok {
			// The documented responses are 204, 400, 500, 502, and 504 —
			// there is no 404. Deleting an absent backup answers 204.
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if backup.State == "IN_PROGRESS" {
			errorBody(w, http.StatusBadRequest, "backup is in progress and cannot be deleted")
			return
		}
		delete(s.runtime, id)
		s.deletedRuntime[id] = true
		w.WriteHeader(http.StatusNoContent)

	default:
		errorBody(w, http.StatusNotFound, "unknown path "+r.URL.Path)
	}
}

// handleExporting serves the pause and resume operations.
func (s *Server) handleExporting(w http.ResponseWriter, r *http.Request, operation string) {
	switch operation {
	case "pause":
		if s.Dropping(w, "pause") {
			return
		}
		if s.Failing("pause") {
			s.answerExporting(w, http.StatusInternalServerError, "injected pause failure")
			return
		}
		s.pauseCalls++
		if r.URL.Query().Get("soft") == "true" {
			s.exporting = "softPaused"
		} else {
			s.exporting = "paused"
		}
		s.answerExporting(w, http.StatusNoContent, "")

	case "resume":
		s.resumeAttempts++
		if s.Dropping(w, "resume") {
			return
		}
		if s.Failing("resume") {
			s.answerExporting(w, http.StatusInternalServerError, "injected resume failure")
			return
		}
		s.resumeCalls++
		s.exporting = "running"
		s.answerExporting(w, http.StatusNoContent, "")

	default:
		errorBody(w, http.StatusNotFound, "unknown exporting operation "+operation)
	}
}

// answerExporting answers an exporting call with the outcome status and the
// failure reason message, which is empty for a success. The outcome is the
// HTTP status, or the status field of an envelope under HTTP 200.
func (s *Server) answerExporting(w http.ResponseWriter, status int, message string) {
	if s.exportingHTTPStatus {
		w.Header().Set("Content-Type", "text/plain;charset=UTF-8")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(message))
		return
	}

	envelope := map[string]any{"status": status, "contentType": nil, "body": nil}
	if message != "" {
		envelope["body"] = message
	}

	adminhttptest.WriteJSON(w, http.StatusOK, envelope)
}

// handleRuntimeStart answers POST /backupRuntime: an explicit id conflicts
// with any same-or-higher (or deleted) id; a nil id gets a generated one.
func (s *Server) handleRuntimeStart(w http.ResponseWriter, r *http.Request) {
	if s.Dropping(w, "runtimeStart") {
		return
	}
	if s.Failing("runtimeStart") {
		errorBody(w, http.StatusInternalServerError, "injected runtime start failure")
		return
	}
	if s.inRecovery(w, "runtimeStart") || s.whileScaling(w, "runtimeStart") {
		return
	}
	var id int64
	if r.ContentLength != 0 {
		id = decodeBackupID(r)
		// A second start of a partial take with the same id completes it.
		conflicts := func(existing int64) bool {
			partial := existing == id && s.runtime[id] != nil && s.runtime[id].State == "INCOMPLETE"
			return existing >= id && !partial
		}
		conflicted := false
		for existing := range s.runtime {
			conflicted = conflicted || conflicts(existing)
		}
		// A deleted id conflicts too: ids are never reusable, even after
		// the backup they named is gone.
		for deleted := range s.deletedRuntime {
			conflicted = conflicted || conflicts(deleted)
		}
		if conflicted {
			conflictBody(w)
			return
		}
		if s.partialTakes > 0 {
			s.partialTakes--
			s.runtime[id] = &Backup{ID: id, State: "INCOMPLETE"}
			errorBody(w, http.StatusServiceUnavailable, "Partition 2 is currently in recovery mode.")
			return
		}
	} else {
		// The injected conflict targets only cluster-generated ids: a higher
		// id landing between the generation and the registration is the one
		// conflict an id-less request can hit.
		if s.conflictRuntimeStarts > 0 {
			s.conflictRuntimeStarts--
			conflictBody(w)
			return
		}
		id = s.nextGeneratedID
		s.nextGeneratedID++
	}
	s.runtime[id] = &Backup{ID: id, State: "IN_PROGRESS"}
	s.runtimeStarts[id]++
	if hook := s.beforeRuntimeAnswer; hook != nil {
		s.beforeRuntimeAnswer = nil
		hook(id)
	}

	// The cluster echoes an id of its own when one was supplied: the
	// documented example answers a request for 100 with 1772011199310.
	// The backup keys on the supplied id, so a client that trusts the
	// echo loses track of its own snapshots.
	echoed := id
	if r.ContentLength != 0 {
		echoed = s.nextGeneratedID
		s.nextGeneratedID++
	}
	answer := map[string]any{
		"backupId": echoed,
		"message":  "A backup has been scheduled",
	}
	if s.physicalTenants {
		answer["backupIds"] = map[string]int64{defaultPhysicalTenant: echoed}
	}
	adminhttptest.WriteJSON(w, http.StatusAccepted, answer)
}

// conflictBody answers the 409 a cluster answers when an id is not usable.
func conflictBody(w http.ResponseWriter) {
	errorBody(w, http.StatusConflict, "a backup with the same or higher ID already exists")
}

// handleRuntimeStatus serves GET /backupRuntime/{id}.
func (s *Server) handleRuntimeStatus(w http.ResponseWriter, path string) {
	if s.Dropping(w, "runtimeStatus") {
		return
	}
	if s.Failing("runtimeStatus") {
		errorBody(w, http.StatusInternalServerError, "injected runtime status failure")
		return
	}
	if s.inRecovery(w, "runtimeStatus") || s.whileScaling(w, "runtimeStatus") {
		return
	}
	id, _ := strconv.ParseInt(strings.TrimPrefix(path, "/backupRuntime/"), 10, 64)
	backup, ok := s.runtime[id]
	if ok && s.hiddenRuntimeStatus > 0 {
		s.hiddenRuntimeStatus--
		ok = false
	}
	if !ok {
		errorBody(w, http.StatusNotFound, "backup does not exist")
		return
	}
	details := []map[string]any{{
		"partitionId":   1,
		"state":         backup.State,
		"failureReason": backup.FailureReason,
	}}
	answer := map[string]any{
		"backupId":      backup.ID,
		"state":         backup.State,
		"failureReason": backup.FailureReason,
		"details":       details,
	}
	if s.physicalTenants {
		details[0]["physicalTenantId"] = defaultPhysicalTenant
		answer["physicalTenants"] = []map[string]any{{
			"physicalTenantId": defaultPhysicalTenant,
			"state":            backup.State,
			"failureReason":    backup.FailureReason,
			"details":          details,
		}}
	}
	adminhttptest.WriteJSON(w, http.StatusOK, answer)
}

// inRecovery consumes one injected recovery of op and, when there was one,
// answers 503 with the message of Camunda 8.10.
func (s *Server) inRecovery(w http.ResponseWriter, op string) bool {
	if s.recovering[op] <= 0 {
		return false
	}
	s.recovering[op]--
	errorBody(w, http.StatusServiceUnavailable, "Partition 1 is currently in recovery mode.")

	return true
}

// whileScaling consumes one injected scaling of op and, when there was one,
// answers 409 with the message of Camunda.
func (s *Server) whileScaling(w http.ResponseWriter, op string) bool {
	if s.scaling[op] <= 0 {
		return false
	}
	s.scaling[op]--
	errorBody(
		w,
		http.StatusConflict,
		"Cannot take backup while scaling is in progress. Please retry after scaling is completed.",
	)

	return true
}

// decodeBackupID reads {"backupId": N} from the request body.
func decodeBackupID(r *http.Request) int64 {
	var body struct {
		BackupID int64 `json:"backupId"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	return body.BackupID
}

func errorBody(w http.ResponseWriter, status int, message string) {
	adminhttptest.WriteJSON(w, status, map[string]string{"message": message})
}
