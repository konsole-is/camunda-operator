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
	"k8s.io/apimachinery/pkg/runtime"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestDatabaseServerClassReportsItsKind(t *testing.T) {
	t.Parallel()

	class := &v1.DatabaseServerClass{}
	assert.Equal(t, "DatabaseServerClass", class.GetKind())

	*class.GetStatusConditions() = append(*class.GetStatusConditions(), metav1.Condition{Type: v1.ConditionAccepted})
	class.SetObservedGeneration(4)
	require.Len(t, class.Status.Conditions, 1)
	assert.Equal(t, int64(4), class.Status.ObservedGeneration)
}

func TestAddToSchemeRegistersDatabaseServerClass(t *testing.T) {
	t.Parallel()

	s := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(s))

	assert.True(t, s.Recognizes(v1.GroupVersion.WithKind("DatabaseServerClass")))
	assert.True(t, s.Recognizes(v1.GroupVersion.WithKind("DatabaseServerClassList")))
}

// A class controller outside this operator reports this vocabulary, and users
// match it with kubectl wait. A changed string strands the old condition.
func TestDatabaseServerClassConditionVocabularyIsStable(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "Accepted", v1.ConditionAccepted)
	assert.Equal(t, "Accepted", v1.ReasonAccepted)
	assert.Equal(t, "InvalidParameters", v1.ReasonInvalidParameters)
	assert.Equal(t, "InvalidSizes", v1.ReasonInvalidSizes)
}
