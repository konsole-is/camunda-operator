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

package disruptionbudgets

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

func cluster(uid types.UID) *v1.CamundaCluster {
	return &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: "demo", UID: uid}}
}

func TestOthersLeavesOutTheBudgetsOfTheOwnerAndOfOtherNamespaces(t *testing.T) {
	budget := func(namespace, name string, controller types.UID) client.Object {
		obj := &policyv1.PodDisruptionBudget{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
		if controller != "" {
			obj.OwnerReferences = []metav1.OwnerReference{{
				APIVersion: "core.camunda.io/v1",
				Kind:       "CamundaCluster",
				Name:       "demo",
				UID:        controller,
				Controller: new(true),
			}}
		}
		return obj
	}
	scheme := runtime.NewScheme()
	require.NoError(t, policyv1.AddToScheme(scheme))
	reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		budget("ns", "own", "new"),
		budget("ns", "of-a-deleted-cluster-with-this-name", "old"),
		budget("ns", "mine", ""),
		budget("elsewhere", "far", ""),
	).Build()

	got, err := Others(t.Context(), reader, cluster("new"))

	require.NoError(t, err)
	names := make([]string, 0, len(got))
	for _, other := range got {
		names = append(names, other.Name)
	}
	assert.ElementsMatch(t, []string{"of-a-deleted-cluster-with-this-name", "mine"}, names)
}

func drain(recorder *events.FakeRecorder) []string {
	var recorded []string
	for {
		select {
		case line := <-recorder.Events:
			recorded = append(recorded, line)
		default:
			return recorded
		}
	}
}

func TestTheReporterRecordsEachSkippedBudgetOnce(t *testing.T) {
	recorder := events.NewFakeRecorder(10)
	var reporter Reporter
	zeebe := disruptionbudget.Yield{Workload: "demo-zeebe", Budget: "mine", SelectsPods: true}
	gateway := disruptionbudget.Yield{Workload: "demo-gateway", Budget: "demo-gateway"}

	reporter.Report(recorder, cluster("a"), []disruptionbudget.Yield{zeebe})
	recorded := drain(recorder)
	require.Len(t, recorded, 1)
	assert.Contains(t, recorded[0], "Normal PodDisruptionBudgetSkipped")
	assert.Contains(
		t, recorded[0], `for "demo-zeebe", because the existing PodDisruptionBudget "mine" selects its pods`,
	)

	reporter.Report(recorder, cluster("a"), []disruptionbudget.Yield{zeebe})
	assert.Empty(t, drain(recorder), "nothing changed")

	reporter.Report(recorder, cluster("a"), []disruptionbudget.Yield{zeebe, gateway})
	recorded = drain(recorder)
	require.Len(t, recorded, 1, "only the new one")
	assert.Contains(t, recorded[0], `the existing PodDisruptionBudget "demo-gateway" has the name of the workload`)

	reporter.Report(recorder, cluster("a"), nil)
	assert.Empty(t, drain(recorder))
	reporter.Report(recorder, cluster("a"), []disruptionbudget.Yield{zeebe})
	assert.Len(t, drain(recorder), 1, "the other budget came back")
}

func TestTheReporterTakesARecreatedOwnerAsNew(t *testing.T) {
	recorder := events.NewFakeRecorder(10)
	var reporter Reporter
	yields := []disruptionbudget.Yield{{Workload: "demo-zeebe", Budget: "mine", SelectsPods: true}}

	reporter.Report(recorder, cluster("a"), yields)
	reporter.Report(recorder, cluster("b"), yields)
	assert.Len(t, drain(recorder), 2, "another UID")

	reporter.Forget(client.ObjectKeyFromObject(cluster("b")))
	reporter.Report(recorder, cluster("b"), yields)
	assert.Len(t, drain(recorder), 1, "forgotten")
}

// A delete that conflicts with a status write is not repeated in the same
// reconcile, so that write must cause the next one.
func TestTheWatchFollowsTheStatusOfTheBudgetsOfTheOperatorOnly(t *testing.T) {
	statusWrite := func(budgetLabels map[string]string) event.UpdateEvent {
		old := &policyv1.PodDisruptionBudget{ObjectMeta: metav1.ObjectMeta{
			Namespace: "ns", Name: "demo-zeebe", Generation: 1, ResourceVersion: "1", Labels: budgetLabels,
		}}
		written := old.DeepCopy()
		written.ResourceVersion = "2"

		return event.UpdateEvent{ObjectOld: old, ObjectNew: written}
	}

	own := labels.Managed(labels.Cluster("demo"), "zeebe")
	assert.True(t, changed().Update(statusWrite(own)))
	assert.False(t, changed().Update(statusWrite(map[string]string{"team": "payments"})))

	edited := statusWrite(nil)
	edited.ObjectNew.SetGeneration(2)
	assert.True(t, changed().Update(edited), "a new selector of any budget counts")
}
