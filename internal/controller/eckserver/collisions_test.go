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

package eckserver

import (
	"testing"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
)

// A SearchConfig of the name the server publishes is the server's only while
// nothing holds it or the server controls it. One that another owner controls,
// or that nothing controls, is taken. A person writes the second kind for a
// server that the operator does not run.
func TestContractTakenRefusesASearchConfigTheServerDoesNotControl(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: "search-ns", UID: "server-uid"},
	}
	values := eck.Resolved{SearchConfig: "search-config"}

	otherServer := metav1.OwnerReference{
		APIVersion: v1.GroupVersion.String(),
		Kind:       "SearchServer",
		Name:       "other",
		UID:        "other-uid",
		Controller: new(true),
	}

	tests := []struct {
		name   string
		owners []metav1.OwnerReference
		absent bool
		want   string
	}{
		{name: "no object of the name", absent: true},
		{
			name: "controlled by the server",
			owners: []metav1.OwnerReference{
				{Kind: "SearchServer", Name: "search", UID: server.UID, Controller: new(true)},
			},
		},
		{
			name:   "controlled by another owner",
			owners: []metav1.OwnerReference{otherServer},
			want:   eck.ContractTakenMessage(values.SearchConfig, &otherServer),
		},
		{name: "written by a person", want: eck.ContractTakenMessage(values.SearchConfig, nil)},
		{
			name: "owned by the server, but not as its controller",
			owners: []metav1.OwnerReference{
				{Kind: "SearchServer", Name: "search", UID: server.UID, Controller: new(false)},
			},
			want: eck.ContractTakenMessage(values.SearchConfig, nil),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var objects []client.Object
			if !tt.absent {
				objects = append(objects, &v1.SearchConfig{
					ObjectMeta: metav1.ObjectMeta{
						Name:            values.SearchConfig,
						Namespace:       server.Namespace,
						OwnerReferences: tt.owners,
					},
				})
			}
			r := &Reconciler{APIReader: precheckReader(t, objects...)}

			taken, err := r.contractTaken(t.Context(), server, values)

			require.NoError(t, err)
			assert.Equal(t, tt.want, taken)
		})
	}
}

// An ECK resource of the name the server derives is the server's only while
// the server controls it. One that another owner controls, or that nothing
// controls, is taken: it holds data that the server did not build.
func TestClusterTakenRefusesAnElasticsearchTheServerDoesNotControl(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: "search-ns", UID: "server-uid"},
	}
	predecessor := metav1.OwnerReference{
		APIVersion: v1.GroupVersion.String(),
		Kind:       "SearchServer",
		Name:       "search",
		UID:        "predecessor-uid",
		Controller: new(true),
	}

	tests := []struct {
		name   string
		owners []metav1.OwnerReference
		want   string
	}{
		{
			name: "controlled by the server",
			owners: []metav1.OwnerReference{
				{Kind: "SearchServer", Name: "search", UID: server.UID, Controller: new(true)},
			},
		},
		{
			name:   "controlled by a server of the same name that was deleted",
			owners: []metav1.OwnerReference{predecessor},
			want:   eck.ClusterTakenMessage(server.Name, &predecessor),
		},
		{name: "written by a person", want: eck.ClusterTakenMessage(server.Name, nil)},
		{
			name: "owned by the server, but not as its controller",
			owners: []metav1.OwnerReference{
				{Kind: "SearchServer", Name: "search", UID: server.UID, Controller: new(false)},
			},
			want: eck.ClusterTakenMessage(server.Name, nil),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			es := &esv1.Elasticsearch{ObjectMeta: metav1.ObjectMeta{
				Name:            server.Name,
				Namespace:       server.Namespace,
				OwnerReferences: tt.owners,
			}}

			assert.Equal(t, tt.want, clusterTaken(server, es))
		})
	}
}

// A taken name shows on the condition of the component that writes the
// object, with the reason that a DatabaseServer reports for the same case and
// the message that names the holder. A free name leaves the condition as the
// component reported it.
func TestStageTakenNamesReportsTheHolder(t *testing.T) {
	t.Parallel()

	blocked := func(conditionType string) metav1.Condition {
		return metav1.Condition{Type: conditionType, Status: metav1.ConditionFalse, Reason: "Blocked"}
	}
	contract := eck.ContractTakenMessage("search-config", nil)
	cluster := eck.ClusterTakenMessage("search", nil)

	free := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Generation: 3}}
	free.Status.Conditions = []metav1.Condition{
		blocked(v1.ConditionStorageContractReady), blocked(v1.ConditionElasticsearchReady),
	}
	stageTakenNames(free, resolvedSpec{})
	assert.Equal(t, "Blocked", free.Status.Conditions[0].Reason)
	assert.Equal(t, "Blocked", free.Status.Conditions[1].Reason)

	taken := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Generation: 3}}
	taken.Status.Conditions = []metav1.Condition{
		blocked(v1.ConditionStorageContractReady), blocked(v1.ConditionElasticsearchReady),
	}
	stageTakenNames(taken, resolvedSpec{contractTaken: contract, clusterTaken: cluster})

	for conditionType, want := range map[string]struct{ reason, message string }{
		v1.ConditionStorageContractReady: {v1.ReasonContractTaken, contract},
		v1.ConditionElasticsearchReady:   {v1.ReasonClusterTaken, cluster},
	} {
		condition := meta.FindStatusCondition(taken.Status.Conditions, conditionType)
		require.NotNil(t, condition, conditionType)
		assert.Equal(t, metav1.ConditionFalse, condition.Status, conditionType)
		assert.Equal(t, want.reason, condition.Reason, conditionType)
		assert.Equal(t, want.message, condition.Message, conditionType)
		assert.Equal(t, int64(3), condition.ObservedGeneration, conditionType)
	}
}

