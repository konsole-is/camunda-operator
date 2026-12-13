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

package cloudnativepg

import (
	"context"
	"fmt"

	"github.com/robfig/cron/v3"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

const (
	// ControllerName is the class controller identifier of the CloudNativePG
	// controller: the value of spec.controller of each class that it serves.
	ControllerName = "camunda.io/cloudnative-pg"
	// ShippedClass is the name of the class that the operator creates at its
	// start when it does not exist.
	ShippedClass = "cloudnative-pg"
	// ShippedSettings is the name of the CloudNativePGSettings that the
	// shipped class points to. The operator creates it with the class.
	ShippedSettings = "default"
	// SettingsKind is the kind that the parametersRef of a CloudNativePG
	// class names, in the group of providersv1.
	SettingsKind = "CloudNativePGSettings"
)

// Controller is the class controller of CloudNativePG: it serves
// DatabaseServerClasses whose spec.controller is ControllerName, with
// CloudNativePGSettings, and their DatabaseServers.
var Controller = serverclass.Controller{
	Name:     ControllerName,
	Settings: schema.GroupKind{Group: providersv1.GroupVersion.Group, Kind: SettingsKind},
	Classes: serverclass.Classes{
		New:  func() client.Object { return &v1.DatabaseServerClass{} },
		List: func() client.ObjectList { return &v1.DatabaseServerClassList{} },
		Of: func(o client.Object) (serverclass.Class, bool) {
			class, ok := o.(*v1.DatabaseServerClass)
			if !ok {
				return serverclass.Class{}, false
			}
			return ClassOf(class), true
		},
	},
	Servers: serverclass.Servers{
		New:     func() client.Object { return &v1.DatabaseServer{} },
		List:    func() client.ObjectList { return &v1.DatabaseServerList{} },
		Field:   refindex.DatabaseServerClassField,
		ClassOf: refindex.DatabaseServerClass,
	},
}

// baseBackupScheduleParser reads a base backup schedule with the field set
// that CloudNativePG gives its own parser: seconds, minutes, hours, day of
// month, month, and day of week, where the parser also takes a value without
// the last field, plus the @ descriptors.
var baseBackupScheduleParser = cron.NewParser(
	cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.DowOptional |
		cron.Descriptor,
)

// AcceptClass returns the settings of a class of the CloudNativePG
// controller when the controller accepts the class. A class that it does not
// accept returns a *conditions.PreCheckFailure: the failures of
// ResolveSettings, or reason v1.ReasonInvalidSizes when a size offer fails
// serversize.Check. Any other error is a failed read. A server reads only the
// settings, so it resolves them with ResolveSettings and does not depend on
// the offers.
func AcceptClass(
	ctx context.Context,
	r client.Reader,
	class serverclass.Class,
) (*providersv1.CloudNativePGSettingsSpec, error) {
	settings, err := ResolveSettings(ctx, r, class)
	if err != nil {
		return nil, err
	}

	if failure := class.CheckSizes(); failure != nil {
		return nil, failure
	}

	return settings, nil
}

// ClassOf returns what a class controller reads of class.
func ClassOf(class *v1.DatabaseServerClass) serverclass.Class {
	return serverclass.Class{
		Controller:    class.Spec.Controller,
		ParametersRef: class.Spec.ParametersRef,
		Sizes:         class.Spec.Sizes,
	}
}

// ResolveSettings returns the settings that class points to. A class with no
// parametersRef has none. A reference to another group or kind, a settings
// object that does not exist, or a base backup schedule that CloudNativePG
// cannot read returns a *conditions.PreCheckFailure with reason
// v1.ReasonInvalidParameters. Any other error is a failed read.
func ResolveSettings(
	ctx context.Context,
	r client.Reader,
	class serverclass.Class,
) (*providersv1.CloudNativePGSettingsSpec, error) {
	name, failure := Controller.SettingsName(class)
	if failure != nil {
		return nil, failure
	}
	if name == "" {
		return nil, nil
	}

	var settings providersv1.CloudNativePGSettings
	if err := r.Get(ctx, client.ObjectKey{Name: name}, &settings); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidParameters,
				Message: fmt.Sprintf("%s %q not found", SettingsKind, name),
			}
		}

		return nil, fmt.Errorf("reading %s %q: %w", SettingsKind, name, err)
	}

	if archive := settings.Spec.Archive; archive != nil && archive.BaseBackupSchedule != "" {
		if err := checkBaseBackupSchedule(archive.BaseBackupSchedule); err != nil {
			return nil, &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidParameters,
				Message: fmt.Sprintf("%s %q: %v", SettingsKind, name, err),
			}
		}
	}

	return &settings.Spec, nil
}

// checkBaseBackupSchedule rejects a schedule that CloudNativePG cannot read.
//
// The pattern on the field bounds every field of the schedule, and a pattern
// cannot compare the two ends of a range. A range that reads downward, such as
// FRI-MON or 23-1, therefore passes admission. CloudNativePG refuses it when
// it reads the ScheduledBackup, so base backups stop while the server goes on
// offering point-in-time recovery. Reading it here puts the refusal on a
// condition, before anything is applied.
func checkBaseBackupSchedule(schedule string) error {
	if _, err := baseBackupScheduleParser.Parse(schedule); err != nil {
		return fmt.Errorf(
			"archive.baseBackupSchedule %q is not a schedule CloudNativePG can read: %w",
			schedule, err,
		)
	}

	return nil
}
