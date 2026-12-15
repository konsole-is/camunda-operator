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

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta/testrestmapper"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/credentials"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
)

// An ECK resource that nothing controls holds data that the server did not
// build. The component reports Blocked on it, suspended or not, and writes
// nothing over it.
func TestATakenClusterKeepsTheElasticsearchOfItsHolder(t *testing.T) {
	for _, suspend := range []bool{false, true} {
		t.Run(map[bool]string{false: "running", true: "suspended"}[suspend], func(t *testing.T) {
			f := goldenMinimal()
			f.server.Spec.Suspend = suspend
			message := ClusterTakenMessage(ElasticsearchName(f.server), nil)
			comp, err := ElasticsearchComponent(f.server, f.resolve(t), RequestedStorage{}, nil, message, 0)
			require.NoError(t, err)

			holder := &esv1.Elasticsearch{
				ObjectMeta: metav1.ObjectMeta{Name: ElasticsearchName(f.server), Namespace: f.server.Namespace},
				Spec: esv1.ElasticsearchSpec{
					Version:  "8.17.0",
					NodeSets: []esv1.NodeSet{{Name: "data", Count: 5}},
				},
			}
			c, cond := reconcileWith(t, f.server, comp, holder)

			assert.Equal(t, metav1.ConditionFalse, cond.Status)
			assert.Equal(t, string(component.GuardBlocked), cond.Reason)
			assert.Contains(t, cond.Message, message)

			var live esv1.Elasticsearch
			require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(holder), &live))
			assert.Empty(t, live.OwnerReferences)
			assert.Equal(t, holder.Spec, live.Spec)

			err = c.Get(
				context.Background(),
				client.ObjectKey{Namespace: f.server.Namespace, Name: ServiceAccountName(f.server)},
				&corev1.ServiceAccount{},
			)
			assert.True(t, apierrors.IsNotFound(err), "%v", err)
		})
	}
}

// The pods of the holder can run under the ServiceAccount of the derived name,
// and the annotations of the account give them a cloud identity. The account
// that the server wrote goes, so the pods of the holder do not keep the
// identity of the server. An account that the server does not control stays
// as it is.
func TestATakenClusterLeavesNoServiceAccountOfTheServer(t *testing.T) {
	f := goldenMinimal()
	f.server.UID = "server-uid"
	values := f.resolve(t)
	message := ClusterTakenMessage(ElasticsearchName(f.server), nil)

	tests := []struct {
		name   string
		owners []metav1.OwnerReference
		kept   bool
	}{
		{
			name: "written by the server",
			owners: []metav1.OwnerReference{{
				APIVersion: v1.GroupVersion.String(), Kind: "SearchServer",
				Name: f.server.Name, UID: f.server.UID, Controller: new(true),
			}},
		},
		{name: "written by a person", kept: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{
				Name:            values.ServiceAccountName,
				Namespace:       f.server.Namespace,
				OwnerReferences: tt.owners,
				Annotations:     map[string]string{"example.com/identity": "before"},
			}}
			comp, err := ElasticsearchComponent(f.server, values, RequestedStorage{}, nil, message, 0)
			require.NoError(t, err)

			c, _ := reconcileWith(t, f.server, comp, account)

			var live corev1.ServiceAccount
			err = c.Get(context.Background(), client.ObjectKeyFromObject(account), &live)
			if !tt.kept {
				assert.True(t, apierrors.IsNotFound(err), "%v", err)
				return
			}
			require.NoError(t, err)
			assert.Empty(t, live.OwnerReferences)
			assert.Equal(t, account.Annotations, live.Annotations)
			assert.Equal(t, account.Labels, live.Labels)
		})
	}
}

// An account that identity.serviceAccountName names is the user's, and other
// workloads can run under it. A taken ECK name leaves it as it is, also when
// the server took it over.
func TestATakenClusterKeepsTheServiceAccountThatTheUserNamed(t *testing.T) {
	f := goldenMinimal()
	f.server.UID = "server-uid"
	f.server.Spec.Identity = &v1.ServerIdentity{ServiceAccountName: "shared-identity"}
	values := f.resolve(t)
	require.Equal(t, "shared-identity", values.ServiceAccountName)
	message := ClusterTakenMessage(ElasticsearchName(f.server), nil)

	account := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{
		Name:      values.ServiceAccountName,
		Namespace: f.server.Namespace,
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: v1.GroupVersion.String(), Kind: "SearchServer",
			Name: f.server.Name, UID: f.server.UID, Controller: new(true),
		}},
		Annotations: map[string]string{"example.com/identity": "before"},
	}}
	comp, err := ElasticsearchComponent(f.server, values, RequestedStorage{}, nil, message, 0)
	require.NoError(t, err)

	c, cond := reconcileWith(t, f.server, comp, account)

	assert.Equal(t, string(component.GuardBlocked), cond.Reason)
	var live corev1.ServiceAccount
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(account), &live))
	assert.Equal(t, account.OwnerReferences, live.OwnerReferences)
	assert.Equal(t, account.Annotations, live.Annotations)
	assert.Equal(t, account.Labels, live.Labels)
}

