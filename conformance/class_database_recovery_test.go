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

package conformance

import (
	"regexp"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestRecoveryRequestHasANewUUIDAndTheTargetInUTCToTheSecond(t *testing.T) {
	at := time.Date(2026, 8, 20, 16, 30, 5, 900_000_000, time.FixedZone("CEST", 2*60*60))

	first := recoveryRequest("orders", at)
	second := recoveryRequest("orders", at)

	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	assert.Regexp(t, uuid, first.RequestID)
	assert.NotEqual(t, first.RequestID, second.RequestID)
	assert.Equal(t, "orders/plugin-conformance", first.RequestedBy)
	assert.Equal(t, "2026-08-20T14:30:05Z", first.TargetTime)
}

// answered returns the request of a run, and the contract and the server
// that answered it as the guide describes, for the tests to break one field
// at a time.
func answered() (v1.RecoveryRequest, *v1.DatabaseServerConfig, *v1.DatabaseServer) {
	req := v1.RecoveryRequest{
		RequestID:   "3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e",
		RequestedBy: "orders/plugin-conformance",
		TargetTime:  "2026-08-20T14:30:00Z",
	}
	now := metav1.Now()
	contract := &v1.DatabaseServerConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "orders-pg"},
		Spec: v1.DatabaseServerConfigSpec{
			Recovery: new(req),
			PITR: &v1.PITRCapability{
				Enabled:  true,
				Recovery: v1.RecoveryModeOperator,
				LastRecovery: &v1.RecoveryOutcome{
					RequestID:   req.RequestID,
					RequestedBy: req.RequestedBy,
					TargetTime:  req.TargetTime,
					CompletedAt: now,
					Result:      v1.RecoveryResultCompleted,
				},
			},
		},
	}
	server := &v1.DatabaseServer{Status: v1.DatabaseServerStatus{Recovery: &v1.DatabaseServerRecoveryStatus{
		RequestID:   req.RequestID,
		Contract:    "orders-pg",
		RequestedBy: req.RequestedBy,
		TargetTime:  req.TargetTime,
		StartedAt:   new(now),
		Result:      v1.RecoveryResultCompleted,
		CompletedAt: new(now),
	}}}

	return req, contract, server
}

func TestAnswerProblemsAcceptsTheAnswerOfTheGuide(t *testing.T) {
	req, contract, server := answered()

	assert.Empty(t, answerProblems(req, contract, server))
}

