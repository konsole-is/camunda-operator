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
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// modelerAddress is the address of the database that Web Modeler ran on in
// these tests.
const modelerAddress = "postgres.camunda.svc:5432/web-modeler"

// movingPlane is a plane whose spec.hub names the database that Web Modeler
// ran on, with the migration at recorded.
func movingPlane(recorded v1.HubMigrationPhase, annotations map[string]string) *v1.CamundaManagementCluster {
	mc := &v1.CamundaManagementCluster{ObjectMeta: metav1.ObjectMeta{
		Name: "my-management", Namespace: fixtureNamespace, Annotations: annotations,
	}}
	withHub(mc)
	mc.Spec.Hub.DatabaseConfigRef = "modeler-db"
	mc.Status.Hub = &v1.HubStatus{
		WebModelerDatabases: modelerRecord(),
		Migration:           recorded, MigrationDatabaseAddress: modelerAddress,
	}

	return mc
}

// modelerRecord is the record of a Web Modeler that ran on modeler-db.
func modelerRecord() []v1.WebModelerDatabase {
	return []v1.WebModelerDatabase{{Name: "modeler-db", Address: modelerAddress}}
}

// modelerDatabases are the resolved databases of a Hub on the database of
// Web Modeler.
func modelerDatabases() Databases {
	return Databases{Hub: &Database{Host: "postgres.camunda.svc", Port: 5432, Name: "web-modeler"}}
}

// otherDatabases are the resolved databases of a Hub on a database of its own.
func otherDatabases() Databases {
	return Databases{Hub: hubDatabase()}
}

// backupTaken is the annotation that confirms the backup.
func backupTaken() map[string]string {
	return map[string]string{HubMigrationBackupAnnotation: "true"}
}

// namedPod is a pod called name whose restapi container reads the database
// of Web Modeler and carries status.
func namedPod(name string, status corev1.ContainerStatus) corev1.Pod {
	status.Name = restapiContainer

	return corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: fixtureNamespace},
		Spec:       restapiReading("jdbc:postgresql://" + modelerAddress),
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

// readyPod is a pod called name that passes its readiness probe.
func readyPod(name string) corev1.Pod {
	pod := namedPod(name, corev1.ContainerStatus{Ready: true})
	pod.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}

	return pod
}

// A plane without Hub, or a Hub with nothing of Web Modeler to migrate, renders
// Hub as the spec asks and reads no pod.
func TestDecideHubMigrationRendersHubWhenNothingWaits(t *testing.T) {
	t.Parallel()

	fresh := movingPlane("", nil)
	fresh.Status.Hub = nil
	otherDatabase := movingPlane("", nil)
	otherDatabase.Spec.Hub.DatabaseConfigRef = "hub-db"

	for name, tc := range map[string]struct {
		mc        *v1.CamundaManagementCluster
		databases Databases
		record    v1.HubMigrationPhase
	}{
		"a plane that never ran Web Modeler": {
			mc: fresh, databases: modelerDatabases(), record: v1.HubMigrationCompleted,
		},
		"a completed move": {
			mc: movingPlane(v1.HubMigrationCompleted, nil), databases: modelerDatabases(), record: v1.HubMigrationCompleted,
		},
		"another database than Web Modeler": {mc: otherDatabase, databases: otherDatabases(), record: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.False(t, HubMigrationPending(tc.mc, tc.databases.Hub))
			step := DecideHubMigration(tc.mc, tc.databases, HubObservation{})
			assert.Equal(t, HubMigration{Phase: HubPhaseNormal, Record: tc.record}, step)
		})
	}

	assert.Equal(t, HubMigration{}, DecideHubMigration(&v1.CamundaManagementCluster{}, Databases{}, HubObservation{}))
}

// Hub runs no workload while anything of Web Modeler can still run, with or
// without the backup annotation, before a move and after a completed one. It
// does not ask for a backup then, and status.hub.migration does not read
// Quiesced before Web Modeler is gone.
func TestDecideHubMigrationHoldsHubWhileWebModelerCanRun(t *testing.T) {
	t.Parallel()

	fresh := movingPlane("", nil)
	fresh.Status.Hub = nil
	left := []string{"Deployment my-management-web-modeler-restapi", "Pod modeler-old"}

	for name, tc := range map[string]struct {
		mc     *v1.CamundaManagementCluster
		record v1.HubMigrationPhase
	}{
		"a move without the annotation": {mc: movingPlane("", nil), record: ""},
		"a move with the annotation":    {mc: movingPlane("", backupTaken()), record: ""},
		"a recorded quiesce":            {mc: movingPlane(v1.HubMigrationQuiesced, nil), record: ""},
		"a started migration":           {mc: movingPlane(v1.HubMigrationMigrating, nil), record: v1.HubMigrationMigrating},
		"a plane with no record":        {mc: fresh, record: ""},
		"a completed move":              {mc: movingPlane(v1.HubMigrationCompleted, nil), record: v1.HubMigrationCompleted},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			step := DecideHubMigration(tc.mc, modelerDatabases(), HubObservation{WebModeler: left})
			assert.Equal(t, HubPhaseQuiesce, step.Phase)
			assert.Equal(t, string(component.PrerequisiteNotMet), step.Reason)
			assert.Contains(t, step.Message, "Deployment my-management-web-modeler-restapi, Pod modeler-old")
			assert.NotContains(t, step.Message, "then set the annotation")
			assert.Equal(t, tc.record, step.Record)
			assert.True(t, step.Polls)
		})
	}
}

