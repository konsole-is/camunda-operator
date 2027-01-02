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

package conformance

import (
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/util/cert"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// servedContract returns a server with pitr, its contract as the guide
// describes it, and the Secret of the contract, for the tests to break one
// field at a time.
func servedContract() (*v1.DatabaseServer, *v1.DatabaseServerConfig, *corev1.Secret) {
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Namespace: "orders", Name: "orders-pg", UID: "server-uid"},
		Spec: v1.DatabaseServerSpec{
			DatabaseServerConfig: "orders-pg",
			PITR:                 &v1.DatabaseServerPITR{RetentionDays: 7},
		},
	}
	contract := &v1.DatabaseServerConfig{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "orders",
			Name:      "orders-pg",
			OwnerReferences: []metav1.OwnerReference{{
				APIVersion: v1.GroupVersion.String(),
				Kind:       "DatabaseServer",
				Name:       "orders-pg",
				UID:        "server-uid",
				Controller: new(true),
			}},
		},
		Spec: v1.DatabaseServerConfigSpec{
			Engine:                    v1.DatabaseEnginePostgres,
			Host:                      "orders-pg.example.com",
			Port:                      5432,
			CASecretRef:               &v1.LocalSecretKeyRef{Name: "orders-ca", Key: "ca.crt"},
			AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{Name: "orders-pg-admin"},
			PITR: &v1.PITRCapability{
				Enabled:             true,
				RetentionPeriodDays: new(int32(7)),
				Recovery:            v1.RecoveryModeOperator,
			},
		},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "orders", Name: "orders-pg-admin"},
		Data:       map[string][]byte{"username": []byte("postgres"), "password": []byte("secret")},
	}

	return server, contract, secret
}

// TestClassContractRequiresPublicCA requires a separate Secret with only the public CA bundle.
func TestClassContractRequiresPublicCA(t *testing.T) {
	t.Parallel()

	server, contract, _ := servedContract()
	chain, key, err := cert.GenerateSelfSignedCertKey(contract.Spec.Host, nil, nil)
	require.NoError(t, err)
	_, ca := pem.Decode(chain)
	ref := contract.Spec.CASecretRef
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: ref.Name, Namespace: contract.Namespace},
		Data:       map[string][]byte{ref.Key: ca},
	}
	assert.NoError(t, checkPublicCA(ref, secret))
	terminating := secret.DeepCopy()
	terminating.DeletionTimestamp = new(metav1.Now())
	assert.ErrorContains(t, checkPublicCA(ref, terminating), ref.Name)
	contract.Spec.AdminCredentialsSecretRef = v1.LocalCredentialsSecretRef{
		Name: ref.Name, UsernameKey: ref.Key, PasswordKey: ref.Key,
	}
	assert.Contains(
		t, contractProblems(server, contract, secret),
		"caSecretRef and adminCredentialsSecretRef must name separate Secrets",
	)
	assert.ErrorContains(t, checkPublicCA(nil, secret), "caSecretRef")
	assert.ErrorContains(t, checkPublicCA(ref, nil), ref.Name)

	secret.Data["ca.key"] = key
	assert.ErrorContains(t, checkPublicCA(ref, secret), ref.Name)
	delete(secret.Data, "ca.key")
	secret.Data[ref.Key] = []byte("sensitive")
	err = checkPublicCA(ref, secret)
	require.ErrorContains(t, err, ref.Key)
	assert.NotContains(t, err.Error(), "sensitive")
	delete(secret.Data, ref.Key)
	assert.ErrorContains(t, checkPublicCA(ref, secret), ref.Key)
}

// TestContractProblemsAcceptsTheContractOfTheGuide checks the documented provider example.
func TestContractProblemsAcceptsTheContractOfTheGuide(t *testing.T) {
	server, contract, secret := servedContract()

	assert.Empty(t, contractProblems(server, contract, secret))
}

