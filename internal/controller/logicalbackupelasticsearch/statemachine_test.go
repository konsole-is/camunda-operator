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

package logicalbackupelasticsearch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaadmin"
	"github.com/konsole-is/camunda-operator/pkg/camundaadmin/camundaadmintest"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	camundacluster "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
)

// testBackupID is the backup ID of every unit-tested runtime request.
const testBackupID int64 = 1_000

// runtimeRig is a reconciler and a management fake for the runtime request
// alone, without a manager. The request path is a pure function of the
// status and the answers of the cluster.
func runtimeRig(t *testing.T) (*Reconciler, *camundaadmin.Client, *camundaadmintest.Server) {
	t.Helper()
	server := camundaadmintest.New()
	t.Cleanup(server.Close)
	mgmt, err := camundaadmin.New(camundaadmin.Binding{Endpoint: server.URL(), Version: "8.9.9"})
	require.NoError(t, err)
	r := &Reconciler{
		Client:        receiptClient(),
		APIReader:     receiptClient(),
		EventRecorder: events.NewFakeRecorder(16),
		options:       Options{RuntimeRegistrationGrace: time.Minute},
	}
	return r, mgmt, server
}

// receiptClient accepts every status patch and stores nothing, and answers a
// read with the object it reads into, so a request path records its receipt
// without a backup on an API server.
func receiptClient() client.Client {
	return interceptor.NewClient(fake.NewClientBuilder().Build(), interceptor.Funcs{
		Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return nil
		},
		SubResourcePatch: func(
			context.Context, client.Client, string, client.Object, client.Patch, ...client.SubResourcePatchOption,
		) error {
			return nil
		},
	})
}

// storedRig is runtimeRig with backup stored on a fake API server, so a test
// reads back what a request recorded at once.
func storedRig(
	t *testing.T,
	backup *v1.LogicalBackupElasticsearch,
) (*Reconciler, *camundaadmin.Client, client.Client) {
	t.Helper()
	r, mgmt, _ := runtimeRig(t)
	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	backup.Name, backup.Namespace = "backup", "camunda"
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(backup).WithStatusSubresource(backup).Build()
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(backup), backup))
	r.Client, r.APIReader = c, c

	return r, mgmt, c
}

// A start that answered ends the outage of an earlier step. The recorded
// acceptance is what the next pass reads, because the status write at the end
// of this pass conflicts with that record, so it carries the cleared clock.
func TestRecordedAcceptanceClearsTheUnreachableClock(t *testing.T) {
	outage := metav1.NewTime(time.Now().Add(-time.Hour).Truncate(time.Second))

	t.Run("history", func(t *testing.T) {
		backup := runtimeBackup()
		backup.Status.UnreachableSince = &outage
		intent := metav1.Now()
		backup.Status.HistoryRequestedTime = &intent
		r, mgmt, c := storedRig(t, backup)

		_, err := r.requestHistoryBackup(t.Context(), mgmt, backup)
		require.NoError(t, err)

		var stored v1.LogicalBackupElasticsearch
		require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(backup), &stored))
		assert.NotNil(t, stored.Status.HistoryAcceptedTime)
		assert.Nil(t, stored.Status.UnreachableSince)
	})

	t.Run("runtime", func(t *testing.T) {
		backup := runtimeBackup()
		backup.Status.UnreachableSince = &outage
		intent := metav1.Now()
		backup.Status.RuntimeRequestedTime = &intent
		r, mgmt, c := storedRig(t, backup)

		_, err := r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
		require.NoError(t, err)

		var stored v1.LogicalBackupElasticsearch
		require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(backup), &stored))
		assert.NotNil(t, stored.Status.RuntimeAcceptedTime)
		assert.Nil(t, stored.Status.UnreachableSince)
	})
}

func runtimeBackup() *v1.LogicalBackupElasticsearch {
	backup := &v1.LogicalBackupElasticsearch{}
	backup.Status.BackupID = testBackupID
	backup.Status.Version = "8.9.9"
	backup.Status.Phase = v1.LogicalBackupRunning
	backup.Status.Step = v1.StepBackupRuntime
	backup.Status.Runtime = v1.BackupPart{State: v1.BackupPartPending}
	return backup
}