// Hub on the database of Web Modeler waits at Quiesce for the backup once Web
// Modeler is gone, and tells the user what to back up and which annotation to
// set.
func TestDecideHubMigrationAwaitsTheBackup(t *testing.T) {
	t.Parallel()

	for name, annotations := range map[string]map[string]string{
		"no annotation":    nil,
		"a value of false": {HubMigrationBackupAnnotation: "false"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mc := movingPlane("", annotations)
			assert.True(t, HubMigrationPending(mc, modelerDatabases().Hub))

			step := DecideHubMigration(mc, modelerDatabases(), HubObservation{})
			assert.Equal(t, HubPhaseQuiesce, step.Phase)
			assert.Equal(t, v1.ReasonAwaitingBackup, step.Reason)
			assert.Contains(t, step.Message, "the database at "+modelerAddress)
			assert.Contains(t, step.Message, `camunda.io/hub-migration-backup-taken: "true"`)
			assert.Equal(t, v1.HubMigrationQuiesced, step.Record)
			assert.False(t, step.Polls, "the annotation is an edit of the plane, which a watch reports")
		})
	}
}

// The move is detected by the database, so a second DatabaseConfig of the
// database of Web Modeler does not skip the backup.
func TestHubMigrationPendingFollowsTheDatabase(t *testing.T) {
	t.Parallel()

	alias := movingPlane("", nil)
	alias.Spec.Hub.DatabaseConfigRef = "another-name"
	assert.True(t, HubMigrationPending(alias, modelerDatabases().Hub), "same database, another DatabaseConfig")

	moved := movingPlane("", nil)
	assert.True(t, HubMigrationPending(moved, otherDatabases().Hub), "same DatabaseConfig, moved database")

	other := movingPlane("", nil)
	other.Spec.Hub.DatabaseConfigRef = "another-name"
	assert.False(t, HubMigrationPending(other, otherDatabases().Hub))
}

// With the backup confirmed and Web Modeler gone, one Hub pod migrates. A
// started migration keeps going when the annotation goes.
func TestDecideHubMigrationMigrates(t *testing.T) {
	t.Parallel()

	for name, mc := range map[string]*v1.CamundaManagementCluster{
		"the backup confirmed":              movingPlane(v1.HubMigrationQuiesced, backupTaken()),
		"a started move without annotation": movingPlane(v1.HubMigrationMigrating, nil),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			step := DecideHubMigration(mc, modelerDatabases(), HubObservation{
				HubPods: []corev1.Pod{namedPod("hub-0", corev1.ContainerStatus{})},
			})
			assert.Equal(t, HubPhaseMigrate, step.Phase)
			assert.Equal(t, v1.ReasonMigrating, step.Reason)
			assert.Contains(t, step.Message, "the database at "+modelerAddress)
			assert.Equal(t, v1.HubMigrationMigrating, step.Record)
			assert.True(t, step.Polls)
		})
	}
}

// The migration completes when a Hub restapi pod is ready. A ready pod that
// terminates does not complete it.
func TestDecideHubMigrationCompletesOnAReadyHubPod(t *testing.T) {
	t.Parallel()

	mc := movingPlane(v1.HubMigrationMigrating, nil)

	step := DecideHubMigration(mc, modelerDatabases(), HubObservation{HubPods: []corev1.Pod{readyPod("hub-0")}})
	assert.Equal(t, HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}, step)

	leaving := readyPod("hub-0")
	leaving.DeletionTimestamp = new(metav1.Now())
	step = DecideHubMigration(mc, modelerDatabases(), HubObservation{HubPods: []corev1.Pod{leaving}})
	assert.Equal(t, HubPhaseMigrate, step.Phase)
}

// Only a ready pod on the database of the move completes it, and a serving
// pod counts. A ready Hub pod of another database does not.
func TestDecideHubMigrationCompletesOnlyOnTheTargetDatabase(t *testing.T) {
	t.Parallel()

	mc := movingPlane(v1.HubMigrationMigrating, backupTaken())
	elsewhere := readyPod("hub-old")
	elsewhere.Spec = restapiReading("jdbc:postgresql://other.camunda.svc:5432/hub")

	step := DecideHubMigration(mc, modelerDatabases(), HubObservation{HubPods: []corev1.Pod{elsewhere}})
	assert.Equal(t, HubPhaseMigrate, step.Phase)

	serving := readyPod("hub-serving")
	serving.Labels = map[string]string{HubServingLabel: "true"}
	step = DecideHubMigration(
		mc, modelerDatabases(), HubObservation{HubPods: []corev1.Pod{elsewhere, serving}},
	)
	assert.Equal(t, HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}, step)

	retargeted := movingPlane(v1.HubMigrationQuiesced, backupTaken())
	step = DecideHubMigration(retargeted, modelerDatabases(), HubObservation{HubPods: []corev1.Pod{elsewhere}})
	assert.Equal(t, HubPhaseMigrate, step.Phase, "a running Hub of another database is no migration")
}

