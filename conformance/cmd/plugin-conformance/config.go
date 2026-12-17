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

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	sigsjson "sigs.k8s.io/json"
	"sigs.k8s.io/yaml"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/conformance"
)

// runFile is a parsed config file. It holds exactly one run: of a
// registration, of a database class, or of a search class.
type runFile struct {
	registration *conformance.Config
	class        *conformance.ClassConfig
	searchClass  *conformance.SearchClassConfig
}

// name names the run in the report: the registration or the class.
func (f runFile) name() string {
	switch {
	case f.class != nil:
		return f.class.Class
	case f.searchClass != nil:
		return f.searchClass.Class
	}

	return f.registration.Registration
}

// execute runs the checks of the mode of the file.
func (f runFile) execute(ctx context.Context, run executors) ([]conformance.Result, error) {
	switch {
	case f.class != nil:
		return run.class(ctx, *f.class)
	case f.searchClass != nil:
		return run.searchClass(ctx, *f.searchClass)
	}

	return run.registration(ctx, *f.registration)
}

// parseFile reads a config file. A file with the key class is a database
// class run, a file with the key searchClass is a search class run, and any
// other file is a registration run. It refuses a file with more than one of
// registration, class, and searchClass.
func parseFile(data []byte) (runFile, error) {
	raw, err := yaml.YAMLToJSONStrict(data)
	if err != nil {
		return runFile{}, fmt.Errorf("reading the YAML: %w", err)
	}

	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return runFile{}, fmt.Errorf("reading the YAML: %w", err)
	}

	modes := 0
	for _, key := range []string{"registration", "class", "searchClass"} {
		if _, ok := keys[key]; ok {
			modes++
		}
	}

	_, hasClass := keys["class"]
	_, hasSearchClass := keys["searchClass"]
	switch {
	case modes > 1:
		return runFile{}, errors.New("set exactly one of registration, class, and searchClass")
	case hasClass:
		cfg, err := parseClassConfig(raw)
		return runFile{class: &cfg}, err
	case hasSearchClass:
		cfg, err := parseSearchClassConfig(raw)
		return runFile{searchClass: &cfg}, err
	default:
		cfg, err := parseConfig(raw)
		return runFile{registration: &cfg}, err
	}
}

// strictUnmarshal decodes raw into out. It refuses a duplicate key, an
// unknown key, and a key with the wrong case.
func strictUnmarshal(raw []byte, out any) error {
	// encoding/json matches a key to a field without case, so it would
	// accept deletionpolicy and drop its value.
	strictErrs, err := sigsjson.UnmarshalStrict(raw, out, sigsjson.DisallowUnknownFields)
	return errors.Join(append([]error{err}, strictErrs...)...)
}

// fileConfig is the config file of a registration run. It holds the fields
// of conformance.Config.
type fileConfig struct {
	Registration string       `json:"registration"`
	Namespace    string       `json:"namespace"`
	Cases        []fileCase   `json:"cases"`
	Timeouts     fileTimeouts `json:"timeouts"`
	Skip         []fileSkip   `json:"skip"`
}

type fileCase struct {
	Name           string                         `json:"name"`
	Inputs         map[string]string              `json:"inputs"`
	Parameters     *apiextensionsv1.JSON          `json:"parameters"`
	Target         pluginsv1alpha1.TargetRef      `json:"target"`
	DeletionPolicy pluginsv1alpha1.DeletionPolicy `json:"deletionPolicy"`
}

// fileTimeouts holds Go duration strings. An empty string takes the default
// of the library.
type fileTimeouts struct {
	OutputsReady string `json:"outputsReady"`
	Ready        string `json:"ready"`
	Deletion     string `json:"deletion"`
}

type fileSkip struct {
	ID     conformance.CheckID `json:"id"`
	Reason string              `json:"reason"`
}

// parseConfig reads the JSON of a registration run into the config of the
// library. It refuses a timeout that is not a duration. It checks nothing
// that the library checks.
func parseConfig(raw []byte) (conformance.Config, error) {
	var f fileConfig
	if err := strictUnmarshal(raw, &f); err != nil {
		return conformance.Config{}, err
	}

	timeouts, err := f.Timeouts.parse()
	if err != nil {
		return conformance.Config{}, err
	}

	cfg := conformance.Config{
		Registration: f.Registration,
		Namespace:    f.Namespace,
		Timeouts:     timeouts,
		Skip:         skipsOf(f.Skip),
	}
	for _, c := range f.Cases {
		cfg.Cases = append(cfg.Cases, conformance.Case{
			Name:           c.Name,
			Inputs:         c.Inputs,
			Parameters:     c.Parameters,
			Target:         c.Target,
			DeletionPolicy: c.DeletionPolicy,
		})
	}

	return cfg, nil
}

func (t fileTimeouts) parse() (conformance.Timeouts, error) {
	var out conformance.Timeouts
	err := parseDurations([]duration{
		{"outputsReady", t.OutputsReady, &out.OutputsReady},
		{"ready", t.Ready, &out.Ready},
		{"deletion", t.Deletion, &out.Deletion},
	})

	return out, err
}

