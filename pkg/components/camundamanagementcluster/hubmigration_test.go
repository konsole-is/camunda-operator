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
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// hubAddress is the address of hubDatabase, and modelerAddress the address of
// the database in modelerDatabases.
const (
	hubAddress     = "postgres.camunda.svc:5432/hub"
	modelerAddress = "postgres.camunda.svc:5432/web-modeler"
)

// hubPlane is a plane that runs Hub on hubDatabase.
func hubPlane() *v1.CamundaManagementCluster {
	mc := &v1.CamundaManagementCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "my-management", Namespace: fixtureNamespace},
	}
	withHub(mc)

	return mc
}

// hubDatabases are the resolved databases of a Hub on hubDatabase.
func hubDatabases() Databases {
	return Databases{Hub: hubDatabase()}
}

// modelerDatabases are the resolved databases of a Hub on another database.
func modelerDatabases() Databases {
	return Databases{Hub: &Database{Host: "postgres.camunda.svc", Port: 5432, Name: "web-modeler"}}
}

// backupTaken is the annotation that confirms the backup.
func backupTaken() map[string]string {
	return map[string]string{HubMigrationBackupAnnotation: "true"}
}

// pass runs the steps of one reconcile of mc in the order of the controller,
// and returns the step.
func pass(mc *v1.CamundaManagementCluster, databases Databases, seen HubObservation) HubMigration {
	RecordWebModeler(mc, seen.WebModeler)
	if SpentHubBackup(mc, databases.Hub) {
		delete(mc.Annotations, HubMigrationBackupAnnotation)
	}
	AimHubMove(mc, databases.Hub)
	step := DecideHubMigration(mc, databases, seen)
	SetHubStatus(mc, step, true)

	return step
}

// namedPod is a pod called name whose restapi container reads hubDatabase and
// carries status.
func namedPod(name string, status corev1.ContainerStatus) corev1.Pod {
	status.Name = restapiContainer

	return corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: fixtureNamespace},
		Spec:       restapiReading("jdbc:postgresql://" + hubAddress),
		Status: corev1.PodStatus{
			Phase:             corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{status},
		},
	}
}

// restapiReading is a pod spec whose restapi container reads its datasource
// from url.
func restapiReading(url string) corev1.PodSpec {
	return corev1.PodSpec{Containers: []corev1.Container{{
		Name: restapiContainer,
		Env:  []corev1.EnvVar{{Name: "SPRING_DATASOURCE_URL", Value: url}},
	}}}
}

// readyPod is a pod called name on address that passes its readiness probe.
func readyPod(name, address string) corev1.Pod {
	pod := namedPod(name, corev1.ContainerStatus{Ready: true})
	pod.Spec = restapiReading("jdbc:postgresql://" + address)
	pod.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}

	return pod
}

