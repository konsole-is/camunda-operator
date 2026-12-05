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

package camundaconfig

import (
	"regexp"
	"slices"

	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
)

// Key is a unified-configuration property in dotted form, for example
// "camunda.data.secondary-storage.type". A list element key carries the
// placeholder "[N]" where Index puts the element number.
type Key string

// Every key names the configuration class or file of the camunda/camunda
// repository that declares it. keys_source_test.go proves the keys of each
// minor against a local clone when CAMUNDA_SOURCE_DIR is set. The connectors runtime keys
// are the Camunda Spring Boot starter properties (clients/camunda-spring-boot-starter
// in the same repository); their environment variable names are documented
// on the page "Connectors > Configuration", section "Configure the
// Orchestration Cluster connection for Self-Managed":
// https://docs.camunda.io/docs/self-managed/components/connectors/connectors-configuration/
const (
	// KeyClusterName is camunda.cluster.name (Cluster.java).
	KeyClusterName Key = "camunda.cluster.name"
	// KeyClusterSize is camunda.cluster.size (Cluster.java).
	KeyClusterSize Key = "camunda.cluster.size"
	// KeyClusterPartitionCount is camunda.cluster.partition-count (Cluster.java).
	KeyClusterPartitionCount Key = "camunda.cluster.partition-count"
	// KeyClusterReplicationFactor is camunda.cluster.replication-factor (Cluster.java).
	KeyClusterReplicationFactor Key = "camunda.cluster.replication-factor"
	// KeyClusterNodeID is camunda.cluster.node-id (Cluster.java).
	KeyClusterNodeID Key = "camunda.cluster.node-id"
	// KeyClusterInitialContacts is camunda.cluster.initial-contact-points (Cluster.java).
	KeyClusterInitialContacts Key = "camunda.cluster.initial-contact-points"
	// KeyClusterGatewayID is camunda.cluster.gateway-id (Cluster.java).
	KeyClusterGatewayID Key = "camunda.cluster.gateway-id"

	// KeyGRPCAddress is camunda.api.grpc.address (Grpc.java).
	KeyGRPCAddress Key = "camunda.api.grpc.address"
	// KeyGRPCPort is camunda.api.grpc.port (Grpc.java).
	KeyGRPCPort Key = "camunda.api.grpc.port"
	// KeyServerPort is server.port (dist application.properties).
	KeyServerPort Key = "server.port"
	// KeyManagementServerPort is management.server.port (dist application.properties).
	KeyManagementServerPort Key = "management.server.port"

	// KeyBrokerGatewayEnable is zeebe.broker.gateway.enable (EmbeddedGatewayCfg.java,
	// ModesAndProfilesProcessor.java).
	KeyBrokerGatewayEnable Key = "zeebe.broker.gateway.enable"

	// KeySecondaryStorageType is camunda.data.secondary-storage.type (SecondaryStorage.java).
	KeySecondaryStorageType Key = "camunda.data.secondary-storage.type"

	// The legacy Zeebe Elasticsearch exporter. It is the only writer of the
	// zeebe-record indices that Optimize imports; the Camunda Exporter of the
	// secondary storage writes different indices. camunda.data.exporters is a
	// map of exporter id to Exporter (Exporter.java), and "elasticsearch" is
	// the id that the Camunda documentation and the Helm chart use.

	// KeyExporterElasticsearchClassName is
	// camunda.data.exporters.elasticsearch.class-name (Exporter.java).
	KeyExporterElasticsearchClassName Key = "camunda.data.exporters.elasticsearch.class-name"
	// KeyExporterElasticsearchURL is
	// camunda.data.exporters.elasticsearch.args.url, a comma-separated list of
	// Elasticsearch URLs (ElasticsearchExporterConfiguration.java).
	KeyExporterElasticsearchURL Key = "camunda.data.exporters.elasticsearch.args.url"
	// KeyExporterElasticsearchIndexPrefix is
	// camunda.data.exporters.elasticsearch.args.index.prefix, the prefix of
	// every exported index
	// (ElasticsearchExporterConfiguration.IndexConfiguration).
	KeyExporterElasticsearchIndexPrefix Key = "camunda.data.exporters.elasticsearch.args.index.prefix"
	// KeyExporterElasticsearchUsername is
	// camunda.data.exporters.elasticsearch.args.authentication.username
	// (ElasticsearchExporterConfiguration.AuthenticationConfiguration).
	KeyExporterElasticsearchUsername Key = "camunda.data.exporters.elasticsearch.args.authentication.username"
	// KeyExporterElasticsearchPassword is
	// camunda.data.exporters.elasticsearch.args.authentication.password
	// (ElasticsearchExporterConfiguration.AuthenticationConfiguration).
	KeyExporterElasticsearchPassword Key = "camunda.data.exporters.elasticsearch.args.authentication.password"
	// KeyExporterElasticsearchIndexReplicas is
	// camunda.data.exporters.elasticsearch.args.index.numberOfReplicas, the
	// replica count in the index template of the exported indices
	// (ElasticsearchExporterConfiguration.IndexConfiguration).
	KeyExporterElasticsearchIndexReplicas Key = "camunda.data.exporters.elasticsearch.args.index.numberOfReplicas"

	// KeyElasticsearchURL is camunda.data.secondary-storage.elasticsearch.url (Elasticsearch.java).
	KeyElasticsearchURL Key = "camunda.data.secondary-storage.elasticsearch.url"
	// KeyElasticsearchUsername is camunda.data.secondary-storage.elasticsearch.username (Elasticsearch.java).
	KeyElasticsearchUsername Key = "camunda.data.secondary-storage.elasticsearch.username"
	// KeyElasticsearchPassword is camunda.data.secondary-storage.elasticsearch.password (Elasticsearch.java).
	KeyElasticsearchPassword Key = "camunda.data.secondary-storage.elasticsearch.password"
	// KeyElasticsearchIndexReplicas is
	// camunda.data.secondary-storage.elasticsearch.number-of-replicas
	// (DocumentBasedSecondaryStorageDatabase.java).
	KeyElasticsearchIndexReplicas Key = "camunda.data.secondary-storage.elasticsearch.number-of-replicas"
	// KeyElasticsearchSecurityEnabled is camunda.data.secondary-storage.elasticsearch.security.enabled
	// (SecondaryStorageSecurity.java).
	KeyElasticsearchSecurityEnabled Key = "camunda.data.secondary-storage.elasticsearch.security.enabled"
	// KeyElasticsearchSecurityCertificatePath is
	// camunda.data.secondary-storage.elasticsearch.security.certificate-path
	// (SecondaryStorageSecurity.java).
	KeyElasticsearchSecurityCertificatePath Key = "camunda.data.secondary-storage.elasticsearch.security.certificate-path"
	// KeyElasticsearchSecurityVerifyHostname is
	// camunda.data.secondary-storage.elasticsearch.security.verify-hostname
	// (SecondaryStorageSecurity.java).
	KeyElasticsearchSecurityVerifyHostname Key = "camunda.data.secondary-storage.elasticsearch.security.verify-hostname"
	// KeyElasticsearchSecuritySelfSigned is camunda.data.secondary-storage.elasticsearch.security.self-signed
	// (SecondaryStorageSecurity.java).
	KeyElasticsearchSecuritySelfSigned Key = "camunda.data.secondary-storage.elasticsearch.security.self-signed"

	// KeyRDBMSURL is camunda.data.secondary-storage.rdbms.url (Rdbms.java).
	KeyRDBMSURL Key = "camunda.data.secondary-storage.rdbms.url"
	// KeyRDBMSUsername is camunda.data.secondary-storage.rdbms.username (Rdbms.java).
	KeyRDBMSUsername Key = "camunda.data.secondary-storage.rdbms.username"
	// KeyRDBMSPassword is camunda.data.secondary-storage.rdbms.password (Rdbms.java).
	KeyRDBMSPassword Key = "camunda.data.secondary-storage.rdbms.password"
	// KeyRDBMSDatabaseVendorID is camunda.data.secondary-storage.rdbms.database-vendor-id
	// (MyBatisConfiguration.java).
	KeyRDBMSDatabaseVendorID Key = "camunda.data.secondary-storage.rdbms.database-vendor-id"

	// KeyBackupRepositoryName is
	// camunda.data.secondary-storage.elasticsearch.backup.repository-name,
	// the snapshot repository that the web applications write their history
	// backups to. The 8.9 property-changes table lists it as the unified
	// property and camunda.data.backup.repository-name as one of its legacy
	// aliases, a breaking change (docs "Core settings > Configuration >
	// Property changes in Camunda 8.9").
	KeyBackupRepositoryName Key = "camunda.data.secondary-storage.elasticsearch.backup.repository-name"

	// KeyPrimaryBackupStore is camunda.data.primary-storage.backup.store, one
	// of NONE, S3, GCS, AZURE, FILESYSTEM (BackupStoreCfg.java).
	KeyPrimaryBackupStore Key = "camunda.data.primary-storage.backup.store"
	// KeyPrimaryBackupContinuous is camunda.data.primary-storage.backup.continuous.
	// It holds every log segment until it is backed up, so a restore finds an
	// unbroken range (BackupCfg.java).
	KeyPrimaryBackupContinuous Key = "camunda.data.primary-storage.backup.continuous"
	// KeyPrimaryBackupSchedule is camunda.data.primary-storage.backup.schedule:
	// an ISO 8601 duration, a CRON expression, or none (BackupCfg.java).
	KeyPrimaryBackupSchedule Key = "camunda.data.primary-storage.backup.schedule"
	// KeyPrimaryBackupCheckpointInterval is
	// camunda.data.primary-storage.backup.checkpoint-interval, an ISO 8601
	// duration (BackupCfg.java).
	KeyPrimaryBackupCheckpointInterval Key = "camunda.data.primary-storage.backup.checkpoint-interval"
	// KeyPrimaryBackupRetentionWindow is
	// camunda.data.primary-storage.backup.retention.window, an ISO 8601
	// duration (BackupSchedulerRetentionCfg.java).
	KeyPrimaryBackupRetentionWindow Key = "camunda.data.primary-storage.backup.retention.window"
	// KeyPrimaryBackupRetentionCleanupSchedule is
	// camunda.data.primary-storage.backup.retention.cleanup-schedule: an ISO
	// 8601 duration, a CRON expression, or none (BackupSchedulerRetentionCfg.java).
	KeyPrimaryBackupRetentionCleanupSchedule Key = "camunda.data.primary-storage.backup.retention.cleanup-schedule"

	// KeyPrimaryBackupS3BucketName is camunda.data.primary-storage.backup.s3.bucket-name
	// (S3BackupStoreConfig.java).
	KeyPrimaryBackupS3BucketName Key = "camunda.data.primary-storage.backup.s3.bucket-name"
	// KeyPrimaryBackupS3BasePath is camunda.data.primary-storage.backup.s3.base-path,
	// the key prefix of every object (S3BackupStoreConfig.java).
	KeyPrimaryBackupS3BasePath Key = "camunda.data.primary-storage.backup.s3.base-path"
	// KeyPrimaryBackupS3Region is camunda.data.primary-storage.backup.s3.region
	// (S3BackupStoreConfig.java).
	KeyPrimaryBackupS3Region Key = "camunda.data.primary-storage.backup.s3.region"
	// KeyPrimaryBackupS3Endpoint is camunda.data.primary-storage.backup.s3.endpoint.
	// Without it the client derives the endpoint from the region
	// (S3BackupStoreConfig.java).
	KeyPrimaryBackupS3Endpoint Key = "camunda.data.primary-storage.backup.s3.endpoint"
	// KeyPrimaryBackupS3ForcePathStyleAccess is
	// camunda.data.primary-storage.backup.s3.force-path-style-access, for a
	// store that serves no virtual-hosted-style requests (S3BackupStoreConfig.java).
	KeyPrimaryBackupS3ForcePathStyleAccess Key = "camunda.data.primary-storage.backup.s3.force-path-style-access"
	// KeyPrimaryBackupS3AccessKey is camunda.data.primary-storage.backup.s3.access-key.
	// Without both keys the AWS credential chain resolves the identity
	// (S3BackupStoreConfig.java).
	KeyPrimaryBackupS3AccessKey Key = "camunda.data.primary-storage.backup.s3.access-key"
	// KeyPrimaryBackupS3SecretKey is camunda.data.primary-storage.backup.s3.secret-key
	// (S3BackupStoreConfig.java).
	KeyPrimaryBackupS3SecretKey Key = "camunda.data.primary-storage.backup.s3.secret-key"

	// KeyPrimaryBackupGCSBucketName is camunda.data.primary-storage.backup.gcs.bucket-name
	// (GcsBackupStoreConfig.java).
	KeyPrimaryBackupGCSBucketName Key = "camunda.data.primary-storage.backup.gcs.bucket-name"
	// KeyPrimaryBackupGCSBasePath is camunda.data.primary-storage.backup.gcs.base-path,
	// the blob prefix of every object (GcsBackupStoreConfig.java).
	KeyPrimaryBackupGCSBasePath Key = "camunda.data.primary-storage.backup.gcs.base-path"
	// KeyPrimaryBackupGCSAuth is camunda.data.primary-storage.backup.gcs.auth,
	// either auto or none. It takes no key: auto resolves the application
	// default credentials of the runtime, so a static key is mounted as a
	// file that GOOGLE_APPLICATION_CREDENTIALS names (GcsConnectionConfig.java).
	KeyPrimaryBackupGCSAuth Key = "camunda.data.primary-storage.backup.gcs.auth"

	// KeyPrimaryBackupAzureEndpoint is camunda.data.primary-storage.backup.azure.endpoint,
	// the blob service endpoint. It is required without a connection string
	// (AzureBackupStoreConfig.java).
	KeyPrimaryBackupAzureEndpoint Key = "camunda.data.primary-storage.backup.azure.endpoint"
	// KeyPrimaryBackupAzureAccountName is
	// camunda.data.primary-storage.backup.azure.account-name (AzureBackupStoreConfig.java).
	KeyPrimaryBackupAzureAccountName Key = "camunda.data.primary-storage.backup.azure.account-name"
	// KeyPrimaryBackupAzureAccountKey is
	// camunda.data.primary-storage.backup.azure.account-key. Without it and
	// the account name, the Azure credential chain of the runtime resolves
	// the identity (AzureBackupStoreConfig.java).
	KeyPrimaryBackupAzureAccountKey Key = "camunda.data.primary-storage.backup.azure.account-key"
	// KeyPrimaryBackupAzureBasePath is camunda.data.primary-storage.backup.azure.base-path.
	// The azure block carries no container field: this key IS the container
	// name, so the key prefix of the contract never goes here
	// (AzureBackupConfig.containerName maps to basePath).
	KeyPrimaryBackupAzureBasePath Key = "camunda.data.primary-storage.backup.azure.base-path"

	// KeyAuthenticationMethod is camunda.security.authentication.method
	// (AuthenticationConfiguration.java).
	KeyAuthenticationMethod Key = "camunda.security.authentication.method"
	// KeyOIDCIssuerURI is camunda.security.authentication.oidc.issuer-uri
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCIssuerURI Key = "camunda.security.authentication.oidc.issuer-uri"
	// KeyOIDCClientID is camunda.security.authentication.oidc.client-id
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCClientID Key = "camunda.security.authentication.oidc.client-id"
	// KeyOIDCClientSecret is camunda.security.authentication.oidc.client-secret
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCClientSecret Key = "camunda.security.authentication.oidc.client-secret"
	// KeyOIDCRedirectURI is camunda.security.authentication.oidc.redirect-uri
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCRedirectURI Key = "camunda.security.authentication.oidc.redirect-uri"
	// KeyOIDCJWKSetURI is camunda.security.authentication.oidc.jwk-set-uri
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCJWKSetURI Key = "camunda.security.authentication.oidc.jwk-set-uri"
	// KeyOIDCAuthorizationURI is camunda.security.authentication.oidc.authorization-uri
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCAuthorizationURI Key = "camunda.security.authentication.oidc.authorization-uri"
	// KeyOIDCTokenURI is camunda.security.authentication.oidc.token-uri
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCTokenURI Key = "camunda.security.authentication.oidc.token-uri"
	// KeyOIDCAudiences is camunda.security.authentication.oidc.audiences
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCAudiences Key = "camunda.security.authentication.oidc.audiences"
	// KeyOIDCUsernameClaim is camunda.security.authentication.oidc.username-claim
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCUsernameClaim Key = "camunda.security.authentication.oidc.username-claim"
	// KeyOIDCClientIDClaim is camunda.security.authentication.oidc.client-id-claim
	// (OidcAuthenticationConfiguration.java).
	KeyOIDCClientIDClaim Key = "camunda.security.authentication.oidc.client-id-claim"

	// KeyInitializationUsers is camunda.security.initialization.users
	// (InitializationConfiguration.java).
	KeyInitializationUsers Key = "camunda.security.initialization.users"
	// KeyInitializationUserUsername is the username of one list element of
	// KeyInitializationUsers (ConfiguredUser.java).
	KeyInitializationUserUsername Key = "camunda.security.initialization.users[N].username"
	// KeyInitializationUserPassword is the password of one list element of
	// KeyInitializationUsers (ConfiguredUser.java).
	KeyInitializationUserPassword Key = "camunda.security.initialization.users[N].password"
	// KeyInitializationUserName is the name of one list element of
	// KeyInitializationUsers (ConfiguredUser.java).
	KeyInitializationUserName Key = "camunda.security.initialization.users[N].name"
	// KeyInitializationUserEmail is the email of one list element of
	// KeyInitializationUsers (ConfiguredUser.java).
	KeyInitializationUserEmail Key = "camunda.security.initialization.users[N].email"
	// KeyDefaultRolesAdminUsers is camunda.security.initialization.default-roles.admin.users
	// (InitializationConfiguration.java, PlatformDefaultEntities.java).
	KeyDefaultRolesAdminUsers Key = "camunda.security.initialization.default-roles.admin.users"
	// KeyDefaultRolesAdminUserItem is one list element of KeyDefaultRolesAdminUsers.
	KeyDefaultRolesAdminUserItem Key = "camunda.security.initialization.default-roles.admin.users[N]"
	// KeyInitializationMappingRules is camunda.security.initialization.mapping-rules
	// (InitializationConfiguration.java).
	KeyInitializationMappingRules Key = "camunda.security.initialization.mapping-rules"
	// KeyInitializationMappingRuleID is the mapping rule id of one list element of
	// KeyInitializationMappingRules (ConfiguredMappingRule.java).
	KeyInitializationMappingRuleID Key = "camunda.security.initialization.mapping-rules[N].mapping-rule-id"
	// KeyInitializationMappingRuleClaimName is the claim name of one list element of
	// KeyInitializationMappingRules (ConfiguredMappingRule.java).
	KeyInitializationMappingRuleClaimName Key = "camunda.security.initialization.mapping-rules[N].claim-name"
	// KeyInitializationMappingRuleClaimValue is the claim value of one list element of
	// KeyInitializationMappingRules (ConfiguredMappingRule.java).
	KeyInitializationMappingRuleClaimValue Key = "camunda.security.initialization.mapping-rules[N].claim-value"
	// KeyDefaultRolesAdminClients is camunda.security.initialization.default-roles.admin.clients
	// (InitializationConfiguration.java, PlatformDefaultEntities.java).
	KeyDefaultRolesAdminClients Key = "camunda.security.initialization.default-roles.admin.clients"
	// KeyDefaultRolesAdminClientItem is one list element of KeyDefaultRolesAdminClients.
	KeyDefaultRolesAdminClientItem Key = "camunda.security.initialization.default-roles.admin.clients[N]"
	// KeyDefaultRolesAdminMappingRules is
	// camunda.security.initialization.default-roles.admin.mapping-rules
	// (InitializationConfiguration.java, PlatformDefaultEntities.java).
	KeyDefaultRolesAdminMappingRules Key = "camunda.security.initialization.default-roles.admin.mapping-rules"
	// KeyDefaultRolesAdminMappingRuleItem is one list element of
	// KeyDefaultRolesAdminMappingRules.
	KeyDefaultRolesAdminMappingRuleItem Key = "camunda.security.initialization.default-roles.admin.mapping-rules[N]"
	// KeyDefaultRolesConnectorsClients is
	// camunda.security.initialization.default-roles.connectors.clients
	// (InitializationConfiguration.java, PlatformDefaultEntities.java).
	KeyDefaultRolesConnectorsClients Key = "camunda.security.initialization.default-roles.connectors.clients"
	// KeyDefaultRolesConnectorsClientItem is one list element of
	// KeyDefaultRolesConnectorsClients.
	KeyDefaultRolesConnectorsClientItem Key = "camunda.security.initialization.default-roles.connectors.clients[N]"

	// KeyLicenseKey is camunda.license.key (ManagementServicesConfiguration.java).
	KeyLicenseKey Key = "camunda.license.key"

	// The keys of the secret store of a cluster, Camunda 8.10 and later
	// (Secrets.java). Each store type is a map by store ID, and the operator
	// renders the store ID default only.

	// KeySecretsFilePath is camunda.secrets.stores.file.default.path.
	KeySecretsFilePath Key = "camunda.secrets.stores.file.default.path"
	// KeySecretsAWSRegion is camunda.secrets.stores.aws.default.region.
	KeySecretsAWSRegion Key = "camunda.secrets.stores.aws.default.region"
	// KeySecretsAWSPathPrefix is camunda.secrets.stores.aws.default.path-prefix.
	KeySecretsAWSPathPrefix Key = "camunda.secrets.stores.aws.default.path-prefix"
	// KeySecretsAWSBatchEnabled is camunda.secrets.stores.aws.default.batch-enabled.
	KeySecretsAWSBatchEnabled Key = "camunda.secrets.stores.aws.default.batch-enabled"
	// KeySecretsAWSBatchSize is camunda.secrets.stores.aws.default.batch-size.
	KeySecretsAWSBatchSize Key = "camunda.secrets.stores.aws.default.batch-size"
	// KeySecretsAWSContainerSecretID is
	// camunda.secrets.stores.aws.default.container-secret-id.
	KeySecretsAWSContainerSecretID Key = "camunda.secrets.stores.aws.default.container-secret-id"
	// KeySecretsGCPProjectID is camunda.secrets.stores.gcp.default.project-id.
	KeySecretsGCPProjectID Key = "camunda.secrets.stores.gcp.default.project-id"
	// KeySecretsGCPPathPrefix is camunda.secrets.stores.gcp.default.path-prefix.
	KeySecretsGCPPathPrefix Key = "camunda.secrets.stores.gcp.default.path-prefix"
	// KeySecretsGCPEndpoint is camunda.secrets.stores.gcp.default.endpoint.
	KeySecretsGCPEndpoint Key = "camunda.secrets.stores.gcp.default.endpoint"
	// KeySecretsGCPContainerSecretID is
	// camunda.secrets.stores.gcp.default.container-secret-id.
	KeySecretsGCPContainerSecretID Key = "camunda.secrets.stores.gcp.default.container-secret-id"
	// KeySecretsCacheTTL is camunda.secrets.cache.ttl.
	KeySecretsCacheTTL Key = "camunda.secrets.cache.ttl"
	// KeySecretsCacheMaxSize is camunda.secrets.cache.max-size.
	KeySecretsCacheMaxSize Key = "camunda.secrets.cache.max-size"

	// KeyClientMode is camunda.client.mode (CamundaClientProperties.java).
	KeyClientMode Key = "camunda.client.mode"
	// KeyClientGRPCAddress is camunda.client.grpc-address (CamundaClientProperties.java).
	KeyClientGRPCAddress Key = "camunda.client.grpc-address"
	// KeyClientRESTAddress is camunda.client.rest-address (CamundaClientProperties.java).
	KeyClientRESTAddress Key = "camunda.client.rest-address"
	// KeyClientAuthMethod is camunda.client.auth.method (CamundaClientAuthProperties.java).
	KeyClientAuthMethod Key = "camunda.client.auth.method"
	// KeyClientAuthUsername is camunda.client.auth.username (CamundaClientAuthProperties.java).
	KeyClientAuthUsername Key = "camunda.client.auth.username"
	// KeyClientAuthPassword is camunda.client.auth.password (CamundaClientAuthProperties.java).
	KeyClientAuthPassword Key = "camunda.client.auth.password"
	// KeyClientAuthClientID is camunda.client.auth.client-id (CamundaClientAuthProperties.java).
	KeyClientAuthClientID Key = "camunda.client.auth.client-id"
	// KeyClientAuthClientSecret is camunda.client.auth.client-secret (CamundaClientAuthProperties.java).
	KeyClientAuthClientSecret Key = "camunda.client.auth.client-secret"
	// KeyClientAuthIssuerURL is camunda.client.auth.issuer-url (CamundaClientAuthProperties.java).
	KeyClientAuthIssuerURL Key = "camunda.client.auth.issuer-url"
	// KeyClientAuthAudience is camunda.client.auth.audience (CamundaClientAuthProperties.java).
	KeyClientAuthAudience Key = "camunda.client.auth.audience"
)

