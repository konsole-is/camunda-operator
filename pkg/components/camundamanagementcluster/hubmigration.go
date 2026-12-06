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
	// HubPhaseQuiesce renders no Hub and no Web Modeler workload. The pairing
	// Secrets and the Services stay.
	HubPhaseQuiesce
	// HubPhaseMigrate renders one Hub restapi pod without a liveness or a
	// startup probe, which no Service selects, and no websockets pod.
	HubPhaseMigrate
)

// hubBackupConfirmed is the value of HubMigrationBackupAnnotation that
// confirms the backup.
const hubBackupConfirmed = "true"

// maxRecordedDatabases is the MaxItems of status.hub.migratedDatabases and
// of status.hub.interruptedDatabases.
const maxRecordedDatabases = 16

// datasourceScheme starts the JDBC URL that Web Modeler and Hub read their
// database from, and postgresPort is the port of a URL that names none.
const (
	datasourceScheme = "jdbc:postgresql://"
	postgresPort     = 5432
)

// HubObservation is what one reconcile read of the restapi workloads of Web
// Modeler and Hub. A reconcile reads them only while HubMoveObserved reports
// true.
type HubObservation struct {
	// WebModeler names what can still run Web Modeler on a plane with
	// spec.hub, as RestapiWriters returns it.
	WebModeler []string
	// Hub names what can still run Hub, as RestapiWriters returns it.
	Hub []string
	// HubPods are the pods of the Hub restapi process.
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
	// Phase is what the Hub component renders. On a plane without spec.hub,
	// HubPhaseQuiesce holds Web Modeler.
	Phase HubPhase
	// Reason and Message describe the step for the condition of the
	// application that waits. An empty Reason leaves that condition to its
	// component.
	Reason, Message string
	// Record and Target are status.hub.migration and the database it belongs
	// to after this step.
	Record v1.HubMigrationPhase
	Target string
	// Polls reports that the step waits on a workload or on the read-back of
	// the Secret.
	Polls bool
}

// HubMoveObserved reports whether a reconcile of mc reads the restapi
// workloads: while Hub runs on a database with no completed migration, with
// hub the resolved database of spec.hub, and while the spec runs Web Modeler.
func HubMoveObserved(mc *v1.CamundaManagementCluster, hub *Database) bool {
	return mc.Spec.WebModeler != nil || (mc.Spec.Hub != nil && !HubTargetMigrated(mc, hub))
}

// HubTargetMigrated reports whether a migration completed on the database
// that spec.hub of mc reads, with hub its resolved database.
func HubTargetMigrated(mc *v1.CamundaManagementCluster, hub *Database) bool {
	return mc.Spec.Hub != nil && mc.Status.Hub != nil &&
		slices.Contains(mc.Status.Hub.MigratedDatabases, hubTargetAddress(mc, hub))
}

// DecideHubMigration returns the step of the move that this reconcile of mc
// takes, with databases the resolved databases and seen what the reconcile
// read. A suspended plane reports no Reason.
func DecideHubMigration(mc *v1.CamundaManagementCluster, databases Databases, seen HubObservation) HubMigration {
	var status v1.HubStatus
	if mc.Status.Hub != nil {
		status = *mc.Status.Hub
	}

	if mc.Spec.Hub == nil {
		if mc.Spec.WebModeler == nil || len(seen.Hub) == 0 {
			return HubMigration{}
		}

		return waitFor(
			HubMigration{Phase: HubPhaseQuiesce},
			mc.Spec.Suspend,
			"Web Modeler waits until Hub is gone",
			seen.Hub,
		)
	}

	target := hubTargetAddress(mc, databases.Hub)
	database := hubDatabaseName(target)
	if HubTargetMigrated(mc, databases.Hub) {
		return HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted, Target: target}
	}

	var recorded v1.HubMigrationPhase
	if status.MigrationDatabaseAddress == target {
		recorded = status.Migration
	}
	// No step publishes Quiesced while a process is left.
	held := HubMigration{Phase: HubPhaseQuiesce, Target: target}
	if recorded == v1.HubMigrationMigrating {
		held.Record = recorded
	}
	if len(seen.WebModeler) > 0 {
		return waitFor(held, mc.Spec.Suspend, "Hub waits until Web Modeler is gone", seen.WebModeler)
	}
	if recorded == v1.HubMigrationMigrating {
		return migrating(mc, target, seen.HubPods)
	}

	switch {
	case len(seen.Hub) > 0:
		return waitFor(held, mc.Spec.Suspend, "Hub waits until its earlier pods are gone", seen.Hub)
	case mc.Spec.Suspend:
		return HubMigration{Phase: HubPhaseQuiesce, Record: recorded, Target: target}
	case status.RanWebModeler && mc.Annotations[HubMigrationBackupAnnotation] != hubBackupConfirmed:
		return HubMigration{
			Phase:   HubPhaseQuiesce,
			Reason:  v1.ReasonAwaitingBackup,
			Message: backupRequest(status.InterruptedDatabases, target),
			Record:  v1.HubMigrationQuiesced,
			Target:  target,
		}
	case seen.HubSecretsUnread:
		// The read-back of the Secret would change the template of the
		// migration pod, and restart the pod.
		return HubMigration{
			Phase:   HubPhaseQuiesce,
			Reason:  v1.ReasonMigrating,
			Message: fmt.Sprintf("Hub starts to migrate %s", database),
			Record:  v1.HubMigrationQuiesced,
			Target:  target,
			Polls:   true,
		}
	}

	return migrating(mc, target, seen.HubPods)
}

