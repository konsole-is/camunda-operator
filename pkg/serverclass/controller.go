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

package serverclass

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
)

// Controller is a class controller: its name, the kind of its settings
// object, and the class and server kinds that it serves. Name is the value of
// spec.controller of each class that it serves and the name of its finalizer.
type Controller struct {
	Name     string
	Settings schema.GroupKind
	Classes  Classes
	Servers  Servers
}

// Classes names a class kind: a prototype to read one, the list to read, and
// how to reduce one object of it to a Class.
type Classes struct {
	New  func() client.Object
	List func() client.ObjectList
	// Of returns false when the object is not of the class kind.
	Of func(client.Object) (Class, bool)
}

// Servers names the server kind of a class kind: a prototype for the index,
// the list to read, the cache index on the class name, and how to read the
// class name of a server.
type Servers struct {
	New   func() client.Object
	List  func() client.ObjectList
	Field string
	// ClassOf returns the name of the class of a server, or the empty string
	// when the object names no class or is not of the server kind.
	ClassOf func(client.Object) string
}

// Serves reports whether the spec.controller of the class is k.Name.
func (k Controller) Serves(c Class) bool {
	return c.Controller == k.Name
}

// PointsTo reports whether k serves the class and its parametersRef names
// the settings object called name, of the kind k.Settings.
func (k Controller) PointsTo(c Class, name string) bool {
	ref := c.ParametersRef

	return k.Serves(c) && ref != nil &&
		ref.Group == k.Settings.Group && ref.Kind == k.Settings.Kind && ref.Name == name
}

// SettingsName returns the name of the settings object of the class. It
// returns "" for a class with no parametersRef. A ref of another group or kind
// than k.Settings returns a failure with reason v1.ReasonInvalidParameters,
// whose message says that k reads only k.Settings.
func (k Controller) SettingsName(c Class) (string, *conditions.PreCheckFailure) {
	ref := c.ParametersRef
	if ref == nil {
		return "", nil
	}

	if ref.Group != k.Settings.Group || ref.Kind != k.Settings.Kind {
		return "", &conditions.PreCheckFailure{
			Reason: v1.ReasonInvalidParameters,
			Message: fmt.Sprintf(
				"parametersRef names kind %s of group %s. The controller %s reads only %s of group %s",
				ref.Kind, ref.Group, k.Name, k.Settings.Kind, k.Settings.Group,
			),
		}
	}

	return ref.Name, nil
}

// ReadSettings reads the settings object of class c into settings. It
// returns false for a class with no parametersRef. A ref of another group or
// kind than k.Settings, and a settings object that does not exist, return a
// *conditions.PreCheckFailure with reason v1.ReasonInvalidParameters. Any
// other error is a failed read.
func (k Controller) ReadSettings(ctx context.Context, r client.Reader, c Class, settings client.Object) (bool, error) {
	name, failure := k.SettingsName(c)
	if failure != nil {
		return false, failure
	}
	if name == "" {
		return false, nil
	}

	if err := r.Get(ctx, client.ObjectKey{Name: name}, settings); err != nil {
		if apierrors.IsNotFound(err) {
			return false, &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidParameters,
				Message: fmt.Sprintf("%s %q not found", k.Settings.Kind, name),
			}
		}

		return false, fmt.Errorf("reading %s %q: %w", k.Settings.Kind, name, err)
	}

	return true, nil
}

// Served reads the class called name and returns it with true when k serves
// it. A class that does not exist, or that another controller serves, returns
// false. Any error is a failed read.
func (k Controller) Served(ctx context.Context, r client.Reader, name string) (Class, bool, error) {
	obj := k.Classes.New()
	if err := r.Get(ctx, client.ObjectKey{Name: name}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return Class{}, false, nil
		}

		return Class{}, false, fmt.Errorf("reading the class %q: %w", name, err)
	}

	class, ok := k.Classes.Of(obj)
	if !ok || !k.Serves(class) {
		return Class{}, false, nil
	}

	return class, true, nil
}

// Index checks k and registers the index k.Servers.Field on mgr, once for each
// manager. Call it in the SetupWithManager of each controller that lists the
// servers of a class.
func (k Controller) Index(mgr ctrl.Manager) error {
	if err := k.check(); err != nil {
		return err
	}

	return refindex.EnsureClassIndex(mgr, k.Servers.New(), k.Servers.Field, k.Servers.ClassOf)
}

func (k Controller) check() error {
	for _, f := range []struct {
		field   string
		missing bool
	}{
		{"Name", k.Name == ""},
		{"Settings.Kind", k.Settings.Kind == ""},
		{"Classes.New", k.Classes.New == nil},
		{"Classes.List", k.Classes.List == nil},
		{"Classes.Of", k.Classes.Of == nil},
		{"Servers.New", k.Servers.New == nil},
		{"Servers.List", k.Servers.List == nil},
		{"Servers.Field", k.Servers.Field == ""},
		{"Servers.ClassOf", k.Servers.ClassOf == nil},
	} {
		if f.missing {
			return fmt.Errorf("class controller %q: %s is not set", k.Name, f.field)
		}
	}

	if _, ok := k.Classes.Of(k.Classes.New()); !ok {
		return fmt.Errorf("class controller %q: Classes.Of refuses the object of Classes.New", k.Name)
	}

	return nil
}
