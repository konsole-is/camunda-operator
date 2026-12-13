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
	"errors"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// Accepted returns the Accepted condition of a class at the given generation
// from err, the result of the check that accepts it. A nil err gives True and
// a *conditions.PreCheckFailure gives False with its reason and message. Any
// other error comes back.
func (k Controller) Accepted(generation int64, err error) (metav1.Condition, error) {
	var failure *conditions.PreCheckFailure
	if err != nil && !errors.As(err, &failure) {
		return metav1.Condition{}, err
	}

	if failure != nil {
		return metav1.Condition{
			Type:               v1.ConditionAccepted,
			Status:             metav1.ConditionFalse,
			Reason:             failure.Reason,
			Message:            failure.Message,
			ObservedGeneration: generation,
		}, nil
	}

	return metav1.Condition{
		Type:               v1.ConditionAccepted,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonAccepted,
		Message:            "The controller " + k.Name + " serves the class",
		ObservedGeneration: generation,
	}, nil
}
