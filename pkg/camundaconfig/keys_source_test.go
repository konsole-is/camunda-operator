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
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
)

// sourceDirEnv names the local clone of camunda/camunda that the source scan
// reads. The scan is skipped without it. It reads each file at a tag with git
// show, so the working tree of the clone does not matter.
const sourceDirEnv = "CAMUNDA_SOURCE_DIR"

// sourceTags are the tags of camunda/camunda that the scan reads, one per
// supported minor: the newest patch of the minor that the scan was run
// against. CAMUNDA_SOURCE_REF_<major>_<minor>, such as
// CAMUNDA_SOURCE_REF_8_10, names another ref for one minor.
var sourceTags = map[camundaversion.Minor]string{
	camundaversion.Minor89:  "8.9.31",
	camundaversion.Minor810: "8.10.13",
}

// securityLibraryDirEnv names a local clone of camunda/camunda-security-library.
// From 8.10, camunda/camunda binds the camunda.security keys through the
// classes of that library, so the scan reads their evidence there. Without
// it, the scan skips that evidence and says so.
const securityLibraryDirEnv = "CAMUNDA_SECURITY_LIBRARY_DIR"

// securityLibraryTags are the tags of the security library that the tags of
// sourceTags pin in parent/pom.xml, for each minor that reads the library.
var securityLibraryTags = map[camundaversion.Minor]string{
	camundaversion.Minor810: "1.3.0",
}

// defaultsYAML is the generated configuration reference of the unified
// binary. Every property that the binary binds under camunda.* and zeebe.*
// with a generated default appears in it with its environment variable name.
const defaultsYAML = "dist/src/main/config/defaults.yaml"

