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

package builtin

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	fleetv1alpha1 "github.com/konsole-is/camunda-operator/api/fleet/v1alpha1"
	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// The preset, the release, and the platform config of the claims of the
// suite.
const (
	claimPresetName   = "claim-preset"
	claimReleaseName  = "claim-release"
	claimPlatformName = "claim-platform"
)

var _ = Describe("Claims on the built-in storage", func() {
	It("creates a cluster with spec.storage.search for a claim on elasticsearch", func() {
		namespace := newClaimNamespace("small")
		claim := createStorageClaim(namespace, pluginstartup.RegistrationElasticsearch, `{"preset":"small"}`)
		name := claim.Name + pluginstartup.BackingSuffixElasticsearch

		eventuallyExists(&providersv1.ElasticsearchCluster{}, namespace, name)
		createContract(searchConfigIn(namespace, name))
		setReadyIn(&providersv1.ElasticsearchCluster{}, namespace, name)

		expectClaimStorage(claim, &v1.ClusterStorage{Search: name})
	})

	It("creates a cluster with spec.storage.search for a claim on search-server", func() {
		namespace := newClaimNamespace("eck")
		claim := createStorageClaim(namespace, pluginstartup.RegistrationSearchServer, `{"class":"eck"}`)
		server := claim.Name + pluginstartup.BackingSuffixSearchServer

		eventuallyExists(&v1.SearchServer{}, namespace, server)
		createContract(searchConfigIn(namespace, server))
		setReadyIn(&v1.SearchServer{}, namespace, server)

		expectClaimStorage(claim, &v1.ClusterStorage{Search: server})
	})

	It("creates a cluster with spec.storage.database for a claim on database-server", func() {
		namespace := newClaimNamespace("cloudnative-pg")
		claim := createStorageClaim(
			namespace, pluginstartup.RegistrationDatabaseServer,
			`{"class":"cloudnative-pg"}`,
		)
		server := claim.Name + pluginstartup.BackingSuffixDatabaseServer

		eventuallyExists(&v1.DatabaseServer{}, namespace, server)
		eventuallyExists(&v1.Database{}, namespace, claim.Name)
		database := newDatabaseConfig(claim.Name)
		database.Namespace = namespace
		createContract(database)
		setReadyIn(&v1.DatabaseServer{}, namespace, server)
		setReadyIn(&v1.Database{}, namespace, claim.Name)

		expectClaimStorage(claim, &v1.ClusterStorage{Database: claim.Name})
	})

	It("creates a cluster with spec.storage.search for a claim on existing-search", func() {
		namespace := newClaimNamespace("small")
		createContract(searchConfigIn(namespace, "shared-es"))

		claim := createStorageClaim(namespace, pluginstartup.RegistrationExistingSearch, `{"name":"shared-es"}`)

		expectClaimStorage(claim, &v1.ClusterStorage{Search: "shared-es"})
	})

	It("creates a cluster with spec.storage.database for a claim on existing-database", func() {
		namespace := newClaimNamespace("small")
		database := newDatabaseConfig("shared-db")
		database.Namespace = namespace
		createContract(database)

		claim := createStorageClaim(namespace, pluginstartup.RegistrationExistingDatabase, `{"name":"shared-db"}`)

		expectClaimStorage(claim, &v1.ClusterStorage{Database: "shared-db"})
	})
})

// createClaimFixtures creates the core sections, the preset, the release,
// and the platform config that the claims of the suite name.
func createClaimFixtures() {
	GinkgoHelper()

	for _, section := range pluginstartup.Sections() {
		Expect(k8sClient.Create(ctx, &section)).To(Succeed())
	}
	Expect(k8sClient.Create(ctx, &v1.CamundaClusterPreset{ObjectMeta: metav1.ObjectMeta{Name: claimPresetName}})).
		To(Succeed())
	Expect(k8sClient.Create(ctx, &v1.CamundaRelease{
		ObjectMeta: metav1.ObjectMeta{Name: claimReleaseName},
		Spec: v1.CamundaReleaseSpec{
			Version:        "8.9.9",
			DatabaseServer: &v1.ReleaseDatabaseServerSpec{Version: "17"},
		},
	})).To(Succeed())
	Expect(k8sClient.Create(ctx, &v1.CamundaPlatformConfig{
		ObjectMeta: metav1.ObjectMeta{Name: claimPlatformName},
		Spec:       v1.CamundaPlatformConfigSpec{Auth: &v1.PlatformAuthSpec{Method: v1.AuthenticationMethodBasic}},
	})).To(Succeed())
}

