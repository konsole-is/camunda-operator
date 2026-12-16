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
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// labelClassRun is the label that each object of a class run carries, with
// the ID of the run as its value.
const labelClassRun = "conformance.camunda.io/run"

// unservedController is the controller of the class that a run creates for
// CLASS-OWN-ONLY. No controller serves it.
const unservedController = "conformance.camunda.io/unserved"

// serverClassObjects are the objects of one class run, with the servers S
// and the classes C of its kind. The first check that needs them creates them
// all, so that their waits overlap. When err is set, the run could not
// prepare, and every check that needs the objects fails with err.
type serverClassObjects[S, C statusObject] struct {
	err error
	run string
	// class is the class under test, as the run read it when it started.
	class C
	// copy is a class of the controller under test whose settings are
	// missing, and unserved is a class of unservedController.
	copy, unserved C
	// server is the server of the template, which starts a server of the
	// engine.
	server         S
	settingsServer S
	// sizeServer is the zero S when the class reads either size form.
	sizeServer     S
	unservedServer S
	orphanServer   S
	// refused holds the error of each object that the API server did not
	// create.
	refused map[client.Object]error
}

// objects prepares the objects of the run on the first call, and returns the
// same objects and error on every later call.
func (s *serverClassSuite[Cfg, S, C, K]) objects(ctx context.Context) (*serverClassObjects[S, C], error) {
	if s.prepared == nil {
		o, err := s.prepare(ctx)
		if err != nil {
			o = &serverClassObjects[S, C]{err: fmt.Errorf("the run could not create its objects: %w", err)}
		}
		s.prepared = o
	}

	return s.prepared, s.prepared.err
}

// prepare reads the class under test and the bucket of the template when it
// names one, creates the namespace of the run when it is missing, and creates
// each object of the run. An object that the API server refuses does not stop the
// others: each check that needs it fails with the refusal. The cleanups of
// the suite remove what it created.
func (s *serverClassSuite[Cfg, S, C, K]) prepare(ctx context.Context) (*serverClassObjects[S, C], error) {
	class := s.kind.newClass()
	if err := s.client.Get(ctx, types.NamespacedName{Name: s.settings.Class}, class); err != nil {
		return nil, fmt.Errorf("%s %q: %w", class.GetKind(), s.settings.Class, err)
	}

	if bucket := s.settings.BackupStorage; bucket != nil {
		key := types.NamespacedName{Namespace: s.settings.Namespace, Name: bucket.ObjectStorageRef}
		err := s.client.Get(ctx, key, &v1.ObjectStorageConfig{})
		switch {
		case apierrors.IsNotFound(err):
			return nil, fmt.Errorf(
				"server.backupStorage names the ObjectStorageConfig %s, which does not exist: "+
					"create the namespace %s, the ObjectStorageConfig, and its Secret before the run",
				key,
				s.settings.Namespace,
			)
		case err != nil:
			return nil, fmt.Errorf("getting the ObjectStorageConfig %s: %w", key, err)
		}
	}

	err := ensureNamespace(ctx, s.client, s.settings.Namespace, s.settings.Timeouts.Deletion, &s.closer)
	if err != nil {
		return nil, err
	}

	o := newServerClassObjects(s.kind, class, s.cfg, utilrand.String(5))
	kept, err := s.existingContracts(ctx, contractNames(o.all(), s.contractOf))
	if err != nil {
		return nil, err
	}

	var created []client.Object
	s.onClose(func(ctx context.Context) error {
		return s.deleteRun(ctx, created, kept)
	})

	for _, obj := range o.all() {
		if err := s.client.Create(ctx, obj); err != nil {
			o.refused[obj] = fmt.Errorf("creating %s: %w", describe(obj), err)
			continue
		}
		created = append(created, obj)
	}

	return o, nil
}

