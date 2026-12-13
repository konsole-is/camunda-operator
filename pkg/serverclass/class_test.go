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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

func TestCheckSizesNamesEachRefusedOffer(t *testing.T) {
	t.Parallel()

	empty := v1.ServerSize{}
	inverted := v1.ServerSize{Resources: &v1.ServerResources{
		Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("2Gi"))},
		Limits:   &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
	}}
	valid := v1.ServerSize{Resources: &v1.ServerResources{
		Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
	}}
	emptyErr := serversize.Check(empty)
	invertedErr := serversize.Check(inverted)
	require.Error(t, emptyErr)
	require.Error(t, invertedErr)
	require.NoError(t, serversize.Check(valid))

	class := pointing()
	class.Sizes = []v1.ServerSizeOffer{
		{Name: "empty", Size: empty},
		{Name: "medium", Size: valid},
		{Name: "small", Size: inverted},
	}

	failure := class.CheckSizes()
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonInvalidSizes, failure.Reason)
	assert.Equal(
		t,
		`Size offer "empty": `+emptyErr.Error()+`. Size offer "small": `+invertedErr.Error()+".",
		failure.Message,
	)
}

func TestCheckSizesAcceptsValidOffers(t *testing.T) {
	t.Parallel()

	class := pointing()
	class.Sizes = []v1.ServerSizeOffer{{
		Name: "medium",
		Size: v1.ServerSize{Resources: &v1.ServerResources{
			Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
		}},
	}}

	assert.Nil(t, class.CheckSizes())
	assert.Nil(t, pointing().CheckSizes(), "a class with no offers")
}
