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

package cloudnativepgserver

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"testing"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"k8s.io/client-go/util/cert"
	"k8s.io/client-go/util/workqueue"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/event"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/manager"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

// TestVersionSelectionPrecedesProvisioning checks the restart boundary between the status write and the first apply.
func TestVersionSelectionPrecedesProvisioning(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Spec.Parameters = map[string]string{"work_mem": "16MB"}
	release := &v1.CamundaRelease{
		ObjectMeta: metav1.ObjectMeta{Name: server.Spec.ReleaseRef},
		Spec:       v1.CamundaReleaseSpec{DatabaseServer: &v1.ReleaseDatabaseServerSpec{Version: "17"}},
	}
	c := versionClient(t, server, release)
	failure := errors.New("status unavailable")
	blocked := interceptor.NewClient(c, interceptor.Funcs{
		SubResourceUpdate: func(
			context.Context, client.Client, string, client.Object, ...client.SubResourceUpdateOption,
		) error {
			return failure
		},
	})

	ctx := t.Context()
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)}
	reconcile := func(writer client.Client) error {
		r := versionReconciler(c)
		r.componentClient = writer
		_, err := r.Reconcile(ctx, req)

		return err
	}
	require.ErrorIs(t, reconcile(blocked), failure)
	assert.True(t, apierrors.IsNotFound(c.Get(ctx, req.NamespacedName, &cnpgv1.Cluster{})))
	var accounts corev1.ServiceAccountList
	require.NoError(t, c.List(ctx, &accounts))
	assert.Empty(t, accounts.Items)

	release.Spec.DatabaseServer.Version = "018"
	require.NoError(t, c.Update(ctx, release))
	require.NoError(t, reconcile(c))
	assert.True(t, apierrors.IsNotFound(c.Get(ctx, req.NamespacedName, &cnpgv1.Cluster{})))
	require.NoError(t, c.Get(ctx, req.NamespacedName, server))
	assert.Empty(t, server.Status.Version)
	assert.Equal(t, "18", server.Status.InitialVersion)
	assert.False(t, server.Status.InitialVersionExplicit)
	parameters := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionParametersReady)
	require.NotNil(t, parameters)
	assert.Equal(t, v1.ReasonParametersNotChecked, parameters.Reason)
	assert.Contains(t, parameters.Message, "ClusterReady")

	require.NoError(t, c.Delete(ctx, release))
	require.NoError(t, reconcile(c))
	var cluster cnpgv1.Cluster
	require.NoError(t, c.Get(ctx, req.NamespacedName, &cluster))
	assert.Equal(t, "ghcr.io/cloudnative-pg/postgresql:18", cluster.Spec.ImageName)
}

// TestRestoreVersionFromProvider loses the status after the provider has received the selection.
func TestRestoreVersionFromProvider(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		cluster string
		data    *cnpgv1.ImageInfo
		id      string
		want    string
	}{
		{"before startup", "orders", nil, "", ""},
		{"image selected before startup", "orders", &cnpgv1.ImageInfo{MajorVersion: 17}, "", ""},
		{"after recovery", "orders-r1", &cnpgv1.ImageInfo{MajorVersion: 17}, "recovered", "17"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server := versionServer()
			cluster := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
				Status:     cnpgv1.ClusterStatus{PGDataImageInfo: tc.data, SystemID: tc.id},
			}
			cluster.Name = tc.cluster
			cluster.Annotations = map[string]string{
				components.InitialVersionAnnotation:         "17",
				components.InitialVersionExplicitAnnotation: "true",
			}
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			contract.Name = "old-contract"
			contract.Spec.Host = tc.cluster + "-rw.shop.svc"
			c := versionClient(t, server, cluster, contract)
			key := client.ObjectKeyFromObject(server)
			_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(t.Context(), key, server))
			assert.Equal(t, "17", server.Status.InitialVersion)
			assert.True(t, server.Status.InitialVersionExplicit)
			assert.Equal(t, tc.want, server.Status.Version)
			state, err := components.ReadServer(server)
			require.NoError(t, err)
			assert.Equal(t, tc.cluster, state.Cluster)
		})
	}
}

// TestVersionRepairCompletedRecovery keeps cleanup on the published cluster after losing status.provider.
func TestVersionRepairCompletedRecovery(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	server.Status.Version = "17"
	now := metav1.Now()
	server.Status.Recovery = &v1.DatabaseServerRecoveryStatus{
		Contract: server.Name, Result: v1.RecoveryResultCompleted, CompletedAt: &now,
	}
	cluster := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
		Status:     cnpgv1.ClusterStatus{SystemID: "recovered", PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17}},
	}
	cluster.Name, cluster.UID = "orders-r1", "active"
	previous := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
		Status:     cnpgv1.ClusterStatus{SystemID: "previous"},
	}
	previous.Finalizers = []string{"test.example.org/hold"}
	previous.DeletionTimestamp = &now
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = "orders-r1-rw.shop.svc"
	c := versionClient(t, server, previous, cluster, contract)
	r := versionReconciler(c)
	state, err := components.ReadServer(server)
	require.NoError(t, err)
	state.Cluster = server.Name
	require.NoError(t, r.observeVersion(t.Context(), state))
	_, err = r.cleanUpAnsweredRecovery(t.Context(), state)
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(cluster), &cnpgv1.Cluster{}))
	assert.Equal(t, cluster.Name, state.Cluster)
	assert.Equal(t, "recovered", state.SystemIdentifier)
	assert.Equal(t, cluster.UID, state.ClusterUID)

	state.Recovery.Cluster = cluster.Name
	state.SystemIdentifier = ""
	contract.Spec.Host = "orders-rw.shop.svc"
	r = versionReconciler(versionClient(t, server, previous, cluster, contract))
	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, r.observeVersion(t.Context(), state), &failure)
	assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
	assert.Equal(t, cluster.Name, state.Cluster)

	state.Cluster = server.Name
	state.Recovery.Cluster = ""
	require.ErrorAs(t, r.observeVersion(t.Context(), state), &failure)
	assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)

	// A restore can keep the system identifier of its source.
	previous.DeletionTimestamp = nil
	previous.Status.SystemID = cluster.Status.SystemID
	contract.Spec.Host = "orders-r1-rw.shop.svc"
	state.Recovery.Cluster = cluster.Name
	state.SystemIdentifier = cluster.Status.SystemID
	c = versionClient(t, server, previous, cluster, contract)
	r = versionReconciler(c)
	require.NoError(t, r.observeVersion(t.Context(), state))
	_, err = r.cleanUpAnsweredRecovery(t.Context(), state)
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{}))
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(cluster), &cnpgv1.Cluster{}))
	assert.Equal(t, cluster.Name, state.Cluster)

	// Refusing a later request cannot authorize deletion of the unverified source.
	state.Recovery = &components.Recovery{
		RequestID: "later", Contract: server.Name, Result: v1.RecoveryResultFailed, CompletedAt: &now,
	}
	_, err = r.cleanUpAnsweredRecovery(t.Context(), state)
	require.NoError(t, err)
	var retained cnpgv1.Cluster
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &retained))
	assert.True(t, retained.DeletionTimestamp.IsZero())
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(cluster), &cnpgv1.Cluster{}))
}

// TestVersionRecoveryWithoutSource lets a recorded recovery finish after the old cluster disappears.
func TestVersionRecoveryWithoutSource(t *testing.T) {
	t.Parallel()

	for _, source := range []string{"orders", "orders-r1"} {
		t.Run(source, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			server.Status.InitialVersion = "17"
			server.Status.Version = "17"
			state := &components.Server{
				DatabaseServer: server, Cluster: source, SystemIdentifier: "first",
				Recovery: &components.Recovery{RequestID: "rollback", Contract: server.Name, Cluster: "orders-r2"},
			}
			if source != server.Name {
				state.ClusterUID = "earlier-replacement"
			}
			cluster := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17", Instances: 1},
				Status: cnpgv1.ClusterStatus{
					Phase: cnpgv1.PhaseHealthy, ReadyInstances: 1, SystemID: "recovered",
					PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
				},
			}
			cluster.Name, cluster.UID = state.Recovery.Cluster, "replacement"
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			contract.Spec.Host = components.ReadWriteHost(state)
			ca, leaf, _ := recoveryCertificates(t, server, cluster)
			secret := recoveryTestSecret(&v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)})
			secret.Name = cluster.Name + "-superuser"
			c := versionClient(t, server, cluster, contract, ca, leaf, secret)
			r := versionReconciler(c)
			require.NoError(t, r.observeVersion(t.Context(), state))
			require.Equal(t, source, state.Cluster)
			foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "another-owner")}
			foreign.Name = source
			require.NoError(t, c.Create(t.Context(), foreign))
			require.NoError(t, r.observeVersion(t.Context(), state))
			require.Equal(t, source, state.Cluster)
			_, err := r.advanceRecovery(
				t.Context(), state, contract, resolvedSpec{values: components.Resolved{Version: "17"}},
				recordedRequest(state.Recovery), components.ArchiveRecord{},
			)
			require.NoError(t, err)
			assert.Equal(t, cluster.Name, state.Cluster)
			assert.Equal(t, "recovered", state.SystemIdentifier)
			assert.Equal(t, cluster.UID, state.Recovery.ClusterUID)
			assert.Equal(t, cluster.UID, state.ClusterUID)
			if source != server.Name {
				assert.Equal(t, "earlier-replacement", string(state.Recovery.PreviousClusterUID))
			}
		})
	}
}

// TestLostRecoveryState protects both clusters when the server cannot verify a cutover.
func TestLostRecoveryState(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name         string
		previous     bool
		contract     bool
		hasVersions  bool
		inProgress   bool
		failed       bool
		failedName   bool
		abandoned    bool
		missingHost  bool
		providerOnly bool
	}{
		{name: "unanswered recovery", previous: true, contract: true},
		{name: "unanswered recovery with saved versions", previous: true, contract: true, hasVersions: true},
		{name: "unfinished recovery lost provider progress", previous: true, contract: true, hasVersions: true, inProgress: true},
		{name: "failed recovery still names replacement", previous: true, contract: true, hasVersions: true, failed: true},
		{name: "failed cutover lost its source", contract: true, hasVersions: true, failed: true, abandoned: true},
		{name: "failed cutover lost source and status", contract: true, failed: true, abandoned: true},
		{
			name: "failed record retains the replacement name", previous: true, contract: true,
			hasVersions: true, failed: true, failedName: true,
		},
		{name: "completed answer names absent cluster", contract: true, hasVersions: true, missingHost: true},
		{
			name: "failure lost the recovery answer but kept the provider pointer", previous: true, contract: true,
			hasVersions: true, failed: true, providerOnly: true,
		},
		{name: "missing contract", hasVersions: true},
		{name: "both clusters without a contract", previous: true, hasVersions: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			if tc.hasVersions {
				server.Status.InitialVersion = "17"
				server.Status.Version = "17"
			}
			if tc.inProgress {
				server.Status.Recovery = &v1.DatabaseServerRecoveryStatus{RequestID: "rollback", Contract: server.Name}
			}
			if tc.providerOnly {
				state := &components.Server{
					DatabaseServer: server, Cluster: "orders-r1", SystemIdentifier: "replacement",
					Recovery: &components.Recovery{
						RequestID:       "rollback",
						Contract:        server.Name,
						Cluster:         "orders-r1",
						PreviousCluster: server.Name,
					},
				}
				require.NoError(t, state.WriteStatus())
				server.Status.Recovery = nil
			}
			if tc.failedName {
				state := &components.Server{
					DatabaseServer: server, Cluster: server.Name,
					Recovery: &components.Recovery{
						RequestID: "rollback", Contract: server.Name, Cluster: "orders-r1",
						Result: v1.RecoveryResultFailed, CompletedAt: new(metav1.Now()),
					},
				}
				require.NoError(t, state.WriteStatus())
			}
			recovered := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
				Status: cnpgv1.ClusterStatus{
					SystemID:        "replacement",
					PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
				},
			}
			recovered.Name = "orders-r1"
			if tc.abandoned {
				recovered.UID = "abandoned"
				recovered.Status.Phase = cnpgv1.PhaseUnrecoverable
			}
			if tc.abandoned && tc.hasVersions {
				state := &components.Server{
					DatabaseServer: server, Cluster: server.Name, SystemIdentifier: "previous",
					Recovery: &components.Recovery{
						RequestID:                "rollback",
						Contract:                 server.Name,
						ClusterUID:               recovered.UID,
						PreviousCluster:          server.Name,
						PreviousClusterUID:       "original",
						PreviousSystemIdentifier: "previous",
						Result:                   v1.RecoveryResultFailed,
						CompletedAt:              new(metav1.Now()),
					},
				}
				require.NoError(t, state.WriteStatus())
			}
			recovered.Annotations = map[string]string{
				components.InitialVersionAnnotation:         "17",
				components.InitialVersionExplicitAnnotation: "false",
			}
			objects := []client.Object{server, recovered}
			if tc.previous {
				previous := recovered.DeepCopy()
				previous.Name = server.Name
				previous.Status.SystemID = "previous"
				objects = append(objects, previous)
			}
			host := "orders-r1-rw.shop.svc"
			if tc.contract {
				contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
				contract.Spec.Host = host
				contract.Spec.PITR = &v1.PITRCapability{Enabled: true, Recovery: v1.RecoveryModeOperator}
				contract.Spec.Recovery = &v1.RecoveryRequest{RequestID: "rollback"}
				if tc.failed {
					contract.Spec.PITR.LastRecovery = &v1.RecoveryOutcome{
						RequestID: "rollback", Result: v1.RecoveryResultFailed, CompletedAt: metav1.Now(),
					}
				}
				if tc.missingHost {
					host = "orders-rw.shop.svc"
					contract.Spec.Host = host
					contract.Spec.PITR.LastRecovery = &v1.RecoveryOutcome{
						RequestID: "rollback", Result: v1.RecoveryResultCompleted, CompletedAt: metav1.Now(),
					}
					server.Status.Recovery = &v1.DatabaseServerRecoveryStatus{
						RequestID: "rollback", Contract: server.Name,
						Result: v1.RecoveryResultCompleted, CompletedAt: new(metav1.Now()),
					}
				}
				objects = append(objects, contract)
			}

			c := versionClient(t, objects...)
			key := client.ObjectKeyFromObject(server)
			for range 3 {
				_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
				require.NoError(t, err)
			}
			require.NoError(t, c.Get(t.Context(), key, server))
			ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
			require.NotNil(t, ready)
			assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
			if tc.abandoned {
				state, err := components.ReadServer(server)
				require.NoError(t, err)
				assert.Equal(t, server.Name, state.Cluster)
				if tc.hasVersions {
					assert.Equal(t, "previous", state.SystemIdentifier)
				} else {
					assert.Empty(t, state.SystemIdentifier)
					assert.Empty(t, server.Status.Version)
					assert.Empty(t, server.Status.InitialVersion)
				}
			}
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(recovered), &cnpgv1.Cluster{}))
			var previous cnpgv1.Cluster
			err := c.Get(t.Context(), key, &previous)
			if tc.previous {
				require.NoError(t, err)
				assert.Equal(t, "previous", previous.Status.SystemID)
			} else {
				assert.True(t, apierrors.IsNotFound(err))
			}
			var contract v1.DatabaseServerConfig
			err = c.Get(t.Context(), key, &contract)
			if tc.contract {
				require.NoError(t, err)
				assert.Equal(t, host, contract.Spec.Host)
				switch {
				case tc.failed:
					require.NotNil(t, publishedOutcome(&contract))
					assert.Equal(t, v1.RecoveryResultFailed, publishedOutcome(&contract).Result)
				case tc.missingHost:
					require.NotNil(t, publishedOutcome(&contract))
					assert.Equal(t, v1.RecoveryResultCompleted, publishedOutcome(&contract).Result)
				default:
					assert.Nil(t, publishedOutcome(&contract))
				}
			} else {
				assert.True(t, apierrors.IsNotFound(err))
			}
		})
	}
}

// TestRefusalPublicationRetry preserves the active recovery across a failed contract write.
func TestRefusalPublicationRetry(t *testing.T) {
	t.Parallel()

	for _, step := range []string{"collision", "abandon"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			state := &components.Server{
				DatabaseServer: server, Cluster: server.Name, SystemIdentifier: "first",
				Recovery: &components.Recovery{RequestID: "rollback", Contract: server.Name, Cluster: "orders-r1"},
			}
			if step == "abandon" {
				server.Status.Version = "17"
				state.Recovery.PreviousClusterUID = "source"
				state.Recovery.PreviousCluster = server.Name
				state.Recovery.PreviousSystemIdentifier = state.SystemIdentifier
				state.Cluster = state.Recovery.Cluster
				state.SystemIdentifier = "second"
			}
			before := state.DeepCopy()
			foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "another-owner")}
			foreign.Name = state.Recovery.Cluster
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			request := recordedRequest(state.Recovery)
			c := versionClient(t, server, foreign, contract)
			if step == "abandon" {
				original := &cnpgv1.Cluster{
					ObjectMeta: ownedClusterMeta(server),
					Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
					Status: cnpgv1.ClusterStatus{
						SystemID:        "first",
						PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
					},
				}
				original.UID = state.Recovery.PreviousClusterUID
				require.NoError(t, c.Create(t.Context(), original))
			}
			failure := errors.New("contract write failed")
			r := versionReconciler(interceptor.NewClient(c, interceptor.Funcs{
				Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
					return failure
				},
			}))

			var err error
			if step == "abandon" {
				err = r.abandonRecovery(t.Context(), state, contract, request, "cluster removed")
			} else {
				_, err = r.advanceRecovery(
					t.Context(),
					state,
					contract,
					resolvedSpec{},
					request,
					components.ArchiveRecord{},
				)
			}
			require.ErrorIs(t, err, failure)
			assert.Equal(t, before.Recovery, state.Recovery)
			assert.Equal(t, before.Cluster, state.Cluster)
			assert.Equal(t, before.SystemIdentifier, state.SystemIdentifier)
		})
	}
}

