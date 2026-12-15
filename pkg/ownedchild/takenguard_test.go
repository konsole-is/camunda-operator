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

package ownedchild_test

import (
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"

	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
)

func TestTakenGuardUnblocksWithNoReason(t *testing.T) {
	status, err := ownedchild.TakenGuard[corev1.Secret]("")(corev1.Secret{})

	require.NoError(t, err)
	assert.Equal(t, concepts.GuardStatusUnblocked, status.Status)
	assert.Empty(t, status.Reason)
}

func TestTakenGuardBlocksWithTheReason(t *testing.T) {
	reason := `Secret "camunda" exists and no owner controls it`

	status, err := ownedchild.TakenGuard[corev1.Secret](reason)(corev1.Secret{})

	require.NoError(t, err)
	assert.Equal(t, concepts.GuardStatusBlocked, status.Status)
	assert.Equal(t, reason, status.Reason)
}
