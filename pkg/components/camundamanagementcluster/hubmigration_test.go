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

	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// movingPlane is a plane whose spec.hub names the database that Web Modeler
// ran on, with the migration at recorded.
func movingPlane(recorded v1.HubMigrationPhase, annotations map[string]string) *v1.CamundaManagementCluster {
	mc := &v1.CamundaManagementCluster{ObjectMeta: metav1.ObjectMeta{
		Name: "my-management", Namespace: fixtureNamespace, Annotations: annotations,
	}}
	withHub(mc)
	mc.Spec.Hub.DatabaseConfigRef = "modeler-db"
	mc.Status.Hub = &v1.HubStatus{WebModelerDatabase: "modeler-db", Migration: recorded}

	return mc
}

// backupTaken is the annotation that confirms the backup.
func backupTaken() map[string]string {
	return map[string]string{HubMigrationBackupAnnotation: "true"}
}

// namedPod is a pod called name whose restapi container carries status.
func namedPod(name string, status corev1.ContainerStatus) corev1.Pod {
	status.Name = restapiContainer

	return corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: fixtureNamespace},
		Status: corev1.PodStatus{
			Phase:             corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{status},
		},
	}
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

	noHub := &v1.CamundaManagementCluster{}
	fresh := movingPlane("", nil)
	fresh.Status.Hub = nil
	otherDatabase := movingPlane("", nil)
	otherDatabase.Spec.Hub.DatabaseConfigRef = "hub-db"
	completed := movingPlane(v1.HubMigrationCompleted, nil)

	for name, tc := range map[string]struct {
		mc     *v1.CamundaManagementCluster
		record v1.HubMigrationPhase
	}{
		"no hub":                            {mc: noHub, record: v1.HubMigrationCompleted},
		"a fresh hub":                       {mc: fresh, record: v1.HubMigrationCompleted},
		"a completed move":                  {mc: completed, record: v1.HubMigrationCompleted},
		"another database than Web Modeler": {mc: otherDatabase, record: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.False(t, HubMigrationPending(tc.mc))
			step := DecideHubMigration(tc.mc, nil, nil)
			assert.Equal(t, HubPhaseNormal, step.Phase)
			assert.Empty(t, step.Reason)
			assert.False(t, step.Polls)
			if tc.mc.Spec.Hub != nil {
				assert.Equal(t, tc.record, step.Record)
			}
		})
	}
}

// Hub on the database of Web Modeler waits at Quiesce for the backup, and
// tells the user what to back up and which annotation to set.
func TestDecideHubMigrationAwaitsTheBackup(t *testing.T) {
	t.Parallel()

	for name, annotations := range map[string]map[string]string{
		"no annotation":    nil,
		"a value of false": {HubMigrationBackupAnnotation: "false"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mc := movingPlane("", annotations)
			assert.True(t, HubMigrationPending(mc))

			step := DecideHubMigration(mc, nil, nil)
			assert.Equal(t, HubPhaseQuiesce, step.Phase)
			assert.Equal(t, v1.ReasonAwaitingBackup, step.Reason)
			assert.Contains(t, step.Message, "DatabaseConfig modeler-db")
			assert.Contains(t, step.Message, `camunda.io/hub-migration-backup-taken: "true"`)
			assert.Equal(t, v1.HubMigrationQuiesced, step.Record)
			assert.False(t, step.Polls, "the annotation is an edit of the plane, which a watch reports")
		})
	}
}

// A confirmed backup does not start the migration while anything of Web
// Modeler can still write, and the message names what is left.
func TestDecideHubMigrationWaitsForWebModeler(t *testing.T) {
	t.Parallel()

	left := []string{"Deployment my-management-web-modeler-restapi", "Pod modeler-old"}

	step := DecideHubMigration(movingPlane(v1.HubMigrationQuiesced, backupTaken()), left, nil)
	assert.Equal(t, HubPhaseQuiesce, step.Phase)
	assert.Equal(t, v1.ReasonMigrating, step.Reason)
	assert.Contains(t, step.Message, "Deployment my-management-web-modeler-restapi, Pod modeler-old")
	assert.Equal(t, v1.HubMigrationQuiesced, step.Record)
	assert.True(t, step.Polls)

	step = DecideHubMigration(movingPlane(v1.HubMigrationQuiesced, backupTaken()), nil, nil)
	assert.Equal(t, HubPhaseMigrate, step.Phase)
}

// The restapi Deployment, each of its ReplicaSets, and each pod that can still
// run, terminating pods included, can write the Web Modeler database. A pod
// that finished for good writes nothing.
func TestWebModelerWritersNamesWhatCanStillRun(t *testing.T) {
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
		WebModelerWriters(restapi, []appsv1.ReplicaSet{set}, []corev1.Pod{terminating, finished}),
	)
	assert.Empty(t, WebModelerWriters(nil, nil, []corev1.Pod{finished}))
}