func recoveryCertificates(
	t *testing.T, server *v1.DatabaseServer, cluster *cnpgv1.Cluster,
) (*corev1.Secret, *corev1.Secret, *v1.LocalSecretKeyRef) {
	t.Helper()

	endpoint := &components.Server{DatabaseServer: server, Cluster: cluster.Name}
	chain, _, err := cert.GenerateSelfSignedCertKey(components.ReadWriteHost(endpoint), nil, nil)
	require.NoError(t, err)
	_, bundle := pem.Decode(chain)
	public, _, err := components.PublicCASecret(endpoint, bundle, chain)
	require.NoError(t, err)
	ca := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: cluster.Name + "-ca", Namespace: cluster.Namespace},
		Data:       map[string][]byte{components.CAKey: bundle},
	}
	leaf := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: cluster.Name + "-leaf", Namespace: cluster.Namespace},
		Data:       map[string][]byte{corev1.TLSCertKey: chain},
	}
	cluster.Status.Certificates.ServerCASecret = ca.Name
	cluster.Status.Certificates.ServerTLSSecret = leaf.Name
	return ca, leaf, &v1.LocalSecretKeyRef{Name: public.Name, Key: components.CAKey}
}

func recoveryTestSecret(contract *v1.DatabaseServerConfig) *corev1.Secret {
	contract.Spec.Port = components.PostgresPort
	contract.Spec.Engine = v1.DatabaseEnginePostgres
	contract.Spec.AdminCredentialsSecretRef = v1.LocalCredentialsSecretRef{
		Name: "orders-r1-superuser", UsernameKey: "username", PasswordKey: "password",
	}
	contract.Status.ProbedSecretVersion = "42"

	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:            "orders-r1-superuser",
			Namespace:       contract.Namespace,
			ResourceVersion: "42",
		},
		Data: map[string][]byte{"username": []byte("postgres"), "password": []byte("password")},
	}
}

func recordRecoveryProbe(contract *v1.DatabaseServerConfig, id string) {
	ref := contract.Spec.AdminCredentialsSecretRef
	contract.Status.SystemIdentifier = id
	contract.Status.ServerVersion = "17"
	contract.Status.ObservedGeneration = contract.Generation
	contract.Status.ProbedAt = new(metav1.Now())
	contract.Status.ProbedEndpoint = fmt.Sprintf("%s:%d", contract.Spec.Host, contract.Spec.Port)
	contract.Status.ProbedSecretName = ref.Name
	contract.Status.ProbedSecretKeys = ref.UsernameKey + "/" + ref.PasswordKey
	meta.SetStatusCondition(&contract.Status.Conditions, metav1.Condition{
		Type: v1.ConditionReady, Status: metav1.ConditionTrue, Reason: v1.ReasonHealthy,
		ObservedGeneration: contract.Generation,
	})
}

// TestCompleteRecoveryChecksEvidence keeps the previous cluster until the live data and identity agree.
func TestCompleteRecoveryChecksEvidence(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		major    int
		systemID string
		probedID string
		wait     bool
	}{
		{"data directory changed", 16, "first", "first", false},
		{"cluster replaced", 17, "second", "second", false},
		{"probe reached another server", 17, "first", "second", false},
		{"probe reported another major", 17, "first", "first", false},
		{"wrong port", 17, "first", "first", true},
		{"stale probe", 17, "first", "first", true},
		{"missing system identifier", 17, "", "first", true},
		{"unconfirmed data directory", 0, "first", "first", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			server.Status.InitialVersion = "17"
			server.Status.Version = "17"
			state := &components.Server{
				DatabaseServer:   server,
				Cluster:          "orders-r1",
				SystemIdentifier: "first",
				Recovery: &components.Recovery{
					RequestID: "rollback", Contract: server.Name, Cluster: "orders-r1", ClusterUID: "active",
					PreviousCluster: server.Name, PreviousClusterUID: "source", PreviousSystemIdentifier: "first",
				},
			}
			previous := &cnpgv1.Cluster{ObjectMeta: ownedClusterMeta(server)}
			previous.UID = state.Recovery.PreviousClusterUID
			recovered := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17", Instances: 1},
				Status: cnpgv1.ClusterStatus{
					Phase: cnpgv1.PhaseHealthy, ReadyInstances: 1,
					SystemID:        tc.systemID,
					PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: tc.major},
				},
			}
			recovered.Name, recovered.UID = state.Cluster, state.Recovery.ClusterUID
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			contract.UID, contract.Generation = "published", 4
			contract.Spec.Host = components.ReadWriteHost(state)
			contract.Spec.Recovery = new(recordedRequest(state.Recovery))
			contract.Spec.PITR = &v1.PITRCapability{Enabled: true, Recovery: v1.RecoveryModeOperator}
			ca, leaf, ref := recoveryCertificates(t, server, recovered)
			contract.Spec.CASecretRef = ref
			secret := recoveryTestSecret(contract)
			recordRecoveryProbe(contract, tc.probedID)
			switch tc.name {
			case "probe reported another major":
				contract.Status.ServerVersion = "16"
			case "wrong port":
				contract.Spec.Port++
			case "stale probe":
				contract.Status.ProbedEndpoint = "orders-rw.shop.svc:5432"
			}
			c := versionClient(t, server, previous, recovered, contract, secret, ca, leaf)

			pending, err := versionReconciler(c).completeRecovery(t.Context(), state, contract, *contract.Spec.Recovery)
			if tc.wait {
				require.NoError(t, err)
				assert.True(t, pending)
			} else {
				var failure *conditions.PreCheckFailure
				require.ErrorAs(t, err, &failure)
				assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
			}
			assert.Nil(t, state.Recovery.CompletedAt)
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{}))
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(contract), contract))
			assert.Nil(t, publishedOutcome(contract))
		})
	}
}

// TestVersionStaleRecoveryAnswer protects the published cluster after a lost status write.
func TestVersionStaleRecoveryAnswer(t *testing.T) {
	t.Parallel()

	server := versionServer()
	state := &components.Server{DatabaseServer: server, Cluster: server.Name}
	current := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
		Status:     cnpgv1.ClusterStatus{SystemID: "shared", PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17}},
	}
	current.Annotations = map[string]string{
		components.InitialVersionAnnotation:         "17",
		components.InitialVersionExplicitAnnotation: "false",
	}
	current.Name, current.UID = "orders-r1", "active"
	previous := current.DeepCopy()
	previous.Name, previous.UID = server.Name, "original"
	previous.DeletionTimestamp = new(metav1.Now())
	previous.Finalizers = []string{"test.example.org/hold"}
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = "orders-r1-rw.shop.svc"
	contract.Status.SystemIdentifier = current.Status.SystemID
	answer := &v1.RecoveryOutcome{Result: v1.RecoveryResultCompleted, RequestID: "rollback", CompletedAt: metav1.Now()}
	contract.Spec.PITR = &v1.PITRCapability{LastRecovery: answer}
	t.Run("a stale contract cannot replace a live recovered cluster", func(t *testing.T) {
		t.Parallel()

		source := previous.DeepCopy()
		source.DeletionTimestamp = nil
		published := contract.DeepCopy()
		published.Spec.Host = "orders-rw.shop.svc"
		recordRecoveryProbe(published, source.Status.SystemID)
		saved := &components.Server{
			DatabaseServer: versionServer(), Cluster: current.Name, SystemIdentifier: current.Status.SystemID,
		}
		r := versionReconciler(versionClient(t, saved.DatabaseServer, source, current, published))
		var failure *conditions.PreCheckFailure
		require.ErrorAs(t, r.observeVersion(t.Context(), saved), &failure)
		assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
		assert.Equal(t, current.Name, saved.Cluster)
	})
	t.Run("withdrawing a foreign recovery endpoint warns once", func(t *testing.T) {
		t.Parallel()

		saved := &components.Server{
			DatabaseServer: versionServer(), Cluster: current.Name, SystemIdentifier: current.Status.SystemID,
		}
		saved.Status.InitialVersion = "17"
		saved.Status.Version = "17"
		require.NoError(t, saved.WriteStatus())
		foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(saved.DatabaseServer, "other-server")}
		foreign.Name = "orders-r9"
		published := contract.DeepCopy()
		published.Spec.Host = "orders-r9-rw.shop.svc"
		published.Finalizers = []string{"test.example.org/hold"}
		c := versionClient(t, saved.DatabaseServer, current, foreign, published)
		recorder := events.NewFakeRecorder(4)
		r := versionReconciler(c)
		r.EventRecorder = recorder
		key := client.ObjectKeyFromObject(saved.DatabaseServer)
		for range 2 {
			_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(t.Context(), key, published))
			require.NotNil(t, published.DeletionTimestamp)
		}
		require.Len(t, recorder.Events, 1)
		warning := <-recorder.Events
		assert.Contains(t, warning, "RecoveryClusterNotOwned")
		assert.Contains(t, warning, foreign.Name)
		assert.Contains(t, warning, current.Name)
	})
	t.Run("restore the answer while the source is terminating", func(t *testing.T) {
		t.Parallel()

		lost := versionServer()
		published := contract.DeepCopy()
		published.Spec.PITR.Enabled = true
		published.Spec.PITR.Recovery = v1.RecoveryModeOperator
		published.Spec.Recovery = &v1.RecoveryRequest{RequestID: answer.RequestID}
		active := current.DeepCopy()
		ca, leaf, ref := recoveryCertificates(t, lost, active)
		published.Spec.CASecretRef = ref
		secret := recoveryTestSecret(published)
		recordRecoveryProbe(published, current.Status.SystemID)
		public, _, err := components.PublicCASecret(
			&components.Server{DatabaseServer: lost, Cluster: active.Name},
			ca.Data[components.CAKey], leaf.Data[corev1.TLSCertKey],
		)
		require.NoError(t, err)
		c := versionClient(t, lost, active, previous, published, secret, ca, leaf, public)
		key := client.ObjectKeyFromObject(lost)
		for range 2 {
			_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(t.Context(), key, lost))
			var endpoint v1.DatabaseServerConfig
			require.NoError(t, c.Get(t.Context(), key, &endpoint))
			require.Equal(t, contract.Spec.Host, endpoint.Spec.Host)
			saved, err := components.ReadServer(lost)
			require.NoError(t, err)
			require.Equal(t, current.Name, saved.Cluster)
		}
		ready := meta.FindStatusCondition(lost.Status.Conditions, v1.ConditionReady)
		require.NotNil(t, ready)
		assert.NotEqual(t, v1.ReasonPostgresVersionUncertain, ready.Reason, ready.Message)
		require.NotNil(t, lost.Status.Recovery)
		assert.Equal(t, answer.RequestID, lost.Status.Recovery.RequestID)
		assert.Equal(t, answer.Result, lost.Status.Recovery.Result)
		require.NoError(t, c.Get(t.Context(), key, published))
		assert.Equal(t, contract.Spec.Host, published.Spec.Host)
		require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(current), &cnpgv1.Cluster{}))
	})
	for _, conflict := range []string{"identifier", "major"} {
		t.Run(conflict, func(t *testing.T) {
			t.Parallel()

			published := contract.DeepCopy()
			recordRecoveryProbe(published, current.Status.SystemID)
			if conflict == "identifier" {
				published.Status.SystemIdentifier = "different"
			} else {
				published.Status.ServerVersion = "16"
			}
			lost := &components.Server{DatabaseServer: versionServer(), Cluster: server.Name}
			r := versionReconciler(versionClient(t, lost.DatabaseServer, current, published))
			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, r.observeVersion(t.Context(), lost), &failure)
			assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
			assert.Empty(t, lost.SystemIdentifier)
			assert.Empty(t, lost.Status.Version)
			assert.Empty(t, lost.Status.InitialVersion)
			assert.Equal(t, server.Name, lost.Cluster)
		})
	}
	c := versionClient(t, server, current, previous, contract)
	r := versionReconciler(c)
	require.NoError(t, r.observeVersion(t.Context(), state))
	require.Equal(t, current.Name, state.Cluster)

	stale := contract.DeepCopy()
	stale.Spec.Host = "orders-rw.shop.svc"
	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, r.recordPublishedOutcome(t.Context(), state, stale, answer), &failure)
	assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
	assert.Equal(t, current.Name, state.Cluster)
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(current), &cnpgv1.Cluster{}))
}

// TestRecoveryCAHeldEndpoint verifies a retained contract against the cluster it still names.
func TestRecoveryCAHeldEndpoint(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion, server.Status.Version = "17", "17"
	previous := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
		Status:     cnpgv1.ClusterStatus{SystemID: "original", PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17}},
	}
	previous.UID = "source"
	active := &components.Server{
		DatabaseServer: server, Cluster: "orders-r1", SystemIdentifier: "replacement",
		Recovery: &components.Recovery{
			PreviousCluster: previous.Name, PreviousClusterUID: previous.UID,
			PreviousSystemIdentifier: previous.Status.SystemID,
		},
	}
	held := &components.Server{DatabaseServer: server, Cluster: previous.Name}
	ca, leaf, ref := recoveryCertificates(t, server, previous)
	public, _, err := components.PublicCASecret(held, ca.Data[components.CAKey], leaf.Data[corev1.TLSCertKey])
	require.NoError(t, err)
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host, contract.Spec.CASecretRef = components.ReadWriteHost(held), ref
	verify := func() error {
		c := versionClient(t, server, previous, public, ca, leaf)
		return versionReconciler(c).verifyHeldCA(t.Context(), active, contract)
	}
	require.NoError(t, verify())
	assert.Equal(t, "replacement", active.SystemIdentifier)
	previous.Status.SystemID = "unrelated"
	assert.Error(t, verify())
	previous.Status.SystemID = "original"
	previous.UID = "reused"
	assert.Error(t, verify())
}

// TestRecoveryCACutover keeps the original identity until the replacement passes the CA check.
func TestRecoveryCACutover(t *testing.T) {
	t.Parallel()

	for _, change := range []string{
		"same ID", "different ID", "missing ID", "missing data", "unknown major",
		"UID", "owner", "image", "data", "identity", "lost ID", "lost data",
	} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			server.Status.InitialVersion, server.Status.Version = "17", "17"
			source := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17", Instances: 1},
				Status: cnpgv1.ClusterStatus{
					Phase: cnpgv1.PhaseHealthy, ReadyInstances: 1, SystemID: "original",
					PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
				},
			}
			source.UID = "source"
			candidate := source.DeepCopy()
			candidate.Name, candidate.UID = "orders-r1", "target"
			if change != "same ID" {
				candidate.Status.SystemID = "replacement"
			}
			switch change {
			case "missing ID":
				candidate.Status.SystemID = ""
			case "missing data":
				candidate.Status.PGDataImageInfo = nil
			case "unknown major":
				candidate.Status.PGDataImageInfo.MajorVersion = 0
			}
			state := &components.Server{
				DatabaseServer: server, Cluster: source.Name, SystemIdentifier: source.Status.SystemID,
				Recovery: &components.Recovery{RequestID: "first", Contract: server.Name, Cluster: candidate.Name},
			}
			ca, leaf, _ := recoveryCertificates(t, server, candidate)
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			secret := recoveryTestSecret(contract)
			c := versionClient(t, server, source, candidate, contract, secret, ca, leaf)
			r := versionReconciler(c)
			published := false
			r.Client = changingClusterClient{Client: c, change: func() error {
				published = true
				return nil
			}}
			r.APIReader = interceptor.NewClient(c, interceptor.Funcs{
				Get: func(ctx context.Context, reader client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
					err := reader.Get(ctx, key, obj, opts...)
					cluster, ok := obj.(*cnpgv1.Cluster)
					if err != nil || !ok || !published || key.Name != candidate.Name {
						return err
					}
					switch change {
					case "UID":
						cluster.UID = "changed"
					case "owner":
						cluster.OwnerReferences = nil
					case "image":
						cluster.Spec.ImageName = "postgres:18"
					case "data":
						cluster.Status.PGDataImageInfo.MajorVersion = 18
					case "identity":
						cluster.Status.SystemID = "changed"
					case "lost ID":
						cluster.Status.SystemID = ""
					case "lost data":
						cluster.Status.PGDataImageInfo = nil
					}
					return nil
				},
			})

			waiting, err := r.advanceRecovery(
				t.Context(), state, contract, resolvedSpec{values: components.Resolved{Version: "17"}},
				recordedRequest(state.Recovery), components.ArchiveRecord{},
			)
			require.True(t, waiting)
			switch change {
			case "same ID", "different ID":
				require.True(t, published)
				require.NoError(t, err)
				assert.Equal(t, candidate.Name, state.Cluster)
				assert.Equal(t, candidate.Status.SystemID, state.SystemIdentifier)
				assert.Equal(t, source.Status.SystemID, state.Recovery.PreviousSystemIdentifier)
				assert.Equal(t, source.UID, state.Recovery.PreviousClusterUID)
				return
			case "missing ID", "missing data", "unknown major":
				require.NoError(t, err)
				assert.False(t, published)
			default:
				require.True(t, published)
				require.Error(t, err)
			}
			assert.Equal(t, source.Name, state.Cluster)
			assert.Equal(t, source.Status.SystemID, state.SystemIdentifier)
			assert.Empty(t, state.Recovery.ClusterUID)
			assert.Empty(t, state.Recovery.PreviousClusterUID)
		})
	}
}

