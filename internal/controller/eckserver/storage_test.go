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
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

// The request annotation is read live. The cache can still hold the ECK resource
// from before the last apply, and an old request there reports the same
// shrink again.
func TestDataVolumesReadsTheRequestLive(t *testing.T) {
	t.Parallel()

	s := runtime.NewScheme()
	require.NoError(t, scheme.AddToScheme(s))
	require.NoError(t, esv1.AddToScheme(s))

	server := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Name: "es", Namespace: "ns", UID: "server-uid"}}
	stale := &esv1.Elasticsearch{ObjectMeta: metav1.ObjectMeta{
		Name:      "es",
		Namespace: "ns",
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: v1.GroupVersion.String(),
			Kind:       "SearchServer",
			Name:       "es",
			UID:        server.UID,
			Controller: new(true),
		}},
	}}
	applied := stale.DeepCopy()
	applied.Annotations = map[string]string{
		eck.RequestedStorageSizeAnnotation:  "512Mi",
		eck.RequestedStorageClassAnnotation: "class-b",
	}

	r := &Reconciler{
		Client:    fake.NewClientBuilder().WithScheme(s).WithObjects(stale).Build(),
		APIReader: fake.NewClientBuilder().WithScheme(s).WithObjects(applied).Build(),
	}

	volumes, err := r.dataVolumes(t.Context(), server)
	require.NoError(t, err)
	assert.Equal(t, "512Mi", volumes.requested)
	assert.Equal(t, new("class-b"), volumes.requestedClass)
}

// An ECK resource of the same name that another owner controls never takes the
// request of this server, so a shrink under it records no event.
func TestKeepAppliedStorageSizeRecordsNothingUnderAForeignResource(t *testing.T) {
	t.Parallel()

	s := runtime.NewScheme()
	require.NoError(t, scheme.AddToScheme(s))
	require.NoError(t, esv1.AddToScheme(s))
	require.NoError(t, v1.AddToScheme(s))

	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "es", Namespace: "ns", UID: "server-uid"},
	}
	foreign := &esv1.Elasticsearch{ObjectMeta: metav1.ObjectMeta{
		Name:      "es",
		Namespace: "ns",
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: v1.GroupVersion.String(),
			Kind:       "SearchServer",
			Name:       "other",
			UID:        "other-uid",
			Controller: new(true),
		}},
	}}
	foreign.Spec.NodeSets = []esv1.NodeSet{{
		Name: "default",
		VolumeClaimTemplates: []corev1.PersistentVolumeClaim{{
			ObjectMeta: metav1.ObjectMeta{Name: eck.DataVolumeClaimName},
			Spec: corev1.PersistentVolumeClaimSpec{Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("4Gi")},
			}},
		}},
	}}

	recorder := events.NewFakeRecorder(4)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(foreign).Build()
	r := &Reconciler{Client: c, APIReader: c, EventRecorder: recorder}

	volumes, err := r.dataVolumes(t.Context(), server)
	require.NoError(t, err)

	values := eck.Resolved{StorageSize: resource.MustParse("1Gi")}
	r.keepAppliedStorageSize(server, &values, volumes)

	assert.Empty(t, recorder.Events)
}

// The data volume claim keeps the largest size, and a requested shrink records
// an event while the applied ECK resource does not carry that request.
func TestKeepAppliedStorageSize(t *testing.T) {
	t.Parallel()

	applied := func(size, requested string) dataVolumes {
		return dataVolumes{
			applied: &corev1.PersistentVolumeClaimSpec{Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(size)},
			}},
			requested: requested,
		}
	}
	retained := dataVolumes{volumes: []v1.VolumeStatus{{Name: "data-0", Capacity: resource.MustParse("1Gi")}}}

	tests := []struct {
		name          string
		volumes       dataVolumes
		suspend       bool
		requested     string
		wantSize      string
		wantRequested string
		wantEvent     bool
	}{
		{
			name:          "a size above the applied one",
			volumes:       applied("1Gi", "1Gi"),
			requested:     "2Gi",
			wantSize:      "2Gi",
			wantRequested: "2Gi",
		},
		{
			name:          "a shrink, first asked for",
			volumes:       applied("1Gi", "1Gi"),
			requested:     "512Mi",
			wantSize:      "1Gi",
			wantRequested: "512Mi",
			wantEvent:     true,
		},
		{
			name:          "a shrink, already asked for",
			volumes:       applied("1Gi", "512Mi"),
			requested:     "512Mi",
			wantSize:      "1Gi",
			wantRequested: "512Mi",
		},
		{
			name:          "suspended with the ECK resource still there",
			volumes:       applied("1Gi", "1Gi"),
			suspend:       true,
			requested:     "512Mi",
			wantSize:      "1Gi",
			wantRequested: "1Gi",
		},
		{
			name:      "suspended with only the retained volumes",
			volumes:   retained,
			suspend:   true,
			requested: "512Mi",
			wantSize:  "1Gi",
		},
		{
			name:          "the retained volumes after a resume",
			volumes:       retained,
			requested:     "512Mi",
			wantSize:      "1Gi",
			wantRequested: "512Mi",
			wantEvent:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			recorder := events.NewFakeRecorder(1)
			r := &Reconciler{EventRecorder: recorder}
			server := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Name: "es", Namespace: "ns"}}
			values := eck.Resolved{StorageSize: resource.MustParse(tt.requested), Suspend: tt.suspend}

			requested := r.keepAppliedStorageSize(server, &values, tt.volumes)

			if tt.wantRequested == "" {
				assert.Nil(t, requested)
			} else {
				require.NotNil(t, requested)
				assert.Equal(t, tt.wantRequested, requested.String())
			}
			assert.Equal(t, tt.wantSize, values.StorageSize.String())
			if !tt.wantEvent {
				assert.Empty(t, recorder.Events)
				return
			}
			require.Len(t, recorder.Events, 1)
			assert.Contains(t, <-recorder.Events, eventReasonStorageShrinkIgnored)
		})
	}
}

