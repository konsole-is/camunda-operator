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
	"context"
	"fmt"
	"slices"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func checkSearchClassContract(ctx context.Context, s *searchClassSuite) error {
	return checkContract(
		ctx,
		s,
		func(contract *v1.SearchConfig) string { return contract.Spec.CredentialsSecretRef.Name },
		searchContractProblems,
	)
}

// searchContractProblems lists where contract differs from what the guide
// asks of the contract of server. A nil secret is a Secret of
// credentialsSecretRef that does not exist.
func searchContractProblems(server *v1.SearchServer, contract *v1.SearchConfig, secret *corev1.Secret) []string {
	var problems []string

	if err := ownedByServer(contract, server); err != nil {
		problems = append(problems, err.Error())
	}

	spec := contract.Spec
	if spec.Engine != server.Spec.Engine {
		problems = append(problems, fmt.Sprintf(
			"engine is %q, and the server has engine %q",
			spec.Engine,
			server.Spec.Engine,
		))
	}

	if spec.Endpoint == "" {
		problems = append(problems, "endpoint is empty")
	}

	return append(problems, credentialsProblems(spec.CredentialsSecretRef, "credentialsSecretRef", secret)...)
}

// searchReachable says whether the operator reaches a search server through
// contract. A SearchConfig has no field like the systemIdentifier of a
// database, so Ready=True for its generation is all.
func searchReachable(contract *v1.SearchConfig) error {
	return contractReadyForGeneration(contract)
}

func checkSearchClassSnapshotRepository(ctx context.Context, s *searchClassSuite) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	if reason := repositorySkip(s.settings.BackupStorage, s.kind.serverFacts(server)); reason != "" {
		return SkipCheck(reason)
	}

	what := fmt.Sprintf("the snapshot repository %s of %s", repositoryName(server), describe(server))
	return waitFor(ctx, s.settings.Timeouts.Ready, what, func(ctx context.Context) error {
		server, err := s.server(ctx, server.Name)
		if err != nil {
			return err
		}

		contract, err := s.contract(ctx, server.Spec.SearchConfig)
		if err != nil {
			return err
		}

		return repositoryAnswer(server, contract)
	})
}

// repositoryAnswer returns nil when contract answers for a registered
// snapshot repository of server. The error of a Missing answer for the
// current generation of contract ends the wait, because the controller
// publishes the name only after it registered the repository. Each other
// error keeps the wait.
func repositoryAnswer(server *v1.SearchServer, contract *v1.SearchConfig) error {
	problems := repositoryProblems(server, contract)

	ready := meta.FindStatusCondition(contract.Status.Conditions, v1.ConditionSnapshotRepositoryReady)
	if ready == nil || ready.Reason != v1.ReasonSnapshotRepositoryMissing ||
		ready.ObservedGeneration != contract.Generation {
		return problemsError(problems)
	}

	return stopWaiting(problemsError(append(problems, fmt.Sprintf(
		"the engine has no snapshot repository %s, so the controller published the name before the repository "+
			"existed, or never registered it",
		contract.Spec.SnapshotRepository,
	))))
}

// repositoryName returns the name of the snapshot repository of server,
// <namespace>.<name>. It follows the rule of snapshotrepository.RepositoryName
// of the operator, which this module cannot import.
func repositoryName(server metav1.Object) string {
	return server.GetNamespace() + "." + server.GetName()
}

// repositorySkip returns why SEARCH-CLASS-SNAPSHOT-REPOSITORY does not run
// for a server of the template with backup and the facts facts, or an empty
// string when it runs.
func repositorySkip(backup *v1.ServerBackupStorage, facts serverFacts) string {
	switch {
	case backup == nil:
		return "the template sets no backupStorage"
	case slices.Contains(facts.IgnoredFields, "backupStorage"):
		return "the class lists backupStorage in status.ignoredFields"
	}

	return ""
}

// repositoryProblems lists where server and its contract differ from a
// registered snapshot repository of server.
func repositoryProblems(server *v1.SearchServer, contract *v1.SearchConfig) []string {
	var problems []string
	want := repositoryName(server)

	if got := server.Status.SnapshotRepository; got != want {
		problems = append(problems, fmt.Sprintf(
			"status.snapshotRepository is %q, and the repository of the server is %q",
			got,
			want,
		))
	}

	if got := contract.Spec.SnapshotRepository; got != want {
		problems = append(problems, fmt.Sprintf(
			"spec.snapshotRepository of %s is %q, and the repository of the server is %q",
			describe(contract),
			got,
			want,
		))
	}

	ready := meta.FindStatusCondition(contract.Status.Conditions, v1.ConditionSnapshotRepositoryReady)
	switch {
	case ready == nil:
		problems = append(problems, describe(contract)+" has no SnapshotRepositoryReady condition")
	case ready.Status != metav1.ConditionTrue:
		problems = append(problems, fmt.Sprintf(
			"%s has SnapshotRepositoryReady=%s with the reason %s: %s",
			describe(contract),
			ready.Status,
			ready.Reason,
			ready.Message,
		))
	case ready.ObservedGeneration != contract.Generation:
		problems = append(problems, fmt.Sprintf(
			"the SnapshotRepositoryReady condition of %s has observedGeneration %d, and the contract has generation %d",
			describe(contract),
			ready.ObservedGeneration,
			contract.Generation,
		))
	}

	return problems
}