// newClaimNamespace creates an Environment that allows the five built-in
// storage registrations, with the claim-editable preset, class, or name, and
// a namespace of it. It lists choice as the one Elasticsearch preset, the one
// database server class, and the one search server class. It deletes the Environment after the spec,
// because an Environment refuses each claim in a namespace without its label.
func newClaimNamespace(choice string) string {
	GinkgoHelper()
	editable := fleetv1alpha1.ParameterPolicies{"preset": {ClaimEditable: true}}
	editableClass := fleetv1alpha1.ParameterPolicies{
		"class":       {ClaimEditable: true},
		"storageSize": {Value: &apiextensionsv1.JSON{Raw: []byte(`"10Gi"`)}},
	}
	editableName := fleetv1alpha1.ParameterPolicies{"name": {ClaimEditable: true}}
	environment := &fleetv1alpha1.Environment{
		ObjectMeta: metav1.ObjectMeta{Name: "env-" + utilrand.String(6)},
		Spec: fleetv1alpha1.EnvironmentSpec{
			PlatformConfigRef: claimPlatformName,
			Presets: fleetv1alpha1.EnvironmentPresets{
				CamundaCluster:       []string{claimPresetName},
				ElasticsearchCluster: []string{choice},
			},
			DatabaseServerClasses: []string{choice},
			SearchServerClasses:   []string{choice},
			Releases: &fleetv1alpha1.EnvironmentReleases{
				Allowed: []string{claimReleaseName},
				Default: claimReleaseName,
			},
			Sections: map[string]fleetv1alpha1.SectionPolicy{
				pluginstartup.SectionSecondaryStorage: {Allowed: []string{
					pluginstartup.RegistrationElasticsearch,
					pluginstartup.RegistrationSearchServer,
					pluginstartup.RegistrationDatabaseServer,
					pluginstartup.RegistrationExistingSearch,
					pluginstartup.RegistrationExistingDatabase,
				}},
			},
			Parameters: map[string]fleetv1alpha1.ParameterPolicies{
				pluginstartup.RegistrationElasticsearch:    editable,
				pluginstartup.RegistrationSearchServer:     editableClass,
				pluginstartup.RegistrationDatabaseServer:   editableClass,
				pluginstartup.RegistrationExistingSearch:   editableName,
				pluginstartup.RegistrationExistingDatabase: editableName,
			},
		},
	}
	Expect(k8sClient.Create(ctx, environment)).To(Succeed())
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, environment))).To(Succeed())
		Eventually(func() bool {
			return apierrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(environment), environment))
		}, timeout, interval).Should(BeTrue())
	})

	namespace := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{
		Name:   "claims-" + utilrand.String(6),
		Labels: map[string]string{fleetv1alpha1.LabelEnvironment: environment.Name},
	}}
	createContract(namespace)

	return namespace.Name
}

// createStorageClaim creates the claim orders in namespace that selects
// registration in the section secondary-storage with the JSON parameters, and
// registers its deletion.
func createStorageClaim(namespace, registration, parameters string) *fleetv1alpha1.CamundaClusterClaim {
	GinkgoHelper()
	claim := &fleetv1alpha1.CamundaClusterClaim{
		ObjectMeta: metav1.ObjectMeta{Name: "orders", Namespace: namespace},
		Spec: fleetv1alpha1.CamundaClusterClaimSpec{
			PresetRef:         claimPresetName,
			ReleaseRef:        claimReleaseName,
			PlatformConfigRef: claimPlatformName,
			Plugins: []fleetv1alpha1.PluginSelection{{
				Section:      pluginstartup.SectionSecondaryStorage,
				Registration: registration,
				Parameters:   &apiextensionsv1.JSON{Raw: []byte(parameters)},
			}},
		},
	}
	createContract(claim)

	return claim
}

// eventuallyExists polls until the object name of the kind of obj exists in
// namespace.
func eventuallyExists(obj client.Object, namespace, name string) {
	GinkgoHelper()
	Eventually(func() error {
		return k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, obj)
	}, timeout, interval).Should(Succeed())
}

// searchConfigIn returns the SearchConfig name in namespace.
func searchConfigIn(namespace, name string) *v1.SearchConfig {
	search := newSearchConfigNamed(name)
	search.Namespace = namespace
	return search
}

// setReadyIn writes Ready=True on the object name of the kind of obj in
// namespace at its current generation. Its controller does not run in this
// suite.
func setReadyIn(obj conditions.Owner, namespace, name string) {
	GinkgoHelper()
	Eventually(func() error {
		if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, obj); err != nil {
			return err
		}
		meta.SetStatusCondition(obj.GetStatusConditions(), metav1.Condition{
			Type:               v1.ConditionReady,
			Status:             metav1.ConditionTrue,
			Reason:             v1.ReasonHealthy,
			Message:            "Ready",
			ObservedGeneration: obj.GetGeneration(),
		})
		obj.SetObservedGeneration(obj.GetGeneration())
		return k8sClient.Status().Update(ctx, obj)
	}, timeout, interval).Should(Succeed())
}

// expectClaimStorage polls until the CamundaCluster of claim has storage in
// spec.storage.
func expectClaimStorage(claim *fleetv1alpha1.CamundaClusterClaim, storage *v1.ClusterStorage) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var cluster v1.CamundaCluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(claim), &cluster)).To(Succeed())
		g.Expect(cluster.Spec.Storage).To(Equal(storage))
	}, timeout, interval).Should(Succeed())
}