// waitFor returns step with a report that the move waits for the processes
// left, or step alone on a suspended plane.
func waitFor(step HubMigration, suspended bool, wait string, left []string) HubMigration {
	if suspended {
		return step
	}
	step.Reason = string(component.PrerequisiteNotMet)
	step.Message = wait + ". Left: " + strings.Join(left, ", ")
	step.Polls = true

	return step
}

// backupRequest returns the message that waits for the backup confirmation
// of the database at target. It names each database of interrupted, whose
// migration stopped.
func backupRequest(interrupted []string, target string) string {
	confirm := fmt.Sprintf(
		"set the annotation %s: %q on this CamundaManagementCluster",
		HubMigrationBackupAnnotation, hubBackupConfirmed,
	)
	request := fmt.Sprintf(
		"Back up %s, then %s. Hub then migrates that database, and the migration cannot be undone",
		hubDatabaseName(target), confirm,
	)
	if slices.Contains(interrupted, target) {
		request = fmt.Sprintf(
			"The migration of %s stopped before it completed. Keep the backup from before it, and %s to "+
				"continue the migration",
			hubDatabaseName(target), confirm,
		)
	}
	for _, address := range interrupted {
		if address != target {
			request += fmt.Sprintf(
				". The migration of %s stopped before it completed, so keep its backup",
				hubDatabaseName(address),
			)
		}
	}

	return request
}