func TestAnswerProblemsReportsEachBrokenRule(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(contract *v1.DatabaseServerConfig, server *v1.DatabaseServer)
		problem string
	}{
		{
			"an answer with another requestID",
			func(c *v1.DatabaseServerConfig, _ *v1.DatabaseServer) {
				c.Spec.PITR.LastRecovery.RequestID = "00000000-0000-4000-8000-000000000000"
			},
			"spec.pitr.lastRecovery of the contract does not repeat",
		},
		{
			"an answer with another requestedBy",
			func(c *v1.DatabaseServerConfig, _ *v1.DatabaseServer) {
				c.Spec.PITR.LastRecovery.RequestedBy = "orders/my-restore"
			},
			"spec.pitr.lastRecovery of the contract does not repeat",
		},
		{
			"an answer with another targetTime",
			func(c *v1.DatabaseServerConfig, _ *v1.DatabaseServer) {
				c.Spec.PITR.LastRecovery.TargetTime = "2026-08-20T16:30:00+02:00"
			},
			"spec.pitr.lastRecovery of the contract does not repeat",
		},
		{
			"an answer Failed",
			func(c *v1.DatabaseServerConfig, _ *v1.DatabaseServer) {
				c.Spec.PITR.LastRecovery.Result = v1.RecoveryResultFailed
				c.Spec.PITR.LastRecovery.Message = "the archive does not reach the point"
			},
			"spec.pitr.lastRecovery has the result Failed: the archive does not reach the point",
		},
		{
			"no completedAt in status.recovery",
			func(_ *v1.DatabaseServerConfig, s *v1.DatabaseServer) { s.Status.Recovery.CompletedAt = nil },
			"status.recovery has no completedAt",
		},
		{
			"no startedAt in status.recovery",
			func(_ *v1.DatabaseServerConfig, s *v1.DatabaseServer) { s.Status.Recovery.StartedAt = nil },
			"status.recovery has no startedAt",
		},
		{
			"another request in status.recovery",
			func(_ *v1.DatabaseServerConfig, s *v1.DatabaseServer) { s.Status.Recovery.RequestID = "other" },
			"status.recovery of the server does not show the request",
		},
		{
			"status.recovery of another contract",
			func(_ *v1.DatabaseServerConfig, s *v1.DatabaseServer) {
				s.Status.Recovery.Contract = "orders-pg-renamed"
			},
			"status.recovery names the contract",
		},
		{
			"status.recovery with another requestedBy",
			func(_ *v1.DatabaseServerConfig, s *v1.DatabaseServer) {
				s.Status.Recovery.RequestedBy = "orders/my-restore"
			},
			"status.recovery has the requestedBy",
		},
		{
			"status.recovery with another targetTime",
			func(_ *v1.DatabaseServerConfig, s *v1.DatabaseServer) {
				s.Status.Recovery.TargetTime = "2026-08-20T14:00:00Z"
			},
			"status.recovery has the requestedBy",
		},
		{
			"no spec.recovery on the contract",
			func(c *v1.DatabaseServerConfig, _ *v1.DatabaseServer) { c.Spec.Recovery = nil },
			"spec.recovery is gone from the contract",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, contract, server := answered()
			tt.mutate(contract, server)

			got := answerProblems(req, contract, server)

			if assert.Len(t, got, 1) {
				assert.Contains(t, got[0], tt.problem)
			}
		})
	}
}

// spanServer returns a server whose restore span keeps the rules of the
// guide at now, for the tests to break one field at a time.
func spanServer(now time.Time) *v1.DatabaseServer {
	return &v1.DatabaseServer{
		Spec: v1.DatabaseServerSpec{
			BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: "orders-backup"},
		},
		Status: v1.DatabaseServerStatus{
			ReachableFrom:     new(metav1.NewTime(now.Add(-time.Hour))),
			ObjectStorageRefs: []string{"orders-backup"},
		},
	}
}

func TestSpanProblemsAcceptsTheSpanOfTheGuide(t *testing.T) {
	now := time.Now()

	assert.Empty(t, spanProblems(spanServer(now), now))
}

func TestSpanProblemsAcceptsAClassThatIgnoresBackupStorage(t *testing.T) {
	now := time.Now()
	server := spanServer(now)
	server.Status.ObjectStorageRefs = nil
	server.Status.IgnoredFields = []string{"backupStorage"}

	assert.Empty(t, spanProblems(server, now))
}

func TestSpanProblemsReportsEachBrokenRule(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		mutate  func(server *v1.DatabaseServer)
		problem string
	}{
		{
			"no reachableFrom",
			func(s *v1.DatabaseServer) { s.Status.ReachableFrom = nil },
			"status.reachableFrom is unset",
		},
		{
			"a reachableFrom after now",
			func(s *v1.DatabaseServer) { s.Status.ReachableFrom = new(metav1.NewTime(now.Add(time.Hour))) },
			"is later than now",
		},
		{
			"a reachableUntil before reachableFrom",
			func(s *v1.DatabaseServer) { s.Status.ReachableUntil = new(metav1.NewTime(now.Add(-2 * time.Hour))) },
			"status.reachableUntil",
		},
		{
			"a reachableUntil after now",
			func(s *v1.DatabaseServer) { s.Status.ReachableUntil = new(metav1.NewTime(now.Add(time.Hour))) },
			"status.reachableUntil",
		},
		{
			"no bucket and no ignored backupStorage",
			func(s *v1.DatabaseServer) { s.Status.ObjectStorageRefs = []string{"other-bucket"} },
			"status.objectStorageRefs does not hold orders-backup, and status.ignoredFields does not hold backupStorage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := spanServer(now)
			tt.mutate(server)

			got := spanProblems(server, now)

			if assert.Len(t, got, 1) {
				assert.Contains(t, got[0], tt.problem)
			}
		})
	}
}

