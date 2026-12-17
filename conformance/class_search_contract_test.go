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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// servedSearchContract returns a SearchServer, the SearchConfig that a class
// controller publishes for it as the guide asks, and its Secret.
func servedSearchContract() (*v1.SearchServer, *v1.SearchConfig, *corev1.Secret) {
	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Namespace: "orders", Name: "orders-es", UID: "server-uid"},
		Spec:       v1.SearchServerSpec{Engine: v1.SearchEngineElasticsearch, SearchConfig: "orders-es"},
	}
	contract := &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "orders",
			Name:      "orders-es",
			OwnerReferences: []metav1.OwnerReference{
				*metav1.NewControllerRef(server, v1.GroupVersion.WithKind("SearchServer")),
			},
		},
		Spec: v1.SearchConfigSpec{
			Engine:               v1.SearchEngineElasticsearch,
			Endpoint:             "https://orders-es.example.com:9200",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{Name: "orders-es-user"},
		},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "orders", Name: "orders-es-user"},
		Data:       map[string][]byte{"username": []byte("elastic"), "password": []byte("secret")},
	}

	return server, contract, secret
}

func TestSearchContractProblemsAcceptsTheContractOfTheGuide(t *testing.T) {
	server, contract, secret := servedSearchContract()

	assert.Empty(t, searchContractProblems(server, contract, secret))
}

func TestSearchContractProblemsReportsEachBrokenRule(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(contract *v1.SearchConfig, secret **corev1.Secret)
		want   string
	}{
		{
			"no owner",
			func(contract *v1.SearchConfig, _ **corev1.Secret) { contract.OwnerReferences = nil },
			"has no controller owner reference",
		},
		{
			"another engine",
			func(contract *v1.SearchConfig, _ **corev1.Secret) { contract.Spec.Engine = "opensearch" },
			`engine is "opensearch", and the server has engine "elasticsearch"`,
		},
		{
			"an empty endpoint",
			func(contract *v1.SearchConfig, _ **corev1.Secret) { contract.Spec.Endpoint = "" },
			"endpoint is empty",
		},
		{
			"no Secret",
			func(_ *v1.SearchConfig, secret **corev1.Secret) { *secret = nil },
			"the Secret orders-es-user of credentialsSecretRef does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, contract, secret := servedSearchContract()
			tt.mutate(contract, &secret)

			got := searchContractProblems(server, contract, secret)

			if assert.Len(t, got, 1) {
				assert.Contains(t, got[0], tt.want)
			}
		})
	}
}

func TestSearchReachableNeedsOnlyReadyForTheGeneration(t *testing.T) {
	contract := &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Generation: 3},
		Status: v1.SearchConfigStatus{Conditions: []metav1.Condition{{
			Type:               v1.ConditionReady,
			Status:             metav1.ConditionTrue,
			Reason:             v1.ReasonHealthy,
			ObservedGeneration: 3,
		}}},
	}

	assert.NoError(t, searchReachable(contract))
	assert.EqualError(t, searchReachable(&v1.SearchConfig{}), "the contract has no Ready condition")
}

func TestRepositoryNameJoinsTheNamespaceAndTheName(t *testing.T) {
	server := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Namespace: "orders", Name: "orders-es"}}

	assert.Equal(t, "orders.orders-es", repositoryName(server))
}

func TestRepositorySkipNamesWhyTheCheckDoesNotRun(t *testing.T) {
	backup := &v1.ServerBackupStorage{ObjectStorageRef: "bucket"}

	assert.Equal(t, "the template sets no backupStorage", repositorySkip(nil, serverFacts{}))
	assert.Equal(
		t,
		"the class lists backupStorage in status.ignoredFields",
		repositorySkip(backup, serverFacts{IgnoredFields: []string{"size.instanceClass", "backupStorage"}}),
	)
	assert.Empty(t, repositorySkip(backup, serverFacts{IgnoredFields: []string{"size.instanceClass"}}))
}

