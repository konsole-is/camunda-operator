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
	"errors"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The IDs of the contract checks, which check the DatabaseServerConfig that
// the controller publishes for a server.
const (
	// ClassContract checks the published DatabaseServerConfig.
	ClassContract CheckID = "CLASS-CONTRACT"
	// ClassContractReachable checks that the operator reaches the server
	// through the contract. It is skippable.
	ClassContractReachable CheckID = "CLASS-CONTRACT-REACHABLE"
	// ClassContractRename checks that the contract moves with
	// spec.databaseServerConfig.
	ClassContractRename CheckID = "CLASS-CONTRACT-RENAME"
)

// renamedSuffix ends the contract name that CLASS-CONTRACT-RENAME gives the
// server of the template.
const renamedSuffix = "-renamed"

// classContractChecks run after the status checks, in this order. The rename
// runs before the recovery checks, because a class keeps the contract that
// answered a recovery, and the recovery then runs on the renamed contract.
var classContractChecks = []classCheck{
	{
		Check: Check{
			ID: ClassContract,
			Description: "The DatabaseServerConfig of spec.databaseServerConfig has the server as controller owner, " +
				"engine postgres, a host, a port, and a Secret with the admin credentials. Its pitr matches " +
				"spec.pitr.",
		},
		run: checkClassContract,
	},
	{
		Check: Check{
			ID: ClassContractReachable,
			Description: "The operator reaches the server through the contract: the contract gets Ready=True for " +
				"its generation, and a status.systemIdentifier.",
			Skippable: true,
		},
		run: checkClassContractReachable,
	},
	{
		Check: Check{
			ID: ClassContractRename,
			Description: "After a change of spec.databaseServerConfig, the contract of the new name has the server " +
				"as controller owner. The contract of the old name is gone.",
		},
		run: checkClassContractRename,
	},
}

func checkClassContract(ctx context.Context, s *classSuite) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	what := fmt.Sprintf("the DatabaseServerConfig %s of %s", server.Spec.DatabaseServerConfig, describe(server))
	return waitFor(ctx, s.cfg.Timeouts.Status, what, func(ctx context.Context) error {
		server, err := s.server(ctx, server.Name)
		if err != nil {
			return err
		}

		contract, err := s.contract(ctx, server.Spec.DatabaseServerConfig)
		if err != nil {
			return err
		}

		var secret corev1.Secret
		key := client.ObjectKey{Namespace: contract.Namespace, Name: contract.Spec.AdminCredentialsSecretRef.Name}
		switch err := s.client.Get(ctx, key, &secret); {
		case apierrors.IsNotFound(err):
			return problemsError(contractProblems(server, contract, nil))
		case err != nil:
			return fmt.Errorf("getting the Secret %s: %w", key, err)
		}

		return problemsError(contractProblems(server, contract, &secret))
	})
}

// contractProblems lists where contract differs from what the guide asks of
// the contract of server. A nil secret is a Secret of
// adminCredentialsSecretRef that does not exist.
func contractProblems(server *v1.DatabaseServer, contract *v1.DatabaseServerConfig, secret *corev1.Secret) []string {
	var problems []string

	if err := ownedByServer(contract, server); err != nil {
		problems = append(problems, err.Error())
	}

	spec := contract.Spec
	if spec.Engine != v1.DatabaseEnginePostgres {
		problems = append(problems, fmt.Sprintf("engine is %q, not %q", spec.Engine, v1.DatabaseEnginePostgres))
	}

	if spec.Host == "" {
		problems = append(problems, "host is empty")
	}

	if spec.Port < 1 || spec.Port > 65535 {
		problems = append(problems, fmt.Sprintf("port %d is not from 1 to 65535", spec.Port))
	}

	ref := spec.AdminCredentialsSecretRef
	if secret == nil {
		problems = append(problems, fmt.Sprintf("the Secret %s of adminCredentialsSecretRef does not exist", ref.Name))
	} else {
		for _, key := range []string{keyOr(ref.UsernameKey, "username"), keyOr(ref.PasswordKey, "password")} {
			if len(secret.Data[key]) == 0 {
				problems = append(problems, fmt.Sprintf("the Secret %s has no value under the key %s", ref.Name, key))
			}
		}
	}

	return append(problems, pitrProblems(server.Spec.PITR, spec.PITR)...)
}

