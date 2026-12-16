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
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The IDs of the status checks, which check the status that the controller
// writes on classes and servers.
const (
	// ClassAccepted checks Accepted on the class and on a copy without its
	// settings.
	ClassAccepted CheckID = "CLASS-ACCEPTED"
	// ClassServerReady checks the status of the server of the template.
	ClassServerReady CheckID = "CLASS-SERVER-READY"
	// ClassSizeForm checks the refusal of a server without the size form of
	// the class. It is skippable.
	ClassSizeForm CheckID = "CLASS-SIZE-FORM"
	// ClassSettingsMissing checks the refusal of a server whose class
	// settings do not resolve. It is skippable.
	ClassSettingsMissing CheckID = "CLASS-SETTINGS-MISSING"
	// ClassOwnOnly checks that the controller leaves the objects of other
	// controllers alone.
	ClassOwnOnly CheckID = "CLASS-OWN-ONLY"
)

// classStatusChecks run first, in this order.
var classStatusChecks = []classCheck{
	{
		Check: Check{
			ID: ClassAccepted,
			Description: "The class gets Accepted=True for its generation. A copy of the class whose parametersRef " +
				"names a missing object gets Accepted=False with the reason InvalidParameters. A class without " +
				"parametersRef gets only the first half.",
		},
		run: checkClassAccepted,
	},
	{
		Check: Check{
			ID: ClassServerReady,
			Description: "A server of the template gets Ready=True and status.observedGeneration for its " +
				"generation, and the status.version of spec.version. Each entry of status.ignoredFields is a field " +
				"that the server sets.",
		},
		run: checkClassServerReady,
	},
	{
		Check: Check{
			ID: ClassSizeForm,
			Description: "A server that sets only the other size form gets Ready=False with the reason " +
				"SizeFormMissing, and the message names the size form of the class.",
			Skippable: true,
		},
		run: checkClassSizeForm,
	},
	{
		Check: Check{
			ID: ClassSettingsMissing,
			Description: "A server of the copy of the class, whose settings are missing, gets Ready=False with " +
				"the reason ClassNotAccepted.",
			Skippable: true,
		},
		run: checkClassSettingsMissing,
	},
	{
		Check: Check{
			ID: ClassOwnOnly,
			Description: "A class of another controller, its server, and a server of a missing class " +
				"get no status, finalizer, contract, or event in the quiet window.",
		},
		run: checkClassOwnOnly,
	},
}

func checkClassAccepted[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	o, err := s.objects(ctx)
	if err != nil {
		return err
	}

	what := fmt.Sprintf("Accepted=True for its generation on %s", describe(o.class))
	err = waitFor(ctx, s.settings.Timeouts.Status, what, func(ctx context.Context) error {
		class, err := s.class(ctx, o.class.GetName())
		if err != nil {
			return err
		}

		return acceptedForGeneration(class, s.kind.classFacts(class).ObservedGeneration)
	})
	if err != nil || s.kind.classFacts(o.class).ParametersRef == nil {
		return err
	}

	if err := o.need(o.copy); err != nil {
		return err
	}

	what = fmt.Sprintf("Accepted=False with the reason %s on %s", v1.ReasonInvalidParameters, describe(o.copy))
	return waitFor(ctx, s.settings.Timeouts.Status, what, func(ctx context.Context) error {
		class, err := s.class(ctx, o.copy.GetName())
		if err != nil {
			return err
		}

		accepted := meta.FindStatusCondition(*class.GetStatusConditions(), v1.ConditionAccepted)
		switch {
		case accepted == nil:
			return errors.New("the class has no Accepted condition")
		case accepted.Status != metav1.ConditionFalse || accepted.Reason != v1.ReasonInvalidParameters:
			return fmt.Errorf("the class has Accepted=%s with the reason %s", accepted.Status, accepted.Reason)
		}

		return nil
	})
}

