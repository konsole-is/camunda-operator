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

package cloudnativepgclass

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverclasses,verbs=get;create
// +kubebuilder:rbac:groups=providers.camunda.io,resources=cloudnativepgsettings,verbs=get;create

// NewShipped returns a Shipped that creates the shipped settings
// components.ShippedSettings and the shipped class components.ShippedClass,
// each time the manager starts. It reads and creates through c.
func NewShipped(c client.Client) *serverclass.Shipped {
	return serverclass.NewShipped(c, "cloudnativepgclass-shipped", shippedObjects)
}

func shippedObjects() []client.Object {
	return []client.Object{
		&providersv1.CloudNativePGSettings{
			ObjectMeta: metav1.ObjectMeta{Name: components.ShippedSettings},
		},
		&v1.DatabaseServerClass{
			ObjectMeta: metav1.ObjectMeta{Name: components.ShippedClass},
			Spec: v1.DatabaseServerClassSpec{
				Controller: components.ControllerName,
				ParametersRef: &v1.ClassParametersRef{
					Group: providersv1.GroupVersion.Group,
					Kind:  components.SettingsKind,
					Name:  components.ShippedSettings,
				},
			},
		},
	}
}
