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

package v1

// The condition vocabulary of a class. A class controller outside this
// operator reports the same type and reasons.
// +tsconditions:kinds=DatabaseServerClass,SearchServerClass
const (
	// ConditionAccepted reports whether the controller that the class names
	// can serve the class.
	ConditionAccepted = "Accepted"
	// ReasonAccepted is the Accepted reason when the controller serves the
	// class.
	ReasonAccepted = "Accepted"
	// ReasonInvalidParameters is the Accepted reason when parametersRef names
	// a settings object that is missing, of a kind that the controller does
	// not read, or that holds a value the controller cannot use.
	ReasonInvalidParameters = "InvalidParameters"
	// ReasonInvalidSizes is the Accepted reason when a size offer of the
	// class has a negative amount, or a limit that is less than its request.
	ReasonInvalidSizes = "InvalidSizes"
)
