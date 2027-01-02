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

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// renamedSuffix ends the contract name that CLASS-CONTRACT-RENAME gives the
// server of the template.
const renamedSuffix = "-renamed"

// checkContract waits for Ready on the server of the template, then waits
// within the Status timeout until problems names no problem of its contract.
// secretOf names the credentials Secret of a contract. problems gets a nil
// Secret when that Secret does not exist.
func checkContract[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
	secretOf func(contract K) string,
	problems func(server S, contract K, secret *corev1.Secret) []string,
	checks ...func(context.Context, K) error,
) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	what := fmt.Sprintf(
		"the %s %s of %s",
		s.kind.newContract().GetKind(),
		s.kind.serverFacts(server).Contract,
		describe(server),
	)
	return waitFor(ctx, s.settings.Timeouts.Status, what, func(ctx context.Context) error {
		server, err := s.server(ctx, server.GetName())
		if err != nil {
			return err
		}

		contract, err := s.contract(ctx, s.kind.serverFacts(server).Contract)
		if err != nil {
			return err
		}

		var secret corev1.Secret
		key := client.ObjectKey{Namespace: contract.GetNamespace(), Name: secretOf(contract)}
		switch err := s.client.Get(ctx, key, &secret); {
		case apierrors.IsNotFound(err):
			return problemsError(problems(server, contract, nil))
		case err != nil:
			return fmt.Errorf("getting the Secret %s: %w", key, err)
		}

		if err := problemsError(problems(server, contract, &secret)); err != nil {
			return err
		}
		for _, check := range checks {
			if err := check(ctx, contract); err != nil {
				return err
			}
		}

		return nil
	})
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