// The address follows a datasource URL that the workload block sets, for the
// record of Web Modeler and for the database of Hub alike.
func TestTheDatasourceOverrideDecidesTheDatabase(t *testing.T) {
	t.Parallel()

	override := &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{{
		Name: "SPRING_DATASOURCE_URL", Value: "jdbc:postgresql://Real.camunda.svc/modeler?sslmode=require",
	}}}
	assert.Equal(t, "real.camunda.svc:5432/modeler", RestapiDatabaseAddress(hubDatabase(), override))
	assert.Equal(t, DatabaseAddress(hubDatabase()), RestapiDatabaseAddress(hubDatabase(), nil))

	modeler := &v1.CamundaManagementCluster{}
	withWebModeler(modeler)
	modeler.Spec.WebModeler.Restapi = override
	SetWebModelerDatabase(modeler, Databases{WebModeler: hubDatabase()}, nil)
	assert.Equal(
		t,
		[]v1.WebModelerDatabase{
			{Name: modeler.Spec.WebModeler.DatabaseConfigRef, Address: "real.camunda.svc:5432/modeler"},
		},
		modeler.Status.Hub.WebModelerDatabases,
	)

	hub := movingPlane("", nil)
	hub.Spec.Hub.DatabaseConfigRef = "another-name"
	hub.Status.Hub.WebModelerDatabases[0].Address = "real.camunda.svc:5432/modeler"
	assert.False(t, HubMigrationPending(hub, otherDatabases().Hub))
	hub.Spec.Hub.Restapi = override
	assert.True(t, HubMigrationPending(hub, otherDatabases().Hub))
}

// A datasource URL from a reference is addressed by the reference. A
// migration that completed through one Secret does not cover the database
// that another Secret names.
func TestADatasourceReferenceIsAddressedByTheReference(t *testing.T) {
	t.Parallel()

	reference := func(secret string) *v1.WorkloadSpec {
		return &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{{
			Name: "SPRING_DATASOURCE_URL",
			ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: secret}, Key: "url",
			}},
		}}}
	}
	assert.Equal(t, "secret/a/url", RestapiDatabaseAddress(hubDatabase(), reference("a")))
	assert.Equal(
		t,
		"configMap/a/url",
		RestapiDatabaseAddress(hubDatabase(), &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{{
			Name: "SPRING_DATASOURCE_URL",
			ValueFrom: &corev1.EnvVarSource{ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: "a"}, Key: "url",
			}},
		}}}),
	)

	mc := movingPlane(v1.HubMigrationMigrating, nil)
	mc.Spec.Hub.Restapi = reference("a")
	mc.Status.Hub.WebModelerDatabases = []v1.WebModelerDatabase{
		{Name: "modeler-db", Address: "secret/a/url"}, {Address: "secret/b/url"},
	}
	mc.Status.Hub.MigrationDatabaseAddress = "secret/a/url"
	pod := readyPod("hub-0")
	pod.Spec.Containers[0].Env = reference("a").ExtraEnv
	done := DecideHubMigration(mc, modelerDatabases(), HubObservation{HubPods: []corev1.Pod{pod}})
	assert.Equal(t, HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}, done)
	SetHubStatus(mc, done, true)

	mc.Spec.Hub.Restapi = reference("b")
	assert.True(t, RetargetHubMove(mc, modelerDatabases().Hub))
	step := DecideHubMigration(mc, modelerDatabases(), HubObservation{})
	assert.Equal(t, v1.ReasonAwaitingBackup, step.Reason)
	assert.Contains(t, step.Message, "the database at secret/b/url,")
}

// A JDBC URL with parameters, or without a port, gives the same address as
// the plain URL. A URL that the operator cannot read keeps its text without
// the parameters.
func TestDatasourceAddressIgnoresParametersAndTheDefaultPort(t *testing.T) {
	t.Parallel()

	for url, want := range map[string]string{
		"jdbc:postgresql://postgres.camunda.svc:5432/web-modeler":                 modelerAddress,
		"jdbc:postgresql://postgres.camunda.svc:5432/web-modeler?sslmode=require": modelerAddress,
		"jdbc:postgresql://postgres.camunda.svc/web-modeler":                      modelerAddress,
		"jdbc:postgresql://POSTGRES.camunda.svc/web-modeler?ssl=true&x=1":         modelerAddress,
	} {
		assert.Equal(t, want, datasourceAddress(restapiReading(url)), url)
	}

	unread := datasourceAddress(restapiReading("jdbc:mysql://mysql.camunda.svc/modeler?password=x"))
	assert.Equal(t, "url/jdbc:mysql://mysql.camunda.svc/modeler", unread)
	noDatabase := datasourceAddress(restapiReading("jdbc:postgresql://postgres.camunda.svc"))
	assert.Equal(t, "url/jdbc:postgresql://postgres.camunda.svc", noDatabase)
}

