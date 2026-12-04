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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The operator refuses a Camunda minor that it does not support, below and
// above the supported minors.
func TestValidateSpecRefusesAnUnsupportedCamundaMinor(t *testing.T) {
	t.Parallel()

	assert.Nil(t, ValidateSpec(newCluster(nil)))
	assert.Nil(t, ValidateSpec(newCluster(func(mc *v1.CamundaManagementCluster) {
		mc.Spec.Identity.Version = "8.10.7"
	})))

	for _, version := range []string{"8.8.0", "8.11.0"} {
		refused := ValidateSpec(newCluster(func(mc *v1.CamundaManagementCluster) {
			mc.Spec.Identity.Version = version
		}))
		require.NotNil(t, refused, version)
		assert.Equal(t, v1.ReasonUnsupportedVersion, refused.Reason, version)
		assert.Contains(t, refused.Message, "spec.identity.version: Camunda "+version+" is not supported")
		assert.Contains(t, refused.Message, "the operator supports 8.9 and 8.10")
	}
}

// Camunda 8.9 supports Keycloak 26 only, so the Keycloak version has a range
// of its own: a floor and a ceiling.
func TestValidateSpecChecksTheKeycloakVersionRange(t *testing.T) {
	t.Parallel()

	below := ValidateSpec(newCluster(func(mc *v1.CamundaManagementCluster) {
		mc.Spec.IdentityProvider = v1.IdentityProviderSpec{
			Keycloak: &v1.ManagedKeycloakSpec{Version: "25.0.6"},
		}
	}))
	require.NotNil(t, below)
	assert.Contains(t, below.Message, "spec.identityProvider.keycloak.version is 25.0.6")
	assert.Contains(t, below.Message, "the operator supports 26.0.0 and later")

	above := ValidateSpec(newCluster(func(mc *v1.CamundaManagementCluster) {
		mc.Spec.IdentityProvider = v1.IdentityProviderSpec{
			Keycloak: &v1.ManagedKeycloakSpec{Version: "27.0.0"},
		}
	}))
	require.NotNil(t, above)
	assert.Contains(t, above.Message, "spec.identityProvider.keycloak.version is 27.0.0")
	assert.Contains(t, above.Message, "the operator supports versions below 27.0.0")

	assert.Nil(t, ValidateSpec(newCluster(func(mc *v1.CamundaManagementCluster) {
		mc.Spec.IdentityProvider = v1.IdentityProviderSpec{
			Keycloak: &v1.ManagedKeycloakSpec{Version: "26.1.0"},
		}
	})))

	above810 := ValidateSpec(newCluster(func(mc *v1.CamundaManagementCluster) {
		mc.Spec.Identity.Version = "8.10.7"
		mc.Spec.IdentityProvider = v1.IdentityProviderSpec{
			Keycloak: &v1.ManagedKeycloakSpec{Version: "27.0.0"},
		}
	}))
	require.NotNil(t, above810)
	assert.Equal(t, v1.ReasonUnsupportedVersion, above810.Reason)
	assert.Contains(t, above810.Message, "the operator supports versions below 27.0.0")
}

// The version of a component that the spec does not deploy is not checked, and
// every component that it does deploy is.
func TestValidateSpecChecksEveryDeployedComponent(t *testing.T) {
	t.Parallel()

	both := ValidateSpec(newCluster(func(mc *v1.CamundaManagementCluster) {
		mc.Spec.Console = &v1.ConsoleSpec{Version: "8.8.9", ExternalURL: fixtureExternal}
		mc.Spec.WebModeler = &v1.WebModelerSpec{Version: "8.7.0", ExternalURL: fixtureExternal}
	}))
	require.NotNil(t, both)
	assert.Contains(t, both.Message, "spec.console.version: Camunda 8.8.9 is not supported")
	assert.Contains(t, both.Message, "spec.webModeler.version: Camunda 8.7.0 is not supported")
}