// keyOr returns key, or def when key is empty, as the API server defaults a
// key of adminCredentialsSecretRef.
func keyOr(key, def string) string {
	if key == "" {
		return def
	}

	return key
}

// pitrProblems lists where pitr of a contract differs from want, the
// spec.pitr of its server.
func pitrProblems(want *v1.DatabaseServerPITR, pitr *v1.PITRCapability) []string {
	enabled := pitr != nil && pitr.Enabled

	switch {
	case want == nil && enabled:
		return []string{"pitr.enabled is true, and the server sets no spec.pitr"}
	case want == nil:
		return nil
	case !enabled:
		return []string{"pitr.enabled is false, and the server sets spec.pitr"}
	case pitr.RetentionPeriodDays == nil:
		return []string{fmt.Sprintf(
			"pitr.retentionPeriodDays is unset, and spec.pitr.retentionDays is %d",
			want.RetentionDays,
		)}
	case *pitr.RetentionPeriodDays != want.RetentionDays:
		return []string{fmt.Sprintf(
			"pitr.retentionPeriodDays is %d, and spec.pitr.retentionDays is %d",
			*pitr.RetentionPeriodDays,
			want.RetentionDays,
		)}
	}

	return nil
}

func checkClassContractReachable[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	name := s.kind.serverFacts(server).Contract
	what := fmt.Sprintf("a reachable %s %s", s.kind.newContract().GetKind(), name)
	return waitFor(ctx, s.settings.Timeouts.Ready, what, func(ctx context.Context) error {
		contract, err := s.contract(ctx, name)
		if err != nil {
			return err
		}

		return s.kind.contractReachable(contract)
	})
}

// reachable says whether contract has Ready=True for its generation and a
// status.systemIdentifier. When identity is not empty, the identifier must
// be identity.
func reachable(contract *v1.DatabaseServerConfig, identity string) error {
	ready := meta.FindStatusCondition(contract.Status.Conditions, v1.ConditionReady)
	switch {
	case ready == nil:
		return errors.New("the contract has no Ready condition")
	case ready.Status != metav1.ConditionTrue:
		return fmt.Errorf("the contract has Ready=%s with the reason %s: %s", ready.Status, ready.Reason, ready.Message)
	case ready.ObservedGeneration != contract.Generation:
		return fmt.Errorf(
			"the Ready condition of the contract has observedGeneration %d, and the contract has generation %d",
			ready.ObservedGeneration,
			contract.Generation,
		)
	case contract.Status.SystemIdentifier == "":
		return errors.New("the contract has no status.systemIdentifier")
	case identity != "" && contract.Status.SystemIdentifier != identity:
		return fmt.Errorf(
			"status.systemIdentifier of the contract is %s, and it was %s before",
			contract.Status.SystemIdentifier,
			identity,
		)
	}

	return nil
}

func checkClassContractRename[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	patch, err := mergeFrom(server)
	if err != nil {
		return err
	}

	contractKind := s.kind.newContract().GetKind()
	old := s.kind.serverFacts(server).Contract
	renamed := old + renamedSuffix
	s.kind.setContractName(server, renamed)
	if err := s.client.Patch(ctx, server, patch); err != nil {
		return fmt.Errorf("changing %s of %s: %w", s.kind.contractField(), describe(server), err)
	}

	what := fmt.Sprintf("the %s %s of %s, and %s gone", contractKind, renamed, describe(server), old)
	return waitFor(ctx, s.settings.Timeouts.Status, what, func(ctx context.Context) error {
		var problems []string

		contract, err := s.contract(ctx, renamed)
		switch {
		case apierrors.IsNotFound(err):
			problems = append(problems, fmt.Sprintf("the %s %s does not exist", contractKind, renamed))
		case err != nil:
			return err
		default:
			if err := ownedByServer(contract, server); err != nil {
				problems = append(problems, err.Error())
			}
		}

		switch _, err := s.contract(ctx, old); {
		case err == nil:
			problems = append(problems, fmt.Sprintf("the %s %s still exists", contractKind, old))
		case !apierrors.IsNotFound(err):
			return err
		}

		return problemsError(problems)
	})
}