// A failed migration pod puts its failure in the message and keeps the plane
// in Migrate. A container that is still being created has not failed.
func TestDecideHubMigrationReportsAFailedPod(t *testing.T) {
	t.Parallel()

	mc := movingPlane(v1.HubMigrationMigrating, backupTaken())
	decide := func(pod corev1.Pod) HubMigration {
		return DecideHubMigration(mc, modelerDatabases(), HubObservation{HubPods: []corev1.Pod{pod}})
	}

	step := decide(namedPod("hub-0", corev1.ContainerStatus{
		RestartCount: 3,
		LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
			ExitCode: 1, Reason: "Error", Message: "Flyway migration V20260611 failed",
		}},
	}))
	assert.Equal(t, HubPhaseMigrate, step.Phase)
	assert.Equal(t, v1.ReasonMigrating, step.Reason)
	assert.Contains(t, step.Message, "hub-0 restarted 3 times")
	assert.Contains(t, step.Message, "exit code 1")
	assert.Contains(t, step.Message, "Flyway migration V20260611 failed")
	assert.Contains(t, step.Message, "does not roll back")

	pulling := decide(namedPod("hub-1", corev1.ContainerStatus{State: corev1.ContainerState{
		Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "image not found"},
	}}))
	assert.Contains(t, pulling.Message, "ImagePullBackOff image not found")

	creating := decide(namedPod("hub-2", corev1.ContainerStatus{State: corev1.ContainerState{
		Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating"},
	}}))
	assert.NotContains(t, creating.Message, "failed")

	ended := decide(namedPod("hub-3", corev1.ContainerStatus{State: corev1.ContainerState{
		Terminated: &corev1.ContainerStateTerminated{ExitCode: 1, Reason: "Error", Message: "Flyway failed"},
	}}))
	assert.Contains(t, ended.Message, "hub-3 ended with exit code 1 (Error) Flyway failed")
	assert.Contains(t, ended.Message, "does not roll back")
}

// A backup confirmation belongs to the database that the move records. When
// a pending move reads another database, in any step before Completed, it
// starts again at the backup of that database, and a fresh confirmation then
// starts the migration there. A Hub that an alias moves to a database without
// Web Modeler data serves there, and a later return to the database of Web
// Modeler waits for a backup again. So does a return after a migration that
// completed on another database, or on one that a datasource reference names.
func TestAHubMoveToAnotherDatabaseAsksForItsBackup(t *testing.T) {
	t.Parallel()

	// pass runs the steps of one reconcile in the order of the controller.
	pass := func(mc *v1.CamundaManagementCluster, databases Databases, seen HubObservation) HubMigration {
		if SpentHubBackup(mc, databases.Hub) {
			delete(mc.Annotations, HubMigrationBackupAnnotation)
		}
		RetargetHubMove(mc, databases.Hub)

		return DecideHubMigration(mc, databases, seen)
	}
	moved := Databases{Hub: &Database{Host: "postgres-b.camunda.svc", Port: 5432, Name: "web-modeler"}}
	movedAddress := "postgres-b.camunda.svc:5432/web-modeler"
	reference := &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{{
		Name:      "SPRING_DATASOURCE_URL",
		ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{Key: "url"}},
	}}}

	for _, tc := range []struct {
		name      string
		recorded  v1.HubMigrationPhase
		suspended bool
		writers   []string
		restapi   *v1.WorkloadSpec
		reason    string
		record    v1.HubMigrationPhase
		address   string
	}{
		{name: "awaiting the backup", recorded: v1.HubMigrationQuiesced,
			reason: v1.ReasonAwaitingBackup, record: v1.HubMigrationQuiesced, address: movedAddress},
		{name: "suspended", recorded: v1.HubMigrationQuiesced, suspended: true,
			record: v1.HubMigrationQuiesced, address: movedAddress},
		{name: "migrating", recorded: v1.HubMigrationMigrating,
			reason: v1.ReasonAwaitingBackup, record: v1.HubMigrationQuiesced, address: movedAddress},
		{name: "Web Modeler left", writers: []string{"pod/web-modeler-0"},
			reason: string(component.PrerequisiteNotMet), address: movedAddress},
		{name: "a datasource reference", recorded: v1.HubMigrationQuiesced, restapi: reference,
			reason: v1.ReasonAwaitingBackup, record: v1.HubMigrationQuiesced, address: "secret//url"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mc := movingPlane(tc.recorded, backupTaken())
			mc.Spec.Suspend = tc.suspended
			mc.Spec.Hub.Restapi = tc.restapi

			step := pass(mc, moved, HubObservation{WebModeler: tc.writers})
			assert.Equal(t, HubPhaseQuiesce, step.Phase)
			assert.Equal(t, tc.reason, step.Reason)
			assert.Equal(t, tc.record, step.Record)
			assert.NotContains(t, mc.Annotations, HubMigrationBackupAnnotation)
			assert.Equal(t, modelerRecord(), mc.Status.Hub.WebModelerDatabases)
			assert.Equal(t, tc.address, mc.Status.Hub.MigrationDatabaseAddress)
			if tc.reason == v1.ReasonAwaitingBackup {
				assert.Contains(t, step.Message, hubDatabaseName(tc.address))
			}

			mc.Spec.Suspend = false
			mc.Status.Hub.Migration = step.Record
			mc.Annotations = backupTaken()
			if tc.record != v1.HubMigrationQuiesced {
				gate := pass(mc, moved, HubObservation{})
				assert.Equal(t, v1.HubMigrationQuiesced, gate.Record)
				mc.Status.Hub.Migration = gate.Record
			}
			assert.Equal(t, HubPhaseMigrate, pass(mc, moved, HubObservation{}).Phase)
		})
	}

	alias := movingPlane(v1.HubMigrationMigrating, nil)
	alias.Spec.Hub.DatabaseConfigRef = "alias-db"
	fresh := Databases{Hub: &Database{Host: "postgres-c.camunda.svc", Port: 5432, Name: "hub"}}
	serving := pass(alias, fresh, HubObservation{})
	assert.Equal(t, HubMigration{Phase: HubPhaseNormal}, serving)
	SetHubStatus(alias, serving, true)
	assert.Equal(t, modelerRecord(), alias.Status.Hub.WebModelerDatabases)
	assert.Empty(t, alias.Status.Hub.Migration)
	assert.Equal(t, v1.ReasonAwaitingBackup, pass(alias, modelerDatabases(), HubObservation{}).Reason)

	for _, completed := range []string{movedAddress, "secret/datasource/url"} {
		elsewhere := movingPlane(v1.HubMigrationCompleted, nil)
		elsewhere.Status.Hub.MigrationDatabaseAddress = completed
		elsewhere.Spec.Hub.DatabaseConfigRef = "alias-db"
		assert.Equal(
			t,
			v1.ReasonAwaitingBackup,
			pass(elsewhere, modelerDatabases(), HubObservation{}).Reason,
			completed,
		)
	}

	same := movingPlane(v1.HubMigrationMigrating, nil)
	assert.Equal(t, HubPhaseMigrate, pass(same, modelerDatabases(), HubObservation{}).Phase)
	assert.Equal(t, modelerRecord(), same.Status.Hub.WebModelerDatabases)
}

