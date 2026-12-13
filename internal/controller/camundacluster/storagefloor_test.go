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
	"errors"
	"fmt"
	"strconv"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

// The suite runs no DatabaseServerConfig controller, so a spec writes the
// probe record of a server itself.
var _ = Describe("CamundaCluster PostgreSQL floor", func() {
	It("refuses an 8.10 cluster on a server that runs PostgreSQL 14", func() {
		ns := newNamespace()
		dbConfig, server := createDatabaseContract(ns)
		recordProbe(server, "14")
		cluster := newCluster(ns, createPlatformConfig(), dbConfig)
		cluster.Spec.Version = "8.10.13"
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonUnsupportedVersion),
			Equal("Camunda 8.10 needs PostgreSQL 15 or later: the server version is 14"),
		)
		Consistently(func(g Gomega) {
			zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
			g.Expect(k8sClient.Get(ctx, zeebeKey, &appsv1.StatefulSet{})).NotTo(Succeed())
		}, "2s", interval).Should(Succeed(), "a refused cluster applies nothing")
	})

	It("waits for the version of the server, and runs once the server reports it", func() {
		ns := newNamespace()
		server := newDatabaseServerConfig(ns)
		Expect(k8sClient.Create(ctx, server)).To(Succeed())
		dbConfig := newDatabaseConfig()
		dbConfig.Namespace = ns
		dbConfig.Spec.ServerRef = server.Name
		Expect(k8sClient.Create(ctx, dbConfig)).To(Succeed())
		createSecret(ns, dbConfig.Spec.CredentialsSecretRef.Name, map[string]string{
			"username": "camunda", "password": "db-password",
		})
		cluster := newCluster(ns, createPlatformConfig(), dbConfig)
		cluster.Spec.Version = "8.10.13"
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonServerVersionUnknown),
			Equal("DatabaseServerConfig "+ns+"/"+server.Name+
				" has not reported the version of its server yet. Wait until it reports Ready"),
		)

		recordProbe(server, "15")
		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.10.13"))
	})

	It("runs an 8.9 cluster on a server that runs PostgreSQL 14", func() {
		ns := newNamespace()
		dbConfig, server := createDatabaseContract(ns)
		recordProbe(server, "14")
		cluster := newCluster(ns, createPlatformConfig(), dbConfig)
		createCluster(cluster)

		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":" + runningVersion))
	})
})

// The suite runs the SearchConfig controller with probeSearch, so a spec sets
// what the probe of a server answers in searchVersions.
var _ = Describe("CamundaCluster Elasticsearch floor", func() {
	// createProbedSearchConfig creates a SearchConfig in namespace whose probe
	// answers answer, a version or an error, and its credentials Secret.
	createProbedSearchConfig := func(namespace string, answer any) *v1.SearchConfig {
		GinkgoHelper()
		search := newSearchConfig(namespace)
		searchVersions.Store(client.ObjectKeyFromObject(search), answer)
		DeferCleanup(func() { searchVersions.Delete(client.ObjectKeyFromObject(search)) })
		Expect(k8sClient.Create(ctx, search)).To(Succeed())
		createSecret(namespace, search.Spec.CredentialsSecretRef.Name, map[string]string{
			"username": "camunda", "password": "es-password",
		})
		return search
	}

	It("refuses an 8.10 cluster on a server that runs Elasticsearch 9.2", func() {
		ns := newNamespace()
		search := createProbedSearchConfig(ns, "9.2.8")
		cluster := newCluster(ns, createPlatformConfig(), search)
		cluster.Spec.Version = "8.10.13"
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonUnsupportedVersion),
			Equal("Camunda 8.10 needs Elasticsearch 8.19 or later, or 9.4 or later: the server version is 9.2.8"),
		)
		Consistently(func(g Gomega) {
			zeebeKey := client.ObjectKey{Namespace: ns, Name: cluster.Name + "-zeebe"}
			g.Expect(k8sClient.Get(ctx, zeebeKey, &appsv1.StatefulSet{})).NotTo(Succeed())
		}, "2s", interval).Should(Succeed(), "a refused cluster applies nothing")
	})

	It("runs an 8.10 cluster on a server that runs Elasticsearch 9.4", func() {
		ns := newNamespace()
		search := createProbedSearchConfig(ns, "9.4.10")
		cluster := newCluster(ns, createPlatformConfig(), search)
		cluster.Spec.Version = "8.10.13"
		createCluster(cluster)

		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.10.13"))
	})

	It("runs an 8.9 cluster on a server that runs Elasticsearch 9.2", func() {
		ns := newNamespace()
		search := createProbedSearchConfig(ns, "9.2.8")
		cluster := newCluster(ns, createPlatformConfig(), search)
		cluster.Spec.Version = "8.9.31"
		createCluster(cluster)

		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.9.31"))
	})

	It("waits for the version of the server, and runs once the server reports it", func() {
		ns := newNamespace()
		search := createProbedSearchConfig(ns, errors.New("connection refused"))
		cluster := newCluster(ns, createPlatformConfig(), search)
		cluster.Spec.Version = "8.10.13"
		createCluster(cluster)

		expectReady(
			cluster, metav1.ConditionFalse,
			Equal(v1.ReasonServerVersionUnknown),
			Equal("SearchConfig "+ns+"/"+search.Name+
				" has not reported the version of its server yet. Wait until it reports Ready"),
		)

		By("letting the server answer, and changing the spec so that the controller probes it again")
		searchVersions.Store(client.ObjectKeyFromObject(search), "9.4.10")
		Eventually(func(g Gomega) {
			var latest v1.SearchConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(search), &latest)).To(Succeed())
			latest.Spec.NodeCount = new(int32(1))
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Expect(zeebeContainer(cluster).Image).To(HaveSuffix(":8.10.13"))
	})
})