// newServerClassObjects builds the objects of the run with the ID run
// against class, the class under test. Each carries labelClassRun.
//
// The server of the copy class has the spec of the template when the class
// has settings, because the missing settings stop it. Without settings, it
// sets only the size form that the class does not read, so that it starts no
// server of the engine either. A class that reads either form and has no
// settings gets a second running server.
func newServerClassObjects[Cfg serverClassConfig[Cfg, S, C, K], S, C, K statusObject](
	kind serverClassKind[S, C, K],
	class C,
	cfg Cfg,
	run string,
) *serverClassObjects[S, C] {
	settings := cfg.settings()
	name := "conformance-" + run
	labels := map[string]string{labelClassRun: run}

	o := &serverClassObjects[S, C]{run: run, class: class, refused: map[client.Object]error{}}

	o.copy = kind.copyClass(class, metav1.ObjectMeta{Name: name + "-copy", Labels: labels})
	if ref := kind.classFacts(o.copy).ParametersRef; ref != nil {
		ref.Name = missingName(ref.Name, run)
	}

	o.unserved = kind.unservedClass(metav1.ObjectMeta{Name: name + "-unserved", Labels: labels})

	server := func(suffix, class string, size *v1.ServerSize) S {
		meta := metav1.ObjectMeta{Namespace: settings.Namespace, Name: name + suffix, Labels: labels}
		// A Create decodes the answer of the API server into the server, so a
		// size that two servers or the config share changes for all of them.
		return cfg.templateServer(meta, class, name+suffix, size.DeepCopy())
	}

	o.server = server("", class.GetName(), settings.Size)

	settingsSize := settings.Size
	if kind.classFacts(class).ParametersRef == nil && settings.SizeForm != "" {
		settingsSize = otherSize(settings.Size, settings.SizeForm)
	}
	o.settingsServer = server("-settings", o.copy.GetName(), settingsSize)

	if settings.SizeForm != "" {
		o.sizeServer = server("-size", class.GetName(), otherSize(settings.Size, settings.SizeForm))
	}

	o.unservedServer = server("-unserved", o.unserved.GetName(), settings.Size)
	o.orphanServer = server("-orphan", name+"-missing", settings.Size)

	return o
}

// maxSettingsName is the longest name that parametersRef.name accepts.
const maxSettingsName = 253

// missingName returns a settings name of the run with the ID run that
// differs from name and that parametersRef.name accepts, so that no object of
// that name exists.
func missingName(name, run string) string {
	suffix := "-missing-" + run
	if len(name)+len(suffix) > maxSettingsName {
		name = strings.TrimRight(name[:maxSettingsName-len(suffix)], "-.")
	}

	return name + suffix
}

// otherSize returns a size that sets only the form that is not form. It
// keeps the value of that form from size when size sets it.
func otherSize(size *v1.ServerSize, form SizeForm) *v1.ServerSize {
	keep := size
	if keep == nil {
		keep = &v1.ServerSize{}
	}

	switch form {
	case SizeFormResources:
		instanceClass := keep.InstanceClass
		if instanceClass == "" {
			instanceClass = "conformance.small"
		}
		return &v1.ServerSize{InstanceClass: instanceClass}
	default:
		resources := keep.Resources
		if resources == nil {
			resources = &v1.ServerResources{Requests: &v1.CPUAndMemory{
				CPU:    new(resource.MustParse("100m")),
				Memory: new(resource.MustParse("128Mi")),
			}}
		}
		return &v1.ServerSize{Resources: resources}
	}
}

// all returns the objects of the run in the order of their creation, the
// classes first.
func (o *serverClassObjects[S, C]) all() []client.Object {
	objs := []client.Object{o.copy, o.unserved, o.server, o.settingsServer}
	var none S
	if o.sizeServer != none {
		objs = append(objs, o.sizeServer)
	}

	return append(objs, o.unservedServer, o.orphanServer)
}

// need returns the refusal of each of objs that the API server did not
// create, or nil when it created them all.
func (o *serverClassObjects[S, C]) need(objs ...client.Object) error {
	errs := make([]error, 0, len(objs))
	for _, obj := range objs {
		errs = append(errs, o.refused[obj])
	}

	return errors.Join(errs...)
}

// deleteRun deletes the objects that the run created: first the servers,
// then what a server left with an owner reference to it and each contract of
// a name of the run with no owner, then the classes. It keeps each contract
// whose UID is in kept, the contracts that existed before the run. A class can
// wait for its servers, so the servers must be gone first. Each step waits
// within the Deletion timeout, and the error names each object that is still
// there.
func (s *serverClassSuite[Cfg, S, C, K]) deleteRun(
	ctx context.Context,
	created []client.Object,
	kept map[types.UID]bool,
) error {
	var servers, classes []client.Object
	uids := map[types.UID]bool{}
	for _, obj := range created {
		if _, ok := obj.(S); ok {
			servers = append(servers, obj)
			uids[obj.GetUID()] = true
			continue
		}
		classes = append(classes, obj)
	}

	errs := []error{s.deleteAndWait(ctx, "the servers of the run to be gone", servers)}

	owned, err := s.ownedObjects(ctx, uids)
	named, namedErr := s.existingContracts(ctx, contractNames(servers, s.contractOf))
	unowned, unownedErr := s.unownedContracts(ctx, named, kept)
	owned = append(owned, unowned...)
	errs = append(
		errs,
		err,
		namedErr,
		unownedErr,
		s.deleteAndWait(ctx, "the objects of the servers of the run to be gone", owned),
	)

	errs = append(errs, s.deleteAndWait(ctx, "the classes of the run to be gone", classes))

	return errors.Join(errs...)
}

