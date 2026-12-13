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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// Accepted returns the Accepted condition of a class at the given generation.
// A nil failure gives True, with the message that the controller called
// controller serves the class. A failure gives False with its reason and
// message.
func Accepted(controller string, generation int64, failure *conditions.PreCheckFailure) metav1.Condition {
	if failure != nil {
		return metav1.Condition{
			Type:               v1.ConditionAccepted,
			Status:             metav1.ConditionFalse,
			Reason:             failure.Reason,
			Message:            failure.Message,
			ObservedGeneration: generation,
		}
	}

	return metav1.Condition{
		Type:               v1.ConditionAccepted,
		Status:             metav1.ConditionTrue,
		Reason:             v1.ReasonAccepted,
		Message:            "The controller " + controller + " serves the class",
		ObservedGeneration: generation,
	}
}
