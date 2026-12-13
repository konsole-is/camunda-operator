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

package v1_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestSearchServerClassReportsItsKind(t *testing.T) {
	t.Parallel()

	class := &v1.SearchServerClass{}
	assert.Equal(t, "SearchServerClass", class.GetKind())

	*class.GetStatusConditions() = append(*class.GetStatusConditions(), metav1.Condition{Type: v1.ConditionAccepted})
	class.SetObservedGeneration(4)
	require.Len(t, class.Status.Conditions, 1)
	assert.Equal(t, int64(4), class.Status.ObservedGeneration)
}