// TestRecoveryCleanupRechecksLiveClusters covers changes after cutover, including a retry after a restart.
func TestRecoveryCleanupRechecksLiveClusters(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		change func(*cnpgv1.Cluster)
	}{
		{"unchanged", nil},
		{"new UID", func(c *cnpgv1.Cluster) { c.UID = "replacement" }},
		{"new owner", func(c *cnpgv1.Cluster) { c.OwnerReferences[0].UID = "another-server" }},
		{"lost label", func(c *cnpgv1.Cluster) { c.Labels = nil }},
		{"terminating", func(c *cnpgv1.Cluster) { c.DeletionTimestamp = new(metav1.Now()) }},
		{"different image", func(c *cnpgv1.Cluster) { c.Spec.ImageName = "postgres:18" }},
		{"different data", func(c *cnpgv1.Cluster) { c.Status.PGDataImageInfo.MajorVersion = 18 }},
		{"unknown data", func(c *cnpgv1.Cluster) { c.Status.PGDataImageInfo = nil }},
		{"different system", func(c *cnpgv1.Cluster) { c.Status.SystemID = "another-db" }},
		{"unknown system", func(c *cnpgv1.Cluster) { c.Status.SystemID = "" }},
	} {
		for _, target := range []string{"orders", "orders-r1"} {
			t.Run(target+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				server := versionServer()
				server.Status.InitialVersion = "17"
				server.Status.Version = "17"
				state := &components.Server{
					DatabaseServer: server, Cluster: server.Name, SystemIdentifier: "first",
					Recovery: &components.Recovery{RequestID: "rollback", Contract: server.Name, Cluster: "orders-r1"},
				}
				source := &cnpgv1.Cluster{
					ObjectMeta: ownedClusterMeta(server),
					Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17", Instances: 1},
					Status: cnpgv1.ClusterStatus{
						Phase: cnpgv1.PhaseHealthy, ReadyInstances: 1, SystemID: "first",
						PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
					},
				}
				source.UID = "source"
				recovered := source.DeepCopy()
				recovered.Name, recovered.UID, recovered.Status.SystemID = state.Recovery.Cluster, "active", "second"
				contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
				contract.Spec.Host = "orders-r1-rw.shop.svc"
				ca, leaf, ref := recoveryCertificates(t, server, recovered)
				contract.Spec.CASecretRef = ref
				secret := recoveryTestSecret(contract)
				recordRecoveryProbe(contract, recovered.Status.SystemID)
				contract.Status.ServerVersion = "017"
				c := versionClient(t, server, source, recovered, contract, secret, ca, leaf)
				r := versionReconciler(c)
				request := recordedRequest(state.Recovery)
				_, err := r.advanceRecovery(
					t.Context(), state, contract, resolvedSpec{values: components.Resolved{Version: "17"}},
					request, components.ArchiveRecord{},
				)
				require.NoError(t, err)
				require.Equal(t, recovered.Name, state.Cluster)
				state.Recovery = answeredRecovery(
					state.Recovery, request, contract.Name, v1.RecoveryResultCompleted, "", metav1.Now(),
				)
				require.NoError(t, state.WriteStatus())
				state, err = components.ReadServer(server)
				require.NoError(t, err)
				r.APIReader = interceptor.NewClient(c, interceptor.Funcs{
					Get: func(ctx context.Context, reader client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
						if err := reader.Get(ctx, key, obj, opts...); err != nil {
							return err
						}
						if cluster, ok := obj.(*cnpgv1.Cluster); ok && key.Name == target && tc.change != nil {
							tc.change(cluster)
						}
						return nil
					},
				})
				r.Client = interceptor.NewClient(c, interceptor.Funcs{
					Delete: func(ctx context.Context, writer client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
						if tc.change == nil {
							pre := (&client.DeleteOptions{}).ApplyOptions(opts).Preconditions
							require.NotNil(t, pre)
							require.Equal(t, &source.UID, pre.UID)
							require.NotNil(t, pre.ResourceVersion)
							require.NotEmpty(t, *pre.ResourceVersion)
						}
						return writer.Delete(ctx, obj, opts...)
					},
				})
				_, err = r.cleanUpAnsweredRecovery(t.Context(), state)
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(recovered), &cnpgv1.Cluster{}))
				getSource := c.Get(t.Context(), client.ObjectKeyFromObject(source), &cnpgv1.Cluster{})
				if tc.change == nil {
					require.NoError(t, err)
					assert.True(t, apierrors.IsNotFound(getSource))
					return
				}
				require.NoError(t, getSource)
				var failure *conditions.PreCheckFailure
				require.ErrorAs(t, err, &failure)
				assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
			})
		}
	}
}

// TestVersionInterruptedCutover keeps a restart from repeating a cutover whose cluster name was lost.
func TestVersionInterruptedCutover(t *testing.T) {
	t.Parallel()

	for _, change := range []string{
		"new UID before publication", "new identifier after publication", "stale endpoint", "unchanged",
		"lost name and observed major",
	} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			server.Status.InitialVersion = "17"
			server.Status.Version = "17"
			source := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17", Instances: 1},
				Status: cnpgv1.ClusterStatus{
					SystemID: "shared", PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
					Phase: cnpgv1.PhaseHealthy, ReadyInstances: 1,
				},
			}
			source.UID = "source"
			active := source.DeepCopy()
			active.Name, active.UID = "orders-r1", "active"
			state := &components.Server{
				DatabaseServer: server, SystemIdentifier: active.Status.SystemID,
				Recovery: &components.Recovery{
					RequestID: "first", Contract: server.Name,
					Cluster: active.Name, ClusterUID: active.UID,
					PreviousCluster: source.Name, PreviousClusterUID: source.UID,
					PreviousSystemIdentifier: source.Status.SystemID,
				},
			}
			if change == "stale endpoint" {
				state.Cluster = active.Name
			}
			if change == "lost name and observed major" {
				state.Status.Version = ""
				active.Annotations = map[string]string{components.ConfirmedVersionAnnotation: "17"}
			}
			require.NoError(t, state.WriteStatus())
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			contract.Spec.Host = "orders-r1-rw.shop.svc"
			contract.Spec.Recovery = &v1.RecoveryRequest{RequestID: "first"}
			contract.Spec.PITR = &v1.PITRCapability{Enabled: true, Recovery: v1.RecoveryModeOperator}
			if change == "new UID before publication" {
				active.UID = "different"
			} else {
				contract.Spec.PITR.LastRecovery = &v1.RecoveryOutcome{
					RequestID: "first", Result: v1.RecoveryResultCompleted, CompletedAt: metav1.Now(),
				}
				if change == "new identifier after publication" {
					active.Status.SystemID = "different"
				}
			}
			if change == "stale endpoint" {
				contract.Spec.Host = "orders-rw.shop.svc"
			}
			ca, leaf, ref := recoveryCertificates(t, server, active)
			contract.Spec.CASecretRef = ref
			secret := recoveryTestSecret(contract)
			recordRecoveryProbe(contract, active.Status.SystemID)
			c := versionClient(t, server, source, active, contract, secret, ca, leaf)
			ctx := t.Context()
			key := client.ObjectKeyFromObject(server)
			_, err := versionReconciler(c).Reconcile(ctx, ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(ctx, key, server))
			saved, err := components.ReadServer(server)
			require.NoError(t, err)
			require.NotNil(t, saved.Recovery)
			assert.Equal(t, state.Recovery.Cluster, saved.Recovery.Cluster)
			assert.Equal(t, state.Recovery.ClusterUID, saved.Recovery.ClusterUID)
			assert.Equal(t, state.Recovery.PreviousClusterUID, saved.Recovery.PreviousClusterUID)
			assert.Equal(t, state.SystemIdentifier, saved.SystemIdentifier)
			require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(active), &cnpgv1.Cluster{}))
			err = c.Get(ctx, key, &cnpgv1.Cluster{})
			if change == "unchanged" || change == "lost name and observed major" {
				assert.True(t, apierrors.IsNotFound(err))
				assert.Equal(t, "17", saved.Status.Version)
				assert.Equal(t, active.Name, saved.Cluster)
				assert.Equal(t, v1.RecoveryResultCompleted, saved.Recovery.Result)
				return
			}
			assert.NoError(t, err)
			assert.Nil(t, saved.Recovery.CompletedAt)
			ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
			require.NotNil(t, ready)
			assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
		})
	}
}

type cleanupAttempt struct {
	client           client.WithWatch
	state            *components.Server
	resolved         resolvedSpec
	previous, active *cnpgv1.Cluster
	contract         *v1.DatabaseServerConfig
	secret, ca, leaf *corev1.Secret
	ref              *v1.LocalSecretKeyRef
}

func afterDeleteConflict(t *testing.T, rename bool) cleanupAttempt {
	t.Helper()

	server := versionServer()
	server.Status.Version = "17"
	server.Status.InitialVersion = "17"
	previous := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17", Instances: 1},
		Status: cnpgv1.ClusterStatus{
			Phase: cnpgv1.PhaseHealthy, ReadyInstances: 1, SystemID: "first",
			PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
		},
	}
	previous.UID = "source"
	active := previous.DeepCopy()
	active.Name, active.UID, active.Status.SystemID = "orders-r1", "active", "second"
	state := &components.Server{
		DatabaseServer: server, Cluster: active.Name, SystemIdentifier: active.Status.SystemID,
		Recovery: &components.Recovery{
			RequestID: "first", Contract: server.Name,
			Result: v1.RecoveryResultCompleted, CompletedAt: new(metav1.NewTime(time.Now().Truncate(time.Second))),
			Cluster: active.Name, ClusterUID: active.UID,
			PreviousCluster: previous.Name, PreviousClusterUID: previous.UID,
			PreviousSystemIdentifier: previous.Status.SystemID,
		},
	}
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = components.ReadWriteHost(state)
	ca, leaf, ref := recoveryCertificates(t, server, active)
	contract.UID, contract.Generation = "published", 4
	contract.Spec.CASecretRef = ref
	secret := recoveryTestSecret(contract)
	recordRecoveryProbe(contract, active.Status.SystemID)
	contract.Spec.PITR = &v1.PITRCapability{
		Enabled: true, Recovery: v1.RecoveryModeOperator,
		LastRecovery: &v1.RecoveryOutcome{
			RequestID: "first", Result: v1.RecoveryResultCompleted, CompletedAt: *state.Recovery.CompletedAt,
		},
	}
	contract.Spec.Recovery = &v1.RecoveryRequest{RequestID: "second"}
	resolved := resolvedSpec{values: components.Resolved{DatabaseServerConfig: contract.Name, Suspend: true}}
	if rename {
		resolved.values.DatabaseServerConfig = "renamed"
	}

	c := versionClient(t, server, active, previous, contract, secret, ca, leaf)
	conflict := apierrors.NewConflict(
		cnpgv1.SchemeGroupVersion.WithResource("clusters").GroupResource(),
		previous.Name, errors.New("CloudNativePG updated the source"),
	)
	r := versionReconciler(interceptor.NewClient(c, interceptor.Funcs{
		Delete: func(context.Context, client.WithWatch, client.Object, ...client.DeleteOption) error {
			return conflict
		},
	}))
	_, err := r.reconcileRecovery(t.Context(), state, resolved)
	require.ErrorIs(t, err, conflict)
	require.Equal(t, "first", state.Recovery.RequestID)
	require.Equal(t, previous.UID, state.Recovery.PreviousClusterUID)

	require.NoError(t, state.WriteStatus())
	state, err = components.ReadServer(server)
	require.NoError(t, err)
	return cleanupAttempt{
		client: c, state: state, resolved: resolved, previous: previous, active: active,
		contract: contract, secret: secret, ca: ca, leaf: leaf, ref: ref,
	}
}

// TestRecoveryCleanupPublication keeps the original cluster when evidence changes during CA publication.
func TestRecoveryCleanupPublication(t *testing.T) {
	t.Parallel()

	for _, next := range []string{
		"CA withdrawn during retry", "replaced contract", "rotated credentials during retry",
		"changed source during publication",
	} {
		t.Run(next, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			c, state, resolved := attempt.client, attempt.state, attempt.resolved
			previous, contract, secret := attempt.previous, attempt.contract, attempt.secret
			r := versionReconciler(c)
			changed := false
			r.Client = changingClusterClient{Client: c, change: func() error {
				changed = true
				switch next {
				case "rotated credentials during retry":
					return c.Update(t.Context(), secret)
				case "changed source during publication":
					require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), previous))
					previous.Status.SystemID = "changed"
					return c.Update(t.Context(), previous)
				}
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(contract), contract))
				if next == "replaced contract" {
					require.NoError(t, c.Delete(t.Context(), contract))
					contract.UID, contract.ResourceVersion = "another", ""
					return c.Create(t.Context(), contract)
				}
				contract.Spec.CASecretRef = nil
				contract.Generation++
				return c.Update(t.Context(), contract)
			}}
			pending, err := r.reconcileRecovery(t.Context(), state, resolved)
			require.True(t, changed)
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{}))
			require.Equal(t, "first", state.Recovery.RequestID)
			if next == "changed source during publication" {
				var failure *conditions.PreCheckFailure
				require.ErrorAs(t, err, &failure)
				assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
				return
			}
			if next == "rotated credentials during retry" {
				require.ErrorIs(t, err, errRecoveryCA)
				return
			}
			require.NoError(t, err)
			require.True(t, pending)
			if next != "CA withdrawn during retry" {
				return
			}
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(contract), contract))
			require.Equal(t, types.UID("published"), contract.UID)
			require.Nil(t, contract.Spec.CASecretRef)
			contract.Spec.CASecretRef = attempt.ref
			contract.Generation++
			require.NoError(t, c.Update(t.Context(), contract))
			pending, err = versionReconciler(c).reconcileRecovery(t.Context(), state, resolved)
			require.NoError(t, err)
			require.True(t, pending)
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{}))
			recordRecoveryProbe(contract, state.SystemIdentifier)
			require.NoError(t, c.Update(t.Context(), contract))
			_, err = versionReconciler(c).reconcileRecovery(t.Context(), state, resolved)
			require.NoError(t, err)
			err = c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{})
			assert.True(t, apierrors.IsNotFound(err))
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(attempt.active), &cnpgv1.Cluster{}))
		})
	}
}

// TestRecoveryCleanupMonitor withdraws only an owned monitor that still scrapes the lost source.
func TestRecoveryCleanupMonitor(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"source", "active", "foreign monitor"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			c, state := attempt.client, attempt.state
			previous := attempt.previous
			sourceKey := client.ObjectKeyFromObject(previous)
			require.NoError(t, c.Get(t.Context(), sourceKey, previous))
			previous.OwnerReferences = nil
			require.NoError(t, c.Update(t.Context(), previous))

			monitor := &monitoringv1.PodMonitor{ObjectMeta: ownedClusterMeta(state.DatabaseServer)}
			name := previous.Name
			if target == "active" {
				name = attempt.active.Name
			}
			if target == "foreign monitor" {
				monitor.OwnerReferences = nil
			}
			monitor.Name, monitor.UID = components.PodMonitorName(state), "monitor"
			monitor.Spec.Selector.MatchLabels = map[string]string{components.CNPGClusterNameLabel: name}
			require.NoError(t, c.Create(t.Context(), monitor))
			key := client.ObjectKeyFromObject(monitor)

			_, err := versionReconciler(c).reconcileRecovery(t.Context(), state, attempt.resolved)
			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
			var source cnpgv1.Cluster
			require.NoError(t, c.Get(t.Context(), sourceKey, &source))
			assert.Equal(t, previous.ResourceVersion, source.ResourceVersion)
			var live monitoringv1.PodMonitor
			err = c.Get(t.Context(), key, &live)
			if target == "source" {
				assert.True(t, apierrors.IsNotFound(err))
				assertWithdrawalCondition(
					t,
					state.DatabaseServer,
					v1.ConditionMonitoringReady,
					metav1.ConditionTrue,
					"Disabled",
				)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, monitor.ResourceVersion, live.ResourceVersion)
		})
	}
}