// acceptedForGeneration says whether class has Accepted=True, and both the
// condition and observedGeneration, the status.observedGeneration of class,
// hold the generation of class.
func acceptedForGeneration[C statusObject](class C, observedGeneration int64) error {
	accepted := meta.FindStatusCondition(*class.GetStatusConditions(), v1.ConditionAccepted)
	switch {
	case accepted == nil:
		return errors.New("the class has no Accepted condition")
	case accepted.Status != metav1.ConditionTrue:
		return fmt.Errorf(
			"the class has Accepted=%s with the reason %s: %s",
			accepted.Status,
			accepted.Reason,
			accepted.Message,
		)
	case accepted.ObservedGeneration != class.GetGeneration():
		return fmt.Errorf(
			"the Accepted condition has observedGeneration %d, and the class has generation %d",
			accepted.ObservedGeneration,
			class.GetGeneration(),
		)
	case observedGeneration != class.GetGeneration():
		return fmt.Errorf(
			"status.observedGeneration is %d, and the class has generation %d",
			observedGeneration,
			class.GetGeneration(),
		)
	}

	return nil
}

func checkClassServerReady[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	server, err := s.waitReady(ctx)
	if err != nil {
		return err
	}

	what := fmt.Sprintf("the status of %s for its generation", describe(server))
	return waitFor(ctx, s.settings.Timeouts.Status, what, func(ctx context.Context) error {
		server, err := s.server(ctx, server.GetName())
		if err != nil {
			return err
		}

		return problemsError(statusProblems(server, s.kind.serverFacts(server), s.settings.Version))
	})
}

// statusProblems lists what the status of server, with its facts, lacks:
// Ready=True and status.observedGeneration for its generation,
// status.version equal to version, and status.ignoredFields that name only
// fields that the spec sets.
func statusProblems[S statusObject](server S, facts serverFacts, version string) []string {
	var problems []string

	if err := readyForGeneration(server); err != nil {
		problems = append(problems, err.Error())
	}

	if facts.ObservedGeneration != server.GetGeneration() {
		problems = append(problems, fmt.Sprintf(
			"status.observedGeneration is %d, and the server has generation %d",
			facts.ObservedGeneration,
			server.GetGeneration(),
		))
	}

	if facts.Version != version {
		problems = append(problems, fmt.Sprintf(
			"status.version is %q, and spec.version is %q",
			facts.Version,
			version,
		))
	}

	set := setPaths(facts.Spec)
	for _, field := range facts.IgnoredFields {
		if !slices.Contains(set, field) {
			problems = append(
				problems,
				fmt.Sprintf("status.ignoredFields holds %q, which the spec does not set", field),
			)
		}
	}

	return problems
}

// setPaths returns the path from spec of each field that spec sets, and of
// each object that holds one, for example size and size.resources. It does
// not go into lists.
func setPaths(spec any) []string {
	raw, err := json.Marshal(spec)
	if err != nil {
		return nil
	}

	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil
	}

	var paths []string
	var walk func(prefix string, fields map[string]any)
	walk = func(prefix string, fields map[string]any) {
		for key, value := range fields {
			if value == nil {
				continue
			}
			paths = append(paths, prefix+key)
			if nested, ok := value.(map[string]any); ok {
				walk(prefix+key+".", nested)
			}
		}
	}
	walk("", fields)

	slices.Sort(paths)
	return paths
}

func checkClassSizeForm[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	if s.settings.SizeForm == "" {
		return SkipCheck("the class reads either size form")
	}

	o, err := s.objects(ctx)
	if err != nil {
		return err
	}

	if err := o.need(o.sizeServer); err != nil {
		return err
	}

	field := "size." + string(s.settings.SizeForm)
	what := fmt.Sprintf("Ready=False with the reason %s on %s", v1.ReasonSizeFormMissing, describe(o.sizeServer))
	return waitFor(ctx, s.settings.Timeouts.Status, what, func(ctx context.Context) error {
		server, err := s.server(ctx, o.sizeServer.GetName())
		if err != nil {
			return err
		}

		if err := refusedWith(server, v1.ReasonSizeFormMissing); err != nil {
			return err
		}

		ready := meta.FindStatusCondition(*server.GetStatusConditions(), v1.ConditionReady)
		if !strings.Contains(ready.Message, field) {
			return fmt.Errorf("the message %q does not name %s", ready.Message, field)
		}

		return nil
	})
}

