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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SearchServerClassSpec defines the desired state of SearchServerClass.
type SearchServerClassSpec struct {
	// Controller names the controller that serves the search servers of this
	// class, as a name with a domain prefix, for example camunda.io/eck. The
	// operator serves the class camunda.io/eck. A class that no controller
	// serves gets no status. Controller cannot change after the class is
	// created.
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/[a-z0-9]([-a-z0-9._]*[a-z0-9])?$`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="controller is immutable"
	// +required
	Controller string `json:"controller"`
	// ParametersRef names a cluster-scoped object that holds the settings of
	// the controller for this class. Its kind depends on the controller. The
	// class camunda.io/eck reads an ECKSettings of providers.camunda.io. When
	// the object is missing, or is of a kind that the controller does not
	// read, Accepted is False with the reason InvalidParameters.
	// +optional
	ParametersRef *ClassParametersRef `json:"parametersRef,omitempty"`
	// Sizes are the sizes that the class offers. Each entry has a name, a
	// description, and a size. A tool such as the fleet manager copies the
	// values of an offer into a new server. A server does not keep the name
	// of the offer, so a change to an offer changes no server. A class
	// without sizes offers free input. A class offers at most 32 sizes.
	//
	// An amount of an offer must not be negative, and a limit must not be
	// less than its request. When an offer breaks one of these rules,
	// Accepted is False with the reason InvalidSizes. The message names the
	// offer, the resource, and the amount. The servers of the class do not
	// read the offers, so they keep running.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=32
	// +optional
	Sizes []ServerSizeOffer `json:"sizes,omitempty"`
}

// SearchServerClassStatus is the observed state of a SearchServerClass. Only
// the controller that the class names writes it.
type SearchServerClassStatus struct {
	// ObservedGeneration is the last generation that the controller of the
	// class processed.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Conditions represent the current state of the class. The Accepted
	// condition has the reasons Accepted, InvalidParameters, and InvalidSizes.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Accepted",type=string,JSONPath=`.status.conditions[?(@.type=="Accepted")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Accepted")].reason`
// +kubebuilder:printcolumn:name="Controller",type=string,JSONPath=`.spec.controller`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// SearchServerClass is a cluster-scoped kind that names the controller that
// serves a kind of search server, and the settings of that controller. The
// operator creates the class eck with the settings default of ECKSettings at
// its start, when they do not exist.
type SearchServerClass struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of SearchServerClass
	// +required
	Spec SearchServerClassSpec `json:"spec"`

	// status defines the observed state of SearchServerClass
	// +optional
	Status SearchServerClassStatus `json:"status,omitzero"`
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages conditions on the resource through it.
func (in *SearchServerClass) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event and
// metric recording.
func (in *SearchServerClass) GetKind() string { return "SearchServerClass" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *SearchServerClass) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// +kubebuilder:object:root=true

// SearchServerClassList contains a list of SearchServerClass
type SearchServerClassList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []SearchServerClass `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SearchServerClass{}, &SearchServerClassList{})
}
