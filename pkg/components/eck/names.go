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

package eck

import (
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// ElasticsearchName returns the name of the ECK Elasticsearch resource of
// server: the name of the server. ECK derives the names of its Services and
// Secrets from it.
func ElasticsearchName(server *v1.SearchServer) string {
	return server.Name
}

// ServiceAccountName returns the name of the ServiceAccount of the pods:
// identity.serviceAccountName when the server sets it, else
// <server name>-es. It is the principal that a workload identity without an
// annotation binds, so it is part of the contract with the cloud provider.
func ServiceAccountName(server *v1.SearchServer) string {
	if identity := server.Spec.Identity; identity != nil && identity.ServiceAccountName != "" {
		return identity.ServiceAccountName
	}

	return server.Name + "-es"
}

// UserSecretName returns the name of the file-realm user Secret.
func UserSecretName(server *v1.SearchServer) string {
	return server.Name + "-es-user"
}

// RolesSecretName returns the name of the Secret that defines the Camunda
// role.
func RolesSecretName(server *v1.SearchServer) string {
	return server.Name + "-es-roles"
}

// KeystoreSecretName returns the name of the Secret that carries the bucket
// credentials into the keystore of every node.
func KeystoreSecretName(server *v1.SearchServer) string {
	return server.Name + "-es-snapshot-keystore"
}

// CACertSecretName returns the name of the Secret in which ECK publishes the
// CA certificate of the server.
func CACertSecretName(server *v1.SearchServer) string {
	return ElasticsearchName(server) + "-es-http-certs-public"
}

// HTTPEndpoint returns the in-cluster HTTPS endpoint of the server, the
// address that the published SearchConfig and the operator itself use. It
// names the HTTP Service that ECK creates.
func HTTPEndpoint(server *v1.SearchServer) string {
	return "https://" + ElasticsearchName(server) + "-es-http." + server.Namespace + ".svc:9200"
}
