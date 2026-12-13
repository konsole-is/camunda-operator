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
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/runtime/schema"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

// Class is what a class controller reads of a class, whatever its kind.
type Class struct {
	Name          string
	Controller    string
	ParametersRef *v1.ClassParametersRef
	Sizes         []v1.ServerSizeOffer
}

// Serves reports whether the controller called controller serves the class.
func (c Class) Serves(controller string) bool {
	return c.Controller == controller
}

// PointsTo reports whether the class is served by controller and its
// parametersRef names the settings object called name, of the kind settings.
func (c Class) PointsTo(controller string, settings schema.GroupKind, name string) bool {
	ref := c.ParametersRef

	return c.Serves(controller) && ref != nil &&
		ref.Group == settings.Group && ref.Kind == settings.Kind && ref.Name == name
}

// SettingsName returns the name of the settings object of the class. It
// returns "" for a class with no parametersRef. A ref of another group or kind
// than settings returns a failure with reason v1.ReasonInvalidParameters,
// whose message says that the controller called controller reads only
// settings.
func (c Class) SettingsName(controller string, settings schema.GroupKind) (string, *conditions.PreCheckFailure) {
	ref := c.ParametersRef
	if ref == nil {
		return "", nil
	}

	if ref.Group != settings.Group || ref.Kind != settings.Kind {
		return "", &conditions.PreCheckFailure{
			Reason: v1.ReasonInvalidParameters,
			Message: fmt.Sprintf(
				"parametersRef names kind %s of group %s. The controller %s reads only %s of group %s",
				ref.Kind, ref.Group, controller, settings.Kind, settings.Group,
			),
		}
	}

	return ref.Name, nil
}

// CheckSizes returns a failure with reason v1.ReasonInvalidSizes that names
// each size offer that serversize.Check refuses, or nil when it refuses none.
func (c Class) CheckSizes() *conditions.PreCheckFailure {
	var problems []string
	for _, offer := range c.Sizes {
		if err := serversize.Check(offer.Size); err != nil {
			problems = append(problems, fmt.Sprintf("Size offer %q: %v.", offer.Name, err))
		}
	}

	if len(problems) == 0 {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason:  v1.ReasonInvalidSizes,
		Message: strings.Join(problems, " "),
	}
}
