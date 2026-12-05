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
	"strconv"
	"strings"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	appsv1 "k8s.io/api/apps/v1"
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
	// startup probe and without the cluster list, which no Service selects,
	// and no websockets pod.
	HubPhaseMigrate
)

// hubBackupConfirmed is the value of HubMigrationBackupAnnotation that
// confirms the backup.
const hubBackupConfirmed = "true"

// datasourceScheme starts the JDBC URL that Web Modeler and Hub read their
// database from. A DatabaseAddress is that URL without it.
const datasourceScheme = "jdbc:postgresql://"

// HubObservation is what the controller read of the workloads that the move
// from Web Modeler to Hub waits on.
type HubObservation struct {
	// WebModeler names what can still run Web Modeler, as WebModelerWriters
	// returns it.
	WebModeler []string
	// HubPods are the pods of the Hub restapi process. They are read only
	// while HubMigrationPending reports true.
	HubPods []corev1.Pod
}

// HubMigration is the step of the move from Web Modeler to Hub that one
// reconcile takes.
type HubMigration struct {
	// Phase is the step that Hub renders.
	Phase HubPhase
	// Reason and Message report the step on HubReady, with the status False.
	// Both are empty when the Hub component reports its own condition.
	Reason, Message string
	// Record is the value of status.hub.migration for a plane with spec.hub,
	// once the Hub component reconciled without an error. A step to
	// HubPhaseMigrate needs the record Migrating before Hub applies.
	Record v1.HubMigrationPhase
	// Polls reports that the step waits on a workload. No watch reports a
	// change of it, so the caller comes back on its own.
	Polls bool
}

