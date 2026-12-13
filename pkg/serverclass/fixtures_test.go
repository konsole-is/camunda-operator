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

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

const (
	controller     = "example.com/server"
	testClassField = "server.spec.class"
)

var settingsKind = schema.GroupKind{Group: "providers.example.com", Kind: "ServerSettings"}

var testController = serverclass.Controller{
	Name:     controller,
	Settings: settingsKind,
	Classes: serverclass.Classes{
		New:  func() client.Object { return &v1.DatabaseServerClass{} },
		List: func() client.ObjectList { return &v1.DatabaseServerClassList{} },
		Of: func(o client.Object) (serverclass.Class, bool) {
			class, ok := o.(*v1.DatabaseServerClass)
			if !ok {
				return serverclass.Class{}, false
			}
			return serverclass.Class{
				Controller:    class.Spec.Controller,
				ParametersRef: class.Spec.ParametersRef,
				Sizes:         class.Spec.Sizes,
			}, true
		},
	},
	Servers: serverclass.Servers{
		New:   func() client.Object { return &v1.DatabaseServer{} },
		List:  func() client.ObjectList { return &v1.DatabaseServerList{} },
		Field: testClassField,
		ClassOf: func(o client.Object) string {
			server, ok := o.(*v1.DatabaseServer)
			if !ok {
				return ""
			}
			return server.Spec.Class
		},
	},
}

// pointing returns a class of controller whose parametersRef names the
// settings object called default.
func pointing() serverclass.Class {
	return serverclass.Class{
		Controller:    controller,
		ParametersRef: &v1.ClassParametersRef{Group: settingsKind.Group, Kind: settingsKind.Kind, Name: "default"},
	}
}

// classObject returns a class called name of the controller called owner
// whose parametersRef names the settings object called settings.
func classObject(name, owner, settings string) *v1.DatabaseServerClass {
	return &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: v1.DatabaseServerClassSpec{
			Controller: owner,
			ParametersRef: &v1.ClassParametersRef{
				Group: settingsKind.Group, Kind: settingsKind.Kind, Name: settings,
			},
		},
	}
}

// serverOf returns a server called name in team-a that names the class
// called class.
func serverOf(name, class string) *v1.DatabaseServer {
	return &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "team-a"},
		Spec:       v1.DatabaseServerSpec{Class: class},
	}
}

// indexedClient returns a client builder that holds objects and the class
// index of testController.
func indexedClient(t *testing.T, objects ...client.Object) *fake.ClientBuilder {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))

	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objects...).
		WithIndex(&v1.DatabaseServer{}, testClassField, func(o client.Object) []string {
			return []string{testController.Servers.ClassOf(o)}
		})
}

// settingsReader returns a client that holds objects. A
// CloudNativePGSettings stands in for the settings of testController.
func settingsReader(t *testing.T, objects ...client.Object) client.Client {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, providersv1.AddToScheme(scheme))

	return fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
}
