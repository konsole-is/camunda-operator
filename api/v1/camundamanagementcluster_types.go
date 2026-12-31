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
)

// The condition vocabulary that only CamundaManagementCluster reports. The
// shared vocabulary is in conditions.go.
const (
	// ConditionKeycloakReady is the condition of the Keycloak that the
	// operator runs. It reads Disabled in the externalKeycloak and the oidc
	// modes, because the operator runs no Keycloak in these modes.
	ConditionKeycloakReady = "KeycloakReady"
	// ConditionIdentityReady is the condition of the Management Identity
	// workload.
	ConditionIdentityReady = "IdentityReady"
	// ConditionConsoleReady is the condition of the Console workload. It
	// reads Disabled while console is unset.
	ConditionConsoleReady = "ConsoleReady"
	// ConditionWebModelerReady is the condition of the two Web Modeler
	// workloads. It reads Disabled while webModeler is unset.
	ConditionWebModelerReady = "WebModelerReady"
	// ConditionHubReady is the condition of the two Hub workloads. It reads
	// Disabled while hub is unset.
	ConditionHubReady = "HubReady"
	// ConditionManagementAuthReady is the condition of the
	// ManagementAuthConfig that this management cluster writes.
	ConditionManagementAuthReady = "ManagementAuthReady"
	// ConditionSecretsReady is the condition of the Secrets that the operator
	// generates: the client secrets and the initial admin password. It reads
	// Disabled in the oidc mode. In that mode, the platform config names every
	// client secret, and the first administrator is a token claim.
	ConditionSecretsReady = "SecretsReady"
	// ConditionServiceAccountsReady is the condition of the ServiceAccounts
	// that the workloads of the management plane run under: the account of
	// spec.serviceAccount, and the account of each component block that sets
	// serviceAccount.
	ConditionServiceAccountsReady = "ServiceAccountsReady"
	// ConditionOptimizeCallbacksReady reports the state of the login callback
	// of every Optimize in status.optimize. It reads Healthy when the Optimize
	// client of the realm has all of the callbacks and the first
	// administrator has the Optimize role of the realm.
	//
	// Two reasons read True and say nothing about the realm. Disabled is the
	// oidc mode. In that mode, the identity provider of the platform config
	// holds the callback URLs, and the operator changes nothing. Suspended is
	// a plane that spec.suspend scaled to zero. The operator does not read or
	// change its realm.
	ConditionOptimizeCallbacksReady = "OptimizeCallbacksReady"

	// ReasonDowngradeAccepted means that the plane accepted the confirmation and will apply its target.
	ReasonDowngradeAccepted = "DowngradeAccepted"
	// ReasonRecordingVersions means that the plane is saving its version history before changing workloads.
	ReasonRecordingVersions = "RecordingVersions"
	// ReasonKeycloakOperatorNotInstalled means that spec.identityProvider
	// selects keycloak and that the Kubernetes cluster does not serve the
	// Keycloak kind of the Keycloak Operator. Install the Keycloak Operator,
	// or select another mode.
	ReasonKeycloakOperatorNotInstalled = "KeycloakOperatorNotInstalled"
	// ReasonConflict means that a cluster-scoped object with the name that
	// this management cluster writes already exists and has another owner.
	// The message names the object. Set managementAuthConfigName to a free
	// name, or remove the object.
	ReasonConflict = "Conflict"
	// ReasonWriteFailed means that a write of the operator was refused. On
	// Ready, the write is the ManagementAuthConfig. On OptimizeCallbacksReady,
	// it is the Optimize client of the realm. The message holds the answer of
	// the API server or of Keycloak. The operator tries again.
	ReasonWriteFailed = "WriteFailed"
	// ReasonStepFailed means that a step of the operator did not finish. A
	// step is work that the management plane does outside its workloads,
	// usually a call to the Kubernetes API. The message names the step and
	// the error. Ready is False for that attempt, even when every workload is
	// healthy, because the operator did not complete its work. Every other condition keeps its
	// last value. The operator tries again.
	ReasonStepFailed = "StepFailed"
	// ReasonClaimedElsewhere means that another management cluster already
	// claims a selected CamundaCluster. A cluster has one management plane,
	// so the operator does not change the cluster. The message names the
	// holder.
	ReasonClaimedElsewhere = "ClaimedElsewhere"
	// ReasonRealmClaimedElsewhere means that this management cluster cannot
	// use the Keycloak realm that spec.identityProvider names. Another
	// management cluster holds the realm, or a Lease that this operator did
	// not write blocks it. A realm has one management plane. Thus the operator
	// starts nothing new for this plane and writes nothing in that realm. It
	// tries again on its retry interval. Workloads that already run keep
	// running. The message names the holder, or the Lease to remove.
	//
	// Both Keycloak modes report this reason. An externalKeycloak plane can
	// name the Service address of a Keycloak that the operator runs. Thus the
	// realm of that Keycloak is claimed like any other realm.
	ReasonRealmClaimedElsewhere = "RealmClaimedElsewhere"
	// ReasonNotReady means that a selected CamundaCluster is not attached
	// yet. The cluster publishes no gateway endpoints, so Web Modeler cannot
	// deploy to it, or the cluster changed while the operator claimed it. The
	// reason clears when the cluster is stable.
	ReasonNotReady = "NotReady"
	// ReasonImmutableAfterStart means that identity.admin changed after
	// Management Identity started. Identity stores the initial administrator
	// in its database and reads the setting only on the first start. Thus the
	// operator refuses the change, because it has no effect.
	ReasonImmutableAfterStart = "ImmutableAfterStart"
	// ReasonBasicAuthUserFailed means that the operator failed to create the
	// user that Web Modeler or Hub deploys with on a basic-auth CamundaCluster.
	// The row of that cluster in status.clusters carries the message.
	ReasonBasicAuthUserFailed = "BasicAuthUserFailed"
	// ReasonOptimizeClientMissing means that the realm has no Optimize
	// client and Management Identity has started. Identity creates that
	// client only while it starts. Thus the client comes back only when
	// Management Identity starts again. While Identity still rolls out, the
	// condition shows PrerequisiteNotMet. The operator tries again on its
	// retry interval.
	ReasonOptimizeClientMissing = "OptimizeClientMissing"
	// ReasonNoCallbacks means that no Optimize of this management plane
	// names a URL, so there is no login callback to register. Set
	// spec.externalUrl on a CamundaOptimize that names this management plane.
	ReasonNoCallbacks = "NoCallbacks"
	// ReasonAdminRoleGrantFailed means that the operator failed to give the
	// first administrator the Optimize role of the realm. The message says
	// what stopped it: the realm holds no user of that name, it holds no
	// Optimize role, or Keycloak refused the write. The operator tries again
	// on its retry interval.
	ReasonAdminRoleGrantFailed = "AdminRoleGrantFailed"

	// ReasonInvalidCABundle means that the key of caBundleSecretRef holds no
	// certificate in PEM form, so the operator cannot verify the certificate
	// of Keycloak. Put the certificate authority of Keycloak in that key, in
	// PEM form.
	ReasonInvalidCABundle = "InvalidCABundle"

	// ReasonAwaitingBackup means that the plane ran Web Modeler, and that Hub
	// waits for a backup of a database with no completed migration. Back up
	// the database, then set the annotation
	// camunda.io/hub-migration-backup-taken: "true" on the
	// CamundaManagementCluster. HubReady and Ready carry this reason.
	ReasonAwaitingBackup = "AwaitingBackup"
	// ReasonMigrating means that one Hub pod migrates the database of Hub, or
	// starts to. No Service sends traffic to it, and Hub serves when it is
	// ready. When the pod fails, the message says why, and the operator does
	// not roll back. HubReady and Ready carry this reason.
	ReasonMigrating = "Migrating"
)

