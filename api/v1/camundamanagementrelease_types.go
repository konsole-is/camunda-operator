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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

// CamundaManagementReleaseSpec gives the versions and environment of a
// management plane. Only the apps that the plane selects run.
// +kubebuilder:validation:XValidation:rule="!has(self.images) || !has(self.images.keycloak) || has(self.keycloak)",message="images.keycloak needs keycloak.version"
// +kubebuilder:validation:XValidation:rule="!has(self.images) || !has(self.images.console) || has(self.console)",message="images.console needs console.version"
// +kubebuilder:validation:XValidation:rule="!has(self.images) || !(has(self.images.hubRestapi) || has(self.images.hubWebsockets)) || has(self.hub)",message="Hub images need hub.version"
// +kubebuilder:validation:XValidation:rule="!has(self.images) || !(has(self.images.webModelerRestapi) || has(self.images.webModelerWebsockets)) || has(self.webModeler)",message="Web Modeler images need webModeler.version"
type CamundaManagementReleaseSpec struct {
	// Identity sets the Management Identity version. Its minor determines which web apps the plane can run.
	// +kubebuilder:validation:XValidation:rule="!has(self.extraEnv) || self.extraEnv.all(e, e.name != 'KEYCLOAK_URL' && e.name != 'KEYCLOAK_REALM')",message="extraEnv must not set KEYCLOAK_URL or KEYCLOAK_REALM"
	Identity ManagementAppRelease `json:"identity"`
	// Keycloak applies only to Keycloak that the operator runs. Install the matching Keycloak Operator.
	// +optional
	Keycloak *ManagementKeycloakRelease `json:"keycloak,omitempty"`
	// Console supplies Console on 8.9.
	// +optional
	Console *ManagementAppRelease `json:"console,omitempty"`
	// WebModeler supplies Web Modeler on 8.9.
	// +optional
	WebModeler *ManagementWebRelease `json:"webModeler,omitempty"`
	// Hub supplies Camunda Hub on 8.10.
	// +optional
	Hub *ManagementWebRelease `json:"hub,omitempty"`
	// DatabaseServer supplies the PostgreSQL major of the built-in server. External databases ignore it.
	// +optional
	DatabaseServer *ManagementDatabaseRelease `json:"databaseServer,omitempty"`
	// Images pins a full image by tag or digest. An inline version that differs from this release skips its pin.
	// +optional
	Images *ManagementReleaseImages `json:"images,omitempty"`
}

// ManagementAppRelease sets a version and environment for a single process.
type ManagementAppRelease struct {
	// Version is the full version of the app.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	Version        string `json:"version"`
	ReleaseEnvSpec `json:",inline"`
}

// ManagementWebRelease sets a shared version and separate environments for the two processes.
type ManagementWebRelease struct {
	// Version tags both images.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	Version string `json:"version"`
	// Restapi adds environment variables to the REST API.
	// +optional
	Restapi *ReleaseEnvSpec `json:"restapi,omitempty"`
	// Websockets adds environment variables to the WebSocket server.
	// +optional
	Websockets *ReleaseEnvSpec `json:"websockets,omitempty"`
}

// ManagementDatabaseRelease sets the version of a new PostgreSQL server.
type ManagementDatabaseRelease struct {
	// Version is a PostgreSQL major such as "17". A running server refuses a major change.
	// +kubebuilder:validation:Pattern=`^\d+$`
	Version string `json:"version"`
}

// ManagementKeycloakRelease sets the managed Keycloak image version and environment.
type ManagementKeycloakRelease struct {
	// Version is the Keycloak version without the image tag prefix.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	Version string `json:"version"`
	// ExtraEnv accepts literal values and Secret keys in the plane namespace.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:XValidation:rule="self.all(e, !has(e.valueFrom) || (!has(e.value) && has(e.valueFrom.secretKeyRef) && !has(e.valueFrom.configMapKeyRef) && !has(e.valueFrom.fieldRef) && !has(e.valueFrom.resourceFieldRef) && !has(e.valueFrom.fileKeyRef)))",message="Keycloak extraEnv accepts only a literal value or a Secret key"
	// +optional
	ExtraEnv []corev1.EnvVar `json:"extraEnv,omitempty"`
}