// The intent is written long before the request goes out, for example across
// an operator outage. The registration grace must start at the acceptance,
// not at the intent, or a normal registration lag looks expired.
func TestRuntimeRequestGraceStartsAtTheAcceptance(t *testing.T) {
	r, mgmt, server := runtimeRig(t)
	backup := runtimeBackup()
	longAgo := metav1.NewTime(time.Now().Add(-time.Hour))
	backup.Status.RuntimeRequestedTime = &longAgo

	_, err := r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
	require.NoError(t, err)
	assert.Equal(t, 1, server.RuntimeStarts(1_000))
	require.NotNil(t, backup.Status.RuntimeAcceptedTime)
	assert.Equal(t, v1.BackupPartInProgress, backup.Status.Runtime.State)

	// The cluster reports the backup absent for a moment: registration lag.
	// The step polls and does not request again.
	_, err = r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
	require.NoError(t, err)
	assert.Equal(t, 1, server.RuntimeStarts(1_000))
	assert.Equal(t, v1.StepBackupRuntime, backup.Status.Step)
	assert.Empty(t, backup.Status.FailureMessage)

	// Past the grace, still absent: the step fails through resume.
	expired := metav1.NewTime(time.Now().Add(-2 * time.Minute))
	backup.Status.RuntimeAcceptedTime = &expired
	_, err = r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
	require.NoError(t, err)
	assert.Equal(t, 1, server.RuntimeStarts(1_000))
	assert.Equal(t, v1.StepResumeExporting, backup.Status.Step)
	assert.Contains(t, backup.Status.FailureMessage, "holds no runtime backup 1000")
	assert.Equal(t, v1.BackupPartFailed, backup.Status.Runtime.State)
}

// The request conflicts: the cluster holds the ID. With the intent recorded
// that can be this backup's own request with a lost response, or another
// actor's backup. Nothing tells them apart, so a conflict is never an
// acceptance: the step fails without adopting, and says so.
func TestRuntimeRequestConflictWithIntentFailsWithoutAdoption(t *testing.T) {
	r, mgmt, server := runtimeRig(t)
	backup := runtimeBackup()
	now := metav1.Now()
	backup.Status.RuntimeRequestedTime = &now
	server.SetRuntimeState(1_000, "IN_PROGRESS", "")

	_, err := r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
	require.NoError(t, err)

	assert.Zero(t, server.RuntimeStarts(1_000))
	assert.Nil(t, backup.Status.RuntimeAcceptedTime)
	assert.Equal(t, v1.StepResumeExporting, backup.Status.Step)
	assert.Equal(t, v1.BackupPartFailed, backup.Status.Runtime.State)
	assert.Contains(t, backup.Status.FailureMessage, "lost response, or one of another actor")
	assert.Contains(t, backup.Status.FailureMessage, "not adopted")
}

