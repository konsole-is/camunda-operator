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
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// SizeForm names the form of spec.size that a class reads.
type SizeForm string

// The forms of spec.size.
const (
	// SizeFormResources is size.resources, which a class that runs the
	// server in pods reads.
	SizeFormResources SizeForm = "resources"
	// SizeFormInstanceClass is size.instanceClass, which a class that orders
	// a managed service reads.
	SizeFormInstanceClass SizeForm = "instanceClass"
)

// runSettings are the settings of a class run that the checks of every
// server kind read.
type runSettings struct {
	Class, Namespace, Version string
	SizeForm                  SizeForm
	Size                      *v1.ServerSize
	BackupStorage             *v1.ServerBackupStorage
	Timeouts                  ClassTimeouts
	Skip                      []Skip
	RESTConfig                *rest.Config
}

// serverClassConfig is the config of a class run of one server kind, with
// the servers S, the classes C, and the contracts K of that kind.
type serverClassConfig[Cfg any, S, C, K statusObject] interface {
	// validate names each problem of the config.
	validate() error
	settings() runSettings
	// withTimeoutDefaults returns a copy whose zero timeouts hold their
	// defaults.
	withTimeoutDefaults() Cfg
	// templateServer returns a server of the template with meta, the class
	// called class, the contract called contract, and size.
	templateServer(meta metav1.ObjectMeta, class, contract string, size *v1.ServerSize) S
	kind() serverClassKind[S, C, K]
}

// ClassTimeouts are the longest waits of a run of the class checks. A zero
// field takes its default. A negative field is refused.
type ClassTimeouts struct {
	// Status is the wait for a status that needs no running server, such as
	// Accepted on a class or a refusal on a server. The default is 2
	// minutes.
	Status time.Duration
	// Ready is the wait for Ready=True on the server of the run, and for a
	// reachable contract. The default is 20 minutes.
	Ready time.Duration
	// Recovery is the wait for the restore span and for the answer to a
	// recovery request. The default is 30 minutes. Only the database class
	// checks use it.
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

// sizeFormProblem says whether size sets the form of spec.size that form
// names. An empty form needs no size.
func sizeFormProblem(form SizeForm, size *v1.ServerSize) error {
	switch form {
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
		return fmt.Errorf("sizeForm %q is not resources or instanceClass", form)
	}

	return nil
}
