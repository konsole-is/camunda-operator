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

package camundamanagementcluster

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilrand "k8s.io/apimachinery/pkg/util/rand"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// validManagementCluster returns the minimal oidc-mode example of the CRD doc
// with a unique name. The caller chooses the namespace.
func validManagementCluster() *v1.CamundaManagementCluster {
	return &v1.CamundaManagementCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "mc-" + utilrand.String(8)},
		Spec: v1.CamundaManagementClusterSpec{
			PlatformConfigRef: "my-platform",
			IdentityProvider:  v1.IdentityProviderSpec{OIDC: &v1.ManagementOIDCSpec{}},
			Identity: v1.IdentitySpec{
				Version:           "8.9.0",
				ExternalURL:       "https://identity.example.com",
				DatabaseConfigRef: "identity-db",
				Admin: v1.IdentityAdminSpec{
					ClaimName:  "oid",
					ClaimValue: "1f8c0e2a-2b1a-4a5f-9f0d-2b0a1c3d4e5f",
				},
			},
		},
	}
}

// realisticManagementCluster returns the realistic keycloak-mode example of
// the CRD doc with a unique name. The caller chooses the namespace.
func realisticManagementCluster() *v1.CamundaManagementCluster {
	return &v1.CamundaManagementCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "mc-" + utilrand.String(8)},
		Spec: v1.CamundaManagementClusterSpec{
			PlatformConfigRef: "my-platform",
			ClusterSelector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"camunda.io/tier": "production"},
			},
			IdentityProvider: v1.IdentityProviderSpec{
				Keycloak: &v1.ManagedKeycloakSpec{
					Version:           "26.0.7",
					ExternalURL:       "https://keycloak.example.com/auth",
					DatabaseConfigRef: "keycloak-db",
				},
			},
			Identity: v1.IdentitySpec{
				Version:           "8.9.0",
				ExternalURL:       "https://identity.example.com",
				DatabaseConfigRef: "identity-db",
				Admin:             v1.IdentityAdminSpec{Username: "admin", Email: "admin@example.com"},
			},
			Console: &v1.ConsoleSpec{
				Version:     "8.9.0",
				ExternalURL: "https://console.example.com",
			},
			WebModeler: &v1.WebModelerSpec{
				Version:               "8.9.0",
				ExternalURL:           "https://modeler.example.com",
				WebsocketsExternalURL: "https://modeler-ws.example.com",
				DatabaseConfigRef:     "web-modeler-db",
				Mail: v1.WebModelerMailSpec{
					SMTPHost:    "smtp.example.com",
					FromAddress: "camunda@example.com",
				},
			},
		},
	}
}

// externalKeycloakManagementCluster returns the externalKeycloak-mode example
// of the CRD doc with a unique name. The caller chooses the namespace.
func externalKeycloakManagementCluster() *v1.CamundaManagementCluster {
	return &v1.CamundaManagementCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "mc-" + utilrand.String(8)},
		Spec: v1.CamundaManagementClusterSpec{
			PlatformConfigRef: "my-platform",
			IdentityProvider: v1.IdentityProviderSpec{
				ExternalKeycloak: &v1.ExternalKeycloakSpec{
					URL:   "https://keycloak.example.com/auth",
					Realm: "camunda-platform",
					AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
						Name:        "keycloak-admin",
						UsernameKey: "username",
						PasswordKey: "password",
					},
				},
			},
			Identity: v1.IdentitySpec{
				Version:           "8.9.0",
				ExternalURL:       "https://identity.example.com",
				DatabaseConfigRef: "identity-db",
				Admin:             v1.IdentityAdminSpec{Username: "admin"},
			},
		},
	}
}

// minimalHub returns a hub block with nothing but the required fields.
func minimalHub() *v1.HubSpec {
	return &v1.HubSpec{
		Version:               "8.10.9",
		ExternalURL:           "https://hub.example.com",
		WebsocketsExternalURL: "https://hub-ws.example.com",
		DatabaseConfigRef:     "hub-db",
		Mail: v1.WebModelerMailSpec{
			SMTPHost:    "smtp.example.com",
			FromAddress: "camunda@example.com",
		},
	}
}

