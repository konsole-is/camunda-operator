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
	"time"

	"k8s.io/apimachinery/pkg/util/wait"
)

// pollInterval is the wait between two calls of the check of waitFor.
const pollInterval = 500 * time.Millisecond

// callGrace is how long a call of the check can run after the timeout of
// waitFor. A call that the timeout cut short would fail with a deadline error
// that hides the last problem.
const callGrace = 10 * time.Second

// waitFor calls check until it returns nil, for at most timeout. On a timeout
// the error names what the wait was for and holds the last error of check. A
// canceled ctx ends the wait at once with the error of ctx. An error of
// stopWaiting from check ends the wait at once, and the error names what the
// wait was for.
func waitFor(ctx context.Context, timeout time.Duration, what string, check func(ctx context.Context) error) error {
	return waitUntil(ctx, time.Now().Add(timeout), timeout, what, check)
}

// waitUntil is waitFor with a timeout that started at deadline less timeout.
// It calls check at least once, also when deadline passed.
func waitUntil(
	ctx context.Context,
	deadline time.Time,
	timeout time.Duration,
	what string,
	check func(ctx context.Context) error,
) error {
	remaining := max(time.Until(deadline), time.Millisecond)
	callCtx, cancel := context.WithTimeout(ctx, remaining+callGrace)
	defer cancel()

	var last error
	var stop *stopError
	err := wait.PollUntilContextTimeout(ctx, pollInterval, remaining, true, func(context.Context) (bool, error) {
		last = check(callCtx)
		if errors.As(last, &stop) {
			return false, last
		}
		return last == nil, nil
	})

	switch {
	case err == nil:
		return nil
	case stop != nil:
		return fmt.Errorf("%s: %w", what, stop.err)
	case ctx.Err() != nil:
		return ctx.Err()
	default:
		return fmt.Errorf("%s within %s: %w", what, timeout, last)
	}
}

// stopWaiting marks err as an answer that more time does not change, so that
// waitFor returns it at once.
func stopWaiting(err error) error {
	return &stopError{err: err}
}

type stopError struct {
	err error
}

func (e *stopError) Error() string {
	return e.err.Error()
}

func (e *stopError) Unwrap() error {
	return e.err
}

// holdFor calls check every pollInterval until d passed, and fails at the
// first call that returns an error. The error names what had to hold and
// holds the error of check. A canceled ctx ends the wait at once with the
// error of ctx.
func holdFor(ctx context.Context, d time.Duration, what string, check func(ctx context.Context) error) error {
	end := time.Now().Add(d)
	callCtx, cancel := context.WithDeadline(ctx, end.Add(callGrace))
	defer cancel()

	for {
		if err := check(callCtx); err != nil {
			return fmt.Errorf("%s for %s: %w", what, d, err)
		}

		if !time.Now().Before(end) {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(pollInterval, time.Until(end))):
		}
	}
}
