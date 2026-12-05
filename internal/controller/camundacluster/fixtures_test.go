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

package camundacluster

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/esadmin/esadmintest"
)

const (
	// schemaTestNamespace hosts the throwaway objects that the admission
	// specs create.
	schemaTestNamespace = "default"
	// notAResourceName is a value that the resource-name rules of the
	// schemas must reject.
	notAResourceName = "Not_A_Name"
)

// newDatabaseServerConfig returns the minimal example of the CRD doc with a
// unique name in namespace. Its admin credentials Secret is admin-creds of
// the same namespace, with the keys username and password. The caller creates
// that Secret.
func newDatabaseServerConfig(namespace string) *v1.DatabaseServerConfig {
	return &v1.DatabaseServerConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "dbsc-" + utilrand.String(8), Namespace: namespace},
		Spec: v1.DatabaseServerConfigSpec{
			Engine: v1.DatabaseEnginePostgres,
			Host:   "postgres.camunda-system.svc.cluster.local",
			Port:   5432,
			AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name: "admin-creds", UsernameKey: "username", PasswordKey: "password",
			},
		},
	}
}

// newDatabaseConfig returns the minimal example of the CRD doc with a unique
// name. The caller chooses the namespace.
func newDatabaseConfig() *v1.DatabaseConfig {
	return &v1.DatabaseConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "dbc-" + utilrand.String(8)},
		Spec: v1.DatabaseConfigSpec{
			ServerRef:    "my-db-server",
			DatabaseName: "camunda",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name: "my-camunda-db-credentials", UsernameKey: "username", PasswordKey: "password",
			},
		},
	}
}

// newSearchConfig returns an Elasticsearch SearchConfig with a unique name
// in namespace. Its credentials Secret is <name>-credentials in the same
// namespace, with the keys username and password. The caller creates that
// Secret.
func newSearchConfig(namespace string) *v1.SearchConfig {
	name := "search-" + utilrand.String(8)
	return &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "https://" + name + "-es-http." + namespace + ".svc:9200",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name: name + "-credentials", UsernameKey: "username", PasswordKey: "password",
			},
		},
	}
}

// certificatePEM returns a PEM certificate that parses, for a CA Secret that
// the SearchConfig controller reads.
func certificatePEM() string {
	server := esadmintest.NewTLS()
	defer server.Close()

	return string(server.CertificatePEM())
}

// newCamundaPlatformConfigBasic returns a platform config with basic
// authentication, no license, and no registry, with a unique name.
func newCamundaPlatformConfigBasic() *v1.CamundaPlatformConfig {
	return &v1.CamundaPlatformConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "cpc-" + utilrand.String(8)},
		Spec: v1.CamundaPlatformConfigSpec{
			Auth: &v1.PlatformAuthSpec{Method: v1.AuthenticationMethodBasic},
		},
	}
}