// The plain environment variables and the Spring profiles that the operator
// sets. They are not unified-configuration keys.
const (
	// EnvSpringProfilesActive selects the role of a unified process
	// (StandaloneCamunda.java).
	EnvSpringProfilesActive = "SPRING_PROFILES_ACTIVE"
	// EnvJavaToolOptions is the variable that the JVM reads its options from.
	EnvJavaToolOptions = "JAVA_TOOL_OPTIONS"
	// EnvLicenseKey is the license variable of the components that do not
	// read camunda.license.key: the connectors runtime (Helm chart
	// templates/connectors/deployment.yaml) and Optimize
	// (CamundaLicense.CAMUNDA_LICENSE_ENV_VAR_KEY).
	EnvLicenseKey = "CAMUNDA_LICENSE_KEY"

	// EnvAWSRequestChecksumCalculation and EnvAWSResponseChecksumCalculation
	// turn off the chunked encoding and the checksums that AWS SDK 2.30
	// added. Several S3-compatible stores write the chunk framing into the
	// object, which corrupts the backup manifest. Camunda documents the two
	// variables as the fix (docs "Operational guides > Troubleshooting >
	// Zeebe backup with S3").
	EnvAWSRequestChecksumCalculation  = "AWS_REQUEST_CHECKSUM_CALCULATION"
	EnvAWSResponseChecksumCalculation = "AWS_RESPONSE_CHECKSUM_CALCULATION"
	// ChecksumCalculationWhenRequired is the value of both checksum
	// variables that leaves the checksum off unless the API call needs one.
	ChecksumCalculationWhenRequired = "WHEN_REQUIRED"

	// EnvGoogleApplicationCredentials names the file that holds a Google
	// service-account key. The GCS backup store takes no key as a property:
	// its auth is auto or none, and auto reads the application default
	// credentials, which this variable points at.
	EnvGoogleApplicationCredentials = "GOOGLE_APPLICATION_CREDENTIALS"

	// ProfileBroker runs the Zeebe broker (Profile.java).
	ProfileBroker = "broker"
	// ProfileGateway runs the gateway, which also hosts the web applications
	// (Profile.java).
	ProfileGateway = "gateway"
	// ProfileOperate serves the Operate web application (Profile.java).
	ProfileOperate = "operate"
	// ProfileTasklist serves the Tasklist web application (Profile.java).
	ProfileTasklist = "tasklist"
	// ProfileAdmin serves the Admin web application. "identity" is the
	// legacy name of the same profile (Profile.java).
	ProfileAdmin = "admin"
	// ProfileConsolidatedAuth activates the security filter chain of every
	// process (Profile.java, WebSecurityConfig.java).
	ProfileConsolidatedAuth = "consolidated-auth"
	// ProfileRestore runs the standalone restore application. It replaces the
	// broker profile in a restore Job, and the Camunda 8.9 restore guides set
	// it next to every command that runs bin/restore.
	ProfileRestore = "restore"
)

