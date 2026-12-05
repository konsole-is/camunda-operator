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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWaitForReturnsTheLastProblemOnTimeout(t *testing.T) {
	err := waitFor(t.Context(), time.Second, "OutputsReady=True", func(context.Context) error {
		return errors.New("OutputsReady is False")
	})

	assert.ErrorContains(t, err, "OutputsReady=True within 1s: OutputsReady is False")
}

func TestWaitForStopsWhenTheCheckPasses(t *testing.T) {
	calls := 0
	err := waitFor(t.Context(), time.Minute, "a pass", func(context.Context) error {
		calls++
		if calls < 2 {
			return errors.New("not yet")
		}
		return nil
	})

	assert.NoError(t, err)
	assert.Equal(t, 2, calls)
}

func TestWaitForReturnsAtOnceWhenTheContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	start := time.Now()
	err := waitFor(ctx, time.Minute, "a pass", func(context.Context) error {
		return errors.New("not yet")
	})

	assert.ErrorIs(t, err, context.Canceled)
	assert.Less(t, time.Since(start), 10*time.Second)
}

func TestWaitUntilChecksOnceAfterThePassedDeadline(t *testing.T) {
	calls := 0
	err := waitUntil(
		t.Context(),
		time.Now().Add(-time.Second),
		20*time.Second,
		"OutputsReady=True",
		func(context.Context) error {
			calls++
			return errors.New("the request has no OutputsReady condition")
		},
	)

	assert.Equal(t, 1, calls)
	assert.EqualError(t, err, "OutputsReady=True within 20s: the request has no OutputsReady condition")
}

func TestWaitForBoundsEachCallOfTheCheckJustAfterTheTimeout(t *testing.T) {
	start := time.Now()
	err := waitFor(t.Context(), time.Second, "a pass", func(ctx context.Context) error {
		deadline, ok := ctx.Deadline()
		assert.True(t, ok, "a call that stalls must end")
		assert.True(t, deadline.After(start.Add(time.Second)), "a call near the timeout must not fail on its deadline")
		return nil
	})

	assert.NoError(t, err)
}

func TestWaitForReturnsAtOnceOnAnErrorOfStopWaiting(t *testing.T) {
	start := time.Now()
	calls := 0
	err := waitFor(t.Context(), time.Minute, "the answer Completed", func(context.Context) error {
		calls++
		return stopWaiting(errors.New("the answer is Failed"))
	})

	assert.EqualError(t, err, "the answer Completed: the answer is Failed")
	assert.Equal(t, 1, calls)
	assert.Less(t, time.Since(start), 10*time.Second)
}

func TestHoldForPassesWhenTheCheckHoldsForTheWholeWindow(t *testing.T) {
	start := time.Now()
	calls := 0
	err := holdFor(t.Context(), 1200*time.Millisecond, "no status", func(context.Context) error {
		calls++
		return nil
	})

	assert.NoError(t, err)
	assert.GreaterOrEqual(t, time.Since(start), 1200*time.Millisecond)
	assert.GreaterOrEqual(t, calls, 3, "the check runs at the start, between, and at the end of the window")
}

func TestHoldForFailsAtTheFirstBrokenCall(t *testing.T) {
	calls := 0
	err := holdFor(t.Context(), time.Minute, "no status", func(context.Context) error {
		calls++
		if calls == 2 {
			return errors.New("the server has a status")
		}
		return nil
	})

	assert.EqualError(t, err, "no status for 1m0s: the server has a status")
	assert.Equal(t, 2, calls)
}

func TestHoldForReturnsAtOnceWhenTheContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := holdFor(ctx, time.Minute, "no status", func(context.Context) error { return nil })

	assert.ErrorIs(t, err, context.Canceled)
}

func TestHoldForGivesTheCheckAContextThatEndsAfterTheWindow(t *testing.T) {
	var deadline time.Time
	var ok bool
	start := time.Now()
	err := holdFor(t.Context(), time.Second, "no status", func(ctx context.Context) error {
		deadline, ok = ctx.Deadline()
		return nil
	})

	assert.NoError(t, err)
	assert.True(t, ok, "the context of the check has a deadline")
	assert.WithinDuration(t, start.Add(time.Second+callGrace), deadline, time.Second)
}
