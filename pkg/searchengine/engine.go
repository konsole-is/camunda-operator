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

package searchengine

import (
	"fmt"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
)

// Engine is what differs for one search engine. Callers read its fields
// and never compare Name with a constant.
type Engine struct {
	Name v1.SearchEngine
	// DisplayName is the product name, for messages.
	DisplayName string
	// CamundaType is the value of camunda.data.secondary-storage.type.
	CamundaType string
	Storage     StorageKeys
	Exporter    Exporter
	Optimize    OptimizeEnv
}

// StorageKeys are the keys of the orchestration cluster for the engine.
type StorageKeys struct {
	URL           camundaconfig.Key
	Username      camundaconfig.Key
	Password      camundaconfig.Key
	IndexReplicas camundaconfig.Key
	// The TLS settings of the connection.
	SecurityEnabled         camundaconfig.Key
	SecurityCertificatePath camundaconfig.Key
	SecurityVerifyHostname  camundaconfig.Key
	SecuritySelfSigned      camundaconfig.Key
	// BackupRepositoryName names the snapshot repository that the web
	// applications write their backups to.
	BackupRepositoryName camundaconfig.Key
}

// Exporter is the record exporter that Optimize reads.
type Exporter struct {
	// ClassName is the value of ClassNameKey.
	ClassName     string
	ClassNameKey  camundaconfig.Key
	URL           camundaconfig.Key
	IndexPrefix   camundaconfig.Key
	Username      camundaconfig.Key
	Password      camundaconfig.Key
	IndexReplicas camundaconfig.Key
}

// OptimizeEnv holds the Optimize environment variable names for the engine.
type OptimizeEnv struct {
	// Database is the value of CAMUNDA_OPTIMIZE_DATABASE.
	Database string
	// Host and Port describe one node of the engine.
	Host string
	Port string
	// Username and Password are the basic-auth user.
	Username string
	Password string
	// SSLEnabled decides whether the connection is TLS, because Optimize
	// takes a host and a port and no URL scheme.
	SSLEnabled string
	// CertificateAuthorities takes a path to a PEM CA bundle.
	CertificateAuthorities string
	SelfSigned             string
	IndexReplicas          string
}

// Names returns the name of each engine that For accepts, in a fixed order.
func Names() []v1.SearchEngine {
	return []v1.SearchEngine{v1.SearchEngineElasticsearch}
}

// For returns the engine called engine. It returns an error for a name that
// the operator does not support, the empty name included.
func For(engine v1.SearchEngine) (Engine, error) {
	switch engine {
	case v1.SearchEngineElasticsearch:
		return Engine{
			Name:        engine,
			DisplayName: "Elasticsearch",
			CamundaType: "elasticsearch",
			Storage: StorageKeys{
				URL:                     camundaconfig.KeyElasticsearchURL,
				Username:                camundaconfig.KeyElasticsearchUsername,
				Password:                camundaconfig.KeyElasticsearchPassword,
				IndexReplicas:           camundaconfig.KeyElasticsearchIndexReplicas,
				SecurityEnabled:         camundaconfig.KeyElasticsearchSecurityEnabled,
				SecurityCertificatePath: camundaconfig.KeyElasticsearchSecurityCertificatePath,
				SecurityVerifyHostname:  camundaconfig.KeyElasticsearchSecurityVerifyHostname,
				SecuritySelfSigned:      camundaconfig.KeyElasticsearchSecuritySelfSigned,
				BackupRepositoryName:    camundaconfig.KeyBackupRepositoryName,
			},
			Exporter: Exporter{
				// ElasticsearchExporter.java of the camunda/camunda repository.
				// From 8.8 on, the Camunda Exporter writes the indices of the
				// orchestration cluster, and this exporter writes the
				// zeebe-record indices for Optimize only. It is packaged with
				// the binary, so the config names no jar path.
				ClassName:     "io.camunda.zeebe.exporter.ElasticsearchExporter",
				ClassNameKey:  camundaconfig.KeyExporterElasticsearchClassName,
				URL:           camundaconfig.KeyExporterElasticsearchURL,
				IndexPrefix:   camundaconfig.KeyExporterElasticsearchIndexPrefix,
				Username:      camundaconfig.KeyExporterElasticsearchUsername,
				Password:      camundaconfig.KeyExporterElasticsearchPassword,
				IndexReplicas: camundaconfig.KeyExporterElasticsearchIndexReplicas,
			},
			// The Optimize settings are in
			// optimize/util/optimize-commons/src/main/resources/service-config.yaml
			// of the camunda/camunda repository.
			Optimize: OptimizeEnv{
				// ConfigurationServiceConstants.ELASTICSEARCH_DATABASE_PROPERTY.
				Database: "elasticsearch",
				// es.connection.nodes[*].host.
				Host: "OPTIMIZE_ELASTICSEARCH_HOST",
				// es.connection.nodes[*].httpPort.
				Port: "OPTIMIZE_ELASTICSEARCH_HTTP_PORT",
				// es.security.username.
				Username: "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_USERNAME",
				// es.security.password.
				Password: "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_PASSWORD",
				// es.security.ssl.enabled.
				SSLEnabled: "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SSL_ENABLED",
				// es.security.ssl.certificate_authorities, a list. Optimize
				// reads a plain string as a list of one path
				// (ConfigurationServiceTest.certificateAuthorizationStringIsConvertedToList).
				CertificateAuthorities: "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_SSL_CERTIFICATE_AUTHORITIES",
				// es.security.ssl.selfSigned.
				SelfSigned: "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_SSL_SELF_SIGNED",
				// es.settings.index.number_of_replicas.
				IndexReplicas: "CAMUNDA_OPTIMIZE_ELASTICSEARCH_SETTINGS_INDEX_NUMBER_OF_REPLICAS",
			},
		}, nil
	default:
		return Engine{}, fmt.Errorf("unknown search engine %q", string(engine))
	}
}

