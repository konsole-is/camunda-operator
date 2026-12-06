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

package conditions

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestReadyBuildsConditionVerbatim(t *testing.T) {
	cond := Ready(metav1.ConditionFalse, v1.ReasonMissingSecret, `Secret "ns/name" not found`, 3)

	assert.Equal(t, v1.ConditionReady, cond.Type)
	assert.Equal(t, metav1.ConditionFalse, cond.Status)
	assert.Equal(t, v1.ReasonMissingSecret, cond.Reason)
	assert.Equal(t, `Secret "ns/name" not found`, cond.Message)
	assert.Equal(t, int64(3), cond.ObservedGeneration)
}

func TestReadyBoundsAnOversizedMessage(t *testing.T) {
	message := strings.Repeat("x", 100_000)

	cond := Ready(metav1.ConditionFalse, v1.ReasonFailed, message, 1)

	assert.LessOrEqual(t, len(cond.Message), MaxMessageLength, "the bound is the whole result, marker included")
	assert.True(t, strings.HasPrefix(cond.Message, strings.Repeat("x", MaxMessageLength-100)))
	assert.True(
		t,
		strings.HasSuffix(cond.Message, "... (truncated, 100000 bytes)"),
		cond.Message[len(cond.Message)-40:],
	)
}

func TestBoundMessageCutsOnARuneBoundary(t *testing.T) {
	// A message of multi-byte runes: no cut point but a rune boundary is a
	// valid string, and a truncated message must stay valid.
	message := strings.Repeat("é", MaxMessageLength)

	bounded := BoundMessage(message)

	assert.Contains(t, bounded, "(truncated, ")
	assert.True(t, strings.HasPrefix(message, strings.TrimSuffix(bounded, bounded[strings.LastIndex(bounded, "..."):])))
	assert.True(t, utf8.ValidString(bounded))
	assert.LessOrEqual(t, len(bounded), MaxMessageLength)
}

func TestBoundMessageKeepsAMessageWithinTheBound(t *testing.T) {
	message := strings.Repeat("x", MaxMessageLength)

	assert.Equal(t, message, BoundMessage(message))
	assert.Equal(t, "short", BoundMessage("short"))
}

// A claim component joins the messages of its requests, so four long plugin
// messages can pass the cap of the claim schema.
func TestBoundMessagesKeepsEachConditionUnderTheCap(t *testing.T) {
	long := strings.Repeat("x", 4*MaxMessageLength)
	conds := []metav1.Condition{{Type: "RequestsReady", Message: long}, {Type: "ClusterReady", Message: "short"}}

	BoundMessages(conds)

	assert.LessOrEqual(t, len(conds[0].Message), MaxMessageLength)
	assert.Equal(t, "short", conds[1].Message)
}

func TestStageBoundsAConditionBuiltElsewhere(t *testing.T) {
	owner := &v1.SearchConfig{}
	owner.Generation = 4
	oversized := metav1.Condition{
		Type: v1.ConditionReady, Status: metav1.ConditionFalse, Reason: v1.ReasonFailed,
		Message: strings.Repeat("y", 3*MaxMessageLength),
	}

	Stage(owner, oversized)

	staged := (*owner.GetStatusConditions())[0]
	assert.LessOrEqual(t, len(staged.Message), MaxMessageLength)
	assert.Contains(t, staged.Message, "(truncated, ")
	assert.Equal(t, int64(4), owner.Status.ObservedGeneration)
}

func TestAppendNoteAddsASentenceAndKeepsReasonAndStatus(t *testing.T) {
	owner := &v1.SearchConfig{}
	Stage(owner, Ready(metav1.ConditionFalse, v1.ReasonFailed, "the dump failed", 1))

	AppendNote(owner, "The backup keeps the cluster")

	staged := (*owner.GetStatusConditions())[0]
	assert.Equal(t, "the dump failed. The backup keeps the cluster", staged.Message)
	assert.Equal(t, v1.ReasonFailed, staged.Reason)
	assert.Equal(t, metav1.ConditionFalse, staged.Status)
}

func TestAppendNoteKeepsTheNoteOfAnOversizedMessage(t *testing.T) {
	owner := &v1.SearchConfig{}
	Stage(owner, Ready(metav1.ConditionFalse, v1.ReasonFailed, strings.Repeat("z", 3*MaxMessageLength), 1))

	AppendNote(owner, "The backup keeps the cluster")

	staged := (*owner.GetStatusConditions())[0]
	assert.LessOrEqual(t, len(staged.Message), MaxMessageLength)
	assert.True(
		t,
		strings.HasSuffix(staged.Message, ". The backup keeps the cluster"),
		staged.Message[len(staged.Message)-80:],
	)
	assert.Contains(t, staged.Message, "(truncated, ")
}

func TestAppendNoteLeavesAnOwnerWithoutReady(t *testing.T) {
	owner := &v1.SearchConfig{}

	AppendNote(owner, "The backup keeps the cluster")

	assert.Empty(t, *owner.GetStatusConditions())
}
