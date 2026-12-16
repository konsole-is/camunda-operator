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
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/uuid"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The IDs of the recovery checks, which check the restore span and a
// recovery request.
const (
	// ClassRestoreSpan checks the restore span of the server. It is
	// skippable.
	ClassRestoreSpan CheckID = "CLASS-RESTORE-SPAN"
	// ClassRecovery checks the answer to a recovery request. It is
	// skippable.
	ClassRecovery CheckID = "CLASS-RECOVERY"
)

// recoveryFieldManager is the field manager under which the run writes
// spec.recovery on the contract.
const recoveryFieldManager = "plugin-conformance/recovery"

// recoveryClockGap is the shortest wait between the target time of a
// recovery request and the request, so that the target lies in the past. A
// class that publishes status.reachableUntil can make the run wait longer.
const recoveryClockGap = 10 * time.Second

// clockSkew is how far the clock of the controller can run ahead of the
// clock of the run before a time that the controller writes counts as
// later than now.
const clockSkew = 5 * time.Second

// classRecoveryChecks run after the contract checks, in this order.
var classRecoveryChecks = []classCheck{
	{
		Check: Check{
			ID: ClassRestoreSpan,
			Description: "status.reachableFrom is set and not later than now. status.reachableUntil is unset, or " +
				"between reachableFrom and now. status.objectStorageRefs holds the bucket of spec.backupStorage, or " +
				"status.ignoredFields holds backupStorage.",
			Skippable: true,
		},
		run: checkClassRestoreSpan,
	},
	{
		Check: Check{
			ID: ClassRecovery,
			Description: "A recovery request on the contract gets the answer Completed in spec.pitr.lastRecovery " +
				"and in status.recovery. spec.recovery stays on the contract, and the server gets Ready=True again. " +
				"When CLASS-CONTRACT-REACHABLE runs, a probe after the answer reads the same " +
				"status.systemIdentifier.",
			Skippable: true,
		},
		run: checkClassRecovery,
	},
}

func checkClassRestoreSpan(ctx context.Context, s *classSuite) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	what := fmt.Sprintf("a restore span on %s", describe(server))
	return waitFor(ctx, s.cfg.Timeouts.Recovery, what, func(ctx context.Context) error {
		server, err := s.server(ctx, server.Name)
		if err != nil {
			return err
		}

		return problemsError(spanProblems(server, time.Now()))
	})
}

// spanProblems lists where the restore span of server breaks the rules of the
// guide at the time now.
func spanProblems(server *v1.DatabaseServer, now time.Time) []string {
	status := server.Status
	if status.ReachableFrom == nil {
		return []string{"status.reachableFrom is unset"}
	}

	var problems []string
	from := status.ReachableFrom.UTC()
	if from.After(now.Add(clockSkew)) {
		problems = append(problems, fmt.Sprintf(
			"status.reachableFrom %s is later than now, %s",
			from.Format(time.RFC3339),
			now.UTC().Format(time.RFC3339),
		))
	}

	if until := status.ReachableUntil; until != nil && until.Time.Before(from) {
		problems = append(problems, fmt.Sprintf(
			"status.reachableUntil %s is before status.reachableFrom %s",
			until.UTC().Format(time.RFC3339),
			from.Format(time.RFC3339),
		))
	}

	if until := status.ReachableUntil; until != nil && until.After(now.Add(clockSkew)) {
		problems = append(problems, fmt.Sprintf(
			"status.reachableUntil %s is later than now, %s: leave it unset while the span runs up to now",
			until.UTC().Format(time.RFC3339),
			now.UTC().Format(time.RFC3339),
		))
	}

	if bucket := server.Spec.BackupStorage; bucket != nil &&
		!slices.Contains(status.ObjectStorageRefs, bucket.ObjectStorageRef) &&
		!slices.Contains(status.IgnoredFields, "backupStorage") {
		problems = append(problems, fmt.Sprintf(
			"status.objectStorageRefs does not hold %s, and status.ignoredFields does not hold backupStorage",
			bucket.ObjectStorageRef,
		))
	}

	return problems
}

