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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClassChecksReturnsTheThirteenChecksInRunOrder(t *testing.T) {
	want := []CheckID{
		"CLASS-ACCEPTED",
		"CLASS-SERVER-READY",
		"CLASS-SIZE-FORM",
		"CLASS-SETTINGS-MISSING",
		"CLASS-OWN-ONLY",
		"CLASS-CONTRACT",
		"CLASS-CONTRACT-REACHABLE",
		"CLASS-RESTORE-SPAN",
		"CLASS-RECOVERY",
		"CLASS-CONTRACT-RENAME",
		"CLASS-SUSPEND",
		"CLASS-FINALIZER",
		"CLASS-DELETE",
	}
	skippable := map[CheckID]bool{
		"CLASS-SIZE-FORM":          true,
		"CLASS-SETTINGS-MISSING":   true,
		"CLASS-CONTRACT-REACHABLE": true,
		"CLASS-RESTORE-SPAN":       true,
		"CLASS-RECOVERY":           true,
	}

	var got []CheckID
	for _, c := range ClassChecks() {
		got = append(got, c.ID)
		assert.Equal(t, skippable[c.ID], c.Skippable, "check %s", c.ID)
		assert.NotEmpty(t, c.Description, "check %s", c.ID)
	}

	assert.Equal(t, want, got)
}

func TestClassChecksReturnsACopyOfTheRegistry(t *testing.T) {
	got := ClassChecks()
	got[0].Description = "changed"

	assert.NotEqual(t, "changed", ClassChecks()[0].Description)
}

func TestExecuteClassRunsEachCheckInOrderAndThenTheCleanups(t *testing.T) {
	var order []string
	registry := []classCheck{
		{Check: Check{ID: mandatoryID}, run: func(_ context.Context, s *classSuite) error {
			order = append(order, "first check")
			s.onClose(func(context.Context) error { order = append(order, "cleanup"); return nil })
			return errors.New("the class has no Accepted condition")
		}},
		{Check: Check{ID: skippableID, Skippable: true}, run: func(context.Context, *classSuite) error {
			order = append(order, "second check")
			return SkipCheck("the class reads either size form")
		}},
	}

	results, err := executeClass(t.Context(), validClassConfig(), registry, fakeConnect)
	require.NoError(t, err)

	assert.Equal(t, []string{"first check", "second check", "cleanup"}, order)
	require.Len(t, results, 2)
	assert.Equal(
		t,
		Result{ID: mandatoryID, Outcome: OutcomeFailed, Message: "the class has no Accepted condition"},
		withoutDuration(results[0]),
	)
	assert.Equal(
		t,
		Result{ID: skippableID, Outcome: OutcomeSkipped, Message: "the class reads either size form"},
		withoutDuration(results[1]),
	)
}

func TestExecuteClassRefusesAnInvalidConfigAndRunsNoCheck(t *testing.T) {
	ran := false
	registry := []classCheck{{Check: Check{ID: mandatoryID}, run: func(context.Context, *classSuite) error {
		ran = true
		return nil
	}}}
	cfg := validClassConfig()
	cfg.Class = ""

	results, err := executeClass(t.Context(), cfg, registry, fakeConnect)

	assert.ErrorContains(t, err, "conformance: the config of the run is not valid: class is empty")
	assert.Nil(t, results)
	assert.False(t, ran)
}

func TestNewClassSuiteFillsTheTimeoutDefaults(t *testing.T) {
	s := newClassSuite(validClassConfig(), nil, nil)

	assert.Equal(t, ClassTimeouts{}.withDefaults(), s.cfg.Timeouts)
}