// A taken ECK resource stops every component that writes an object that its
// cluster reads, so each of their conditions names it. A component that is
// off for its own reason keeps that reason, and a taken SearchConfig keeps
// its own reason.
func TestStageTakenNamesNamesTheClusterOnEveryComponentThatItStops(t *testing.T) {
	t.Parallel()

	cluster := eck.ClusterTakenMessage("search", nil)
	contract := eck.ContractTakenMessage("search-config", nil)
	monitoring := eck.Resolved{Monitoring: &providersv1.MonitoringSpec{
		ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true},
	}}
	keystore := &eck.SnapshotStorage{
		Config: &v1.ObjectStorageConfig{Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3: &v1.S3Storage{
				BucketName: "camunda-backups",
				Auth:       v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeCredentials},
			},
		}},
		Credentials: &objectstore.Credentials{AccessKeyID: "id", SecretAccessKey: "secret"},
	}
	require.True(t, keystore.Keystore())

	all := []string{
		v1.ConditionCredentialsReady, v1.ConditionKeystoreReady, v1.ConditionElasticsearchReady,
		v1.ConditionStorageContractReady, v1.ConditionMetricsReady,
	}
	tests := []struct {
		name     string
		resolved resolvedSpec
		want     map[string]string
	}{
		{
			name:     "every component on",
			resolved: resolvedSpec{values: monitoring, storage: keystore, clusterTaken: cluster},
			want: map[string]string{
				v1.ConditionCredentialsReady:     v1.ReasonClusterTaken,
				v1.ConditionKeystoreReady:        v1.ReasonClusterTaken,
				v1.ConditionElasticsearchReady:   v1.ReasonClusterTaken,
				v1.ConditionStorageContractReady: v1.ReasonClusterTaken,
				v1.ConditionMetricsReady:         v1.ReasonClusterTaken,
			},
		},
		{
			name:     "no keystore and no monitoring",
			resolved: resolvedSpec{clusterTaken: cluster},
			want: map[string]string{
				v1.ConditionCredentialsReady:     v1.ReasonClusterTaken,
				v1.ConditionKeystoreReady:        "Earlier",
				v1.ConditionElasticsearchReady:   v1.ReasonClusterTaken,
				v1.ConditionStorageContractReady: v1.ReasonClusterTaken,
				v1.ConditionMetricsReady:         "Earlier",
			},
		},
		{
			name:     "the SearchConfig taken too",
			resolved: resolvedSpec{clusterTaken: cluster, contractTaken: contract},
			want: map[string]string{
				v1.ConditionCredentialsReady:     v1.ReasonClusterTaken,
				v1.ConditionKeystoreReady:        "Earlier",
				v1.ConditionElasticsearchReady:   v1.ReasonClusterTaken,
				v1.ConditionStorageContractReady: v1.ReasonContractTaken,
				v1.ConditionMetricsReady:         "Earlier",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := &v1.SearchServer{}
			for _, conditionType := range all {
				server.Status.Conditions = append(server.Status.Conditions, metav1.Condition{
					Type: conditionType, Status: metav1.ConditionFalse, Reason: "Earlier",
				})
			}

			stageTakenNames(server, tt.resolved)

			for conditionType, reason := range tt.want {
				condition := meta.FindStatusCondition(server.Status.Conditions, conditionType)
				require.NotNil(t, condition, conditionType)
				assert.Equal(t, reason, condition.Reason, conditionType)
			}
		})
	}
}

// Ready names a taken name whatever the components report. A taken ECK
// resource wins over a taken SearchConfig.
func TestTakenFailureNamesTheNameThatIsHeld(t *testing.T) {
	t.Parallel()

	contract := eck.ContractTakenMessage("search-config", nil)
	cluster := eck.ClusterTakenMessage("search", nil)

	assert.Nil(t, takenFailure(resolvedSpec{}))
	assert.Equal(
		t, &conditions.PreCheckFailure{Reason: v1.ReasonContractTaken, Message: contract},
		takenFailure(resolvedSpec{contractTaken: contract}),
	)
	assert.Equal(
		t, &conditions.PreCheckFailure{Reason: v1.ReasonClusterTaken, Message: cluster},
		takenFailure(resolvedSpec{contractTaken: contract, clusterTaken: cluster}),
	)
}
