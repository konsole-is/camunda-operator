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
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// HubPhase is the step of the move from Web Modeler to Hub that the Hub
// component renders.
type HubPhase int

// The steps of the move from Web Modeler to Hub, as the render follows them.
const (
	// HubPhaseNormal renders Hub as the spec asks.
	HubPhaseNormal HubPhase = iota
	// HubPhaseQuiesce renders no Hub workload. The pairing Secret and the
	// Services stay.
	HubPhaseQuiesce
	// HubPhaseMigrate renders one Hub restapi pod without a liveness or a
	// startup probe, which no Service selects, and no websockets pod.
	HubPhaseMigrate
)

// hubBackupConfirmed is the value of HubMigrationBackupAnnotation that
// confirms the backup.
const hubBackupConfirmed = "true"

// HubMigration is the step of the move from Web Modeler to Hub that one
// reconcile takes.
type HubMigration struct {
	// Phase is the step that Hub renders.
	Phase HubPhase
	// Reason and Message report the step on HubReady, with the status False.
	// Both are empty when the Hub component reports its own condition.
	Reason, Message string
	// Record is the value of status.hub.migration for a plane with spec.hub,
	// once the Hub component reconciled without an error.
	Record v1.HubMigrationPhase
	// Polls reports that the step waits on a pod. No watch reports a change
	// of these pods, so the caller comes back on its own.
	Polls bool
}

// DecideHubMigration returns the step of the move from Web Modeler to Hub for
// mc. webModeler holds the pods of the Web Modeler restapi process, and
// migration the Hub pods that migrate the database. Both are read only while
// HubMigrationPending reports true, and nil is fine otherwise.
//
// The move waits at Quiesce until HubMigrationBackupAnnotation is "true" and
// no Web Modeler restapi pod is left. It then migrates until a migration pod
// is ready, and stays there when a pod fails: the operator never rolls back.
// A move that reached Migrate does not go back to Quiesce when the annotation
// goes.
func DecideHubMigration(mc *v1.CamundaManagementCluster, webModeler, migration []corev1.Pod) HubMigration {
	if !HubMigrationPending(mc) {
		return HubMigration{Phase: HubPhaseNormal, Record: settledHubRecord(mc)}
	}

	database := mc.Spec.Hub.DatabaseConfigRef
	if mc.Status.Hub.Migration != v1.HubMigrationMigrating {
		if mc.Annotations[HubMigrationBackupAnnotation] != hubBackupConfirmed {
			return HubMigration{
				Phase:  HubPhaseQuiesce,
				Reason: v1.ReasonAwaitingBackup,
				Message: fmt.Sprintf(
					"Web Modeler is stopped. Back up the database of DatabaseConfig %s, then set the "+
						"annotation %s: %q on this CamundaManagementCluster. Hub then migrates the Web "+
						"Modeler data in that database, and the migration cannot be undone",
					database, HubMigrationBackupAnnotation, hubBackupConfirmed,
				),
				Record: v1.HubMigrationQuiesced,
			}
		}
		if left := runningPods(webModeler); len(left) > 0 {
			return HubMigration{
				Phase:  HubPhaseQuiesce,
				Reason: v1.ReasonMigrating,
				Message: fmt.Sprintf(
					"Hub starts the migration of the database of DatabaseConfig %s when no Web Modeler "+
						"pod is left. Pods left: %s",
					database, strings.Join(left, ", "),
				),
				Record: v1.HubMigrationQuiesced,
				Polls:  true,
			}
		}
	}

	if anyReady(migration) {
		return HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}
	}

	message := fmt.Sprintf(
		"One Hub pod migrates the Web Modeler data in the database of DatabaseConfig %s. Hub serves "+
			"when that pod is ready",
		database,
	)
	if failure := migrationFailure(migration); failure != "" {
		message = fmt.Sprintf(
			"The Hub pod that migrates the database of DatabaseConfig %s failed: %s. The operator does "+
				"not roll back. Read the log of the pod, and correct the cause or restore the database "+
				"from your backup",
			database, failure,
		)
	}

	return HubMigration{
		Phase:   HubPhaseMigrate,
		Reason:  v1.ReasonMigrating,
		Message: message,
		Record:  v1.HubMigrationMigrating,
		Polls:   true,
	}
}