// With the backup confirmed and no Web Modeler pod left, one Hub pod migrates.
// A started migration keeps going when the annotation goes.
func TestDecideHubMigrationMigrates(t *testing.T) {
	t.Parallel()

	for name, mc := range map[string]*v1.CamundaManagementCluster{
		"the backup confirmed":              movingPlane(v1.HubMigrationQuiesced, backupTaken()),
		"a started move without annotation": movingPlane(v1.HubMigrationMigrating, nil),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			step := DecideHubMigration(mc, nil, []corev1.Pod{namedPod("hub-0", corev1.ContainerStatus{})})
			assert.Equal(t, HubPhaseMigrate, step.Phase)
			assert.Equal(t, v1.ReasonMigrating, step.Reason)
			assert.Contains(t, step.Message, "DatabaseConfig modeler-db")
			assert.Equal(t, v1.HubMigrationMigrating, step.Record)
			assert.True(t, step.Polls)
		})
	}
}

// The migration completes when a migration pod is ready. A ready pod that
// terminates does not complete it.
func TestDecideHubMigrationCompletesOnAReadyPod(t *testing.T) {
	t.Parallel()

	mc := movingPlane(v1.HubMigrationMigrating, backupTaken())

	step := DecideHubMigration(mc, nil, []corev1.Pod{readyPod("hub-0")})
	assert.Equal(t, HubMigration{Phase: HubPhaseNormal, Record: v1.HubMigrationCompleted}, step)

	leaving := readyPod("hub-0")
	leaving.DeletionTimestamp = new(metav1.Now())
	assert.Equal(t, HubPhaseMigrate, DecideHubMigration(mc, nil, []corev1.Pod{leaving}).Phase)
}

// A failed migration pod puts its failure in the message and keeps the plane
// in Migrate. A container that is still being created has not failed.
func TestDecideHubMigrationReportsAFailedPod(t *testing.T) {
	t.Parallel()

	mc := movingPlane(v1.HubMigrationMigrating, backupTaken())

	restarted := namedPod("hub-0", corev1.ContainerStatus{
		RestartCount: 3,
		LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
			ExitCode: 1, Reason: "Error", Message: "Flyway migration V20260611 failed",
		}},
	})
	step := DecideHubMigration(mc, nil, []corev1.Pod{restarted})
	assert.Equal(t, HubPhaseMigrate, step.Phase)
	assert.Equal(t, v1.ReasonMigrating, step.Reason)
	assert.Contains(t, step.Message, "hub-0 restarted 3 times")
	assert.Contains(t, step.Message, "exit code 1")
	assert.Contains(t, step.Message, "Flyway migration V20260611 failed")
	assert.Contains(t, step.Message, "does not roll back")

	pulling := namedPod("hub-1", corev1.ContainerStatus{State: corev1.ContainerState{
		Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "image not found"},
	}})
	assert.Contains(t, DecideHubMigration(mc, nil, []corev1.Pod{pulling}).Message, "ImagePullBackOff image not found")

	creating := namedPod("hub-2", corev1.ContainerStatus{State: corev1.ContainerState{
		Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating"},
	}})
	assert.NotContains(t, DecideHubMigration(mc, nil, []corev1.Pod{creating}).Message, "failed")
}

// status.hub names the database of a Web Modeler that the API server took,
// and holds no move while Web Modeler runs.
func TestSetHubStatusRecordsTheWebModelerDatabase(t *testing.T) {
	t.Parallel()

	mc := &v1.CamundaManagementCluster{}
	withWebModeler(mc)
	mc.Status.Hub = &v1.HubStatus{WebModelerDatabase: "old-db", Migration: v1.HubMigrationCompleted}

	refused := mc.DeepCopy()
	SetHubStatus(refused, HubMigration{}, false, true)
	assert.Equal(t, mc.Status.Hub, refused.Status.Hub, "a refused Web Modeler keeps the record")

	SetHubStatus(mc, HubMigration{}, true, true)
	assert.Equal(t, &v1.HubStatus{WebModelerDatabase: mc.Spec.WebModeler.DatabaseConfigRef}, mc.Status.Hub)
}

// A Hub plane records the step once the Hub component reconciled.
func TestSetHubStatusRecordsTheStepOfHub(t *testing.T) {
	t.Parallel()

	mc := movingPlane(v1.HubMigrationQuiesced, backupTaken())
	step := HubMigration{Phase: HubPhaseMigrate, Record: v1.HubMigrationMigrating}

	refused := mc.DeepCopy()
	SetHubStatus(refused, step, true, false)
	assert.Equal(t, v1.HubMigrationQuiesced, refused.Status.Hub.Migration)

	SetHubStatus(mc, step, true, true)
	assert.Equal(t, &v1.HubStatus{WebModelerDatabase: "modeler-db", Migration: v1.HubMigrationMigrating}, mc.Status.Hub)

	fresh := &v1.CamundaManagementCluster{}
	withHub(fresh)
	SetHubStatus(fresh, HubMigration{Record: v1.HubMigrationCompleted}, true, true)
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

		SetHubStatus(mc, HubMigration{}, true, true)
		assert.Equal(t, &v1.HubStatus{WebModelerDatabase: "modeler-db", Migration: want}, mc.Status.Hub, recorded)
	}

	empty := &v1.CamundaManagementCluster{Status: v1.CamundaManagementClusterStatus{
		Hub: &v1.HubStatus{Migration: v1.HubMigrationQuiesced},
	}}
	SetHubStatus(empty, HubMigration{}, true, true)
	assert.Nil(t, empty.Status.Hub, "an empty record leaves status.hub out")
}
