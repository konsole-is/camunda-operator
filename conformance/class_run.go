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
	"slices"
	"testing"
	"time"

	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// classCheck is one entry of the class registry. The embedded Check holds
// the ID, the description, and Skippable, and has no run of its own.
type classCheck struct {
	Check
	// run returns nil when the check passes, an error that says what is
	// wrong when it fails, and the error of SkipCheck to skip.
	run func(ctx context.Context, s *classSuite) error
}

// classSuite is what a class check gets: the config of the run, with the
// timeout defaults filled in, the connection to the cluster, the objects
// that the checks of the run share, and the cleanups that run after the last
// check.
type classSuite struct {
	cfg        ClassConfig
	restConfig *rest.Config
	client     client.Client
	prepared   *classObjects
	// everReady says that the server of the run got Ready once. neverReady
	// holds the cause when the first wait for Ready timed out.
	everReady  bool
	neverReady error
	// clockGap is the shortest wait between the target time of a recovery
	// request and the request.
	clockGap time.Duration
	closer
}

func newClassSuite(cfg ClassConfig, restConfig *rest.Config, c client.Client) *classSuite {
	cfg.Timeouts = cfg.Timeouts.withDefaults()

	return &classSuite{cfg: cfg, restConfig: restConfig, client: c, clockGap: recoveryClockGap}
}

// classChecks is the class registry, in run order.
var classChecks = slices.Concat(classStatusChecks, classContractChecks, classRecoveryChecks, classLifecycleChecks)

// ClassChecks returns the checks of a class controller in run order. A
// change to the result does not change the registry.
func ClassChecks() []Check {
	out := make([]Check, 0, len(classChecks))
	for _, c := range classChecks {
		out = append(out, c.Check)
	}

	return out
}

// RunClass runs every class check against cfg, in registry order, each as a
// subtest of t named by its ID, on the cluster of cfg.RESTConfig. It reports
// a skipped or a failed check as Run does. When cfg is not valid, or when
// RunClass cannot connect to the cluster, it fails t and runs no check.
func RunClass(t *testing.T, cfg ClassConfig) {
	t.Helper()
	runClassChecks(t, cfg, classChecks, connect)
}

// ExecuteClass runs every class check against cfg, in registry order, on the
// cluster of cfg.RESTConfig, and returns one Result for each check. It
// reports the outcomes, a stopped run, and a failed cleanup as Execute does.
// The cleanup deletes every object that the run created. When an object is
// still there after the Deletion timeout, the error names it.
func ExecuteClass(ctx context.Context, cfg ClassConfig) ([]Result, error) {
	return executeClass(ctx, cfg, classChecks, connect)
}

func runClassChecks(
	t *testing.T,
	cfg ClassConfig,
	registry []classCheck,
	connect func(context.Context, *rest.Config) (*rest.Config, client.Client, error),
) {
	t.Helper()

	s, steps, err := startClass(t.Context(), cfg, registry, connect)
	if err != nil {
		t.Error(err)
		return
	}

	runSubtests(t, &s.closer, steps, func(ctx context.Context, st classStep) Result { return runClassStep(ctx, s, st) })
}

func executeClass(
	ctx context.Context,
	cfg ClassConfig,
	registry []classCheck,
	connect func(context.Context, *rest.Config) (*rest.Config, client.Client, error),
) ([]Result, error) {
	s, steps, err := startClass(ctx, cfg, registry, connect)
	if err != nil {
		return nil, err
	}

	return collectResults(
		ctx,
		&s.closer,
		steps,
		func(ctx context.Context, st classStep) Result { return runClassStep(ctx, s, st) },
	)
}

// startClass is the setup that RunClass and ExecuteClass share: it checks
// cfg against registry and connects to the cluster.
func startClass(
	ctx context.Context,
	cfg ClassConfig,
	registry []classCheck,
	connect func(context.Context, *rest.Config) (*rest.Config, client.Client, error),
) (*classSuite, []classStep, error) {
	steps, err := planClass(cfg, registry)
	if err != nil {
		return nil, nil, fmt.Errorf("conformance: the config of the run is not valid: %w", err)
	}

	restConfig, c, err := connect(ctx, cfg.RESTConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("conformance: connecting to the cluster: %w", err)
	}

	return newClassSuite(cfg, restConfig, c), steps, nil
}

// classStep is one check of a class run, with the reason from the config
// when the run skips it.
type classStep struct {
	check      classCheck
	skipReason string
}

func (st classStep) checkID() CheckID { return st.check.ID }

// planClass checks cfg and its skips against registry. It returns one step
// for each check of registry in its order, or an error that names every
// problem.
func planClass(cfg ClassConfig, registry []classCheck) ([]classStep, error) {
	descriptors := make([]Check, 0, len(registry))
	for _, c := range registry {
		descriptors = append(descriptors, c.Check)
	}

	reasons, skipErr := skipReasons(cfg.Skip, descriptors)
	if err := errors.Join(cfg.validate(), skipErr); err != nil {
		return nil, err
	}

	steps := make([]classStep, 0, len(registry))
	for _, c := range registry {
		steps = append(steps, classStep{check: c, skipReason: reasons[c.ID]})
	}

	return steps, nil
}

// runClassStep runs one class check with the outcome rules of runStep.
func runClassStep(ctx context.Context, s *classSuite, st classStep) Result {
	return resultOf(ctx, st.check.ID, st.skipReason, func(ctx context.Context) error {
		return st.check.run(ctx, s)
	})
}