// Camunda 8.10 replaces Console and Web Modeler with Hub, and Management
// Identity 8.10 has no client for Console. A plane runs the web applications
// of the minor of its Identity, and no other.
func TestValidateSpecRefusesWebApplicationsOfAnotherMinor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(mc *v1.CamundaManagementCluster)
		want   []string
	}{
		{
			name: "a Console of 8.10",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Console = &v1.ConsoleSpec{Version: "8.10.0", ExternalURL: fixtureConsoleURL}
			},
			want: []string{"spec.console.version is 8.10.0", "set spec.hub instead"},
		},
		{
			name: "a Web Modeler of 8.10",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.WebModeler = webModeler("web-modeler-db")
				mc.Spec.WebModeler.Version = "8.10.2"
			},
			want: []string{"spec.webModeler.version is 8.10.2", "set spec.hub instead"},
		},
		{
			name: "a Hub of 8.9",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Identity.Version = "8.10.7"
				mc.Spec.Hub = hub("hub-db")
				mc.Spec.Hub.Version = "8.9.4"
			},
			want: []string{"spec.hub.version is 8.9.4", "Hub needs Camunda 8.10 or later"},
		},
		{
			name: "a Hub on Management Identity 8.9",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Hub = hub("hub-db")
			},
			want: []string{"spec.identity.version is 8.9.4", "Hub needs Management Identity 8.10 or later"},
		},
		{
			name: "a Console on Management Identity 8.10",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Identity.Version = "8.10.7"
				mc.Spec.Console = &v1.ConsoleSpec{Version: fixtureVersion, ExternalURL: fixtureConsoleURL}
			},
			want: []string{"spec.identity.version is 8.10.7", "Management Identity 8.10 serves Hub only"},
		},
		{
			name: "a Web Modeler on Management Identity 8.10",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Identity.Version = "8.10.7"
				mc.Spec.WebModeler = webModeler("web-modeler-db")
			},
			want: []string{"spec.identity.version is 8.10.7", "Management Identity 8.10 serves Hub only"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			refused := ValidateSpec(newCluster(tt.mutate))

			require.NotNil(t, refused)
			assert.Equal(t, v1.ReasonUnsupportedVersion, refused.Reason)
			for _, want := range tt.want {
				assert.Contains(t, refused.Message, want)
			}
		})
	}
}

// Hub 8.10.9 on Management Identity 8.10.7 is the plane that Camunda 8.10
// documents.
func TestValidateSpecAcceptsHubOnIdentity810(t *testing.T) {
	t.Parallel()

	assert.Nil(t, ValidateSpec(newCluster(func(mc *v1.CamundaManagementCluster) {
		mc.Spec.Identity.Version = "8.10.7"
		mc.Spec.Hub = hub("hub-db")
	})))
}

// A plane serves clusters of its own minor and of older ones. A version that
// does not parse is not newer, so a cluster that publishes none yet is not
// refused for it.
func TestNewerThanPlane(t *testing.T) {
	t.Parallel()

	plane89 := newCluster(nil)
	plane810 := newCluster(func(mc *v1.CamundaManagementCluster) { mc.Spec.Identity.Version = fixtureIdentity810 })

	assert.True(t, NewerThanPlane(plane89, "8.10.0"))
	assert.False(t, NewerThanPlane(plane89, "8.9.30"))
	assert.False(t, NewerThanPlane(plane810, "8.9.30"))
	assert.False(t, NewerThanPlane(plane810, "8.10.13"))
	assert.True(t, NewerThanPlane(plane810, "8.11.0"))
	assert.False(t, NewerThanPlane(plane89, ""))
	assert.False(t, NewerThanPlane(plane89, "8.10"))
}