func TestContractProblemsReportsEachBrokenRule(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(server *v1.DatabaseServer, contract *v1.DatabaseServerConfig, secret *corev1.Secret)
		problem string
	}{
		{
			"no controller owner",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) { c.OwnerReferences = nil },
			"the DatabaseServerConfig orders/orders-pg has no controller owner reference",
		},
		{
			"an owner with another UID",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) {
				c.OwnerReferences[0].UID = "other-uid"
			},
			"the controller owner of the DatabaseServerConfig orders/orders-pg is the DatabaseServer orders-pg " +
				"with the UID other-uid, not the DatabaseServer orders/orders-pg with the UID server-uid",
		},
		{
			"another engine",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) { c.Spec.Engine = "mysql" },
			`engine is "mysql", not "postgres"`,
		},
		{
			"an empty host",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) { c.Spec.Host = "" },
			"host is empty",
		},
		{
			"port 0",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) { c.Spec.Port = 0 },
			"port 0 is not from 1 to 65535",
		},
		{
			"port 65536",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) { c.Spec.Port = 65536 },
			"port 65536 is not from 1 to 65535",
		},
		{
			"an empty password",
			func(_ *v1.DatabaseServer, _ *v1.DatabaseServerConfig, s *corev1.Secret) { s.Data["password"] = nil },
			"the Secret orders-pg-admin has no value under the key password",
		},
		{
			"an empty value under a named key",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) {
				c.Spec.AdminCredentialsSecretRef.UsernameKey = "user"
			},
			"the Secret orders-pg-admin has no value under the key user",
		},
		{
			"pitr.enabled false for a server with pitr",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) {
				c.Spec.PITR = &v1.PITRCapability{Recovery: v1.RecoveryModeExternal}
			},
			"pitr.enabled is false, and the server sets spec.pitr",
		},
		{
			"pitr.enabled true for a server without pitr",
			func(s *v1.DatabaseServer, _ *v1.DatabaseServerConfig, _ *corev1.Secret) { s.Spec.PITR = nil },
			"pitr.enabled is true, and the server sets no spec.pitr",
		},
		{
			"another retention",
			func(_ *v1.DatabaseServer, c *v1.DatabaseServerConfig, _ *corev1.Secret) {
				c.Spec.PITR.RetentionPeriodDays = new(int32(30))
			},
			"pitr.retentionPeriodDays is 30, and spec.pitr.retentionDays is 7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, contract, secret := servedContract()
			tt.mutate(server, contract, secret)

			assert.Equal(t, []string{tt.problem}, contractProblems(server, contract, secret))
		})
	}
}

func TestContractProblemsReportsAMissingSecret(t *testing.T) {
	server, contract, _ := servedContract()

	got := contractProblems(server, contract, nil)

	assert.Equal(t, []string{"the Secret orders-pg-admin of adminCredentialsSecretRef does not exist"}, got)
}

func TestReachableNeedsReadyForTheGenerationAndTheSameSystemIdentifier(t *testing.T) {
	contract := &v1.DatabaseServerConfig{
		ObjectMeta: metav1.ObjectMeta{Generation: 3},
		Status: v1.DatabaseServerConfigStatus{
			SystemIdentifier: "7302",
			Conditions: []metav1.Condition{{
				Type:               v1.ConditionReady,
				Status:             metav1.ConditionTrue,
				Reason:             v1.ReasonHealthy,
				ObservedGeneration: 3,
			}},
		},
	}

	assert.NoError(t, reachable(contract, ""))
	assert.NoError(t, reachable(contract, "7302"))
	assert.ErrorContains(t, reachable(contract, "6101"), "it was 6101 before")

	contract.Generation = 4
	assert.ErrorContains(t, reachable(contract, ""), "observedGeneration 3, and the contract has generation 4")

	contract.Generation = 3
	contract.Status.SystemIdentifier = ""
	assert.ErrorContains(t, reachable(contract, ""), "no status.systemIdentifier")
}
