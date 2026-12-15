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

package ownedchild

import "github.com/sourcehawk/operator-component-framework/pkg/component/concepts"

// TakenGuard returns a guard that blocks a resource while its name is not the
// component's to apply. reason says why, and it is empty when the name is the
// component's.
//
// component.BlockOnForeignController covers an object that another owner
// controls. This guard covers the cases it does not, such as an object that
// nothing controls, which the apply would otherwise rewrite and adopt.
func TakenGuard[T any](reason string) func(T) (concepts.GuardStatusWithReason, error) {
	return func(T) (concepts.GuardStatusWithReason, error) {
		if reason == "" {
			return concepts.GuardStatusWithReason{Status: concepts.GuardStatusUnblocked}, nil
		}

		return concepts.GuardStatusWithReason{
			Status: concepts.GuardStatusBlocked,
			Reason: reason,
		}, nil
	}
}
