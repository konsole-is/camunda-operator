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

// Package serversize checks the size of a DatabaseServer by the rules that
// its schema states, for every class.
package serversize

import (
	"errors"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// Check returns an error when size.resources holds a negative CPU or
// memory amount, in a request or a limit, or a limit that is less than the
// request of the same resource. The message names each such amount. Zero is
// a valid amount. A size without resources passes.
func Check(size v1.DatabaseServerSize) error {
	r := size.Resources
	if r == nil {
		return nil
	}

	requests, limits := r.Requests, r.Limits
	if requests == nil {
		requests = &v1.CPUAndMemory{}
	}
	if limits == nil {
		limits = &v1.CPUAndMemory{}
	}

	problems := []string{
		negative("CPU request", requests.CPU),
		negative("memory request", requests.Memory),
		negative("CPU limit", limits.CPU),
		negative("memory limit", limits.Memory),
		limitBelowRequest("CPU", requests.CPU, limits.CPU),
		limitBelowRequest("memory", requests.Memory, limits.Memory),
	}
	problems = slices.DeleteFunc(problems, func(p string) bool { return p == "" })

	if len(problems) == 0 {
		return nil
	}

	return errors.New(strings.Join(problems, ", and "))
}

// negative returns the problem of an amount below zero, or "" when there is
// none.
func negative(name string, amount *resource.Quantity) string {
	if amount == nil || amount.Sign() >= 0 {
		return ""
	}

	return "the " + name + " " + amount.String() + " is negative"
}

// limitBelowRequest returns the problem of a limit that is less than its
// request, or "" when there is none.
func limitBelowRequest(name string, request, limit *resource.Quantity) string {
	if request == nil || limit == nil || limit.Cmp(*request) >= 0 {
		return ""
	}

	return "the " + name + " limit " + limit.String() + " is less than the " + name + " request " + request.String()
}
