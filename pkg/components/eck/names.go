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
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

// The labels.ComponentKey values of a server. docs/architecture.md promises
// them to selectors outside this repository.
const (
	// componentLabel is on everything that a server renders except the
	// exporter.
	componentLabel = "elasticsearch"
	// exporterComponentLabel is on the exporter Deployment, its Service, and
	// the ServiceMonitor that selects them.
	exporterComponentLabel = "elasticsearch-exporter"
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

// CACertKey is the key of the CA certificate inside the Secret that
// CACertSecretName names.
const CACertKey = "ca.crt"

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

// exporterName returns the name of the exporter Deployment.
func exporterName(server *v1.SearchServer) string {
	return server.Name + "-es-exporter"
}

// metricsServiceName returns the name of the Service that exposes the
// exporter, and of the ServiceMonitor that scrapes it.
func metricsServiceName(server *v1.SearchServer) string {
	return server.Name + "-es-metrics"
}

// managedLabels returns the labels of a resource that the operator applies
// for server.
func managedLabels(server *v1.SearchServer) map[string]string {
	return labels.Managed(labels.SearchServer(server.Name), componentLabel)
}

// discoveryLabels returns the labels of the pods and data volumes that ECK
// runs from the template of server. They carry the owner and the component,
// so an extension can discover them, but not the manager label: ECK manages
// those objects.
func discoveryLabels(server *v1.SearchServer) map[string]string {
	return labels.Discovery(labels.SearchServer(server.Name), componentLabel)
}

// exporterLabels returns the labels of the exporter Deployment and its
// Service. Their component differs from the one of the Elasticsearch pods,
// so the ServiceMonitor selects the exporter alone.
func exporterLabels(server *v1.SearchServer) map[string]string {
	return labels.Managed(labels.SearchServer(server.Name), exporterComponentLabel)
}

// exporterSelector returns the labels that select the exporter pods and the
// metrics Service. A selector is immutable on a Deployment, so it carries
// only the owner and the component.
func exporterSelector(server *v1.SearchServer) map[string]string {
	return labels.Discovery(labels.SearchServer(server.Name), exporterComponentLabel)
}