// declaredKey is a key that the operator may set, and the minors that read
// it. Since is the first minor that reads the key, and Until is the first
// minor that does not read it any more. An empty Since or Until sets no
// bound on that side.
type declaredKey struct {
	Key   Key
	Since camundaversion.Minor
	Until camundaversion.Minor
}

// declared lists every key the operator may set. Declared, DeclaredFor,
// IsDeclared, and IsDeclaredFor read it. A key that is not in it is not
// declared.
var declared = []declaredKey{
	{Key: KeyClusterName},
	{Key: KeyClusterSize},
	{Key: KeyClusterPartitionCount},
	{Key: KeyClusterReplicationFactor},
	{Key: KeyClusterNodeID},
	{Key: KeyClusterInitialContacts},
	{Key: KeyClusterGatewayID},
	{Key: KeyGRPCAddress},
	{Key: KeyGRPCPort},
	{Key: KeyServerPort},
	{Key: KeyManagementServerPort},
	{Key: KeyBrokerGatewayEnable},
	{Key: KeySecondaryStorageType},
	{Key: KeyExporterElasticsearchClassName},
	{Key: KeyExporterElasticsearchURL},
	{Key: KeyExporterElasticsearchIndexPrefix},
	{Key: KeyExporterElasticsearchUsername},
	{Key: KeyExporterElasticsearchPassword},
	{Key: KeyExporterElasticsearchIndexReplicas},
	{Key: KeyElasticsearchURL},
	{Key: KeyElasticsearchUsername},
	{Key: KeyElasticsearchPassword},
	{Key: KeyElasticsearchIndexReplicas},
	{Key: KeyElasticsearchSecurityEnabled},
	{Key: KeyElasticsearchSecurityCertificatePath},
	{Key: KeyElasticsearchSecurityVerifyHostname},
	{Key: KeyElasticsearchSecuritySelfSigned},
	{Key: KeyRDBMSURL},
	{Key: KeyRDBMSUsername},
	{Key: KeyRDBMSPassword},
	{Key: KeyRDBMSDatabaseVendorID},
	{Key: KeyBackupRepositoryName},
	{Key: KeyPrimaryBackupStore},
	{Key: KeyPrimaryBackupContinuous},
	{Key: KeyPrimaryBackupSchedule},
	{Key: KeyPrimaryBackupCheckpointInterval},
	{Key: KeyPrimaryBackupRetentionWindow},
	{Key: KeyPrimaryBackupRetentionCleanupSchedule},
	{Key: KeyPrimaryBackupS3BucketName},
	{Key: KeyPrimaryBackupS3BasePath},
	{Key: KeyPrimaryBackupS3Region},
	{Key: KeyPrimaryBackupS3Endpoint},
	{Key: KeyPrimaryBackupS3ForcePathStyleAccess},
	{Key: KeyPrimaryBackupS3AccessKey},
	{Key: KeyPrimaryBackupS3SecretKey},
	{Key: KeyPrimaryBackupGCSBucketName},
	{Key: KeyPrimaryBackupGCSBasePath},
	{Key: KeyPrimaryBackupGCSAuth},
	{Key: KeyPrimaryBackupAzureEndpoint},
	{Key: KeyPrimaryBackupAzureAccountName},
	{Key: KeyPrimaryBackupAzureAccountKey},
	{Key: KeyPrimaryBackupAzureBasePath},
	{Key: KeyAuthenticationMethod},
	{Key: KeyOIDCIssuerURI},
	{Key: KeyOIDCClientID},
	{Key: KeyOIDCClientSecret},
	{Key: KeyOIDCRedirectURI},
	{Key: KeyOIDCJWKSetURI},
	{Key: KeyOIDCAuthorizationURI},
	{Key: KeyOIDCTokenURI},
	{Key: KeyOIDCAudiences},
	{Key: KeyOIDCUsernameClaim},
	{Key: KeyOIDCClientIDClaim},
	{Key: KeyInitializationUsers},
	{Key: KeyInitializationUserUsername},
	{Key: KeyInitializationUserPassword},
	{Key: KeyInitializationUserName},
	{Key: KeyInitializationUserEmail},
	{Key: KeyDefaultRolesAdminUsers},
	{Key: KeyDefaultRolesAdminUserItem},
	{Key: KeyInitializationMappingRules},
	{Key: KeyInitializationMappingRuleID},
	{Key: KeyInitializationMappingRuleClaimName},
	{Key: KeyInitializationMappingRuleClaimValue},
	{Key: KeyDefaultRolesAdminClients},
	{Key: KeyDefaultRolesAdminClientItem},
	{Key: KeyDefaultRolesAdminMappingRules},
	{Key: KeyDefaultRolesAdminMappingRuleItem},
	{Key: KeyDefaultRolesConnectorsClients},
	{Key: KeyDefaultRolesConnectorsClientItem},
	{Key: KeyLicenseKey},
	{Key: KeySecretsFilePath, Since: camundaversion.Minor810},
	{Key: KeySecretsAWSRegion, Since: camundaversion.Minor810},
	{Key: KeySecretsAWSPathPrefix, Since: camundaversion.Minor810},
	{Key: KeySecretsAWSBatchEnabled, Since: camundaversion.Minor810},
	{Key: KeySecretsAWSBatchSize, Since: camundaversion.Minor810},
	{Key: KeySecretsAWSContainerSecretID, Since: camundaversion.Minor810},
	{Key: KeySecretsGCPProjectID, Since: camundaversion.Minor810},
	{Key: KeySecretsGCPPathPrefix, Since: camundaversion.Minor810},
	{Key: KeySecretsGCPEndpoint, Since: camundaversion.Minor810},
	{Key: KeySecretsGCPContainerSecretID, Since: camundaversion.Minor810},
	{Key: KeySecretsCacheTTL, Since: camundaversion.Minor810},
	{Key: KeySecretsCacheMaxSize, Since: camundaversion.Minor810},
	{Key: KeyClientMode},
	{Key: KeyClientGRPCAddress},
	{Key: KeyClientRESTAddress},
	{Key: KeyClientAuthMethod},
	{Key: KeyClientAuthUsername},
	{Key: KeyClientAuthPassword},
	{Key: KeyClientAuthClientID},
	{Key: KeyClientAuthClientSecret},
	{Key: KeyClientAuthIssuerURL},
	{Key: KeyClientAuthAudience},
}