// Management Identity, Keycloak, Web Modeler, and Hub each own every table of the
// database they open, so two of them in one database overwrite each other.
func TestCheckDistinctDatabases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(mc *v1.CamundaManagementCluster)
		want   []string
	}{
		{
			name: "a database of its own for each component",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.IdentityProvider = managedKeycloak("keycloak-db")
				mc.Spec.WebModeler = webModeler("web-modeler-db")
			},
		},
		{
			name: "Management Identity and Web Modeler share one",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.WebModeler = webModeler(mc.Spec.Identity.DatabaseConfigRef)
			},
			want: []string{
				"spec.identity.databaseConfigRef",
				"spec.webModeler.databaseConfigRef",
				`DatabaseConfig "identity-db"`,
			},
		},
		{
			name: "Keycloak and Management Identity share one",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.IdentityProvider = managedKeycloak(mc.Spec.Identity.DatabaseConfigRef)
			},
			want: []string{
				"spec.identity.databaseConfigRef",
				"spec.identityProvider.keycloak.databaseConfigRef",
				`DatabaseConfig "identity-db"`,
			},
		},
		{
			name: "Management Identity and Hub share one",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Hub = hub(mc.Spec.Identity.DatabaseConfigRef)
			},
			want: []string{
				"spec.identity.databaseConfigRef",
				"spec.hub.databaseConfigRef",
				`DatabaseConfig "identity-db"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			failure := checkDistinctDatabases(newCluster(tt.mutate))

			if tt.want == nil {
				assert.Nil(t, failure)
				return
			}
			require.NotNil(t, failure)
			assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
			for _, want := range tt.want {
				assert.Contains(t, failure.Message, want)
			}
		})
	}
}

// managedKeycloak returns an operator-run Keycloak that stores its data in
// the given DatabaseConfig.
func managedKeycloak(databaseConfigRef string) v1.IdentityProviderSpec {
	return v1.IdentityProviderSpec{Keycloak: &v1.ManagedKeycloakSpec{
		Version:           "26.1.0",
		DatabaseConfigRef: databaseConfigRef,
	}}
}

// webModeler returns a Web Modeler that stores its data in the given
// DatabaseConfig.
func webModeler(databaseConfigRef string) *v1.WebModelerSpec {
	return &v1.WebModelerSpec{
		Version:           fixtureVersion,
		ExternalURL:       fixtureExternal,
		DatabaseConfigRef: databaseConfigRef,
	}
}

// hub returns a Hub of 8.10 that stores its data in the given DatabaseConfig.
func hub(databaseConfigRef string) *v1.HubSpec {
	return &v1.HubSpec{
		Version:           fixtureHubVersion,
		ExternalURL:       fixtureHubURL,
		DatabaseConfigRef: databaseConfigRef,
	}
}

// Two accounts of one management plane with one name would have two owners,
// and the component with its own account would get the access of the plane.
func TestValidateSpecRefusesTwoAccountsWithOneName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(mc *v1.CamundaManagementCluster)
		want   []string
	}{
		{
			name: "a component account with the derived name of the plane account",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Identity.ServiceAccount = &v1.ServiceAccountSpec{Name: fixtureName + "-management"}
			},
			want: []string{"spec.serviceAccount", "spec.identity.serviceAccount", fixtureName + "-management"},
		},
		{
			name: "two component accounts with one name",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Identity.ServiceAccount = &v1.ServiceAccountSpec{Name: "shared", Create: new(false)}
				mc.Spec.WebModeler = webModeler("web-modeler-db")
				mc.Spec.WebModeler.ServiceAccount = &v1.ServiceAccountSpec{Name: "shared", Create: new(false)}
			},
			want: []string{"spec.identity.serviceAccount", "spec.webModeler.serviceAccount", `"shared"`},
		},
		{
			name: "a Hub account with the name of the Identity account",
			mutate: func(mc *v1.CamundaManagementCluster) {
				mc.Spec.Identity.Version = "8.10.7"
				mc.Spec.Identity.ServiceAccount = &v1.ServiceAccountSpec{Name: "shared", Create: new(false)}
				mc.Spec.Hub = hub("hub-db")
				mc.Spec.Hub.ServiceAccount = &v1.ServiceAccountSpec{Name: "shared", Create: new(false)}
			},
			want: []string{"spec.identity.serviceAccount", "spec.hub.serviceAccount", `"shared"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			failure := ValidateSpec(newCluster(tt.mutate))

			require.NotNil(t, failure)
			assert.Equal(t, v1.ReasonInvalidReference, failure.Reason)
			for _, want := range tt.want {
				assert.Contains(t, failure.Message, want)
			}
		})
	}
}
