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
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/keycloak"
)

func TestVersionOfLegacyWorkload(t *testing.T) {
	for _, test := range []struct {
		image    string
		keycloak bool
		want     string
	}{
		{"registry:5000/image:8.10.8", false, "8.10.8"},
		{"registry/image:quay-optimized-26.6.4", true, "26.6.4"},
		{"registry/image:26.6.4", true, ""},
		{"registry/image:8.10", false, ""},
		{"registry/image:v8.10.8", false, ""},
		{"registry/image:latest", false, ""},
		{"registry/image:8.10.8@sha256:abc", false, ""},
		{"registry/image:8.10.8-extra", false, ""},
	} {
		assert.Equal(t, test.want, legacyVersion(test.image, test.keycloak), test.image)
	}
}

func TestKeycloakDowngradeWithLeadingZero(t *testing.T) {
	mc := &v1.CamundaManagementCluster{ObjectMeta: metav1.ObjectMeta{Name: "east", Namespace: "test"}}
	mc.Spec.IdentityProvider.Keycloak = &v1.ManagedKeycloakSpec{Version: "26.06.4"}
	mc.Status.Versions = &v1.ManagementVersions{Keycloak: "26.6.5"}
	scheme := runtime.NewScheme()
	require.NoError(t, keycloak.AddToScheme(scheme))
	require.NoError(t, appsv1.AddToScheme(scheme))
	r := &Reconciler{APIReader: fake.NewClientBuilder().WithScheme(scheme).Build()}
	_, err := r.guardVersions(context.Background(), mc)
	require.ErrorContains(t, err, "26.6.5 to 26.06.4")
}

func TestRestoredDeploymentNeedsDowngradeApprovalBeforeAdoption(t *testing.T) {
	ctx := context.Background()
	mc := &v1.CamundaManagementCluster{ObjectMeta: metav1.ObjectMeta{Name: "east", Namespace: "test", UID: "plane"}}
	mc.Spec.Identity.Version = "8.9.15"
	mc.Spec.Console = &v1.ConsoleSpec{Version: "8.9.132"}
	console := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: components.ConsoleName(mc), Namespace: mc.Namespace},
		Spec: appsv1.DeploymentSpec{
			Replicas: new(int32(1)),
			Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
				Containers: []corev1.Container{{Name: "console", Image: "mirror/console:8.9.133"}},
			}},
		},
	}
	c := fake.NewClientBuilder().WithObjects(console).Build()
	r := &Reconciler{APIReader: c, Client: c}
	_, err := r.guardVersions(ctx, mc)
	require.ErrorContains(t, err, "8.9.133 to 8.9.132")
	require.NoError(t, r.suspendWorkloads(ctx, mc))
	require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(console), console))
	require.Equal(t, int32(1), *console.Spec.Replicas)

	other := mc.DeepCopy()
	other.UID = "other"
	other.Name = "west"
	console.OwnerReferences = []metav1.OwnerReference{
		*metav1.NewControllerRef(other, v1.GroupVersion.WithKind("CamundaManagementCluster")),
	}
	require.NoError(t, c.Update(ctx, console))
	_, err = r.guardVersions(ctx, mc)
	require.ErrorContains(t, err, "controlled by CamundaManagementCluster west")
	var unwatched *conditions.UnwatchedPreCheckFailure
	require.ErrorAs(t, err, &unwatched)

	console.OwnerReferences = nil
	console.Spec.Template.Spec.Containers[0].Image = "mirror/console@sha256:abc"
	require.NoError(t, c.Update(ctx, console))
	_, err = r.guardVersions(ctx, mc)
	require.ErrorAs(t, err, &unwatched)
	require.ErrorContains(t, err, components.ManagementVersionAnnotation)
	console.Annotations = map[string]string{components.ManagementVersionAnnotation: "8.9.132"}
	require.NoError(t, c.Update(ctx, console))
	_, err = r.guardVersions(ctx, mc)
	require.NoError(t, err)
}

