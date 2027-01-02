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
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/yaml"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestRegistrationsHaveOneDefaultPerSection(t *testing.T) {
	defaults := map[string][]string{}
	for _, r := range Registrations("0.0.0", testServiceAccount) {
		if r.Spec.Mode != pluginsv1alpha1.ModeDefault {
			continue
		}
		for _, s := range r.Spec.Sections {
			defaults[s] = append(defaults[s], r.Name)
		}
	}

	assert.Equal(
		t, map[string][]string{
			"secondary-storage":   {"search-server"},
			"management-database": {"management-database-server"},
		}, defaults,
	)
}

func TestSearchServerEngineMatchesTheEnumOfTheServer(t *testing.T) {
	raw, err := os.ReadFile("../../config/crd/bases/core.camunda.io_searchservers.yaml")
	require.NoError(t, err)
	var crd apiextensionsv1.CustomResourceDefinition
	require.NoError(t, yaml.Unmarshal(raw, &crd))
	serverEngine := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties["spec"].Properties["engine"]
	require.NotEmpty(t, serverEngine.Enum)

	engine := registrationSchema(t, RegistrationSearchServer).Properties["engine"]

	assert.Equal(t, serverEngine.Enum, engine.Enum)
	require.NotNil(t, engine.Default)
	assert.JSONEq(t, `"`+string(v1.SearchEngineElasticsearch)+`"`, string(engine.Default.Raw))
}

// The conformance module cannot import this package, so it tests its checks
// on a copy of the schema.
func TestTheConformanceCopyOfTheSearchServerSchemaMatches(t *testing.T) {
	copied, err := os.ReadFile("../../conformance/testdata/builtin-search-server-schema.json")
	require.NoError(t, err)

	assert.JSONEq(t, string(copied), string(registration(t, RegistrationSearchServer).Spec.Parameters.Raw))
}

func TestTheDatabaseServerSchemaDoesNotChange(t *testing.T) {
	for name, want := range map[string]string{
		RegistrationDatabaseServer:           databaseServerSchema,
		RegistrationManagementDatabaseServer: managementDatabaseServerSchema,
	} {
		assert.JSONEq(t, want, string(registration(t, name).Spec.Parameters.Raw), name)
	}
}

// registration returns the built-in registration called name.
func registration(t *testing.T, name string) pluginsv1alpha1.PluginRegistration {
	t.Helper()
	for _, r := range Registrations("0.0.0", testServiceAccount) {
		if r.Name == name {
			return r
		}
	}
	require.Failf(t, "no built-in registration", "name %s", name)

	return pluginsv1alpha1.PluginRegistration{}
}

// registrationSchema returns the parameter schema of the built-in
// registration called name.
func registrationSchema(t *testing.T, name string) apiextensionsv1.JSONSchemaProps {
	t.Helper()
	var schema apiextensionsv1.JSONSchemaProps
	require.NoError(t, json.Unmarshal(registration(t, name).Spec.Parameters.Raw, &schema))

	return schema
}