// registeredRepository returns a SearchServer and its SearchConfig that name
// the repository of the server, with SnapshotRepositoryReady=True for the
// generation of the contract.
func registeredRepository() (*v1.SearchServer, *v1.SearchConfig) {
	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Namespace: "orders", Name: "orders-es"},
		Status:     v1.SearchServerStatus{SnapshotRepository: "orders.orders-es"},
	}
	contract := &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "orders", Name: "orders-es", Generation: 2},
		Spec:       v1.SearchConfigSpec{SnapshotRepository: "orders.orders-es"},
		Status: v1.SearchConfigStatus{Conditions: []metav1.Condition{{
			Type:               v1.ConditionSnapshotRepositoryReady,
			Status:             metav1.ConditionTrue,
			Reason:             v1.ReasonSnapshotRepositoryRegistered,
			ObservedGeneration: 2,
		}}},
	}

	return server, contract
}

func TestRepositoryProblemsAcceptsARegisteredRepository(t *testing.T) {
	server, contract := registeredRepository()

	assert.Nil(t, repositoryProblems(server, contract))
}

func TestRepositoryProblemsReportsEachBrokenRule(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(server *v1.SearchServer, contract *v1.SearchConfig)
		want   string
	}{
		{
			"an empty status.snapshotRepository",
			func(server *v1.SearchServer, _ *v1.SearchConfig) { server.Status.SnapshotRepository = "" },
			`status.snapshotRepository is "", and the repository of the server is "orders.orders-es"`,
		},
		{
			"a contract that names the repository without the namespace",
			func(_ *v1.SearchServer, contract *v1.SearchConfig) { contract.Spec.SnapshotRepository = "orders-es" },
			`spec.snapshotRepository of the SearchConfig orders/orders-es is "orders-es", and the repository ` +
				`of the server is "orders.orders-es"`,
		},
		{
			"no condition",
			func(_ *v1.SearchServer, contract *v1.SearchConfig) { contract.Status.Conditions = nil },
			"the SearchConfig orders/orders-es has no SnapshotRepositoryReady condition",
		},
		{
			"a missing repository",
			func(_ *v1.SearchServer, contract *v1.SearchConfig) {
				contract.Status.Conditions[0].Status = metav1.ConditionFalse
				contract.Status.Conditions[0].Reason = v1.ReasonSnapshotRepositoryMissing
				contract.Status.Conditions[0].Message = "the engine has no repository orders.orders-es"
			},
			"the SearchConfig orders/orders-es has SnapshotRepositoryReady=False with the reason Missing: " +
				"the engine has no repository orders.orders-es",
		},
		{
			"a condition for an older generation",
			func(_ *v1.SearchServer, contract *v1.SearchConfig) {
				contract.Status.Conditions[0].ObservedGeneration = 1
			},
			"the SnapshotRepositoryReady condition of the SearchConfig orders/orders-es has observedGeneration 1, " +
				"and the contract has generation 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, contract := registeredRepository()
			tt.mutate(server, contract)

			assert.Equal(t, []string{tt.want}, repositoryProblems(server, contract))
		})
	}
}

// A Missing answer of the operator for the current generation of the contract
// ends the check at once. Any other answer that is not yet True keeps the
// wait, because a later probe of the operator can change it.
func TestRepositoryAnswerFailsAtOnceOnlyOnAMissingRepositoryOfTheCurrentGeneration(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(ready *metav1.Condition)
		want   string
		stops  bool
	}{
		{name: "registered, for the current generation", mutate: func(*metav1.Condition) {}},
		{
			name: "missing, for the current generation",
			mutate: func(ready *metav1.Condition) {
				ready.Status, ready.Reason = metav1.ConditionFalse, v1.ReasonSnapshotRepositoryMissing
			},
			want: "the engine has no snapshot repository orders.orders-es, so the controller published the " +
				"name before the repository existed, or never registered it",
			stops: true,
		},
		{
			name: "missing, for an older generation",
			mutate: func(ready *metav1.Condition) {
				ready.Status, ready.Reason = metav1.ConditionFalse, v1.ReasonSnapshotRepositoryMissing
				ready.ObservedGeneration = 1
			},
			want: "SnapshotRepositoryReady=False with the reason Missing",
		},
		{
			name: "not probed, for the current generation",
			mutate: func(ready *metav1.Condition) {
				ready.Status, ready.Reason = metav1.ConditionFalse, v1.ReasonSnapshotRepositoryNotProbed
			},
			want: "SnapshotRepositoryReady=False with the reason NotProbed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, contract := registeredRepository()
			tt.mutate(&contract.Status.Conditions[0])

			err := repositoryAnswer(server, contract)

			if tt.want == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.want)
			var stop *stopError
			assert.Equal(t, tt.stops, errors.As(err, &stop), "the error ends the wait")
		})
	}
}