// notInDefaultsYAML lists the declared keys that defaults.yaml does not carry
// in at least one minor, each with the reason. The scan asserts that a key is
// in this table only when the defaults.yaml of some minor really lacks it, so
// the table stays minimal.
var notInDefaultsYAML = map[Key]string{
	KeyServerPort:           "Spring Boot property, set in dist application.properties",
	KeyManagementServerPort: "Spring Boot property, set in dist application.properties",
	KeyBrokerGatewayEnable:  "legacy broker property; defaults.yaml lists zeebe.broker.gateway as one block",

	KeyExporterElasticsearchClassName:     "camunda.data.exporters is a map; defaults.yaml lists the map, not its entries",
	KeyExporterElasticsearchURL:           "camunda.data.exporters is a map; defaults.yaml lists the map, not its entries",
	KeyExporterElasticsearchIndexPrefix:   "camunda.data.exporters is a map; defaults.yaml lists the map, not its entries",
	KeyExporterElasticsearchUsername:      "camunda.data.exporters is a map; defaults.yaml lists the map, not its entries",
	KeyExporterElasticsearchPassword:      "camunda.data.exporters is a map; defaults.yaml lists the map, not its entries",
	KeyExporterElasticsearchIndexReplicas: "camunda.data.exporters is a map; defaults.yaml lists the map, not its entries",

	KeyElasticsearchSecurityEnabled:         "SecondaryStorageSecurity fields are not generated into defaults.yaml",
	KeyElasticsearchSecurityCertificatePath: "SecondaryStorageSecurity fields are not generated into defaults.yaml",
	KeyElasticsearchSecurityVerifyHostname:  "SecondaryStorageSecurity fields are not generated into defaults.yaml",
	KeyElasticsearchSecuritySelfSigned:      "SecondaryStorageSecurity fields are not generated into defaults.yaml",
	KeyRDBMSDatabaseVendorID:                "read by MyBatisConfiguration, not a configuration class field",

	KeyBackupRepositoryName:                  "defaults.yaml leaves out this field of DocumentBasedSecondaryStorageBackup",
	KeyPrimaryBackupRetentionCleanupSchedule: "defaults.yaml leaves out this field of BackupSchedulerRetentionCfg",

	KeyAuthenticationMethod:       "security classes are not generated into defaults.yaml",
	KeyOIDCIssuerURI:              "security classes are not generated into defaults.yaml",
	KeyOIDCClientID:               "security classes are not generated into defaults.yaml",
	KeyOIDCClientSecret:           "security classes are not generated into defaults.yaml",
	KeyOIDCRedirectURI:            "security classes are not generated into defaults.yaml",
	KeyOIDCJWKSetURI:              "security classes are not generated into defaults.yaml",
	KeyOIDCAuthorizationURI:       "security classes are not generated into defaults.yaml",
	KeyOIDCTokenURI:               "security classes are not generated into defaults.yaml",
	KeyOIDCAudiences:              "security classes are not generated into defaults.yaml",
	KeyOIDCUsernameClaim:          "security classes are not generated into defaults.yaml",
	KeyOIDCClientIDClaim:          "security classes are not generated into defaults.yaml",
	KeyInitializationUsers:        "security classes are not generated into defaults.yaml",
	KeyInitializationUserUsername: "security classes are not generated into defaults.yaml",
	KeyInitializationUserPassword: "security classes are not generated into defaults.yaml",
	KeyInitializationUserName:     "security classes are not generated into defaults.yaml",
	KeyInitializationUserEmail:    "security classes are not generated into defaults.yaml",
	KeyDefaultRolesAdminUsers:     "security classes are not generated into defaults.yaml",
	KeyDefaultRolesAdminUserItem:  "security classes are not generated into defaults.yaml",
	KeyLicenseKey:                 "license class is not generated into defaults.yaml",

	KeySecretsFilePath:             "camunda.secrets.stores.file is a map; defaults.yaml lists the map, not its entries",
	KeySecretsAWSRegion:            "camunda.secrets.stores.aws is a map; defaults.yaml lists the map, not its entries",
	KeySecretsAWSPathPrefix:        "camunda.secrets.stores.aws is a map; defaults.yaml lists the map, not its entries",
	KeySecretsAWSBatchEnabled:      "camunda.secrets.stores.aws is a map; defaults.yaml lists the map, not its entries",
	KeySecretsAWSBatchSize:         "camunda.secrets.stores.aws is a map; defaults.yaml lists the map, not its entries",
	KeySecretsAWSContainerSecretID: "camunda.secrets.stores.aws is a map; defaults.yaml lists the map, not its entries",
	KeySecretsGCPProjectID:         "camunda.secrets.stores.gcp is a map; defaults.yaml lists the map, not its entries",
	KeySecretsGCPPathPrefix:        "camunda.secrets.stores.gcp is a map; defaults.yaml lists the map, not its entries",
	KeySecretsGCPEndpoint:          "camunda.secrets.stores.gcp is a map; defaults.yaml lists the map, not its entries",
	KeySecretsGCPContainerSecretID: "camunda.secrets.stores.gcp is a map; defaults.yaml lists the map, not its entries",

	KeyInitializationMappingRules:          "security classes are not generated into defaults.yaml",
	KeyInitializationMappingRuleID:         "security classes are not generated into defaults.yaml",
	KeyInitializationMappingRuleClaimName:  "security classes are not generated into defaults.yaml",
	KeyInitializationMappingRuleClaimValue: "security classes are not generated into defaults.yaml",
	KeyDefaultRolesAdminClients:            "security classes are not generated into defaults.yaml",
	KeyDefaultRolesAdminClientItem:         "security classes are not generated into defaults.yaml",
	KeyDefaultRolesAdminMappingRules:       "security classes are not generated into defaults.yaml",
	KeyDefaultRolesAdminMappingRuleItem:    "security classes are not generated into defaults.yaml",
	KeyDefaultRolesConnectorsClients:       "security classes are not generated into defaults.yaml",
	KeyDefaultRolesConnectorsClientItem:    "security classes are not generated into defaults.yaml",

	KeyClientMode:             "connectors runtime, separate repository",
	KeyClientGRPCAddress:      "connectors runtime, separate repository",
	KeyClientRESTAddress:      "connectors runtime, separate repository",
	KeyClientAuthMethod:       "connectors runtime, separate repository",
	KeyClientAuthUsername:     "connectors runtime, separate repository",
	KeyClientAuthPassword:     "connectors runtime, separate repository",
	KeyClientAuthClientID:     "connectors runtime, separate repository",
	KeyClientAuthClientSecret: "connectors runtime, separate repository",
	KeyClientAuthIssuerURL:    "connectors runtime, separate repository",
	KeyClientAuthAudience:     "connectors runtime, separate repository",
}

