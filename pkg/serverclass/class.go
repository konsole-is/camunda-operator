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

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

// Class is what a class controller reads of a class, whatever its kind.
type Class struct {
	Controller    string
	ParametersRef *v1.ClassParametersRef
	Sizes         []v1.ServerSizeOffer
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