// plainEnv lists the plain environment variables that IsDeclared accepts
// next to the declared keys.
var plainEnv = []string{
	EnvSpringProfilesActive,
	EnvJavaToolOptions,
	EnvLicenseKey,
	EnvAWSRequestChecksumCalculation,
	EnvAWSResponseChecksumCalculation,
	EnvGoogleApplicationCredentials,
}

// Declared returns every key the operator may set in any minor, sorted.
func Declared() []Key {
	keys := make([]Key, 0, len(declared))
	for _, d := range declared {
		keys = append(keys, d.Key)
	}
	slices.Sort(keys)

	return slices.Compact(keys)
}

// DeclaredFor returns every key the operator may set on a container of the
// minor m, sorted. A minor that is not of the form major.minor gets only the
// keys that every minor reads.
func DeclaredFor(m camundaversion.Minor) []Key {
	return keysIn(declared, m)
}

// keysIn returns the keys of the list whose range of minors holds m, sorted.
func keysIn(list []declaredKey, m camundaversion.Minor) []Key {
	var keys []Key
	for _, d := range list {
		if (d.Since == "" || compares(m, d.Since, 0, 1)) && (d.Until == "" || compares(m, d.Until, -1)) {
			keys = append(keys, d.Key)
		}
	}
	slices.Sort(keys)

	return keys
}