// The source files that sourceEvidence points at, relative to the root of
// the clone. A path named once here and read once by the scan, even
// though several keys point at the same file.
const (
	oidcConfigFile = "security/security-core/src/main/java/io/camunda/security/" +
		"configuration/OidcAuthenticationConfiguration.java"
	authConfigFile = "security/security-core/src/main/java/io/camunda/security/" +
		"configuration/AuthenticationConfiguration.java"
	initConfigFile = "security/security-core/src/main/java/io/camunda/security/" +
		"configuration/InitializationConfiguration.java"
	configuredUserFile = "security/security-core/src/main/java/io/camunda/security/" +
		"configuration/ConfiguredUser.java"
	mappingRuleFile = "security/security-core/src/main/java/io/camunda/security/" +
		"configuration/ConfiguredMappingRule.java"
	platformEntitiesFile = "zeebe/engine/src/main/java/io/camunda/zeebe/engine/" +
		"processing/identity/initialize/PlatformDefaultEntities.java"
	managementServicesFile = "dist/src/main/java/io/camunda/application/commons/" +
		"service/ManagementServicesConfiguration.java"
	applicationPropsFile = "dist/src/main/resources/application.properties"
	modesProcessorFile   = "dist/src/main/java/io/camunda/application/ModesAndProfilesProcessor.java"
	myBatisConfigFile    = "dist/src/main/java/io/camunda/application/commons/rdbms/MyBatisConfiguration.java"
	secretsFile          = "configuration/src/main/java/io/camunda/configuration/Secrets.java"
	esSecurityFile       = "configuration/src/main/java/io/camunda/configuration/SecondaryStorageSecurity.java"
	exporterFile         = "configuration/src/main/java/io/camunda/configuration/Exporter.java"
	secondaryBackupFile  = "configuration/src/main/java/io/camunda/configuration/" +
		"DocumentBasedSecondaryStorageBackup.java"
	retentionConfigFile = "zeebe/broker/src/main/java/io/camunda/zeebe/broker/system/configuration/" +
		"backup/BackupSchedulerRetentionCfg.java"
	esExporterConfigFile = "zeebe/exporters/elasticsearch-exporter/src/main/java/io/camunda/zeebe/exporter/" +
		"ElasticsearchExporterConfiguration.java"
	clientPropsFile = "clients/camunda-spring-boot-starter/src/main/java/io/camunda/" +
		"client/spring/properties/CamundaClientProperties.java"
	clientAuthPropsFile = "clients/camunda-spring-boot-starter/src/main/java/io/camunda/" +
		"client/spring/properties/CamundaClientAuthProperties.java"
)

// sourceRef is a file, relative to the root of its clone, and a pattern that
// file must match. The file is in camunda/camunda, or in the security library
// when library is true.
type sourceRef struct {
	file    string
	pattern string
	library bool
}

// fieldRef is a sourceRef for a Java field: it requires name inside one
// field declaration statement (from "private" to the terminating
// semicolon), so a getter or setter of the same name does not satisfy it,
// and a rename or removal of the field breaks the match.
func fieldRef(file, name string) sourceRef {
	return sourceRef{file: file, pattern: `private[^;]*\b` + regexp.QuoteMeta(name) + `\b[^;]*;`}
}

// libraryFieldRef is fieldRef for a file of the security library.
func libraryFieldRef(file, name string) sourceRef {
	ref := fieldRef(file, name)
	ref.library = true

	return ref
}

// libraryRecordRef is a sourceRef for a component called name of the Java
// record called record in a file of the security library. A rename or
// removal of the component breaks the match.
func libraryRecordRef(file, record, name string) sourceRef {
	return sourceRef{
		file:    file,
		pattern: `record ` + regexp.QuoteMeta(record) + `\([^)]*\b` + regexp.QuoteMeta(name) + `\b[^)]*\)`,
		library: true,
	}
}