// TestRecoveryCleanupRetry keeps the recorded identities until the previous cluster is gone.
func TestRecoveryCleanupRetry(t *testing.T) {
	t.Parallel()

	for _, next := range []string{
		"queued request", "renamed contract", "lost contract", "wrong credentials", "conflicting probe",
		"failed probe", "unrecoverable replacement", "rotated secret",
		"lost name with changed identifier", "lost name with missing identifier",
		"identifier changed during apply", "source lost label", "source lost owner",
		"rotated CA", "stale readiness", "stale observed generation", "stale probe",
	} {
		t.Run(next, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, next == "renamed contract")
			c, state, resolved := attempt.client, attempt.state, attempt.resolved
			previous, active := attempt.previous, attempt.active
			contract, secret := attempt.contract, attempt.secret
			ca, leaf, ref := attempt.ca, attempt.leaf, attempt.ref
			server := state.DatabaseServer
			switch next {
			case "rotated CA", "stale readiness", "stale observed generation", "stale probe":
				switch next {
				case "rotated CA":
					ca, leaf, ref = recoveryCertificates(t, server, active)
					require.NotEqual(t, ref, contract.Spec.CASecretRef)
				case "stale readiness":
					meta.FindStatusCondition(contract.Status.Conditions, v1.ConditionReady).ObservedGeneration--
				case "stale observed generation":
					contract.Status.ObservedGeneration--
				case "stale probe":
					contract.Status.ProbedEndpoint = "orders-rw.shop.svc:5432"
				}
				c = versionClient(t, server, active, previous, contract, secret, ca, leaf)
				pending, err := versionReconciler(c).reconcileRecovery(t.Context(), state, resolved)
				require.NoError(t, err)
				require.True(t, pending)
				require.Equal(t, "first", state.Recovery.RequestID)
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{}))
				contract.Spec.CASecretRef = ref
				contract.Generation++
				recordRecoveryProbe(contract, active.Status.SystemID)
				c = versionClient(t, server, active, previous, contract, secret, ca, leaf)
			case "source lost label", "source lost owner":
				if next == "source lost label" {
					previous.Labels = nil
				} else {
					previous.OwnerReferences = nil
				}
				schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(server)}
				schedule.UID = "source-schedule"
				schedule.Spec.Cluster.Name = previous.Name
				c = versionClient(t, server, active, previous, contract, secret, schedule, ca, leaf)
				unavailable := apierrors.NewServiceUnavailable("schedule delete unavailable")
				blocked := interceptor.NewClient(c, interceptor.Funcs{
					Delete: func(_ context.Context, _ client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
						require.Equal(t, schedule.UID, obj.GetUID())
						pre := (&client.DeleteOptions{}).ApplyOptions(opts).Preconditions
						require.NotNil(t, pre)
						require.Equal(t, &schedule.UID, pre.UID)
						require.Equal(t, new(obj.GetResourceVersion()), pre.ResourceVersion)
						return unavailable
					},
				})
				_, err := versionReconciler(blocked).reconcileRecovery(t.Context(), state, resolved)
				require.ErrorIs(t, err, unavailable)
				assertWithdrawalCondition(
					t,
					server,
					v1.ConditionReady,
					metav1.ConditionFalse,
					v1.ReasonPostgresVersionUncertain,
				)
				require.Equal(t, previous.UID, state.Recovery.PreviousClusterUID)
				_, err = versionReconciler(c).reconcileRecovery(t.Context(), state, resolved)
				var failure *conditions.PreCheckFailure
				require.ErrorAs(t, err, &failure)
				assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
				assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), client.ObjectKeyFromObject(schedule), schedule)))
				require.Equal(t, "first", state.Recovery.RequestID)
				require.Equal(t, previous.UID, state.Recovery.PreviousClusterUID)
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), previous))
				require.Nil(t, previous.DeletionTimestamp)
				owner := ownedClusterMeta(server)
				previous.Labels, previous.OwnerReferences = owner.Labels, owner.OwnerReferences
				require.NoError(t, c.Update(t.Context(), previous))
			case "identifier changed during apply":
				contract.Status.ProbedSecretVersion = "stale"
				active.Status.SystemID = "changed"
				c = versionClient(t, server, active, previous, contract, secret, ca, leaf)
				r := versionReconciler(c)
				r.APIReader = interceptor.NewClient(c, interceptor.Funcs{
					Get: func(ctx context.Context, reader client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
						err := reader.Get(ctx, key, obj, opts...)
						if cluster, ok := obj.(*cnpgv1.Cluster); ok && key.Name == active.Name {
							cluster.Status.SystemID = state.SystemIdentifier
						}
						return err
					},
				})
				key := client.ObjectKeyFromObject(server)
				_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
				require.NoError(t, err)
				require.NoError(t, c.Get(t.Context(), key, server))
				saved, err := components.ReadServer(server)
				require.NoError(t, err)
				assert.Equal(t, state.SystemIdentifier, saved.SystemIdentifier)
				ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
				require.NotNil(t, ready)
				assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
				require.NoError(t, c.Get(t.Context(), key, &cnpgv1.Cluster{}))
				return
			case "lost name with changed identifier", "lost name with missing identifier":
				state.Cluster = ""
				require.NoError(t, state.WriteStatus())
				active.Status.SystemID = "changed"
				if next == "lost name with missing identifier" {
					active.Status.SystemID = ""
				}
				recordRecoveryProbe(contract, active.Status.SystemID)
				c = versionClient(t, server, active, previous, contract, secret, ca, leaf)
				key := client.ObjectKeyFromObject(server)
				_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
				require.NoError(t, err)
				require.NoError(t, c.Get(t.Context(), key, server))
				saved, err := components.ReadServer(server)
				require.NoError(t, err)
				assert.Equal(t, state.SystemIdentifier, saved.SystemIdentifier)
				ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
				require.NotNil(t, ready)
				assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
				require.NoError(t, c.Get(t.Context(), key, &cnpgv1.Cluster{}))
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(active), &cnpgv1.Cluster{}))
				return
			case "lost contract":
				c = versionClient(t, server, active, previous, secret, ca, leaf)
				key := client.ObjectKeyFromObject(server)
				_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
				require.NoError(t, err)
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(contract), contract))
				assert.Equal(t, components.ReadWriteHost(state), contract.Spec.Host)
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{}))
				recordRecoveryProbe(contract, state.SystemIdentifier)
				contract.Status.ProbedSecretVersion = secret.ResourceVersion
				require.NoError(t, c.Update(t.Context(), contract))
			case "rotated secret":
				secret.ResourceVersion = "43"
				c = versionClient(t, server, active, previous, contract, secret, ca, leaf)
				pending, err := versionReconciler(c).reconcileRecovery(t.Context(), state, resolved)
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{}))
				require.NoError(t, err)
				require.True(t, pending)
				require.Equal(t, "first", state.Recovery.RequestID)
				contract.Status.ProbedSecretVersion = secret.ResourceVersion
				c = versionClient(t, server, active, previous, contract, secret, ca, leaf)
			case "wrong credentials", "conflicting probe", "failed probe", "unrecoverable replacement":
				switch next {
				case "wrong credentials":
					contract.Spec.AdminCredentialsSecretRef.Name = "changed"
				case "failed probe":
					meta.FindStatusCondition(contract.Status.Conditions, v1.ConditionReady).Status = metav1.ConditionFalse
				case "unrecoverable replacement":
					active.Status.Phase = cnpgv1.PhaseUnrecoverable
				case "conflicting probe":
					contract.Status.ServerVersion = "16"
				}
				c = versionClient(t, server, active, previous, contract, secret, ca, leaf)
				pending, err := versionReconciler(c).reconcileRecovery(t.Context(), state, resolved)
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{}))
				require.Equal(t, "first", state.Recovery.RequestID)
				if next == "wrong credentials" || next == "failed probe" {
					require.NoError(t, err)
					assert.True(t, pending)
				} else {
					var failure *conditions.PreCheckFailure
					require.ErrorAs(t, err, &failure)
					assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
				}
				return
			}
			_, err := versionReconciler(c).reconcileRecovery(t.Context(), state, resolved)
			require.NoError(t, err)
			err = c.Get(t.Context(), client.ObjectKeyFromObject(previous), &cnpgv1.Cluster{})
			assert.True(t, apierrors.IsNotFound(err))
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(active), &cnpgv1.Cluster{}))
			if next == "queued request" || next == "source lost label" || next == "source lost owner" {
				assert.Equal(t, "second", state.Recovery.RequestID)
			}
		})
	}
}

// TestVersionPreservesLiveImageTag keeps the original tag when the numeric major matches.
func TestVersionPreservesLiveImageTag(t *testing.T) {
	t.Parallel()

	for _, tag := range []string{"17", "017"} {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			server.Spec.Version = "017"
			server.Status.InitialVersion = "17"
			server.Status.InitialVersionExplicit = true
			image := components.DefaultImageRepository + ":" + tag
			cluster := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: image},
				Status: cnpgv1.ClusterStatus{
					SystemID:        "first",
					PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
				},
			}
			c := versionClient(t, server, cluster)
			key := client.ObjectKeyFromObject(server)
			_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(t.Context(), key, server))
			assert.Equal(t, "17", server.Status.Version)
			require.NoError(t, c.Get(t.Context(), key, cluster))
			assert.Equal(t, image, cluster.Spec.ImageName)
			assert.Equal(t, "17", cluster.Annotations[components.ConfirmedVersionAnnotation])
		})
	}
}

// TestReapplyOriginalVersion preserves a confirmed upgrade when Git reapplies the creation manifest.
func TestReapplyOriginalVersion(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Spec.Version = "17"
	server.Status.InitialVersion = "17"
	server.Status.InitialVersionExplicit = true
	server.Status.Version = "18"
	cluster := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: "ghcr.io/cloudnative-pg/postgresql:18"},
		Status:     cnpgv1.ClusterStatus{PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 18}},
	}
	c := versionClient(t, server, cluster)
	key := client.ObjectKeyFromObject(server)
	_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), key, server))
	assert.Equal(t, "17", server.Spec.Version)
	assert.Equal(t, "18", server.Status.Version)
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.NotEqual(t, v1.ReasonVersionChangeRefused, ready.Reason)
	require.NoError(t, c.Get(t.Context(), key, cluster))
	assert.Equal(t, "ghcr.io/cloudnative-pg/postgresql:18", cluster.Spec.ImageName)
	assert.Equal(t, "17", cluster.Annotations[components.InitialVersionAnnotation])
	assert.Equal(t, "true", cluster.Annotations[components.InitialVersionExplicitAnnotation])

	server.Status.InitialVersionExplicit = false
	require.NoError(t, c.Status().Update(t.Context(), server))
	_, err = versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), key, server))
	assert.True(t, server.Status.InitialVersionExplicit)
	ready = meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.NotEqual(t, v1.ReasonVersionChangeRefused, ready.Reason)

	server.Status = v1.DatabaseServerStatus{}
	require.NoError(t, c.Status().Update(t.Context(), server))
	_, err = versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), key, server))
	assert.Equal(t, "17", server.Status.InitialVersion)
	assert.True(t, server.Status.InitialVersionExplicit)
	assert.Equal(t, "18", server.Status.Version)
}

// TestVersionBootstrapRetry allows a retry when the first apply recorded only the retention floor.
func TestVersionBootstrapRetry(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	state := &components.Server{DatabaseServer: server, Cluster: server.Name}
	advanceArchiveFloor(state, components.Resolved{Archive: &components.Archive{RetentionPeriodDays: 30}}, metav1.Now())
	require.NoError(t, state.WriteStatus())
	c := versionClient(t, server)
	key := client.ObjectKeyFromObject(server)
	_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	var cluster cnpgv1.Cluster
	require.NoError(t, c.Get(t.Context(), key, &cluster))
	assert.Equal(t, "ghcr.io/cloudnative-pg/postgresql:17", cluster.Spec.ImageName)
}

// TestBootstrapAfterClaimRemoval resumes the pinned major only after the last known claim disappears.
func TestBootstrapAfterClaimRemoval(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	state := &components.Server{
		DatabaseServer: server, Cluster: server.Name,
		Volumes: []v1.VolumeStatus{{Name: "orders-1", Capacity: resource.MustParse("1Gi")}},
	}
	require.NoError(t, state.WriteStatus())
	claim := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: "orders-1", Namespace: server.Namespace}}
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = components.ReadWriteHost(state)
	c := versionClient(t, server, claim, contract)
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)}
	_, err := versionReconciler(c).Reconcile(t.Context(), req)
	require.NoError(t, err)
	var cluster cnpgv1.Cluster
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), req.NamespacedName, &cluster)))

	require.NoError(t, c.Delete(t.Context(), claim))
	queue := workqueue.NewTypedRateLimitingQueue(workqueue.DefaultTypedControllerRateLimiter[ctrl.Request]())
	defer queue.ShutDown()
	r := versionReconciler(c)
	r.enqueueForDataClaim().Delete(t.Context(), event.DeleteEvent{Object: claim}, queue)
	require.Equal(t, 1, queue.Len())
	retry, _ := queue.Get()
	defer queue.Done(retry)
	require.Equal(t, req, retry)
	_, err = r.Reconcile(t.Context(), retry)
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), req.NamespacedName, &cluster))
	assert.Equal(t, "ghcr.io/cloudnative-pg/postgresql:17", cluster.Spec.ImageName)
}

// TestVersionNameReleasedDuringBootstrap keeps the provider off a foreign cluster's retained data.
func TestVersionNameReleasedDuringBootstrap(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "old-server")}
	volume := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{
		Name: "orders-1", Namespace: server.Namespace, Labels: map[string]string{"cnpg.io/cluster": server.Name},
	}}
	c := versionClient(t, server, foreign, volume)
	r := versionReconciler(c)
	r.APIReader = interceptor.NewClient(c, interceptor.Funcs{
		Get: func(ctx context.Context, reader client.WithWatch, key client.ObjectKey, object client.Object, opts ...client.GetOption) error {
			err := reader.Get(ctx, key, object, opts...)
			if _, ok := object.(*cnpgv1.Cluster); ok && err == nil {
				return reader.Delete(ctx, foreign)
			}

			return err
		},
	})
	key := client.ObjectKeyFromObject(server)
	_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &cnpgv1.Cluster{})))
	require.NoError(t, c.Get(t.Context(), key, server))
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
}

// TestVersionNameTakenDuringClaimCheck protects a cluster created while the operator checks storage.
func TestVersionNameTakenDuringClaimCheck(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	state := &components.Server{DatabaseServer: server, Cluster: server.Name}
	c := versionClient(t, server)
	r := versionReconciler(c)
	standalone := &cnpgv1.Cluster{ObjectMeta: unownedClusterMeta(server)}
	r.APIReader = interceptor.NewClient(c, interceptor.Funcs{
		List: func(ctx context.Context, reader client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			if err := reader.List(ctx, list, opts...); err != nil {
				return err
			}
			if _, ok := list.(*corev1.PersistentVolumeClaimList); ok && standalone.ResourceVersion == "" {
				return reader.Create(ctx, standalone)
			}

			return nil
		},
	})
	derived, err := r.readDerivedCluster(t.Context(), state)
	require.NoError(t, err)
	require.NotEmpty(t, standalone.ResourceVersion)
	assert.NotEmpty(t, derived.taken)
	assert.False(t, derived.absent)
}

// TestVersionForeignClusterWithdrawsContract protects clients even before the first data observation.
func TestVersionForeignClusterWithdrawsContract(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "old-server")}
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = "orders-rw.shop.svc"
	c := versionClient(t, server, foreign, contract)
	key := client.ObjectKeyFromObject(server)
	_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), key, server))
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.Equal(t, v1.ReasonClusterTaken, ready.Reason)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &v1.DatabaseServerConfig{})))
}

// TestVersionWithdrawalFailure checks that loss of ownership makes a healthy server unready even during a retry.
func TestVersionWithdrawalFailure(t *testing.T) {
	t.Parallel()

	for _, target := range []types.UID{"ScheduledBackup", "PodMonitor", "DatabaseServerConfig"} {
		t.Run(string(target), func(t *testing.T) {
			t.Parallel()
			testWithdrawalFailure(t, target)
		})
	}
}

func testWithdrawalFailure(t *testing.T, target types.UID) {
	t.Helper()

	server := versionServer()
	server.Status.InitialVersion = "17"
	server.Status.Version = "17"
	markHealthyBeforeWithdrawal(server)
	state := &components.Server{DatabaseServer: server, Cluster: server.Name, SystemIdentifier: "first"}
	require.NoError(t, state.WriteStatus())
	foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "other-server")}
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = components.ReadWriteHost(state)
	schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(server)}
	schedule.Spec.Cluster.Name = state.Cluster
	monitor := &monitoringv1.PodMonitor{ObjectMeta: ownedClusterMeta(server)}
	monitor.Name = components.PodMonitorName(state)
	monitor.Spec.Selector.MatchLabels = map[string]string{components.CNPGClusterNameLabel: state.Cluster}
	schedule.UID = "ScheduledBackup"
	monitor.UID = "PodMonitor"
	contract.UID = "DatabaseServerConfig"
	c := versionClient(t, server, foreign, contract, schedule, monitor)
	failure := apierrors.NewServiceUnavailable("delete unavailable")
	blocked := interceptor.NewClient(c, interceptor.Funcs{
		Delete: func(ctx context.Context, writer client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
			if obj.GetUID() == target {
				return failure
			}
			return writer.Delete(ctx, obj, opts...)
		},
	})

	ctx := t.Context()
	key := client.ObjectKeyFromObject(server)
	monitorKey := client.ObjectKeyFromObject(monitor)
	req := ctrl.Request{NamespacedName: key}
	require.NoError(t, c.Get(ctx, key, foreign))
	generation := server.Generation
	result, err := versionReconciler(blocked).Reconcile(ctx, req)
	require.ErrorIs(t, err, failure)
	assert.Zero(t, result)
	require.NoError(t, c.Get(ctx, key, server))
	assert.Equal(t, generation, server.Generation)
	for _, kind := range []string{v1.ConditionReady, v1.ConditionClusterReady} {
		assertWithdrawalCondition(t, server, kind, metav1.ConditionFalse, v1.ReasonClusterTaken)
	}
	scheduleErr := c.Get(ctx, key, &cnpgv1.ScheduledBackup{})
	if target == schedule.UID {
		require.NoError(t, scheduleErr)
	} else {
		assert.True(t, apierrors.IsNotFound(scheduleErr))
	}
	monitorErr := c.Get(ctx, monitorKey, &monitoringv1.PodMonitor{})
	if target == monitor.UID {
		require.NoError(t, monitorErr)
		assertWithdrawalCondition(t, server, v1.ConditionMonitoringReady, metav1.ConditionFalse, "Error")
	} else {
		assert.True(t, apierrors.IsNotFound(monitorErr))
		assertWithdrawalCondition(t, server, v1.ConditionMonitoringReady, metav1.ConditionTrue, "Disabled")
	}
	contractErr := c.Get(ctx, key, &v1.DatabaseServerConfig{})
	if target == contract.UID {
		require.NoError(t, contractErr)
		assertWithdrawalCondition(t, server, v1.ConditionContractReady, metav1.ConditionFalse, "Error")
	} else {
		assert.True(t, apierrors.IsNotFound(contractErr))
		assertWithdrawalCondition(t, server, v1.ConditionContractReady, metav1.ConditionTrue, "Disabled")
	}

	result, err = versionReconciler(c).Reconcile(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, defaultRetryInterval, result.RequeueAfter)
	assert.True(t, apierrors.IsNotFound(c.Get(ctx, key, &cnpgv1.ScheduledBackup{})))
	assert.True(t, apierrors.IsNotFound(c.Get(ctx, monitorKey, &monitoringv1.PodMonitor{})))
	assert.True(t, apierrors.IsNotFound(c.Get(ctx, key, &v1.DatabaseServerConfig{})))
	require.NoError(t, c.Get(ctx, key, server))
	assertWithdrawalCondition(t, server, v1.ConditionMonitoringReady, metav1.ConditionTrue, "Disabled")
	assertWithdrawalCondition(t, server, v1.ConditionContractReady, metav1.ConditionTrue, "Disabled")
	var remaining cnpgv1.Cluster
	require.NoError(t, c.Get(ctx, key, &remaining))
	assert.Equal(t, foreign, &remaining)
}

func markHealthyBeforeWithdrawal(server *v1.DatabaseServer) {
	server.Generation = 3
	for _, kind := range []string{
		v1.ConditionReady, v1.ConditionClusterReady, v1.ConditionContractReady, v1.ConditionMonitoringReady,
	} {
		meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
			Type: kind, Status: metav1.ConditionTrue, Reason: v1.ReasonHealthy,
			ObservedGeneration: server.Generation,
		})
	}
}

func assertWithdrawalCondition(
	t *testing.T,
	server *v1.DatabaseServer,
	kind string,
	status metav1.ConditionStatus,
	reason string,
) {
	t.Helper()

	condition := meta.FindStatusCondition(server.Status.Conditions, kind)
	require.NotNil(t, condition, kind)
	assert.Equal(t, server.Generation, condition.ObservedGeneration, kind)
	assert.Equal(t, status, condition.Status, kind)
	assert.Equal(t, reason, condition.Reason, kind)
}

