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
	"context"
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
	// runs up to now. It applies only to KindDatabase.
	RestoreLag time.Duration
	// RegisterRepository registers a snapshot repository called name on the
	// engine, as a search class must. KindSearch needs it, and calls it for
	// each server with spec.backupStorage before it publishes the name.
	// KindDatabase refuses it. The self-test passes a hook that records the
	// name.
	RegisterRepository func(ctx context.Context, name string) error
	// CleanupDelay keeps the finalizer on a deleted server this long after
	// its deletion started, as a provider that takes time to remove what it
	// created.
	CleanupDelay time.Duration
}

// Defect makes the controller break one duty of a class controller. Each
// defect breaks its duty only where its check looks, so the other checks
// still pass. A defect of one kind only applies to that kind, and New
// refuses it for the other kind.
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
	// status.objectStorageRefs. It applies only to KindDatabase.
	DefectUnlistedBucket Defect = "UnlistedBucket"
	// DefectReplacesContract writes the answer to a recovery request with an
	// update of the whole contract, which removes spec.recovery. It applies
	// only to KindDatabase.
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
	// DefectUnregisteredRepository publishes the repository name without a
	// call of RegisterRepository. It applies only to KindSearch.
	DefectUnregisteredRepository Defect = "UnregisteredRepository"
	// DefectRepositoryWithoutNamespace registers and publishes the
	// repository <name>, not <namespace>.<name>. It applies only to
	// KindSearch.
	DefectRepositoryWithoutNamespace Defect = "RepositoryWithoutNamespace"
)

// sharedDefects are the defects that New accepts for each kind.
var sharedDefects = []Defect{
	DefectNone,
	DefectAcceptsMissingSettings,
	DefectServesForeign,
	DefectStaleGeneration,
	DefectIgnoresSizeForm,
	DefectIgnoresMissingSettings,
	DefectContractWithoutOwner,
	DefectKeepsOldContract,
	DefectNoSuspendedReason,
	DefectNoClassFinalizer,
	DefectReleasesClassEarly,
	DefectLeavesContract,
}

// kindDefects are the defects that New accepts for one kind only.
var kindDefects = map[Kind][]Defect{
	KindDatabase: {DefectUnlistedBucket, DefectReplacesContract},
	KindSearch:   {DefectUnregisteredRepository, DefectRepositoryWithoutNamespace},
}

// kindNames name each kind in a message.
var kindNames = map[Kind]string{
	KindDatabase: "database class",
	KindSearch:   "search class",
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

	if _, ok := kindNames[o.Kind]; !ok {
		errs = append(errs, fmt.Errorf("option Kind %q is not a kind of this package", o.Kind))
		return errors.Join(errs...)
	}

	errs = append(errs, o.defectProblem())

	if o.Kind == KindDatabase && o.RegisterRepository != nil {
		errs = append(errs, errors.New("option RegisterRepository applies only to a search class"))
	}

	if o.Kind == KindSearch {
		if o.RestoreLag != 0 {
			errs = append(errs, errors.New("option RestoreLag applies only to a database class"))
		}
		if o.RegisterRepository == nil {
			errs = append(
				errs,
				errors.New("option RegisterRepository is nil, and a search class registers its snapshot repository"),
			)
		}
	}

	return errors.Join(errs...)
}

// defectProblem says whether the Defect of o applies to the Kind of o.
func (o Options) defectProblem() error {
	if slices.Contains(sharedDefects, o.Defect) || slices.Contains(kindDefects[o.Kind], o.Defect) {
		return nil
	}

	for _, defects := range kindDefects {
		if slices.Contains(defects, o.Defect) {
			return fmt.Errorf("option Defect %q does not apply to a %s", o.Defect, kindNames[o.Kind])
		}
	}

	return fmt.Errorf("option Defect %q is not a defect of this package", o.Defect)
}