func TestSpanTargetKeepsATargetInsideTheSpan(t *testing.T) {
	target := time.Date(2026, 8, 20, 14, 30, 0, 0, time.UTC)

	got, err := spanTarget(nil, nil, target)
	require.NoError(t, err)
	assert.Equal(t, target, got, "unset bounds do not limit the span")

	from := new(metav1.NewTime(target.Add(-time.Hour)))
	got, err = spanTarget(from, new(metav1.NewTime(target.Add(time.Second))), target)
	require.NoError(t, err)
	assert.Equal(t, target, got)
}

func TestSpanTargetMovesATargetBeforeTheSpanToItsStart(t *testing.T) {
	target := time.Date(2026, 8, 20, 14, 30, 0, 0, time.UTC)
	from := metav1.NewTime(target.Add(3*time.Second + 200*time.Millisecond))

	got, err := spanTarget(&from, nil, target)

	require.NoError(t, err)
	assert.Equal(t, target.Add(4*time.Second), got, "the next whole second inside the span")
}

func TestSpanTargetNeedsAnEndAfterTheTarget(t *testing.T) {
	target := time.Date(2026, 8, 20, 14, 30, 0, 0, time.UTC)

	_, err := spanTarget(nil, new(metav1.NewTime(target)), target)
	assert.ErrorContains(t, err, "status.reachableUntil is 2026-08-20T14:30:00Z, not after the target time")

	_, err = spanTarget(nil, new(metav1.NewTime(target.Add(-time.Second))), target)
	assert.Error(t, err)
}

func TestProbedAfterNeedsAProbeAtOrAfterTheAnswer(t *testing.T) {
	_, contract, _ := answered()
	answer := contract.Spec.PITR.LastRecovery

	assert.ErrorContains(t, probedAfter(contract, answer), "has not probed the contract since the recovery")

	contract.Status.ProbedAt = new(metav1.NewTime(answer.CompletedAt.Add(-time.Minute)))
	assert.ErrorContains(t, probedAfter(contract, answer), "is before the answer")

	contract.Status.ProbedAt = new(answer.CompletedAt)
	assert.NoError(t, probedAfter(contract, answer))

	assert.Error(t, probedAfter(contract, nil))
}

func TestRecoveryTargetWaitsForTheDefaultClockGap(t *testing.T) {
	tests := []struct {
		name    string
		age     time.Duration
		problem string
	}{
		{name: "a target younger than the gap", age: 5 * time.Second, problem: "in the past"},
		{name: "a target older than the gap", age: 15 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := validClassConfig()
				cfg.Timeouts.Recovery = 100 * time.Millisecond
				now := time.Now()
				server := &v1.DatabaseServer{
					ObjectMeta: metav1.ObjectMeta{Namespace: cfg.Namespace, Name: "conformance-x7k2p"},
					Status: v1.DatabaseServerStatus{
						ReachableFrom:  new(metav1.NewTime(now.Add(-time.Hour))),
						ReachableUntil: new(metav1.NewTime(now.Add(time.Hour))),
					},
				}
				s := newClassTestSuite(t, cfg, interceptor.Funcs{}, server)
				require.Zero(t, s.clockGap, "the run leaves the clock gap to its default")

				from := now.Add(-tt.age)
				got, err := recoveryTarget(t.Context(), s, server.Name, from)

				if tt.problem != "" {
					assert.ErrorContains(t, err, tt.problem)
					return
				}
				require.NoError(t, err)
				assert.Equal(t, from.UTC().Truncate(time.Second), got)
			})
		})
	}
}