// ManagementReleaseImages holds full image references for individual processes.
type ManagementReleaseImages struct {
	// Identity is the image of Management Identity.
	// +kubebuilder:validation:Pattern=`^[^@\s]+(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$`
	// +optional
	Identity string `json:"identity,omitempty"`
	// Keycloak is the image of managed Keycloak.
	// +kubebuilder:validation:Pattern=`^[^@\s]+(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$`
	// +optional
	Keycloak string `json:"keycloak,omitempty"`
	// Console is the image of Console.
	// +kubebuilder:validation:Pattern=`^[^@\s]+(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$`
	// +optional
	Console string `json:"console,omitempty"`
	// WebModelerRestapi is the image of the Web Modeler REST API.
	// +kubebuilder:validation:Pattern=`^[^@\s]+(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$`
	// +optional
	WebModelerRestapi string `json:"webModelerRestapi,omitempty"`
	// WebModelerWebsockets is the image of the Web Modeler WebSocket server.
	// +kubebuilder:validation:Pattern=`^[^@\s]+(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$`
	// +optional
	WebModelerWebsockets string `json:"webModelerWebsockets,omitempty"`
	// HubRestapi is the image of the Hub REST API.
	// +kubebuilder:validation:Pattern=`^[^@\s]+(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$`
	// +optional
	HubRestapi string `json:"hubRestapi,omitempty"`
	// HubWebsockets is the image of the Hub WebSocket server.
	// +kubebuilder:validation:Pattern=`^[^@\s]+(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$`
	// +optional
	HubWebsockets string `json:"hubWebsockets,omitempty"`
}

// ManagementVersions holds the version of each component of a plane,
// each as a full semantic version.
type ManagementVersions struct {
	// Identity is the Management Identity version, for example 8.9.10.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	Identity string `json:"identity"`
	// Keycloak is the Keycloak version. It is required in the keycloak mode.
	// Camunda 8.9 supports only Keycloak 26.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Keycloak string `json:"keycloak,omitempty"`
	// Console is the Console version. It is required while
	// spec.console is set.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Console string `json:"console,omitempty"`
	// WebModeler is the Web Modeler version. It is required while
	// spec.webModeler is set.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	WebModeler string `json:"webModeler,omitempty"`
	// Hub is the Hub version, for example 8.10.9. It is required while
	// spec.hub is set.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Hub string `json:"hub,omitempty"`
}

// ManagementDowngrade confirms one downgrade on a specific plane.
type ManagementDowngrade struct {
	// PlaneUID identifies the plane, even after a replacement with the same name.
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MinLength=1
	PlaneUID types.UID `json:"planeUID"`
	// Sequence is one more than status.downgrade.sequence, starting at one.
	// +kubebuilder:validation:Minimum=1
	Sequence int64 `json:"sequence"`
	// Versions lists the exact targets for all enabled apps.
	Versions ManagementVersions `json:"versions"`
}

// ManagementDowngradeStatus records a confirmation before any workload changes.
type ManagementDowngradeStatus struct {
	// Sequence is the last confirmation number that the plane accepted.
	Sequence int64 `json:"sequence"`
	// Inactive keeps the last applied version of each disabled app. Re-enabling it can reuse the same database.
	// +optional
	Inactive map[string]string `json:"inactive,omitempty"`
	// Observed keeps the highest version seen for each app during a partial
	// rollout or a refused downgrade, even if a workload disappears.
	// +optional
	Observed map[string]string `json:"observed,omitempty"`
	// Target holds the approved versions until the apply succeeds or the target changes.
	// +optional
	Target *ManagementVersions `json:"target,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:printcolumn:name="Identity",type=string,JSONPath=`.spec.identity.version`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:resource:scope=Cluster

// CamundaManagementRelease supplies a tested set of versions to any number of management planes.
type CamundaManagementRelease struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of CamundaManagementRelease
	// +required
	Spec CamundaManagementReleaseSpec `json:"spec"`
}

// +kubebuilder:object:root=true

// CamundaManagementReleaseList contains a list of CamundaManagementRelease
type CamundaManagementReleaseList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []CamundaManagementRelease `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CamundaManagementRelease{}, &CamundaManagementReleaseList{})
}
