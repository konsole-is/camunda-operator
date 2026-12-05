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

package managementdatabases

import (
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta/testrestmapper"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/planedatabases"
	"github.com/konsole-is/camunda-operator/pkg/pluginbacking"
)

func TestBackingDeletesTheUnlistedDatabasesOnlyIfOwned(t *testing.T) {
	t.Parallel()

	owner := testOwner()
	owned := &v1.Database{ObjectMeta: metav1.ObjectMeta{
		Name: "ops-keycloak", Namespace: "ops-ns",
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: pluginsv1alpha1.GroupVersion.String(), Kind: "PluginRequest", Name: owner.Name, UID: owner.UID,
		}},
	}}
	foreign := &v1.Database{ObjectMeta: metav1.ObjectMeta{Name: "ops-web-modeler", Namespace: "ops-ns"}}
	c := testClient(t, owner, owned, foreign)

	b, err := NewBacking(goldenValues(planedatabases.Identity), pluginbacking.Lifecycle{}, "Ready")
	require.NoError(t, err)
	require.NoError(t, b.Component.Reconcile(t.Context(), component.ReconcileContext{
		Client: c, APIReader: c, Scheme: c.Scheme(), Owner: owner, EventRecorder: events.NewFakeRecorder(100),
	}))

	assert.NoError(t, c.Get(t.Context(), key("ops-db"), &v1.DatabaseServer{}))
	assert.NoError(t, c.Get(t.Context(), key("ops-identity"), &v1.Database{}))
	assert.True(
		t, apierrors.IsNotFound(c.Get(t.Context(), key("ops-keycloak"), &v1.Database{})),
		"an unlisted Database that the owner owns goes",
	)
	assert.NoError(
		t, c.Get(t.Context(), key("ops-web-modeler"), &v1.Database{}),
		"an unlisted Database that the owner does not own stays",
	)
}

// A plane that moves from Web Modeler to Hub lists hub in place of
// webModeler, and keeps the data of Web Modeler.
func TestBackingKeepsTheDatabaseOfWebModeler(t *testing.T) {
	t.Parallel()

	owner := testOwner()
	shared := &v1.Database{ObjectMeta: metav1.ObjectMeta{
		Name: "ops-web-modeler", Namespace: "ops-ns",
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: pluginsv1alpha1.GroupVersion.String(), Kind: "PluginRequest", Name: owner.Name, UID: owner.UID,
		}},
	}}
	c := testClient(t, owner, shared)

	b, err := NewBacking(
		goldenValues(planedatabases.Identity, planedatabases.Hub), pluginbacking.Lifecycle{}, "Ready",
	)
	require.NoError(t, err)
	require.NoError(t, b.Component.Reconcile(t.Context(), component.ReconcileContext{
		Client: c, APIReader: c, Scheme: c.Scheme(), Owner: owner, EventRecorder: events.NewFakeRecorder(100),
	}))

	var db v1.Database
	require.NoError(t, c.Get(t.Context(), key("ops-web-modeler"), &db), "the Database of Web Modeler stays")
	assert.Equal(t, "web_modeler", db.Spec.DatabaseName)
	assert.Equal(t, "ops-web-modeler", db.Spec.DatabaseConfig)
	assert.NotNil(t, b.Databases[planedatabases.Hub], "Hub reads the condition of the Database")
	assert.Nil(t, b.Databases[planedatabases.WebModeler], "an unlisted component has no cell")
}