// refusedWith says whether server has Ready=False with reason.
func refusedWith[S statusObject](server S, reason string) error {
	ready := meta.FindStatusCondition(*server.GetStatusConditions(), v1.ConditionReady)
	switch {
	case ready == nil:
		return errors.New("the server has no Ready condition")
	case ready.Status != metav1.ConditionFalse || ready.Reason != reason:
		return fmt.Errorf("the server has Ready=%s with the reason %s", ready.Status, ready.Reason)
	}

	return nil
}

func checkClassSettingsMissing[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	o, err := s.objects(ctx)
	if err != nil {
		return err
	}

	if s.kind.classFacts(o.class).ParametersRef == nil {
		return SkipCheck("the class has no parametersRef")
	}

	if err := o.need(o.copy, o.settingsServer); err != nil {
		return err
	}

	what := fmt.Sprintf("Ready=False with the reason %s on %s", v1.ReasonClassNotAccepted, describe(o.settingsServer))
	return waitFor(ctx, s.settings.Timeouts.Status, what, func(ctx context.Context) error {
		server, err := s.server(ctx, o.settingsServer.GetName())
		if err != nil {
			return err
		}

		return refusedWith(server, v1.ReasonClassNotAccepted)
	})
}

func checkClassOwnOnly[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
) error {
	o, err := s.objects(ctx)
	if err != nil {
		return err
	}

	if err := o.need(o.unserved, o.unservedServer, o.orphanServer); err != nil {
		return err
	}

	// The window starts when the controller serves its own server, so a
	// controller that has not started yet cannot pass.
	if _, err := s.waitReady(ctx); err != nil {
		return err
	}

	what := "no status, finalizer, contract, or event on the objects of other controllers"
	return holdFor(ctx, s.settings.Timeouts.Quiet, what, func(ctx context.Context) error {
		return s.untouched(ctx, o.unserved, o.unservedServer, o.orphanServer)
	})
}

// untouched says whether class and servers have no status and no finalizer,
// whether no contract of the name of a server exists, and whether no event
// names one of them.
func (s *serverClassSuite[Cfg, S, C, K]) untouched(ctx context.Context, class C, servers ...S) error {
	var problems []string

	current, err := s.class(ctx, class.GetName())
	if err != nil {
		return err
	}
	if !s.kind.classFacts(current).StatusEmpty {
		problems = append(problems, describe(class)+" has a status")
	}
	if len(current.GetFinalizers()) > 0 {
		problems = append(problems, fmt.Sprintf("%s has the finalizers %v", describe(class), current.GetFinalizers()))
	}
	objs := []client.Object{current}

	for _, server := range servers {
		current, err := s.server(ctx, server.GetName())
		if err != nil {
			return err
		}
		if !s.kind.serverFacts(current).StatusEmpty {
			problems = append(problems, describe(server)+" has a status")
		}
		if len(current.GetFinalizers()) > 0 {
			problems = append(
				problems,
				fmt.Sprintf("%s has the finalizers %v", describe(server), current.GetFinalizers()),
			)
		}
		objs = append(objs, current)

		contract := s.kind.newContract()
		key := client.ObjectKey{Namespace: server.GetNamespace(), Name: s.kind.serverFacts(server).Contract}
		switch err := s.client.Get(ctx, key, contract); {
		case err == nil:
			problems = append(problems, describe(contract)+" exists")
		case !apierrors.IsNotFound(err):
			return fmt.Errorf("getting the %s %s: %w", contract.GetKind(), key, err)
		}
	}

	for _, obj := range objs {
		var events corev1.EventList
		err := s.client.List(ctx, &events, client.MatchingFields{"involvedObject.uid": string(obj.GetUID())})
		if err != nil {
			return fmt.Errorf("listing the events of %s: %w", describe(obj), err)
		}
		for _, e := range events.Items {
			problems = append(problems, fmt.Sprintf("%s has the event %s: %s", describe(obj), e.Reason, e.Message))
		}
	}

	return problemsError(problems)
}
