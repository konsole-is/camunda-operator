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

// classObjects are the objects of one class run. The first check that needs
// them creates them all, so that their waits overlap. When err is set, the
// run could not prepare, and every check that needs the objects fails with
// err.
type classObjects struct {
	err error
	run string
	// class is the class under test, as the run read it when it started.
	class *v1.DatabaseServerClass
	// copy is a class of the controller under test whose settings are
	// missing, and unserved is a class of unservedController.
	copy, unserved *v1.DatabaseServerClass
	// server is the one server of the run that starts a database. The others
	// are refused by the class, or are not of the class.
	server         *v1.DatabaseServer
	settingsServer *v1.DatabaseServer
	// sizeServer is nil when the class reads either size form.
	sizeServer     *v1.DatabaseServer
	unservedServer *v1.DatabaseServer
	orphanServer   *v1.DatabaseServer
	// refused holds the error of each object that the API server did not
	// create.
	refused map[client.Object]error
}

// objects prepares the objects of the run on the first call, and returns the
// same objects and error on every later call.
func (s *classSuite) objects(ctx context.Context) (*classObjects, error) {
	if s.prepared == nil {
		o, err := s.prepare(ctx)
		if err != nil {
			o = &classObjects{err: fmt.Errorf("the run could not create its objects: %w", err)}
		}
		s.prepared = o
	}

	return s.prepared, s.prepared.err
}

// prepare reads the class under test, creates the namespace of the run when
// it is missing, and creates each object of the run. An object that the API
// server refuses does not stop the others: each check that needs it fails
// with the refusal. The cleanups of the suite remove what it created.
func (s *classSuite) prepare(ctx context.Context) (*classObjects, error) {
	var class v1.DatabaseServerClass
	if err := s.client.Get(ctx, types.NamespacedName{Name: s.cfg.Class}, &class); err != nil {
		return nil, fmt.Errorf("DatabaseServerClass %q: %w", s.cfg.Class, err)
	}

	if err := ensureNamespace(ctx, s.client, s.cfg.Namespace, s.cfg.Timeouts.Deletion, &s.closer); err != nil {
		return nil, err
	}

	o := newClassObjects(&class, s.cfg, utilrand.String(5))
	var created []client.Object
	s.onClose(func(ctx context.Context) error {
		return s.deleteRun(ctx, created)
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

// newClassObjects builds the objects of the run with the ID run against
// class, the class under test. Each carries labelClassRun.
//
// The server of the copy class has the spec of the template when the class
// has settings, because the missing settings stop it. Without settings, it
// sets only the size form that the class does not read, so that it starts no
// database either. A class that reads either form and has no settings gets a
// second running server.
func newClassObjects(class *v1.DatabaseServerClass, cfg ClassConfig, run string) *classObjects {
	name := "conformance-" + run
	labels := map[string]string{labelClassRun: run}

	o := &classObjects{run: run, class: class, refused: map[client.Object]error{}}

	o.copy = &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: name + "-copy", Labels: labels},
		Spec:       *class.Spec.DeepCopy(),
	}
	if ref := o.copy.Spec.ParametersRef; ref != nil {
		ref.Name = ref.Name + "-missing-" + run
	}

	o.unserved = &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: name + "-unserved", Labels: labels},
		Spec:       v1.DatabaseServerClassSpec{Controller: unservedController},
	}

	server := func(suffix, class string, spec v1.DatabaseServerSpec) *v1.DatabaseServer {
		spec.Class = class
		spec.DatabaseServerConfig = name + suffix
		return &v1.DatabaseServer{
			ObjectMeta: metav1.ObjectMeta{Namespace: cfg.Namespace, Name: name + suffix, Labels: labels},
			Spec:       spec,
		}
	}

	template := *cfg.Server.DeepCopy()
	o.server = server("", class.Name, template)

	settingsSpec := *template.DeepCopy()
	if class.Spec.ParametersRef == nil && cfg.SizeForm != "" {
		settingsSpec = otherSizeForm(template, cfg.SizeForm)
	}
	o.settingsServer = server("-settings", o.copy.Name, settingsSpec)

	if cfg.SizeForm != "" {
		o.sizeServer = server("-size", class.Name, otherSizeForm(template, cfg.SizeForm))
	}

	o.unservedServer = server("-unserved", o.unserved.Name, *template.DeepCopy())
	o.orphanServer = server("-orphan", name+"-missing", *template.DeepCopy())

	return o
}

// otherSizeForm returns a copy of spec whose size sets only the form that is
// not form. It keeps the value of that form from spec when spec sets it.
func otherSizeForm(spec v1.DatabaseServerSpec, form SizeForm) v1.DatabaseServerSpec {
	out := *spec.DeepCopy()
	keep := out.Size
	if keep == nil {
		keep = &v1.DatabaseServerSize{}
	}

	switch form {
	case SizeFormResources:
		instanceClass := keep.InstanceClass
		if instanceClass == "" {
			instanceClass = "conformance.small"
		}
		out.Size = &v1.DatabaseServerSize{InstanceClass: instanceClass}
	default:
		resources := keep.Resources
		if resources == nil {
			resources = &v1.DatabaseServerResources{Requests: &v1.CPUAndMemory{
				CPU:    new(resource.MustParse("100m")),
				Memory: new(resource.MustParse("128Mi")),
			}}
		}
		out.Size = &v1.DatabaseServerSize{Resources: resources}
	}

	return out
}