// The names of the entries of status.endpoints of a
// CamundaManagementCluster.
const (
	// EndpointKeycloak routes the Keycloak that the operator runs, under
	// /auth. It is present only in the keycloak mode.
	EndpointKeycloak = "keycloak"
	// EndpointIdentity routes Management Identity.
	EndpointIdentity = "identity"
	// EndpointConsole routes Console. It is present only while spec.console
	// is set.
	EndpointConsole = "console"
	// EndpointWebModeler routes the Web Modeler application and its API. It
	// is present only while spec.webModeler is set.
	EndpointWebModeler = "web-modeler"
	// EndpointWebModelerWebsockets routes the live updates of Web Modeler. It
	// is present only while spec.webModeler is set.
	EndpointWebModelerWebsockets = "web-modeler-websockets"
	// EndpointHub routes the Hub application and its API. It is present only
	// while spec.hub is set.
	EndpointHub = "hub"
	// EndpointHubWebsockets routes the live updates of Hub. It is present
	// only while spec.hub is set.
	EndpointHubWebsockets = "hub-websockets"
)

// CamundaManagementClusterSpec describes one management plane: Management
// Identity, its identity provider, and, when set, Console and Web Modeler on
// Camunda 8.9 or Hub on Camunda 8.10.
// +kubebuilder:validation:XValidation:rule="has(self.identityProvider.oidc) ? has(self.identity.admin.claimName) : has(self.identity.admin.username)",message="identity.admin: set claimName and claimValue in oidc mode, username in the keycloak modes"
// +kubebuilder:validation:XValidation:rule="!has(self.identityProvider.oidc) || !has(self.identity.admin.passwordSecretRef)",message="identity.admin.passwordSecretRef applies to the keycloak modes only"
// +kubebuilder:validation:XValidation:rule="!has(self.webModeler) || has(self.identityProvider.oidc) || has(self.identity.admin.email)",message="identity.admin.email is required when webModeler is set in a keycloak mode"
// +kubebuilder:validation:XValidation:rule="!has(self.hub) || (!has(self.console) && !has(self.webModeler))",message="hub replaces console and webModeler; remove them"
// +kubebuilder:validation:XValidation:rule="!has(self.hub) || has(self.identityProvider.oidc) || has(self.identity.admin.email)",message="identity.admin.email is required when hub is set in a keycloak mode"
type CamundaManagementClusterSpec struct {
	// ReleaseRef names a CamundaManagementRelease. Each inline version takes precedence.
	// Without a release, set every enabled version on this plane.
	// +kubebuilder:validation:MinLength=1
	// +optional
	ReleaseRef string `json:"releaseRef,omitempty"`
	// PlatformConfigRef names the cluster-scoped CamundaPlatformConfig that
	// holds the license and the image settings. In the oidc mode, it also
	// holds the identity provider and every client of the management plane.
	// +kubebuilder:validation:MinLength=1
	PlatformConfigRef string `json:"platformConfigRef"`
	// Suspend scales every workload of this management cluster to zero. The
	// ManagementAuthConfig, the claims on the orchestration clusters, and the
	// Console ping settings stay. Thus nothing else must change while the
	// management plane is down.
	// +optional
	Suspend bool `json:"suspend,omitempty"`
	// ClusterSelector selects the CamundaClusters that Console and Web
	// Modeler, or Hub, serve, in every namespace that namespaceSelector
	// permits. An unset selector selects no cluster. An empty selector ({})
	// selects every cluster.
	// +optional
	ClusterSelector *metav1.LabelSelector `json:"clusterSelector,omitempty"`
	// NamespaceSelector limits clusterSelector to the namespaces whose labels
	// match. It selects on the labels of the Namespace objects, as the
	// namespaceSelector of an admission webhook does. An unset or empty ({})
	// selector permits every namespace.
	// +optional
	NamespaceSelector *metav1.LabelSelector `json:"namespaceSelector,omitempty"`
	// ManagementAuthConfigName is the name of the cluster-scoped
	// ManagementAuthConfig that this management cluster writes. A
	// CamundaOptimize reads it through its managementAuthRef. Empty means the
	// name of this resource.
	// +optional
	ManagementAuthConfigName string `json:"managementAuthConfigName,omitempty"`
	// ServiceAccount configures the ServiceAccount of every workload of this
	// management plane, except a component that sets a serviceAccount block of
	// its own. A PluginRequest of the plane targets this account, so the
	// access that a plugin grants goes to these workloads. When name is unset,
	// the account is <name>-management. No two accounts of one management
	// plane can have the same name, or Ready reports InvalidReference. The
	// name default needs create false.
	// +kubebuilder:validation:XValidation:rule="!has(self.name) || self.name != 'default' || (has(self.create) && !self.create)",message="serviceAccount.name default requires create: false"
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`
	// IdentityProvider selects where users authenticate. Exactly one of
	// keycloak, externalKeycloak, or oidc is set.
	// +kubebuilder:validation:XValidation:rule="[has(self.keycloak), has(self.externalKeycloak), has(self.oidc)].filter(x, x).size() == 1",message="exactly one identity provider: keycloak, externalKeycloak, or oidc"
	IdentityProvider IdentityProviderSpec `json:"identityProvider"`
	// Identity configures Management Identity. Console, Web Modeler, Hub, and
	// Optimize authenticate through it, so the operator always deploys it.
	// Identity 8.10 serves Hub and refuses Console and Web Modeler. Identity
	// 8.9 serves Console and Web Modeler and refuses Hub.
	Identity IdentitySpec `json:"identity"`
	// Console configures Console. While it is unset, the operator does not
	// deploy Console.
	// +optional
	Console *ConsoleSpec `json:"console,omitempty"`
	// WebModeler configures Web Modeler. While it is unset, the operator does
	// not deploy Web Modeler.
	// +optional
	WebModeler *WebModelerSpec `json:"webModeler,omitempty"`
	// Hub configures Camunda Hub, which replaces Console and Web Modeler in
	// Camunda 8.10. While it is unset, the operator does not deploy Hub. It
	// excludes console and webModeler, and it needs an identity version of
	// 8.10 or later.
	// +optional
	Hub *HubSpec `json:"hub,omitempty"`
}

// IdentityProviderSpec holds one of the three identity provider modes.
type IdentityProviderSpec struct {
	// Keycloak runs Keycloak through the Keycloak Operator. The Keycloak
	// Operator must be installed on the Kubernetes cluster.
	// +optional
	Keycloak *ManagedKeycloakSpec `json:"keycloak,omitempty"`
	// ExternalKeycloak connects Management Identity to a Keycloak that you
	// run. Management Identity still creates the realm, the clients, and the
	// initial administrator in it.
	// +optional
	ExternalKeycloak *ExternalKeycloakSpec `json:"externalKeycloak,omitempty"`
	// OIDC connects Management Identity to the identity provider of the
	// referenced CamundaPlatformConfig.
	// +optional
	OIDC *ManagementOIDCSpec `json:"oidc,omitempty"`
}

// ManagedKeycloakSpec configures the Keycloak that the operator runs through
// the Keycloak Operator.
type ManagedKeycloakSpec struct {
	// Version is the Keycloak version, as a full semantic version. Camunda
	// 8.9 supports only Keycloak 26. The default image is
	// camunda/keycloak:quay-optimized-<version>. A matching release pin
	// takes precedence over the platform repository.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// ExternalURL is the URL where browsers reach Keycloak, with the /auth
	// path. It is the front-channel issuer of every token. Management
	// Identity uses the front-channel URL since 8.5.3, so the Identity pods
	// must also reach it. Management Identity administers Keycloak through
	// the Service that the Keycloak Operator creates, not through this URL.
	//
	// The operator appends /realms/<realm> to this URL, so the URL has no
	// query and no fragment.
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https') && url(self).getHostname() != ''",message="externalUrl must be a valid http or https URL"
	// +kubebuilder:validation:XValidation:rule="!isURL(self) || url(self).getEscapedPath() == '/auth'",message="externalUrl must carry the /auth path, for example https://keycloak.example.com/auth"
	// +kubebuilder:validation:XValidation:rule="!self.contains('?') && !self.contains('#')",message="externalUrl must carry no query and no fragment"
	ExternalURL string `json:"externalUrl"`
	// DatabaseConfigRef names the DatabaseConfig of the Keycloak database, in
	// the namespace of this resource. Keycloak needs its own PostgreSQL
	// database.
	// +kubebuilder:validation:MinLength=1
	DatabaseConfigRef string `json:"databaseConfigRef"`
	// Replicas is the number of Keycloak instances. Defaults to 1.
	// +kubebuilder:validation:Minimum=0
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`
	// Resources are the CPU and memory of the Keycloak container.
	// +optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty"`
	// ServiceAccount gives the Keycloak pods a ServiceAccount of their own.
	// When unset, they run under spec.serviceAccount. When set, they run
	// under <name>-keycloak, or under name, and they do not get the access that a
	// plugin grants to the account of spec.serviceAccount. The name default
	// needs create false.
	// +kubebuilder:validation:XValidation:rule="!has(self.name) || self.name != 'default' || (has(self.create) && !self.create)",message="identityProvider.keycloak.serviceAccount.name default requires create: false"
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`
	// Scheduling constraints of the Keycloak pods. The Keycloak Operator
	// prefers separate nodes for these pods. From Keycloak 26.4,
	// topologySpreadConstraints replaces that preference, and podAntiAffinity
	// only adds a rule. Before 26.4, podAntiAffinity replaces the preference,
	// and topologySpreadConstraints only adds a rule.
	// +optional
	Scheduling *SchedulingSpec `json:"scheduling,omitempty"`
	// PodDisruptionBudget limits how many Keycloak pods the drain of a node
	// can stop at the same time. By default, a Keycloak with two or more
	// replicas loses at most one pod at a time.
	// +optional
	PodDisruptionBudget *PodDisruptionBudgetSpec `json:"podDisruptionBudget,omitempty"`
}

// ExternalKeycloakSpec connects Management Identity to a Keycloak that you
// run.
// +kubebuilder:validation:XValidation:rule="!has(self.caBundleSecretRef) || !isURL(self.url) || url(self.url).getScheme() == 'https'",message="caBundleSecretRef requires an https url"
type ExternalKeycloakSpec struct {
	// URL is the URL of Keycloak, with the /auth path when Keycloak has one.
	// Management Identity uses this URL, so it must resolve from inside the
	// Kubernetes cluster.
	//
	// The operator appends /realms/<realm> to this URL, so the URL has no
	// query and no fragment. The URL is also in the annotations of the Lease
	// that claims the realm, so its length has a limit.
	//
	// The URL has no user and no password. The operator does not support a
	// Keycloak behind a proxy that needs basic authentication.
	// +kubebuilder:validation:MaxLength=2048
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https') && url(self).getHostname() != ''",message="url must be a valid http or https URL"
	// +kubebuilder:validation:XValidation:rule="!self.contains('?') && !self.contains('#')",message="url must carry no query and no fragment"
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[a-zA-Z][a-zA-Z0-9+.-]*://[^/?#]*@')",message="url must carry no user and no password, for example https://keycloak.example.com/auth. The operator does not support a Keycloak behind a proxy that needs basic authentication"
	URL string `json:"url"`
	// Realm is the realm that Management Identity creates and uses. Empty
	// means camunda-platform. The realm is part of the issuer, the token, and
	// the JWKS URLs that Management Identity builds. Thus it holds only
	// letters, digits, dots, hyphens, and underscores, and its length has a
	// limit, as the URL has.
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:XValidation:rule="self == '' || self.matches('^[a-zA-Z0-9]([a-zA-Z0-9._-]*[a-zA-Z0-9])?$')",message="realm must hold letters, digits, dots, hyphens, and underscores, and start and end with a letter or a digit"
	// +optional
	Realm string `json:"realm,omitempty"`
	// AdminCredentialsSecretRef names the Secret with the Keycloak
	// administrator credentials. Management Identity uses them to create the
	// realm, the clients, and the initial administrator.
	AdminCredentialsSecretRef LocalCredentialsSecretRef `json:"adminCredentialsSecretRef"`
	// CABundleSecretRef names the Secret key that holds the certificate
	// authority of Keycloak, in PEM form. The operator signs in to Keycloak to
	// register the login callbacks of Optimize. It then trusts this authority
	// and the trust store of its own image. Set it when a public authority did
	// not sign the certificate of Keycloak. It is valid only with an https
	// url.
	// +optional
	CABundleSecretRef *LocalSecretKeyRef `json:"caBundleSecretRef,omitempty"`
}

// ManagementOIDCSpec selects the identity provider of the referenced
// CamundaPlatformConfig. The clients of the management plane are in that
// config, under spec.auth.oidc.management.clients, so this block has no
// fields.
type ManagementOIDCSpec struct{}

// IdentitySpec configures Management Identity.
//
// The operator owns the Keycloak URL and the realm of the container. Both
// come from spec.identityProvider, so the API server refuses an extraEnv
// entry for KEYCLOAK_URL or KEYCLOAK_REALM. In a Keycloak mode, this
// management plane claims the realm that they name. With an override,
// Management Identity writes the login callbacks of Optimize to another
// realm. status.callbackRealm does not name that realm, the operator does
// not remove the callbacks from it, and another management plane can hold
// it.
// +kubebuilder:validation:XValidation:rule="!has(self.extraEnv) || self.extraEnv.all(e, e.name != 'KEYCLOAK_URL' && e.name != 'KEYCLOAK_REALM')",message="extraEnv must not set KEYCLOAK_URL or KEYCLOAK_REALM. Both follow from spec.identityProvider, and in a Keycloak mode this management plane claims the realm they name"
type IdentitySpec struct {
	// Version is the Management Identity version, as a full semantic version.
	// The operator refuses a version whose minor it does not support.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// ExternalURL is the URL where browsers reach Management Identity.
	// Identity registers it as the redirect URI of its own client. Identity
	// serves under the path of this URL, so it can share one host with
	// Keycloak, Console, and Web Modeler. A URL with a path other than "/"
	// must use https, because Camunda requires https for Identity under a
	// path.
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https') && url(self).getHostname() != ''",message="externalUrl must be a valid http or https URL"
	// +kubebuilder:validation:XValidation:rule="!isURL(self) || url(self).getScheme() != 'http' || url(self).getEscapedPath() in ['', '/']",message="externalUrl with a path needs https. Management Identity serves under a path only over https"
	// +kubebuilder:validation:XValidation:rule="!self.contains('%')",message="externalUrl must carry no percent-encoded character: the operator passes the decoded path to Management Identity"
	// +kubebuilder:validation:XValidation:rule="!self.contains('\\\\')",message="externalUrl must carry no backslash: browsers read one in the path as a slash, and the operator does not"
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[^?#]*/[.][.]?([/?#]|$)')",message="externalUrl must carry no . or .. path segment: browsers remove them, and the operator does not"
	ExternalURL string `json:"externalUrl"`
	// DatabaseConfigRef names the DatabaseConfig of the Management Identity
	// database, in the namespace of this resource. Identity needs its own
	// PostgreSQL database.
	// +kubebuilder:validation:MinLength=1
	DatabaseConfigRef string `json:"databaseConfigRef"`
	// ServiceAccount gives the Management Identity pods a ServiceAccount of their own.
	// When unset, they run under spec.serviceAccount. When set, they run
	// under <name>-identity, or under name, and they do not get the access that a
	// plugin grants to the account of spec.serviceAccount. The name default
	// needs create false.
	// +kubebuilder:validation:XValidation:rule="!has(self.name) || self.name != 'default' || (has(self.create) && !self.create)",message="identity.serviceAccount.name default requires create: false"
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`
	// Admin names the first administrator of the management plane.
	Admin        IdentityAdminSpec `json:"admin"`
	WorkloadSpec `json:",inline"`
}