// The intent is flushed one reconcile before every request. A runtime
// backup that exists under the ID before any intent was recorded therefore
// cannot be this backup's. It is not adopted, whatever its state.
func TestRuntimeBackupFoundWithoutIntentIsNotAdopted(t *testing.T) {
	for _, state := range []string{"IN_PROGRESS", "COMPLETED"} {
		t.Run(state, func(t *testing.T) {
			r, mgmt, server := runtimeRig(t)
			server.SetRuntimeState(1_000, state, "")
			backup := runtimeBackup()
			// The step verifies the pinned destination before it trusts the
			// runtime status, and the pinned workload after it. So the world
			// holds the storage contract that the cluster names and the Zeebe
			// workload that the backup pinned. The backup pins no
			// destination, so nothing mismatches.
			storage := &v1.SearchConfig{
				ObjectMeta: metav1.ObjectMeta{Name: "storage", Namespace: "ns"},
				Spec: v1.SearchConfigSpec{
					Engine:   v1.SearchEngineElasticsearch,
					Endpoint: "https://es:9200",
				},
			}
			cluster := &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{Name: "cc", Namespace: "ns"}}
			cluster.Spec.Storage = &v1.ClusterStorage{Search: storage.Name}
			cluster.Status.Management = &v1.ManagementBinding{
				Endpoint: server.URL(), Version: "8.9.9",
				Auth: v1.ManagementAuth{Method: v1.ManagementAuthMethodNone},
			}
			s := runtime.NewScheme()
			require.NoError(t, v1.AddToScheme(s))
			zeebe := &appsv1.StatefulSet{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: "ns", Name: camundacluster.WorkloadName(cluster, camundacluster.ComponentZeebe),
					Annotations: map[string]string{camundacluster.BrokerVersionAnnotation: "8.9.9"},
				},
			}
			zeebe.Spec.Template.Annotations = map[string]string{camundacluster.ConfigHashAnnotation: rigConfigHash}
			backup.Status.WorkloadConfigHash = rigConfigHash
			require.NoError(t, appsv1.AddToScheme(s))
			r.APIReader = fake.NewClientBuilder().WithScheme(s).WithObjects(storage, zeebe).Build()
			_ = mgmt

			_, err := r.backupRuntime(t.Context(), backup, cluster)
			require.NoError(t, err)

			assert.Equal(t, v1.StepResumeExporting, backup.Status.Step)
			assert.Equal(t, v1.BackupPartFailed, backup.Status.Runtime.State)
			assert.Contains(t, backup.Status.FailureMessage, "belongs to another actor")
			assert.Contains(t, backup.Status.FailureMessage, "not adopted")
			assert.Nil(t, backup.Status.RuntimeAcceptedTime)
		})
	}
}

// A roll of Zeebe fails the step at once with both hashes, also while the
// management API does not answer the status call.
func TestRuntimeStepFailsOnARollAlsoWhenTheStatusCallIsUnreachable(t *testing.T) {
	r, _, _ := runtimeRig(t)
	backup := runtimeBackup()
	backup.Status.WorkloadConfigHash = rigConfigHash
	storage := &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "storage", Namespace: "ns"},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "https://es:9200",
		},
	}
	cluster := &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{Name: "cc", Namespace: "ns"}}
	cluster.Spec.Storage = &v1.ClusterStorage{Search: storage.Name}
	cluster.Status.Management = &v1.ManagementBinding{
		// A closed port: the status call is unreachable.
		Endpoint: "http://127.0.0.1:1", Version: "8.9.9",
		Auth: v1.ManagementAuth{Method: v1.ManagementAuthMethodNone},
	}
	s := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(s))
	require.NoError(t, appsv1.AddToScheme(s))
	r.APIReader = fake.NewClientBuilder().WithScheme(s).
		WithObjects(storage, zeebeWorkload("hash-2", "https://es:9200")).Build()

	_, err := r.backupRuntime(t.Context(), backup, cluster)
	require.NoError(t, err)

	assert.Equal(t, v1.StepResumeExporting, backup.Status.Step)
	assert.Equal(t, v1.BackupPartFailed, backup.Status.Runtime.State)
	assert.Contains(t, backup.Status.FailureMessage, "hash-1")
	assert.Contains(t, backup.Status.FailureMessage, "hash-2")
}

// stepWorld returns cluster ns/cc with its management binding at endpoint,
// and a reader that holds its storage contract and a Zeebe workload that
// runs config hash.
func stepWorld(t *testing.T, endpoint, hash string) (*v1.CamundaCluster, client.Reader) {
	t.Helper()
	storage := &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "storage", Namespace: "ns"},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "https://es:9200",
		},
	}
	cluster := &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{Name: "cc", Namespace: "ns"}}
	cluster.Spec.Storage = &v1.ClusterStorage{Search: storage.Name}
	cluster.Status.Management = &v1.ManagementBinding{
		Endpoint: endpoint, Version: "8.9.9",
		Auth: v1.ManagementAuth{Method: v1.ManagementAuthMethodNone},
	}
	s := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(s))
	require.NoError(t, appsv1.AddToScheme(s))
	reader := fake.NewClientBuilder().WithScheme(s).
		WithObjects(storage, zeebeWorkload(hash, "https://es:9200")).Build()

	return cluster, reader
}

