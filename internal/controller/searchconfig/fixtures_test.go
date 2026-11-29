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

package searchconfig

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// schemaTestNamespace hosts the throwaway objects that the admission specs
// create.
const schemaTestNamespace = "default"

// newSearchConfig returns the example of the design with a unique name and
// without the optional fields. The caller chooses the namespace.
func newSearchConfig() *v1.SearchConfig {
	return &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "search-" + utilrand.String(8)},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "https://orders-es-http.orders.svc:9200",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        "orders-es-user",
				UsernameKey: "username", PasswordKey: "password",
			},
		},
	}
}