// Each step of the move follows from whether the plane ran Web Modeler,
// whether the database of Hub is migrated, the annotation, the processes
// left, and the record.
func TestDecideHubMigration(t *testing.T) {
	t.Parallel()

	ran := &v1.HubStatus{RanWebModeler: true}
	migrated := &v1.HubStatus{RanWebModeler: true, MigratedDatabases: []string{hubAddress}}
	migrating := &v1.HubStatus{
		RanWebModeler:            true,
		Migration:                v1.HubMigrationMigrating,
		MigrationDatabaseAddress: hubAddress,
	}
	webModeler := HubObservation{WebModeler: []string{"Pod web-modeler-0"}}
	hub := HubObservation{Hub: []string{"Pod hub-0"}}
	for _, tc := range []struct {
		name       string
		status     *v1.HubStatus
		annotated  bool
		suspended  bool
		webModeler bool
		seen       HubObservation
		phase      HubPhase
		reason     string
		record     v1.HubMigrationPhase
	}{
		{name: "a fresh Hub migrates first", phase: HubPhaseMigrate, reason: v1.ReasonMigrating,
			record: v1.HubMigrationMigrating},
		{name: "a migrated database serves", status: migrated, phase: HubPhaseNormal,
			record: v1.HubMigrationCompleted},
		{name: "a plane that ran Web Modeler waits for a backup", status: ran, phase: HubPhaseQuiesce,
			reason: v1.ReasonAwaitingBackup, record: v1.HubMigrationQuiesced},
		{name: "a confirmed backup starts the migration", status: ran, annotated: true, phase: HubPhaseMigrate,
			reason: v1.ReasonMigrating, record: v1.HubMigrationMigrating},
		{name: "an unread Secret holds the start", seen: HubObservation{HubSecretsUnread: true},
			phase: HubPhaseQuiesce, reason: v1.ReasonMigrating, record: v1.HubMigrationQuiesced},
		{name: "a migration continues without the annotation", status: migrating, phase: HubPhaseMigrate,
			reason: v1.ReasonMigrating, record: v1.HubMigrationMigrating},
		{name: "Web Modeler holds a migration", status: migrating, seen: webModeler, phase: HubPhaseQuiesce,
			reason: string(component.PrerequisiteNotMet), record: v1.HubMigrationMigrating},
		{name: "an earlier Hub holds the start", status: ran, annotated: true, seen: hub, phase: HubPhaseQuiesce,
			reason: string(component.PrerequisiteNotMet)},
		{name: "the migration pod does not hold itself", status: migrating, seen: hub, phase: HubPhaseMigrate,
			reason: v1.ReasonMigrating, record: v1.HubMigrationMigrating},
		{name: "a suspended plane keeps its record", status: ran, suspended: true, phase: HubPhaseQuiesce},
		{name: "a suspended migration keeps its record", status: migrating, suspended: true, phase: HubPhaseMigrate,
			record: v1.HubMigrationMigrating},
		{name: "Web Modeler waits until Hub is gone", webModeler: true, seen: hub, phase: HubPhaseQuiesce,
			reason: string(component.PrerequisiteNotMet)},
		{name: "Web Modeler runs without Hub", webModeler: true, phase: HubPhaseNormal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mc := hubPlane()
			if tc.webModeler {
				mc.Spec.Hub = nil
				withWebModeler(mc)
			}
			mc.Status.Hub = tc.status.DeepCopy()
			mc.Spec.Suspend = tc.suspended
			if tc.annotated {
				mc.Annotations = backupTaken()
			}

			step := DecideHubMigration(mc, hubDatabases(), tc.seen)
			assert.Equal(t, tc.phase, step.Phase)
			assert.Equal(t, tc.reason, step.Reason)
			assert.Equal(t, tc.record, step.Record)
			assert.Equal(
				t, tc.reason == string(component.PrerequisiteNotMet) || step.Reason == v1.ReasonMigrating &&
					step.Phase == HubPhaseMigrate || tc.seen.HubSecretsUnread, step.Polls,
			)
		})
	}
}

// A fresh Hub needs no annotation. One migration pod runs first, then Hub
// serves, and the database counts as migrated, so a later pass reads no
// workload.
func TestAFreshHubMigratesItsDatabaseFirst(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	assert.True(t, HubMoveObserved(mc, hubDatabase()))
	assert.Equal(t, HubPhaseMigrate, pass(mc, hubDatabases(), HubObservation{}).Phase)

	pods := HubObservation{HubPods: []corev1.Pod{readyPod("hub-0", hubAddress)}}
	assert.Equal(t, HubPhaseNormal, pass(mc, hubDatabases(), pods).Phase)
	assert.Equal(t, []string{hubAddress}, mc.Status.Hub.MigratedDatabases)
	assert.False(t, HubMoveObserved(mc, hubDatabase()))
	assert.Equal(t, HubPhaseNormal, pass(mc, hubDatabases(), HubObservation{}).Phase)
}

// A plane that ran Web Modeler asks for a backup of each database that Hub
// starts on, the one of Web Modeler and any other, and spends the annotation
// once the migration completed.
func TestAPlaneThatRanWebModelerConfirmsEachBackup(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Spec.Hub = nil
	withWebModeler(mc)
	assert.True(t, RecordWebModeler(mc, nil))
	assert.False(t, RecordWebModeler(mc, nil))
	mc.Spec.WebModeler = nil
	withHub(mc)

	for _, databases := range []Databases{modelerDatabases(), hubDatabases()} {
		address := DatabaseAddress(databases.Hub)
		step := pass(mc, databases, HubObservation{})
		assert.Equal(t, v1.ReasonAwaitingBackup, step.Reason, address)
		assert.Equal(
			t, fmt.Sprintf(
				"Back up the database at %s, then set the annotation camunda.io/hub-migration-backup-taken: "+
					"\"true\" on this CamundaManagementCluster. Hub then migrates that database, and the migration "+
					"cannot be undone",
				address,
			), step.Message,
		)

		mc.Annotations = backupTaken()
		assert.Equal(t, HubPhaseMigrate, pass(mc, databases, HubObservation{}).Phase, address)
		ready := HubObservation{HubPods: []corev1.Pod{readyPod("hub-0", address)}}
		assert.Equal(t, HubPhaseNormal, pass(mc, databases, ready).Phase, address)
		pass(mc, databases, HubObservation{})
		assert.NotContains(t, mc.Annotations, HubMigrationBackupAnnotation, address)
	}
	assert.Equal(t, []string{modelerAddress, hubAddress}, mc.Status.Hub.MigratedDatabases)
}

