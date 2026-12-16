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

package searchconfig

import (
	"context"
	"testing"
	"time"

	ocm "github.com/sourcehawk/go-crd-condition-metrics/pkg/crd-condition-metrics"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// conditionSeries is a metrics recorder that keeps the condition series of
// each object, as the condition gauge on /metrics does.
type conditionSeries map[string]map[string]string

func (s conditionSeries) RecordConditionFor(
	kind string, object ocm.ObjectLike,
	conditionType, conditionStatus, _ string, _ time.Time,
	_ ...string,
) {
	key := kind + "/" + object.GetNamespace() + "/" + object.GetName()
	if s[key] == nil {
		s[key] = map[string]string{}
	}
	s[key][conditionType] = conditionStatus
}

func (s conditionSeries) RecordResourceApply(component.ResourceMetricLabels, concepts.ConvergingOperation) {
}

func (s conditionSeries) RecordResourceApplyError(component.ResourceMetricLabels) {}

func (s conditionSeries) RemoveConditionsFor(kind string, object ocm.ObjectLike) int {
	key := kind + "/" + object.GetNamespace() + "/" + object.GetName()
	removed := len(s[key])
	delete(s, key)
	return removed
}

func TestReconcileDropsTheSeriesOfARemovedRepositoryCondition(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	search := probedSearchConfig()
	search.Status.Conditions = []metav1.Condition{{
		Type:               v1.ConditionSnapshotRepositoryReady,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonSnapshotRepositoryRegistered,
		LastTransitionTime: metav1.Now(),
	}}
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(search, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "es-credentials", Namespace: "camunda"},
			Data:       map[string][]byte{"username": []byte("u"), "password": []byte("p")},
		}).
		WithStatusSubresource(&v1.SearchConfig{}).
		Build()
	series := conditionSeries{}
	series.RecordConditionFor(
		search.GetKind(), search, v1.ConditionSnapshotRepositoryReady, "True", "Registered", time.Now(),
	)
	answers := &probeAnswers{version: "9.4.10"}
	r := &SearchConfigReconciler{Client: c, APIReader: c, Scheme: scheme, Metrics: series, Probe: answers.probe}

	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(search)})
	require.NoError(t, err)

	assert.Equal(
		t,
		conditionSeries{search.GetKind() + "/camunda/storage": {v1.ConditionReady: "True"}},
		series,
	)
}

func TestReconcileKeepsTheSeriesOfAReportedRepositoryCondition(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	search := probedSearchConfig()
	search.Spec.SnapshotRepository = "camunda-backups"
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(search, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "es-credentials", Namespace: "camunda"},
			Data:       map[string][]byte{"username": []byte("u"), "password": []byte("p")},
		}).
		WithStatusSubresource(&v1.SearchConfig{}).
		Build()
	series := conditionSeries{}
	versions := &probeAnswers{version: "9.4.10"}
	repositories := &repositoryAnswers{registered: true}
	r := &SearchConfigReconciler{
		Client:          c,
		APIReader:       c,
		Scheme:          scheme,
		Metrics:         series,
		Probe:           versions.probe,
		RepositoryProbe: repositories.probe,
	}

	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(search)})
	require.NoError(t, err)

	assert.Equal(
		t,
		conditionSeries{search.GetKind() + "/camunda/storage": {
			v1.ConditionReady:                   "True",
			v1.ConditionSnapshotRepositoryReady: "True",
		}},
		series,
	)
}