// The file realm, the roles, and the keystore of the server carry the names
// that the cluster of the holder reads, so none of them is written.
func TestATakenClusterWritesNoSecretThatTheClusterReads(t *testing.T) {
	f := goldenMinimal()
	message := ClusterTakenMessage(ElasticsearchName(f.server), nil)
	storage := &SnapshotStorage{
		Config:      s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}),
		Credentials: &objectstore.Credentials{AccessKeyID: "id", SecretAccessKey: "secret"},
	}

	credentialsComp, err := CredentialsComponent(f.server, credentials.Password{Value: "s3cret"}, message)
	require.NoError(t, err)
	keystoreComp, err := KeystoreComponent(f.server, storage, message)
	require.NoError(t, err)

	for _, comp := range []*component.Component{credentialsComp, keystoreComp} {
		c, cond := reconcileWith(t, f.server, comp)

		assert.Equal(t, string(component.GuardBlocked), cond.Reason, cond.Type)
		for _, name := range []string{UserSecretName(f.server), RolesSecretName(f.server), KeystoreSecretName(f.server)} {
			err := c.Get(
				context.Background(),
				client.ObjectKey{Namespace: f.server.Namespace, Name: name},
				&corev1.Secret{},
			)
			assert.True(t, apierrors.IsNotFound(err), "%s: %v", name, err)
		}
	}
}

// A SearchConfig that the server published names the endpoint and the CA of
// the cluster of the holder once the ECK resource is not the server's, so it
// goes. One that the server did not publish stays.
func TestATakenClusterWithdrawsTheSearchConfigOfTheServer(t *testing.T) {
	f := goldenMinimal()
	f.server.UID = "server-uid"
	values := f.resolve(t)
	message := ClusterTakenMessage(ElasticsearchName(f.server), nil)
	userSecret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
		Name: UserSecretName(f.server), Namespace: f.server.Namespace,
	}}

	tests := []struct {
		name   string
		owners []metav1.OwnerReference
		kept   bool
	}{
		{
			name: "published by the server",
			owners: []metav1.OwnerReference{{
				APIVersion: v1.GroupVersion.String(), Kind: "SearchServer",
				Name: f.server.Name, UID: f.server.UID, Controller: new(true),
			}},
		},
		{name: "written by a person", kept: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contract := &v1.SearchConfig{ObjectMeta: metav1.ObjectMeta{
				Name: values.SearchConfig, Namespace: f.server.Namespace, OwnerReferences: tt.owners,
			}}
			comp, err := StorageContractComponent(f.server, values, nil, "", "", message)
			require.NoError(t, err)

			c, cond := reconcileWith(t, f.server, comp, userSecret, contract)

			assert.Equal(t, string(component.Disabled), cond.Reason)
			err = c.Get(context.Background(), client.ObjectKeyFromObject(contract), &v1.SearchConfig{})
			if tt.kept {
				assert.NoError(t, err)
				return
			}
			assert.True(t, apierrors.IsNotFound(err), "%v", err)
		})
	}
}

// The exporter reads the cluster of the holder through the derived HTTPS
// Service, so it is off while the ECK resource is not the server's.
func TestATakenClusterTurnsTheExporterOff(t *testing.T) {
	f := goldenRealistic()
	values := f.resolve(t)
	require.True(t, MonitoringEnabled(values))

	taken := ClusterTakenMessage(ElasticsearchName(f.server), nil)
	comp, err := MetricsComponent(f.server, values, goldenCredentials, true, taken, 0)
	require.NoError(t, err)

	_, cond := reconcileWith(t, f.server, comp)

	assert.Equal(t, string(component.Disabled), cond.Reason)
}

// reconcileWith reconciles comp once against a fake API server that holds
// existing, and returns that client and the condition that the component
// staged.
func reconcileWith(
	t *testing.T,
	owner *v1.SearchServer,
	comp *component.Component,
	existing ...client.Object,
) (client.Client, component.Condition) {
	t.Helper()

	scheme := goldenScheme(t)
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithRESTMapper(testrestmapper.TestOnlyStaticRESTMapper(scheme)).
		WithObjects(existing...).
		Build()
	require.NoError(t, comp.Reconcile(context.Background(), component.ReconcileContext{
		Client:        c,
		APIReader:     c,
		Scheme:        scheme,
		EventRecorder: events.NewFakeRecorder(100),
		Owner:         owner,
	}))

	return c, comp.GetCondition(owner)
}