// IdentityAdminSpec names the first administrator of the management plane.
// Management Identity reads it only on the first start and stores the result
// in its database.
//
// In the oidc mode, the administrator is a claim of the tokens that the
// provider issues. Set claimName and claimValue. A later change of the claim
// shows ImmutableAfterStart. In the two Keycloak modes, the administrator is
// the first Keycloak user. Set username. A later change creates a second
// user, and the first user keeps its access.
// +kubebuilder:validation:XValidation:rule="(has(self.claimName) && has(self.claimValue)) != has(self.username)",message="set claimName and claimValue (oidc mode) or username (keycloak modes)"
// +kubebuilder:validation:XValidation:rule="has(self.claimName) == has(self.claimValue)",message="set claimName and claimValue together"
type IdentityAdminSpec struct {
	// ClaimName is the token claim that identifies the administrator, for
	// example oid or sub. Set it in the oidc mode. The operator records the
	// claim as <claimName>=<claimValue> and splits it at the first equals
	// sign. Thus the name cannot hold an equals sign.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:XValidation:rule="!self.contains('=')",message="claimName must not hold an equals sign"
	// +optional
	ClaimName string `json:"claimName,omitempty"`
	// ClaimValue is the value of the claim for the administrator.
	// Set it in the oidc mode.
	// +kubebuilder:validation:MinLength=1
	// +optional
	ClaimValue string `json:"claimValue,omitempty"`
	// Username is the name of the first Keycloak user. Set it in the keycloak
	// and the externalKeycloak modes. Management Identity creates the user on
	// its first start. A later change of this field creates a second user and
	// does not rename the first user.
	// +kubebuilder:validation:MinLength=1
	// +optional
	Username string `json:"username,omitempty"`
	// PasswordSecretRef names the Secret key that holds the password of the
	// first Keycloak user. The operator generates a password when this is
	// unset.
	// +optional
	PasswordSecretRef *LocalSecretKeyRef `json:"passwordSecretRef,omitempty"`
	// Email is the email address of the first Keycloak user. Web Modeler
	// needs an address for every person who signs in. Thus it is required
	// when webModeler is set in a Keycloak mode.
	// +kubebuilder:validation:MinLength=3
	// +optional
	Email string `json:"email,omitempty"`
}