// A Hub process of an earlier start can still write the database that a
// backup covers. A move that goes back to the gate asks for the backup only
// once the Hub processes are gone.
func TestTheBackupGateWaitsForEarlierHubProcesses(t *testing.T) {
	t.Parallel()

	moved := Databases{Hub: &Database{Host: "postgres-b.camunda.svc", Port: 5432, Name: "web-modeler"}}
	left := HubObservation{Hub: []string{"Pod hub-0"}}
	pass := func(mc *v1.CamundaManagementCluster, databases Databases, seen HubObservation) HubMigration {
		if SpentHubBackup(mc, databases.Hub) {
			delete(mc.Annotations, HubMigrationBackupAnnotation)
		}
		RetargetHubMove(mc, databases.Hub)
		step := DecideHubMigration(mc, databases, seen)
		mc.Status.Hub.Migration = step.Record

		return step
	}

	mc := movingPlane(v1.HubMigrationMigrating, nil)
	assert.Equal(t, HubPhaseMigrate, pass(mc, modelerDatabases(), left).Phase)

	for _, databases := range []Databases{moved, modelerDatabases()} {
		step := pass(mc, databases, left)
		assert.Equal(t, HubPhaseQuiesce, step.Phase)
		assert.Equal(t, string(component.PrerequisiteNotMet), step.Reason)
		assert.Contains(t, step.Message, "Left: Pod hub-0")
		assert.Empty(t, step.Record)
		assert.True(t, step.Polls)
	}

	gate := pass(mc, modelerDatabases(), HubObservation{})
	assert.Equal(t, v1.ReasonAwaitingBackup, gate.Reason)
	assert.Equal(t, v1.HubMigrationQuiesced, gate.Record)

	mc.Annotations = backupTaken()
	assert.Equal(t, HubPhaseMigrate, pass(mc, modelerDatabases(), HubObservation{}).Phase)
}

// A backup that is confirmed before the gate first asks for it starts the
// migration only after one pass at the gate.
func TestAConfirmedMoveSpendsOnePassAtTheGate(t *testing.T) {
	t.Parallel()

	mc := movingPlane("", backupTaken())
	gate := DecideHubMigration(mc, modelerDatabases(), HubObservation{})
	assert.Equal(t, HubPhaseQuiesce, gate.Phase)
	assert.Equal(t, v1.ReasonMigrating, gate.Reason)
	assert.Equal(t, v1.HubMigrationQuiesced, gate.Record)
	assert.True(t, gate.Polls)

	mc.Status.Hub.Migration = gate.Record
	assert.Equal(t, HubPhaseMigrate, DecideHubMigration(mc, modelerDatabases(), HubObservation{}).Phase)
}

// A suspended plane starts no migration, keeps a started one where it is, and
// reports neither, so that it reads as suspended and nothing polls it.
func TestDecideHubMigrationOnASuspendedPlane(t *testing.T) {
	t.Parallel()

	suspend := func(mc *v1.CamundaManagementCluster) *v1.CamundaManagementCluster {
		mc.Spec.Suspend = true
		return mc
	}

	assert.Equal(
		t,
		HubMigration{Phase: HubPhaseQuiesce, Record: v1.HubMigrationQuiesced},
		DecideHubMigration(
			suspend(movingPlane(v1.HubMigrationQuiesced, backupTaken())),
			modelerDatabases(),
			HubObservation{},
		),
	)
	assert.Equal(
		t,
		HubMigration{Phase: HubPhaseMigrate, Record: v1.HubMigrationMigrating},
		DecideHubMigration(suspend(movingPlane(v1.HubMigrationMigrating, nil)), modelerDatabases(), HubObservation{}),
	)
	assert.Equal(
		t,
		HubMigration{Phase: HubPhaseQuiesce},
		DecideHubMigration(
			suspend(movingPlane("", nil)), modelerDatabases(), HubObservation{WebModeler: []string{"Pod modeler-0"}},
		),
	)
}

