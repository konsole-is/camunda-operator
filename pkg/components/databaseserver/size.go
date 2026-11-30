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

package databaseserver

import (
	"errors"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// CheckSizeLimits returns an error when a CPU or memory limit of
// size.resources is less than the request of the same resource. The message
// names each such resource with both amounts. A size without resources, and a
// resource with only a request or only a limit, pass.
func CheckSizeLimits(size v1.DatabaseServerSize) error {
	r := size.Resources
	if r == nil || r.Requests == nil || r.Limits == nil {
		return nil
	}

	var problems []string
	if p := limitBelowRequest("CPU", r.Requests.CPU, r.Limits.CPU); p != "" {
		problems = append(problems, p)
	}
	if p := limitBelowRequest("memory", r.Requests.Memory, r.Limits.Memory); p != "" {
		problems = append(problems, p)
	}

	if len(problems) == 0 {
		return nil
	}

	return errors.New(strings.Join(problems, ", and "))
}

// limitBelowRequest returns the problem of a limit that is less than its
// request, or "" when there is none.
func limitBelowRequest(name string, request, limit *resource.Quantity) string {
	if request == nil || limit == nil || limit.Cmp(*request) >= 0 {
		return ""
	}

	return "the " + name + " limit " + limit.String() + " is less than the " + name + " request " + request.String()
}