// A Hub that moves to another database in the middle of a migration asks for
// a backup of the new database, and names the database whose migration
// stopped until that migration completes.
func TestAStoppedMigrationIsNamedUntilItCompletes(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Status.Hub = &v1.HubStatus{
		RanWebModeler:            true,
		Migration:                v1.HubMigrationMigrating,
		MigrationDatabaseAddress: hubAddress,
	}
	mc.Annotations = backupTaken()

	moved := pass(mc, modelerDatabases(), HubObservation{})
	assert.Equal(t, v1.ReasonAwaitingBackup, moved.Reason)
	assert.Contains(t, moved.Message, "Back up the database at "+modelerAddress+",")
	assert.Contains(t, moved.Message, "The migration of the database at "+hubAddress+
		" stopped before it completed, so keep its backup")
	assert.NotContains(t, mc.Annotations, HubMigrationBackupAnnotation)

	back := pass(mc, hubDatabases(), HubObservation{})
	assert.Equal(t, v1.ReasonAwaitingBackup, back.Reason)
	assert.Contains(t, back.Message, "The migration of the database at "+hubAddress+
		" stopped before it completed. Keep the backup from before it")

	mc.Annotations = backupTaken()
	assert.Equal(t, HubPhaseMigrate, pass(mc, hubDatabases(), HubObservation{}).Phase)
	pass(mc, hubDatabases(), HubObservation{HubPods: []corev1.Pod{readyPod("hub-0", hubAddress)}})
	assert.Empty(t, mc.Status.Hub.InterruptedDatabases)
}

// A migration pod reports a failure of its restapi container. A pod that
// finished reports nothing.
func TestAMigrationReportsOnlyAFailureOfALivePod(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Status.Hub = &v1.HubStatus{Migration: v1.HubMigrationMigrating, MigrationDatabaseAddress: hubAddress}
	decide := func(pods ...corev1.Pod) HubMigration {
		return DecideHubMigration(mc, hubDatabases(), HubObservation{HubPods: pods})
	}

	evicted := namedPod("hub-evicted", corev1.ContainerStatus{State: corev1.ContainerState{
		Terminated: &corev1.ContainerStateTerminated{ExitCode: 137, Reason: "Error"},
	}})
	evicted.Status.Phase = corev1.PodFailed
	replacement := namedPod("hub-new", corev1.ContainerStatus{})
	assert.Equal(
		t, "One Hub pod migrates the database at "+hubAddress+". Hub serves when that pod is ready",
		decide(evicted, replacement).Message,
	)

	for pod, want := range map[string]corev1.ContainerStatus{
		"hub-0 restarted 3 times, and its last run ended with exit code 1 (Error) Flyway failed": {
			RestartCount: 3, LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
				ExitCode: 1, Reason: "Error", Message: "Flyway failed",
			}},
		},
		"hub-0 ended with exit code 1 (Error) Flyway failed": {State: corev1.ContainerState{
			Terminated: &corev1.ContainerStateTerminated{ExitCode: 1, Reason: "Error", Message: "Flyway failed"},
		}},
		"hub-0 waits: ImagePullBackOff image not found": {State: corev1.ContainerState{
			Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "image not found"},
		}},
	} {
		step := decide(namedPod("hub-0", want))
		assert.Contains(t, step.Message, "failed: pod "+pod, pod)
		assert.Contains(t, step.Message, "does not roll back", pod)
	}
}