// recordProbe writes the record of a probe of server that reached it on the
// endpoint and with the credentials of its spec, and read the major version
// major.
func recordProbe(server *v1.DatabaseServerConfig, major string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var latest v1.DatabaseServerConfig
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		ref := latest.Spec.AdminCredentialsSecretRef
		latest.Status.ServerVersion = major
		latest.Status.ProbedAt = new(metav1.Now())
		latest.Status.ProbedEndpoint = latest.Spec.Host + ":" + strconv.Itoa(int(latest.Spec.Port))
		latest.Status.ProbedSecretName = ref.Name
		latest.Status.ProbedSecretKeys = ref.UsernameKey + "/" + ref.PasswordKey
		g.Expect(k8sClient.Status().Update(ctx, &latest)).To(Succeed())
		g.Expect(latest.ProbedForCurrentSpec()).To(BeTrue())
	}, timeout, interval).Should(Succeed())
}

func TestStorageFloor(t *testing.T) {
	t.Parallel()

	// server is the floor of one kind of storage server, as the pre-check
	// applies it.
	type server struct {
		allows    func(facts camundaversion.Facts, version string) bool
		floorText func(facts camundaversion.Facts) string
	}

	engine, err := searchengine.For(v1.SearchEngineElasticsearch)
	require.NoError(t, err)
	elasticsearch := server{allows: engine.AllowsVersion, floorText: engine.FloorText}
	postgres := server{
		allows: func(facts camundaversion.Facts, version string) bool {
			return facts.PostgresMajor.AllowsVersion(version)
		},
		floorText: func(facts camundaversion.Facts) string {
			return fmt.Sprintf("PostgreSQL %d or later", facts.PostgresMajor)
		},
	}

	tests := []struct {
		name        string
		cluster     string
		storage     server
		server      string
		wantMessage string
	}{
		{
			name: "8.10 on PostgreSQL 14", cluster: "8.10.13", storage: postgres, server: "14",
			wantMessage: "Camunda 8.10 needs PostgreSQL 15 or later: the server version is 14",
		},
		{name: "8.10 on PostgreSQL 15", cluster: "8.10.13", storage: postgres, server: "15"},
		{name: "8.9 on PostgreSQL 14", cluster: "8.9.31", storage: postgres, server: "14"},
		{
			name: "8.9 on PostgreSQL 13", cluster: "8.9.31", storage: postgres, server: "13",
			wantMessage: "Camunda 8.9 needs PostgreSQL 14 or later: the server version is 13",
		},
		{
			name: "a PostgreSQL version that is not a number", cluster: "8.9.31", storage: postgres,
			server:      "latest",
			wantMessage: "Camunda 8.9 needs PostgreSQL 14 or later: the server version is latest",
		},
		{
			name: "8.10 on Elasticsearch 9.2", cluster: "8.10.13", storage: elasticsearch, server: "9.2.8",
			wantMessage: "Camunda 8.10 needs Elasticsearch 8.19 or later, or 9.4 or later: the server version is 9.2.8",
		},
		{name: "8.10 on Elasticsearch 9.4", cluster: "8.10.13", storage: elasticsearch, server: "9.4.0"},
		{name: "8.10 on Elasticsearch 8.19", cluster: "8.10.13", storage: elasticsearch, server: "8.19.26"},
		{name: "8.9 on Elasticsearch 9.2", cluster: "8.9.31", storage: elasticsearch, server: "9.2.8"},
		{
			name: "8.9 on Elasticsearch 8.18", cluster: "8.9.31", storage: elasticsearch, server: "8.18.3",
			wantMessage: "Camunda 8.9 needs Elasticsearch 8.19 or later, or 9.2 or later: the server version is 8.18.3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			minor, facts, ok := floorFacts(tt.cluster)
			require.True(t, ok)
			if tt.wantMessage == "" {
				assert.True(t, tt.storage.allows(facts, tt.server))
				return
			}

			require.False(t, tt.storage.allows(facts, tt.server))
			failure := belowFloor(minor, tt.storage.floorText(facts), tt.server)
			require.NotNil(t, failure)
			assert.Equal(t, v1.ReasonUnsupportedVersion, failure.Reason)
			assert.Equal(t, tt.wantMessage, failure.Message)
		})
	}
}

// A cluster version with no floor passes every server: one that does not
// parse, and one whose minor the operator does not support.
func TestFloorFactsOfAVersionWithNoFloor(t *testing.T) {
	t.Parallel()

	for _, version := range []string{"latest", "7.0.0"} {
		_, _, ok := floorFacts(version)
		assert.False(t, ok, version)
	}
}