// The history backup names its snapshots in the status answer. A roll that
// fails the step on that answer must not lose the names: the deletion of the
// backup needs them after the cluster is gone.
func TestHistoryStepRecordsTheSnapshotNamesAlsoWhenZeebeRolled(t *testing.T) {
	r, _, server := runtimeRig(t)
	server.SetHistoryState(testBackupID, "IN_PROGRESS", "")
	cluster, reader := stepWorld(t, server.URL(), "hash-2")
	r.APIReader = reader
	backup := runtimeBackup()
	backup.Status.Step = v1.StepBackupHistory
	backup.Status.WorkloadConfigHash = rigConfigHash
	accepted := metav1.Now()
	backup.Status.HistoryRequestedTime = &accepted
	backup.Status.HistoryAcceptedTime = &accepted

	_, err := r.backupHistory(t.Context(), backup, cluster)
	require.NoError(t, err)

	assert.Equal(t, v1.StepResumeExporting, backup.Status.Step)
	assert.Contains(t, backup.Status.FailureMessage, "hash-2")
	assert.Contains(t, backup.Status.HistorySnapshots, camundaadmintest.HistorySnapshotName(testBackupID))
}

// A roll fails the pause step at once with both hashes, also while the
// management API does not answer the pause call.
func TestPauseStepFailsOnARollAlsoWhenThePauseCallIsUnreachable(t *testing.T) {
	r, _, _ := runtimeRig(t)
	cluster, reader := stepWorld(t, "http://127.0.0.1:1", "hash-2")
	r.APIReader = reader
	backup := runtimeBackup()
	backup.Status.Step = v1.StepPauseExporting
	backup.Status.WorkloadConfigHash = rigConfigHash

	_, err := r.pauseExporting(t.Context(), backup, cluster)
	require.NoError(t, err)

	assert.Equal(t, v1.StepResumeExporting, backup.Status.Step)
	assert.Contains(t, backup.Status.FailureMessage, rigConfigHash)
	assert.Contains(t, backup.Status.FailureMessage, "hash-2")
}

func TestWorkloadUnchangedFailsTheStepWhenZeebeLeftThePinnedHash(t *testing.T) {
	cluster := &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: "cc"}}
	tests := []struct {
		name    string
		reader  []client.Object
		failure []string
	}{
		{name: "Zeebe runs the pinned hash", reader: []client.Object{zeebeWorkload("hash-1", "https://es:9200")}},
		{
			name:    "Zeebe rolled to another hash",
			reader:  []client.Object{zeebeWorkload("hash-2", "https://es:9200")},
			failure: []string{"BackupRuntime", "hash-1", "hash-2"},
		},
		{
			name: "Zeebe moved to another Camunda version with the same hash",
			reader: []client.Object{func() client.Object {
				workload := zeebeWorkload("hash-1", "https://es:9200")
				workload.Annotations[camundacluster.BrokerVersionAnnotation] = "8.9.10"
				return workload
			}()},
			failure: []string{"BackupRuntime", "8.9.9", "8.9.10"},
		},
		{name: "the workload is gone", failure: []string{"BackupRuntime", "not rendered"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &Reconciler{
				APIReader:     workloadReader(t, tt.reader...),
				EventRecorder: events.NewFakeRecorder(16),
			}
			backup := runtimeBackup()
			backup.Status.WorkloadConfigHash = rigConfigHash

			_, done, err := r.workloadUnchanged(t.Context(), backup, cluster, "BackupRuntime", &backup.Status.Runtime)
			require.NoError(t, err)
			if tt.failure == nil {
				assert.False(t, done)
				assert.Equal(t, v1.StepBackupRuntime, backup.Status.Step)
				return
			}
			assert.True(t, done)
			assert.Equal(t, v1.StepResumeExporting, backup.Status.Step, "the failure goes through resume")
			assert.Equal(t, v1.BackupPartFailed, backup.Status.Runtime.State)
			for _, substring := range tt.failure {
				assert.Contains(t, backup.Status.FailureMessage, substring)
			}
		})
	}
}