// The migrated databases keep the newest 16, and a migration takes its
// database off the stopped one. A plane without Hub drops the move and keeps
// the rest, and a refused Hub apply records nothing.
func TestSetHubStatusKeepsTheMigratedDatabases(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Status.Hub = &v1.HubStatus{RanWebModeler: true, InterruptedDatabases: []string{hubAddress}}
	for i := range maxRecordedDatabases {
		mc.Status.Hub.MigratedDatabases = append(mc.Status.Hub.MigratedDatabases, fmt.Sprintf("db-%d", i))
	}
	completed := HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted, Target: hubAddress}

	refused := mc.DeepCopy()
	SetHubStatus(refused, completed, false)
	assert.Equal(t, mc.Status.Hub, refused.Status.Hub)

	SetHubStatus(mc, completed, true)
	assert.Len(t, mc.Status.Hub.MigratedDatabases, maxRecordedDatabases)
	assert.Equal(t, "db-1", mc.Status.Hub.MigratedDatabases[0])
	assert.Equal(t, hubAddress, mc.Status.Hub.MigratedDatabases[maxRecordedDatabases-1])
	assert.Empty(t, mc.Status.Hub.InterruptedDatabases)

	mc.Spec.Hub = nil
	SetHubStatus(mc, HubMigration{}, true)
	assert.Empty(t, mc.Status.Hub.Migration)
	assert.Empty(t, mc.Status.Hub.MigrationDatabaseAddress)
	assert.True(t, mc.Status.Hub.RanWebModeler)
	assert.Len(t, mc.Status.Hub.MigratedDatabases, maxRecordedDatabases)
}

// The annotation is spent when no move waits for it: without Hub, once the
// database of Hub is migrated, and when the record of the move belongs to
// another database. An annotation that comes before any record counts.
func TestSpentHubBackup(t *testing.T) {
	t.Parallel()

	quiesced := func(address string) *v1.HubStatus {
		return &v1.HubStatus{Migration: v1.HubMigrationQuiesced, MigrationDatabaseAddress: address}
	}
	for name, tc := range map[string]struct {
		status *v1.HubStatus
		noHub  bool
		spent  bool
	}{
		"set before any record":           {},
		"a plane without Hub":             {noHub: true, spent: true},
		"a migrated database":             {status: &v1.HubStatus{MigratedDatabases: []string{hubAddress}}, spent: true},
		"a record of another database":    {status: quiesced(modelerAddress), spent: true},
		"a record of the database of Hub": {status: quiesced(hubAddress)},
	} {
		mc := hubPlane()
		mc.Annotations = backupTaken()
		mc.Status.Hub = tc.status
		if tc.noHub {
			mc.Spec.Hub = nil
		}
		assert.Equal(t, tc.spent, SpentHubBackup(mc, hubDatabase()), name)
	}
	assert.False(t, SpentHubBackup(hubPlane(), hubDatabase()), "no annotation")
}

// A plane runs Web Modeler while the spec names it, or while a Hub plane
// finds a Web Modeler process.
func TestRecordWebModeler(t *testing.T) {
	t.Parallel()

	assert.False(t, RecordWebModeler(hubPlane(), nil))
	found := hubPlane()
	assert.True(t, RecordWebModeler(found, []string{"Pod web-modeler-0"}))
	assert.True(t, found.Status.Hub.RanWebModeler)
}

// A reconcile reads the workloads while the spec runs Web Modeler, and while
// the database of Hub has no completed migration.
func TestHubMoveObserved(t *testing.T) {
	t.Parallel()

	assert.True(t, HubMoveObserved(hubPlane(), hubDatabase()))
	migrated := hubPlane()
	migrated.Status.Hub = &v1.HubStatus{MigratedDatabases: []string{hubAddress}}
	assert.False(t, HubMoveObserved(migrated, hubDatabase()))
	assert.True(t, HubMoveObserved(migrated, modelerDatabases().Hub))
	modeler := &v1.CamundaManagementCluster{}
	withWebModeler(modeler)
	assert.True(t, HubMoveObserved(modeler, nil))
	assert.False(t, HubMoveObserved(&v1.CamundaManagementCluster{}, nil))
}

// A datasource URL in hub.restapi.extraEnv decides the address of Hub. A URL
// from a reference is addressed by the reference.
func TestTheDatasourceOverrideDecidesTheAddress(t *testing.T) {
	t.Parallel()

	override := func(env corev1.EnvVar) *v1.WorkloadSpec {
		env.Name = "SPRING_DATASOURCE_URL"
		return &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{env}}
	}
	assert.Equal(t, hubAddress, RestapiDatabaseAddress(hubDatabase(), nil))
	assert.Equal(t, "real.camunda.svc:5432/modeler", RestapiDatabaseAddress(hubDatabase(), override(corev1.EnvVar{
		Value: "jdbc:postgresql://Real.camunda.svc/modeler?sslmode=require",
	})))
	assert.Equal(t, "secret/a/url", RestapiDatabaseAddress(hubDatabase(), override(corev1.EnvVar{
		ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: "a"}, Key: "url",
		}},
	})))
	assert.Equal(t, "configMap/a/url", RestapiDatabaseAddress(hubDatabase(), override(corev1.EnvVar{
		ValueFrom: &corev1.EnvVarSource{ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: "a"}, Key: "url",
		}},
	})))
}

