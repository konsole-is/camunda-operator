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

// Package v1 contains API Schema definitions for the providers v1 API group.
// A kind of this group runs a backend through an operator that this operator
// does not install, and publishes a contract of the core group. No kind of
// the core group imports a type of this package.
// +kubebuilder:object:generate=true
// +groupName=providers.camunda.io
package v1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"

	camundav1 "github.com/konsole-is/camunda-operator/api/v1"
)

var (
	// SchemeGroupVersion is group version used to register these objects.
	// Applyconfiguration generators, for example controller-gen, use this name.
	SchemeGroupVersion = schema.GroupVersion{Group: "providers.camunda.io", Version: "v1"}

	// GroupVersion is an alias for SchemeGroupVersion, so that this group
	// reads like api/v1.
	GroupVersion = SchemeGroupVersion

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme.
	SchemeBuilder = camundav1.NewBuilder(SchemeGroupVersion)

	// AddToScheme adds the types in this group-version to the given scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)