// The history request mirrors the runtime one: the intent is recorded one
// reconcile before the POST, and nothing is requested on that reconcile.
func TestHistoryRequestRecordsTheIntentFirst(t *testing.T) {
	r, mgmt, server := runtimeRig(t)
	backup := runtimeBackup()

	_, err := r.requestHistoryBackup(t.Context(), mgmt, backup)
	require.NoError(t, err)

	assert.Zero(t, server.HistoryStarts(testBackupID))
	assert.NotNil(t, backup.Status.HistoryRequestedTime)
	assert.Nil(t, backup.Status.HistoryAcceptedTime)
}

// A conflicting history start is never an acceptance. The existing backup
// can be this backup's own with a lost response, or another actor's under a
// reused ID, and nothing tells them apart. The step fails without adopting.
func TestHistoryRequestConflictFailsWithoutAdoption(t *testing.T) {
	r, mgmt, server := runtimeRig(t)
	backup := runtimeBackup()
	now := metav1.Now()
	backup.Status.HistoryRequestedTime = &now
	server.SetHistoryState(testBackupID, "IN_PROGRESS", "")

	_, err := r.requestHistoryBackup(t.Context(), mgmt, backup)
	require.NoError(t, err)

	assert.Zero(t, server.HistoryStarts(testBackupID))
	assert.Nil(t, backup.Status.HistoryAcceptedTime)
	assert.Equal(t, v1.StepResumeExporting, backup.Status.Step)
	assert.Equal(t, v1.BackupPartFailed, backup.Status.History.State)
	assert.Contains(t, backup.Status.FailureMessage, "not adopted")
	assert.Contains(t, backup.Status.FailureMessage, "lost response, or one of another actor")
}

// The history acceptance is stamped after the POST returned its 200, and
// the registration grace runs from it. Within the grace an absent backup is
// polled. Past it the step fails.
func TestHistoryRequestAcceptanceAndGrace(t *testing.T) {
	r, mgmt, server := runtimeRig(t)
	backup := runtimeBackup()
	longAgo := metav1.NewTime(time.Now().Add(-time.Hour))
	backup.Status.HistoryRequestedTime = &longAgo

	beforeCall := time.Now()
	_, err := r.requestHistoryBackup(t.Context(), mgmt, backup)
	require.NoError(t, err)
	assert.Equal(t, 1, server.HistoryStarts(testBackupID))
	require.NotNil(t, backup.Status.HistoryAcceptedTime)
	assert.False(t, backup.Status.HistoryAcceptedTime.Time.Before(beforeCall))
	assert.Equal(t, v1.BackupPartInProgress, backup.Status.History.State)

	// Within the grace, an absent backup is registration lag: poll.
	_, err = r.requestHistoryBackup(t.Context(), mgmt, backup)
	require.NoError(t, err)
	assert.Equal(t, 1, server.HistoryStarts(testBackupID))
	assert.Empty(t, backup.Status.FailureMessage)

	// Past the grace, still absent: the step fails through resume.
	expired := metav1.NewTime(time.Now().Add(-2 * time.Minute))
	backup.Status.HistoryAcceptedTime = &expired
	_, err = r.requestHistoryBackup(t.Context(), mgmt, backup)
	require.NoError(t, err)
	assert.Equal(t, 1, server.HistoryStarts(testBackupID))
	assert.Equal(t, v1.StepResumeExporting, backup.Status.Step)
	assert.Contains(t, backup.Status.FailureMessage, "holds no history backup 1000")
}

