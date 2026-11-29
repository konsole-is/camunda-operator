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

package clusterstorage_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

func TestFailurePreCheck(t *testing.T) {
	f := &clusterstorage.Failure{Cause: clusterstorage.CauseWrongKind, Message: "the message"}

	got := f.PreCheck(v1.ReasonStorageTypeMismatch)

	assert.Equal(t, &conditions.PreCheckFailure{Reason: v1.ReasonStorageTypeMismatch, Message: "the message"}, got)
}

func TestFailureIsAnError(t *testing.T) {
	var err error = &clusterstorage.Failure{Cause: clusterstorage.CauseNotFound, Message: "the message"}

	var failure *clusterstorage.Failure
	require.True(t, errors.As(err, &failure))
	assert.Equal(t, "the message", err.Error())
}
