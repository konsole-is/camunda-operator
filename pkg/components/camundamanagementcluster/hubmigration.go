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
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"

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

// maxWebModelerDatabases is the MaxItems of status.hub.webModelerDatabases.
const maxWebModelerDatabases = 16

// datasourceScheme starts the JDBC URL that Web Modeler and Hub read their
// database from, and postgresPort is the port of a URL that names none.
const (
	datasourceScheme = "jdbc:postgresql://"
	postgresPort     = 5432
)

// HubObservation is what the controller read of the workloads that the move
// from Web Modeler to Hub waits on.
type HubObservation struct {
	// WebModeler names what can still run Web Modeler, as RestapiWriters
	// returns it.
	WebModeler []string
	// Hub names what can still run Hub, as RestapiWriters returns it. It is
	// read only while HubMigrationPending reports true.
	Hub []string
	// HubPods are the pods of the Hub restapi process. They are read only
	// while HubMigrationPending reports true.
	HubPods []corev1.Pod
	// HubSecretsUnread reports that a Secret whose UID enters the config hash
	// of the Hub restapi template did not exist when this pass read it, as
	// HubSecretsUnread of the Input reports.
	HubSecretsUnread bool
}

// HubSecretsUnread reports whether the pusher Secret of Hub did not exist
// when the reconcile that built in read it. The config hash of the Hub
// restapi template then changes once the Secret is read back.
func HubSecretsUnread(in Input) bool {
	return in.HubPusher.Key.SourceUID == "" || in.HubPusher.Secret.SourceUID == ""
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
		// Quiesced means that Web Modeler is gone, so the record waits too.
		step := HubMigration{Phase: HubPhaseQuiesce}
		if suspended || recorded == v1.HubMigrationMigrating || recorded == v1.HubMigrationCompleted {
			step.Record = recorded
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

	target := hubTargetAddress(mc, databases.Hub)
	database := hubDatabaseName(target)
	if recorded != v1.HubMigrationMigrating {
		if len(seen.Hub) > 0 {
			// A Hub of an earlier start can still write the database that the
			// backup covers.
			step := HubMigration{Phase: HubPhaseQuiesce}
			if suspended {
				step.Record = recorded
			} else {
				step.Reason = string(component.PrerequisiteNotMet)
				step.Message = fmt.Sprintf(
					"Hub waits until its earlier processes are gone, and asks for a backup of %s only then. Left: %s",
					database, strings.Join(seen.Hub, ", "),
				)
				step.Polls = true
			}

			return step
		}
		if suspended {
			return HubMigration{Phase: HubPhaseQuiesce, Record: recorded}
		}
		if mc.Annotations[HubMigrationBackupAnnotation] != hubBackupConfirmed {
			return HubMigration{
				Phase:  HubPhaseQuiesce,
				Reason: v1.ReasonAwaitingBackup,
				Message: fmt.Sprintf(
					"Web Modeler is gone. Back up %s, then set the "+
						"annotation %s: %q on this CamundaManagementCluster. Hub then migrates the Web "+
						"Modeler data in that database, and the migration cannot be undone",
					database, HubMigrationBackupAnnotation, hubBackupConfirmed,
				),
				Record: v1.HubMigrationQuiesced,
			}
		}
		if seen.HubSecretsUnread {
			// The read-back of the Secret would change the template of the
			// migration pod, and restart the pod.
			return HubMigration{
				Phase:   HubPhaseQuiesce,
				Reason:  v1.ReasonMigrating,
				Message: fmt.Sprintf("Hub starts to migrate %s", database),
				Record:  v1.HubMigrationQuiesced,
				Polls:   true,
			}
		}
	}

	// A record of Migrating can outlive the render of the migration when the
	// write of Completed was lost, so a ready serving pod counts as well as the
	// migration pod.
	pods := podsOn(seen.HubPods, target)
	if anyReady(pods) {
		return HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}
	}
	if suspended {
		return HubMigration{Phase: HubPhaseMigrate, Record: v1.HubMigrationMigrating}
	}

	message := fmt.Sprintf(
		"One Hub pod migrates the Web Modeler data in %s. Hub serves "+
			"when that pod is ready",
		database,
	)
	if failure := migrationFailure(pods); failure != "" {
		message = fmt.Sprintf(
			"The Hub pod that migrates %s failed: %s. The operator does "+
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
// Web Modeler ran on last, by the name of its DatabaseConfig or by the
// RestapiDatabaseAddress of Hub, and the migration of that database has not
// completed. hub is the resolved database of spec.hub, nil while it is not
// resolved.
func HubMigrationPending(mc *v1.CamundaManagementCluster, hub *Database) bool {
	status := mc.Status.Hub
	if mc.Spec.Hub == nil || status == nil {
		return false
	}

	target := hubTargetAddress(mc, hub)
	if status.Migration == v1.HubMigrationCompleted && status.MigrationDatabaseAddress == target {
		return false
	}

	return slices.ContainsFunc(status.WebModelerDatabases, func(db v1.WebModelerDatabase) bool {
		return (db.Name != "" && db.Name == mc.Spec.Hub.DatabaseConfigRef) || (db.Address != "" && db.Address == target)
	})
}

// recordedMigration returns status.hub.migration of mc.
func recordedMigration(mc *v1.CamundaManagementCluster) v1.HubMigrationPhase {
	if mc.Status.Hub == nil {
		return ""
	}

	return mc.Status.Hub.Migration
}

// moveRetargeted reports whether a pending move now reads another database
// than the one that it recorded, with hub the resolved database of spec.hub.
func moveRetargeted(mc *v1.CamundaManagementCluster, hub *Database) bool {
	status := mc.Status.Hub
	recorded := status != nil && (status.Migration != "" || status.MigrationDatabaseAddress != "")

	return recorded && HubMigrationPending(mc, hub) && status.MigrationDatabaseAddress != hubTargetAddress(mc, hub)
}

// RetargetHubMove points a pending move at the database that spec.hub reads
// now, with hub its resolved database, and reports whether it
// did. The move then starts again at the backup of that database. A
// confirmation of the old database does not count, so the caller removes the
// annotation first, as SpentHubBackup reports.
func RetargetHubMove(mc *v1.CamundaManagementCluster, hub *Database) bool {
	if !HubMigrationPending(mc, hub) || mc.Status.Hub.MigrationDatabaseAddress == hubTargetAddress(mc, hub) {
		return false
	}
	mc.Status.Hub.MigrationDatabaseAddress = hubTargetAddress(mc, hub)
	mc.Status.Hub.Migration = ""

	return true
}

// hubDatabaseName names the database that Hub reads at address, for a message
// that a user reads.
func hubDatabaseName(address string) string {
	return "the database at " + address
}

// hubTargetAddress returns the RestapiDatabaseAddress of the Hub restapi
// process of mc, with hub the resolved database of spec.hub.
func hubTargetAddress(mc *v1.CamundaManagementCluster, hub *Database) string {
	return RestapiDatabaseAddress(hub, mc.Spec.Hub.Restapi)
}

// podsOn returns the pods whose datasourceAddress is address.
func podsOn(pods []corev1.Pod, address string) []corev1.Pod {
	var on []corev1.Pod
	for i := range pods {
		if datasourceAddress(pods[i].Spec) == address {
			on = append(on, pods[i])
		}
	}

	return on
}

// settledHubRecord returns status.hub.migration for a plane that does not wait
// on the move. A plane that never ran Web Modeler has nothing to migrate. A
// Hub on another database than the one that Web Modeler ran on keeps the
// record empty, so that a later move to the Web Modeler database waits for a
// backup too.
func settledHubRecord(mc *v1.CamundaManagementCluster) v1.HubMigrationPhase {
	status := mc.Status.Hub
	if status == nil || status.Migration == v1.HubMigrationCompleted || len(status.WebModelerDatabases) == 0 {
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
// restarted after a run that ended, when its run ended with an exit code
// other than 0, or when it waits for a reason other than its first start.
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
			if ended := status.State.Terminated; ended != nil && ended.ExitCode != 0 {
				return strings.TrimSpace(fmt.Sprintf(
					"pod %s ended with exit code %d (%s) %s",
					pods[i].Name, ended.ExitCode, ended.Reason, ended.Message,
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

// RestapiWriters names what can still run a restapi process, and returns
// the pod spec that each of them runs: the restapi Deployment when it exists,
// each of its ReplicaSets, and each pod that has not finished for good,
// terminating pods included. A ReplicaSet can start a pod after the pods were
// read, so the move waits for it too.
func RestapiWriters(
	restapi *appsv1.Deployment,
	sets []appsv1.ReplicaSet,
	pods []corev1.Pod,
) ([]string, []corev1.PodSpec) {
	var names []string
	var specs []corev1.PodSpec
	if restapi != nil {
		names = append(names, "Deployment "+restapi.Name)
		specs = append(specs, restapi.Spec.Template.Spec)
	}
	for i := range sets {
		names = append(names, "ReplicaSet "+sets[i].Name)
		specs = append(specs, sets[i].Spec.Template.Spec)
	}
	for i := range pods {
		if !podDone(&pods[i]) {
			names = append(names, "Pod "+pods[i].Name)
			specs = append(specs, pods[i].Spec)
		}
	}

	return names, specs
}

// DatabaseAddress returns "<host>:<port>/<database>" of db, with the host in
// lower case, the address that two DatabaseConfigs of one database share. It is empty for a nil db.
func DatabaseAddress(db *Database) string {
	if db == nil {
		return ""
	}

	return strings.ToLower(db.Host) + ":" + strconv.Itoa(int(db.Port)) + "/" + db.Name
}

// RestapiDatabaseAddress returns the DatabaseAddress that a restapi process
// reads: the datasource variable of the extraEnv of workload when it sets
// one, as envDatasourceAddress reads it, and db otherwise.
func RestapiDatabaseAddress(db *Database, workload *v1.WorkloadSpec) string {
	if workload != nil {
		for _, env := range workload.ExtraEnv {
			if env.Name == envDatasourceURL {
				return envDatasourceAddress(env)
			}
		}
	}

	return DatabaseAddress(db)
}

// datasourceAddress returns the envDatasourceAddress of the datasource
// variable of the restapi container of spec, or empty when it sets none.
func datasourceAddress(spec corev1.PodSpec) string {
	for _, container := range spec.Containers {
		if container.Name != restapiContainer {
			continue
		}
		for _, env := range container.Env {
			if env.Name == envDatasourceURL {
				return envDatasourceAddress(env)
			}
		}
	}

	return ""
}

// envDatasourceAddress returns the DatabaseAddress that the datasource
// variable env names. A value from a reference gets the name of that
// reference, such as secret/<name>/<key>, and a URL that this package cannot
// read gets url/<URL without its parameters>. Unlike a
// <host>:<port>/<database>, neither form has a colon before its first slash.
// The operator does not read the reference, so a Secret that changes to
// another database keeps its address.
func envDatasourceAddress(env corev1.EnvVar) string {
	from := env.ValueFrom
	switch {
	case from == nil:
		if address := datasourceURLAddress(env.Value); address != "" {
			return address
		}
		url, _, _ := strings.Cut(env.Value, "?")

		return "url/" + url
	case from.SecretKeyRef != nil:
		return "secret/" + from.SecretKeyRef.Name + "/" + from.SecretKeyRef.Key
	case from.ConfigMapKeyRef != nil:
		return "configMap/" + from.ConfigMapKeyRef.Name + "/" + from.ConfigMapKeyRef.Key
	case from.FieldRef != nil:
		return "field/" + from.FieldRef.FieldPath
	default:
		return "reference"
	}
}

// datasourceURLAddress returns the DatabaseAddress of a PostgreSQL JDBC URL,
// without its parameters and with the default port when a host name has none. It is
// empty for a URL that it cannot read.
func datasourceURLAddress(url string) string {
	rest, ok := strings.CutPrefix(url, datasourceScheme)
	if !ok {
		return ""
	}
	rest, _, _ = strings.Cut(rest, "?")
	server, name, ok := strings.Cut(rest, "/")
	if !ok || server == "" || name == "" {
		return ""
	}
	if !strings.Contains(server, ":") {
		server += ":" + strconv.Itoa(postgresPort)
	}

	return strings.ToLower(server) + "/" + name
}

// SetWebModelerDatabase adds to status.hub of mc the databases that Web
// Modeler runs on, before Web Modeler applies, and reports whether the record
// changed. The caller writes a changed record at once: Hub must find it even
// when Web Modeler never applies without an error.
//
// While spec.webModeler is set, the record adds its database and holds no
// move. On a plane with spec.hub, writers are the pod specs of the Web Modeler
// restapi Deployment, its ReplicaSets, and its pods, as RestapiWriters
// returns them. The record adds each database that one of them reads, except
// one that a migration completed on, and the database of Hub for a writer
// without the datasource variable, so that Hub waits for a backup rather
// than migrating a database that nobody backed up.
func SetWebModelerDatabase(
	mc *v1.CamundaManagementCluster,
	databases Databases,
	writers []corev1.PodSpec,
) bool {
	var record v1.HubStatus
	if mc.Status.Hub != nil {
		record = *mc.Status.Hub.DeepCopy()
	}
	before := *record.DeepCopy()

	switch {
	case mc.Spec.WebModeler != nil && databases.WebModeler != nil:
		record = v1.HubStatus{
			WebModelerDatabases: addWebModelerDatabase(record.WebModelerDatabases, v1.WebModelerDatabase{
				Name:    mc.Spec.WebModeler.DatabaseConfigRef,
				Address: RestapiDatabaseAddress(databases.WebModeler, mc.Spec.WebModeler.Restapi),
			}),
		}
	case mc.Spec.Hub != nil:
		for _, address := range slices.Sorted(maps.Keys(writtenAddresses(writers))) {
			if address == "" {
				address = hubTargetAddress(mc, databases.Hub)
			}
			// SetHubStatus takes a migrated database off the list again.
			migrated := record.Migration == v1.HubMigrationCompleted && address == record.MigrationDatabaseAddress
			if !migrated && !slices.ContainsFunc(record.WebModelerDatabases, func(db v1.WebModelerDatabase) bool {
				return db.Address == address
			}) {
				record.WebModelerDatabases = addWebModelerDatabase(
					record.WebModelerDatabases, v1.WebModelerDatabase{Address: address},
				)
			}
		}
	}

	if equality.Semantic.DeepEqual(record, before) {
		return false
	}
	mc.Status.Hub = &record

	return true
}

// addWebModelerDatabase returns dbs with db appended when dbs does not hold
// it yet. A full list drops its oldest entry.
func addWebModelerDatabase(dbs []v1.WebModelerDatabase, db v1.WebModelerDatabase) []v1.WebModelerDatabase {
	if slices.Contains(dbs, db) {
		return dbs
	}
	dbs = append(dbs, db)
	if len(dbs) > maxWebModelerDatabases {
		dbs = dbs[len(dbs)-maxWebModelerDatabases:]
	}

	return dbs
}

// writtenAddresses returns the set of datasourceAddress of writers. A writer
// without the datasource variable adds the empty address.
func writtenAddresses(writers []corev1.PodSpec) map[string]bool {
	read := map[string]bool{}
	for _, spec := range writers {
		read[datasourceAddress(spec)] = true
	}

	return read
}

// SetHubStatus records in status.hub of mc the step that this reconcile took,
// once the Hub component reconciled without an error, which hubApplied
// reports. A plane without spec.hub and spec.webModeler drops a move that had
// not completed, so that a later move waits for a backup again. A completed
// migration takes its database off the Web Modeler databases.
func SetHubStatus(mc *v1.CamundaManagementCluster, step HubMigration, hubApplied bool) {
	if !hubApplied || mc.Spec.WebModeler != nil {
		return
	}

	var record v1.HubStatus
	if mc.Status.Hub != nil {
		record = *mc.Status.Hub.DeepCopy()
	}
	switch {
	case mc.Spec.Hub != nil:
		record.Migration = step.Record
	case record.Migration != v1.HubMigrationCompleted:
		record.Migration = ""
	}
	if record.Migration == v1.HubMigrationCompleted {
		record.WebModelerDatabases = slices.DeleteFunc(record.WebModelerDatabases, func(db v1.WebModelerDatabase) bool {
			return db.Address == record.MigrationDatabaseAddress
		})
		if len(record.WebModelerDatabases) == 0 {
			record.WebModelerDatabases = nil
		}
	}

	if equality.Semantic.DeepEqual(record, v1.HubStatus{}) {
		mc.Status.Hub = nil
		return
	}
	mc.Status.Hub = &record
}

// SpentHubBackup reports whether mc carries HubMigrationBackupAnnotation and
// no move waits for it: the move completed, the spec runs Web Modeler again,
// Hub left the database of Web Modeler, or the move now reads another
// database. hub is the resolved database of
// spec.hub. The caller removes the annotation, so that a later move asks for
// a fresh backup.
func SpentHubBackup(mc *v1.CamundaManagementCluster, hub *Database) bool {
	_, ok := mc.Annotations[HubMigrationBackupAnnotation]

	return ok && (!HubMigrationPending(mc, hub) || moveRetargeted(mc, hub))
}