// The data volume claim keeps the class of the applied ECK resource, and a
// requested class records an event while that resource does not carry it.
func TestKeepAppliedStorageClass(t *testing.T) {
	t.Parallel()

	applied := func(class *string, requested *string) dataVolumes {
		return dataVolumes{
			applied:        &corev1.PersistentVolumeClaimSpec{StorageClassName: class},
			requestedClass: requested,
		}
	}

	tests := []struct {
		name      string
		volumes   dataVolumes
		suspend   bool
		requested *string
		wantClass *string
		// wantEvent is the message of the event that the call records, or
		// empty for no event.
		wantEvent string
		// keepsRequest expects the request that the applied resource carries in
		// place of the requested class.
		keepsRequest bool
	}{
		{
			name:      "no applied ECK resource",
			volumes:   dataVolumes{},
			requested: new("class-b"),
			wantClass: new("class-b"),
		},
		{
			name:      "the applied class",
			volumes:   applied(new("class-a"), new("class-a")),
			requested: new("class-a"),
			wantClass: new("class-a"),
		},
		{
			name:      "another class, first asked for",
			volumes:   applied(new("class-a"), new("class-a")),
			requested: new("class-b"),
			wantClass: new("class-a"),
			wantEvent: `The StorageClass "class-b" is not applied. The data volume claim of the Elasticsearch ` +
				`resource keeps the StorageClass "class-a", because ECK cannot change it`,
		},
		{
			name:      "another class, already asked for",
			volumes:   applied(new("class-a"), new("class-b")),
			requested: new("class-b"),
			wantClass: new("class-a"),
		},
		{
			name:      "a class on a claim without one",
			volumes:   applied(nil, nil),
			requested: new("class-b"),
			wantEvent: `The StorageClass "class-b" is not applied. The data volumes keep the default ` +
				`StorageClass that they got when they were created, because ECK cannot change it`,
		},
		{
			name:      "no class on a claim with one",
			volumes:   applied(new("class-a"), new("class-a")),
			requested: nil,
			wantClass: new("class-a"),
			wantEvent: `The change to the default StorageClass is not applied. The data volume claim of the ` +
				`Elasticsearch resource keeps the StorageClass "class-a", because ECK cannot change it`,
		},
		{
			name:      "no class, already asked for",
			volumes:   applied(new("class-a"), nil),
			requested: nil,
			wantClass: new("class-a"),
		},
		{
			name:         "suspended with the ECK resource still there",
			volumes:      applied(new("class-a"), new("class-a")),
			suspend:      true,
			requested:    new("class-b"),
			wantClass:    new("class-a"),
			keepsRequest: true,
		},
		{
			name:      "an ECK resource that another owner controls",
			volumes:   dataVolumes{taken: eck.ClusterTakenMessage("es", nil)},
			requested: new("class-b"),
			wantClass: new("class-b"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			recorder := events.NewFakeRecorder(1)
			r := &Reconciler{EventRecorder: recorder}
			server := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Name: "es", Namespace: "ns"}}
			values := eck.Resolved{StorageClassName: tt.requested, Suspend: tt.suspend}

			requested := r.keepAppliedStorageClass(server, &values, tt.volumes)

			wantRequested := tt.requested
			if tt.keepsRequest {
				wantRequested = tt.volumes.requestedClass
			}
			assert.Equal(t, wantRequested, requested)
			assert.Equal(t, tt.wantClass, values.StorageClassName)
			if tt.wantEvent == "" {
				assert.Empty(t, recorder.Events)
				return
			}
			require.Len(t, recorder.Events, 1)
			event := <-recorder.Events
			assert.Contains(t, event, eventReasonStorageClassChangeIgnored)
			assert.Contains(t, event, tt.wantEvent)
		})
	}
}