// migrating returns Completed when a pod on target is ready, a hold while a
// Hub pod stops, and the step of the migration pod otherwise.
func migrating(mc *v1.CamundaManagementCluster, target string, pods []corev1.Pod) HubMigration {
	on := podsOn(pods, target)
	// A record of Migrating can outlive the render of the migration when the
	// write of Completed was lost, so a ready serving pod counts as well as the
	// migration pod.
	if anyReady(on) {
		return HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted, Target: target}
	}
	// After a suspension, or after its Deployment was deleted, a stopping pod
	// can still migrate when the next pod starts.
	var stopping []string
	for i := range pods {
		if pods[i].DeletionTimestamp != nil && !podDone(&pods[i]) {
			stopping = append(stopping, "Pod "+pods[i].Name)
		}
	}
	if len(stopping) > 0 {
		return waitFor(
			HubMigration{Phase: HubPhaseQuiesce, Record: v1.HubMigrationMigrating, Target: target},
			mc.Spec.Suspend,
			"The migration pod starts again once the stopping Hub pods are gone",
			stopping,
		)
	}
	step := HubMigration{Phase: HubPhaseMigrate, Record: v1.HubMigrationMigrating, Target: target}
	if mc.Spec.Suspend {
		return step
	}

	database := hubDatabaseName(target)
	step.Reason = v1.ReasonMigrating
	step.Message = fmt.Sprintf("One Hub pod migrates %s. Hub serves when that pod is ready", database)
	if failure := migrationFailure(on); failure != "" {
		step.Message = fmt.Sprintf(
			"The Hub pod that migrates %s failed: %s. The operator does not roll back. Read the log of the "+
				"pod, and correct the cause or restore the database from your backup",
			database, failure,
		)
	}
	step.Polls = true

	return step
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
// that failed, or returns empty while none did. A pod that finished or that
// terminates does not count.
func migrationFailure(pods []corev1.Pod) string {
	for i := range pods {
		if pods[i].DeletionTimestamp != nil || podDone(&pods[i]) {
			continue
		}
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

// RestapiWriters names what can still run a restapi process: the restapi
// Deployment when it exists, each of its ReplicaSets, and each pod that has
// not finished for good, terminating pods included.
func RestapiWriters(restapi *appsv1.Deployment, sets []appsv1.ReplicaSet, pods []corev1.Pod) []string {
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
	// A bracketed IPv6 host holds colons of its own.
	if afterHost := server[strings.LastIndex(server, "]")+1:]; !strings.Contains(afterHost, ":") {
		server += ":" + strconv.Itoa(postgresPort)
	}

	return strings.ToLower(server) + "/" + name
}

// RecordWebModeler marks in status.hub of mc that the plane ran Web Modeler,
// when spec.webModeler is set or webModeler, the Web Modeler processes that a
// plane with spec.hub found, is not empty. Web Modeler can
// then write any database, so the record drops the migrated and the
// interrupted databases. It reports whether the record changed. The caller
// writes a changed record at once.
func RecordWebModeler(mc *v1.CamundaManagementCluster, webModeler []string) bool {
	if mc.Spec.WebModeler == nil && len(webModeler) == 0 {
		return false
	}
	if mc.Status.Hub == nil {
		mc.Status.Hub = &v1.HubStatus{}
	}

	status := mc.Status.Hub
	if status.RanWebModeler && len(status.MigratedDatabases) == 0 && len(status.InterruptedDatabases) == 0 {
		return false
	}
	status.RanWebModeler = true
	status.MigratedDatabases, status.InterruptedDatabases = nil, nil

	return true
}

// SpentHubBackup reports whether mc carries HubMigrationBackupAnnotation and
// no move waits for it: the plane runs no Hub, a migration completed on the
// database of Hub, or the record of the move names another database. hub is
// the resolved database of spec.hub. An annotation that comes before any
// record counts for the database that the pass records. The caller removes
// the annotation, so that a later move asks for a fresh backup.
func SpentHubBackup(mc *v1.CamundaManagementCluster, hub *Database) bool {
	if _, ok := mc.Annotations[HubMigrationBackupAnnotation]; !ok {
		return false
	}
	if mc.Spec.Hub == nil || HubTargetMigrated(mc, hub) {
		return true
	}

	recorded := ""
	if mc.Status.Hub != nil {
		recorded = mc.Status.Hub.MigrationDatabaseAddress
	}

	return recorded != "" && recorded != hubTargetAddress(mc, hub)
}

// AimHubMove points the record of the move of mc at the database that
// spec.hub reads now, with hub its resolved database, and reports whether
// the record changed. A plane without spec.hub records no move, and the
// record of a Hub on a migrated database stays, unless it holds a running migration
// of another database. A migration that stops
// because of the new aim joins the interrupted databases. Call SpentHubBackup
// first: the annotation belongs to the old aim.
func AimHubMove(mc *v1.CamundaManagementCluster, hub *Database) bool {
	var target string
	if mc.Spec.Hub != nil {
		target = hubTargetAddress(mc, hub)
	}
	var status v1.HubStatus
	if mc.Status.Hub != nil {
		status = *mc.Status.Hub.DeepCopy()
	}
	if status.MigrationDatabaseAddress == target && (target != "" || status.Migration == "") {
		return false
	}
	if HubTargetMigrated(mc, hub) && status.Migration != v1.HubMigrationMigrating {
		return false
	}

	if status.Migration == v1.HubMigrationMigrating {
		status.InterruptedDatabases = addDatabase(status.InterruptedDatabases, status.MigrationDatabaseAddress)
	}
	status.Migration, status.MigrationDatabaseAddress = "", target
	mc.Status.Hub = &status

	return true
}

// SetHubStatus records in status.hub of mc the step that this reconcile took,
// once the Hub component reconciled without an error, which hubApplied
// reports. A completed migration adds its database to the migrated databases
// and takes it off the interrupted ones.
func SetHubStatus(mc *v1.CamundaManagementCluster, step HubMigration, hubApplied bool) {
	if !hubApplied {
		return
	}

	var record v1.HubStatus
	if mc.Status.Hub != nil {
		record = *mc.Status.Hub.DeepCopy()
	}
	record.Migration, record.MigrationDatabaseAddress = step.Record, step.Target
	if record.Migration == v1.HubMigrationCompleted {
		record.MigratedDatabases = addDatabase(record.MigratedDatabases, step.Target)
	}
	record.InterruptedDatabases = slices.DeleteFunc(record.InterruptedDatabases, func(address string) bool {
		return slices.Contains(record.MigratedDatabases, address)
	})
	if len(record.InterruptedDatabases) == 0 {
		record.InterruptedDatabases = nil
	}

	if equality.Semantic.DeepEqual(record, v1.HubStatus{}) {
		mc.Status.Hub = nil
		return
	}
	mc.Status.Hub = &record
}

// addDatabase returns addresses with address appended when it is not listed
// yet.
func addDatabase(addresses []string, address string) []string {
	if slices.Contains(addresses, address) {
		return addresses
	}
	addresses = append(addresses, address)
	if len(addresses) > maxRecordedDatabases {
		addresses = addresses[len(addresses)-maxRecordedDatabases:]
	}

	return addresses
}
