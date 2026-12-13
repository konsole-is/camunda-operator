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

package serverclass_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

func TestAcceptedOfNoError(t *testing.T) {
	t.Parallel()

	want := metav1.Condition{
		Type:               v1.ConditionAccepted,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonAccepted,
		Message:            "The controller example.com/server serves the class",
		ObservedGeneration: 3,
	}

	got, err := testController.Accepted(3, nil)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestAcceptedOfAFailure(t *testing.T) {
	t.Parallel()

	failure := &conditions.PreCheckFailure{Reason: v1.ReasonInvalidSizes, Message: `Size offer "small": too big.`}

	want := metav1.Condition{
		Type:               v1.ConditionAccepted,
		Status:             metav1.ConditionFalse,
		Reason:             v1.ReasonInvalidSizes,
		Message:            `Size offer "small": too big.`,
		ObservedGeneration: 3,
	}

	got, err := testController.Accepted(3, fmt.Errorf("resolving: %w", failure))
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestAcceptedReturnsAnyOtherError(t *testing.T) {
	t.Parallel()

	failed := errors.New("connection refused")

	_, err := testController.Accepted(3, failed)
	require.ErrorIs(t, err, failed)
}