var _ = Describe("CamundaManagementRelease schema", func() {
	DescribeTable(
		"admission", func(change func(*v1.CamundaManagementReleaseSpec), problem string) {
			obj := &v1.CamundaManagementRelease{ObjectMeta: metav1.ObjectMeta{GenerateName: "management-"}}
			obj.Spec.Identity.Version = "8.10.7"
			change(&obj.Spec)
			err := k8sClient.Create(ctx, obj)
			if problem != "" {
				Expect(err).To(MatchError(ContainSubstring(problem)))
				return
			}
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
		},
		Entry(
			"rejects a repository without a tag or digest", func(s *v1.CamundaManagementReleaseSpec) {
				s.Images = &v1.ManagementReleaseImages{Identity: "registry.example:5000/camunda/identity"}
			}, "spec.images.identity",
		),
		Entry(
			"rejects a URL as a repository", func(s *v1.CamundaManagementReleaseSpec) {
				s.Images = &v1.ManagementReleaseImages{Identity: "https://mirror.example.com/camunda/identity:8.10.7"}
			}, "spec.images.identity",
		),
		Entry(
			"rejects an empty path segment", func(s *v1.CamundaManagementReleaseSpec) {
				s.Images = &v1.ManagementReleaseImages{Identity: "mirror.example.com//identity:8.10.7"}
			}, "spec.images.identity",
		),
		Entry(
			"accepts a registry port and a tag", func(s *v1.CamundaManagementReleaseSpec) {
				s.Images = &v1.ManagementReleaseImages{Identity: "registry.example:5000/camunda/identity:8.10.7"}
			}, "",
		),
		Entry(
			"rejects a truncated SHA256 digest", func(s *v1.CamundaManagementReleaseSpec) {
				s.Images = &v1.ManagementReleaseImages{
					Identity: "mirror/identity@sha256:0123456789abcdef0123456789abcdef",
				}
			}, "spec.images.identity",
		),
		Entry(
			"accepts a pinned image digest", func(s *v1.CamundaManagementReleaseSpec) {
				s.Images = &v1.ManagementReleaseImages{
					Identity: "registry.example:5000/identity@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				}
			}, "",
		),
		Entry("accepts Identity alone", func(*v1.CamundaManagementReleaseSpec) {}, ""),
		Entry(
			"refuses a pin without a matching app", func(s *v1.CamundaManagementReleaseSpec) {
				s.Images = &v1.ManagementReleaseImages{HubRestapi: "mirror/hub:current"}
			}, "Hub images need hub.version",
		),
		Entry(
			"reserves Identity realm settings", func(s *v1.CamundaManagementReleaseSpec) {
				s.Identity.ExtraEnv = []corev1.EnvVar{{Name: "KEYCLOAK_REALM", Value: "other"}}
			}, "KEYCLOAK_REALM",
		),
		Entry(
			"rejects a Keycloak ConfigMap", func(s *v1.CamundaManagementReleaseSpec) {
				s.Keycloak = &v1.ManagementKeycloakRelease{
					Version: "26.6.4",
					ExtraEnv: []corev1.EnvVar{
						{
							Name: "KC_LOG_LEVEL",
							ValueFrom: &corev1.EnvVarSource{
								ConfigMapKeyRef: &corev1.ConfigMapKeySelector{Key: "level"},
							},
						},
					},
				}
			}, "Keycloak extraEnv",
		),
		Entry(
			"rejects conflicting Keycloak values", func(s *v1.CamundaManagementReleaseSpec) {
				s.Keycloak = &v1.ManagementKeycloakRelease{
					Version: "26.6.4",
					ExtraEnv: []corev1.EnvVar{
						{
							Name:      "KC_LOG_LEVEL",
							Value:     "info",
							ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{Key: "level"}},
						},
					},
				}
			}, "Keycloak extraEnv",
		),
		Entry(
			"refuses a PostgreSQL patch", func(s *v1.CamundaManagementReleaseSpec) {
				s.DatabaseServer = &v1.ManagementDatabaseRelease{Version: "17.2"}
			}, "spec.databaseServer.version",
		),
	)
})