// HubMigrationPending reports whether spec.hub of mc names the database that
// Web Modeler ran on last, and the migration of that database has not
// completed. Only then does the move wait for a backup or read a pod.
func HubMigrationPending(mc *v1.CamundaManagementCluster) bool {
	hub, status := mc.Spec.Hub, mc.Status.Hub
	if hub == nil || status == nil || status.Migration == v1.HubMigrationCompleted {
		return false
	}

	return status.WebModelerDatabase != "" && status.WebModelerDatabase == hub.DatabaseConfigRef
}

// settledHubRecord returns status.hub.migration for a plane that does not wait
// on the move. A Hub on a plane that never ran Web Modeler has nothing to
// migrate. A Hub on another database than the one that Web Modeler ran on
// keeps the record empty, so that a later move to the Web Modeler database
// waits for a backup too.
func settledHubRecord(mc *v1.CamundaManagementCluster) v1.HubMigrationPhase {
	status := mc.Status.Hub
	if status == nil || status.WebModelerDatabase == "" || status.Migration == v1.HubMigrationCompleted {
		return v1.HubMigrationCompleted
	}

	return ""
}

// runningPods returns the names of the pods that can still write: every pod
// whose containers have not finished for good, terminating pods included.
func runningPods(pods []corev1.Pod) []string {
	var names []string
	for i := range pods {
		if !podDone(&pods[i]) {
			names = append(names, pods[i].Name)
		}
	}

	return names
}

// anyReady reports whether one of pods is ready and not terminating.
func anyReady(pods []corev1.Pod) bool {
	for i := range pods {
		if pods[i].DeletionTimestamp == nil && podReady(&pods[i]) {
			return true
		}
	}

	return false
}

// migrationFailure describes the restapi container of the first pod of pods
// that failed, or returns empty while none did. A container failed when it
// restarted after a run that ended, or when it waits for a reason other than
// its first start.
func migrationFailure(pods []corev1.Pod) string {
	for i := range pods {
		for _, status := range pods[i].Status.ContainerStatuses {
			if status.Name != restapiContainer {
				continue
			}
			if ended := status.LastTerminationState.Terminated; status.RestartCount > 0 && ended != nil {
				return strings.TrimSpace(fmt.Sprintf(
					"pod %s restarted %d times, and its last run ended with exit code %d (%s) %s",
					pods[i].Name, status.RestartCount, ended.ExitCode, ended.Reason, ended.Message,
				))
			}
			if waiting := status.State.Waiting; waiting != nil && !startingReasons[waiting.Reason] {
				return strings.TrimSpace(
					fmt.Sprintf("pod %s waits: %s %s", pods[i].Name, waiting.Reason, waiting.Message),
				)
			}
		}
	}

	return ""
}

// startingReasons are the waiting reasons of a container that has not
// started yet and has not failed either.
var startingReasons = map[string]bool{
	"":                  true,
	"ContainerCreating": true,
	"PodInitializing":   true,
}

// SetHubStatus records the move from Web Modeler to Hub in status.hub of mc.
// step is the step that this reconcile took. webModelerApplied and hubApplied
// report whether the Web Modeler and the Hub component reconciled without an
// error. A record advances only after the component that it describes
// reconciled, so that it never names a workload that the API server refused.
//
// While spec.webModeler is set, the record names its database and holds no
// move. A plane without spec.hub and spec.webModeler drops a move that had
// not completed, so that a later move waits for a backup again.
func SetHubStatus(mc *v1.CamundaManagementCluster, step HubMigration, webModelerApplied, hubApplied bool) {
	var record v1.HubStatus
	if mc.Status.Hub != nil {
		record = *mc.Status.Hub
	}

	switch {
	case mc.Spec.WebModeler != nil:
		if webModelerApplied {
			record = v1.HubStatus{WebModelerDatabase: mc.Spec.WebModeler.DatabaseConfigRef}
		}
	case mc.Spec.Hub != nil:
		if hubApplied {
			record.Migration = step.Record
		}
	default:
		if hubApplied && record.Migration != v1.HubMigrationCompleted {
			record.Migration = ""
		}
	}

	if record == (v1.HubStatus{}) {
		mc.Status.Hub = nil
		return
	}
	mc.Status.Hub = &record
}
