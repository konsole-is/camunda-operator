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
	"context"
	"encoding/base64"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/manager"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
)

func TestGenerate(t *testing.T) {
	sc, err := readScenario("testdata/one-broker/scenario.yaml")
	require.NoError(t, err)

	first, err := generate(t.Context(), sc)
	require.NoError(t, err, "the base state is a cluster that waits out its grace period, and must settle")
	second, err := generate(t.Context(), sc)
	require.NoError(t, err)

	t.Run("writes the same bytes on a second run", func(t *testing.T) {
		require.ElementsMatch(t, slices.Collect(maps.Keys(first)), slices.Collect(maps.Keys(second)))
		for name := range first {
			a, err := encode(first[name])
			require.NoError(t, err)
			b, err := encode(second[name])
			require.NoError(t, err)
			assert.Equal(t, string(a), string(b), name)
		}
	})

	t.Run("shows the workload step on the StatefulSet and on the cluster", func(t *testing.T) {
		sts := find(t, first[objectsFile], "StatefulSet", "team-b", "orders-zeebe")
		ready, _, _ := unstructured.NestedInt64(sts.Object, "status", "readyReplicas")
		assert.Equal(t, int64(1), ready)

		cluster := find(t, first[objectsFile], "CamundaCluster", "team-b", "orders")
		zeebe := condition(t, cluster, "ZeebeReady")
		assert.Equal(t, "False", zeebe["status"])
		assert.Contains(t, zeebe["message"], "1/3 ready")
		assert.Equal(t, "False", condition(t, cluster, "Ready")["status"])
	})

	t.Run("shows the named state after its step", func(t *testing.T) {
		objs := first["brokers-ready.yaml"]
		sts := find(t, objs, "StatefulSet", "team-b", "orders-zeebe")
		ready, _, _ := unstructured.NestedInt64(sts.Object, "status", "readyReplicas")
		assert.Equal(t, int64(3), ready)

		readyCond := condition(t, find(t, objs, "CamundaCluster", "team-b", "orders"), "Ready")
		assert.Equal(t, "True", readyCond["status"])
		assert.Equal(t, "Healthy", readyCond["reason"])
	})

	t.Run("applies the objects of thenApply after the objects of apply settled", func(t *testing.T) {
		objs := first["a-second-cluster-waits.yaml"]

		refunds := condition(t, find(t, objs, "CamundaCluster", "team-b", "refunds"), "Ready")
		assert.NotEqual(t, v1.ReasonStorageAlreadyAttached, refunds["reason"])

		audit := condition(t, find(t, objs, "CamundaCluster", "team-b", "audit"), "Ready")
		assert.Equal(
			t,
			v1.ReasonStorageAlreadyAttached,
			audit["reason"],
			"refunds took the backend before audit existed",
		)
		assert.Contains(t, audit["message"], "refunds")
	})

	t.Run("shows the overlay in every state, written by the overlay manager", func(t *testing.T) {
		for _, name := range []string{objectsFile, "brokers-ready.yaml"} {
			cluster := find(t, first[name], "CamundaCluster", "team-b", "orders")
			rotation, _, _ := unstructured.NestedString(cluster.Object, "status", "adminPassword", "rotation")
			assert.Equal(t, "2026-01", rotation, name)
			assert.Contains(t, managers(cluster), overlayManager, name)
		}
	})

	t.Run("writes the seed overlay before the reconcilers read it", func(t *testing.T) {
		server := find(t, first[objectsFile], "DatabaseServerConfig", "team-b", "pg")
		version, _, _ := unstructured.NestedString(server.Object, "status", "serverVersion")
		assert.Equal(t, "17", version, "a failed probe keeps the record of the earlier one")
		assert.Contains(t, managers(server), overlayManager)
		assert.Equal(t, "False", condition(t, server, "Ready")["status"], "the reconciler probed the server")
	})

	t.Run("names the field managers of the reconcilers", func(t *testing.T) {
		clusterUID := scenarioUID("CamundaCluster", "team-b", "orders")
		sts := find(t, first[objectsFile], "StatefulSet", "team-b", "orders-zeebe")
		assert.Contains(t, managers(sts), "CamundaCluster/"+components.ComponentZeebe+"/"+clusterUID)
		assert.Contains(t, managers(sts), kubeControllerManager)

		cluster := find(t, first[objectsFile], "CamundaCluster", "team-b", "orders")
		assert.Contains(t, managers(cluster), seedManager)
		assert.Contains(t, managers(cluster), deployedManager, "a status write names no field manager")
	})

	t.Run("writes one value for every key of a Secret", func(t *testing.T) {
		for _, obj := range first[objectsFile] {
			if obj.GetKind() != "Secret" {
				continue
			}
			data, _, _ := unstructured.NestedStringMap(obj.Object, "data")
			for key, value := range data {
				assert.Equal(t, base64.StdEncoding.EncodeToString([]byte(secretValue)), value, describe(&obj)+" "+key)
			}
		}
	})

	t.Run("keeps the Events of the objects of the scenario", func(t *testing.T) {
		var events int
		for _, obj := range first[objectsFile] {
			if isEvent(&obj) {
				events++
			}
		}
		assert.Positive(t, events)
	})
}

func TestGenerateRefusesAFieldThatTheSchemaDoesNotHold(t *testing.T) {
	t.Run("in the seed", func(t *testing.T) {
		sc, err := readScenario("testdata/one-broker/scenario.yaml")
		require.NoError(t, err)
		cluster := sc.Seed[len(sc.Seed)-1]
		cluster["spec"].(map[string]any)["zeebe"].(map[string]any)["replicaz"] = 3

		_, err = generate(t.Context(), sc)
		assert.ErrorContains(t, err, "replicaz")
	})

	t.Run("in an overlay", func(t *testing.T) {
		sc, err := readScenario("testdata/one-broker/scenario.yaml")
		require.NoError(t, err)
		sc.Overlays[0].Status = map[string]any{"adminPassword": map[string]any{"rotatoin": "2026-01"}}

		_, err = generate(t.Context(), sc)
		assert.ErrorContains(t, err, "rotatoin")
	})
}

func TestApplyOverlaysNamesAMissingObject(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, manager.AddToScheme(s))
	c := fake.NewClientBuilder().WithScheme(s).Build()

	err := applyOverlays(context.Background(), c, []overlay{{
		Reason: "test",
		Object: objectRef{
			APIVersion: "core.camunda.io/v1",
			Kind:       "CamundaCluster",
			Namespace:  "team-b",
			Name:       "missing",
		},
		Status: map[string]any{"adminPassword": map[string]any{"rotation": "2026-01"}},
	}})
	assert.EqualError(t, err, "overlay names CamundaCluster team-b/missing, which does not exist")
}

// condition returns the condition of obj with type conditionType, and fails
// the test when obj has none.
func condition(t *testing.T, obj unstructured.Unstructured, conditionType string) map[string]any {
	t.Helper()

	conditions, _, _ := unstructured.NestedSlice(obj.Object, "status", "conditions")
	for _, c := range conditions {
		if m, ok := c.(map[string]any); ok && m["type"] == conditionType {
			return m
		}
	}
	require.Failf(t, "condition not found", "%s has no condition %s", describe(&obj), conditionType)
	return nil
}

// managers returns the field managers of obj.
func managers(obj unstructured.Unstructured) []string {
	names := make([]string, 0, len(obj.GetManagedFields()))
	for _, f := range obj.GetManagedFields() {
		names = append(names, f.Manager)
	}
	return names
}