// sourceEvidence gives one sourceRef per key in notInDefaultsYAML. The test
// reads the referenced file and requires the pattern to match, so a renamed
// or removed property fails it instead of resting on the human-written
// reason string above. Several keys point at the same evidence: the
// role-membership keys share the entity-type cases of PlatformDefaultEntities
// because "admin"/"connectors"/"users"/"clients" are configuration map keys,
// not Java identifiers, and the list-item keys (the "[N]" forms) describe
// the same property as their non-indexed counterpart.
var sourceEvidence = map[Key]sourceRef{
	KeyServerPort:           {file: applicationPropsFile, pattern: `server\.port=8080`},
	KeyManagementServerPort: {file: applicationPropsFile, pattern: `management\.server\.port=9600`},
	KeyBrokerGatewayEnable:  {file: modesProcessorFile, pattern: `zeebe\.broker\.gateway\.enable`},

	// The exporter id "elasticsearch" is a map key, so the evidence is the
	// Exporter class that every map entry binds to, and the exporter's own
	// configuration class for the args. The two args fields that are public
	// take a literal pattern; fieldRef only matches a private declaration.
	KeyExporterElasticsearchClassName:     fieldRef(exporterFile, "className"),
	KeyExporterElasticsearchURL:           {file: esExporterConfigFile, pattern: `public String url`},
	KeyExporterElasticsearchIndexPrefix:   {file: esExporterConfigFile, pattern: `public String prefix`},
	KeyExporterElasticsearchUsername:      fieldRef(esExporterConfigFile, "username"),
	KeyExporterElasticsearchPassword:      fieldRef(esExporterConfigFile, "password"),
	KeyExporterElasticsearchIndexReplicas: fieldRef(esExporterConfigFile, "numberOfReplicas"),

	KeyElasticsearchSecurityEnabled:         fieldRef(esSecurityFile, "enabled"),
	KeyElasticsearchSecurityCertificatePath: fieldRef(esSecurityFile, "certificatePath"),
	KeyElasticsearchSecurityVerifyHostname:  fieldRef(esSecurityFile, "verifyHostname"),
	KeyElasticsearchSecuritySelfSigned:      fieldRef(esSecurityFile, "selfSigned"),

	KeyRDBMSDatabaseVendorID: {file: myBatisConfigFile, pattern: `database-vendor-id`},

	KeyBackupRepositoryName:                  fieldRef(secondaryBackupFile, "repositoryName"),
	KeyPrimaryBackupRetentionCleanupSchedule: fieldRef(retentionConfigFile, "cleanupSchedule"),

	KeyAuthenticationMethod: fieldRef(authConfigFile, "method"),

	KeyOIDCIssuerURI:        fieldRef(oidcConfigFile, "issuerUri"),
	KeyOIDCClientID:         fieldRef(oidcConfigFile, "clientId"),
	KeyOIDCClientSecret:     fieldRef(oidcConfigFile, "clientSecret"),
	KeyOIDCRedirectURI:      fieldRef(oidcConfigFile, "redirectUri"),
	KeyOIDCJWKSetURI:        fieldRef(oidcConfigFile, "jwkSetUri"),
	KeyOIDCAuthorizationURI: fieldRef(oidcConfigFile, "authorizationUri"),
	KeyOIDCTokenURI:         fieldRef(oidcConfigFile, "tokenUri"),
	KeyOIDCAudiences:        fieldRef(oidcConfigFile, "audiences"),
	KeyOIDCUsernameClaim:    fieldRef(oidcConfigFile, "usernameClaim"),
	KeyOIDCClientIDClaim:    fieldRef(oidcConfigFile, "clientIdClaim"),

	KeyInitializationUsers:        fieldRef(initConfigFile, "users"),
	KeyInitializationUserUsername: fieldRef(configuredUserFile, "username"),
	KeyInitializationUserPassword: fieldRef(configuredUserFile, "password"),
	KeyInitializationUserName:     fieldRef(configuredUserFile, "name"),
	KeyInitializationUserEmail:    fieldRef(configuredUserFile, "email"),

	KeyDefaultRolesAdminUsers:    {file: platformEntitiesFile, pattern: `case "users"`},
	KeyDefaultRolesAdminUserItem: {file: platformEntitiesFile, pattern: `case "users"`},

	KeyLicenseKey: {file: managementServicesFile, pattern: `@ConfigurationProperties\("camunda\.license"\)`},

	// The store ID default is a map key, so the evidence is the field of the
	// class that every entry of the map binds to.
	KeySecretsFilePath:             fieldRef(secretsFile, "path"),
	KeySecretsAWSRegion:            fieldRef(secretsFile, "region"),
	KeySecretsAWSPathPrefix:        fieldRef(secretsFile, "pathPrefix"),
	KeySecretsAWSBatchEnabled:      fieldRef(secretsFile, "batchEnabled"),
	KeySecretsAWSBatchSize:         fieldRef(secretsFile, "batchSize"),
	KeySecretsAWSContainerSecretID: fieldRef(secretsFile, "containerSecretId"),
	KeySecretsGCPProjectID:         fieldRef(secretsFile, "projectId"),
	KeySecretsGCPPathPrefix:        fieldRef(secretsFile, "pathPrefix"),
	KeySecretsGCPEndpoint:          fieldRef(secretsFile, "endpoint"),
	KeySecretsGCPContainerSecretID: fieldRef(secretsFile, "containerSecretId"),

	KeyInitializationMappingRules:          fieldRef(initConfigFile, "mappingRules"),
	KeyInitializationMappingRuleID:         fieldRef(mappingRuleFile, "mappingRuleId"),
	KeyInitializationMappingRuleClaimName:  fieldRef(mappingRuleFile, "claimName"),
	KeyInitializationMappingRuleClaimValue: fieldRef(mappingRuleFile, "claimValue"),

	KeyDefaultRolesAdminClients:         {file: platformEntitiesFile, pattern: `case "clients"`},
	KeyDefaultRolesAdminClientItem:      {file: platformEntitiesFile, pattern: `case "clients"`},
	KeyDefaultRolesAdminMappingRules:    {file: platformEntitiesFile, pattern: `"mappingrules"`},
	KeyDefaultRolesAdminMappingRuleItem: {file: platformEntitiesFile, pattern: `"mappingrules"`},
	KeyDefaultRolesConnectorsClients:    {file: platformEntitiesFile, pattern: `case "clients"`},
	KeyDefaultRolesConnectorsClientItem: {file: platformEntitiesFile, pattern: `case "clients"`},

	KeyClientMode:        fieldRef(clientPropsFile, "mode"),
	KeyClientGRPCAddress: fieldRef(clientPropsFile, "grpcAddress"),
	KeyClientRESTAddress: fieldRef(clientPropsFile, "restAddress"),

	KeyClientAuthMethod:       fieldRef(clientAuthPropsFile, "method"),
	KeyClientAuthUsername:     fieldRef(clientAuthPropsFile, "username"),
	KeyClientAuthPassword:     fieldRef(clientAuthPropsFile, "password"),
	KeyClientAuthClientID:     fieldRef(clientAuthPropsFile, "clientId"),
	KeyClientAuthClientSecret: fieldRef(clientAuthPropsFile, "clientSecret"),
	KeyClientAuthIssuerURL:    fieldRef(clientAuthPropsFile, "issuerUrl"),
	KeyClientAuthAudience:     fieldRef(clientAuthPropsFile, "audience"),
}