func TestBackingOfADeletedRequestDeletesEveryOwnedObjectAndNothingElse(t *testing.T) {
	t.Parallel()

	owner := testOwner()
	ref := []metav1.OwnerReference{
		{APIVersion: pluginsv1alpha1.GroupVersion.String(), Kind: "PluginRequest", Name: owner.Name, UID: owner.UID},
	}
	c := testClient(
		t, owner,
		&v1.Database{ObjectMeta: metav1.ObjectMeta{Name: "ops-identity", Namespace: "ops-ns", OwnerReferences: ref}},
		&v1.Database{ObjectMeta: metav1.ObjectMeta{Name: "ops-keycloak", Namespace: "ops-ns"}},
		&v1.DatabaseServer{ObjectMeta: metav1.ObjectMeta{Name: "ops-db", Namespace: "ops-ns", OwnerReferences: ref}},
	)

	b, err := NewBacking(
		goldenValues(), pluginbacking.Deleting(pluginsv1alpha1.DeletionPolicyDelete), "Ready",
	)
	require.NoError(t, err)
	require.NoError(t, b.Component.Reconcile(t.Context(), component.ReconcileContext{
		Client: c, APIReader: c, Scheme: c.Scheme(), Owner: owner, EventRecorder: events.NewFakeRecorder(100),
	}))

	assert.True(
		t, apierrors.IsNotFound(c.Get(t.Context(), key("ops-identity"), &v1.Database{})),
		"an owned Database of a component that is not listed goes too",
	)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key("ops-db"), &v1.DatabaseServer{})))
	assert.NoError(
		t, c.Get(t.Context(), key("ops-keycloak"), &v1.Database{}),
		"a Database that the owner does not own stays",
	)
	assert.True(
		t, apierrors.IsNotFound(c.Get(t.Context(), key("ops-web-modeler"), &v1.Database{})),
		"nothing is created",
	)
}

func TestBackingOfAnOrphanedRequestRemovesTheOwnerReferenceAndKeepsTheObjects(t *testing.T) {
	t.Parallel()

	owner := testOwner()
	ref := []metav1.OwnerReference{{
		APIVersion: pluginsv1alpha1.GroupVersion.String(), Kind: "PluginRequest", Name: owner.Name, UID: owner.UID,
		Controller: new(true), BlockOwnerDeletion: new(true),
	}}
	v := goldenValues()
	objs := make([]client.Object, 0, len(planedatabases.All)+2)
	objs = append(objs, owner)
	for _, c := range planedatabases.Distinct() {
		db := Database(v, c)
		db.OwnerReferences = ref
		objs = append(objs, db)
	}
	server := Server(v)
	server.OwnerReferences = ref
	objs = append(objs, server)
	c := testClient(t, objs...)

	b, err := NewBacking(v, pluginbacking.Deleting(pluginsv1alpha1.DeletionPolicyOrphan), "Ready")
	require.NoError(t, err)
	require.NoError(t, b.Component.Reconcile(t.Context(), component.ReconcileContext{
		Client: c, APIReader: c, Scheme: c.Scheme(), Owner: owner, EventRecorder: events.NewFakeRecorder(100),
	}))

	for _, name := range []string{"ops-keycloak", "ops-identity", "ops-web-modeler"} {
		var db v1.Database
		require.NoError(t, c.Get(t.Context(), key(name), &db))
		assert.Empty(t, db.OwnerReferences, name)
	}
	var live v1.DatabaseServer
	require.NoError(t, c.Get(t.Context(), key("ops-db"), &live))
	assert.Empty(t, live.OwnerReferences)
}

func testOwner() *pluginsv1alpha1.PluginRequest {
	return &pluginsv1alpha1.PluginRequest{
		ObjectMeta: metav1.ObjectMeta{Name: "ops-management-database", Namespace: "ops-ns", UID: "owner-uid"},
	}
}

func testClient(t *testing.T, objs ...client.Object) client.Client {
	scheme := runtime.NewScheme()
	require.NoError(t, pluginsv1alpha1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithRESTMapper(testrestmapper.TestOnlyStaticRESTMapper(scheme)).
		WithObjects(objs...).
		WithStatusSubresource(&v1.DatabaseServer{}, &v1.Database{}).
		Build()
}

func key(name string) client.ObjectKey {
	return client.ObjectKey{Namespace: "ops-ns", Name: name}
}