// The restapi Deployment, each of its ReplicaSets, and each pod that can still
// run, terminating pods included, can write the Web Modeler database. A pod
// that finished for good writes nothing.
func TestRestapiWritersNamesWhatCanStillRun(t *testing.T) {
	t.Parallel()

	terminating := namedPod("modeler-old", corev1.ContainerStatus{})
	terminating.DeletionTimestamp = new(metav1.Now())
	finished := namedPod("modeler-done", corev1.ContainerStatus{})
	finished.Status.Phase = corev1.PodSucceeded
	restapi := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "my-management-web-modeler-restapi"}}
	set := appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: "my-management-web-modeler-restapi-5d8f"}}

	names, specs := RestapiWriters(restapi, []appsv1.ReplicaSet{set}, []corev1.Pod{terminating, finished})
	assert.Equal(
		t,
		[]string{
			"Deployment my-management-web-modeler-restapi",
			"ReplicaSet my-management-web-modeler-restapi-5d8f",
			"Pod modeler-old",
		},
		names,
	)
	assert.Len(t, specs, 3)
	names, specs = RestapiWriters(nil, nil, []corev1.Pod{finished})
	assert.Empty(t, names)
	assert.Empty(t, specs)
}

// After the migration completed, a finished Web Modeler pod is no writer and
// adds no database, on any database. A Web Modeler pod that still runs on the migrated database
// holds Hub, and adds nothing either, so no pass writes the record again.
func TestACompletedMoveIgnoresWebModelerPodsOnTheMigratedDatabase(t *testing.T) {
	t.Parallel()

	pass := func(mc *v1.CamundaManagementCluster, pods []corev1.Pod) (bool, HubMigration) {
		names, specs := RestapiWriters(nil, nil, pods)
		changed := SetWebModelerDatabase(mc, modelerDatabases(), specs)
		step := DecideHubMigration(mc, modelerDatabases(), HubObservation{WebModeler: names})
		SetHubStatus(mc, step, true)

		return changed, step
	}
	mc := movingPlane(v1.HubMigrationCompleted, nil)
	mc.Status.Hub.WebModelerDatabases = nil
	want := mc.Status.Hub.DeepCopy()

	finished := namedPod("modeler-done", corev1.ContainerStatus{})
	finished.Status.Phase = corev1.PodSucceeded
	failedElsewhere := namedPod("modeler-old", corev1.ContainerStatus{})
	failedElsewhere.Spec = restapiReading("jdbc:postgresql://old.camunda.svc:5432/modeler")
	failedElsewhere.Status.Phase = corev1.PodFailed
	for range 2 {
		changed, step := pass(mc, []corev1.Pod{finished, failedElsewhere})
		assert.False(t, changed)
		assert.Equal(t, HubPhaseNormal, step.Phase)
		assert.Equal(t, want, mc.Status.Hub)
	}

	running := namedPod("modeler-0", corev1.ContainerStatus{})
	changed, step := pass(mc, []corev1.Pod{running})
	assert.False(t, changed)
	assert.Equal(t, HubPhaseQuiesce, step.Phase)
	assert.Equal(t, string(component.PrerequisiteNotMet), step.Reason)
	assert.Equal(t, want, mc.Status.Hub)
}

// While Web Modeler is in the spec, status.hub adds its DatabaseConfig and
// its database before it applies, keeps the databases of earlier runs, and
// holds no move. An unchanged record needs no write.
func TestSetWebModelerDatabaseRecordsWebModeler(t *testing.T) {
	t.Parallel()

	mc := &v1.CamundaManagementCluster{}
	withWebModeler(mc)
	old := v1.WebModelerDatabase{Name: "old-db"}
	mc.Status.Hub = &v1.HubStatus{
		WebModelerDatabases: []v1.WebModelerDatabase{old},
		Migration:           v1.HubMigrationCompleted,
	}
	databases := Databases{WebModeler: &Database{Host: "postgres.camunda.svc", Port: 5432, Name: "web-modeler"}}

	assert.True(t, SetWebModelerDatabase(mc, databases, nil))
	want := &v1.HubStatus{WebModelerDatabases: []v1.WebModelerDatabase{
		old, {Name: mc.Spec.WebModeler.DatabaseConfigRef, Address: modelerAddress},
	}}
	assert.Equal(t, want, mc.Status.Hub)
	assert.False(t, SetWebModelerDatabase(mc, databases, nil))
}