// The files of the security library that sourceEvidenceByMinor points at,
// relative to the root of its clone.
const (
	libraryPropertiesFile = "spring-boot-starter/src/main/java/io/camunda/security/spring/" +
		"CamundaSecurityLibraryProperties.java"
	libraryAuthConfigFile = "api/src/main/java/io/camunda/security/api/model/config/AuthenticationConfiguration.java"
	libraryOidcConfigFile = "api/src/main/java/io/camunda/security/api/model/config/oidc/OidcConfiguration.java"
	libraryInitConfigFile = "api/src/main/java/io/camunda/security/api/model/config/initialization/" +
		"InitializationConfiguration.java"
	libraryUserFile = "api/src/main/java/io/camunda/security/api/model/config/initialization/" +
		"ConfiguredUser.java"
	libraryMappingRuleFile = "api/src/main/java/io/camunda/security/api/model/config/initialization/" +
		"ConfiguredMappingRule.java"
)

// sourceEvidenceByMinor replaces entries of sourceEvidence for one minor,
// where the evidence of a key moved. From 8.10, the classes that bind the
// camunda.security keys are in the security library.
var sourceEvidenceByMinor = map[camundaversion.Minor]map[Key]sourceRef{
	camundaversion.Minor810: {
		KeyAuthenticationMethod: libraryFieldRef(libraryAuthConfigFile, "method"),

		KeyOIDCIssuerURI:        libraryFieldRef(libraryOidcConfigFile, "issuerUri"),
		KeyOIDCClientID:         libraryFieldRef(libraryOidcConfigFile, "clientId"),
		KeyOIDCClientSecret:     libraryFieldRef(libraryOidcConfigFile, "clientSecret"),
		KeyOIDCRedirectURI:      libraryFieldRef(libraryOidcConfigFile, "redirectUri"),
		KeyOIDCJWKSetURI:        libraryFieldRef(libraryOidcConfigFile, "jwkSetUri"),
		KeyOIDCAuthorizationURI: libraryFieldRef(libraryOidcConfigFile, "authorizationUri"),
		KeyOIDCTokenURI:         libraryFieldRef(libraryOidcConfigFile, "tokenUri"),
		KeyOIDCAudiences:        libraryFieldRef(libraryOidcConfigFile, "audiences"),
		KeyOIDCUsernameClaim:    libraryFieldRef(libraryOidcConfigFile, "usernameClaim"),
		KeyOIDCClientIDClaim:    libraryFieldRef(libraryOidcConfigFile, "clientIdClaim"),

		KeyInitializationUsers:        libraryFieldRef(libraryInitConfigFile, "users"),
		KeyInitializationUserUsername: libraryRecordRef(libraryUserFile, "ConfiguredUser", "username"),
		KeyInitializationUserPassword: libraryRecordRef(libraryUserFile, "ConfiguredUser", "password"),
		KeyInitializationUserName:     libraryRecordRef(libraryUserFile, "ConfiguredUser", "name"),
		KeyInitializationUserEmail:    libraryRecordRef(libraryUserFile, "ConfiguredUser", "email"),

		KeyInitializationMappingRules: libraryFieldRef(libraryInitConfigFile, "mappingRules"),
		KeyInitializationMappingRuleID: libraryRecordRef(
			libraryMappingRuleFile, "ConfiguredMappingRule", "mappingRuleId",
		),
		KeyInitializationMappingRuleClaimName: libraryRecordRef(
			libraryMappingRuleFile, "ConfiguredMappingRule", "claimName",
		),
		KeyInitializationMappingRuleClaimValue: libraryRecordRef(
			libraryMappingRuleFile, "ConfiguredMappingRule", "claimValue",
		),
	},
}