// all returns the objects of the run in the order of their creation, the
// classes first.
func (o *classObjects) all() []client.Object {
	objs := []client.Object{o.copy, o.unserved, o.server, o.settingsServer}
	if o.sizeServer != nil {
		objs = append(objs, o.sizeServer)
	}

	return append(objs, o.unservedServer, o.orphanServer)
}

// need returns the refusal of each of objs that the API server did not
// create, or nil when it created them all.
func (o *classObjects) need(objs ...client.Object) error {
	errs := make([]error, 0, len(objs))
	for _, obj := range objs {
		errs = append(errs, o.refused[obj])
	}

	return errors.Join(errs...)
}

// deleteRun deletes the objects that the run created: first the servers,
// then what a server left with an owner reference to it, then the classes.
// A class can wait for its servers, so the servers must be gone first. Each
// step waits within the Deletion timeout, and the error names each object
// that is still there.
func (s *classSuite) deleteRun(ctx context.Context, created []client.Object) error {
	var servers, classes []client.Object
	uids := map[types.UID]bool{}
	for _, obj := range created {
		if _, ok := obj.(*v1.DatabaseServer); ok {
			servers = append(servers, obj)
			uids[obj.GetUID()] = true
			continue
		}
		classes = append(classes, obj)
	}

	errs := []error{s.deleteAndWait(ctx, "the servers of the run to be gone", servers)}

	owned, err := s.ownedObjects(ctx, uids)
	errs = append(errs, err, s.deleteAndWait(ctx, "the objects of the servers of the run to be gone", owned))

	errs = append(errs, s.deleteAndWait(ctx, "the classes of the run to be gone", classes))

	return errors.Join(errs...)
}

// deleteAndWait deletes each of objs that still has its UID, and waits within
// the Deletion timeout until they are gone. An object of the same name with
// another UID stays.
func (s *classSuite) deleteAndWait(ctx context.Context, what string, objs []client.Object) error {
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

	errs = append(errs, waitFor(ctx, s.cfg.Timeouts.Deletion, what, func(ctx context.Context) error {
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

// gone says whether obj is deleted, or replaced by an object of the same name
// with another UID.
func (s *classSuite) gone(ctx context.Context, obj client.Object) (bool, error) {
	current, ok := obj.DeepCopyObject().(client.Object)
	if !ok {
		return false, fmt.Errorf("%s is not a client.Object", describe(obj))
	}

	err := s.client.Get(ctx, client.ObjectKeyFromObject(obj), current)
	switch {
	case apierrors.IsNotFound(err):
		return true, nil
	case err != nil:
		return false, fmt.Errorf("getting %s: %w", describe(obj), err)
	}

	return current.GetUID() != obj.GetUID(), nil
}

// ownedObjects lists the Secrets and the DatabaseServerConfigs in the
// namespace of the run that hold an owner reference to one of uids.
func (s *classSuite) ownedObjects(ctx context.Context, uids map[types.UID]bool) ([]client.Object, error) {
	if len(uids) == 0 {
		return nil, nil
	}

	var contracts v1.DatabaseServerConfigList
	if err := s.client.List(ctx, &contracts, client.InNamespace(s.cfg.Namespace)); err != nil {
		return nil, fmt.Errorf("listing the DatabaseServerConfigs of the namespace %s: %w", s.cfg.Namespace, err)
	}

	var secrets corev1.SecretList
	if err := s.client.List(ctx, &secrets, client.InNamespace(s.cfg.Namespace)); err != nil {
		return nil, fmt.Errorf("listing the Secrets of the namespace %s: %w", s.cfg.Namespace, err)
	}

	ownedByRun := func(obj client.Object) bool {
		return slices.ContainsFunc(obj.GetOwnerReferences(), func(ref metav1.OwnerReference) bool {
			return uids[ref.UID]
		})
	}

	var owned []client.Object
	for i := range contracts.Items {
		if ownedByRun(&contracts.Items[i]) {
			owned = append(owned, &contracts.Items[i])
		}
	}
	for i := range secrets.Items {
		if ownedByRun(&secrets.Items[i]) {
			owned = append(owned, &secrets.Items[i])
		}
	}

	return owned, nil
}

// describe names obj with its kind, and with its namespace when it has one,
// for example "the DatabaseServer orders/conformance-x7k2p".
func describe(obj client.Object) string {
	kind := "object"
	switch obj.(type) {
	case *v1.DatabaseServerClass:
		kind = "DatabaseServerClass"
	case *v1.DatabaseServer:
		kind = "DatabaseServer"
	case *v1.DatabaseServerConfig:
		kind = "DatabaseServerConfig"
	case *corev1.Secret:
		kind = "Secret"
	}

	if obj.GetNamespace() == "" {
		return "the " + kind + " " + obj.GetName()
	}

	return "the " + kind + " " + obj.GetNamespace() + "/" + obj.GetName()
}