var _ = Describe("CamundaManagementCluster schema", func() {
	DescribeTable(
		"admission",
		func(
			build func() *v1.CamundaManagementCluster,
			mutate func(*v1.CamundaManagementCluster),
			wantErr string,
		) {
			obj := build()
			obj.Namespace = schemaTestNamespace
			mutate(obj)
			err := k8sClient.Create(ctx, obj)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry(
			"accepts the minimal doc example",
			validManagementCluster, func(*v1.CamundaManagementCluster) {}, "",
		),
		Entry(
			"accepts the realistic doc example",
			realisticManagementCluster, func(*v1.CamundaManagementCluster) {}, "",
		),
		Entry(
			"rejects two identity providers",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.Keycloak = &v1.ManagedKeycloakSpec{
					Version:           "26.0.7",
					ExternalURL:       "https://keycloak.example.com/auth",
					DatabaseConfigRef: "keycloak-db",
				}
			}, "exactly one identity provider",
		),
		Entry(
			"rejects no identity provider",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.OIDC = nil
			}, "exactly one identity provider",
		),
		Entry(
			"rejects an identity externalUrl without a scheme",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "identity.example.com"
			}, "externalUrl must be a valid http or https URL",
		),
		Entry(
			"rejects an identity externalUrl without a host",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "https://"
			}, "externalUrl must be a valid http or https URL",
		),
		Entry(
			"rejects an http identity externalUrl with a path",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "http://camunda.example.com/identity"
			}, "externalUrl with a path needs https",
		),
		Entry(
			"rejects an http identity externalUrl with a path and a scheme in capitals",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "HTTP://camunda.example.com/identity"
			}, "externalUrl with a path needs https",
		),
		Entry(
			"accepts an https identity externalUrl with a path",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "https://camunda.example.com/identity"
			}, "",
		),
		Entry(
			"accepts an http identity externalUrl without a path",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "http://identity.example.com"
			}, "",
		),
		Entry(
			"accepts an http identity externalUrl with a bare slash",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "http://identity.example.com/"
			}, "",
		),
		Entry(
			"accepts an http Console externalUrl with a path",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Console = &v1.ConsoleSpec{
					Version:     "8.9.0",
					ExternalURL: "http://camunda.example.com/console",
				}
			}, "",
		),
		Entry(
			"rejects an identity externalUrl with a percent-encoded character",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "https://camunda.example.com/identity%2F"
			}, "externalUrl must carry no percent-encoded character",
		),
		Entry(
			"rejects an identity externalUrl with a backslash",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = `https://camunda.example.com/..\identity`
			}, "externalUrl must carry no backslash",
		),
		Entry(
			"rejects an identity externalUrl with a dot segment",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "https://camunda.example.com/a/../identity"
			}, "externalUrl must carry no . or .. path segment",
		),
		Entry(
			"accepts an identity externalUrl with dots inside a segment",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExternalURL = "https://camunda.example.com/v1.2/.identity"
			}, "",
		),
		Entry(
			"rejects a Console externalUrl with a percent-encoded character",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Console.ExternalURL = "https://camunda.example.com/console%2F"
			}, "externalUrl must carry no percent-encoded character",
		),
		Entry(
			"rejects a Console externalUrl with a backslash",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Console.ExternalURL = `https://camunda.example.com/..\console`
			}, "externalUrl must carry no backslash",
		),
		Entry(
			"rejects a Console externalUrl with a dot segment",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Console.ExternalURL = "https://camunda.example.com/console/.?tab=1"
			}, "externalUrl must carry no . or .. path segment",
		),
		Entry(
			"accepts a Console externalUrl with dots inside a segment",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Console.ExternalURL = "https://camunda.example.com/v1.2/.console"
			}, "",
		),
		Entry(
			"rejects a Web Modeler externalUrl with a percent-encoded character",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.ExternalURL = "https://camunda.example.com/modeler%2F"
			}, "externalUrl must carry no percent-encoded character",
		),
		Entry(
			"rejects a Web Modeler externalUrl with a backslash",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.ExternalURL = `https://camunda.example.com/..\modeler`
			}, "externalUrl must carry no backslash",
		),
		Entry(
			"rejects a Web Modeler externalUrl with a dot segment",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.ExternalURL = "https://camunda.example.com/a/../modeler"
			}, "externalUrl must carry no . or .. path segment",
		),
		Entry(
			"accepts a Web Modeler externalUrl with dots inside a segment",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.ExternalURL = "https://camunda.example.com/v1.2/.modeler"
			}, "",
		),
		Entry(
			"rejects a websocketsExternalUrl with a percent-encoded character",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.WebsocketsExternalURL = "https://camunda.example.com/modeler-ws%2F"
			}, "websocketsExternalUrl must carry no percent-encoded character",
		),
		Entry(
			"rejects a websocketsExternalUrl with a backslash",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.WebsocketsExternalURL = `https://camunda.example.com/..\modeler-ws`
			}, "websocketsExternalUrl must carry no backslash",
		),
		Entry(
			"rejects a websocketsExternalUrl with a dot segment",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.WebsocketsExternalURL = "https://camunda.example.com/a/../modeler-ws"
			}, "websocketsExternalUrl must carry no . or .. path segment",
		),
		Entry(
			"accepts a websocketsExternalUrl with dots inside a segment",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.WebsocketsExternalURL = "https://camunda.example.com/v1.2/.modeler-ws"
			}, "",
		),
		Entry(
			"accepts a Console externalUrl with a dot segment in its query",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Console.ExternalURL = "https://camunda.example.com/console?next=/../home"
			}, "",
		),
		Entry(
			"rejects an identity extraEnv that sets the Keycloak URL",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExtraEnv = []corev1.EnvVar{
					{Name: "KEYCLOAK_URL", Value: "https://elsewhere.example.com/auth"},
				}
			}, "must not set KEYCLOAK_URL or KEYCLOAK_REALM",
		),
		Entry(
			"rejects an identity extraEnv that sets the Keycloak realm",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExtraEnv = []corev1.EnvVar{
					{Name: "KEYCLOAK_REALM", Value: "other"},
				}
			}, "must not set KEYCLOAK_URL or KEYCLOAK_REALM",
		),
		Entry(
			"accepts an identity extraEnv of another variable",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.ExtraEnv = []corev1.EnvVar{
					{Name: "IDENTITY_LOG_LEVEL", Value: "DEBUG"},
				}
			}, "",
		),
		Entry(
			"rejects a Web Modeler without a mail fromAddress",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.Mail.FromAddress = ""
			}, "fromAddress",
		),
		Entry(
			"rejects a websocketsExternalUrl without a scheme",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.WebsocketsExternalURL = "modeler-ws.example.com"
			}, "websocketsExternalUrl must be a valid http or https URL",
		),
		Entry(
			"rejects a websocketsExternalUrl without a host",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler.WebsocketsExternalURL = "https://"
			}, "websocketsExternalUrl must be a valid http or https URL",
		),
		Entry(
			"rejects an admin with both a claim and a username",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin.Username = "admin"
			}, "set claimName and claimValue",
		),
		Entry(
			"rejects an admin with neither a claim nor a username",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin = v1.IdentityAdminSpec{}
			}, "set claimName and claimValue",
		),
		Entry(
			"rejects a username admin in the oidc mode",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin = v1.IdentityAdminSpec{Username: "admin"}
			}, "identity.admin: set claimName and claimValue in oidc mode",
		),
		Entry(
			"rejects a claim admin in the keycloak mode",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin = v1.IdentityAdminSpec{
					ClaimName:  "oid",
					ClaimValue: "1f8c0e2a-2b1a-4a5f-9f0d-2b0a1c3d4e5f",
				}
			}, "identity.admin: set claimName and claimValue in oidc mode",
		),
		Entry(
			"rejects an admin with a claimName and no claimValue",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin = v1.IdentityAdminSpec{ClaimName: "oid", Username: "admin"}
			}, "set claimName and claimValue together",
		),
		Entry(
			"accepts an admin passwordSecretRef in the keycloak mode",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin.PasswordSecretRef = &v1.LocalSecretKeyRef{
					Name: "admin-credentials", Key: "password",
				}
			}, "",
		),
		Entry(
			"rejects an admin passwordSecretRef in the oidc mode",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin.PasswordSecretRef = &v1.LocalSecretKeyRef{
					Name: "admin-credentials", Key: "password",
				}
			}, "identity.admin.passwordSecretRef applies to the keycloak modes only",
		),
		Entry(
			"rejects a two-segment Keycloak version",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.Keycloak.Version = "26.0"
			}, "version",
		),
		Entry(
			"rejects a Keycloak externalUrl without the /auth path",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.Keycloak.ExternalURL = "https://kc.example.com"
			}, "externalUrl must carry the /auth path",
		),
		Entry(
			"rejects a Keycloak externalUrl with a path in front of /auth",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.Keycloak.ExternalURL = "https://kc.example.com/sso/auth"
			}, "externalUrl must carry the /auth path",
		),
		Entry(
			"rejects a Keycloak externalUrl with a query",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.Keycloak.ExternalURL = "https://kc.example.com/auth?tenant=a"
			}, "externalUrl must carry no query and no fragment",
		),
		Entry(
			"rejects a Keycloak externalUrl with a fragment",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.Keycloak.ExternalURL = "https://kc.example.com/auth#top"
			}, "externalUrl must carry no query and no fragment",
		),
		Entry(
			"accepts the externalKeycloak doc example",
			externalKeycloakManagementCluster, func(*v1.CamundaManagementCluster) {}, "",
		),
		Entry(
			"rejects an external Keycloak url with a query",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.URL = "https://kc.example.com/auth?tenant=a"
			}, "url must carry no query and no fragment",
		),
		Entry(
			"rejects an external Keycloak url with a fragment",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.URL = "https://kc.example.com/auth#top"
			}, "url must carry no query and no fragment",
		),
		Entry(
			"rejects an external Keycloak url with a user and a password",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.URL =
					"https://admin:secret@kc.example.com/auth"
			}, "url must carry no user and no password",
		),
		Entry(
			"rejects an external Keycloak url with a user and no password",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.URL = "https://admin@kc.example.com/auth"
			}, "url must carry no user and no password",
		),
		Entry(
			"accepts an external Keycloak url with an at sign in the path",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.URL = "https://kc.example.com/auth@v2"
			}, "",
		),
		Entry(
			"accepts an external Keycloak url with a port",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.URL = "https://kc.example.com:8443/auth"
			}, "",
		),
		Entry(
			// The url lands in the annotations of the Lease that claims the
			// realm, and the annotations of an object are bounded, so an
			// unbounded url would make every create of the claim fail.
			"rejects an external Keycloak url longer than 2048 characters",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.URL =
					"https://kc.example.com/" + strings.Repeat("a", 2048) + "/auth"
			}, "Too long",
		),
		Entry(
			"accepts a realm of letters, digits, dots, hyphens, and underscores",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.Realm = "Team_blue.eu-1"
			}, "",
		),
		Entry(
			"rejects a realm longer than 255 characters",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.Realm = strings.Repeat("a", 256)
			}, "Too long",
		),
		Entry(
			"rejects a realm with a path separator",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.Realm = "team/blue"
			}, "realm must hold letters",
		),
		Entry(
			"rejects a realm with a query",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.Realm = "team?debug=true"
			}, "realm must hold letters",
		),
		Entry(
			"rejects a realm with a fragment",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.Realm = "team#blue"
			}, "realm must hold letters",
		),
		Entry(
			"rejects a realm with a space",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.Realm = "team blue"
			}, "realm must hold letters",
		),
		Entry(
			"rejects a realm that ends in a hyphen",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.IdentityProvider.ExternalKeycloak.Realm = "team-"
			}, "realm must hold letters",
		),
		Entry(
			"rejects a web modeler without an admin email in the keycloak mode",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin.Email = ""
			}, "identity.admin.email is required when webModeler is set in a keycloak mode",
		),
		Entry(
			"rejects a web modeler without an admin email in the externalKeycloak mode",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler = &v1.WebModelerSpec{
					Version:               "8.9.0",
					ExternalURL:           "https://modeler.example.com",
					WebsocketsExternalURL: "https://modeler-ws.example.com",
					DatabaseConfigRef:     "web-modeler-db",
					Mail: v1.WebModelerMailSpec{
						SMTPHost:    "smtp.example.com",
						FromAddress: "camunda@example.com",
					},
				}
			}, "identity.admin.email is required when webModeler is set in a keycloak mode",
		),
		Entry(
			"accepts a keycloak mode without a web modeler and without an admin email",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin.Email = ""
				o.Spec.WebModeler = nil
			}, "",
		),
		Entry(
			"accepts a web modeler without an admin email in the oidc mode",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.WebModeler = &v1.WebModelerSpec{
					Version:               "8.9.0",
					ExternalURL:           "https://modeler.example.com",
					WebsocketsExternalURL: "https://modeler-ws.example.com",
					DatabaseConfigRef:     "web-modeler-db",
					Mail: v1.WebModelerMailSpec{
						SMTPHost:    "smtp.example.com",
						FromAddress: "camunda@example.com",
					},
				}
			}, "",
		),
		Entry(
			"accepts a minimal hub",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Version = "8.10.7"
				o.Spec.Hub = minimalHub()
			}, "",
		),
		Entry(
			"rejects a hub next to a console",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Hub = minimalHub()
				o.Spec.Console = &v1.ConsoleSpec{Version: "8.9.0", ExternalURL: "https://console.example.com"}
			}, "hub replaces console and webModeler; remove them",
		),
		Entry(
			"rejects a hub next to a web modeler",
			realisticManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Console = nil
				o.Spec.Hub = minimalHub()
			}, "hub replaces console and webModeler; remove them",
		),
		Entry(
			"rejects a hub without a sender address",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Hub = minimalHub()
				o.Spec.Hub.Mail.FromAddress = ""
			}, "spec.hub.mail.fromAddress",
		),
		Entry(
			"rejects a hub without an admin email in the externalKeycloak mode",
			externalKeycloakManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Hub = minimalHub()
			}, "identity.admin.email is required when hub is set in a keycloak mode",
		),
		Entry(
			"rejects a hub externalUrl without a scheme",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Hub = minimalHub()
				o.Spec.Hub.ExternalURL = "hub.example.com"
			}, "externalUrl must be a valid http or https URL",
		),
		Entry(
			"rejects a hub account named default that the operator would create",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Hub = minimalHub()
				o.Spec.Hub.ServiceAccount = &v1.ServiceAccountSpec{Name: "default"}
			}, "hub.serviceAccount.name default requires create: false",
		),
		Entry(
			"rejects a claimName that holds an equals sign",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.Identity.Admin.ClaimName = "group=admin"
			}, "claimName must not hold an equals sign",
		),
		Entry(
			"rejects an empty platformConfigRef",
			validManagementCluster, func(o *v1.CamundaManagementCluster) {
				o.Spec.PlatformConfigRef = ""
			}, "platformConfigRef",
		),
	)

	// The typed client drops an empty string under omitempty, so only an
	// unstructured object carries one to the API server.
	DescribeTable(
		"an explicitly empty admin field",
		func(build func() *v1.CamundaManagementCluster, field string) {
			obj := build()
			obj.Namespace = schemaTestNamespace
			raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
			Expect(err).NotTo(HaveOccurred())

			u := &unstructured.Unstructured{Object: raw}
			u.SetAPIVersion(v1.GroupVersion.String())
			u.SetKind("CamundaManagementCluster")
			Expect(
				unstructured.SetNestedField(u.Object, "", "spec", "identity", "admin", field),
			).To(Succeed())

			Expect(k8sClient.Create(ctx, u)).To(MatchError(And(
				ContainSubstring("spec.identity.admin."+field),
				ContainSubstring("should be at least 1 chars long"),
			)))
		},
		Entry("rejects an empty claimName", validManagementCluster, "claimName"),
		Entry("rejects an empty claimValue", validManagementCluster, "claimValue"),
		Entry("rejects an empty username", realisticManagementCluster, "username"),
	)

	// The realm rule is a CEL expression, not a pattern, so that an explicit
	// empty string keeps the default realm. Only an unstructured object
	// carries the empty string to the API server.
	It("accepts an explicitly empty realm", func() {
		obj := externalKeycloakManagementCluster()
		obj.Namespace = schemaTestNamespace
		raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
		Expect(err).NotTo(HaveOccurred())

		u := &unstructured.Unstructured{Object: raw}
		u.SetAPIVersion(v1.GroupVersion.String())
		u.SetKind("CamundaManagementCluster")
		Expect(unstructured.SetNestedField(
			u.Object, "", "spec", "identityProvider", "externalKeycloak", "realm",
		)).To(Succeed())

		Expect(k8sClient.Create(ctx, u)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, u) })
	})
})
