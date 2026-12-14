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

import (
	"fmt"
	"strconv"
	"strings"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/planedatabases"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

// The parameter schemas of the built-in registrations, in OpenAPI v3. The
// resources and the scheduling of elasticsearch keep unknown fields, because
// the adapter applies them to a kind whose own schema validates them.
const (
	elasticsearchParameters = `{
  "type": "object",
  "required": ["preset", "releaseRef"],
  "properties": {
    "preset": {"type": "string", "minLength": 1, "title": "Preset", "description": "The name of the ElasticsearchClusterPreset that the Elasticsearch cluster starts from."},
    "releaseRef": {"type": "string", "minLength": 1, "title": "Release", "description": "The name of the CamundaRelease that gives the Elasticsearch version. The claim controller sets it to the release of the claim."},
    "overrides": {
      "type": "object",
      "title": "Overrides",
      "description": "The values that replace the values of the preset.",
      "properties": {
        "replicas": {"type": "integer", "format": "int32", "minimum": 1, "description": "The number of Elasticsearch nodes."},
        "resources": {"type": "object", "x-kubernetes-preserve-unknown-fields": true, "description": "The CPU and memory of each node, as spec.resources of an ElasticsearchCluster."},
        "storageSize": {"type": "string", "description": "The volume size of each node, for example 50Gi. An override never lowers the live storage size."},
        "scheduling": {"type": "object", "x-kubernetes-preserve-unknown-fields": true, "description": "Where the nodes run, as spec.scheduling of an ElasticsearchCluster."},
        "podLabels": {"type": "object", "additionalProperties": {"type": "string"}, "description": "The labels to add to the Elasticsearch pods."}
      }
    }
  }
}`

	existingSearchParameters = `{
  "type": "object",
  "required": ["name"],
  "properties": {
    "name": {"type": "string", "minLength": 1, "title": "Name", "description": "The name of a SearchConfig in the namespace of the claim."}
  }
}`

	existingDatabaseParameters = `{
  "type": "object",
  "required": ["name"],
  "properties": {
    "name": {"type": "string", "minLength": 1, "title": "Name", "description": "The name of a DatabaseConfig in the namespace of the claim."}
  }
}`

	existingObjectStorageParameters = `{
  "type": "object",
  "required": ["name"],
  "properties": {
    "name": {"type": "string", "minLength": 1, "title": "Name", "description": "The name of an ObjectStorageConfig in the namespace of the claim."}
  }
}`
)

// The properties that the parameter schemas of the database server
// registrations share. They describe the fields of a DatabaseServer that the
// built-in sets. serverCPUAndMemory is part of each size property.
const (
	databaseServerClassProperty = `{"type": "string", "minLength": 1, "title": "Class", "description": "The name of the DatabaseServerClass of the PostgreSQL server. The class cannot change once the server exists."}`

	serverCPUAndMemory = `{"type": "object", "properties": {"cpu": {"type": "string", "description": "An amount of CPU, for example 500m or 2."}, "memory": {"type": "string", "description": "An amount of memory, for example 2Gi."}}}`

	databaseServerInstancesProperty = `{"type": "integer", "format": "int32", "minimum": 1, "title": "Instances", "description": "The number of PostgreSQL instances."}`

	databaseServerStorageSizeProperty = `{"type": "string", "title": "Storage size", "description": "The volume size of each instance, for example 20Gi. A class that runs pods needs it, and a managed database can run without it. The size only grows, and it is not removed once the server has one."}`

	databaseServerRetentionProperty = `{"type": "integer", "format": "int32", "minimum": 1, "maximum": 36500, "title": "Retention", "description": "How many days into the past a point-in-time restore can reach. It applies only with a bucket from the backup storage section."}`
)

// databaseServerSizeProperty is the size property of the database server
// registrations.
var databaseServerSizeProperty = sizeProperty(
	"The size of each instance, as spec.size of a DatabaseServer. "+
		"A class that runs pods reads resources, and a class that orders a managed database reads instanceClass.",
	"The instance type of a managed database, for example db.t4g.medium.",
)

// sizeProperty returns the size property of the server registrations, with
// the descriptions given of the property and of its instanceClass. The shape
// of instanceClass comes from serversize, which states the rule of the
// ServerSize schema.
func sizeProperty(description, instanceClassDescription string) string {
	return `{
      "type": "object",
      "title": "Size",
      "description": ` + strconv.Quote(description) + `,
      "properties": {
        "resources": {"type": "object", "description": "The CPU and memory of each instance.", "properties": {"requests": ` + serverCPUAndMemory + `, "limits": ` + serverCPUAndMemory + `}},
        "instanceClass": {"type": "string", "pattern": ` + strconv.Quote(serversize.InstanceClassPattern) + `, "maxLength": ` + strconv.Itoa(serversize.InstanceClassMaxLength) + `, "description": ` + strconv.Quote(instanceClassDescription) + `}
      }
    }`
}

// databaseServerPostgresParameters returns the parameters property of the
// database server registrations, with the description given. It refuses the
// names that the DatabaseServer schema refuses, with the same rule. It also
// refuses a name or a value that the server would leave off its cluster, so
// that a claim fails at once and not on each pass of the server.
func databaseServerPostgresParameters(description string) string {
	return `{"type": "object", "maxProperties": ` + strconv.Itoa(v1.MaxPostgresParameters) +
		`, "additionalProperties": {"type": "string"}, ` +
		`"title": "PostgreSQL parameters", "description": ` + strconv.Quote(description) + `, ` +
		`"x-kubernetes-validations": [` +
		`{"rule": ` + strconv.Quote(v1.DeniedPostgresParametersRule) +
		`, "messageExpression": ` + strconv.Quote(v1.DeniedPostgresParametersMessage) + `}, ` +
		`{"rule": ` + strconv.Quote(v1.PostgresParameterNameRule) +
		`, "message": ` + strconv.Quote(v1.PostgresParameterNameMessage) + `}, ` +
		`{"rule": ` + strconv.Quote(v1.PostgresParameterValueRule) +
		`, "message": ` + strconv.Quote(v1.PostgresParameterValueMessage) + `}]}`
}

// The descriptions of the parameters properties of the database server
// registrations.
const (
	postgresParametersDescription = "PostgreSQL parameters of the server, by name, for example work_mem. " +
		"A parameter here wins over the default of the class with the same name. " +
		"A change of some parameters restarts the instances."
	overridePostgresParametersDescription = "PostgreSQL parameters of the claim, by name. " +
		"Each one wins over the parameter of the same name above, and the other parameters stay. " +
		"This map does not replace the parameters above as a whole."
)

// The properties that the parameter schema of search-server uses twice. They
// describe the fields of a SearchServer that the built-in sets.
const (
	searchServerInstancesProperty = `{"type": "integer", "format": "int32", "minimum": 1, "title": "Instances", "description": "The number of search engine nodes."}`

	searchServerStorageSizeProperty = `{"type": "string", "title": "Storage size", "description": "The volume size of each node, for example 50Gi. A class that runs pods needs it. The size only grows, and it is not removed once the server has one."}`
)

// searchServerSizeProperty is the size property of search-server.
var searchServerSizeProperty = sizeProperty(
	"The size of each node, as spec.size of a SearchServer. "+
		"A class that runs pods reads resources, and a class of a managed service reads instanceClass.",
	"The instance type of a managed search service, for example m6g.large.search.",
)

// The parameter schemas of the server registrations and of
// existing-database-configs. The schemas of the management database
// registrations list the components of planedatabases.All.
var (
	searchServerParameters = `{
  "type": "object",
  "required": ["class", "releaseRef"],
  "properties": {
    "class": {"type": "string", "minLength": 1, "title": "Class", "description": "The name of the SearchServerClass of the server. The class cannot change once the server exists."},
    "releaseRef": {"type": "string", "minLength": 1, "title": "Release", "description": "The name of the CamundaRelease that gives the version of the search engine. The claim controller sets it to the release of the claim."},
    "engine": {"type": "string", "enum": [` + strconv.Quote(string(v1.SearchEngineElasticsearch)) + `], "default": ` + strconv.Quote(string(v1.SearchEngineElasticsearch)) + `, "title": "Engine", "description": "The search engine of the server. It cannot change once the server exists."},
    "size": ` + searchServerSizeProperty + `,
    "instances": ` + searchServerInstancesProperty + `,
    "storageSize": ` + searchServerStorageSizeProperty + `,
    "overrides": {
      "type": "object",
      "title": "Overrides",
      "description": "The values of the claim that replace the values of the registration.",
      "properties": {
        "size": ` + searchServerSizeProperty + `,
        "instances": ` + searchServerInstancesProperty + `,
        "storageSize": ` + searchServerStorageSizeProperty + `
      }
    }
  }
}`

	databaseServerParameters = `{
  "type": "object",
  "required": ["class", "releaseRef"],
  "properties": {
    "class": ` + databaseServerClassProperty + `,
    "releaseRef": {"type": "string", "minLength": 1, "title": "Release", "description": "The name of the CamundaRelease that gives the PostgreSQL major version. The claim controller sets it to the release of the claim."},
    "size": ` + databaseServerSizeProperty + `,
    "instances": ` + databaseServerInstancesProperty + `,
    "storageSize": ` + databaseServerStorageSizeProperty + `,
    "retentionDays": ` + databaseServerRetentionProperty + `,
    "parameters": ` + databaseServerPostgresParameters(postgresParametersDescription) + `,
    "overrides": {
      "type": "object",
      "title": "Overrides",
      "description": "The values of the claim that replace the values of the registration. The parameters merge by name.",
      "properties": {
        "size": ` + databaseServerSizeProperty + `,
        "instances": ` + databaseServerInstancesProperty + `,
        "storageSize": ` + databaseServerStorageSizeProperty + `,
        "retentionDays": ` + databaseServerRetentionProperty + `,
        "parameters": ` + databaseServerPostgresParameters(overridePostgresParametersDescription) + `
      }
    }
  }
}`

	managementDatabaseServerParameters = `{
  "type": "object",
  "required": ["class"],
  "properties": {
    "class": ` + databaseServerClassProperty + `,
    "version": {"type": "string", "title": "PostgreSQL version", "pattern": "^\\d+$", "default": "` + ManagementDatabaseServerVersion + `", "description": "The PostgreSQL major version of the server, for example 17."},
    "databases": {
      "type": "array",
      "title": "Databases",
      "description": "The components that get a database. The management plane claim sets it.",
      "items": {"type": "string", "enum": ` + managementDatabaseEnum() + `}
    },
    "size": ` + databaseServerSizeProperty + `,
    "instances": ` + databaseServerInstancesProperty + `,
    "storageSize": ` + databaseServerStorageSizeProperty + `,
    "parameters": ` + databaseServerPostgresParameters(postgresParametersDescription) + `,
    "overrides": {
      "type": "object",
      "title": "Overrides",
      "description": "The values of the claim that replace the values of the registration. The parameters merge by name.",
      "properties": {
        "size": ` + databaseServerSizeProperty + `,
        "instances": ` + databaseServerInstancesProperty + `,
        "storageSize": ` + databaseServerStorageSizeProperty + `,
        "parameters": ` + databaseServerPostgresParameters(overridePostgresParametersDescription) + `
      }
    }
  }
}`

	// The adapter refuses two equal names. The schema cannot say it.
	existingDatabaseConfigsParameters = `{
  "type": "object",
  "properties": {
` + existingDatabaseConfigsProperties() + `
  }
}`
)

// managementDatabaseEnum returns the components of planedatabases.All as a
// JSON array.
func managementDatabaseEnum() string {
	quoted := make([]string, 0, len(planedatabases.All))
	for _, c := range planedatabases.Components() {
		quoted = append(quoted, strconv.Quote(string(c)))
	}

	return "[" + strings.Join(quoted, ", ") + "]"
}

// existingDatabaseConfigsProperties returns one JSON property for each
// component of planedatabases.All, which names its DatabaseConfig.
func existingDatabaseConfigsProperties() string {
	properties := make([]string, 0, len(planedatabases.All))
	for _, d := range planedatabases.All {
		properties = append(properties, fmt.Sprintf(
			`    %q: {"type": "string", "minLength": 1, "title": %q, "description": %q}`,
			string(d.Component),
			d.Title,
			d.OutputDescription(),
		))
	}

	return strings.Join(properties, ",\n")
}