// A Hub plane beside a Web Modeler restapi Deployment that still exists adds
// the database of that Deployment, or the database of Hub when the Deployment
// names none. Without the Deployment, nothing changes.
func TestSetWebModelerDatabaseRecordsALeftoverWebModeler(t *testing.T) {
	t.Parallel()

	leftover := func(env ...corev1.EnvVar) []corev1.PodSpec {
		return []corev1.PodSpec{{Containers: []corev1.Container{{Name: restapiContainer, Env: env}}}}
	}
	plane := func() *v1.CamundaManagementCluster {
		mc := &v1.CamundaManagementCluster{}
		withHub(mc)
		return mc
	}

	named := plane()
	assert.True(t, SetWebModelerDatabase(named, otherDatabases(), leftover(corev1.EnvVar{
		Name: "SPRING_DATASOURCE_URL", Value: "jdbc:postgresql://" + modelerAddress,
	})))
	assert.Equal(t, []v1.WebModelerDatabase{{Address: modelerAddress}}, named.Status.Hub.WebModelerDatabases)

	unnamed := plane()
	assert.True(t, SetWebModelerDatabase(unnamed, otherDatabases(), leftover()))
	unnamedRecord := []v1.WebModelerDatabase{{Address: DatabaseAddress(hubDatabase())}}
	assert.Equal(t, unnamedRecord, unnamed.Status.Hub.WebModelerDatabases)

	withOptions := plane()
	assert.True(t, SetWebModelerDatabase(withOptions, otherDatabases(), leftover(corev1.EnvVar{
		Name: "SPRING_DATASOURCE_URL", Value: "jdbc:postgresql://postgres.camunda.svc/web-modeler?sslmode=require",
	})))
	assert.True(t, HubMigrationPending(retargeted(withOptions), modelerDatabases().Hub))

	gone := plane()
	assert.False(t, SetWebModelerDatabase(gone, otherDatabases(), nil))
	assert.Nil(t, gone.Status.Hub)

	recorded := movingPlane(v1.HubMigrationCompleted, nil)
	assert.True(t, SetWebModelerDatabase(recorded, otherDatabases(), leftover()))
	assert.Equal(t, append(modelerRecord(), unnamedRecord...), recorded.Status.Hub.WebModelerDatabases)
	assert.False(t, SetWebModelerDatabase(recorded, otherDatabases(), leftover()))
}

// A Web Modeler Deployment can read an older database than the record names.
// The database of that Deployment joins the record, so a move to Hub on the
// old database waits for a backup.
func TestSetWebModelerDatabaseFollowsTheDatabaseThatStillRuns(t *testing.T) {
	t.Parallel()

	mc := movingPlane("", nil)
	mc.Status.Hub = &v1.HubStatus{
		WebModelerDatabases: []v1.WebModelerDatabase{{Name: "new-db", Address: "new.camunda.svc:5432/modeler"}},
	}
	mc.Spec.Hub.DatabaseConfigRef = "old-db"
	old := []corev1.PodSpec{restapiReading("jdbc:postgresql://" + modelerAddress)}

	assert.False(t, HubMigrationPending(mc, modelerDatabases().Hub))
	assert.True(t, SetWebModelerDatabase(mc, modelerDatabases(), old))
	want := []v1.WebModelerDatabase{
		{Name: "new-db", Address: "new.camunda.svc:5432/modeler"}, {Address: modelerAddress},
	}
	assert.Equal(t, want, mc.Status.Hub.WebModelerDatabases)
	assert.True(t, HubMigrationPending(mc, modelerDatabases().Hub))
	assert.False(t, SetWebModelerDatabase(mc, modelerDatabases(), old), "the same database needs no write")
}

// During a rollout of Web Modeler from one database to another, the
// Deployment names the new database while an old pod still writes the old one.
// A move to Hub on the old database waits for a backup.
func TestSetWebModelerDatabaseFollowsAnOldPodOfARollout(t *testing.T) {
	t.Parallel()

	mc := movingPlane("", nil)
	mc.Status.Hub = &v1.HubStatus{
		WebModelerDatabases: []v1.WebModelerDatabase{{Name: "new-db", Address: "new.camunda.svc:5432/modeler"}},
	}
	mc.Spec.Hub.DatabaseConfigRef = "old-db"
	rollout := []corev1.PodSpec{
		restapiReading("jdbc:postgresql://new.camunda.svc:5432/modeler"),
		restapiReading("jdbc:postgresql://" + modelerAddress),
	}

	assert.True(t, SetWebModelerDatabase(mc, modelerDatabases(), rollout))
	assert.True(t, HubMigrationPending(mc, modelerDatabases().Hub))
	step := DecideHubMigration(mc, modelerDatabases(), HubObservation{})
	assert.Equal(t, v1.ReasonAwaitingBackup, step.Reason)
}