// A JDBC URL with parameters, or without a port, gives the same address as
// the plain URL, also for a bracketed IPv6 host. A URL that the operator
// cannot read keeps its text without the parameters.
func TestDatasourceAddressIgnoresParametersAndTheDefaultPort(t *testing.T) {
	t.Parallel()

	for url, want := range map[string]string{
		"jdbc:postgresql://postgres.camunda.svc:5432/web-modeler":                 modelerAddress,
		"jdbc:postgresql://postgres.camunda.svc:5432/web-modeler?sslmode=require": modelerAddress,
		"jdbc:postgresql://postgres.camunda.svc/web-modeler":                      modelerAddress,
		"jdbc:postgresql://POSTGRES.camunda.svc/web-modeler?ssl=true&x=1":         modelerAddress,
		"jdbc:postgresql://[fd00::1]/web-modeler":                                 "[fd00::1]:5432/web-modeler",
		"jdbc:postgresql://[fd00::1]:5433/web-modeler":                            "[fd00::1]:5433/web-modeler",
	} {
		assert.Equal(t, want, datasourceAddress(restapiReading(url)), url)
	}

	unread := datasourceAddress(restapiReading("jdbc:mysql://mysql.camunda.svc/modeler?password=x"))
	assert.Equal(t, "url/jdbc:mysql://mysql.camunda.svc/modeler", unread)
}

// A restapi process can still run from the Deployment, from each ReplicaSet,
// and from each pod that has not finished, terminating pods included.
func TestRestapiWritersNamesWhatCanStillRun(t *testing.T) {
	t.Parallel()

	terminating := namedPod("modeler-old", corev1.ContainerStatus{})
	terminating.DeletionTimestamp = new(metav1.Now())
	finished := namedPod("modeler-done", corev1.ContainerStatus{})
	finished.Status.Phase = corev1.PodSucceeded
	restapi := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "my-management-web-modeler-restapi"}}
	set := appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: "my-management-web-modeler-restapi-5d8f"}}

	assert.Equal(
		t,
		[]string{
			"Deployment my-management-web-modeler-restapi",
			"ReplicaSet my-management-web-modeler-restapi-5d8f",
			"Pod modeler-old",
		},
		RestapiWriters(restapi, []appsv1.ReplicaSet{set}, []corev1.Pod{terminating, finished}),
	)
	assert.Empty(t, RestapiWriters(nil, nil, []corev1.Pod{finished}))
}

// Running Web Modeler again makes each database need its migration again, so
// a Hub that returns to a migrated database waits for a backup.
func TestWebModelerClearsTheMigratedDatabases(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Status.Hub = &v1.HubStatus{RanWebModeler: true, MigratedDatabases: []string{hubAddress}}
	assert.Equal(t, HubPhaseNormal, pass(mc, hubDatabases(), HubObservation{}).Phase)

	hub := mc.Spec.Hub
	mc.Spec.Hub = nil
	withWebModeler(mc)
	pass(mc, Databases{}, HubObservation{})
	assert.Empty(t, mc.Status.Hub.MigratedDatabases)

	mc.Spec.WebModeler, mc.Spec.Hub = nil, hub
	assert.Equal(t, v1.ReasonAwaitingBackup, pass(mc, hubDatabases(), HubObservation{}).Reason)
}

