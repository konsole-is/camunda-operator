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

package camundamanagementcluster

import (
	"encoding/json"
	"slices"
	"strconv"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The settings that make one orchestration cluster report to Console. Camunda
// 8.9 reads them under camunda.console.ping. Only Console runs on an 8.9 plane,
// and a plane serves no cluster of a newer minor, so these are the only
// settings that the operator writes.
//
// Console ping configuration:
// https://docs.camunda.io/docs/self-managed/components/orchestration-cluster/zeebe/configuration/broker-config/
const (
	consolePingEnvEnabled     = "CAMUNDA_CONSOLE_PING_ENABLED"
	consolePingEnvEndpoint    = "CAMUNDA_CONSOLE_PING_ENDPOINT"
	consolePingEnvClusterName = "CAMUNDA_CONSOLE_PING_CLUSTERNAME"
	consolePingEnvPingPeriod  = "CAMUNDA_CONSOLE_PING_PINGPERIOD"
)

// legacyHubPingEnvEndpoint is the endpoint of the ping that older releases of
// the operator wrote on an 8.10 cluster. PingsConsole matches it, so that the
// withdrawal removes those entries too.
const legacyHubPingEnvEndpoint = "CAMUNDA_HUB_PING_ENDPOINT"

// The literal values of the ping.
const (
	// pingPeriod is how often a cluster reports. After a restart of Console,
	// a cluster is missing from it until its next ping.
	pingPeriod = "1m"
	// pingEnabled turns the ping on.
	pingEnabled = "true"
)

// PingCollision is an entry of spec.extraEnv that holds a ping setting with
// valueFrom.
type PingCollision struct {
	// Index is where the entry sits in spec.extraEnv of the cluster given to
	// PingCollisions.
	Index int
	// Name is the ping setting that the entry holds.
	Name string
	// Managers are the field managers that own valueFrom, sorted, and empty
	// when no entry of metadata.managedFields claims that field. More than
	// one manager owns it when each applied the same value.
	Managers []string
}

// PingEnv returns the environment entries that make the orchestration cluster
// clusterName report to the Console at consoleURL.
func PingEnv(consoleURL, clusterName string) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: consolePingEnvEnabled, Value: pingEnabled},
		{Name: consolePingEnvEndpoint, Value: consoleURL},
		{Name: consolePingEnvClusterName, Value: clusterName},
		{Name: consolePingEnvPingPeriod, Value: pingPeriod},
	}
}

// PingsConsole reports whether env points an orchestration cluster at the
// Console at consoleURL, under the Console settings or under the Hub settings
// of an older release. The controller withdraws the ping from a cluster it no
// longer serves, and the endpoint is what tells the entries of one management
// plane from those of another.
func PingsConsole(env []corev1.EnvVar, consoleURL string) bool {
	for _, e := range env {
		if e.Name != consolePingEnvEndpoint && e.Name != legacyHubPingEnvEndpoint {
			continue
		}
		if e.Value == consoleURL {
			return true
		}
	}

	return false
}

// PingCollisions returns the entries of spec.extraEnv that set valueFrom
// under a name that PingEnv writes, from the last of the list to the first,
// each with every field manager that owns its valueFrom.
func PingCollisions(cluster *v1.CamundaCluster) []PingCollision {
	// Server-side apply merges per field inside one entry, so the value the
	// management plane applies would join the valueFrom of another manager,
	// and the API server refuses that pair. Such an entry has to go before
	// the apply. The order from the end keeps the index of every entry that
	// a caller removing them has not reached yet.
	var collisions []PingCollision
	for i, entry := range slices.Backward(cluster.Spec.ExtraEnv) {
		if entry.ValueFrom == nil || !isPingSetting(entry.Name) {
			continue
		}
		collisions = append(collisions, PingCollision{
			Index:    i,
			Name:     entry.Name,
			Managers: valueFromManagers(cluster.ManagedFields, entry.Name),
		})
	}

	return collisions
}

// isPingSetting reports whether name is one of the four settings of the ping.
func isPingSetting(name string) bool {
	switch name {
	case consolePingEnvEnabled, consolePingEnvEndpoint, consolePingEnvClusterName, consolePingEnvPingPeriod:
		return true
	}

	return false
}

// valueFromManagers returns the field managers that own valueFrom of the
// spec.extraEnv entry name, sorted.
func valueFromManagers(fields []metav1.ManagedFieldsEntry, name string) []string {
	// The API server keys a merged list entry by its key fields, as JSON. An
	// env name is a C identifier, which strconv.Quote and JSON quote alike.
	key := `k:{"name":` + strconv.Quote(name) + `}`

	var managers []string
	for _, entry := range fields {
		if entry.Subresource != "" {
			continue
		}
		var owned map[string]any
		if err := json.Unmarshal(entry.FieldsV1.GetRawBytes(), &owned); err != nil {
			continue
		}
		for _, step := range []string{"f:spec", "f:extraEnv", key} {
			owned, _ = owned[step].(map[string]any)
		}
		if _, ok := owned["f:valueFrom"]; ok {
			managers = append(managers, entry.Manager)
		}
	}
	// One manager can hold an Apply record and an Update record that both
	// claim the field, so the sorted list is compacted.
	slices.Sort(managers)

	return slices.Compact(managers)
}
