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

package pluginstartup

// FieldManager is the server-side apply field manager of the core sections
// and the built-in registrations.
const FieldManager = "camunda-operator-builtins"

// ControllerName is the controller name of every built-in registration.
const ControllerName = "camunda-operator"

// The names of the core PluginSections.
const (
	SectionCloudIdentity         = "cloud-identity"
	SectionEncryptionKey         = "encryption-key"
	SectionVolumeEncryption      = "volume-encryption"
	SectionBackupStorage         = "backup-storage"
	SectionSecondaryStorage      = "secondary-storage"
	SectionAccess                = "access"
	SectionConnectorsPermissions = "connectors-permissions"
	SectionManagementDatabase    = "management-database"
)

// The names of the built-in PluginRegistrations.
const (
	RegistrationElasticsearch            = "elasticsearch"
	RegistrationSearchServer             = "search-server"
	RegistrationDatabaseServer           = "database-server"
	RegistrationManagementDatabaseServer = "management-database-server"
	RegistrationExistingSearch           = "existing-search"
	RegistrationExistingDatabase         = "existing-database"
	RegistrationExistingObjectStorage    = "existing-object-storage"
	RegistrationExistingDatabaseConfigs  = "existing-database-configs"
)

// The suffixes that a built-in registration adds to the claim name to name
// its backing resource (CL4).
const (
	BackingSuffixElasticsearch            = "-es"
	BackingSuffixSearchServer             = "-search"
	BackingSuffixDatabaseServer           = "-pg"
	BackingSuffixManagementDatabaseServer = "-db"
)

// SuffixDatabaseServerAccount is the suffix that the built-in database-server
// adds to the name of its DatabaseServer to name the ServiceAccount of the
// server, in spec.identity.serviceAccountName.
const SuffixDatabaseServerAccount = "-postgres"

// SuffixSearchServerAccount is the suffix that the built-in search-server adds
// to the name of its SearchServer to name the ServiceAccount of the server, in
// spec.identity.serviceAccountName.
const SuffixSearchServerAccount = "-es"

// SuffixElasticsearchAccount is the suffix of the ServiceAccount that an
// ElasticsearchCluster derives from its name.
const SuffixElasticsearchAccount = "-es"

// ManagementDatabaseServerVersion is the PostgreSQL major version of the
// server of management-database-server when its parameters set none. Management
// Identity supports PostgreSQL 14 to 17.
const ManagementDatabaseServerVersion = "17"

// The output keys of the core sections. A registration that serves a
// section writes the outputs of the section. The outputs of the section
// management-database are the outputs of planedatabases.All.
const (
	OutputPrincipal                 = "principal"
	OutputServiceAccountAnnotations = "serviceAccountAnnotations"
	OutputKeyRef                    = "keyRef"
	OutputFormat                    = "format"
	OutputStorageClassName          = "storageClassName"
	OutputObjectStorageConfig       = "objectStorageConfig"
	OutputStorage                   = "storage"
	OutputExternalURL               = "externalUrl"
	OutputGRPCHost                  = "grpcHost"
	OutputOptimizeURL               = "optimizeUrl"
	OutputManagementHost            = "managementHost"
)
