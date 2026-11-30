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

// The condition vocabulary of a DatabaseServerClass. A class controller
// outside this operator reports the same type and reasons.
const (
	// ConditionAccepted reports whether the controller that the class names
	// can serve the class.
	ConditionAccepted = "Accepted"
	// ReasonAccepted is the Accepted reason when the controller serves the
	// class.
	ReasonAccepted = "Accepted"
	// ReasonInvalidParameters is the Accepted reason when parametersRef names
	// a settings object that is missing, of a kind that the controller does
	// not read, or that holds a value the controller cannot use.
	ReasonInvalidParameters = "InvalidParameters"
	// ReasonInvalidSizes is the Accepted reason when a size offer of the
	// class has a negative amount, or a limit that is less than its request.
	ReasonInvalidSizes = "InvalidSizes"
)

// DatabaseServerClassSpec defines the desired state of DatabaseServerClass.
type DatabaseServerClassSpec struct {
	// Controller names the controller that serves the database servers of
	// this class, as a name with a domain prefix, for example
	// camunda.io/cloudnative-pg. The operator serves the class
	// camunda.io/cloudnative-pg. A class that no controller serves gets no
	// status. Controller cannot change after the class is created.
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/[a-z0-9]([-a-z0-9._]*[a-z0-9])?$`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="controller is immutable"
	// +required
	Controller string `json:"controller"`
	// ParametersRef names a cluster-scoped object that holds the settings of
	// the controller for this class. Its kind depends on the controller. The
	// class camunda.io/cloudnative-pg reads a CloudNativePGSettings of
	// providers.camunda.io. When the object is missing, or is of a kind that
	// the controller does not read, Accepted is False with the reason
	// InvalidParameters.
	// +optional
	ParametersRef *DatabaseServerClassParametersRef `json:"parametersRef,omitempty"`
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
	Sizes []DatabaseServerSizeOffer `json:"sizes,omitempty"`
}

// DatabaseServerClassParametersRef names the cluster-scoped settings object of
// a class.
type DatabaseServerClassParametersRef struct {
	// Group is the API group of the settings object, for example
	// providers.camunda.io.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +required
	Group string `json:"group"`
	// Kind is the kind of the settings object, for example
	// CloudNativePGSettings.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	// +required
	Kind string `json:"kind"`
	// Name is the name of the settings object.
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	// +required
	Name string `json:"name"`
}

// DatabaseServerSizeOffer is one size that a class offers.
type DatabaseServerSizeOffer struct {
	// Name identifies the offer in the class, for example small.
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +required
	Name string `json:"name"`
	// Description tells a person what the offer is for, for example "For
	// development".
	// +kubebuilder:validation:MaxLength=256
	// +optional
	Description string `json:"description,omitempty"`
	// Size is the size that the offer gives a server.
	// +required
	Size DatabaseServerSize `json:"size"`
}

// DatabaseServerClassStatus is the observed state of a DatabaseServerClass.
// Only the controller that the class names writes it.
type DatabaseServerClassStatus struct {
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

// DatabaseServerClass is a cluster-scoped kind that names the controller that
// serves a kind of database server, and the settings of that controller. The
// operator creates the class cloudnative-pg with the settings default of
// CloudNativePGSettings at its start, when they do not exist.
type DatabaseServerClass struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of DatabaseServerClass
	// +required
	Spec DatabaseServerClassSpec `json:"spec"`

	// status defines the observed state of DatabaseServerClass
	// +optional
	Status DatabaseServerClassStatus `json:"status,omitzero"`
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages conditions on the resource through it.
func (in *DatabaseServerClass) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event and
// metric recording.
func (in *DatabaseServerClass) GetKind() string { return "DatabaseServerClass" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *DatabaseServerClass) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// +kubebuilder:object:root=true

// DatabaseServerClassList contains a list of DatabaseServerClass
type DatabaseServerClassList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []DatabaseServerClass `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DatabaseServerClass{}, &DatabaseServerClassList{})
}
