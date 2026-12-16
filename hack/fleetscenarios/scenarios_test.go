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

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

// scenariosDir holds the checked-in page scenarios.
const scenariosDir = "../../fleet-manager/e2e/scenarios"

// readOutput decodes a generated file of a checked-in scenario.
func readOutput(t *testing.T, scenarioName, file string) []unstructured.Unstructured {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(scenariosDir, scenarioName, file))
	require.NoError(t, err)

	docs := strings.Split(string(data), "\n---\n")[1:]
	objs := make([]unstructured.Unstructured, 0, len(docs))
	for _, doc := range docs {
		var obj map[string]any
		require.NoError(t, yaml.Unmarshal([]byte(doc), &obj))
		objs = append(objs, unstructured.Unstructured{Object: obj})
	}
	return objs
}

func TestTheReadyScenarioHoldsAHealthyCluster(t *testing.T) {
	objs := readOutput(t, "cluster-ready", objectsFile)
	ready := condition(t, find(t, objs, "CamundaCluster", "team-a", "camundacluster-sample"), "Ready")
	assert.Equal(t, "True", ready["status"])
	assert.Equal(t, "Healthy", ready["reason"])
}

func TestTheOneBrokerScenarioHoldsOneReadyBroker(t *testing.T) {
	objs := readOutput(t, "cluster-one-broker-ready", objectsFile)

	sts := find(t, objs, "StatefulSet", "team-a", "camundacluster-sample-zeebe")
	ready, _, _ := unstructured.NestedFieldNoCopy(sts.Object, "status", "readyReplicas")
	assert.EqualValues(t, 1, ready)

	cluster := find(t, objs, "CamundaCluster", "team-a", "camundacluster-sample")
	zeebe := condition(t, cluster, "ZeebeReady")
	assert.Equal(t, "False", zeebe["status"])
	assert.Contains(t, zeebe["message"], "1/5 ready")
	assert.Equal(t, "False", condition(t, cluster, "Ready")["status"])
}

func TestThePlaneScenarioStartsOptimizeOnAClusterThatHoldsItsBackend(t *testing.T) {
	objs := readOutput(t, "plane-ready", "serves-a-cluster.yaml")

	for _, obj := range objs {
		if !isEvent(&obj) {
			continue
		}
		kind, _, _ := unstructured.NestedString(obj.Object, "regarding", "kind")
		if kind != "CamundaOptimize" {
			continue
		}
		reason, _, _ := unstructured.NestedString(obj.Object, "reason")
		assert.NotContains(
			t,
			[]string{"StorageClaimAwaited", "StorageClaimHeld", "ClusterResumed", "UpdatedDeployment"},
			reason,
			"the cluster held its backend before the Optimize existed, so the Optimize never waited for it",
		)
	}
}

func TestTheWaitingClaimScenarioHoldsTheClaimAndNoCluster(t *testing.T) {
	objs := readOutput(t, "claim-waiting", objectsFile)

	claim := find(t, objs, "CamundaClusterClaim", "team-orders", "orders")
	assert.Equal(t, "False", condition(t, claim, "RequestsReady")["status"])

	for _, obj := range objs {
		assert.NotEqual(t, "CamundaCluster", obj.GetKind(), "the claim waits for its storage, so it makes no cluster")
	}
}

func TestTheStorageReadyStateHoldsTheClusterOfTheClaim(t *testing.T) {
	objs := readOutput(t, "claim-waiting", "storage-ready.yaml")
	find(t, objs, "CamundaCluster", "team-orders", "orders")
}

func TestTheRDBMSBackupsScenarioHoldsAServerThatTheAdminRollsBack(t *testing.T) {
	objs := readOutput(t, "cluster-rdbms-backups", objectsFile)

	find(t, objs, "CamundaCluster", "team-a", "camundacluster-sample")
	find(t, objs, "Database", "team-a", "camundacluster-sample-db")
	server := find(t, objs, "DatabaseServerConfig", "team-a", "postgres")
	recovery, _, err := unstructured.NestedString(server.Object, "spec", "pitr", "recovery")
	require.NoError(t, err)
	assert.Equal(t, "external", recovery)
}

func TestTheSearchClassesScenarioHoldsARefusedClassAndARefusedServer(t *testing.T) {
	objs := readOutput(t, "search-classes", objectsFile)

	class := find(t, objs, "SearchServerClass", "", "eck-large")
	assert.Equal(t, "InvalidSizes", condition(t, class, "Accepted")["reason"])

	server := find(t, objs, "SearchServer", "team-a", "orders-search")
	assert.Equal(t, "SizeFormMissing", condition(t, server, "Ready")["reason"])
}