// ConsoleSpec configures Console.
type ConsoleSpec struct {
	// Version is the Console version, as a full semantic version. The
	// operator refuses a version whose minor it does not support.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// ExternalURL is the URL where browsers reach Console. Console serves
	// under the path of this URL. Every selected CamundaCluster reports to
	// Console through its Kubernetes Service. Thus the clusters do not need
	// an Ingress in front of Console.
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https') && url(self).getHostname() != ''",message="externalUrl must be a valid http or https URL"
	// +kubebuilder:validation:XValidation:rule="!self.contains('%')",message="externalUrl must carry no percent-encoded character: the operator passes the decoded path to Console"
	// +kubebuilder:validation:XValidation:rule="!self.contains('\\\\')",message="externalUrl must carry no backslash: browsers read one in the path as a slash, and the operator does not"
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[^?#]*/[.][.]?([/?#]|$)')",message="externalUrl must carry no . or .. path segment: browsers remove them, and the operator does not"
	ExternalURL string `json:"externalUrl"`
	// ServiceAccount gives the Console pods a ServiceAccount of their own.
	// When unset, they run under spec.serviceAccount. When set, they run
	// under <name>-console, or under name, and they do not get the access
	// that a plugin grants to the account of spec.serviceAccount. The name
	// default needs create false.
	// +kubebuilder:validation:XValidation:rule="!has(self.name) || self.name != 'default' || (has(self.create) && !self.create)",message="console.serviceAccount.name default requires create: false"
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`
	WorkloadSpec   `                    json:",inline"`
}

// WebModelerSpec configures Web Modeler. Web Modeler runs as two workloads:
// the restapi process and the websockets process.
type WebModelerSpec struct {
	// Version is the Web Modeler version, as a full semantic version. The
	// operator refuses a version whose minor it does not support.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// ExternalURL is the URL where browsers reach Web Modeler.
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https') && url(self).getHostname() != ''",message="externalUrl must be a valid http or https URL"
	// +kubebuilder:validation:XValidation:rule="!self.contains('%')",message="externalUrl must carry no percent-encoded character: the operator passes the decoded path to Web Modeler"
	// +kubebuilder:validation:XValidation:rule="!self.contains('\\\\')",message="externalUrl must carry no backslash: browsers read one in the path as a slash, and the operator does not"
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[^?#]*/[.][.]?([/?#]|$)')",message="externalUrl must carry no . or .. path segment: browsers remove them, and the operator does not"
	ExternalURL string `json:"externalUrl"`
	// WebsocketsExternalURL is the URL where browsers reach the websockets
	// process. Web Modeler sends live updates through it.
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https') && url(self).getHostname() != ''",message="websocketsExternalUrl must be a valid http or https URL"
	// +kubebuilder:validation:XValidation:rule="!self.contains('%')",message="websocketsExternalUrl must carry no percent-encoded character: the operator passes the decoded path to Web Modeler"
	// +kubebuilder:validation:XValidation:rule="!self.contains('\\\\')",message="websocketsExternalUrl must carry no backslash: browsers read one in the path as a slash, and the operator does not"
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[^?#]*/[.][.]?([/?#]|$)')",message="websocketsExternalUrl must carry no . or .. path segment: browsers remove them, and the operator does not"
	WebsocketsExternalURL string `json:"websocketsExternalUrl"`
	// DatabaseConfigRef names the DatabaseConfig of the Web Modeler database,
	// in the namespace of this resource. Web Modeler needs its own PostgreSQL
	// database.
	// +kubebuilder:validation:MinLength=1
	DatabaseConfigRef string `json:"databaseConfigRef"`
	// Mail configures the SMTP server that Web Modeler sends notifications
	// through. Web Modeler does not start without it.
	Mail WebModelerMailSpec `json:"mail"`
	// ServiceAccount gives the Web Modeler pods a ServiceAccount of their own.
	// When unset, they run under spec.serviceAccount. When set, they run
	// under <name>-web-modeler, or under name, and they do not get the access that a
	// plugin grants to the account of spec.serviceAccount. The name default
	// needs create false.
	// +kubebuilder:validation:XValidation:rule="!has(self.name) || self.name != 'default' || (has(self.create) && !self.create)",message="webModeler.serviceAccount.name default requires create: false"
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`
	// Restapi configures the workload of the restapi process.
	// +optional
	Restapi *WorkloadSpec `json:"restapi,omitempty"`
	// Websockets configures the workload of the websockets process.
	// +optional
	Websockets *WorkloadSpec `json:"websockets,omitempty"`
}

// HubSpec configures Camunda Hub. Hub runs as two workloads: the restapi
// process and the websockets process.
type HubSpec struct {
	// Version is the Hub version, as a full semantic version. The operator
	// refuses a version below 8.10.0 and a version whose minor it does not
	// support.
	// +kubebuilder:validation:Pattern=`^\d+\.\d+\.\d+$`
	// +optional
	Version string `json:"version,omitempty"`
	// ExternalURL is the URL where browsers reach Hub. Hub builds its login
	// redirects and the links in its notification emails from it.
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https') && url(self).getHostname() != ''",message="externalUrl must be a valid http or https URL"
	// +kubebuilder:validation:XValidation:rule="!self.contains('%')",message="externalUrl must carry no percent-encoded character: the operator passes the decoded path to Hub"
	// +kubebuilder:validation:XValidation:rule="!self.contains('\\\\')",message="externalUrl must carry no backslash: browsers read one in the path as a slash, and the operator does not"
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[^?#]*/[.][.]?([/?#]|$)')",message="externalUrl must carry no . or .. path segment: browsers remove them, and the operator does not"
	ExternalURL string `json:"externalUrl"`
	// WebsocketsExternalURL is the URL where browsers reach the websockets
	// process. Hub sends live updates through it.
	// +kubebuilder:validation:XValidation:rule="isURL(self) && (url(self).getScheme() == 'http' || url(self).getScheme() == 'https') && url(self).getHostname() != ''",message="websocketsExternalUrl must be a valid http or https URL"
	// +kubebuilder:validation:XValidation:rule="!self.contains('%')",message="websocketsExternalUrl must carry no percent-encoded character: the operator passes the decoded path to Hub"
	// +kubebuilder:validation:XValidation:rule="!self.contains('\\\\')",message="websocketsExternalUrl must carry no backslash: browsers read one in the path as a slash, and the operator does not"
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[^?#]*/[.][.]?([/?#]|$)')",message="websocketsExternalUrl must carry no . or .. path segment: browsers remove them, and the operator does not"
	WebsocketsExternalURL string `json:"websocketsExternalUrl"`
	// DatabaseConfigRef names the DatabaseConfig of the Hub database, in the
	// namespace of this resource. Hub needs its own PostgreSQL database.
	// +kubebuilder:validation:MinLength=1
	DatabaseConfigRef string `json:"databaseConfigRef"`
	// Mail configures the SMTP server that Hub sends notifications through.
	// Hub does not start without mail.fromAddress.
	Mail WebModelerMailSpec `json:"mail"`
	// ServiceAccount gives the Hub pods a ServiceAccount of their own. When
	// unset, they run under spec.serviceAccount. When set, they run under
	// <name>-hub, or under name, and they do not get the access that a plugin
	// grants to the account of spec.serviceAccount. The name default needs
	// create false.
	// +kubebuilder:validation:XValidation:rule="!has(self.name) || self.name != 'default' || (has(self.create) && !self.create)",message="hub.serviceAccount.name default requires create: false"
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`
	// Restapi configures the workload of the restapi process.
	// +optional
	Restapi *WorkloadSpec `json:"restapi,omitempty"`
	// Websockets configures the workload of the websockets process.
	// +optional
	Websockets *WorkloadSpec `json:"websockets,omitempty"`
}

// WebModelerMailSpec configures the SMTP server of Web Modeler or of Hub.
type WebModelerMailSpec struct {
	// SMTPHost is the host name of the SMTP server.
	// +kubebuilder:validation:MinLength=1
	SMTPHost string `json:"smtpHost"`
	// SMTPPort is the port of the SMTP server. Defaults to 587.
	// +kubebuilder:default=587
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	SMTPPort int32 `json:"smtpPort,omitempty"`
	// FromAddress is the address that Web Modeler or Hub sends from.
	// +kubebuilder:validation:MinLength=3
	FromAddress string `json:"fromAddress"`
	// FromName is the display name of the sender of Web Modeler or Hub mail.
	// +optional
	FromName string `json:"fromName,omitempty"`
	// TLS turns STARTTLS on. Defaults to true.
	// +optional
	TLS *bool `json:"tls,omitempty"`
	// CredentialsSecretRef names the Secret with the user and the password of
	// the SMTP server. Leave it unset for a server that needs no credentials.
	// +optional
	CredentialsSecretRef *LocalCredentialsSecretRef `json:"credentialsSecretRef,omitempty"`
}

// CamundaManagementClusterStatus is the observed state of a
// CamundaManagementCluster.
type CamundaManagementClusterStatus struct {
	// Versions holds the last set of versions that the operator applied to the plane.
	// +optional
	Versions *ManagementVersions `json:"versions,omitempty"`
	// Downgrade records the last confirmation and any move still in progress.
	// +optional
	Downgrade *ManagementDowngradeStatus `json:"downgrade,omitempty"`
	// ObservedGeneration is the last generation that the operator processed.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// ManagementAuthConfig is the name of the ManagementAuthConfig that this
	// management cluster writes. A CamundaOptimize reads it through its
	// managementAuthRef.
	// +optional
	ManagementAuthConfig string `json:"managementAuthConfig,omitempty"`
	// ServiceAccountName is the ServiceAccount that the workloads of this
	// management plane run under, except a component that sets a
	// serviceAccount block of its own. A PluginRequest of the plane targets
	// it. An extension that runs a pod for this plane reads it and does not
	// derive the name itself.
	// +optional
	ServiceAccountName string `json:"serviceAccountName,omitempty"`
	// Endpoints lists the routes of this management plane, sorted by name.
	// Each entry is a path on an external URL, with the Service and the port
	// that serve it. An access extension reads it and does not derive a
	// Service from the mode fields. The path of an entry is the path of the
	// external URL of its app, or / for a URL without a path. The entry
	// belongs to the host of that URL. keycloak is present in the keycloak
	// mode, and console while spec.console is set. web-modeler and
	// web-modeler-websockets are present while spec.webModeler is set, and
	// hub and hub-websockets while spec.hub is set. The longest matching path
	// prefix wins. The entries stay while the management plane
	// is suspended, because the Services stay.
	// +listType=map
	// +listMapKey=name
	// +optional
	Endpoints []Endpoint `json:"endpoints,omitempty"`
	// Clusters lists every CamundaCluster that clusterSelector matched, and
	// shows whether the management plane serves it.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	// +optional
	Clusters []AttachedClusterStatus `json:"clusters,omitempty"`
	// Optimize lists every CamundaOptimize that names the ManagementAuthConfig
	// of this management cluster and sets spec.externalUrl, sorted by
	// namespace and name. The management plane registers the login callback
	// of each one on the Optimize client of the realm.
	//
	// The list is empty in the oidc mode. In that mode, the identity provider
	// of the platform config holds the callback URLs.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	// +optional
	Optimize []AttachedOptimizeStatus `json:"optimize,omitempty"`
	// CallbackRealm is the Keycloak realm that this management plane last
	// gave to Management Identity, in the externalKeycloak mode. Identity
	// registers the login callbacks of Optimize in this realm when it starts.
	// Thus the field appears with the realm, not with the first registration.
	//
	// A value does not mean that the callbacks are still in the realm. When
	// the spec names another realm or the oidc mode, the operator first
	// removes the callbacks from this realm. The field stays until no
	// configuration of the old realm can write them back. That is the case
	// when no Management Identity pod of the old realm can run, and no
	// Deployment or ReplicaSet of it can start one. The field then disappears
	// or moves to the new realm. This change shows that the move is complete.
	//
	// The field is absent after a move into the keycloak or the oidc mode.
	// It is also absent while no login callback of this operator is
	// registered anywhere and nothing can write one back. The operator runs the
	// Keycloak of the keycloak mode, and deletes it with the management plane
	// or when the plane leaves that mode. Thus the field never names the
	// realm of that Keycloak. During a move into either mode, the field still
	// names the realm that the plane leaves.
	//
	// A Keycloak that is permanently gone never answers. To release its realm
	// with the callbacks in it, set the annotation
	// camunda.io/forget-callback-realm. Use the value that the
	// OptimizeCallbacksReady message names.
	// +optional
	CallbackRealm *KeycloakRealmTarget `json:"callbackRealm,omitempty"`
	// Hub records the move of this management plane from Web Modeler to Hub.
	// It is absent while the plane ran neither of them.
	// +optional
	Hub *HubStatus `json:"hub,omitempty"`
	// Conditions represent the current state. Ready holds the reason of a
	// failed pre-check, or StepFailed for a failed step. When the write of
	// the ManagementAuthConfig is the first failed step, Ready holds
	// WriteFailed instead. In the oidc mode it holds ImmutableAfterStart when
	// spec.identity.admin changed after Management Identity first started.
	// Otherwise it follows DisruptionBudgetsReady and the conditions of the
	// deployed components. When all of them are True, a failed
	// OptimizeCallbacksReady makes Ready False with its reason. The
	// per-component conditions (KeycloakReady, IdentityReady, ConsoleReady,
	// WebModelerReady, HubReady, ManagementAuthReady, SecretsReady,
	// MirroredSecretsReady, ServiceAccountsReady), DisruptionBudgetsReady, and
	// OptimizeCallbacksReady also appear here.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// HubMigrationPhase is the step that the move of a management plane from Web
// Modeler to Hub has reached.
// +kubebuilder:validation:Enum=Quiesced;Migrating;Completed
type HubMigrationPhase string

// The steps of the move from Web Modeler to Hub.
const (
	// HubMigrationQuiesced means that no Hub pod runs, and that Hub waits for
	// a backup of the database, or for its first migration pod.
	HubMigrationQuiesced HubMigrationPhase = "Quiesced"
	// HubMigrationMigrating means that one Hub pod migrates the database. The
	// operator does not roll the migration back.
	HubMigrationMigrating HubMigrationPhase = "Migrating"
	// HubMigrationCompleted means that Hub serves from its database. The
	// migration does not run again while migratedDatabases lists it.
	HubMigrationCompleted HubMigrationPhase = "Completed"
)

// HubStatus records the move of a management plane from Web Modeler to Hub.
type HubStatus struct {
	// RanWebModeler reports that the plane ran Web Modeler. Hub then starts on
	// a database with no completed migration only after a confirmed backup.
	// +optional
	RanWebModeler bool `json:"ranWebModeler,omitempty"`
	// Migration is the step that the move to migrationDatabaseAddress has
	// reached.
	// +optional
	Migration HubMigrationPhase `json:"migration,omitempty"`
	// MigrationDatabaseAddress is the database that migration and the backup
	// annotation belong to, as <host>:<port>/<database>, or as the reference
	// that Hub reads its datasource URL from.
	// +optional
	MigrationDatabaseAddress string `json:"migrationDatabaseAddress,omitempty"`
	// InterruptedDatabases are the databases whose migration stopped before it
	// completed, because Hub moved to another database or left the plane,
	// oldest first. Keep their backups from before the migration. Running Web
	// Modeler clears the list. Beyond 16 databases, the oldest one is dropped.
	// +listType=set
	// +kubebuilder:validation:MaxItems=16
	// +optional
	InterruptedDatabases []string `json:"interruptedDatabases,omitempty"`
	// MigratedDatabases are the databases that a migration completed on since
	// Web Modeler last ran, oldest first. Hub starts on one of them without a
	// migration. Beyond 16 databases, the oldest one is dropped, and Hub
	// migrates it again when it returns to it.
	// +listType=set
	// +kubebuilder:validation:MaxItems=16
	// +optional
	MigratedDatabases []string `json:"migratedDatabases,omitempty"`
}

// AttachedClusterStatus is one CamundaCluster that clusterSelector matched.
type AttachedClusterStatus struct {
	// Name is the name of the CamundaCluster.
	Name string `json:"name"`
	// Namespace is the namespace of the CamundaCluster.
	Namespace string `json:"namespace"`
	// Attached shows whether the management plane serves this cluster.
	// Console and Hub list the cluster, and Web Modeler and Hub deploy to it,
	// only while this is true.
	Attached bool `json:"attached"`
	// Reason names what the management plane found on this cluster. It has
	// one of six values. Five values tell why the cluster is not attached.
	// ClaimedElsewhere means that another management plane holds the
	// cluster. NotReady means that the cluster publishes no gateway endpoints,
	// or that it changed while the operator claimed it. InvalidReference
	// means that the operator cannot read the platform config of the cluster.
	// It also means that the OIDC issuer of the cluster differs from the
	// issuer of the management plane. WriteFailed means that the API server refused the
	// write of the Console ping settings. UnsupportedVersion means that the
	// cluster runs a newer Camunda minor than the Management Identity of the
	// management plane. The sixth value, BasicAuthUserFailed, is on an
	// attached row. The management plane serves the cluster, but the user
	// that Web Modeler or Hub deploys with is missing on it.
	// +optional
	Reason string `json:"reason,omitempty"`
	// Message explains the reason in one sentence.
	// +optional
	Message string `json:"message,omitempty"`
}

// AttachedOptimizeStatus is one CamundaOptimize whose login callback this
// management plane registers.
type AttachedOptimizeStatus struct {
	// Name is the name of the CamundaOptimize.
	Name string `json:"name"`
	// Namespace is the namespace of the CamundaOptimize.
	Namespace string `json:"namespace"`
	// ExternalURL is spec.externalUrl of that CamundaOptimize. The registered
	// callback is this URL with the login path of Optimize.
	ExternalURL string `json:"externalUrl"`
}

// KeycloakRealmTarget is one Keycloak realm and how the operator signs in to
// it. Two targets name the same realm when their url and their realm are
// equal. Their administrators and certificate authorities can differ.
type KeycloakRealmTarget struct {
	// URL is the URL of Keycloak that the operator uses, with the /auth path
	// when Keycloak has one.
	URL string `json:"url"`
	// Realm is the Keycloak realm.
	Realm string `json:"realm"`
	// AdminCredentialsSecretRef names the Secret with the Keycloak
	// administrator that the operator signs in with, in the namespace of this
	// resource.
	AdminCredentialsSecretRef LocalCredentialsSecretRef `json:"adminCredentialsSecretRef"`
	// CABundleSecretRef names the Secret key with the certificate authority of
	// Keycloak, in the namespace of this resource. It is absent when a public
	// authority signed the certificate of Keycloak.
	// +optional
	CABundleSecretRef *LocalSecretKeyRef `json:"caBundleSecretRef,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// CamundaManagementCluster describes one Camunda management plane: Management
// Identity, an identity provider, and, when set, Console and Web Modeler or
// Hub. The operator creates its Deployments and Services. It writes the
// ManagementAuthConfig that Optimize reads. It attaches the management plane
// to the orchestration clusters that clusterSelector matches.
//
// The creation of a CamundaManagementCluster is a task for a platform
// administrator. The selector reaches CamundaClusters in every namespace,
// and the operator adds annotations to the clusters that it matches.
type CamundaManagementCluster struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of CamundaManagementCluster
	// +required
	Spec CamundaManagementClusterSpec `json:"spec"`

	// status defines the observed state of CamundaManagementCluster
	// +optional
	Status CamundaManagementClusterStatus `json:"status,omitzero"`
}

// GetStatusConditions returns a pointer to the status conditions. The
// component framework stages conditions on the resource through it.
func (in *CamundaManagementCluster) GetStatusConditions() *[]metav1.Condition {
	return &in.Status.Conditions
}

// GetKind returns the CRD kind. The component framework uses it for event and
// metric recording.
func (in *CamundaManagementCluster) GetKind() string { return "CamundaManagementCluster" }

// SetObservedGeneration records the last reconciled generation in status.
func (in *CamundaManagementCluster) SetObservedGeneration(generation int64) {
	in.Status.ObservedGeneration = generation
}

// +kubebuilder:object:root=true

// CamundaManagementClusterList contains a list of CamundaManagementCluster
type CamundaManagementClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []CamundaManagementCluster `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CamundaManagementCluster{}, &CamundaManagementClusterList{})
}
