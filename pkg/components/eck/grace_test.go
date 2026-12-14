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

package eck

import (
	"context"
	"testing"
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta/testrestmapper"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestElasticsearchGracePeriod(t *testing.T) {
	const gracePeriod = 30 * time.Minute

	tests := []struct {
		name       string
		health     esv1.ElasticsearchHealth
		since      time.Duration
		wantReason component.Status
	}{
		{
			name:  "keeps Creating inside the grace period",
			since: time.Minute, wantReason: component.AliveCreating,
		},
		{
			name:  "reports Down after the grace period without health",
			since: time.Hour, wantReason: component.Down,
		},
		{
			name:   "reports Degraded after the grace period on yellow health",
			health: esv1.ElasticsearchYellowHealth,
			since:  time.Hour, wantReason: component.Degraded,
		},
		{
			name:   "reports Down after the grace period on red health",
			health: esv1.ElasticsearchRedHealth,
			since:  time.Hour, wantReason: component.Down,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := goldenMinimal()
			comp, err := ElasticsearchComponent(f.server, f.resolve(t), RequestedStorage{}, nil, "", gracePeriod)
			require.NoError(t, err)

			var existing []client.Object
			if tt.health != "" {
				existing = append(existing, &esv1.Elasticsearch{
					ObjectMeta: metav1.ObjectMeta{Name: f.server.Name, Namespace: f.server.Namespace},
					Status:     esv1.ElasticsearchStatus{Health: tt.health},
				})
			}

			cond := reconcileCreating(t, f.server, comp, tt.since, existing...)

			assert.Equal(t, metav1.ConditionFalse, cond.Status)
			assert.Equal(t, string(tt.wantReason), cond.Reason)
		})
	}
}

func TestMetricsGracePeriod(t *testing.T) {
	const gracePeriod = 10 * time.Minute

	tests := []struct {
		name       string
		since      time.Duration
		wantReason component.Status
	}{
		{name: "keeps Creating inside the grace period", since: time.Minute, wantReason: component.AliveCreating},
		{name: "reports Down after the grace period", since: time.Hour, wantReason: component.Down},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := goldenMinimal()
			f.settings.Monitoring = &providersv1.MonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true}}
			comp, err := MetricsComponent(f.server, f.resolve(t), goldenCredentials, false, "", gracePeriod)
			require.NoError(t, err)

			cond := reconcileCreating(t, f.server, comp, tt.since)

			assert.Equal(t, metav1.ConditionFalse, cond.Status)
			assert.Equal(t, string(tt.wantReason), cond.Reason)
		})
	}
}

// A ServiceAccount of the chosen name that another owner controls is not
// applied over, and the Elasticsearch resource after it waits.
func TestServiceAccountOfAnotherOwnerBlocksTheElasticsearch(t *testing.T) {
	f := goldenMinimal()
	f.server.Spec.Identity = &v1.ServerIdentity{ServiceAccountName: "shared-es"}
	comp, err := ElasticsearchComponent(f.server, f.resolve(t), RequestedStorage{}, nil, "", 0)
	require.NoError(t, err)

	foreign := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{
		Name:      "shared-es",
		Namespace: f.server.Namespace,
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: v1.GroupVersion.String(),
			Kind:       "SearchServer",
			Name:       "other-server",
			UID:        "other-uid",
			Controller: new(true),
		}},
	}}

	cond := reconcileOnce(t, f.server, comp, foreign)

	assert.Equal(t, metav1.ConditionFalse, cond.Status)
	assert.Equal(t, string(component.GuardBlocked), cond.Reason)
	assert.Contains(t, cond.Message, "other-server")
}

// reconcileCreating reconciles comp once against a fake API server that
// holds existing, on an owner whose condition has reported Creating for
// since. It returns the condition that the component staged.
func reconcileCreating(
	t *testing.T,
	owner *v1.SearchServer,
	comp *component.Component,
	since time.Duration,
	existing ...client.Object,
) component.Condition {
	t.Helper()

	owner.Status.Conditions = []metav1.Condition{{
		Type:               comp.GetCondition(owner).Type,
		Status:             metav1.ConditionFalse,
		Reason:             string(component.AliveCreating),
		LastTransitionTime: metav1.NewTime(time.Now().Add(-since)),
	}}

	return reconcileOnce(t, owner, comp, existing...)
}

// reconcileOnce reconciles comp once against a fake API server that holds
// existing, and returns the condition that the component staged.
func reconcileOnce(
	t *testing.T,
	owner *v1.SearchServer,
	comp *component.Component,
	existing ...client.Object,
) component.Condition {
	t.Helper()

	scheme := goldenScheme(t)
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithRESTMapper(testrestmapper.TestOnlyStaticRESTMapper(scheme)).
		WithObjects(existing...).
		WithStatusSubresource(existing...).
		Build()
	require.NoError(t, comp.Reconcile(context.Background(), component.ReconcileContext{
		Client:        c,
		APIReader:     c,
		Scheme:        scheme,
		EventRecorder: events.NewFakeRecorder(100),
		Owner:         owner,
	}))

	return comp.GetCondition(owner)
}