// The acceptance timestamp anchors the registration grace, so it must be
// the time the 202 was observed, not the time before the request. A slow
// request must not silently shorten the grace.
func TestRuntimeAcceptanceIsStampedAfterTheRequestReturned(t *testing.T) {
	const requestTakes = 300 * time.Millisecond
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(requestTakes)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"backupId": 1000, "message": "scheduled"}`))
	}))
	t.Cleanup(slow.Close)
	mgmt, err := camundaadmin.New(camundaadmin.Binding{Endpoint: slow.URL, Version: "8.9.9"})
	require.NoError(t, err)
	r := &Reconciler{
		Client:        receiptClient(),
		APIReader:     receiptClient(),
		EventRecorder: events.NewFakeRecorder(16),
		options:       Options{RuntimeRegistrationGrace: time.Minute},
	}
	backup := runtimeBackup()
	intent := metav1.Now()
	backup.Status.RuntimeRequestedTime = &intent

	beforeCall := time.Now()
	_, err = r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
	require.NoError(t, err)

	require.NotNil(t, backup.Status.RuntimeAcceptedTime)
	accepted := backup.Status.RuntimeAcceptedTime.Time
	assert.False(
		t, accepted.Before(beforeCall.Add(requestTakes)),
		"the grace starts when the 202 was observed, not before the request",
	)
}

// The resume deadline bounds attempting, and the time inside an attempt
// counts. A slow endpoint that eats the client timeout on every attempt
// exhausts a deadline in about the deadline, not in many times the deadline.
func TestResumeDeadlineCountsTheTimeInsideAnAttempt(t *testing.T) {
	const attempt = 300 * time.Millisecond
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(attempt)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("still not ready"))
	}))
	t.Cleanup(slow.Close)

	r := &Reconciler{
		APIReader:     fake.NewClientBuilder().Build(),
		EventRecorder: events.NewFakeRecorder(16),
		options:       Options{ResumeDeadline: time.Second, PollInterval: 50 * time.Millisecond},
	}
	cluster := &v1.CamundaCluster{}
	cluster.Status.Management = &v1.ManagementBinding{
		Endpoint: slow.URL, Version: "8.9.9",
		Auth: v1.ManagementAuth{Method: v1.ManagementAuthMethodNone},
	}
	backup := runtimeBackup()
	backup.Status.Step = v1.StepResumeExporting

	started := time.Now()
	attempts := 0
	for backup.Status.Phase != v1.LogicalBackupFailed {
		_, err := r.resumeExporting(t.Context(), backup, cluster)
		require.NoError(t, err)
		attempts++
		require.Less(t, attempts, 20, "the deadline never fired")
		time.Sleep(r.poll())
	}
	elapsed := time.Since(started)

	assert.Equal(t, v1.ReasonResumeFailed, backup.Status.TerminalReason)
	// Four attempts of 300 ms plus three gaps of 50 ms pass one second.
	assert.LessOrEqual(t, attempts, 5)
	assert.Less(t, elapsed, 2*time.Second, "the deadline is exhausted in about the deadline")
}

// Without the intent recorded, the reconcile records it and requests
// nothing. The intent must be durable before the request goes out.
func TestRuntimeRequestRecordsTheIntentFirst(t *testing.T) {
	r, mgmt, server := runtimeRig(t)
	backup := runtimeBackup()

	_, err := r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
	require.NoError(t, err)

	assert.Zero(t, server.RuntimeStarts(1_000))
	assert.NotNil(t, backup.Status.RuntimeRequestedTime)
	assert.Nil(t, backup.Status.RuntimeAcceptedTime)
}

// The pin represents the destination that the client reaches. esadmin.New
// trims trailing slashes. An endpoint that differs from the pinned one by a
// slash is therefore the same cluster: neither a step failure nor a held
// deletion.
func TestPinnedStorageMatchesIgnoresATrailingSlash(t *testing.T) {
	t.Parallel()

	backup := &v1.LogicalBackupElasticsearch{}
	backup.Status.Storage = &v1.PinnedStorage{SearchConfig: "storage", Endpoint: "https://es:9200"}
	storage, failure := clusterstorage.NewSearchStorage(&v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "storage"},
		Spec:       v1.SearchConfigSpec{Engine: v1.SearchEngineElasticsearch, Endpoint: "https://es:9200/"},
	})
	require.Nil(t, failure)

	assert.NoError(t, pinnedStorageMatches(backup, storage))

	storage.Search.Endpoint = "https://other:9200/"
	assert.ErrorContains(t, pinnedStorageMatches(backup, storage), "endpoint")
	storage.Search.Endpoint = "https://es:9200"
	storage.Key.Name = "another"
	assert.ErrorContains(t, pinnedStorageMatches(backup, storage), "storage contract")
}

// A cluster that moved to a DatabaseConfig with the name of the pinned
// SearchConfig is on another contract, not on a moved endpoint.
func TestPinnedStorageMatchesRefusesASameNamedDatabaseConfig(t *testing.T) {
	t.Parallel()

	backup := &v1.LogicalBackupElasticsearch{}
	backup.Status.Storage = &v1.PinnedStorage{SearchConfig: "storage", Endpoint: "https://es:9200"}
	storage := &clusterstorage.Storage{Ref: clusterstorage.Ref{
		Kind: clusterstorage.KindDatabase,
		Key:  types.NamespacedName{Name: "storage"},
	}}

	assert.EqualError(
		t,
		pinnedStorageMatches(backup, storage),
		`the storage contract of the cluster changed from SearchConfig "storage" to DatabaseConfig "storage" mid-run; `+
			`the set must stay on one cluster`,
	)
}

// Round 14 S1 and S2: the request paths never cleared the unreachable clock.
// After an old outage the clock stayed set through reconciles that answered
// in full. One isolated unreachable answer later then failed the step at
// once instead of getting a fresh bound. Every branch after which every call of
// the reconcile answered clears the clock. An unreachable start call keeps
// it: an answer before a call that stays unreachable must not reset the
// bound.
func TestRequestPathsClearTheUnreachableClockOnceEveryCallAnswered(t *testing.T) {
	stale := metav1.NewTime(time.Now().Add(-time.Minute))
	unreachable := camundaadmintest.New()
	unreachableURL := unreachable.URL()
	unreachable.Close()
	dead, err := camundaadmin.New(camundaadmin.Binding{Endpoint: unreachableURL, Version: "8.9.9"})
	require.NoError(t, err)

	t.Run("history", func(t *testing.T) {
		r, mgmt, _ := runtimeRig(t)
		backup := runtimeBackup()

		backup.Status.UnreachableSince = &stale
		_, err := r.requestHistoryBackup(t.Context(), mgmt, backup)
		require.NoError(t, err)
		assert.Nil(t, backup.Status.UnreachableSince, "the intent branch answered in full")

		backup.Status.UnreachableSince = &stale
		_, err = r.requestHistoryBackup(t.Context(), dead, backup)
		require.NoError(t, err)
		require.NotNil(t, backup.Status.UnreachableSince, "an unreachable start keeps the clock")
		assert.True(t, backup.Status.UnreachableSince.Time.Equal(stale.Time), "and does not reset it")
		assert.Nil(t, backup.Status.HistoryAcceptedTime)

		_, err = r.requestHistoryBackup(t.Context(), mgmt, backup)
		require.NoError(t, err)
		require.NotNil(t, backup.Status.HistoryAcceptedTime)
		assert.Nil(t, backup.Status.UnreachableSince, "an answered start clears the clock")

		backup.Status.UnreachableSince = &stale
		_, err = r.requestHistoryBackup(t.Context(), mgmt, backup)
		require.NoError(t, err)
		assert.Nil(t, backup.Status.UnreachableSince, "the registration poll answered in full")
	})

	t.Run("runtime", func(t *testing.T) {
		r, mgmt, _ := runtimeRig(t)
		backup := runtimeBackup()

		backup.Status.UnreachableSince = &stale
		_, err := r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
		require.NoError(t, err)
		assert.Nil(t, backup.Status.UnreachableSince, "the intent branch answered in full")

		backup.Status.UnreachableSince = &stale
		_, err = r.requestRuntimeBackup(t.Context(), dead, backup, &backup.Status.Runtime)
		require.NoError(t, err)
		require.NotNil(t, backup.Status.UnreachableSince, "an unreachable start keeps the clock")
		assert.True(t, backup.Status.UnreachableSince.Time.Equal(stale.Time), "and does not reset it")
		assert.Nil(t, backup.Status.RuntimeAcceptedTime)

		_, err = r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
		require.NoError(t, err)
		require.NotNil(t, backup.Status.RuntimeAcceptedTime)
		assert.Nil(t, backup.Status.UnreachableSince, "an answered start clears the clock")

		backup.Status.UnreachableSince = &stale
		_, err = r.requestRuntimeBackup(t.Context(), mgmt, backup, &backup.Status.Runtime)
		require.NoError(t, err)
		assert.Nil(t, backup.Status.UnreachableSince, "the registration poll answered in full")
	})
}