// TestVersionWithdrawalOwnershipChange protects a schedule that changes hands while the server withdraws its endpoint.
func TestVersionWithdrawalOwnershipChange(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "other-server")}
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = "orders-rw.shop.svc"
	schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(server)}
	schedule.UID = "schedule"
	schedule.Spec.Cluster.Name = server.Name
	c := versionClient(t, server, foreign, contract, schedule)
	changed := interceptor.NewClient(c, interceptor.Funcs{
		Delete: func(ctx context.Context, writer client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
			if current, ok := obj.(*cnpgv1.ScheduledBackup); ok {
				taken := current.DeepCopy()
				taken.OwnerReferences = foreign.OwnerReferences
				require.NoError(t, writer.Update(ctx, taken))
			}
			return writer.Delete(ctx, obj, opts...)
		},
	})

	ctx := t.Context()
	key := client.ObjectKeyFromObject(server)
	req := ctrl.Request{NamespacedName: key}
	_, err := versionReconciler(changed).Reconcile(ctx, req)
	assert.True(t, apierrors.IsConflict(err), "expected a delete conflict, got %v", err)
	assert.True(t, apierrors.IsNotFound(c.Get(ctx, key, &v1.DatabaseServerConfig{})))

	_, err = versionReconciler(c).Reconcile(ctx, req)
	require.NoError(t, err)
	assert.True(t, apierrors.IsNotFound(c.Get(ctx, key, &v1.DatabaseServerConfig{})))
	require.NoError(t, c.Get(ctx, key, schedule))
	assert.Equal(t, foreign.OwnerReferences, schedule.OwnerReferences)
}

// TestVersionLostStatusWithdrawsForeignEndpoint protects clients after the server loses its entire status.
func TestVersionLostStatusWithdrawsForeignEndpoint(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		ownMonitor bool
		monitored  string
	}{
		{"orders", false, "orders"},
		{"orders-r1", true, "orders"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			name := tc.name
			foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "other-server")}
			foreign.Name = name
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			contract.Spec.Host = name + "-rw.shop.svc"
			schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(server)}
			schedule.Name = name
			schedule.Spec.Cluster.Name = name
			monitor := &monitoringv1.PodMonitor{ObjectMeta: foreignClusterMeta(server, "other-server")}
			if tc.ownMonitor {
				monitor.ObjectMeta = ownedClusterMeta(server)
			}
			monitor.Name = components.PodMonitorName(&components.Server{DatabaseServer: server})
			monitor.Spec.Selector.MatchLabels = map[string]string{components.CNPGClusterNameLabel: tc.monitored}
			c := versionClient(t, server, foreign, contract, schedule, monitor)
			key := client.ObjectKeyFromObject(server)
			r := versionReconciler(c)
			state, err := components.ReadServer(server)
			require.NoError(t, err)
			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, r.observeVersion(t.Context(), state), &failure)
			assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
			require.NoError(t, c.Get(t.Context(), key, &v1.DatabaseServerConfig{}))
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(schedule), &cnpgv1.ScheduledBackup{}))

			_, err = r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(t.Context(), key, server))
			assert.Empty(t, server.Status.InitialVersion)
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(monitor), &monitoringv1.PodMonitor{}))
			assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &v1.DatabaseServerConfig{})))
			assert.True(
				t,
				apierrors.IsNotFound(
					c.Get(t.Context(), client.ObjectKeyFromObject(schedule), &cnpgv1.ScheduledBackup{}),
				),
			)
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(foreign), &cnpgv1.Cluster{}))
		})
	}
}

// TestVersionWithdrawalAfterRestart retries a schedule whose cluster only the withdrawn contract named.
func TestVersionWithdrawalAfterRestart(t *testing.T) {
	t.Parallel()

	server := versionServer()
	foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "another-server")}
	foreign.Name = "orders-r1"
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = "orders-r1-rw.shop.svc"
	schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(server)}
	schedule.Name = foreign.Name
	schedule.Spec.Cluster.Name = foreign.Name
	c := versionClient(t, server, foreign, contract, schedule)
	failure := apierrors.NewServiceUnavailable("schedule unavailable")
	blocked := interceptor.NewClient(c, interceptor.Funcs{
		Get: func(ctx context.Context, reader client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if _, ok := obj.(*cnpgv1.ScheduledBackup); ok {
				return failure
			}
			return reader.Get(ctx, key, obj, opts...)
		},
	})
	key := client.ObjectKeyFromObject(server)
	req := ctrl.Request{NamespacedName: key}
	_, err := versionReconciler(blocked).Reconcile(t.Context(), req)
	require.ErrorIs(t, err, failure)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &v1.DatabaseServerConfig{})))
	scheduleKey := client.ObjectKeyFromObject(schedule)
	require.NoError(t, c.Get(t.Context(), scheduleKey, schedule))
	require.NoError(t, c.Get(t.Context(), key, server))
	pending, err := components.ReadServer(server)
	require.NoError(t, err)
	assert.Equal(t, foreign.Name, pending.PendingWithdrawal)
	assert.NotEqual(t, foreign.Name, pending.Cluster)

	t.Run("status write lost", func(t *testing.T) {
		restarted := versionClient(t, versionServer(), foreign.DeepCopy(), schedule.DeepCopy())
		_, err := versionReconciler(restarted).Reconcile(t.Context(), req)
		require.NoError(t, err)
		assert.True(t, apierrors.IsNotFound(restarted.Get(t.Context(), scheduleKey, &cnpgv1.ScheduledBackup{})))
	})

	t.Run("foreign cluster disappeared", func(t *testing.T) {
		restarted := versionClient(t, server.DeepCopy(), schedule.DeepCopy())
		_, err := versionReconciler(restarted).Reconcile(t.Context(), req)
		require.NoError(t, err)
		assert.True(t, apierrors.IsNotFound(restarted.Get(t.Context(), scheduleKey, &cnpgv1.ScheduledBackup{})))
	})

	t.Run("ownership restored before retry", func(t *testing.T) {
		restored := foreign.DeepCopy()
		restored.OwnerReferences = ownedClusterMeta(server).OwnerReferences
		repaired := versionClient(t, server.DeepCopy(), restored, schedule.DeepCopy())
		_, err := versionReconciler(repaired).Reconcile(t.Context(), req)
		require.NoError(t, err)
		require.NoError(t, repaired.Get(t.Context(), scheduleKey, &cnpgv1.ScheduledBackup{}))
		var saved v1.DatabaseServer
		require.NoError(t, repaired.Get(t.Context(), key, &saved))
		state, err := components.ReadServer(&saved)
		require.NoError(t, err)
		assert.Empty(t, state.PendingWithdrawal)
	})

	_, err = versionReconciler(c).Reconcile(t.Context(), req)
	require.NoError(t, err)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), scheduleKey, schedule)))
	require.NoError(t, c.Get(t.Context(), key, server))
	state, err := components.ReadServer(server)
	require.NoError(t, err)
	assert.Empty(t, state.PendingWithdrawal)
	assert.NotEqual(t, foreign.Name, state.Cluster)
	assert.Empty(t, server.Status.InitialVersion)
	require.NoError(t, c.Get(t.Context(), scheduleKey, &cnpgv1.Cluster{}))
}

// TestVersionRestoredOwnership keeps a lost owner reference from resetting the original choice.
func TestVersionRestoredOwnership(t *testing.T) {
	t.Parallel()

	server := versionServer()
	release := &v1.CamundaRelease{
		ObjectMeta: metav1.ObjectMeta{Name: server.Spec.ReleaseRef},
		Spec:       v1.CamundaReleaseSpec{DatabaseServer: &v1.ReleaseDatabaseServerSpec{Version: "18"}},
	}
	cluster := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: components.DefaultImageRepository + ":17"},
		Status:     cnpgv1.ClusterStatus{SystemID: "original", PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17}},
	}
	cluster.Annotations = map[string]string{
		components.InitialVersionAnnotation:         "17",
		components.InitialVersionExplicitAnnotation: "false",
		components.ConfirmedVersionAnnotation:       "17",
	}
	t.Run("a conflicting saved choice cannot overwrite the original", func(t *testing.T) {
		selected := versionServer()
		selected.Status.InitialVersion = "18"
		c := versionClient(t, selected, cluster.DeepCopy())
		key := client.ObjectKeyFromObject(selected)
		_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
		require.NoError(t, err)
		require.NoError(t, c.Get(t.Context(), key, selected))
		ready := meta.FindStatusCondition(selected.Status.Conditions, v1.ConditionReady)
		require.NotNil(t, ready)
		assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
		var live cnpgv1.Cluster
		require.NoError(t, c.Get(t.Context(), key, &live))
		assert.Equal(t, "17", live.Annotations[components.InitialVersionAnnotation])
	})

	cluster.OwnerReferences = nil
	for name, value := range cluster.Annotations {
		t.Run(name, func(t *testing.T) {
			occupied := cluster.DeepCopy()
			occupied.Annotations = map[string]string{name: value}
			lost := versionServer()
			schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(lost)}
			schedule.Spec.Cluster.Name = occupied.Name
			c := versionClient(t, lost, release, occupied, schedule)
			key := client.ObjectKeyFromObject(lost)
			r := versionReconciler(c)
			r.RetryInterval = defaultRetryInterval / 2
			for range 2 {
				result, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
				require.NoError(t, err)
				assert.Equal(t, r.RetryInterval, result.RequeueAfter)
			}
			require.NoError(t, c.Get(t.Context(), key, lost))
			assert.Empty(t, lost.Status.InitialVersion)
			assert.Empty(t, lost.Status.Version)
			assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, schedule)))
		})
	}
	claim := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{
		Name: "orders-1", Namespace: server.Namespace, Labels: map[string]string{"cnpg.io/cluster": server.Name},
	}}
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Spec.Host = "orders-rw.shop.svc"
	c := versionClient(t, server, release, cluster, claim, contract)
	key := client.ObjectKeyFromObject(server)
	reconcile := func() {
		_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
		require.NoError(t, err)
		require.NoError(t, c.Get(t.Context(), key, server))
	}
	reconcile()
	require.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, contract)))
	reconcile()
	assert.Empty(t, server.Status.InitialVersion)
	assert.Empty(t, server.Status.Version)
	taken := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionClusterReady)
	require.NotNil(t, taken)
	assert.Equal(t, v1.ReasonClusterTaken, taken.Reason)

	require.NoError(t, c.Get(t.Context(), key, cluster))
	cluster.OwnerReferences = ownedClusterMeta(server).OwnerReferences
	require.NoError(t, c.Update(t.Context(), cluster))
	reconcile()
	reconcile()
	assert.Equal(t, "17", server.Status.InitialVersion)
	assert.Equal(t, "17", server.Status.Version)
	require.NoError(t, c.Get(t.Context(), key, cluster))
	assert.Equal(t, "17", cluster.Annotations[components.InitialVersionAnnotation])
	assert.Equal(t, components.DefaultImageRepository+":17", cluster.Spec.ImageName)
}

// TestVersionWithdrawalAliases covers a rename while a finalizer keeps the rollback contract visible.
func TestVersionWithdrawalAliases(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Spec.DatabaseServerConfig = "renamed"
	server.Status.InitialVersion = "17"
	server.Status.Version = "17"
	now := metav1.Now()
	state := &components.Server{
		DatabaseServer: server, Cluster: "orders-r1", SystemIdentifier: "first",
		Recovery: &components.Recovery{
			RequestID: "restore", Cluster: "orders-r1", PreviousCluster: server.Name, Contract: server.Name,
			Result: v1.RecoveryResultCompleted, CompletedAt: &now,
		},
	}
	require.NoError(t, state.WriteStatus())
	foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "other-server")}
	foreign.Name = state.Cluster
	prior := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	prior.Spec.Host = components.ReadWriteHost(state)
	current := prior.DeepCopy()
	current.Name = server.Spec.DatabaseServerConfig
	prior.Spec.PITR = &v1.PITRCapability{LastRecovery: &v1.RecoveryOutcome{
		RequestID: "restore", Result: v1.RecoveryResultCompleted, CompletedAt: now,
	}}
	prior.Finalizers = []string{"test.example.org/hold"}
	other := current.DeepCopy()
	other.Name = "different-host"
	other.Spec.Host = "orders-r2-rw.shop.svc"
	external := current.DeepCopy()
	external.ObjectMeta = foreignClusterMeta(server, "other-server")
	external.Name = "external"

	t.Run("old name lost its label", func(t *testing.T) {
		old := prior.DeepCopy()
		old.Labels = nil
		c := versionClient(t, server.DeepCopy(), foreign.DeepCopy(), old, current.DeepCopy())
		_, err := versionReconciler(
			c,
		).Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
		require.NoError(t, err)
		require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(old), old))
		assert.NotNil(t, old.DeletionTimestamp)
	})

	t.Run("schedule rejection outlasts a contract conflict", func(t *testing.T) {
		schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(server)}
		schedule.Name = foreign.Name
		schedule.Spec.Cluster.Name = foreign.Name
		c := versionClient(t, server.DeepCopy(), foreign.DeepCopy(), prior.DeepCopy(), current.DeepCopy(), schedule)
		blocked := apierrors.NewServiceUnavailable("schedule unavailable")
		conflict := true
		fail := interceptor.NewClient(c, interceptor.Funcs{
			Delete: func(ctx context.Context, writer client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
				if _, ok := obj.(*cnpgv1.ScheduledBackup); ok {
					return blocked
				}
				if obj.GetName() == prior.Name && conflict {
					conflict = false
					return apierrors.NewConflict(
						v1.GroupVersion.WithResource("databaseserverconfigs").GroupResource(),
						prior.Name,
						nil,
					)
				}
				return writer.Delete(ctx, obj, opts...)
			},
		})
		for range 2 {
			_, err := versionReconciler(
				fail,
			).Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
			require.ErrorIs(t, err, blocked)
		}
		var old v1.DatabaseServerConfig
		require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(prior), &old))
		assert.NotNil(t, old.DeletionTimestamp)
	})

	c := versionClient(t, server, foreign, prior, current, other, external)
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)}
	for range 2 {
		_, err := versionReconciler(c).Reconcile(t.Context(), req)
		require.NoError(t, err)
	}
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(prior), prior))
	assert.NotNil(t, prior.DeletionTimestamp)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), client.ObjectKeyFromObject(current), current)))
	for _, kept := range []client.Object{other, external, foreign} {
		require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(kept), kept))
		assert.Nil(t, kept.GetDeletionTimestamp())
	}

	reused := &v1.DatabaseServerConfig{ObjectMeta: foreignClusterMeta(server, "other-server")}
	reused.Name = current.Name
	reused.Labels = nil
	require.NoError(t, c.Create(t.Context(), reused))
	_, err := versionReconciler(c).Reconcile(t.Context(), req)
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), req.NamespacedName, server))
	assertWithdrawalCondition(t, server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(reused), reused))
	assert.Nil(t, reused.DeletionTimestamp)
}

// TestVersionWithdrawalRenameRetry covers a contract rename without a recovery record.
func TestVersionWithdrawalRenameRetry(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	server.Status.Version = "17"
	state := &components.Server{DatabaseServer: server, Cluster: server.Name, SystemIdentifier: "first"}
	require.NoError(t, state.WriteStatus())
	before := server.DeepCopy()
	foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "other-server")}
	current := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	current.Spec.Host = components.ReadWriteHost(state)
	previous := current.DeepCopy()
	previous.Name = "previous"
	previous.Labels = nil
	c := versionClient(t, server, foreign, current, previous)
	failure := apierrors.NewServiceUnavailable("delete unavailable")
	blocked := interceptor.NewClient(c, interceptor.Funcs{
		Delete: func(ctx context.Context, writer client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
			if obj.GetName() == previous.Name {
				return failure
			}
			return writer.Delete(ctx, obj, opts...)
		},
	})
	key := client.ObjectKeyFromObject(server)
	req := ctrl.Request{NamespacedName: key}
	_, err := versionReconciler(blocked).Reconcile(t.Context(), req)
	require.ErrorIs(t, err, failure)
	require.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &v1.DatabaseServerConfig{})))
	previousKey := client.ObjectKeyFromObject(previous)
	require.NoError(t, c.Get(t.Context(), previousKey, previous))
	require.NoError(t, c.Get(t.Context(), key, server))
	pending, err := components.ReadServer(server)
	require.NoError(t, err)
	assert.Equal(t, foreign.Name, pending.PendingWithdrawal)

	for name, saved := range map[string]*v1.DatabaseServer{"saved": server, "lost status write": before} {
		t.Run(name, func(t *testing.T) {
			restarted := versionClient(t, saved, foreign.DeepCopy(), previous.DeepCopy())
			_, err := versionReconciler(restarted).Reconcile(t.Context(), req)
			require.NoError(t, err)
			assert.True(t, apierrors.IsNotFound(restarted.Get(t.Context(), previousKey, &v1.DatabaseServerConfig{})))
			require.NoError(t, restarted.Get(t.Context(), key, &cnpgv1.Cluster{}))
		})
	}
}

