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
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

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

	problems = append(
		problems,
		credentialsProblems(spec.AdminCredentialsSecretRef, "adminCredentialsSecretRef", secret)...,
	)

	return append(problems, pitrProblems(server.Spec.PITR, spec.PITR)...)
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

// reachable says whether contract has Ready=True for its generation and a
// status.systemIdentifier. When identity is not empty, the identifier must
// be identity.
func reachable(contract *v1.DatabaseServerConfig, identity string) error {
	if err := contractReadyForGeneration(contract); err != nil {
		return err
	}

	switch {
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
