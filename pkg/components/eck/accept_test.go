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

package eck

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

// acceptClass returns a class of the ECK controller that points to the
// settings of the given name.
func acceptClass(settings string) *v1.SearchServerClass {
	return &v1.SearchServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: ShippedClass},
		Spec: v1.SearchServerClassSpec{
			Controller: ControllerName,
			ParametersRef: &v1.ClassParametersRef{
				Group: providersv1.GroupVersion.Group, Kind: SettingsKind, Name: settings,
			},
		},
	}
}

func TestAcceptClassReturnsTheSettings(t *testing.T) {
	t.Parallel()

	s := runtime.NewScheme()
	require.NoError(t, providersv1.AddToScheme(s))
	settings := &providersv1.ECKSettings{
		ObjectMeta: metav1.ObjectMeta{Name: ShippedSettings},
		Spec:       providersv1.ECKSettingsSpec{StorageClassName: new("standard")},
	}
	reader := fake.NewClientBuilder().WithScheme(s).WithObjects(settings).Build()

	spec, err := AcceptClass(t.Context(), reader, ClassOf(acceptClass(ShippedSettings)))
	require.NoError(t, err)
	require.NotNil(t, spec)
	assert.Equal(t, new("standard"), spec.StorageClassName)
}

func TestAcceptClassRefusesMissingSettings(t *testing.T) {
	t.Parallel()

	s := runtime.NewScheme()
	require.NoError(t, providersv1.AddToScheme(s))
	reader := fake.NewClientBuilder().WithScheme(s).Build()

	_, err := AcceptClass(t.Context(), reader, ClassOf(acceptClass("missing")))
	assert.Equal(t, `ECKSettings "missing" not found`, requireRefusal(t, err, v1.ReasonInvalidParameters))
}

func TestAcceptClassRefusesAnInvalidSizeOffer(t *testing.T) {
	t.Parallel()

	class := acceptClass("")
	class.Spec.ParametersRef = nil
	class.Spec.Sizes = []v1.ServerSizeOffer{{
		Name: "small",
		Size: v1.ServerSize{Resources: &v1.ServerResources{
			Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("2Gi"))},
			Limits:   &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
		}},
	}}

	_, err := AcceptClass(t.Context(), nil, ClassOf(class))
	message := requireRefusal(t, err, v1.ReasonInvalidSizes)
	assert.Contains(t, message, `"small"`)
}

func TestClassOfReadsTheClass(t *testing.T) {
	t.Parallel()

	class := acceptClass(ShippedSettings)
	class.Spec.Sizes = []v1.ServerSizeOffer{{Name: "small"}}

	got := ClassOf(class)
	assert.Equal(t, ControllerName, got.Controller)
	assert.Equal(t, class.Spec.ParametersRef, got.ParametersRef)
	assert.Equal(t, class.Spec.Sizes, got.Sizes)
}

// The controller serves SearchServerClasses and their SearchServers, and no
// object of the DatabaseServer kinds.
func TestControllerServesTheSearchKinds(t *testing.T) {
	t.Parallel()

	assert.IsType(t, &v1.SearchServerClass{}, Controller.Classes.New())
	assert.IsType(t, &v1.SearchServerClassList{}, Controller.Classes.List())
	assert.IsType(t, &v1.SearchServer{}, Controller.Servers.New())
	assert.IsType(t, &v1.SearchServerList{}, Controller.Servers.List())

	class, ok := Controller.Classes.Of(acceptClass(ShippedSettings))
	assert.True(t, ok)
	assert.True(t, Controller.Serves(class))

	_, ok = Controller.Classes.Of(&v1.DatabaseServerClass{})
	assert.False(t, ok, "a class of another kind")

	server := &v1.SearchServer{Spec: v1.SearchServerSpec{Class: ShippedClass}}
	assert.Equal(t, ShippedClass, Controller.Servers.ClassOf(server))
	assert.Empty(t, Controller.Servers.ClassOf(&v1.DatabaseServer{Spec: v1.DatabaseServerSpec{Class: ShippedClass}}))
}

func TestPointsTo(t *testing.T) {
	t.Parallel()

	assert.True(t, Controller.PointsTo(ClassOf(acceptClass("default")), "default"))
	assert.False(t, Controller.PointsTo(ClassOf(acceptClass("default")), "other"))

	foreign := acceptClass("default")
	foreign.Spec.Controller = "example.com/other"
	assert.False(t, Controller.PointsTo(ClassOf(foreign), "default"), "a class of another controller")

	otherKind := acceptClass("default")
	otherKind.Spec.ParametersRef.Kind = "CloudNativePGSettings"
	assert.False(t, Controller.PointsTo(ClassOf(otherKind), "default"))

	none := acceptClass("default")
	none.Spec.ParametersRef = nil
	assert.False(t, Controller.PointsTo(ClassOf(none), "default"))
}
