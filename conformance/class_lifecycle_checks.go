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

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The IDs of the lifecycle checks, which change and delete the objects of
// the run.
const (
	// ClassSuspend checks a suspend and a resume of the server.
	ClassSuspend CheckID = "CLASS-SUSPEND"
	// ClassFinalizer checks that a class stays while a server names it.
	ClassFinalizer CheckID = "CLASS-FINALIZER"
	// ClassDelete checks the deletion of the server.
	ClassDelete CheckID = "CLASS-DELETE"
)

// reasonSuspended is the Ready reason of a suspended server.
const reasonSuspended = "Suspended"

// classLifecycleChecks run last, in this order.
var classLifecycleChecks = []classCheck{
	{
		Check: Check{
			ID: ClassSuspend,
			Description: "With spec.suspend true, the server gets Ready=True with the reason Suspended and keeps its " +
				"contract. With spec.suspend false again, it gets Ready=True with another reason.",
		},
		run: checkClassSuspend,
	},
	{
		Check: Check{
			ID: ClassFinalizer,
			Description: "A deleted class that a server names stays for the quiet window. It is gone after the " +
				"server is gone.",
		},
		run: checkClassFinalizer,
	},
	{
		Check: Check{
			ID: ClassDelete,
			Description: "After the server is deleted, the server and its contract are gone, and no Secret or " +
				"DatabaseServerConfig has an owner reference to it.",
		},
		run: checkClassDelete,
	},
}

func checkClassSuspend[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	if err := s.setSuspend(ctx, server, true); err != nil {
		return err
	}

	what := fmt.Sprintf("Ready=True with the reason %s for its generation on %s", reasonSuspended, describe(server))
	err = waitFor(ctx, s.settings.Timeouts.Suspend, what, func(ctx context.Context) error {
		server, err := s.server(ctx, server.GetName())
		if err != nil {
			return err
		}

		if err := suspendProblem(server, true); err != nil {
			return err
		}

		contract := s.kind.serverFacts(server).Contract
		switch _, err := s.contract(ctx, contract); {
		case apierrors.IsNotFound(err):
			return fmt.Errorf(
				"the %s %s is gone while the server is suspended",
				s.kind.newContract().GetKind(),
				contract,
			)
		case err != nil:
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := s.setSuspend(ctx, server, false); err != nil {
		return err
	}

	what = fmt.Sprintf("Ready=True for its generation on %s after the resume", describe(server))
	return waitFor(ctx, s.settings.Timeouts.Suspend, what, func(ctx context.Context) error {
		server, err := s.server(ctx, server.GetName())
		if err != nil {
			return err
		}

		return suspendProblem(server, false)
	})
}

// setSuspend sets spec.suspend of server to suspend with a merge patch, and
// updates server to the result.
func (s *serverClassSuite[Cfg, S, C, K]) setSuspend(ctx context.Context, server S, suspend bool) error {
	patch, err := mergeFrom(server)
	if err != nil {
		return err
	}

	s.kind.setSuspend(server, suspend)
	if err := s.client.Patch(ctx, server, patch); err != nil {
		return fmt.Errorf("setting spec.suspend of %s to %t: %w", describe(server), suspend, err)
	}

	return nil
}

// suspendProblem says whether server has Ready=True for its generation, with
// the reason Suspended when suspended is true, and with another reason when
// it is false.
func suspendProblem[S statusObject](server S, suspended bool) error {
	if err := readyForGeneration(server); err != nil {
		return err
	}

	reason := meta.FindStatusCondition(*server.GetStatusConditions(), v1.ConditionReady).Reason
	switch {
	case suspended && reason != reasonSuspended:
		return fmt.Errorf("the Ready condition has the reason %s, not %s", reason, reasonSuspended)
	case !suspended && reason == reasonSuspended:
		return fmt.Errorf("the Ready condition still has the reason %s", reasonSuspended)
	}

	return nil
}

func checkClassFinalizer[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	o, err := s.objects(ctx)
	if err != nil {
		return err
	}

	if err := o.need(o.copy, o.settingsServer); err != nil {
		return err
	}

	// A controller that has not seen the class and its server yet has had
	// no chance to keep the class.
	what := fmt.Sprintf("a status on %s and on %s", describe(o.copy), describe(o.settingsServer))
	err = waitFor(ctx, s.settings.Timeouts.Status, what, func(ctx context.Context) error {
		class, err := s.class(ctx, o.copy.GetName())
		if err != nil {
			return err
		}
		accepted := meta.FindStatusCondition(*class.GetStatusConditions(), v1.ConditionAccepted)
		if accepted == nil || accepted.ObservedGeneration != class.GetGeneration() {
			return errors.New("the class has no Accepted condition for its generation")
		}

		server, err := s.server(ctx, o.settingsServer.GetName())
		if err != nil {
			return err
		}
		if meta.FindStatusCondition(*server.GetStatusConditions(), v1.ConditionReady) == nil {
			return errors.New("the server has no Ready condition")
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := s.deleteExact(ctx, o.copy); err != nil {
		return err
	}

	what = fmt.Sprintf("%s to stay while %s names it", describe(o.copy), describe(o.settingsServer))
	err = holdFor(ctx, s.settings.Timeouts.Quiet, what, func(ctx context.Context) error {
		gone, err := s.gone(ctx, o.copy)
		if err != nil {
			return err
		}
		if gone {
			return errors.New("the class is gone")
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := s.deleteExact(ctx, o.settingsServer); err != nil {
		return err
	}

	what = fmt.Sprintf("%s to be gone after %s", describe(o.copy), describe(o.settingsServer))
	return waitFor(ctx, s.settings.Timeouts.Deletion, what, func(ctx context.Context) error {
		// The class is read first: a server that exists after the class is
		// gone also existed when the class went.
		classGone, err := s.gone(ctx, o.copy)
		if err != nil {
			return err
		}

		serverGone, err := s.gone(ctx, o.settingsServer)
		if err != nil {
			return err
		}

		switch {
		case classGone && !serverGone:
			return stopWaiting(errors.New("the class is gone while the server still exists"))
		case !serverGone:
			return errors.New("the server still exists")
		case !classGone:
			return errors.New("the class still exists")
		}

		return nil
	})
}

func checkClassDelete[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	o, err := s.objects(ctx)
	if err != nil {
		return err
	}

	if err := o.need(o.server); err != nil {
		return err
	}

	server, err := s.server(ctx, o.server.GetName())
	if err != nil {
		return err
	}

	if err := s.deleteExact(ctx, server); err != nil {
		return err
	}

	contractKind := s.kind.newContract().GetKind()
	what := fmt.Sprintf("%s and its objects to be gone", describe(server))
	return waitFor(ctx, s.settings.Timeouts.Deletion, what, func(ctx context.Context) error {
		var problems []string

		gone, err := s.gone(ctx, server)
		if err != nil {
			return err
		}
		if !gone {
			problems = append(problems, describe(server)+" still exists")
		}

		contract := s.kind.serverFacts(server).Contract
		switch _, err := s.contract(ctx, contract); {
		case err == nil:
			problems = append(problems, fmt.Sprintf("the %s %s still exists", contractKind, contract))
		case !apierrors.IsNotFound(err):
			return err
		}

		owned, err := s.ownedObjects(ctx, map[types.UID]bool{server.GetUID(): true})
		if err != nil {
			return err
		}
		for _, obj := range owned {
			if _, isContract := obj.(K); isContract && obj.GetName() == contract {
				continue
			}
			problems = append(problems, describe(obj)+" still has an owner reference to the server")
		}

		return problemsError(problems)
	})
}