// compares reports whether the order of the minor a against the minor b is
// one of the values called orders, as Compare returns them. It reports false
// when one of the two does not parse.
func compares(a, b camundaversion.Minor, orders ...int) bool {
	order, err := a.Compare(b)
	return err == nil && slices.Contains(orders, order)
}

// listIndex matches a rendered list index in an environment variable name:
// "_0_" in the middle or "_0" at the end.
var listIndex = regexp.MustCompile(`_[0-9]+(_|$)`)

// IsDeclared reports whether envName is the environment variable of a key
// that is declared in any minor, or one of the plain variables. A list index
// in the name matches the "[N]" placeholder of the declared element key.
func IsDeclared(envName string) bool {
	return isDeclaredIn(Declared(), envName)
}

// IsDeclaredFor reports whether envName is the environment variable of a key
// that is declared in the minor m, or one of the plain variables. A list
// index in the name matches the "[N]" placeholder of the declared element
// key.
func IsDeclaredFor(m camundaversion.Minor, envName string) bool {
	return isDeclaredIn(DeclaredFor(m), envName)
}

func isDeclaredIn(keys []Key, envName string) bool {
	if slices.Contains(plainEnv, envName) {
		return true
	}

	normalized := listIndex.ReplaceAllString(envName, "_N$1")
	return slices.ContainsFunc(keys, func(k Key) bool { return k.Env() == normalized })
}