// checkClassRecovery asks for a recovery the way a PointInTimeRestore does,
// and waits for the answer that the guide describes.
func checkClassRecovery(ctx context.Context, s *classSuite) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	// A class takes a request only once its backups can serve one.
	if !s.cfg.skips(ClassRestoreSpan) {
		what := fmt.Sprintf("status.reachableFrom on %s before the recovery", describe(server))
		err := waitFor(ctx, s.cfg.Timeouts.Recovery, what, func(ctx context.Context) error {
			server, err := s.server(ctx, server.Name)
			if err != nil {
				return err
			}
			if server.Status.ReachableFrom == nil {
				return errors.New("status.reachableFrom is unset")
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	contract, err := s.contract(ctx, server.Spec.DatabaseServerConfig)
	if err != nil {
		return err
	}

	if !contract.OperatorRecovers() {
		return fmt.Errorf(
			"%s does not declare pitr.recovery operator, so the class rolls back no server on request",
			describe(contract),
		)
	}

	identity, err := recoveryIdentity(ctx, s, contract.Name)
	if err != nil {
		return err
	}

	target, err := recoveryTarget(ctx, s, server.Name, time.Now())
	if err != nil {
		return err
	}

	req := recoveryRequest(s.cfg.Namespace, target)
	if err := requestRecovery(ctx, s, contract, req); err != nil {
		return err
	}

	what := fmt.Sprintf("the answer Completed to the recovery request %s on %s", req.RequestID, describe(contract))
	err = waitFor(ctx, s.cfg.Timeouts.Recovery, what, func(ctx context.Context) error {
		server, err := s.server(ctx, server.Name)
		if err != nil {
			return err
		}

		contract, err := s.contract(ctx, contract.Name)
		if err != nil {
			return err
		}

		problems := problemsError(answerProblems(req, contract, server))
		if answer := lastRecovery(contract); problems != nil && req.AnsweredBy(answer) &&
			(answer.Result != v1.RecoveryResultCompleted || contract.Spec.Recovery == nil) {
			return stopWaiting(problems)
		}

		return problems
	})
	if err != nil {
		return err
	}

	if _, err := s.waitReady(ctx); err != nil {
		return err
	}

	if s.cfg.skips(ClassContractReachable) {
		return nil
	}

	what = fmt.Sprintf("a reachable %s after the recovery", describe(contract))
	return waitFor(ctx, s.cfg.Timeouts.Ready, what, func(ctx context.Context) error {
		contract, err := s.contract(ctx, contract.Name)
		if err != nil {
			return err
		}

		if err := probedAfter(contract, lastRecovery(contract)); err != nil {
			return err
		}

		return reachable(contract, identity)
	})
}

// probedAfter says whether the operator probed contract at or after the
// time of answer. A contract whose endpoint and credentials stay the same
// keeps the status of the probe before the recovery until the next probe.
func probedAfter(contract *v1.DatabaseServerConfig, answer *v1.RecoveryOutcome) error {
	probed := contract.Status.ProbedAt
	switch {
	case answer == nil:
		return errors.New("the contract has no spec.pitr.lastRecovery")
	case probed == nil:
		return errors.New("the operator has not probed the contract since the recovery")
	case probed.Before(&answer.CompletedAt):
		return fmt.Errorf(
			"status.probedAt %s is before the answer at %s",
			probed.UTC().Format(time.RFC3339),
			answer.CompletedAt.UTC().Format(time.RFC3339),
		)
	}

	return nil
}

// recoveryIdentity waits within the Ready timeout for a reachable contract
// called name, and returns its status.systemIdentifier. It returns an empty
// string at once when the run skips CLASS-CONTRACT-REACHABLE.
func recoveryIdentity(ctx context.Context, s *classSuite, name string) (string, error) {
	if s.cfg.skips(ClassContractReachable) {
		return "", nil
	}

	var identity string
	what := fmt.Sprintf("a reachable DatabaseServerConfig %s before the recovery", name)
	err := waitFor(ctx, s.cfg.Timeouts.Ready, what, func(ctx context.Context) error {
		contract, err := s.contract(ctx, name)
		if err != nil {
			return err
		}

		identity = contract.Status.SystemIdentifier
		return reachable(contract, "")
	})

	return identity, err
}

// recoveryTarget waits within the Recovery timeout for a target time of a
// recovery that lies inside the restore span of the server called name, and
// at least the clock gap of the run in the past. It looks for a target from
// the time from on, cut to the second.
func recoveryTarget(ctx context.Context, s *classSuite, name string, from time.Time) (time.Time, error) {
	gap := s.clockGap
	if gap == 0 {
		gap = recoveryClockGap
	}

	target := from.UTC().Truncate(time.Second)
	what := fmt.Sprintf("a target time of the recovery inside the restore span of %s", name)
	err := waitFor(ctx, s.cfg.Timeouts.Recovery, what, func(ctx context.Context) error {
		server, err := s.server(ctx, name)
		if err != nil {
			return err
		}

		var problem error
		target, problem = spanTarget(server.Status.ReachableFrom, server.Status.ReachableUntil, target)
		if problem != nil {
			return problem
		}

		if age := time.Since(target); age < gap {
			return fmt.Errorf("the target time %s is only %s in the past", target.Format(time.RFC3339), age)
		}

		return nil
	})

	return target, err
}

// spanTarget returns target, or the start of the span rounded up to a whole
// second when target is before it. A restore reaches each point from
// reachableFrom on, and only points before reachableUntil. An unset
// reachableUntil means a restore reaches every point up to now. The error
// says why the target is not inside the span yet.
func spanTarget(reachableFrom, reachableUntil *metav1.Time, target time.Time) (time.Time, error) {
	if reachableFrom != nil && target.Before(reachableFrom.Time) {
		target = reachableFrom.UTC().Truncate(time.Second)
		if target.Before(reachableFrom.Time) {
			target = target.Add(time.Second)
		}
	}

	if reachableUntil != nil && !reachableUntil.After(target) {
		return target, fmt.Errorf(
			"status.reachableUntil is %s, not after the target time %s",
			reachableUntil.UTC().Format(time.RFC3339),
			target.Format(time.RFC3339),
		)
	}

	return target, nil
}

// recoveryRequest returns a request with a new requestID from the run in
// namespace, for the target time at, in UTC to the second.
func recoveryRequest(namespace string, at time.Time) v1.RecoveryRequest {
	return v1.RecoveryRequest{
		RequestID:   string(uuid.NewUUID()),
		RequestedBy: namespace + "/plugin-conformance",
		TargetTime:  at.UTC().Truncate(time.Second).Format(time.RFC3339),
	}
}

// requestRecovery applies req as spec.recovery on contract, under
// recoveryFieldManager, without force.
func requestRecovery(
	ctx context.Context,
	s *classSuite,
	contract *v1.DatabaseServerConfig,
	req v1.RecoveryRequest,
) error {
	apply := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": v1.GroupVersion.String(),
		"kind":       "DatabaseServerConfig",
		"metadata":   map[string]any{"namespace": contract.Namespace, "name": contract.Name},
		"spec": map[string]any{"recovery": map[string]any{
			"requestID":   req.RequestID,
			"requestedBy": req.RequestedBy,
			"targetTime":  req.TargetTime,
		}},
	}}

	//nolint:staticcheck // the repository applies through the deprecated client.Apply patch
	if err := s.client.Patch(ctx, apply, client.Apply, client.FieldOwner(recoveryFieldManager)); err != nil {
		return fmt.Errorf("writing spec.recovery on %s: %w", describe(contract), err)
	}

	return nil
}

// answerProblems lists what the answer to req lacks on contract and on
// server: status.recovery of the server with req and the name of contract,
// startedAt, the result Completed, and completedAt, spec.pitr.lastRecovery of
// the contract that repeats req with the result Completed, and req still in
// spec.recovery.
func answerProblems(req v1.RecoveryRequest, contract *v1.DatabaseServerConfig, server *v1.DatabaseServer) []string {
	var problems []string

	switch recovery := server.Status.Recovery; {
	case recovery == nil || recovery.RequestID != req.RequestID:
		problems = append(
			problems,
			fmt.Sprintf("status.recovery of the server does not show the request %s", req.RequestID),
		)
	default:
		if recovery.Contract != contract.Name {
			problems = append(problems, fmt.Sprintf("status.recovery names the contract %q", recovery.Contract))
		}
		if recovery.RequestedBy != req.RequestedBy || recovery.TargetTime != req.TargetTime {
			problems = append(problems, fmt.Sprintf(
				"status.recovery has the requestedBy %q and the targetTime %q of another request",
				recovery.RequestedBy,
				recovery.TargetTime,
			))
		}
		if recovery.StartedAt == nil {
			problems = append(problems, "status.recovery has no startedAt")
		}
		if recovery.Result != v1.RecoveryResultCompleted {
			problems = append(problems, fmt.Sprintf("status.recovery has the result %q", recovery.Result))
		}
		if recovery.CompletedAt == nil {
			problems = append(problems, "status.recovery has no completedAt")
		}
	}

	switch answer := lastRecovery(contract); {
	case !req.AnsweredBy(answer):
		problems = append(problems, fmt.Sprintf(
			"spec.pitr.lastRecovery of the contract does not repeat the requestID, requestedBy, and targetTime of %s",
			req.RequestID,
		))
	case answer.Result != v1.RecoveryResultCompleted:
		problems = append(problems, fmt.Sprintf(
			"spec.pitr.lastRecovery has the result %s: %s",
			answer.Result,
			answer.Message,
		))
	}

	switch current := contract.Spec.Recovery; {
	case current == nil:
		problems = append(problems, "spec.recovery is gone from the contract, so the controller replaced the object")
	case *current != req:
		problems = append(problems, "spec.recovery of the contract is not the request of the run")
	}

	return problems
}

// lastRecovery returns spec.pitr.lastRecovery of contract, or nil.
func lastRecovery(contract *v1.DatabaseServerConfig) *v1.RecoveryOutcome {
	if contract.Spec.PITR == nil {
		return nil
	}

	return contract.Spec.PITR.LastRecovery
}