// fileClassConfig is the config file of a database class run. It holds the
// fields of conformance.ClassConfig.
type fileClassConfig struct {
	Class     string                `json:"class"`
	Namespace string                `json:"namespace"`
	Server    v1.DatabaseServerSpec `json:"server"`
	SizeForm  conformance.SizeForm  `json:"sizeForm"`
	Timeouts  fileClassTimeouts     `json:"timeouts"`
	Skip      []fileSkip            `json:"skip"`
}

// fileClassTimeouts holds Go duration strings. An empty string takes the
// default of the library.
type fileClassTimeouts struct {
	Status   string `json:"status"`
	Ready    string `json:"ready"`
	Recovery string `json:"recovery"`
	Suspend  string `json:"suspend"`
	Deletion string `json:"deletion"`
	Quiet    string `json:"quiet"`
}

// parseClassConfig reads the JSON of a class run into the config of the
// library. It refuses a timeout that is not a duration. It checks nothing
// that the library checks.
func parseClassConfig(raw []byte) (conformance.ClassConfig, error) {
	var f fileClassConfig
	if err := strictUnmarshal(raw, &f); err != nil {
		return conformance.ClassConfig{}, err
	}

	timeouts, err := f.Timeouts.parse()
	if err != nil {
		return conformance.ClassConfig{}, err
	}

	return conformance.ClassConfig{
		Class:     f.Class,
		Namespace: f.Namespace,
		Server:    f.Server,
		SizeForm:  f.SizeForm,
		Timeouts:  timeouts,
		Skip:      skipsOf(f.Skip),
	}, nil
}

func (t fileClassTimeouts) parse() (conformance.ClassTimeouts, error) {
	var out conformance.ClassTimeouts
	err := parseDurations([]duration{
		{"status", t.Status, &out.Status},
		{"ready", t.Ready, &out.Ready},
		{"recovery", t.Recovery, &out.Recovery},
		{"suspend", t.Suspend, &out.Suspend},
		{"deletion", t.Deletion, &out.Deletion},
		{"quiet", t.Quiet, &out.Quiet},
	})

	return out, err
}

// fileSearchClassConfig is the config file of a search class run. It holds
// the fields of conformance.SearchClassConfig.
type fileSearchClassConfig struct {
	SearchClass string                  `json:"searchClass"`
	Namespace   string                  `json:"namespace"`
	Server      v1.SearchServerSpec     `json:"server"`
	SizeForm    conformance.SizeForm    `json:"sizeForm"`
	Timeouts    fileSearchClassTimeouts `json:"timeouts"`
	Skip        []fileSkip              `json:"skip"`
}

// fileSearchClassTimeouts holds Go duration strings. An empty string takes
// the default of the library. It has no recovery, because the search class
// checks have no recovery check.
type fileSearchClassTimeouts struct {
	Status   string `json:"status"`
	Ready    string `json:"ready"`
	Suspend  string `json:"suspend"`
	Deletion string `json:"deletion"`
	Quiet    string `json:"quiet"`
}

// parseSearchClassConfig reads the JSON of a search class run into the
// config of the library. It refuses a timeout that is not a duration. It
// checks nothing that the library checks.
func parseSearchClassConfig(raw []byte) (conformance.SearchClassConfig, error) {
	var f fileSearchClassConfig
	if err := strictUnmarshal(raw, &f); err != nil {
		return conformance.SearchClassConfig{}, err
	}

	timeouts, err := f.Timeouts.parse()
	if err != nil {
		return conformance.SearchClassConfig{}, err
	}

	return conformance.SearchClassConfig{
		Class:     f.SearchClass,
		Namespace: f.Namespace,
		Server:    f.Server,
		SizeForm:  f.SizeForm,
		Timeouts:  timeouts,
		Skip:      skipsOf(f.Skip),
	}, nil
}

func (t fileSearchClassTimeouts) parse() (conformance.ClassTimeouts, error) {
	var out conformance.ClassTimeouts
	err := parseDurations([]duration{
		{"status", t.Status, &out.Status},
		{"ready", t.Ready, &out.Ready},
		{"suspend", t.Suspend, &out.Suspend},
		{"deletion", t.Deletion, &out.Deletion},
		{"quiet", t.Quiet, &out.Quiet},
	})

	return out, err
}

func skipsOf(skips []fileSkip) []conformance.Skip {
	var out []conformance.Skip
	for _, s := range skips {
		out = append(out, conformance.Skip{ID: s.ID, Reason: s.Reason})
	}

	return out
}

// duration is one timeout of a config file: its key, its value, and the
// field of the library config that gets it.
type duration struct {
	key   string
	value string
	into  *time.Duration
}

// parseDurations parses the value of each of durations into its field. An
// empty value leaves its field zero. The error names the key of each value
// that is not a duration.
func parseDurations(durations []duration) error {
	var errs []error
	for _, f := range durations {
		if f.value == "" {
			continue
		}

		d, err := time.ParseDuration(f.value)
		if err != nil {
			errs = append(errs, fmt.Errorf("timeouts.%s: %q is not a duration such as 5m: %w", f.key, f.value, err))
			continue
		}
		*f.into = d
	}

	return errors.Join(errs...)
}