// The parameter schemas that the database server registrations render.
const (
	databaseServerSchema = `
{
  "type": "object",
  "required": [
    "class",
    "releaseRef"
  ],
  "properties": {
    "class": {
      "type": "string",
      "minLength": 1,
      "title": "Class",
      "description": "The name of the DatabaseServerClass of the PostgreSQL server. The class cannot change once the server exists."
    },
    "releaseRef": {
      "type": "string",
      "minLength": 1,
      "title": "Release",
      "description": "The name of the CamundaRelease that gives the PostgreSQL major version. The claim controller sets it to the release of the claim."
    },
    "size": {
      "type": "object",
      "title": "Size",
      "description": "The size of each instance, as spec.size of a DatabaseServer. A class that runs pods reads resources, and a class that orders a managed database reads instanceClass.",
      "properties": {
        "resources": {
          "type": "object",
          "description": "The CPU and memory of each instance.",
          "properties": {
            "requests": {
              "type": "object",
              "properties": {
                "cpu": {
                  "type": "string",
                  "description": "An amount of CPU, for example 500m or 2."
                },
                "memory": {
                  "type": "string",
                  "description": "An amount of memory, for example 2Gi."
                }
              }
            },
            "limits": {
              "type": "object",
              "properties": {
                "cpu": {
                  "type": "string",
                  "description": "An amount of CPU, for example 500m or 2."
                },
                "memory": {
                  "type": "string",
                  "description": "An amount of memory, for example 2Gi."
                }
              }
            }
          }
        },
        "instanceClass": {
          "type": "string",
          "pattern": "^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$",
          "maxLength": 63,
          "description": "The instance type of a managed database, for example db.t4g.medium."
        }
      }
    },
    "instances": {
      "type": "integer",
      "format": "int32",
      "minimum": 1,
      "title": "Instances",
      "description": "The number of PostgreSQL instances."
    },
    "storageSize": {
      "type": "string",
      "title": "Storage size",
      "description": "The volume size of each instance, for example 20Gi. A class that runs pods needs it, and a managed database can run without it. The size only grows, and it is not removed once the server has one."
    },
    "retentionDays": {
      "type": "integer",
      "format": "int32",
      "minimum": 1,
      "maximum": 36500,
      "title": "Retention",
      "description": "How many days into the past a point-in-time restore can reach. It applies only with a bucket from the backup storage section."
    },
    "parameters": {
      "type": "object",
      "maxProperties": 64,
      "additionalProperties": {
        "type": "string"
      },
      "title": "PostgreSQL parameters",
      "description": "PostgreSQL parameters of the server, by name, for example work_mem. A parameter here wins over the default of the class with the same name. A change of some parameters restarts the instances.",
      "x-kubernetes-validations": [
        {
          "rule": "!self.exists(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))",
          "messageExpression": "'parameter ' + self.filter(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))[0] + ' belongs to the operator or the provider and cannot be set'"
        },
        {
          "rule": "self.all(k, k.matches('^[a-z_][a-z0-9_]*([.][a-z_][a-z0-9_]*)?$'))",
          "message": "a parameter name holds only lower-case letters, digits, and _, with at most one dot, and starts with a letter or _, also after the dot"
        },
        {
          "rule": "self.all(k, !self[k].matches('[[:cntrl:]\\\\\\\\]'))",
          "message": "a parameter value must not hold a control character, such as a line break, or a backslash"
        }
      ]
    },
    "overrides": {
      "type": "object",
      "title": "Overrides",
      "description": "The values of the claim that replace the values of the registration. The parameters merge by name.",
      "properties": {
        "size": {
          "type": "object",
          "title": "Size",
          "description": "The size of each instance, as spec.size of a DatabaseServer. A class that runs pods reads resources, and a class that orders a managed database reads instanceClass.",
          "properties": {
            "resources": {
              "type": "object",
              "description": "The CPU and memory of each instance.",
              "properties": {
                "requests": {
                  "type": "object",
                  "properties": {
                    "cpu": {
                      "type": "string",
                      "description": "An amount of CPU, for example 500m or 2."
                    },
                    "memory": {
                      "type": "string",
                      "description": "An amount of memory, for example 2Gi."
                    }
                  }
                },
                "limits": {
                  "type": "object",
                  "properties": {
                    "cpu": {
                      "type": "string",
                      "description": "An amount of CPU, for example 500m or 2."
                    },
                    "memory": {
                      "type": "string",
                      "description": "An amount of memory, for example 2Gi."
                    }
                  }
                }
              }
            },
            "instanceClass": {
              "type": "string",
              "pattern": "^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$",
              "maxLength": 63,
              "description": "The instance type of a managed database, for example db.t4g.medium."
            }
          }
        },
        "instances": {
          "type": "integer",
          "format": "int32",
          "minimum": 1,
          "title": "Instances",
          "description": "The number of PostgreSQL instances."
        },
        "storageSize": {
          "type": "string",
          "title": "Storage size",
          "description": "The volume size of each instance, for example 20Gi. A class that runs pods needs it, and a managed database can run without it. The size only grows, and it is not removed once the server has one."
        },
        "retentionDays": {
          "type": "integer",
          "format": "int32",
          "minimum": 1,
          "maximum": 36500,
          "title": "Retention",
          "description": "How many days into the past a point-in-time restore can reach. It applies only with a bucket from the backup storage section."
        },
        "parameters": {
          "type": "object",
          "maxProperties": 64,
          "additionalProperties": {
            "type": "string"
          },
          "title": "PostgreSQL parameters",
          "description": "PostgreSQL parameters of the claim, by name. Each one wins over the parameter of the same name above, and the other parameters stay. This map does not replace the parameters above as a whole.",
          "x-kubernetes-validations": [
            {
              "rule": "!self.exists(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))",
              "messageExpression": "'parameter ' + self.filter(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))[0] + ' belongs to the operator or the provider and cannot be set'"
            },
            {
              "rule": "self.all(k, k.matches('^[a-z_][a-z0-9_]*([.][a-z_][a-z0-9_]*)?$'))",
              "message": "a parameter name holds only lower-case letters, digits, and _, with at most one dot, and starts with a letter or _, also after the dot"
            },
            {
              "rule": "self.all(k, !self[k].matches('[[:cntrl:]\\\\\\\\]'))",
              "message": "a parameter value must not hold a control character, such as a line break, or a backslash"
            }
          ]
        }
      }
    }
  }
}
`

	managementDatabaseServerSchema = `
{
  "type": "object",
  "x-kubernetes-validations": [
    {
      "rule": "has(self.objectStorageRef) == has(self.retentionDays)",
      "message": "Set objectStorageRef and retentionDays together."
    }
  ],
  "required": [
    "class","releaseRef"
  ],
  "properties": {
    "class": {
      "type": "string",
      "minLength": 1,
      "title": "Class",
      "description": "The name of the DatabaseServerClass of the PostgreSQL server. The class cannot change once the server exists."
    },
    "releaseRef": {"type":"string","minLength":1,"title":"Release","description":"The name of the CamundaManagementRelease that gives the PostgreSQL major version. The claim controller sets it to the release of the claim."},
    "databases": {
      "type": "array",
      "title": "Databases",
      "description": "The components that get a database. The management plane claim sets it.",
      "items": {
        "type": "string",
        "enum": [
          "keycloak",
          "identity",
          "webModeler"
        ]
      }
    },
    "objectStorageRef": {
      "type": "string",
      "pattern": "^[a-z0-9]([-a-z0-9]*[a-z0-9])?$",
      "maxLength": 253,
      "title": "Backup storage",
      "description": "The name of an ObjectStorageConfig in the namespace of the claim. Set it with retentionDays to archive the whole server."
    },
    "retentionDays": {
      "type": "integer",
      "format": "int32",
      "minimum": 1,
      "maximum": 36500,
      "title": "Retention",
      "description": "How many days into the past a point-in-time restore can reach. Set it with objectStorageRef."
    },
    "size": {
      "type": "object",
      "title": "Size",
      "description": "The size of each instance, as spec.size of a DatabaseServer. A class that runs pods reads resources, and a class that orders a managed database reads instanceClass.",
      "properties": {
        "resources": {
          "type": "object",
          "description": "The CPU and memory of each instance.",
          "properties": {
            "requests": {
              "type": "object",
              "properties": {
                "cpu": {
                  "type": "string",
                  "description": "An amount of CPU, for example 500m or 2."
                },
                "memory": {
                  "type": "string",
                  "description": "An amount of memory, for example 2Gi."
                }
              }
            },
            "limits": {
              "type": "object",
              "properties": {
                "cpu": {
                  "type": "string",
                  "description": "An amount of CPU, for example 500m or 2."
                },
                "memory": {
                  "type": "string",
                  "description": "An amount of memory, for example 2Gi."
                }
              }
            }
          }
        },
        "instanceClass": {
          "type": "string",
          "pattern": "^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$",
          "maxLength": 63,
          "description": "The instance type of a managed database, for example db.t4g.medium."
        }
      }
    },
    "instances": {
      "type": "integer",
      "format": "int32",
      "minimum": 1,
      "title": "Instances",
      "description": "The number of PostgreSQL instances."
    },
    "storageSize": {
      "type": "string",
      "title": "Storage size",
      "description": "The volume size of each instance, for example 20Gi. A class that runs pods needs it, and a managed database can run without it. The size only grows, and it is not removed once the server has one."
    },
    "parameters": {
      "type": "object",
      "maxProperties": 64,
      "additionalProperties": {
        "type": "string"
      },
      "title": "PostgreSQL parameters",
      "description": "PostgreSQL parameters of the server, by name, for example work_mem. A parameter here wins over the default of the class with the same name. A change of some parameters restarts the instances.",
      "x-kubernetes-validations": [
        {
          "rule": "!self.exists(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))",
          "messageExpression": "'parameter ' + self.filter(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))[0] + ' belongs to the operator or the provider and cannot be set'"
        },
        {
          "rule": "self.all(k, k.matches('^[a-z_][a-z0-9_]*([.][a-z_][a-z0-9_]*)?$'))",
          "message": "a parameter name holds only lower-case letters, digits, and _, with at most one dot, and starts with a letter or _, also after the dot"
        },
        {
          "rule": "self.all(k, !self[k].matches('[[:cntrl:]\\\\\\\\]'))",
          "message": "a parameter value must not hold a control character, such as a line break, or a backslash"
        }
      ]
    },
    "overrides": {
      "type": "object",
      "title": "Overrides",
      "description": "The values of the claim that replace the values of the registration. The parameters merge by name.",
      "properties": {
        "size": {
          "type": "object",
          "title": "Size",
          "description": "The size of each instance, as spec.size of a DatabaseServer. A class that runs pods reads resources, and a class that orders a managed database reads instanceClass.",
          "properties": {
            "resources": {
              "type": "object",
              "description": "The CPU and memory of each instance.",
              "properties": {
                "requests": {
                  "type": "object",
                  "properties": {
                    "cpu": {
                      "type": "string",
                      "description": "An amount of CPU, for example 500m or 2."
                    },
                    "memory": {
                      "type": "string",
                      "description": "An amount of memory, for example 2Gi."
                    }
                  }
                },
                "limits": {
                  "type": "object",
                  "properties": {
                    "cpu": {
                      "type": "string",
                      "description": "An amount of CPU, for example 500m or 2."
                    },
                    "memory": {
                      "type": "string",
                      "description": "An amount of memory, for example 2Gi."
                    }
                  }
                }
              }
            },
            "instanceClass": {
              "type": "string",
              "pattern": "^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$",
              "maxLength": 63,
              "description": "The instance type of a managed database, for example db.t4g.medium."
            }
          }
        },
        "instances": {
          "type": "integer",
          "format": "int32",
          "minimum": 1,
          "title": "Instances",
          "description": "The number of PostgreSQL instances."
        },
        "storageSize": {
          "type": "string",
          "title": "Storage size",
          "description": "The volume size of each instance, for example 20Gi. A class that runs pods needs it, and a managed database can run without it. The size only grows, and it is not removed once the server has one."
        },
        "parameters": {
          "type": "object",
          "maxProperties": 64,
          "additionalProperties": {
            "type": "string"
          },
          "title": "PostgreSQL parameters",
          "description": "PostgreSQL parameters of the claim, by name. Each one wins over the parameter of the same name above, and the other parameters stay. This map does not replace the parameters above as a whole.",
          "x-kubernetes-validations": [
            {
              "rule": "!self.exists(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))",
              "messageExpression": "'parameter ' + self.filter(k, k in ['archive_command', 'archive_library', 'archive_mode', 'hot_standby', 'listen_addresses', 'port', 'primary_conninfo', 'primary_slot_name', 'recovery_target', 'recovery_target_action', 'recovery_target_inclusive', 'recovery_target_lsn', 'recovery_target_name', 'recovery_target_time', 'recovery_target_timeline', 'recovery_target_xid', 'restore_command', 'ssl', 'ssl_ca_file', 'ssl_cert_file', 'ssl_key_file', 'synchronous_standby_names', 'wal_level'] || k.startsWith('cnpg.'))[0] + ' belongs to the operator or the provider and cannot be set'"
            },
            {
              "rule": "self.all(k, k.matches('^[a-z_][a-z0-9_]*([.][a-z_][a-z0-9_]*)?$'))",
              "message": "a parameter name holds only lower-case letters, digits, and _, with at most one dot, and starts with a letter or _, also after the dot"
            },
            {
              "rule": "self.all(k, !self[k].matches('[[:cntrl:]\\\\\\\\]'))",
              "message": "a parameter value must not hold a control character, such as a line break, or a backslash"
            }
          ]
        }
      }
    }
  }
}
`
)