// AllowsVersion reports whether a server version of the engine, such as
// "9.4.10", meets the floor of the Camunda minor that facts describe. A
// version that is not strict semantic versioning, such as "9.4", does not
// meet it.
func (e Engine) AllowsVersion(facts camundaversion.Facts, version string) bool {
	return e.Floor(facts).AllowsVersion(version)
}

// Floor returns the lowest server versions of the engine that the Camunda
// minor of facts allows.
func (e Engine) Floor(facts camundaversion.Facts) camundaversion.ESFloor {
	return facts.Elasticsearch
}

// FloorText names the lowest server versions that facts allow, such as
// "Elasticsearch 8.19 or later, or 9.4 or later", for a message.
func (e Engine) FloorText(facts camundaversion.Facts) string {
	return e.floorText(e.Floor(facts))
}

// AllowsLowestVersion reports whether a server version of the engine, such as
// "9.2.1", meets the floor of at least one supported Camunda minor. A version
// that is not strict semantic versioning does not meet it.
func (e Engine) AllowsLowestVersion(version string) bool {
	return e.LowestFloor().AllowsVersion(version)
}

// LowestFloor returns, per major, the lowest floor of the engine of all
// supported Camunda minors.
func (e Engine) LowestFloor() camundaversion.ESFloor {
	return lowestElasticsearchFloor()
}

// LowestFloorText names the lowest server versions that any supported
// Camunda minor allows, such as "Elasticsearch 8.19 or later, or 9.2 or
// later", for a message.
func (e Engine) LowestFloorText() string {
	return e.floorText(e.LowestFloor())
}

func (e Engine) floorText(floor camundaversion.ESFloor) string {
	return fmt.Sprintf("%s 8.%d or later, or 9.%d or later", e.DisplayName, floor.Major8Minor, floor.Major9Minor)
}

func lowestElasticsearchFloor() camundaversion.ESFloor {
	var lowest camundaversion.ESFloor
	for i, minor := range camundaversion.Minors() {
		facts, _ := camundaversion.FactsFor(minor)
		if i == 0 {
			lowest = facts.Elasticsearch
			continue
		}

		lowest.Major8Minor = min(lowest.Major8Minor, facts.Elasticsearch.Major8Minor)
		lowest.Major9Minor = min(lowest.Major9Minor, facts.Elasticsearch.Major9Minor)
	}

	return lowest
}
