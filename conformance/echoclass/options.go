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

package echoclass

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// Options configures one echoclass controller.
type Options struct {
	// Controller is the controller name that the classes of the controller
	// name in spec.controller, for example conformance.camunda.io/echo. It is
	// also the name of the finalizer on each class and each server.
	Controller string
	// Kind is the server kind whose classes the controller serves. The zero
	// value serves DatabaseServerClasses.
	Kind Kind
	// Defect makes the controller break one duty of a class controller. The
	// zero value keeps every duty.
	Defect Defect
	// ForeignDelay is the wait of DefectServesForeign after the first server
	// of the controller is Ready, before it writes the foreign status.
	ForeignDelay time.Duration
	// RestoreLag makes the restore span end this long before now, as a
	// provider whose backups lag behind. The controller then answers a
	// request for a later point with Unavailable. Zero means that the span
	// runs up to now.
	RestoreLag time.Duration
	// CleanupDelay keeps the finalizer on a deleted server this long after
	// its deletion started, as a provider that takes time to remove what it
	// created.
	CleanupDelay time.Duration
}

// Defect makes the controller break one duty of a class controller. Each
// defect breaks its duty only where its check looks, so the other checks
// still pass.
type Defect string

const (
	// DefectNone keeps every duty.
	DefectNone Defect = ""
	// DefectAcceptsMissingSettings writes Accepted=True on a class whose
	// settings are missing.
	DefectAcceptsMissingSettings Defect = "AcceptsMissingSettings"
	// DefectServesForeign writes a status on each server of a class of
	// another controller, ForeignDelay after its own first server is Ready.
	DefectServesForeign Defect = "ServesForeign"
	// DefectStaleGeneration writes status.observedGeneration of each server
	// one behind its generation. The Ready condition keeps the right
	// generation.
	DefectStaleGeneration Defect = "StaleGeneration"
	// DefectIgnoresSizeForm serves a server that does not set size.resources.
	DefectIgnoresSizeForm Defect = "IgnoresSizeForm"
	// DefectIgnoresMissingSettings serves a server whose class settings are
	// missing.
	DefectIgnoresMissingSettings Defect = "IgnoresMissingSettings"
	// DefectContractWithoutOwner publishes the contract of a server without
	// an owner reference while the contract has the name of the server.
	DefectContractWithoutOwner Defect = "ContractWithoutOwner"
	// DefectUnlistedBucket leaves the bucket of spec.backupStorage out of
	// status.objectStorageRefs.
	DefectUnlistedBucket Defect = "UnlistedBucket"
	// DefectReplacesContract writes the answer to a recovery request with an
	// update of the whole contract, which removes spec.recovery.
	DefectReplacesContract Defect = "ReplacesContract"
	// DefectKeepsOldContract keeps the old contract after the contract name
	// in the spec of the server changes, until the server is deleted.
	DefectKeepsOldContract Defect = "KeepsOldContract"
	// DefectNoSuspendedReason writes Ready=True with the reason Healthy while
	// the server is suspended.
	DefectNoSuspendedReason Defect = "NoSuspendedReason"
	// DefectNoClassFinalizer puts no finalizer on a class.
	DefectNoClassFinalizer Defect = "NoClassFinalizer"
	// DefectReleasesClassEarly removes the finalizer of a class while a
	// server that names it is still being deleted.
	DefectReleasesClassEarly Defect = "ReleasesClassEarly"
	// DefectLeavesContract deletes no contract when a server is deleted.
	DefectLeavesContract Defect = "LeavesContract"
)

// defects are the defects that New accepts.
var defects = []Defect{
	DefectNone,
	DefectAcceptsMissingSettings,
	DefectServesForeign,
	DefectStaleGeneration,
	DefectIgnoresSizeForm,
	DefectIgnoresMissingSettings,
	DefectContractWithoutOwner,
	DefectUnlistedBucket,
	DefectReplacesContract,
	DefectKeepsOldContract,
	DefectNoSuspendedReason,
	DefectNoClassFinalizer,
	DefectReleasesClassEarly,
	DefectLeavesContract,
}

func (o Options) validate() error {
	var errs []error

	if o.Controller == "" {
		errs = append(errs, errors.New("option Controller is empty"))
	}

	if o.ForeignDelay < 0 {
		errs = append(errs, fmt.Errorf("option ForeignDelay is negative: %s", o.ForeignDelay))
	}

	if o.RestoreLag < 0 {
		errs = append(errs, fmt.Errorf("option RestoreLag is negative: %s", o.RestoreLag))
	}

	if o.CleanupDelay < 0 {
		errs = append(errs, fmt.Errorf("option CleanupDelay is negative: %s", o.CleanupDelay))
	}

	if o.Kind != KindDatabase {
		errs = append(errs, fmt.Errorf("option Kind %q is not a kind of this package", o.Kind))
	}

	if !slices.Contains(defects, o.Defect) {
		errs = append(errs, fmt.Errorf("option Defect %q is not a defect of this package", o.Defect))
	}

	return errors.Join(errs...)
}