func TestDisabledAppNeedsAKnownVersionBeforeDeletion(t *testing.T) {
	mc := &v1.CamundaManagementCluster{ObjectMeta: metav1.ObjectMeta{Name: "east", Namespace: "test", UID: "plane"}}
	mc.Spec.Identity.Version = "8.9.15"
	legacy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: components.ConsoleName(mc), Namespace: mc.Namespace,
			OwnerReferences: []metav1.OwnerReference{
				*metav1.NewControllerRef(mc, v1.GroupVersion.WithKind("CamundaManagementCluster")),
			},
		},
		Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "console", Image: "mirror/console@sha256:abc"}},
		}}},
	}
	r := &Reconciler{APIReader: fake.NewClientBuilder().WithObjects(legacy).Build()}
	_, err := r.guardVersions(context.Background(), mc)
	require.ErrorContains(t, err, components.ManagementVersionAnnotation)
}

func TestMissingWorkloadKeepsObservedVersion(t *testing.T) {
	mc := &v1.CamundaManagementCluster{ObjectMeta: metav1.ObjectMeta{Name: "east", Namespace: "test", UID: "plane"}}
	mc.Spec.Identity.Version = "8.9.15"
	mc.Status.Versions = &v1.ManagementVersions{Identity: "8.9.14"}
	mc.Status.Downgrade = &v1.ManagementDowngradeStatus{Observed: map[string]string{"identity": "8.9.16"}}
	r := &Reconciler{APIReader: fake.NewClientBuilder().Build()}
	ctx := context.Background()
	_, err := r.guardVersions(ctx, mc)
	require.ErrorContains(t, err, "8.9.16 to 8.9.15")
	approval, err := json.Marshal(v1.ManagementDowngrade{
		PlaneUID: mc.UID, Sequence: 1, Versions: components.Versions(mc.Spec),
	})
	require.NoError(t, err)
	mc.Annotations = map[string]string{components.AllowVersionDowngradeAnnotation: string(approval)}
	hold, err := r.guardVersions(ctx, mc)
	require.NoError(t, err)
	require.True(t, hold)
	mc.Spec.Identity.Version = "8.9.14"
	hold, err = r.guardVersions(ctx, mc)
	require.NoError(t, err)
	require.True(t, hold)
	_, err = r.guardVersions(ctx, mc)
	require.ErrorContains(t, err, "8.9.16 to 8.9.14")
}

func TestReenableAtLowerVersion(t *testing.T) {
	mc := &v1.CamundaManagementCluster{ObjectMeta: metav1.ObjectMeta{Name: "east", Namespace: "test", UID: "plane"}}
	mc.Spec.Identity.Version = "8.9.15"
	mc.Status.Versions = &v1.ManagementVersions{Identity: "8.9.15", Console: "8.9.131"}
	identity := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{
		Namespace:   mc.Namespace,
		Name:        components.IdentityName(mc),
		Annotations: map[string]string{components.ManagementVersionAnnotation: mc.Spec.Identity.Version},
		OwnerReferences: []metav1.OwnerReference{
			*metav1.NewControllerRef(mc, v1.GroupVersion.WithKind("CamundaManagementCluster")),
		},
	}}
	r := &Reconciler{APIReader: fake.NewClientBuilder().WithObjects(identity).Build()}
	ctx := context.Background()
	require.NoError(t, r.recordApplied(ctx, mc, true))
	require.Empty(t, mc.Status.Versions.Console)
	mc.Spec.Console = &v1.ConsoleSpec{Version: "8.9.129"}
	_, err := r.guardVersions(ctx, mc)
	require.ErrorContains(t, err, "8.9.131 to 8.9.129")
}

