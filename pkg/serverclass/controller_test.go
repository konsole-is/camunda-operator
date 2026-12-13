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
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

func TestServesItsOwnClass(t *testing.T) {
	t.Parallel()

	other := pointing()
	other.Controller = "example.com/other"

	assert.True(t, testController.Serves(pointing()))
	assert.False(t, testController.Serves(other))
}

func TestPointsToNeedsControllerGroupKindAndName(t *testing.T) {
	t.Parallel()

	assert.True(t, testController.PointsTo(pointing(), "default"))

	otherController := pointing()
	otherController.Controller = "example.com/other"
	otherGroup := pointing()
	otherGroup.ParametersRef.Group = "other.example.com"
	otherKind := pointing()
	otherKind.ParametersRef.Kind = "OtherSettings"
	noRef := pointing()
	noRef.ParametersRef = nil

	for name, tc := range map[string]struct {
		class serverclass.Class
		name  string
	}{
		"another controller": {class: otherController, name: "default"},
		"another group":      {class: otherGroup, name: "default"},
		"another kind":       {class: otherKind, name: "default"},
		"another name":       {class: pointing(), name: "other"},
		"no parametersRef":   {class: noRef, name: "default"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.False(t, testController.PointsTo(tc.class, tc.name))
		})
	}
}

func TestSettingsNameOfAClassWithoutARef(t *testing.T) {
	t.Parallel()

	class := pointing()
	class.ParametersRef = nil

	name, failure := testController.SettingsName(class)
	assert.Empty(t, name)
	assert.Nil(t, failure)
}

func TestSettingsNameReturnsTheNamedObject(t *testing.T) {
	t.Parallel()

	name, failure := testController.SettingsName(pointing())
	assert.Equal(t, "default", name)
	assert.Nil(t, failure)
}

func TestSettingsNameRefusesAnotherKind(t *testing.T) {
	t.Parallel()

	class := pointing()
	class.ParametersRef.Group = "other.example.com"
	class.ParametersRef.Kind = "OtherSettings"

	name, failure := testController.SettingsName(class)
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

func TestReadSettingsOfAClassWithoutARef(t *testing.T) {
	t.Parallel()

	class := pointing()
	class.ParametersRef = nil

	found, err := testController.ReadSettings(
		t.Context(), settingsReader(t), class, &providersv1.CloudNativePGSettings{},
	)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestReadSettingsReadsTheNamedObject(t *testing.T) {
	t.Parallel()

	stored := &providersv1.CloudNativePGSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "default"},
		Spec:       providersv1.CloudNativePGSettingsSpec{ImageRepository: "registry.example.com/postgresql"},
	}

	var settings providersv1.CloudNativePGSettings
	found, err := testController.ReadSettings(t.Context(), settingsReader(t, stored), pointing(), &settings)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, stored.Spec, settings.Spec)
}

func TestReadSettingsRefusesAnotherKind(t *testing.T) {
	t.Parallel()

	class := pointing()
	class.ParametersRef.Group = "other.example.com"
	class.ParametersRef.Kind = "OtherSettings"

	found, err := testController.ReadSettings(
		t.Context(), settingsReader(t), class, &providersv1.CloudNativePGSettings{},
	)
	assert.False(t, found)
	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, v1.ReasonInvalidParameters, failure.Reason)
	assert.Equal(
		t,
		"parametersRef names kind OtherSettings of group other.example.com. "+
			"The controller example.com/server reads only ServerSettings of group providers.example.com",
		failure.Message,
	)
}

func TestReadSettingsOfMissingSettings(t *testing.T) {
	t.Parallel()

	found, err := testController.ReadSettings(
		t.Context(), settingsReader(t), pointing(), &providersv1.CloudNativePGSettings{},
	)
	assert.False(t, found)
	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, v1.ReasonInvalidParameters, failure.Reason)
	assert.Equal(t, `ServerSettings "default" not found`, failure.Message)
}

func TestReadSettingsReturnsAFailedRead(t *testing.T) {
	t.Parallel()

	failed := errors.New("connection refused")
	r := fake.NewClientBuilder().WithInterceptorFuncs(interceptor.Funcs{
		Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return failed
		},
	}).Build()

	found, err := testController.ReadSettings(t.Context(), r, pointing(), &providersv1.CloudNativePGSettings{})
	assert.False(t, found)
	require.ErrorIs(t, err, failed)
	var failure *conditions.PreCheckFailure
	assert.NotErrorAs(t, err, &failure)
}

func TestServedIgnoresAMissingClass(t *testing.T) {
	t.Parallel()

	_, served, err := testController.Served(t.Context(), indexedClient(t).Build(), "missing")
	require.NoError(t, err)
	assert.False(t, served)
}

func TestServedIgnoresAClassOfAnotherController(t *testing.T) {
	t.Parallel()

	r := indexedClient(t, classObject("other", "example.com/other", "default")).Build()

	_, served, err := testController.Served(t.Context(), r, "other")
	require.NoError(t, err)
	assert.False(t, served)
}

func TestServedReturnsItsOwnClass(t *testing.T) {
	t.Parallel()

	r := indexedClient(t, classObject("orders", controller, "default")).Build()

	class, served, err := testController.Served(t.Context(), r, "orders")
	require.NoError(t, err)
	assert.True(t, served)
	assert.Equal(t, pointing(), class)
}

func TestServedReturnsAFailedRead(t *testing.T) {
	t.Parallel()

	failed := errors.New("connection refused")
	r := indexedClient(t).WithInterceptorFuncs(interceptor.Funcs{
		Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return failed
		},
	}).Build()

	_, served, err := testController.Served(t.Context(), r, "orders")
	require.ErrorIs(t, err, failed)
	assert.False(t, served)
}