// During a rollout of Web Modeler from one database to another, a Hub on the
// old database migrates it. The new database keeps its Web Modeler data, so a
// later move of Hub to it waits for a backup of it.
func TestAMigrationOfOneWebModelerDatabaseKeepsTheOthers(t *testing.T) {
	t.Parallel()

	newAddress := "new.camunda.svc:5432/modeler"
	newDatabase := Databases{Hub: &Database{Host: "new.camunda.svc", Port: 5432, Name: "modeler"}}
	mc := movingPlane("", nil)
	mc.Status.Hub = &v1.HubStatus{WebModelerDatabases: []v1.WebModelerDatabase{{Name: "new-db", Address: newAddress}}}
	mc.Spec.Hub.DatabaseConfigRef = "old-db"
	rollout := []corev1.PodSpec{
		restapiReading("jdbc:postgresql://" + newAddress),
		restapiReading("jdbc:postgresql://" + modelerAddress),
	}

	assert.True(t, SetWebModelerDatabase(mc, modelerDatabases(), rollout))
	assert.True(t, RetargetHubMove(mc, modelerDatabases().Hub))
	mc.Status.Hub.Migration = v1.HubMigrationMigrating
	SetHubStatus(mc, HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}, true)
	assert.Equal(t, []v1.WebModelerDatabase{{Name: "new-db", Address: newAddress}}, mc.Status.Hub.WebModelerDatabases)

	mc.Spec.Hub.DatabaseConfigRef = "new-db"
	assert.True(t, RetargetHubMove(mc, newDatabase.Hub))
	step := DecideHubMigration(mc, newDatabase, HubObservation{})
	assert.Equal(t, v1.ReasonAwaitingBackup, step.Reason)
	assert.Contains(t, step.Message, newAddress)
}

// The messages of the move name the database that Hub reads, also when a
// reference names it.
func TestHubMigrationMessagesNameTheDatabaseThatHubReads(t *testing.T) {
	t.Parallel()

	step := DecideHubMigration(movingPlane("", nil), modelerDatabases(), HubObservation{})
	assert.Contains(t, step.Message, "Back up the database at "+modelerAddress+",")

	reference := movingPlane("", nil)
	reference.Spec.Hub.Restapi = &v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{{
		Name: "SPRING_DATASOURCE_URL",
		ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: "datasource"}, Key: "url",
		}},
	}}}
	step = DecideHubMigration(reference, modelerDatabases(), HubObservation{})
	assert.Equal(t, v1.ReasonAwaitingBackup, step.Reason, "the DatabaseConfig of Web Modeler still matches")
	assert.Contains(t, step.Message, "Back up the database at secret/datasource/url,")
}

// retargeted points spec.hub of mc at a DatabaseConfig of another name, and
// returns mc.
func retargeted(mc *v1.CamundaManagementCluster) *v1.CamundaManagementCluster {
	mc.Spec.Hub.DatabaseConfigRef = "another-name"
	return mc
}

// A Hub plane records the step once the Hub component reconciled.
func TestSetHubStatusRecordsTheStepOfHub(t *testing.T) {
	t.Parallel()

	mc := movingPlane(v1.HubMigrationQuiesced, backupTaken())
	step := HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}

	refused := mc.DeepCopy()
	SetHubStatus(refused, step, false)
	assert.Equal(t, v1.HubMigrationQuiesced, refused.Status.Hub.Migration)

	SetHubStatus(mc, step, true)
	want := &v1.HubStatus{Migration: v1.HubMigrationCompleted, MigrationDatabaseAddress: modelerAddress}
	assert.Equal(t, want, mc.Status.Hub)

	fresh := &v1.CamundaManagementCluster{}
	withHub(fresh)
	SetHubStatus(fresh, HubMigration{Record: v1.HubMigrationCompleted}, true)
	assert.Equal(t, &v1.HubStatus{Migration: v1.HubMigrationCompleted}, fresh.Status.Hub)
}

// A plane that drops Hub before the migration completed starts the move over,
// and keeps a completed one.
func TestSetHubStatusDropsAMoveThatHubLeft(t *testing.T) {
	t.Parallel()

	for recorded, want := range map[v1.HubMigrationPhase]v1.HubMigrationPhase{
		v1.HubMigrationQuiesced:  "",
		v1.HubMigrationMigrating: "",
		v1.HubMigrationCompleted: v1.HubMigrationCompleted,
	} {
		mc := movingPlane(recorded, nil)
		mc.Spec.Hub = nil

		SetHubStatus(mc, HubMigration{}, true)
		assert.Equal(t, want, mc.Status.Hub.Migration, recorded)
	}

	empty := &v1.CamundaManagementCluster{Status: v1.CamundaManagementClusterStatus{
		Hub: &v1.HubStatus{Migration: v1.HubMigrationQuiesced},
	}}
	SetHubStatus(empty, HubMigration{}, true)
	assert.Nil(t, empty.Status.Hub, "an empty record leaves status.hub out")
}

// The backup annotation is spent once no move waits for it: the move
// completed, Web Modeler is back, or Hub left the database of Web Modeler.
func TestSpentHubBackup(t *testing.T) {
	t.Parallel()

	back := movingPlane("", backupTaken())
	back.Spec.Hub = nil
	withWebModeler(back)

	left := movingPlane("", backupTaken())
	left.Spec.Hub.DatabaseConfigRef = "hub-db"

	assert.True(t, SpentHubBackup(movingPlane(v1.HubMigrationCompleted, backupTaken()), modelerDatabases().Hub))
	assert.True(t, SpentHubBackup(back, nil))
	assert.True(t, SpentHubBackup(left, otherDatabases().Hub))
	assert.False(t, SpentHubBackup(movingPlane("", backupTaken()), modelerDatabases().Hub))
	assert.False(t, SpentHubBackup(movingPlane(v1.HubMigrationMigrating, backupTaken()), modelerDatabases().Hub))
	assert.False(t, SpentHubBackup(movingPlane(v1.HubMigrationCompleted, nil), modelerDatabases().Hub))
}
