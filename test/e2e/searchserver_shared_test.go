//go:build e2e
// +build e2e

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

package e2e

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The kubectl resource names of the search server kinds.
const (
	searchServerResource      = "searchservers.core.camunda.io"
	searchServerClassResource = "searchserverclasses.core.camunda.io"
	eckSettingsResource       = "ecksettings.providers.camunda.io"
)

// eckClass returns a SearchServerClass of the ECK controller called name, and
// the ECKSettings of the same name that it reads. The settings pin the heap
// of each node with esHeapEnv.
func eckClass(name string) (*providersv1.ECKSettings, *v1.SearchServerClass) {
	settings := &providersv1.ECKSettings{
		TypeMeta:   metav1.TypeMeta{APIVersion: providersv1.GroupVersion.String(), Kind: "ECKSettings"},
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec:       providersv1.ECKSettingsSpec{ExtraEnv: esHeapEnv()},
	}
	class := &v1.SearchServerClass{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "SearchServerClass"},
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: v1.SearchServerClassSpec{
			Controller: "camunda.io/eck",
			ParametersRef: &v1.ClassParametersRef{
				Group: providersv1.GroupVersion.Group,
				Kind:  "ECKSettings",
				Name:  name,
			},
		},
	}

	return settings, class
}
