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

package managementdatabases

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/planedatabases"
)

func TestDatabaseNameAndLogicalName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		component     planedatabases.Component
		name, logical string
	}{
		{planedatabases.Keycloak, "ops-keycloak", "keycloak"},
		{planedatabases.Identity, "ops-identity", "identity"},
		{planedatabases.WebModeler, "ops-web-modeler", "web_modeler"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.name, DatabaseName("ops", tt.component))
		assert.Equal(t, tt.logical, LogicalName(tt.component))
	}
}

func TestServerSetsTheClassTheReleaseTheSizeTheContractAndTheStorageClass(t *testing.T) {
	t.Parallel()

	v := goldenValues(planedatabases.Identity)
	v.StorageClassName = new("encrypted")
	v.Instances = new(int32(2))
	v.Size = &v1.ServerSize{InstanceClass: "db.t4g.medium"}

	server := Server(v)

	assert.Equal(t, "ops-db", server.Name)
	assert.Equal(t, "ops-ns", server.Namespace)
	assert.Equal(t, v.Labels, server.Labels)
	assert.Equal(t, "cloudnative-pg", server.Spec.Class)
	assert.Equal(t, "plane", server.Spec.ManagementReleaseRef)
	assert.Empty(t, server.Spec.Version)
	assert.Equal(t, v.Size, server.Spec.Size)
	assert.Equal(t, new(int32(2)), server.Spec.Instances)
	assert.Equal(t, "20Gi", server.Spec.Storage.Size.String())
	assert.Equal(t, "ops-db", server.Spec.DatabaseServerConfig)
	require.NotNil(t, server.Spec.Storage.ClassName)
	assert.Equal(t, "encrypted", *server.Spec.Storage.ClassName)
}

func TestServerWithoutStorageClassKeepsTheDefault(t *testing.T) {
	t.Parallel()

	assert.Nil(t, Server(goldenValues(planedatabases.Identity)).Spec.Storage.ClassName)
}

func TestServerWithoutStorageSizeOrClassSetsNoStorage(t *testing.T) {
	t.Parallel()

	v := goldenValues(planedatabases.Identity)
	v.StorageSize = nil
	assert.Nil(t, Server(v).Spec.Storage)

	v.StorageClassName = new("encrypted")
	assert.Equal(t, &v1.ServerStorage{ClassName: new("encrypted")}, Server(v).Spec.Storage)
}

// The class cloudnative-pg refuses a server that Resolve refuses. The server
// carries the release and the contract itself, so a size is all that it
// needs from the registration.
func TestServerIsOneThatTheCloudNativePGClassServes(t *testing.T) {
	t.Parallel()

	v := goldenValues(planedatabases.Identity)
	v.Size = &v1.ServerSize{Resources: &v1.ServerResources{
		Requests: &v1.CPUAndMemory{CPU: new(resource.MustParse("1"))},
	}}

	_, err := cloudnativepg.Resolve(Server(v), nil, &v1.ReleaseDatabaseServerSpec{Version: "17"})
	assert.NoError(t, err)
}

func TestDatabasePublishesTheDatabaseConfigOfItsName(t *testing.T) {
	t.Parallel()

	db := Database(goldenValues(planedatabases.WebModeler), planedatabases.WebModeler)

	assert.Equal(t, "ops-web-modeler", db.Name)
	assert.Equal(t, "ops-ns", db.Namespace)
	assert.Equal(t, "ops-db", db.Spec.ServerRef)
	assert.Equal(t, "web_modeler", db.Spec.DatabaseName)
	assert.Equal(t, "ops-web-modeler", db.Spec.DatabaseConfig)
}

// goldenValues returns the values of the plane ops with the listed
// components.
func goldenValues(databases ...planedatabases.Component) Values {
	return Values{
		Namespace:   "ops-ns",
		Plane:       "ops",
		Server:      "ops-db",
		Class:       "cloudnative-pg",
		ReleaseRef:  "plane",
		StorageSize: new(resource.MustParse("20Gi")),
		Databases:   databases,
		Labels: map[string]string{
			"plugins.camunda.io/registration": "management-database-server",
			"plugins.camunda.io/request":      "ops-management-database",
			"app.kubernetes.io/managed-by":    "camunda-operator",
		},
	}
}
