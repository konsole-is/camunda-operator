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
	"k8s.io/apimachinery/pkg/runtime/schema"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

const controller = "example.com/server"

var settingsKind = schema.GroupKind{Group: "providers.example.com", Kind: "ServerSettings"}

// pointing returns a class of controller whose parametersRef names the
// settings object called default.
func pointing() serverclass.Class {
	return serverclass.Class{
		Name:       "class",
		Controller: controller,
		ParametersRef: &v1.ClassParametersRef{
			Group: settingsKind.Group, Kind: settingsKind.Kind, Name: "default",
		},
	}
}

func TestServesItsController(t *testing.T) {
	t.Parallel()

	class := pointing()

	assert.True(t, class.Serves(controller))
	assert.False(t, class.Serves("example.com/other"))
}

func TestPointsToNeedsControllerGroupKindAndName(t *testing.T) {
	t.Parallel()

	assert.True(t, pointing().PointsTo(controller, settingsKind, "default"))

	for name, tc := range map[string]struct {
		class      func() serverclass.Class
		controller string
		settings   schema.GroupKind
		name       string
	}{
		"another controller": {
			class:      func() serverclass.Class { return pointing() },
			controller: "example.com/other", settings: settingsKind, name: "default",
		},
		"another group": {
			class:      func() serverclass.Class { return pointing() },
			controller: controller, settings: schema.GroupKind{Group: "other.example.com", Kind: settingsKind.Kind},
			name: "default",
		},
		"another kind": {
			class:      func() serverclass.Class { return pointing() },
			controller: controller, settings: schema.GroupKind{Group: settingsKind.Group, Kind: "OtherSettings"},
			name: "default",
		},
		"another name": {
			class:      func() serverclass.Class { return pointing() },
			controller: controller, settings: settingsKind, name: "other",
		},
		"no parametersRef": {
			class: func() serverclass.Class {
				class := pointing()
				class.ParametersRef = nil
				return class
			},
			controller: controller, settings: settingsKind, name: "default",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.False(t, tc.class().PointsTo(tc.controller, tc.settings, tc.name))
		})
	}
}

func TestSettingsNameOfAClassWithoutARef(t *testing.T) {
	t.Parallel()

	class := pointing()
	class.ParametersRef = nil

	name, failure := class.SettingsName(controller, settingsKind)
	assert.Empty(t, name)
	assert.Nil(t, failure)
}

func TestSettingsNameReturnsTheNamedObject(t *testing.T) {
	t.Parallel()

	name, failure := pointing().SettingsName(controller, settingsKind)
	assert.Equal(t, "default", name)
	assert.Nil(t, failure)
}

func TestSettingsNameRefusesAnotherKind(t *testing.T) {
	t.Parallel()

	class := pointing()
	class.ParametersRef.Group = "other.example.com"
	class.ParametersRef.Kind = "OtherSettings"

	name, failure := class.SettingsName(controller, settingsKind)
	assert.Empty(t, name)
	require.NotNil(t, failure)
	assert.Equal(t, v1.ReasonInvalidParameters, failure.Reason)
	assert.Equal(
		t,
		"parametersRef names kind OtherSettings of group other.example.com. "+
			"The controller example.com/server reads only ServerSettings of group providers.example.com",
		failure.Message,
	)
}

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