// A migration pod that still stops, after a suspension or a drain, holds the
// next migration pod back.
func TestAStoppingMigrationPodHoldsTheNextOne(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Status.Hub = &v1.HubStatus{Migration: v1.HubMigrationMigrating, MigrationDatabaseAddress: hubAddress}
	stopping := namedPod("hub-0", corev1.ContainerStatus{})
	stopping.DeletionTimestamp = new(metav1.Now())

	step := DecideHubMigration(mc, hubDatabases(), HubObservation{HubPods: []corev1.Pod{stopping}})
	assert.Equal(t, HubPhaseQuiesce, step.Phase)
	assert.Equal(t, string(component.PrerequisiteNotMet), step.Reason)
	assert.Contains(t, step.Message, "Pod hub-0")
	assert.Equal(t, v1.HubMigrationMigrating, step.Record)
	assert.True(t, step.Polls)
	assert.Equal(t, HubPhaseMigrate, DecideHubMigration(mc, hubDatabases(), HubObservation{}).Phase)

	// A finished pod cannot write, also while it waits for its removal.
	evicted := namedPod("hub-evicted", corev1.ContainerStatus{})
	evicted.Status.Phase = corev1.PodFailed
	evicted.DeletionTimestamp = new(metav1.Now())
	replacement := namedPod("hub-1", corev1.ContainerStatus{})
	pods := HubObservation{HubPods: []corev1.Pod{evicted, replacement}}
	assert.Equal(t, HubPhaseMigrate, DecideHubMigration(mc, hubDatabases(), pods).Phase)
}

// A confirmation belongs to the database that the move records in the pass
// that sees it, also while the move waits for writers. When that database
// changes, the confirmation is spent.
func TestAConfirmationBelongsToTheDatabaseOfItsPass(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Status.Hub = &v1.HubStatus{RanWebModeler: true}
	mc.Annotations = backupTaken()
	writers := HubObservation{WebModeler: []string{"Pod web-modeler-0"}}

	assert.Equal(t, string(component.PrerequisiteNotMet), pass(mc, hubDatabases(), writers).Reason)
	assert.Equal(t, hubAddress, mc.Status.Hub.MigrationDatabaseAddress)
	assert.Empty(t, mc.Status.Hub.Migration)
	assert.Contains(t, mc.Annotations, HubMigrationBackupAnnotation)

	pass(mc, modelerDatabases(), writers)
	assert.NotContains(t, mc.Annotations, HubMigrationBackupAnnotation)
	assert.Equal(t, modelerAddress, mc.Status.Hub.MigrationDatabaseAddress)
	assert.Equal(t, v1.ReasonAwaitingBackup, pass(mc, modelerDatabases(), HubObservation{}).Reason)
}

// Each migration that stopped before it completed stays named, also when Hub
// leaves the plane or moves twice, until that migration completes.
func TestStoppedMigrationsStayNamed(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Status.Hub = &v1.HubStatus{
		RanWebModeler:            true,
		Migration:                v1.HubMigrationMigrating,
		MigrationDatabaseAddress: hubAddress,
	}
	hub := mc.Spec.Hub
	mc.Spec.Hub = nil
	pass(mc, Databases{}, HubObservation{})
	assert.Equal(t, []string{hubAddress}, mc.Status.Hub.InterruptedDatabases)

	mc.Spec.Hub = hub
	mc.Annotations = backupTaken()
	assert.Equal(t, HubPhaseMigrate, pass(mc, modelerDatabases(), HubObservation{}).Phase)
	third := Databases{Hub: &Database{Host: "postgres.camunda.svc", Port: 5432, Name: "third"}}
	step := pass(mc, third, HubObservation{})
	assert.Equal(t, []string{hubAddress, modelerAddress}, mc.Status.Hub.InterruptedDatabases)
	assert.Contains(t, step.Message, "The migration of the database at "+hubAddress+" stopped")
	assert.Contains(t, step.Message, "The migration of the database at "+modelerAddress+" stopped")
}

// A Hub that moves from an unfinished migration to a migrated database serves
// there, and keeps naming the database whose migration stopped.
func TestAMoveToAMigratedDatabaseKeepsTheStoppedMigration(t *testing.T) {
	t.Parallel()

	mc := hubPlane()
	mc.Status.Hub = &v1.HubStatus{
		RanWebModeler: true, Migration: v1.HubMigrationMigrating, MigrationDatabaseAddress: modelerAddress,
		MigratedDatabases: []string{hubAddress},
	}

	assert.Equal(t, HubPhaseNormal, pass(mc, hubDatabases(), HubObservation{}).Phase)
	assert.Equal(t, []string{modelerAddress}, mc.Status.Hub.InterruptedDatabases)

	back := pass(mc, modelerDatabases(), HubObservation{})
	assert.Equal(t, v1.ReasonAwaitingBackup, back.Reason)
	assert.Contains(t, back.Message, "The migration of the database at "+modelerAddress+
		" stopped before it completed. Keep the backup from before it")
}