func TestPartialRolloutUsesHigherWorkloadVersion(t *testing.T) {
	ctx := context.Background()
	mc := &v1.CamundaManagementCluster{ObjectMeta: metav1.ObjectMeta{Name: "east", Namespace: "test", UID: "plane"}}
	mc.Spec.Identity.Version = "8.10.7"
	mc.Spec.Hub = &v1.HubSpec{Version: "8.10.9"}
	versions := components.Versions(mc.Spec)
	makeDeployment := func(name, version string) *appsv1.Deployment {
		return &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:   mc.Namespace,
				Name:        name,
				Annotations: map[string]string{components.ManagementVersionAnnotation: version},
				OwnerReferences: []metav1.OwnerReference{
					*metav1.NewControllerRef(mc, v1.GroupVersion.WithKind("CamundaManagementCluster")),
				},
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: new(int32(2)),
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{{Name: "restapi", Image: "mirror/hub@sha256:abc"}},
					},
				},
			},
		}
	}
	old := makeDeployment(components.HubRestapiName(mc), "8.10.8")
	newer := makeDeployment(components.HubWebsocketsName(mc), "8.10.10")
	t.Run("a failed upgrade loses its newer deployment", func(t *testing.T) {
		plane := mc.DeepCopy()
		plane.Status.Versions = &v1.ManagementVersions{Identity: "8.10.7", Hub: "8.10.8"}
		plane.Spec.Hub.Version = "8.10.10"
		client := fake.NewClientBuilder().WithObjects(old.DeepCopy(), newer.DeepCopy()).Build()
		reconciler := &Reconciler{APIReader: client}
		require.NoError(t, reconciler.recordApplied(ctx, plane, false))
		require.Equal(t, "8.10.10", plane.Status.Downgrade.Observed["hub"])
		plane.Status.Downgrade = nil
		_, err := reconciler.guardVersions(ctx, plane)
		require.NoError(t, err)
		require.Equal(t, "8.10.8", plane.Status.Versions.Hub)
		require.NoError(t, client.Delete(ctx, newer.DeepCopy()))
		plane.Spec.Hub.Version = "8.10.8"
		_, err = reconciler.guardVersions(ctx, plane)
		require.ErrorContains(t, err, "8.10.10 to 8.10.8")
	})
	c := fake.NewClientBuilder().WithObjects(old, newer).Build()
	r := &Reconciler{APIReader: c, Client: c}
	check := func(reason string, stage bool) {
		t.Helper()
		hold, err := r.guardVersions(ctx, mc)
		assert.Equal(t, stage, hold)
		if reason == "" {
			require.NoError(t, err)
			return
		}
		require.ErrorContains(t, err, reason)
	}
	approve := func(uid string, sequence int64, v v1.ManagementVersions) {
		data, err := json.Marshal(v1.ManagementDowngrade{PlaneUID: types.UID(uid), Sequence: sequence, Versions: v})
		require.NoError(t, err)
		mc.Annotations = map[string]string{components.AllowVersionDowngradeAnnotation: string(data)}
	}
	check("8.10.10", false)
	require.NotNil(t, mc.Status.Downgrade)
	assert.Equal(t, "8.10.10", mc.Status.Downgrade.Observed["hub"])
	approve("other", 1, versions)
	check("8.10.10", false)
	approve("plane", 2, versions)
	check("8.10.10", false)
	approve("plane", 1, versions)
	mc.Spec.Suspend = true
	check("8.10.10", false)
	require.NoError(t, r.suspendWorkloads(ctx, mc))
	require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(old), old))
	assert.Zero(t, *old.Spec.Replicas)
	assert.Equal(t, "mirror/hub@sha256:abc", old.Spec.Template.Spec.Containers[0].Image)
	mc.Spec.Suspend = false
	mc.Status.Downgrade = nil
	check("", true)
	observed := map[string]string{"hub": "8.10.10"}
	require.Equal(
		t, &v1.ManagementDowngradeStatus{
			Sequence: 1, Target: &versions, Observed: observed,
		}, mc.Status.Downgrade,
	)
	delete(mc.Annotations, components.AllowVersionDowngradeAnnotation)
	check("", false)
	approved := mc.DeepCopy()
	mc.Spec.Hub.Version = "8.10.11"
	check("", true)
	require.Equal(t, &v1.ManagementDowngradeStatus{Sequence: 1, Observed: observed}, mc.Status.Downgrade)
	mc.Status = approved.Status
	check("", true)
	check("", false)
	mc.Spec.Hub.Version = "8.10.7"
	check("8.10.10", false)
	assert.Nil(t, mc.Status.Downgrade.Target)
	mc.Spec.Hub.Version = "8.10.9"
	approve("plane", 1, versions)
	check("8.10.10", false)
	mc.Spec.Hub = nil
	check("", true)
	require.Equal(t, "8.10.10", mc.Status.Downgrade.Inactive["hub"])
	check("", false)
	require.NoError(t, c.Delete(ctx, newer))
	mc.Spec.Hub = &v1.HubSpec{Version: "8.10.9"}
	check("8.10.10", false)
	old.Annotations = nil
	require.NoError(t, c.Update(ctx, old))
	check("camunda.io/management-version", false)
}
