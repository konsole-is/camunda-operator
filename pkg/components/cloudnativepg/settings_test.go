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

package cloudnativepg_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// settingsScheme knows the class and the settings kind.
func settingsScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	s := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(s))
	require.NoError(t, providersv1.AddToScheme(s))

	return s
}

// classWithSettings returns a class of the CloudNativePG controller that
// points to the settings default.
func classWithSettings() *v1.DatabaseServerClass {
	return &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "cloudnative-pg"},
		Spec: v1.DatabaseServerClassSpec{
			Controller: components.ControllerName,
			ParametersRef: &v1.ClassParametersRef{
				Group: providersv1.GroupVersion.Group,
				Kind:  components.SettingsKind,
				Name:  "default",
			},
		},
	}
}

// requireInvalidParameters asserts that err is a pre-check failure with the
// reason InvalidParameters, and returns its message.
func requireInvalidParameters(t *testing.T, err error) string {
	t.Helper()

	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, v1.ReasonInvalidParameters, failure.Reason)

	return failure.Message
}

func TestShippedNamesAreStable(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "camunda.io/cloudnative-pg", components.ControllerName)
	assert.Equal(t, "cloudnative-pg", components.ShippedClass)
	assert.Equal(t, "default", components.ShippedSettings)
	assert.Equal(t, "CloudNativePGSettings", components.SettingsKind)
}

func TestResolveSettingsReturnsTheSpecOfTheNamedObject(t *testing.T) {
	t.Parallel()

	settings := &providersv1.CloudNativePGSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "default"},
		Spec: providersv1.CloudNativePGSettingsSpec{
			ImageRepository: "registry.example.com/postgresql",
			Archive:         &providersv1.CloudNativePGArchive{BaseBackupSchedule: "0 0 2 * * *"},
		},
	}
	reader := fake.NewClientBuilder().WithScheme(settingsScheme(t)).WithObjects(settings).Build()

	got, err := components.ResolveSettings(context.Background(), reader, components.ClassOf(classWithSettings()))

	require.NoError(t, err)
	assert.Equal(t, &settings.Spec, got)
}

func TestResolveSettingsWithoutReferenceHasNone(t *testing.T) {
	t.Parallel()

	class := classWithSettings()
	class.Spec.ParametersRef = nil
	reader := fake.NewClientBuilder().WithScheme(settingsScheme(t)).Build()

	got, err := components.ResolveSettings(context.Background(), reader, components.ClassOf(class))

	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestResolveSettingsRefusesAnotherKind(t *testing.T) {
	t.Parallel()

	cases := map[string]v1.ClassParametersRef{
		"another group": {Group: "example.com", Kind: components.SettingsKind, Name: "default"},
		"another kind":  {Group: providersv1.GroupVersion.Group, Kind: "ConfigMap", Name: "default"},
	}

	for name, ref := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			class := classWithSettings()
			class.Spec.ParametersRef = &ref
			reader := fake.NewClientBuilder().WithScheme(settingsScheme(t)).Build()

			got, err := components.ResolveSettings(context.Background(), reader, components.ClassOf(class))

			assert.Nil(t, got)
			message := requireInvalidParameters(t, err)
			assert.Contains(t, message, ref.Group)
			assert.Contains(t, message, ref.Kind)
		})
	}
}

func TestResolveSettingsRefusesAMissingObject(t *testing.T) {
	t.Parallel()

	reader := fake.NewClientBuilder().WithScheme(settingsScheme(t)).Build()

	got, err := components.ResolveSettings(context.Background(), reader, components.ClassOf(classWithSettings()))

	assert.Nil(t, got)
	assert.Contains(t, requireInvalidParameters(t, err), `CloudNativePGSettings "default"`)
}

// The schema bounds each field of the schedule, but it cannot compare the two
// ends of a range. CloudNativePG refuses a range that reads downward.
func TestResolveSettingsRefusesADownwardRange(t *testing.T) {
	t.Parallel()

	settings := &providersv1.CloudNativePGSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "default"},
		Spec: providersv1.CloudNativePGSettingsSpec{
			Archive: &providersv1.CloudNativePGArchive{BaseBackupSchedule: "0 0 2 * * FRI-MON"},
		},
	}
	reader := fake.NewClientBuilder().WithScheme(settingsScheme(t)).WithObjects(settings).Build()

	got, err := components.ResolveSettings(context.Background(), reader, components.ClassOf(classWithSettings()))

	assert.Nil(t, got)
	message := requireInvalidParameters(t, err)
	assert.Contains(t, message, `CloudNativePGSettings "default"`)
	assert.Contains(t, message, `"0 0 2 * * FRI-MON"`)
}

func TestResolveSettingsReturnsAFailedRead(t *testing.T) {
	t.Parallel()

	failed := errors.New("connection refused")
	reader := fake.NewClientBuilder().
		WithScheme(settingsScheme(t)).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
				return failed
			},
		}).
		Build()

	got, err := components.ResolveSettings(context.Background(), reader, components.ClassOf(classWithSettings()))

	assert.Nil(t, got)
	require.ErrorIs(t, err, failed)
	var failure *conditions.PreCheckFailure
	assert.NotErrorAs(t, err, &failure)
}
