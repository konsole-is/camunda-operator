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

package databaseserver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// acceptClass returns a class of the CloudNativePG controller that points to
// the settings of the given name.
func acceptClass(settings string) *v1.DatabaseServerClass {
	return &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: ShippedClass},
		Spec: v1.DatabaseServerClassSpec{
			Controller: ControllerName,
			ParametersRef: &v1.DatabaseServerClassParametersRef{
				Group: providersv1.GroupVersion.Group, Kind: SettingsKind, Name: settings,
			},
		},
	}
}

func TestAcceptClassReturnsTheSettings(t *testing.T) {
	t.Parallel()

	s := runtime.NewScheme()
	require.NoError(t, providersv1.AddToScheme(s))
	settings := &providersv1.CloudNativePGSettings{
		ObjectMeta: metav1.ObjectMeta{Name: ShippedSettings},
		Spec:       providersv1.CloudNativePGSettingsSpec{ImageRepository: "mirror.example.com/postgresql"},
	}
	reader := fake.NewClientBuilder().WithScheme(s).WithObjects(settings).Build()

	spec, err := AcceptClass(t.Context(), reader, acceptClass(ShippedSettings))
	require.NoError(t, err)
	require.NotNil(t, spec)
	assert.Equal(t, "mirror.example.com/postgresql", spec.ImageRepository)
}

// The class controller and the server controller decide with the same call,
// so a size offer that the class refuses also refuses its servers.
func TestAcceptClassRefusesAnInvalidSizeOffer(t *testing.T) {
	t.Parallel()

	class := acceptClass("")
	class.Spec.ParametersRef = nil
	class.Spec.Sizes = []v1.DatabaseServerSizeOffer{{
		Name: "small",
		Size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
			Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("2Gi"))},
			Limits:   &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
		}},
	}}

	_, err := AcceptClass(t.Context(), nil, class)
	message := requireRefusal(t, err, v1.ReasonInvalidSizes)
	assert.Contains(t, message, `"small"`)
}

func TestPointsTo(t *testing.T) {
	t.Parallel()

	assert.True(t, PointsTo(acceptClass("default"), "default"))
	assert.False(t, PointsTo(acceptClass("default"), "other"))

	foreign := acceptClass("default")
	foreign.Spec.Controller = "example.com/other"
	assert.False(t, PointsTo(foreign, "default"), "a class of another controller")

	otherKind := acceptClass("default")
	otherKind.Spec.ParametersRef.Kind = "OtherSettings"
	assert.False(t, PointsTo(otherKind, "default"))

	none := acceptClass("default")
	none.Spec.ParametersRef = nil
	assert.False(t, PointsTo(none, "default"))
}