// TestVersionForeignReplacement protects clients when a cluster name changes hands after a rollback.
func TestVersionForeignReplacement(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		result   v1.RecoveryResult
		active   string
		retiring string
		objects  string
	}{
		{v1.RecoveryResultCompleted, "orders-r1", "orders", "with contract"},
		{v1.RecoveryResultFailed, "orders", "orders-r1", "with contract"},
		{v1.RecoveryResultCompleted, "orders-r1", "orders", "without contract"},
		{v1.RecoveryResultFailed, "orders", "orders-r1", "without contract"},
		{v1.RecoveryResultCompleted, "orders-r1", "orders", "without labels"},
		{v1.RecoveryResultFailed, "orders", "orders-r1", "without labels"},
	} {
		t.Run(string(tc.result)+" "+tc.objects, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			markHealthyBeforeWithdrawal(server)
			server.Status.InitialVersion = "17"
			server.Status.Version = "17"
			now := metav1.Now()
			state := &components.Server{
				DatabaseServer: server, Cluster: tc.active, SystemIdentifier: "first",
				Recovery: &components.Recovery{
					Cluster: "orders-r1", PreviousCluster: server.Name, Contract: server.Name,
					Result: tc.result, CompletedAt: &now,
				},
			}
			require.NoError(t, state.WriteStatus())
			retiring := &cnpgv1.Cluster{ObjectMeta: ownedClusterMeta(server)}
			retiring.Name = tc.retiring
			retiring.DeletionTimestamp = &now
			retiring.Finalizers = []string{"test.example.org/hold"}
			foreign := &cnpgv1.Cluster{ObjectMeta: foreignClusterMeta(server, "other-server")}
			foreign.Name = state.Cluster
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			contract.Spec.Host = components.ReadWriteHost(state)
			schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(server)}
			schedule.Name = state.Cluster
			schedule.Spec.Cluster.Name = state.Cluster
			monitor := &monitoringv1.PodMonitor{ObjectMeta: ownedClusterMeta(server)}
			monitor.Name = components.PodMonitorName(state)
			monitor.Spec.Selector.MatchLabels = map[string]string{components.CNPGClusterNameLabel: state.Cluster}

			objects := []client.Object{server, retiring, foreign, schedule, monitor}
			if tc.objects != "without contract" {
				objects = append(objects, contract)
			}
			if tc.objects == "without labels" {
				contract.Labels, schedule.Labels, monitor.Labels = nil, nil, nil
			}
			c := versionClient(t, objects...)
			key := client.ObjectKeyFromObject(server)
			_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(t.Context(), key, server))
			ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
			require.NotNil(t, ready)
			assert.Equal(t, v1.ReasonClusterTaken, ready.Reason)
			assertWithdrawalCondition(t, server, v1.ConditionContractReady, metav1.ConditionTrue, "Disabled")
			assertWithdrawalCondition(t, server, v1.ConditionMonitoringReady, metav1.ConditionTrue, "Disabled")
			monitorKey := client.ObjectKeyFromObject(monitor)
			assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), monitorKey, &monitoringv1.PodMonitor{})))
			assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &v1.DatabaseServerConfig{})))
			assert.True(
				t,
				apierrors.IsNotFound(
					c.Get(t.Context(), client.ObjectKeyFromObject(schedule), &cnpgv1.ScheduledBackup{}),
				),
			)
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(foreign), &cnpgv1.Cluster{}))
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(retiring), &cnpgv1.Cluster{}))
		})
	}
}

// TestUnresolvedEndpointStopsSelection covers a lost status after a rollback and a contract rename.
func TestUnresolvedEndpointStopsSelection(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Spec.Version = "18"
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	contract.Name = "old-contract"
	contract.Spec.Host = "orders-r1-rw.shop.svc"
	c := versionClient(t, server, contract)
	key := client.ObjectKeyFromObject(server)
	_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), key, server))
	assert.Empty(t, server.Status.InitialVersion)
	ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
	require.NotNil(t, ready)
	assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
}

// TestConflictingSystemID checks that an unexpected replacement cannot inherit the server's selection.
func TestConflictingSystemID(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		saved string
		late  bool
	}{
		{"on entry", "first", false},
		{"before apply", "first", true},
		{"on first observation", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			server.Status.InitialVersion = "17"
			if tc.saved != "" {
				server.Status.Version = "17"
			}
			state := &components.Server{DatabaseServer: server, Cluster: server.Name, SystemIdentifier: tc.saved}
			require.NoError(t, state.WriteStatus())
			cluster := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
				Status: cnpgv1.ClusterStatus{
					SystemID:        "second",
					PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
				},
			}
			c := versionClient(t, server, cluster)
			key := client.ObjectKeyFromObject(server)
			r := versionReconciler(c)
			if tc.late {
				first := true
				r.APIReader = interceptor.NewClient(c, interceptor.Funcs{
					Get: func(ctx context.Context, reader client.WithWatch, key client.ObjectKey, object client.Object, opts ...client.GetOption) error {
						err := reader.Get(ctx, key, object, opts...)
						if live, ok := object.(*cnpgv1.Cluster); ok && first {
							live.Status.SystemID = "first"
							first = false
						}
						return err
					},
				})
			}
			_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(t.Context(), key, server))
			ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
			require.NotNil(t, ready)
			assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
			var accounts corev1.ServiceAccountList
			require.NoError(t, c.List(t.Context(), &accounts))
			assert.Empty(t, accounts.Items)
		})
	}
}

// TestVersionEvidenceStopsWrites protects existing storage from a new release default.
func TestVersionEvidenceStopsWrites(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		initial  string
		observed string
		image    string
		data     int
	}{
		{"unconfirmed cluster without a selection", "", "", "17", 0},
		{"image ahead of the data directory", "17", "17", "18", 17},
		{"signed image tag", "17", "17", "+17", 17},
		{"non-numeric image tag", "17", "17", "017.1", 17},
		{"conflicting data directory", "17", "17", "17", 16},
		{"unexpected major before startup", "17", "", "17", 18},
		{"retained data volume", "", "", "", 0},
		{"claim appears before provisioning", "17", "", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server := versionServer()
			server.Spec.Version = "18"
			server.Spec.ReleaseRef = ""
			server.Status.InitialVersion = tc.initial
			server.Status.Version = tc.observed
			var child client.Object
			if tc.image == "" {
				child = &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{
					Name:      "orders-1",
					Namespace: server.Namespace,
					Labels:    map[string]string{"cnpg.io/cluster": server.Name},
				}}
			} else {
				child = &cnpgv1.Cluster{
					ObjectMeta: ownedClusterMeta(server),
					Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:" + tc.image},
					Status:     cnpgv1.ClusterStatus{PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: tc.data}},
				}
			}

			c := versionClient(t, server, child)
			key := client.ObjectKeyFromObject(server)
			_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(t.Context(), key, server))
			ready := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionReady)
			require.NotNil(t, ready)
			assert.Equal(t, v1.ReasonPostgresVersionUncertain, ready.Reason)
			assert.Equal(t, tc.initial, server.Status.InitialVersion)
			assert.Equal(t, tc.observed, server.Status.Version)
			var accounts corev1.ServiceAccountList
			require.NoError(t, c.List(t.Context(), &accounts))
			assert.Empty(t, accounts.Items)
		})
	}
}

func versionServer() *v1.DatabaseServer {
	return &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "orders", Namespace: "shop", UID: "server-uid"},
		Spec: v1.DatabaseServerSpec{
			Class:                components.ShippedClass,
			ReleaseRef:           "platform",
			Size:                 serverSize(),
			Storage:              &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			DatabaseServerConfig: "orders",
		},
	}
}

func versionReconciler(c client.Client) *Reconciler {
	return &Reconciler{
		Client: c, APIReader: c, Scheme: c.Scheme(), componentClient: c,
		EventRecorder: events.NewFakeRecorder(20), restMapper: c.RESTMapper(), cnpgInstalled: true,
	}
}

func versionClient(t *testing.T, objects ...client.Object) client.WithWatch {
	t.Helper()

	s := runtime.NewScheme()
	require.NoError(t, manager.AddToScheme(s))
	class := &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: components.ShippedClass},
		Spec:       v1.DatabaseServerClassSpec{Controller: components.ControllerName},
	}

	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(corev1.SchemeGroupVersion.WithKind("ServiceAccount"), meta.RESTScopeNamespace)
	mapper.Add(corev1.SchemeGroupVersion.WithKind("Secret"), meta.RESTScopeNamespace)
	mapper.Add(v1.GroupVersion.WithKind("DatabaseServerConfig"), meta.RESTScopeNamespace)
	mapper.Add(cnpgv1.SchemeGroupVersion.WithKind("Cluster"), meta.RESTScopeNamespace)
	mapper.Add(v1.GroupVersion.WithKind("DatabaseServer"), meta.RESTScopeNamespace)
	mapper.Add(podMonitorKind, meta.RESTScopeNamespace)

	return fake.NewClientBuilder().WithScheme(s).WithRESTMapper(mapper).
		WithIndex(&v1.DatabaseServerConfig{}, contractOwnerField, func(o client.Object) []string {
			if owner := metav1.GetControllerOf(o); owner != nil {
				return []string{string(owner.UID)}
			}
			return nil
		}).
		WithStatusSubresource(&v1.DatabaseServer{}).WithObjects(class).WithObjects(objects...).Build()
}

// TestVersionObservationRequiresOwnership checks both the label and the controller reference.
func TestVersionObservationRequiresOwnership(t *testing.T) {
	t.Parallel()

	object := versionServer()
	object.Status.InitialVersion = "16"
	for _, tt := range []struct {
		name     string
		meta     metav1.ObjectMeta
		expected string
	}{
		{"owned", ownedClusterMeta(object), "16"},
		{"foreign", foreignClusterMeta(object, "other-uid"), ""},
		{"unowned", unownedClusterMeta(object), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := &components.Server{DatabaseServer: object.DeepCopy()}
			c := versionClient(t, &cnpgv1.Cluster{
				ObjectMeta: tt.meta,
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:16"},
				Status:     cnpgv1.ClusterStatus{PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 16}, SystemID: "123"},
			})

			require.NoError(t, versionReconciler(c).observeVersion(t.Context(), server))
			assert.Equal(t, tt.expected, server.Status.Version)
		})
	}
}

// ownedClusterMeta is the metadata of a cluster that the operator built for
// server: the controller reference and the label, which is what every object
// it applies carries.
func ownedClusterMeta(server *v1.DatabaseServer) metav1.ObjectMeta {
	return metav1.ObjectMeta{
		Name:      server.Name,
		Namespace: server.Namespace,
		Labels:    map[string]string{labels.DatabaseServerKey: server.Name},
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: v1.GroupVersion.String(),
			Kind:       "DatabaseServer",
			Name:       server.Name,
			UID:        server.UID,
			Controller: new(true),
		}},
	}
}

// foreignClusterMeta is the metadata of a cluster of the derived name that
// another DatabaseServer controls. It carries the label of this server too,
// because a label is a value anybody can write.
func foreignClusterMeta(server *v1.DatabaseServer, holder types.UID) metav1.ObjectMeta {
	metadata := ownedClusterMeta(server)
	metadata.OwnerReferences[0].Name = "holder"
	metadata.OwnerReferences[0].UID = holder

	return metadata
}

// unownedClusterMeta is the metadata of a cluster of the derived name that
// nothing controls.
func unownedClusterMeta(server *v1.DatabaseServer) metav1.ObjectMeta {
	metadata := ownedClusterMeta(server)
	metadata.OwnerReferences = nil

	return metadata
}

// TestRefusedMajorChange distinguishes a Git reapply after an upgrade from a request to change major.
func TestRefusedMajorChange(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name      string
		explicit  bool
		requested string
		refuses   bool
	}{
		{"release default omitted", false, "", false},
		{"removed override", true, "", false},
		{"acknowledges running version", true, "18", false},
		{"acknowledges running version with leading zero", false, "018", false},
		{"reapplies original spec", true, "17", false},
		{"reapplies original spec with leading zero", true, "017", false},
		{"asks for the previous release default", false, "17", true},
		{"asks for a newer version", true, "19", true},
		{"asks for an older version", true, "16", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			server.Status.InitialVersion = "17"
			server.Status.InitialVersionExplicit = tt.explicit
			server.Spec.Version = tt.requested
			refused := refusedMajorChange(server, "18")
			if !tt.refuses {
				assert.Nil(t, refused)
				return
			}

			require.NotNil(t, refused)
			assert.Equal(t, v1.ReasonVersionChangeRefused, refused.Reason)
			assert.Contains(t, refused.Message, tt.requested)
			assert.Contains(t, refused.Message, "18")
		})
	}
}

// The guard reads every contract the server owns, because the one the spec
// names now can be unpublished: a rename lands before the reconcile repairs
// status.cluster, and the cluster is then named only by the contract of the
// name before it. The order decides which answer wins when several name a
// cluster, and the contract a rollback answers on names the one it moved to.
func TestContractsByPreference(t *testing.T) {
	t.Parallel()

	published := []v1.DatabaseServerConfig{
		{ObjectMeta: metav1.ObjectMeta{Name: "older"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "spec"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "rollback"}},
	}

	names := func(ordered []v1.DatabaseServerConfig) []string {
		out := make([]string, 0, len(ordered))
		for _, contract := range ordered {
			out = append(out, contract.Name)
		}

		return out
	}

	answering := &components.Server{
		DatabaseServer: &v1.DatabaseServer{},
		Recovery:       &components.Recovery{Contract: "rollback"},
	}
	assert.Equal(
		t,
		[]string{"rollback", "spec", "older"},
		names(contractsByPreference(answering, "spec", published)),
	)

	// With no rollback recorded the spec leads, and the rest keep their order.
	assert.Equal(
		t,
		[]string{"spec", "older", "rollback"},
		names(contractsByPreference(&components.Server{DatabaseServer: &v1.DatabaseServer{}}, "spec", published)),
	)

	// A contract of neither name is still read: it can be the only one left
	// that names the cluster the server runs.
	assert.Len(t, contractsByPreference(&components.Server{DatabaseServer: &v1.DatabaseServer{}}, "gone", published), 3)
}

// TestRecoveryCleanupTrust blocks CA renewal when the recorded replacement has changed.
func TestRecoveryCleanupTrust(t *testing.T) {
	t.Parallel()

	for _, change := range []string{"different UID", "missing identity", "missing major"} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, active, contract := attempt.state, attempt.active, attempt.contract
			switch change {
			case "different UID":
				active.UID = "other"
			case "missing identity":
				active.Status.SystemID = ""
			case "missing major":
				active.Status.PGDataImageInfo = nil
			}
			contract.Spec.CASecretRef = nil
			c := versionClient(t, state.DatabaseServer, active, contract, attempt.secret, attempt.ca, attempt.leaf)
			var held v1.DatabaseServerConfig
			key := client.ObjectKeyFromObject(contract)
			require.NoError(t, c.Get(t.Context(), key, &held))
			require.NoError(t, versionReconciler(c).renewHeldCA(t.Context(), state, &held, true))
			assertWithdrawalCondition(
				t, state.DatabaseServer, v1.ConditionContractReady, metav1.ConditionFalse,
				v1.ReasonPostgresVersionUncertain,
			)
			var current v1.DatabaseServerConfig
			require.NoError(t, c.Get(t.Context(), key, &current))
			assert.Nil(t, current.Spec.CASecretRef)
		})
	}
}

// TestRecoveryCleanupAnswer protects the original until the replacement contract carries the answer.
func TestRecoveryCleanupAnswer(t *testing.T) {
	t.Parallel()

	for _, result := range []v1.RecoveryResult{"", v1.RecoveryResultFailed, v1.RecoveryResultUnavailable} {
		name := string(result)
		if name == "" {
			name = "missing"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkRecoveryCleanupAnswer(t, result)
		})
	}
}

func checkRecoveryCleanupAnswer(t *testing.T, result v1.RecoveryResult) {
	t.Helper()

	attempt := afterDeleteConflict(t, false)
	state, contract := attempt.state, attempt.contract
	request := recordedRequest(state.Recovery)
	contract.UID = "recreated"
	contract.Spec.Recovery = &request
	if result == "" {
		contract.Spec.PITR.LastRecovery = nil
	} else {
		contract.Spec.PITR.LastRecovery.Result = result
	}
	initial := publishedOutcome(contract)
	c := versionClient(
		t, state.DatabaseServer, attempt.active, attempt.previous, contract, attempt.secret,
		attempt.ca, attempt.leaf,
	)
	key := client.ObjectKeyFromObject(contract)
	require.NoError(t, c.Get(t.Context(), key, contract))
	conflict := apierrors.NewConflict(
		v1.GroupVersion.WithResource("databaseserverconfigs").GroupResource(),
		contract.Name, errors.New("contract changed"),
	)
	blocked := interceptor.NewClient(c, interceptor.Funcs{
		Patch: func(ctx context.Context, live client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
			if _, ok := obj.(*corev1.Secret); ok {
				return live.Patch(ctx, obj, patch, opts...)
			}
			require.Equal(t, contract.UID, obj.GetUID())
			require.Equal(t, contract.ResourceVersion, obj.GetResourceVersion())
			return conflict
		},
	})
	_, err := versionReconciler(blocked).reconcileRecovery(t.Context(), state, attempt.resolved)
	require.ErrorIs(t, err, conflict)
	source := client.ObjectKeyFromObject(attempt.previous)
	require.NoError(t, c.Get(t.Context(), source, &cnpgv1.Cluster{}))
	require.NoError(t, c.Get(t.Context(), key, contract))
	require.Equal(t, initial, publishedOutcome(contract))

	before := contract.DeepCopy()
	pending, err := versionReconciler(c).reconcileRecovery(t.Context(), state, attempt.resolved)
	require.NoError(t, err)
	require.True(t, pending)
	require.NoError(t, c.Get(t.Context(), source, &cnpgv1.Cluster{}))
	require.NoError(t, c.Get(t.Context(), key, contract))
	outcome := publishedOutcome(contract)
	require.True(t, request.AnsweredBy(outcome))
	require.Equal(t, v1.RecoveryResultCompleted, outcome.Result)
	require.Equal(t, *state.Recovery.CompletedAt, outcome.CompletedAt)

	// The fake client drops fields owned by other managers on apply.
	contract.Spec = before.Spec
	contract.Spec.PITR.LastRecovery = outcome
	contract.Generation++
	require.NoError(t, c.Update(t.Context(), contract))
	pending, err = versionReconciler(c).reconcileRecovery(t.Context(), state, attempt.resolved)
	require.NoError(t, err)
	require.True(t, pending)
	require.NoError(t, c.Get(t.Context(), source, &cnpgv1.Cluster{}))
	recordRecoveryProbe(contract, state.SystemIdentifier)
	require.NoError(t, c.Update(t.Context(), contract))
	_, err = versionReconciler(c).reconcileRecovery(t.Context(), state, attempt.resolved)
	require.NoError(t, err)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), source, &cnpgv1.Cluster{})))
}