// libraryBinding is the evidence that camunda/camunda binds the camunda.security
// keys through the security library at the version that the scan reads: the
// tag pins that version, the unified configuration extends the properties of
// the library, and the library binds them under camunda.security.
var libraryBinding = []sourceRef{
	{
		file:    "configuration/src/main/java/io/camunda/configuration/Security.java",
		pattern: `class Security extends CamundaSecurityLibraryProperties`,
	},
	{file: libraryPropertiesFile, pattern: `@ConfigurationProperties\(prefix = "camunda\.security"\)`, library: true},
}

// envComment matches the environment variable name that the generator writes
// next to every property of defaults.yaml.
var envComment = regexp.MustCompile(`Env: ([A-Z0-9_]+)`)

// Every key that is declared for a minor exists in the Camunda source of the
// newest tag of that minor. A key listed in defaults.yaml is verified by that
// listing; a key excused in notInDefaultsYAML is verified against its entry
// of sourceEvidenceByMinor or sourceEvidence instead, so the excuse table
// cannot silently outlive the property it excuses. The scan skips the
// evidence in the security library without CAMUNDA_SECURITY_LIBRARY_DIR.
// Run with CAMUNDA_SOURCE_DIR pointing at a clone of camunda/camunda that
// holds the tags of sourceTags, and with CAMUNDA_SECURITY_LIBRARY_DIR
// pointing at a clone of camunda/camunda-security-library that holds the
// tags of securityLibraryTags.
func TestDeclaredKeysExistInCamundaSource(t *testing.T) {
	t.Parallel()

	dir := os.Getenv(sourceDirEnv)
	if dir == "" {
		t.Skipf("%s is not set", sourceDirEnv)
	}

	unlisted := map[Key]bool{}
	passed := true
	for _, m := range camundaversion.Minors() {
		passed = t.Run(string(m), func(t *testing.T) {
			ref := sourceTag(t, m)
			src := sources{repo: func(path string) (string, error) { return showAt(dir, ref, path) }}
			if tag, ok := securityLibraryTags[m]; ok {
				src.library = libraryAt(t, src.repo, tag)
			}

			for _, k := range checkKeysAt(t, src, m) {
				unlisted[k] = true
			}
		}) && passed
	}

	// A minor that failed can stop before it lists its keys, and its keys
	// would then all look listed.
	if !passed {
		return
	}

	for k := range notInDefaultsYAML {
		assert.True(
			t, unlisted[k], "%s is listed in %s of every minor; remove it from notInDefaultsYAML", k, defaultsYAML,
		)
	}
}