// DecideHubMigration returns the step of the move from Web Modeler to Hub for
// mc, with the resolved databases of mc and what the controller read.
//
// Hub runs no workload while anything of Web Modeler can still run, whatever
// status.hub says. A Hub on the database of Web Modeler then waits for
// HubMigrationBackupAnnotation, migrates until a Hub restapi pod is ready,
// and stays at Migrate when a pod fails: the operator never rolls back. A move
// that reached Migrate does not go back when the annotation goes. A suspended
// plane does not start a migration, and the step reports nothing on it.
func DecideHubMigration(mc *v1.CamundaManagementCluster, databases Databases, seen HubObservation) HubMigration {
	if mc.Spec.Hub == nil {
		return HubMigration{}
	}

	recorded := recordedMigration(mc)
	suspended := mc.Spec.Suspend
	if len(seen.WebModeler) > 0 {
		step := HubMigration{Phase: HubPhaseQuiesce, Record: recorded}
		if HubMigrationPending(mc, databases.Hub) && recorded != v1.HubMigrationMigrating {
			step.Record = v1.HubMigrationQuiesced
		}
		if !suspended {
			step.Reason = string(component.PrerequisiteNotMet)
			step.Message = fmt.Sprintf(
				"Hub waits until Web Modeler is gone, and asks for a backup of its database only then. Left: %s",
				strings.Join(seen.WebModeler, ", "),
			)
			step.Polls = true
		}

		return step
	}

	if !HubMigrationPending(mc, databases.Hub) {
		return HubMigration{Phase: HubPhaseNormal, Record: settledHubRecord(mc)}
	}

	database := mc.Spec.Hub.DatabaseConfigRef
	if recorded != v1.HubMigrationMigrating {
		if suspended {
			return HubMigration{Phase: HubPhaseQuiesce, Record: v1.HubMigrationQuiesced}
		}
		if mc.Annotations[HubMigrationBackupAnnotation] != hubBackupConfirmed {
			return HubMigration{
				Phase:  HubPhaseQuiesce,
				Reason: v1.ReasonAwaitingBackup,
				Message: fmt.Sprintf(
					"Web Modeler is gone. Back up the database of DatabaseConfig %s, then set the "+
						"annotation %s: %q on this CamundaManagementCluster. Hub then migrates the Web "+
						"Modeler data in that database, and the migration cannot be undone",
					database, HubMigrationBackupAnnotation, hubBackupConfirmed,
				),
				Record: v1.HubMigrationQuiesced,
			}
		}
	}

	// A record of Migrating can outlive the render of the migration when the
	// write of Completed was lost, so any ready Hub pod shows that it is done.
	if anyReady(seen.HubPods) {
		return HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}
	}
	if suspended {
		return HubMigration{Phase: HubPhaseMigrate, Record: v1.HubMigrationMigrating}
	}

	message := fmt.Sprintf(
		"One Hub pod migrates the Web Modeler data in the database of DatabaseConfig %s. Hub serves "+
			"when that pod is ready",
		database,
	)
	if failure := migrationFailure(seen.HubPods); failure != "" {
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
// Web Modeler ran on last, by the name of its DatabaseConfig or by its
// address, and the migration of that database has not completed. hub is the
// resolved database of spec.hub, nil while it is not resolved.
func HubMigrationPending(mc *v1.CamundaManagementCluster, hub *Database) bool {
	status := mc.Status.Hub
	if mc.Spec.Hub == nil || status == nil || status.Migration == v1.HubMigrationCompleted {
		return false
	}

	sameName := status.WebModelerDatabase != "" && status.WebModelerDatabase == mc.Spec.Hub.DatabaseConfigRef
	sameAddress := status.WebModelerDatabaseAddress != "" && status.WebModelerDatabaseAddress == DatabaseAddress(hub)

	return sameName || sameAddress
}

// recordedMigration returns status.hub.migration of mc.
func recordedMigration(mc *v1.CamundaManagementCluster) v1.HubMigrationPhase {
	if mc.Status.Hub == nil {
		return ""
	}

	return mc.Status.Hub.Migration
}

// settledHubRecord returns status.hub.migration for a plane that does not wait
// on the move. A plane that never ran Web Modeler has nothing to migrate. A
// Hub on another database than the one that Web Modeler ran on keeps the
// record empty, so that a later move to the Web Modeler database waits for a
// backup too.
func settledHubRecord(mc *v1.CamundaManagementCluster) v1.HubMigrationPhase {
	status := mc.Status.Hub
	if status == nil || status.Migration == v1.HubMigrationCompleted ||
		(status.WebModelerDatabase == "" && status.WebModelerDatabaseAddress == "") {
		return v1.HubMigrationCompleted
	}

	return ""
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

// WebModelerWriters names what can still run a Web Modeler restapi process:
// the restapi Deployment when it exists, each of its ReplicaSets, and each pod
// that has not finished for good, terminating pods included. A ReplicaSet
// can start a pod after the pods were read, so the move waits for it too.
func WebModelerWriters(
	restapi *appsv1.Deployment,
	sets []appsv1.ReplicaSet,
	pods []corev1.Pod,
) []string {
	var names []string
	if restapi != nil {
		names = append(names, "Deployment "+restapi.Name)
	}
	for i := range sets {
		names = append(names, "ReplicaSet "+sets[i].Name)
	}
	for i := range pods {
		if !podDone(&pods[i]) {
			names = append(names, "Pod "+pods[i].Name)
		}
	}

	return names
}

// DatabaseAddress returns "<host>:<port>/<database>" of db, the address that
// two DatabaseConfigs of one database share. It is empty for a nil db.
func DatabaseAddress(db *Database) string {
	if db == nil {
		return ""
	}

	return db.Host + ":" + strconv.Itoa(int(db.Port)) + "/" + db.Name
}

// SetWebModelerDatabase records in status.hub of mc the database that Web
// Modeler runs on, before Web Modeler applies, and reports whether the record
// changed. The caller writes a changed record at once: Hub must find it even
// when Web Modeler never applies without an error.
//
// While spec.webModeler is set, the record names its database and holds no
// move. A plane with spec.hub and no record of Web Modeler takes the address
// of restapi, a Web Modeler restapi Deployment that still exists: a Web
// Modeler that ran before the operator kept a record. Its address comes from
// the datasource of the Deployment, or is the database of Hub when the
// Deployment names none, so that Hub waits for a backup rather than migrating
// a database that nobody backed up.
func SetWebModelerDatabase(
	mc *v1.CamundaManagementCluster,
	databases Databases,
	restapi *appsv1.Deployment,
) bool {
	var record v1.HubStatus
	if mc.Status.Hub != nil {
		record = *mc.Status.Hub
	}
	before := record

	switch {
	case mc.Spec.WebModeler != nil && databases.WebModeler != nil:
		record = v1.HubStatus{
			WebModelerDatabase:        mc.Spec.WebModeler.DatabaseConfigRef,
			WebModelerDatabaseAddress: DatabaseAddress(databases.WebModeler),
		}
	case mc.Spec.Hub != nil && restapi != nil && record.WebModelerDatabase == "" &&
		record.WebModelerDatabaseAddress == "":
		record.WebModelerDatabaseAddress = deploymentAddress(restapi)
		if record.WebModelerDatabaseAddress == "" {
			record.WebModelerDatabaseAddress = DatabaseAddress(databases.Hub)
		}
	}

	if record == before {
		return false
	}
	mc.Status.Hub = &record

	return true
}

// deploymentAddress returns the DatabaseAddress that the restapi container of
// restapi reads, or empty when it reads none as a plain value.
func deploymentAddress(restapi *appsv1.Deployment) string {
	for _, container := range restapi.Spec.Template.Spec.Containers {
		if container.Name != restapiContainer {
			continue
		}
		for _, env := range container.Env {
			if env.Name == envDatasourceURL && strings.HasPrefix(env.Value, datasourceScheme) {
				return strings.TrimPrefix(env.Value, datasourceScheme)
			}
		}
	}

	return ""
}

// SetHubStatus records in status.hub of mc the step that this reconcile took,
// once the Hub component reconciled without an error, which hubApplied
// reports. A plane without spec.hub and spec.webModeler drops a move that had
// not completed, so that a later move waits for a backup again.
func SetHubStatus(mc *v1.CamundaManagementCluster, step HubMigration, hubApplied bool) {
	if !hubApplied || mc.Spec.WebModeler != nil {
		return
	}

	var record v1.HubStatus
	if mc.Status.Hub != nil {
		record = *mc.Status.Hub
	}
	switch {
	case mc.Spec.Hub != nil:
		record.Migration = step.Record
	case record.Migration != v1.HubMigrationCompleted:
		record.Migration = ""
	}

	if record == (v1.HubStatus{}) {
		mc.Status.Hub = nil
		return
	}
	mc.Status.Hub = &record
}

// SpentHubBackup reports whether mc carries HubMigrationBackupAnnotation and
// no move waits for it: the move completed, the spec runs Web Modeler again,
// or Hub left the database of Web Modeler. hub is the resolved database of
// spec.hub. The caller removes the annotation, so that a later move asks for
// a fresh backup.
func SpentHubBackup(mc *v1.CamundaManagementCluster, hub *Database) bool {
	_, ok := mc.Annotations[HubMigrationBackupAnnotation]

	return ok && !HubMigrationPending(mc, hub)
}
