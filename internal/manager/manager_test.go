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

package manager

import (
	"testing"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"

	fleetv1alpha1 "github.com/konsole-is/camunda-operator/api/fleet/v1alpha1"
	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/keycloak"
)

// Each kind below is a kind of this operator, or a kind that the manager
// reads, watches, or applies through typed objects. A kind the scheme does not
// recognize fails at runtime only, on a Kubernetes cluster that serves it. The
// envtest suites register into the global client-go scheme, which knows the
// built-in kinds already, so a missing built-in kind passes every suite.
func TestSchemeRecognizesEveryKindTheManagerReconciles(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, AddToScheme(scheme))

	for _, gvk := range []schema.GroupVersionKind{
		corev1.SchemeGroupVersion.WithKind("Secret"),
		v1.GroupVersion.WithKind("CamundaManagementCluster"),
		v1.GroupVersion.WithKind("DatabaseServerClass"),
		v1.GroupVersion.WithKind("SearchServer"),
		v1.GroupVersion.WithKind("SearchServerClass"),
		pluginsv1alpha1.GroupVersion.WithKind("PluginSection"),
		pluginsv1alpha1.GroupVersion.WithKind("PluginRegistration"),
		pluginsv1alpha1.GroupVersion.WithKind("PluginRequest"),
		pluginsv1alpha1.GroupVersion.WithKind("Grant"),
		fleetv1alpha1.GroupVersion.WithKind("Environment"),
		fleetv1alpha1.GroupVersion.WithKind("CamundaClusterClaim"),
		fleetv1alpha1.GroupVersion.WithKind("CamundaManagementClusterClaim"),
		providersv1.GroupVersion.WithKind("ElasticsearchCluster"),
		providersv1.GroupVersion.WithKind("ElasticsearchClusterPreset"),
		providersv1.GroupVersion.WithKind("CloudNativePGSettings"),
		providersv1.GroupVersion.WithKind("ECKSettings"),
		esv1.GroupVersion.WithKind("Elasticsearch"),
		monitoringv1.SchemeGroupVersion.WithKind(monitoringv1.PodMonitorsKind),
		keycloak.GroupVersion.WithKind("Keycloak"),
		cnpgv1.SchemeGroupVersion.WithKind(cnpgv1.ClusterKind),
		cnpgv1.SchemeGroupVersion.WithKind("ScheduledBackup"),
		cnpgv1.SchemeGroupVersion.WithKind(cnpgv1.BackupKind),
		barmanobjectstore.GroupVersion.WithKind("ObjectStore"),
	} {
		assert.True(t, scheme.Recognizes(gvk), "scheme does not recognize %s", gvk)
	}
}
