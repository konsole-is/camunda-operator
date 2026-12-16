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

// SearchEngine is the search engine that a SearchConfig connects to.
// +kubebuilder:validation:Enum=elasticsearch
type SearchEngine string

// SearchEngineElasticsearch is an Elasticsearch cluster.
const SearchEngineElasticsearch SearchEngine = "elasticsearch"

// SearchConfigSpec tells a consumer where a search engine is and how to
// authenticate against it.
// +kubebuilder:validation:XValidation:rule="!has(self.caSecretRef) || url(self.endpoint).getScheme() == 'https'",message="caSecretRef requires an https endpoint"
type SearchConfigSpec struct {
	// Engine is the search engine at the endpoint. The only value is
	// elasticsearch. It cannot change after the SearchConfig is created.
	// To move to another engine, create a new SearchConfig.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="engine is immutable"
	Engine SearchEngine `json:"engine"`
	// Endpoint is the HTTP(S) endpoint of the search engine.
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https')",message="endpoint must be a valid http or https URL"
	Endpoint string `json:"endpoint"`
	// CredentialsSecretRef names a basic-auth user with read and write
	// access to the Camunda indices.
	CredentialsSecretRef LocalCredentialsSecretRef `json:"credentialsSecretRef"`
	// CASecretRef names the CA bundle that consumers use to verify the TLS
	// certificate of the endpoint. Set it when a well-known CA did not sign
	// the certificate of the endpoint. An example is the self-signed
	// certificate of a cluster that ECK runs. Omit it for an endpoint with a
	// publicly trusted certificate. It is valid only with an https endpoint.
	// +optional
	CASecretRef *LocalSecretKeyRef `json:"caSecretRef,omitempty"`
	// SnapshotRepository names the snapshot repository in this Elasticsearch
	// cluster that backups write to. A SearchServer of the class eck with a
	// backupStorage registers the repository and sets this field in the
	// SearchConfig that it publishes. For an Elasticsearch cluster that this
	// operator does not manage, register the repository yourself and then
	// set this field. A cluster that takes backups needs it, and reports
	// Ready reason InvalidReference without it. The operator asks the server
	// whether the repository is registered, and reports the answer in the
	// condition SnapshotRepositoryReady. The name is part of a URL path of
	// the Elasticsearch API, so it permits only a small set of characters.
	// +kubebuilder:validation:Pattern=`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`
	// +kubebuilder:validation:MaxLength=253
	// +optional
	SnapshotRepository string `json:"snapshotRepository,omitempty"`
	// NodeCount is the number of data nodes of the Elasticsearch cluster. A
	// SearchServer of the class eck sets it in the SearchConfig that it
	// publishes. For an Elasticsearch cluster that this operator does not
	// manage, set it yourself.
	// A consumer that sets no index replica count of its own gets 0 replicas
	// on one node and 1 replica on two or more nodes. Without a node count,
	// the consumer keeps the default of the Camunda application.
	// +kubebuilder:validation:Minimum=1
	// +optional
	NodeCount *int32 `json:"nodeCount,omitempty"`
}

// IndexReplicas returns the replica count of each index that a consumer
// creates on this backend. requested is the setting of the consumer, and it
// wins when it is set. The result is nil when neither requested nor NodeCount
// is set.
func (s *SearchConfigSpec) IndexReplicas(requested *int32) *int32 {
	if requested != nil {
		return new(*requested)
	}
	if s.NodeCount == nil {
		return nil
	}
	return new(min(1, *s.NodeCount-1))
}

// ReplicasExceedNodes reports whether NodeCount is too small to place
// replicas. It is false when NodeCount is not set.
func (s *SearchConfigSpec) ReplicasExceedNodes(replicas int32) bool {
	// Elasticsearch never puts a replica on the node of its primary.
	return s.NodeCount != nil && replicas > *s.NodeCount-1
}

// SearchConfigStatus is the observed validation state of a SearchConfig.
type SearchConfigStatus struct {
	// ObservedGeneration is the last generation that the operator processed.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// ServerVersion is the version that the Elasticsearch server reported the
	// last time that the operator reached it, for example "9.4.10". A
	// CamundaCluster on this contract compares it with the Elasticsearch
	// floor of its Camunda minor. The cluster waits until the version
	// describes the server at the current endpoint.
	// +optional
	ServerVersion string `json:"serverVersion,omitempty"`
	// ProbedAt is when the operator last reached the server and read
	// ServerVersion. The operator reaches the server again after a change to
	// the spec or to its Secrets, and at a regular interval. A failed attempt
	// does not change this field.
	//
	// A change to the endpoint clears this field, ServerVersion, and
	// ProbedEndpoint, because they describe the server of the old endpoint. A
	// change to another field does not clear them.
	// +optional
	ProbedAt *metav1.Time `json:"probedAt,omitempty"`
	// ProbedEndpoint is the endpoint that the last probe reached. With it,
	// the operator knows whether a spec change moves the server.
	// +optional
	ProbedEndpoint string `json:"probedEndpoint,omitempty"`
	// Conditions represent the current validation state. The Ready condition
	// has the reasons Healthy, MissingSecret, InvalidReference, or
	// ConnectionFailed. The SnapshotRepositoryReady condition reports whether
	// the repository of spec.snapshotRepository is registered in the server.
	// Its reason is Registered (True), Missing (False), or NotProbed
	// (Unknown) when the operator did not get an answer. The condition is
	// absent when spec.snapshotRepository is empty, and it never changes
	// Ready.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.status.serverVersion`
// +kubebuilder:printcolumn:name="Engine",type=string,JSONPath=`.spec.engine`,priority=1
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// SearchConfig is the namespaced contract CRD that tells a consumer where a
// search engine is and how to authenticate against it. A CamundaCluster
// names it in spec.storage.search, in its own namespace.
type SearchConfig struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of SearchConfig
	// +required
	Spec SearchConfigSpec `json:"spec"`

	// status defines the observed state of SearchConfig
	// +optional
	Status SearchConfigStatus `json:"status,omitzero"`
}

// ProbedForCurrentSpec reports whether the record of the last probe describes
// the server at the endpoint that the spec names now. After a change of the
// endpoint, the record stays as it was until the contract controller notices
// the change and clears it, and it stays empty until the next probe succeeds.
// In both windows ServerVersion does not describe the server that the spec
// names. A consumer that reads ServerVersion waits until this reports true.
func (in *SearchConfig) ProbedForCurrentSpec() bool {
	return in.Status.ProbedAt != nil && in.Status.ProbedEndpoint == in.Spec.Endpoint
}

// ProbedBefore reports whether the status holds the record of a successful
// probe. The record can describe an earlier spec: ProbedForCurrentSpec says
// whether it describes this one.
func (in *SearchConfig) ProbedBefore() bool {
	return in.Status.ProbedAt != nil
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages conditions on the resource through it.
func (in *SearchConfig) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event and
// metric recording.
func (in *SearchConfig) GetKind() string { return "SearchConfig" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *SearchConfig) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// +kubebuilder:object:root=true

// SearchConfigList contains a list of SearchConfig
type SearchConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []SearchConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SearchConfig{}, &SearchConfigList{})
}
