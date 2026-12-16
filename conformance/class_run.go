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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// statusObject is a server, a class, or a contract of a server kind.
type statusObject interface {
	client.Object
	// comparable lets the shared code compare an object with the zero value
	// of its type, for a server that a run does not create.
	comparable
	GetStatusConditions() *[]metav1.Condition
	GetKind() string
}

// serverClassKind reads and writes the servers S, the classes C, and the
// contracts K of one server kind, for the checks that every kind shares.
type serverClassKind[S, C, K statusObject] interface {
	newServer() S
	newClass() C
	newContract() K
	// listContracts returns the contracts in the namespace called namespace.
	listContracts(ctx context.Context, c client.Client, namespace string) ([]K, error)
	serverFacts(server S) serverFacts
	classFacts(class C) classFacts
	setContractName(server S, name string)
	setSuspend(server S, suspend bool)
	// copyClass returns a class with meta and a deep copy of the spec of
	// class.
	copyClass(class C, meta metav1.ObjectMeta) C
	// unservedClass returns a class with meta whose controller is
	// unservedController.
	unservedClass(meta metav1.ObjectMeta) C
	// contractReachable says whether the operator reaches the server through
	// contract.
	contractReachable(contract K) error
	// contractField is the path of the field of a server that names its
	// contract, for example spec.databaseServerConfig.
	contractField() string
}

// serverFacts are the fields of a server that the shared checks read.
type serverFacts struct {
	ObservedGeneration int64
	Version            string
	IgnoredFields      []string
	// Spec is the spec of the server, for the paths of the fields that it
	// sets.
	Spec        any
	Contract    string
	StatusEmpty bool
}

// classFacts are the fields of a class that the shared checks read.
type classFacts struct {
	ObservedGeneration int64
	// ParametersRef points into the class, so a write through it changes the
	// class.
	ParametersRef *v1.ClassParametersRef
	StatusEmpty   bool
}

// serverClassCheck is one entry of a class registry. The embedded Check
// holds the ID, the description, and Skippable, and has no run of its own.
type serverClassCheck[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject] struct {
	Check
	// run returns nil when the check passes, an error that says what is
	// wrong when it fails, and the error of SkipCheck to skip.
	run func(ctx context.Context, s *serverClassSuite[Cfg, S, C, K]) error
}

// serverClassSuite is what a class check gets: the config of the run, with
// the timeout defaults filled in, the connection to the cluster, the objects
// that the checks of the run share, and the cleanups that run after the last
// check.
type serverClassSuite[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject] struct {
	cfg Cfg
	// settings are the settings of cfg.
	settings   runSettings
	kind       serverClassKind[S, C, K]
	restConfig *rest.Config
	client     client.Client
	prepared   *serverClassObjects[S, C]
	// everReady says that the server of the run got Ready once. neverReady
	// holds the cause when the first wait for Ready timed out.
	everReady  bool
	neverReady error
	// clockGap is the shortest wait between the target time of a recovery
	// request and the request. Zero means recoveryClockGap.
	clockGap time.Duration
	closer
}

func newServerClassSuite[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	cfg Cfg,
	restConfig *rest.Config,
	c client.Client,
) *serverClassSuite[Cfg, S, C, K] {
	cfg = cfg.withTimeoutDefaults()

	return &serverClassSuite[Cfg, S, C, K]{
		cfg:        cfg,
		settings:   cfg.settings(),
		kind:       cfg.kind(),
		restConfig: restConfig,
		client:     c,
	}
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

func runClassChecks[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	t *testing.T,
	cfg Cfg,
	registry []serverClassCheck[Cfg, S, C, K],
	connect func(context.Context, *rest.Config) (*rest.Config, client.Client, error),
) {
	t.Helper()

	s, steps, err := startClass(t.Context(), cfg, registry, connect)
	if err != nil {
		t.Error(err)
		return
	}

	runSubtests(
		t,
		&s.closer,
		steps,
		func(ctx context.Context, st serverClassStep[Cfg, S, C, K]) Result { return runClassStep(ctx, s, st) },
	)
}

func executeClass[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	cfg Cfg,
	registry []serverClassCheck[Cfg, S, C, K],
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
		func(ctx context.Context, st serverClassStep[Cfg, S, C, K]) Result { return runClassStep(ctx, s, st) },
	)
}

// startClass is the setup that a run and an execution of the class checks
// share: it checks cfg against registry and connects to the cluster.
func startClass[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	cfg Cfg,
	registry []serverClassCheck[Cfg, S, C, K],
	connect func(context.Context, *rest.Config) (*rest.Config, client.Client, error),
) (*serverClassSuite[Cfg, S, C, K], []serverClassStep[Cfg, S, C, K], error) {
	steps, err := planClass(cfg, registry)
	if err != nil {
		return nil, nil, fmt.Errorf("conformance: the config of the run is not valid: %w", err)
	}

	restConfig, c, err := connect(ctx, cfg.settings().RESTConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("conformance: connecting to the cluster: %w", err)
	}

	return newServerClassSuite[Cfg, S, C, K](cfg, restConfig, c), steps, nil
}

// serverClassStep is one check of a class run, with the reason from the
// config when the run skips it.
type serverClassStep[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject] struct {
	check      serverClassCheck[Cfg, S, C, K]
	skipReason string
}

func (st serverClassStep[Cfg, S, C, K]) checkID() CheckID { return st.check.ID }

// planClass checks cfg and its skips against registry. It returns one step
// for each check of registry in its order, or an error that names every
// problem.
func planClass[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	cfg Cfg,
	registry []serverClassCheck[Cfg, S, C, K],
) ([]serverClassStep[Cfg, S, C, K], error) {
	descriptors := make([]Check, 0, len(registry))
	for _, c := range registry {
		descriptors = append(descriptors, c.Check)
	}

	reasons, skipErr := skipReasons(cfg.settings().Skip, descriptors)
	if err := errors.Join(cfg.validate(), skipErr); err != nil {
		return nil, err
	}

	steps := make([]serverClassStep[Cfg, S, C, K], 0, len(registry))
	for _, c := range registry {
		steps = append(steps, serverClassStep[Cfg, S, C, K]{check: c, skipReason: reasons[c.ID]})
	}

	return steps, nil
}

// runClassStep runs one class check with the outcome rules of runStep.
func runClassStep[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	ctx context.Context,
	s *serverClassSuite[Cfg, S, C, K],
	st serverClassStep[Cfg, S, C, K],
) Result {
	return resultOf(ctx, st.check.ID, st.skipReason, func(ctx context.Context) error {
		return st.check.run(ctx, s)
	})
}
