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
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The names are the names of the old ElasticsearchCluster kind, so the
// manifests and the e2e suites that read them keep working.
func TestDerivedNamesKeepTheNamesOfTheOldKind(t *testing.T) {
	t.Parallel()

	server := resolveServer()

	assert.Equal(t, "orders-search", ElasticsearchName(server))
	assert.Equal(t, "orders-search-es", ServiceAccountName(server))
	assert.Equal(t, "orders-search-es-user", UserSecretName(server))
	assert.Equal(t, "orders-search-es-roles", RolesSecretName(server))
	assert.Equal(t, "orders-search-es-snapshot-keystore", KeystoreSecretName(server))
	assert.Equal(t, "orders-search-es-http-certs-public", CACertSecretName(server))
	assert.Equal(t, "https://orders-search-es-http.orders.svc:9200", HTTPEndpoint(server))
}

func TestServiceAccountNameTakesTheNameOfTheIdentity(t *testing.T) {
	t.Parallel()

	server := resolveServer()
	server.Spec.Identity = &v1.ServerIdentity{ServiceAccountName: "orders-es"}
	assert.Equal(t, "orders-es", ServiceAccountName(server))

	server.Spec.Identity = &v1.ServerIdentity{ServiceAccountAnnotations: map[string]string{"role": "arn"}}
	assert.Equal(t, "orders-search-es", ServiceAccountName(server), "an identity without a name")
}

// The schema admits a server name of at most 36 characters. ECK appends its
// own suffixes to the name of the Elasticsearch resource, the longest of
// which is -es-transport-certs-public.
func TestDerivedNamesFitAThirtySixCharacterServer(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: strings.Repeat("a", 36), Namespace: "orders"},
	}

	for _, name := range []string{
		ElasticsearchName(server),
		ServiceAccountName(server),
		UserSecretName(server),
		RolesSecretName(server),
		KeystoreSecretName(server),
		CACertSecretName(server),
		ElasticsearchName(server) + "-es-transport-certs-public",
	} {
		assert.LessOrEqual(t, len(name), validation.DNS1123LabelMaxLength, name)
	}

	endpoint, err := url.Parse(HTTPEndpoint(server))
	require.NoError(t, err)
	service, _, _ := strings.Cut(endpoint.Hostname(), ".")
	assert.LessOrEqual(t, len(service), validation.DNS1123LabelMaxLength, service)
}