// TestRecoveryCleanupAlias checks trust on a contract whose finalizer delays deletion.
func TestRecoveryCleanupAlias(t *testing.T) {
	t.Parallel()

	attempt := afterDeleteConflict(t, true)
	state, contract := attempt.state, attempt.contract
	state.Spec.DatabaseServerConfig = attempt.resolved.values.DatabaseServerConfig
	contract.Finalizers = []string{"test.example.org/hold"}
	contract.DeletionTimestamp = new(metav1.Now())
	public, _, err := components.PublicCASecret(
		state,
		attempt.ca.Data[components.CAKey],
		attempt.leaf.Data[corev1.TLSCertKey],
	)
	require.NoError(t, err)
	verify := func() error {
		c := versionClient(t, state.DatabaseServer, attempt.active, contract, attempt.ca, attempt.leaf, public)
		return versionReconciler(c).verifyHeldCA(t.Context(), state, contract)
	}
	require.NoError(t, verify())
	attempt.active.UID = "reused"
	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, verify(), &failure)
	assert.Equal(t, v1.ReasonPostgresVersionUncertain, failure.Reason)
}

// TestRecoveryCAPublication protects the endpoint after the cutover status write.
func TestRecoveryCAPublication(t *testing.T) {
	t.Parallel()

	for _, change := range []string{
		"missing identity", "missing major", "lost contract and new UID", "failover",
		"identity changed during apply", "apply conflict",
	} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, contract, previous := attempt.state, attempt.contract, attempt.previous
			state.Recovery.CompletedAt, state.Recovery.Result = nil, ""
			require.NoError(t, state.WriteStatus())
			objects := []client.Object{
				state.DatabaseServer,
				previous,
				attempt.active,
				attempt.secret,
				attempt.ca,
				attempt.leaf,
			}
			original := state.DeepCopy()
			original.Cluster = previous.Name
			original.SystemIdentifier = previous.Status.SystemID
			switch change {
			case "missing identity":
				attempt.active.Status.SystemID = ""
			case "missing major":
				attempt.active.Status.PGDataImageInfo = nil
			case "lost contract and new UID":
				attempt.active.UID = "other"
			case "failover":
				attempt.active.Status.Phase = cnpgv1.PhaseFailOver
				attempt.active.Status.ReadyInstances = 0
			}
			if change != "lost contract and new UID" {
				ca, leaf, ref := recoveryCertificates(t, state.DatabaseServer, previous)
				public, _, err := components.PublicCASecret(
					original,
					ca.Data[components.CAKey],
					leaf.Data[corev1.TLSCertKey],
				)
				require.NoError(t, err)
				contract.Spec.Host = components.ReadWriteHost(original)
				contract.Spec.AdminCredentialsSecretRef.Name = components.SuperuserSecretName(original)
				contract.Spec.CASecretRef = ref
				contract.Spec.PITR.LastRecovery = nil
				contract.Spec.Recovery = new(recordedRequest(state.Recovery))
				recordRecoveryProbe(contract, previous.Status.SystemID)
				objects = append(objects, contract, ca, leaf, public)
			}

			c := versionClient(t, objects...)
			key := client.ObjectKeyFromObject(state.DatabaseServer)
			r := versionReconciler(c)
			conflict := apierrors.NewConflict(
				cnpgv1.SchemeGroupVersion.WithResource("clusters").
					GroupResource(),
				attempt.active.Name,
				errors.New("cluster changed"),
			)
			if change == "identity changed during apply" || change == "apply conflict" {
				r.componentClient = interceptor.NewClient(c, interceptor.Funcs{
					Patch: func(ctx context.Context, live client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
						cluster, ok := obj.(*cnpgv1.Cluster)
						if !ok {
							return live.Patch(ctx, obj, patch, opts...)
						}
						if change == "apply conflict" {
							var current cnpgv1.Cluster
							require.NoError(t, live.Get(ctx, client.ObjectKeyFromObject(obj), &current))
							assert.Equal(t, current.UID, cluster.UID)
							assert.Equal(t, current.ResourceVersion, cluster.ResourceVersion)
							return conflict
						}
						err := live.Patch(ctx, obj, patch, opts...)
						cluster.Status.SystemID = "changed"
						return err
					},
				})
			}
			_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			if change == "apply conflict" {
				require.ErrorIs(t, err, conflict)
			} else {
				require.NoError(t, err)
			}
			var live v1.DatabaseServerConfig
			err = c.Get(t.Context(), client.ObjectKeyFromObject(contract), &live)
			if change == "lost contract and new UID" {
				assert.True(t, apierrors.IsNotFound(err), "unexpected contract for %s", live.Spec.Host)
			} else {
				require.NoError(t, err)
				assert.Equal(t, components.ReadWriteHost(original), live.Spec.Host)
				assert.Equal(t, contract.Spec.CASecretRef, live.Spec.CASecretRef)
			}
			require.NoError(t, c.Get(t.Context(), key, &cnpgv1.Cluster{}))
			var server v1.DatabaseServer
			require.NoError(t, c.Get(t.Context(), key, &server))
			reason := v1.ReasonPostgresVersionUncertain
			if change == "failover" {
				reason = "Blocked"
			}
			assertWithdrawalCondition(t, &server, v1.ConditionReady, metav1.ConditionFalse, reason)
		})
	}
}

// TestRecoveryCAFailover keeps the original through failover despite a successful probe.
func TestRecoveryCAFailover(t *testing.T) {
	t.Parallel()

	for _, step := range []string{"completion", "delete retry"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, contract, active := attempt.state, attempt.contract, attempt.active
			contract.Spec.Recovery = new(recordedRequest(state.Recovery))
			if step == "completion" {
				state.Recovery.CompletedAt, state.Recovery.Result = nil, ""
				contract.Spec.PITR.LastRecovery = nil
			}
			active.Status.Phase = cnpgv1.PhaseFailOver
			active.Status.ReadyInstances = 0
			c := versionClient(
				t,
				state.DatabaseServer,
				active,
				attempt.previous,
				contract,
				attempt.secret,
				attempt.ca,
				attempt.leaf,
			)
			pending, err := versionReconciler(c).reconcileRecovery(t.Context(), state, attempt.resolved)
			if step == "completion" {
				assert.Nil(t, state.Recovery.CompletedAt)
				require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(contract), contract))
				assert.Nil(t, publishedOutcome(contract))
			}
			require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(attempt.previous), &cnpgv1.Cluster{}))
			require.NoError(t, err)
			require.True(t, pending)
		})
	}
}

// TestRecoveryCALostIdentifier keeps a new probe from replacing lost cutover evidence.
func TestRecoveryCALostIdentifier(t *testing.T) {
	t.Parallel()

	for _, step := range []string{"completion", "delete retry"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, contract, active := attempt.state, attempt.contract, attempt.active
			contract.Spec.Recovery = new(recordedRequest(state.Recovery))
			if step == "completion" {
				state.Recovery.CompletedAt, state.Recovery.Result = nil, ""
				contract.Spec.PITR.LastRecovery = nil
			}
			state.SystemIdentifier = ""
			require.NoError(t, state.WriteStatus())
			active.Status.SystemID = "changed"
			recordRecoveryProbe(contract, active.Status.SystemID)
			c := versionClient(
				t,
				state.DatabaseServer,
				active,
				attempt.previous,
				contract,
				attempt.secret,
				attempt.ca,
				attempt.leaf,
			)
			key := client.ObjectKeyFromObject(state.DatabaseServer)
			_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			var server v1.DatabaseServer
			require.NoError(t, c.Get(t.Context(), key, &server))
			saved, err := components.ReadServer(&server)
			require.NoError(t, err)
			assert.Empty(t, saved.SystemIdentifier)
			if step == "completion" {
				assert.Nil(t, saved.Recovery.CompletedAt)
			}
			require.NoError(t, c.Get(t.Context(), key, &cnpgv1.Cluster{}))
			assertWithdrawalCondition(
				t,
				&server,
				v1.ConditionReady,
				metav1.ConditionFalse,
				v1.ReasonPostgresVersionUncertain,
			)
		})
	}
}

// TestRecoveryCAMissingSource prevents switching back to a missing original.
func TestRecoveryCAMissingSource(t *testing.T) {
	t.Parallel()

	for _, when := range []string{"before cutover", "after cutover"} {
		t.Run(when, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, contract, active := attempt.state, attempt.contract, attempt.active
			state.Recovery.CompletedAt, state.Recovery.Result = nil, ""
			if when == "before cutover" {
				state.Recovery.PreviousClusterUID = ""
			}
			require.NoError(t, state.WriteStatus())
			contract.Spec.PITR.LastRecovery = nil
			contract.Spec.Recovery = new(recordedRequest(state.Recovery))
			active.Status.Phase = cnpgv1.PhaseUnrecoverable
			c := versionClient(t, state.DatabaseServer, active, contract, attempt.secret, attempt.ca, attempt.leaf)
			key := client.ObjectKeyFromObject(state.DatabaseServer)
			if when == "before cutover" {
				require.NoError(t, c.Delete(t.Context(), active))
			}
			for range 2 {
				_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
				require.NoError(t, err)
				assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &cnpgv1.Cluster{})))
				var server v1.DatabaseServer
				require.NoError(t, c.Get(t.Context(), key, &server))
				saved, err := components.ReadServer(&server)
				require.NoError(t, err)
				assert.Equal(t, active.Name, saved.Cluster)
				assert.Nil(t, saved.Recovery.CompletedAt)
				assertWithdrawalCondition(
					t,
					&server,
					v1.ConditionReady,
					metav1.ConditionFalse,
					v1.ReasonPostgresVersionUncertain,
				)
			}
		})
	}
}

// TestRecoveryCAFallback checks the original again when the operator resumes a failed rollback.
func TestRecoveryCAFallback(t *testing.T) {
	t.Parallel()

	for _, change := range []string{
		"lost observed major", "conflicting data", "changed owner during apply", "owner changed after status loss",
	} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, contract, previous := attempt.state, attempt.contract, attempt.previous
			state.Cluster, state.SystemIdentifier = previous.Name, previous.Status.SystemID
			state.Recovery.Cluster, state.Recovery.Result = "", v1.RecoveryResultFailed
			state.Status.InitialVersion = "16"
			previous.Annotations = map[string]string{
				components.InitialVersionAnnotation:         "16",
				components.InitialVersionExplicitAnnotation: "true",
				components.ConfirmedVersionAnnotation:       "17",
			}
			contract.Spec.PITR.LastRecovery.Result = v1.RecoveryResultFailed
			contract.Spec.Recovery = new(recordedRequest(state.Recovery))
			ca, leaf, ref := recoveryCertificates(t, state.DatabaseServer, previous)
			secret := attempt.secret.DeepCopy()
			secret.Name = components.SuperuserSecretName(state)
			lostOwner := change == "changed owner during apply" || change == "owner changed after status loss"
			if change == "owner changed after status loss" {
				state.Recovery = nil
				contract.Spec.PITR, contract.Spec.Recovery = nil, nil
			}
			if lostOwner {
				contract.Spec.CASecretRef = nil
			} else {
				state.Status.Version = ""
				contract.Spec.Host = components.ReadWriteHost(state)
				contract.Spec.AdminCredentialsSecretRef.Name = secret.Name
				contract.Spec.CASecretRef = ref
				recordRecoveryProbe(contract, previous.Status.SystemID)
			}
			if change == "conflicting data" {
				previous.Status.PGDataImageInfo.MajorVersion = 18
			}

			require.NoError(t, state.WriteStatus())
			c := versionClient(t, state.DatabaseServer, previous, contract, secret, ca, leaf)
			r := versionReconciler(c)
			key := client.ObjectKeyFromObject(state.DatabaseServer)
			conflict := apierrors.NewConflict(
				cnpgv1.SchemeGroupVersion.WithResource("clusters").
					GroupResource(),
				previous.Name,
				errors.New("owner changed"),
			)
			if lostOwner {
				r.componentClient = interceptor.NewClient(c, interceptor.Funcs{
					Patch: func(ctx context.Context, live client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
						if _, ok := obj.(*cnpgv1.Cluster); !ok {
							return live.Patch(ctx, obj, patch, opts...)
						}
						var claimed cnpgv1.Cluster
						require.NoError(t, live.Get(ctx, key, &claimed))
						claimed.OwnerReferences = foreignClusterMeta(state.DatabaseServer, "stranger").OwnerReferences
						require.NoError(t, live.Update(ctx, &claimed))
						return conflict
					},
				})
			}

			_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			var live v1.DatabaseServerConfig
			require.NoError(t, c.Get(t.Context(), key, &live))
			var server v1.DatabaseServer
			require.NoError(t, c.Get(t.Context(), key, &server))
			switch change {
			case "changed owner during apply", "owner changed after status loss":
				require.ErrorIs(t, err, conflict)
				assert.Equal(t, contract.Spec.Host, live.Spec.Host)
				assert.Nil(t, live.Spec.CASecretRef)
			case "lost observed major":
				require.NoError(t, err)
				assert.Equal(t, "17", server.Status.Version)
				assert.Equal(t, "16", server.Status.InitialVersion)
				assert.Equal(t, ref, live.Spec.CASecretRef)
			case "conflicting data":
				require.NoError(t, err)
				assert.Empty(t, server.Status.Version)
				assertWithdrawalCondition(
					t,
					&server,
					v1.ConditionReady,
					metav1.ConditionFalse,
					v1.ReasonPostgresVersionUncertain,
				)
			}
		})
	}
}

// TestRecoveryCAAfterCleanup protects the recorded replacement before a later request can supersede its record.
func TestRecoveryCAAfterCleanup(t *testing.T) {
	t.Parallel()

	for _, change := range []string{"new UID with queued request", "missing with queued request", "missing", "missing at apply"} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, contract, active := attempt.state, attempt.contract, attempt.active
			if change == "missing" || change == "missing at apply" {
				contract.Spec.Recovery = new(recordedRequest(state.Recovery))
			}
			objects := []client.Object{state.DatabaseServer, contract, attempt.secret, attempt.ca, attempt.leaf}
			if change == "new UID with queued request" {
				active.UID = "copy"
				objects = append(objects, active)
			}
			if change == "missing at apply" {
				objects = append(objects, active)
			}

			c := versionClient(t, objects...)
			r := versionReconciler(c)
			key := client.ObjectKeyFromObject(state.DatabaseServer)
			clusterKey := client.ObjectKeyFromObject(active)
			if change == "missing at apply" {
				r.APIReader = interceptor.NewClient(c, interceptor.Funcs{
					Get: func(ctx context.Context, live client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
						err := live.Get(ctx, key, obj, opts...)
						if _, ok := obj.(*cnpgv1.Cluster); err == nil && ok && key == clusterKey {
							require.NoError(t, live.Delete(ctx, obj))
						}
						return err
					},
				})
			}

			_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			var server v1.DatabaseServer
			require.NoError(t, c.Get(t.Context(), key, &server))
			saved, err := components.ReadServer(&server)
			require.NoError(t, err)
			require.NotNil(t, saved.Recovery)
			assert.Equal(t, "first", saved.Recovery.RequestID)
			assert.Equal(t, state.Recovery.ClusterUID, saved.Recovery.ClusterUID)
			var current cnpgv1.Cluster
			err = c.Get(t.Context(), clusterKey, &current)
			if change == "new UID with queued request" {
				require.NoError(t, err)
				assert.Equal(t, active.Spec.ImageName, current.Spec.ImageName)
				assert.Empty(t, current.Annotations)
			} else {
				assert.True(t, apierrors.IsNotFound(err))
			}
			assertWithdrawalCondition(
				t,
				&server,
				v1.ConditionReady,
				metav1.ConditionFalse,
				v1.ReasonPostgresVersionUncertain,
			)
		})
	}
}

// TestRecoveryCALostUID blocks publication when saved UIDs conflict or the cutover UID is missing.
func TestRecoveryCALostUID(t *testing.T) {
	t.Parallel()

	for _, step := range []string{"cutover", "completed", "conflict at cutover", "held contract"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, active := attempt.state, attempt.active
			if step != "completed" {
				state.Recovery.CompletedAt, state.Recovery.Result = nil, ""
			}
			if step == "conflict at cutover" || step == "held contract" {
				state.ClusterUID = "saved"
				state.Recovery.ClusterUID = "other"
			} else {
				state.Recovery.ClusterUID = ""
			}
			require.NoError(t, state.WriteStatus())
			active.UID = "other"
			objects := []client.Object{state.DatabaseServer, active, attempt.secret, attempt.ca, attempt.leaf}
			if step == "held contract" {
				attempt.contract.Spec.CASecretRef = nil
				objects = append(objects, attempt.contract)
			}
			c := versionClient(t, objects...)
			key := client.ObjectKeyFromObject(state.DatabaseServer)
			_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			var published v1.DatabaseServerConfig
			err = c.Get(t.Context(), key, &published)
			if step == "held contract" {
				require.NoError(t, err)
				assert.Nil(t, published.Spec.CASecretRef)
			} else {
				assert.True(t, apierrors.IsNotFound(err))
			}
			var server v1.DatabaseServer
			require.NoError(t, c.Get(t.Context(), key, &server))
			if step == "held contract" {
				assertWithdrawalCondition(
					t,
					&server,
					v1.ConditionContractReady,
					metav1.ConditionFalse,
					v1.ReasonPostgresVersionUncertain,
				)
			}
			assertWithdrawalCondition(
				t,
				&server,
				v1.ConditionReady,
				metav1.ConditionFalse,
				v1.ReasonPostgresVersionUncertain,
			)
		})
	}
}

