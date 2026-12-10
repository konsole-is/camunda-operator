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

package clusterstorage

import (
	"k8s.io/apimachinery/pkg/types"

	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// Cause is why the storage of a cluster does not resolve.
type Cause string

const (
	// CauseNoReference means that the cluster names no contract.
	CauseNoReference Cause = "NoReference"
	// CauseNotFound means that an object of the chain does not exist.
	CauseNotFound Cause = "NotFound"
	// CauseWrongKind means that the contract is not of the kind that the
	// caller requires.
	CauseWrongKind Cause = "WrongKind"
	// CauseUnknownEngine means that the SearchConfig names a search engine
	// that the operator does not support.
	CauseUnknownEngine Cause = "UnknownEngine"
	// CauseNoAddress means that the contract names no address that a claim
	// key can come from.
	CauseNoAddress Cause = "NoAddress"
)

// Failure is a state of the storage that the user corrects. Each caller maps
// it to a Ready reason of its own with PreCheck.
type Failure struct {
	Cause Cause
	// Object is the kind of the object that the failure names, such as
	// "DatabaseConfig".
	Object string
	// Key is that object.
	Key types.NamespacedName
	// Want is the kind that the caller requires. Set for CauseWrongKind only.
	Want Kind
	// Got is the kind of the contract. Set for CauseWrongKind only.
	Got Kind
	// Message says what is wrong, for a condition message.
	Message string
}

// PreCheck returns the pre-check failure with reason and the message of f.
func (f *Failure) PreCheck(reason string) *conditions.PreCheckFailure {
	return &conditions.PreCheckFailure{Reason: reason, Message: f.Message}
}
