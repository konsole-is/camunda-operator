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
	"fmt"
	"slices"
	"time"

	"k8s.io/client-go/rest"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// SizeForm names the form of spec.size that a class reads.
type SizeForm string

// The forms of spec.size.
const (
	// SizeFormResources is size.resources, which a class that runs the
	// database in pods reads.
	SizeFormResources SizeForm = "resources"
	// SizeFormInstanceClass is size.instanceClass, which a class that orders
	// a managed database reads.
	SizeFormInstanceClass SizeForm = "instanceClass"
)

// ClassConfig is the input of a run of the class checks. RunClass refuses a
// config that is not valid, and names each problem.
type ClassConfig struct {
	// Class is the name of the DatabaseServerClass under test. It must exist
	// when the run starts.
	Class string
	// Namespace is the namespace of the servers of the run. The run creates
	// it when it is missing, and then deletes it at the end.
	Namespace string
	// Server is the template of the one server of the run that starts a
	// database. Version is required, Class and DatabaseServerConfig stay
	// empty, and Suspend stays false. A run that does not skip
	// CLASS-RESTORE-SPAN or CLASS-RECOVERY needs PITR. BackupStorage names an
	// ObjectStorageConfig that the caller created in Namespace.
	Server v1.DatabaseServerSpec
	// SizeForm is the form of size that the class reads, and Server must set
	// it. Empty means that the class reads either form, and then
	// CLASS-SIZE-FORM skips itself.
	SizeForm SizeForm
	// Timeouts are the longest waits of the run.
	Timeouts ClassTimeouts
	// Skip names the checks that the run does not run. Only a skippable
	// check can be skipped, and each skip needs a reason.
	Skip []Skip
	// RESTConfig is the connection to the cluster of the run. Nil resolves as
	// Config.RESTConfig does.
	RESTConfig *rest.Config
}

func (c ClassConfig) validate() error {
	var errs []error

	if c.Class == "" {
		errs = append(errs, errors.New("class is empty"))
	}

	if c.Namespace == "" {
		errs = append(errs, errors.New("namespace is empty"))
	}

	if c.Server.Class != "" || c.Server.DatabaseServerConfig != "" {
		errs = append(errs, errors.New(
			"the run sets server.class and server.databaseServerConfig, so leave them empty",
		))
	}

	if c.Server.Suspend {
		errs = append(errs, errors.New("server.suspend is true, and the server of the run starts running"))
	}

	if c.Server.Version == "" {
		errs = append(errs, errors.New("server.version is empty, and CLASS-SERVER-READY needs the major version"))
	}

	errs = append(errs, c.sizeFormProblem())

	if c.Server.PITR == nil {
		for _, id := range []CheckID{ClassRestoreSpan, ClassRecovery} {
			if !c.skips(id) {
				errs = append(errs, fmt.Errorf("server.pitr is unset, and %s needs it: set it or skip the check", id))
			}
		}
	}

	errs = append(errs, c.Timeouts.validate())

	return errors.Join(errs...)
}

func (c ClassConfig) sizeFormProblem() error {
	size := c.Server.Size
	switch c.SizeForm {
	case "":
		return nil
	case SizeFormResources:
		if size == nil || size.Resources == nil {
			return errors.New("sizeForm is resources, and server.size.resources is unset")
		}
	case SizeFormInstanceClass:
		if size == nil || size.InstanceClass == "" {
			return errors.New("sizeForm is instanceClass, and server.size.instanceClass is unset")
		}
	default:
		return fmt.Errorf("sizeForm %q is not resources or instanceClass", c.SizeForm)
	}

	return nil
}

// skips says whether the config skips the check id. It does not say whether
// the skip is valid.
func (c ClassConfig) skips(id CheckID) bool {
	return slices.ContainsFunc(c.Skip, func(s Skip) bool { return s.ID == id })
}

// ClassTimeouts are the longest waits of a run of the class checks. A zero
// field takes its default. A negative field is refused.
type ClassTimeouts struct {
	// Status is the wait for a status that needs no database, such as
	// Accepted on a class or a refusal on a server. The default is 2
	// minutes.
	Status time.Duration
	// Ready is the wait for Ready=True on the server of the run, and for a
	// reachable contract. The default is 20 minutes.
	Ready time.Duration
	// Recovery is the wait for the restore span and for the answer to a
	// recovery request. The default is 30 minutes.
	Recovery time.Duration
	// Suspend is the wait for each half of a suspend and a resume. The
	// default is 15 minutes.
	Suspend time.Duration
	// Deletion bounds each wait for a deletion, the cleanup included. The
	// default is 15 minutes.
	Deletion time.Duration
	// Quiet is how long a check watches for a write that must not happen.
	// The default is 30 seconds.
	Quiet time.Duration
}

func (t ClassTimeouts) withDefaults() ClassTimeouts {
	for _, f := range []struct {
		d   *time.Duration
		def time.Duration
	}{
		{&t.Status, 2 * time.Minute},
		{&t.Ready, 20 * time.Minute},
		{&t.Recovery, 30 * time.Minute},
		{&t.Suspend, 15 * time.Minute},
		{&t.Deletion, 15 * time.Minute},
		{&t.Quiet, 30 * time.Second},
	} {
		if *f.d == 0 {
			*f.d = f.def
		}
	}

	return t
}

func (t ClassTimeouts) validate() error {
	var errs []error
	for _, f := range []struct {
		name string
		d    time.Duration
	}{
		{"Status", t.Status},
		{"Ready", t.Ready},
		{"Recovery", t.Recovery},
		{"Suspend", t.Suspend},
		{"Deletion", t.Deletion},
		{"Quiet", t.Quiet},
	} {
		if f.d < 0 {
			errs = append(errs, fmt.Errorf("timeout %s is negative: %s", f.name, f.d))
		}
	}

	return errors.Join(errs...)
}