// sourceTag returns the ref that the scan reads for the minor m.
func sourceTag(t *testing.T, m camundaversion.Minor) string {
	t.Helper()

	if ref := os.Getenv("CAMUNDA_SOURCE_REF_" + strings.ReplaceAll(string(m), ".", "_")); ref != "" {
		return ref
	}
	ref, ok := sourceTags[m]
	require.True(t, ok, "sourceTags has no tag for the minor %s", m)

	return ref
}

// showAt returns the content of the file path at ref in the clone dir.
func showAt(dir, ref, path string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "show", ref+":"+path).Output()
	return string(out), err
}

// sources reads a file of camunda/camunda, and a file of the security
// library. library is nil when the scan reads no library for the minor.
type sources struct {
	repo    func(path string) (string, error)
	library func(path string) (string, error)
}

// libraryAt returns the reader of the security library at the tag called tag,
// after it checks that the camunda/camunda tag that the reader called repo
// reads pins that version and binds through the library. It returns nil, and logs that it skips the
// evidence of the library, when securityLibraryDirEnv is not set.
func libraryAt(t *testing.T, repo func(path string) (string, error), tag string) func(path string) (string, error) {
	t.Helper()

	pom, err := repo("parent/pom.xml")
	require.NoError(t, err)
	assert.Contains(
		t, pom, "<version.camunda-security-library>"+tag+"</version.camunda-security-library>",
		"the tag pins another version of the security library; update securityLibraryTags",
	)

	dir := os.Getenv(securityLibraryDirEnv)
	if dir == "" {
		t.Logf("%s is not set, so the scan skips the evidence in the security library %s", securityLibraryDirEnv, tag)
		return nil
	}

	library := func(path string) (string, error) { return showAt(dir, tag, path) }
	for _, ref := range libraryBinding {
		read := repo
		if ref.library {
			read = library
		}
		body, err := read(ref.file)
		if assert.NoError(t, err, "reading %s", ref.file) {
			assert.Regexp(t, ref.pattern, body, "%q not found in %s", ref.pattern, ref.file)
		}
	}

	return library
}

// checkKeysAt checks that every key that is declared for the minor m exists
// in src, and returns the keys that defaults.yaml does not list.
func checkKeysAt(t *testing.T, src sources, m camundaversion.Minor) []Key {
	t.Helper()

	content, err := src.repo(defaultsYAML)
	require.NoError(t, err)

	listed := map[string]bool{}
	for _, match := range envComment.FindAllStringSubmatch(content, -1) {
		listed[match[1]] = true
	}
	require.NotEmpty(t, listed, "%s lists no Env: names", defaultsYAML)

	var unlisted []Key
	fileContent := map[sourceRef]string{}
	for _, k := range DeclaredFor(m) {
		if listed[k.Env()] {
			continue
		}
		unlisted = append(unlisted, k)

		reason, excused := notInDefaultsYAML[k]

		assert.True(t, excused, "%s (%s) is not listed in %s and has no reason", k, k.Env(), defaultsYAML)
		assert.NotEmpty(t, reason, "%s has an empty reason", k)

		ref, hasEvidence := sourceEvidenceByMinor[m][k]
		if !hasEvidence {
			ref, hasEvidence = sourceEvidence[k]
		}
		if !assert.True(t, hasEvidence, "%s has no sourceEvidence entry", k) {
			continue
		}

		read := src.repo
		if ref.library {
			if src.library == nil {
				continue
			}
			read = src.library
		}

		file := sourceRef{file: ref.file, library: ref.library}
		body, cached := fileContent[file]
		if !cached {
			raw, err := read(ref.file)
			if !assert.NoError(t, err, "%s: reading %s", k, ref.file) {
				continue
			}
			body = raw
			fileContent[file] = body
		}

		assert.Regexp(t, ref.pattern, body, "%s: %q not found in %s", k, ref.pattern, ref.file)
	}

	return unlisted
}