// deleteAndWait deletes each of objs that still has its UID, and waits within
// the Deletion timeout until they are gone. An object of the same name with
// another UID stays.
func (s *serverClassSuite[Cfg, S, C, K]) deleteAndWait(ctx context.Context, what string, objs []client.Object) error {
	errs := make([]error, 0, len(objs)+1)
	var deleted []client.Object
	for _, obj := range objs {
		uid := obj.GetUID()
		err := s.client.Delete(ctx, obj, client.Preconditions{UID: &uid})
		switch {
		case err == nil:
			deleted = append(deleted, obj)
		case !apierrors.IsNotFound(err) && !apierrors.IsConflict(err):
			errs = append(errs, fmt.Errorf("deleting %s: %w", describe(obj), err))
		}
	}

	if len(deleted) == 0 {
		return errors.Join(errs...)
	}

	errs = append(errs, waitFor(ctx, s.settings.Timeouts.Deletion, what, func(ctx context.Context) error {
		var problems []string
		for _, obj := range deleted {
			gone, err := s.gone(ctx, obj)
			if err != nil {
				return err
			}
			if !gone {
				problems = append(problems, describe(obj)+" still exists")
			}
		}

		return problemsError(problems)
	}))

	return errors.Join(errs...)
}

// existingContracts returns the UID of each contract of names in the
// namespace of the run that exists.
func (s *serverClassSuite[Cfg, S, C, K]) existingContracts(
	ctx context.Context,
	names []string,
) (map[types.UID]bool, error) {
	found := map[types.UID]bool{}
	for _, name := range names {
		contract, err := s.contract(ctx, name)
		switch {
		case apierrors.IsNotFound(err):
		case err != nil:
			return found, err
		default:
			found[contract.GetUID()] = true
		}
	}

	return found, nil
}

// contractNames returns each contract name of the servers S of servers,
// before and after CLASS-CONTRACT-RENAME, with contractOf to read the name.
func contractNames[S statusObject](servers []client.Object, contractOf func(S) string) []string {
	var names []string
	for _, obj := range servers {
		if server, ok := obj.(S); ok {
			names = append(names, contractOf(server), contractOf(server)+renamedSuffix)
		}
	}

	return names
}

// contractOf returns the name of the contract of server.
func (s *serverClassSuite[Cfg, S, C, K]) contractOf(server S) string {
	return s.kind.serverFacts(server).Contract
}

// unownedContracts returns each contract of the namespace of the run whose
// UID is in uids and not in kept, and that has no owner reference.
func (s *serverClassSuite[Cfg, S, C, K]) unownedContracts(
	ctx context.Context,
	uids map[types.UID]bool,
	kept map[types.UID]bool,
) ([]client.Object, error) {
	contracts, err := s.listContracts(ctx)
	if err != nil {
		return nil, err
	}

	var found []client.Object
	for _, contract := range contracts {
		if uids[contract.GetUID()] && !kept[contract.GetUID()] && len(contract.GetOwnerReferences()) == 0 {
			found = append(found, contract)
		}
	}

	return found, nil
}

// listContracts returns the contracts in the namespace of the run.
func (s *serverClassSuite[Cfg, S, C, K]) listContracts(ctx context.Context) ([]K, error) {
	contracts, err := s.kind.listContracts(ctx, s.client, s.settings.Namespace)
	if err != nil {
		return nil, fmt.Errorf(
			"listing the %ss of the namespace %s: %w",
			s.kind.newContract().GetKind(),
			s.settings.Namespace,
			err,
		)
	}

	return contracts, nil
}

// ownedObjects lists the Secrets and the contracts in the namespace of the
// run that hold an owner reference to one of uids.
func (s *serverClassSuite[Cfg, S, C, K]) ownedObjects(
	ctx context.Context,
	uids map[types.UID]bool,
) ([]client.Object, error) {
	if len(uids) == 0 {
		return nil, nil
	}

	contracts, err := s.listContracts(ctx)
	if err != nil {
		return nil, err
	}

	var secrets corev1.SecretList
	if err := s.client.List(ctx, &secrets, client.InNamespace(s.settings.Namespace)); err != nil {
		return nil, fmt.Errorf("listing the Secrets of the namespace %s: %w", s.settings.Namespace, err)
	}

	ownedByRun := func(obj client.Object) bool {
		return slices.ContainsFunc(obj.GetOwnerReferences(), func(ref metav1.OwnerReference) bool {
			return uids[ref.UID]
		})
	}

	var owned []client.Object
	for _, contract := range contracts {
		if ownedByRun(contract) {
			owned = append(owned, contract)
		}
	}
	for i := range secrets.Items {
		if ownedByRun(&secrets.Items[i]) {
			owned = append(owned, &secrets.Items[i])
		}
	}

	return owned, nil
}