// TestRecoveryCAQueuedRequest protects the recovered database after cleanup retires its recovery record.
func TestRecoveryCAQueuedRequest(t *testing.T) {
	t.Parallel()

	for _, change := range []string{"missing", "new UID"} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			active := attempt.active
			server := attempt.state.DatabaseServer
			key := client.ObjectKeyFromObject(server)
			clusterKey := client.ObjectKeyFromObject(active)
			live := versionClient(
				t,
				server,
				active,
				attempt.previous,
				attempt.contract,
				attempt.secret,
				attempt.ca,
				attempt.leaf,
			)
			c := interceptor.NewClient(live, interceptor.Funcs{
				Delete: func(ctx context.Context, live client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
					if err := live.Delete(ctx, obj, opts...); err != nil {
						return err
					}
					if obj.GetUID() == attempt.previous.UID {
						require.NoError(t, live.Delete(ctx, active))
						if change == "new UID" {
							copy := active.DeepCopy()
							copy.ResourceVersion, copy.UID = "", "copy"
							require.NoError(t, live.Create(ctx, copy))
						}
					}
					return nil
				},
			})

			for range 2 {
				_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
				require.NoError(t, err)
				require.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &cnpgv1.Cluster{})))
				var current cnpgv1.Cluster
				err = c.Get(t.Context(), clusterKey, &current)
				if change == "new UID" {
					require.NoError(t, err)
					assert.Equal(t, "copy", string(current.UID))
					assert.Empty(t, current.Annotations)
				} else {
					assert.True(t, apierrors.IsNotFound(err))
				}
				var updated v1.DatabaseServer
				require.NoError(t, c.Get(t.Context(), key, &updated))
				saved, err := components.ReadServer(&updated)
				require.NoError(t, err)
				assert.Equal(t, active.UID, saved.ClusterUID)
				assertWithdrawalCondition(
					t,
					&updated,
					v1.ConditionReady,
					metav1.ConditionFalse,
					v1.ReasonPostgresVersionUncertain,
				)
			}
		})
	}
}

// TestVersionOwnershipBeforeStartup protects the endpoint before PostgreSQL reports a system identifier.
func TestVersionOwnershipBeforeStartup(t *testing.T) {
	t.Parallel()

	for _, publication := range []string{"new", "existing"} {
		t.Run(publication, func(t *testing.T) {
			t.Parallel()

			server := versionServer()
			server.Status.InitialVersion = "17"
			state := &components.Server{DatabaseServer: server, Cluster: server.Name}
			cluster := &cnpgv1.Cluster{
				ObjectMeta: ownedClusterMeta(server),
				Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17", Instances: 1},
			}
			cluster.UID = "starting"
			ca, leaf, ref := recoveryCertificates(t, server, cluster)
			contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
			contract.UID = "published"
			contract.Spec.Host = components.ReadWriteHost(state)
			secret := recoveryTestSecret(contract)
			secret.Name = components.SuperuserSecretName(state)
			contract.Spec.AdminCredentialsSecretRef.Name = secret.Name
			contract.Spec.CASecretRef = ref
			objects := []client.Object{server, cluster, secret, ca, leaf}
			if publication == "existing" {
				objects = append(objects, contract)
			}
			c := versionClient(t, objects...)
			r := versionReconciler(c)
			var withdrawal map[string]any
			r.Client = interceptor.NewClient(c, interceptor.Funcs{
				Apply: func(ctx context.Context, live client.WithWatch, obj runtime.ApplyConfiguration, opts ...client.ApplyOption) error {
					data, err := json.Marshal(obj)
					require.NoError(t, err)
					require.NoError(t, json.Unmarshal(data, &withdrawal))
					return live.Apply(ctx, obj, opts...)
				},
			})
			key := client.ObjectKeyFromObject(server)
			conflict := apierrors.NewConflict(
				cnpgv1.SchemeGroupVersion.WithResource("clusters").
					GroupResource(),
				server.Name,
				errors.New("owner changed"),
			)
			r.componentClient = interceptor.NewClient(c, interceptor.Funcs{
				Patch: func(ctx context.Context, live client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
					_, publishing := obj.(*v1.DatabaseServerConfig)
					assert.False(t, publishing)
					if _, ok := obj.(*cnpgv1.Cluster); !ok {
						return live.Patch(ctx, obj, patch, opts...)
					}
					var claimed cnpgv1.Cluster
					require.NoError(t, live.Get(ctx, key, &claimed))
					claimed.OwnerReferences = foreignClusterMeta(server, "another-owner").OwnerReferences
					require.NoError(t, live.Update(ctx, &claimed))
					return conflict
				},
			})

			_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.ErrorIs(t, err, conflict)
			require.NoError(t, c.Get(t.Context(), key, server))
			assertWithdrawalCondition(
				t,
				server,
				v1.ConditionReady,
				metav1.ConditionFalse,
				v1.ReasonPostgresVersionUncertain,
			)
			var live v1.DatabaseServerConfig
			err = c.Get(t.Context(), key, &live)
			if publication == "existing" {
				require.NoError(t, err)
				// The fake client keeps the field on a null apply. The API server test checks the withdrawal.
				assert.Equal(t, "DatabaseServerConfig", withdrawal["kind"])
				assert.Equal(t, map[string]any{"caSecretRef": nil}, withdrawal["spec"])
				assertWithdrawalCondition(
					t,
					server,
					v1.ConditionContractReady,
					metav1.ConditionFalse,
					v1.ReasonMissingSecret,
				)
			} else {
				assert.True(t, apierrors.IsNotFound(err))
			}
			var claimed cnpgv1.Cluster
			require.NoError(t, c.Get(t.Context(), key, &claimed))
			assert.Equal(t, "another-owner", string(metav1.GetControllerOf(&claimed).UID))
			assert.Equal(t, "postgres:17", claimed.Spec.ImageName)
		})
	}
}

// TestVersionBlockedServiceAccount keeps independent maintenance running after the grace period expires.
func TestVersionBlockedServiceAccount(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion, server.Status.Version = "17", "17"
	server.Status.Conditions = []metav1.Condition{{
		Type: v1.ConditionClusterReady, Status: metav1.ConditionFalse, Reason: string(component.GuardBlocked),
		LastTransitionTime: metav1.NewTime(time.Now().Add(-time.Hour)),
	}}
	cluster := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17", Instances: 1},
		Status:     cnpgv1.ClusterStatus{SystemID: "original", PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17}},
	}
	cluster.UID = "source"
	state := &components.Server{DatabaseServer: server, Cluster: server.Name}
	ca, leaf, _ := recoveryCertificates(t, server, cluster)
	secret := recoveryTestSecret(&v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)})
	secret.Name = components.SuperuserSecretName(state)
	account := &corev1.ServiceAccount{ObjectMeta: foreignClusterMeta(server, "another-owner")}
	account.Name = components.ServiceAccountName(server)
	monitor := &monitoringv1.PodMonitor{ObjectMeta: ownedClusterMeta(server)}
	monitor.Name, monitor.UID = components.PodMonitorName(state), "monitor"
	monitor.Spec.Selector.MatchLabels = map[string]string{components.CNPGClusterNameLabel: cluster.Name}

	c := versionClient(t, server, cluster, account, monitor, ca, leaf, secret)
	r := versionReconciler(c)
	r.GracePeriods.Datastore = 30 * time.Minute
	key := client.ObjectKeyFromObject(server)
	_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), key, server))
	for _, kind := range []string{v1.ConditionClusterReady, v1.ConditionReady} {
		assertWithdrawalCondition(t, server, kind, metav1.ConditionFalse, string(component.Down))
	}
	assert.True(
		t,
		apierrors.IsNotFound(c.Get(t.Context(), client.ObjectKeyFromObject(monitor), &monitoringv1.PodMonitor{})),
	)
}

// TestRecoveryCARestoreContract waits for the verified original before replacing a lost contract.
func TestRecoveryCARestoreContract(t *testing.T) {
	t.Parallel()

	for _, change := range []string{"credentials", "failover", "changed UID", "changed data", "changed owner"} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, previous := attempt.state, attempt.previous
			state.Recovery.CompletedAt, state.Recovery.Result = nil, ""
			attempt.active.Status.Phase = cnpgv1.PhaseUnrecoverable
			require.NoError(t, state.WriteStatus())
			ca, leaf, _ := recoveryCertificates(t, state.DatabaseServer, previous)
			secret := attempt.secret.DeepCopy()
			secret.Name = previous.Name + "-superuser"
			switch change {
			case "credentials":
				delete(secret.Data, "password")
			case "failover":
				previous.Status.Phase = cnpgv1.PhaseFailOver
			case "changed UID":
				previous.UID = "other"
			case "changed data":
				previous.Status.PGDataImageInfo.MajorVersion = 18
			case "changed owner":
				previous.OwnerReferences = foreignClusterMeta(state.DatabaseServer, "stranger").OwnerReferences
			}

			c := versionClient(t, state.DatabaseServer, previous, attempt.active, secret, ca, leaf)
			key := client.ObjectKeyFromObject(state.DatabaseServer)
			result, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			assert.Positive(t, result.RequeueAfter)
			assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &v1.DatabaseServerConfig{})))
			var server v1.DatabaseServer
			require.NoError(t, c.Get(t.Context(), key, &server))
			saved, err := components.ReadServer(&server)
			require.NoError(t, err)
			assert.Equal(t, attempt.active.Name, saved.Cluster)
			assert.Nil(t, saved.Recovery.CompletedAt)
			assert.True(t, meta.IsStatusConditionFalse(server.Status.Conditions, v1.ConditionContractReady))
			var live cnpgv1.Cluster
			require.NoError(t, c.Get(t.Context(), key, &live))
			assert.Equal(t, previous.UID, live.UID)
			assert.Equal(t, previous.OwnerReferences, live.OwnerReferences)
			assert.Nil(t, live.DeletionTimestamp)
		})
	}
}

// TestVersionMissingPublishedSource protects a database while a rename holds the old contract.
func TestVersionMissingPublishedSource(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion, server.Status.Version = "17", "17"
	server.Spec.DatabaseServerConfig = "renamed"
	state := &components.Server{DatabaseServer: server, Cluster: server.Name, SystemIdentifier: "first"}
	require.NoError(t, state.WriteStatus())
	retained := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	retained.Spec.Host = components.ReadWriteHost(state)
	c := versionClient(t, server, retained)
	key := client.ObjectKeyFromObject(server)
	_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &cnpgv1.Cluster{})))
	require.NoError(t, c.Get(t.Context(), key, retained))
	assert.Equal(t, components.ReadWriteHost(state), retained.Spec.Host)
}

// TestVersionConflictWithHeldCA blocks trust when the confirmed major survived only in the annotation.
func TestVersionConflictWithHeldCA(t *testing.T) {
	t.Parallel()

	server := versionServer()
	server.Status.InitialVersion = "17"
	state := &components.Server{DatabaseServer: server, Cluster: server.Name, SystemIdentifier: "first"}
	require.NoError(t, state.WriteStatus())
	cluster := &cnpgv1.Cluster{
		ObjectMeta: ownedClusterMeta(server),
		Spec:       cnpgv1.ClusterSpec{ImageName: "postgres:17"},
		Status: cnpgv1.ClusterStatus{
			SystemID:        state.SystemIdentifier,
			PGDataImageInfo: &cnpgv1.ImageInfo{MajorVersion: 17},
		},
	}
	cluster.Annotations = map[string]string{components.ConfirmedVersionAnnotation: "18"}
	ca, leaf, _ := recoveryCertificates(t, server, cluster)
	contract := &v1.DatabaseServerConfig{ObjectMeta: ownedClusterMeta(server)}
	secret := recoveryTestSecret(contract)
	secret.Name = components.SuperuserSecretName(state)
	contract.Spec.Host = components.ReadWriteHost(state)
	contract.Spec.AdminCredentialsSecretRef.Name = secret.Name
	c := versionClient(t, server, cluster, contract, ca, leaf, secret)
	key := client.ObjectKeyFromObject(server)
	_, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	require.NoError(t, c.Get(t.Context(), key, server))
	assert.Empty(t, server.Status.Version)
	assertWithdrawalCondition(t, server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonPostgresVersionUncertain)
	assertWithdrawalCondition(
		t,
		server,
		v1.ConditionContractReady,
		metav1.ConditionFalse,
		v1.ReasonPostgresVersionUncertain,
	)
	require.NoError(t, c.Get(t.Context(), key, contract))
	assert.Nil(t, contract.Spec.CASecretRef)
}

// TestRecoveryCAOriginalRotation keeps the original trusted until the replacement can take over.
func TestRecoveryCAOriginalRotation(t *testing.T) {
	t.Parallel()

	for _, change := range []string{"failover", "major conflict"} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			attempt := afterDeleteConflict(t, false)
			state, previous, contract := attempt.state, attempt.previous, attempt.contract
			state.Recovery.CompletedAt, state.Recovery.Result = nil, ""
			state.ClusterUID = attempt.active.UID
			require.NoError(t, state.WriteStatus())
			if change == "failover" {
				attempt.active.Status.Phase = cnpgv1.PhaseFailOver
			} else {
				attempt.active.Status.PGDataImageInfo.MajorVersion = 18
			}

			original := &components.Server{DatabaseServer: state.DatabaseServer, Cluster: previous.Name}
			ca, leaf, ref := recoveryCertificates(t, state.DatabaseServer, previous)
			secret := attempt.secret.DeepCopy()
			secret.Name = components.SuperuserSecretName(original)
			contract.Spec.Host = components.ReadWriteHost(original)
			contract.Spec.AdminCredentialsSecretRef.Name = secret.Name
			contract.Spec.CASecretRef = &v1.LocalSecretKeyRef{Name: "retired", Key: components.CAKey}
			contract.Spec.PITR.LastRecovery = nil
			contract.Spec.Recovery = new(recordedRequest(state.Recovery))
			recordRecoveryProbe(contract, previous.Status.SystemID)
			c := versionClient(
				t, state.DatabaseServer, previous, attempt.active, contract, secret, ca, leaf,
				attempt.secret, attempt.ca, attempt.leaf,
			)
			key := client.ObjectKeyFromObject(state.DatabaseServer)
			r := versionReconciler(c)
			// The fake client drops fields owned by other managers. Check the exact fields sent to the API.
			var rotation map[string]any
			r.Client = interceptor.NewClient(c, interceptor.Funcs{
				Apply: func(_ context.Context, _ client.WithWatch, obj runtime.ApplyConfiguration, _ ...client.ApplyOption) error {
					data, err := json.Marshal(obj)
					require.NoError(t, err)
					return json.Unmarshal(data, &rotation)
				},
			})
			result, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			assert.Positive(t, result.RequeueAfter)
			assert.Equal(t, "DatabaseServerConfig", rotation["kind"])
			assert.Equal(
				t,
				map[string]any{"caSecretRef": map[string]any{"name": ref.Name, "key": ref.Key}},
				rotation["spec"],
			)
			var server v1.DatabaseServer
			require.NoError(t, c.Get(t.Context(), key, &server))
			saved, err := components.ReadServer(&server)
			require.NoError(t, err)
			assert.Equal(t, state.ClusterUID, saved.ClusterUID)
			assert.Equal(t, state.SystemIdentifier, saved.SystemIdentifier)
			assert.True(t, meta.IsStatusConditionFalse(server.Status.Conditions, v1.ConditionReady))
			require.NoError(t, c.Get(t.Context(), key, &cnpgv1.Cluster{}))
		})
	}
}

// TestRecoveryCAForeignTarget stops backups and monitoring even when the server cannot return to its original cluster.
func TestRecoveryCAForeignTarget(t *testing.T) {
	t.Parallel()

	attempt := afterDeleteConflict(t, false)
	state, contract, active := attempt.state, attempt.contract, attempt.active
	state.Recovery.CompletedAt, state.Recovery.Result = nil, ""
	state.ClusterUID = active.UID
	require.NoError(t, state.WriteStatus())
	contract.Spec.PITR.LastRecovery = nil
	contract.Spec.Recovery = new(recordedRequest(state.Recovery))
	contract.Spec.CASecretRef = nil
	active.OwnerReferences = foreignClusterMeta(state.DatabaseServer, "stranger").OwnerReferences

	schedule := &cnpgv1.ScheduledBackup{ObjectMeta: ownedClusterMeta(state.DatabaseServer)}
	schedule.Name, schedule.UID = state.Cluster, "schedule"
	schedule.Spec.Cluster.Name = state.Cluster
	monitor := &monitoringv1.PodMonitor{ObjectMeta: ownedClusterMeta(state.DatabaseServer)}
	monitor.Name, monitor.UID = components.PodMonitorName(state), "monitor"
	monitor.Spec.Selector.MatchLabels = map[string]string{components.CNPGClusterNameLabel: state.Cluster}
	c := versionClient(t, state.DatabaseServer, active, contract, schedule, monitor)
	key := client.ObjectKeyFromObject(state.DatabaseServer)
	failure := errors.New("schedule delete failed")
	r := versionReconciler(interceptor.NewClient(c, interceptor.Funcs{
		Delete: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
			if _, ok := obj.(*cnpgv1.ScheduledBackup); ok {
				return failure
			}
			return c.Delete(ctx, obj, opts...)
		},
	}))

	_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	assert.ErrorIs(t, err, failure)
	var server v1.DatabaseServer
	require.NoError(t, c.Get(t.Context(), key, &server))
	assert.True(t, meta.IsStatusConditionFalse(server.Status.Conditions, v1.ConditionReady))
	assert.True(
		t,
		apierrors.IsNotFound(c.Get(t.Context(), client.ObjectKeyFromObject(monitor), &monitoringv1.PodMonitor{})),
	)

	result, err := versionReconciler(c).Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	assert.Positive(t, result.RequeueAfter)
	assert.True(
		t,
		apierrors.IsNotFound(c.Get(t.Context(), client.ObjectKeyFromObject(schedule), &cnpgv1.ScheduledBackup{})),
	)
	assert.True(t, apierrors.IsNotFound(c.Get(t.Context(), key, &cnpgv1.Cluster{})))
	var foreign cnpgv1.Cluster
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(active), &foreign))
	assert.Equal(t, active.ResourceVersion, foreign.ResourceVersion)
	var held v1.DatabaseServerConfig
	require.NoError(t, c.Get(t.Context(), key, &held))
	assert.Nil(t, held.Spec.CASecretRef)
	assert.Equal(t, contract.Spec.Recovery, held.Spec.Recovery)
	require.NoError(t, c.Get(t.Context(), key, &server))
	saved, err := components.ReadServer(&server)
	require.NoError(t, err)
	assert.Nil(t, saved.Recovery.CompletedAt)
	assert.True(t, meta.IsStatusConditionFalse(server.Status.Conditions, v1.ConditionReady))
}
