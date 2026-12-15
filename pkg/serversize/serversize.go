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

// Package serversize checks the size of a server of any class by the rules that
// its schema states, and maps its resources to the resources of a container.
package serversize

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// InstanceClassPattern is the pattern that size.instanceClass must match. The
// marker on the field in api/v1 states the same pattern.
const InstanceClassPattern = `^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$`

// InstanceClassMaxLength is the most characters that size.instanceClass can
// have. The marker on the field in api/v1 states the same length.
const InstanceClassMaxLength = 63

var instanceClassFormat = regexp.MustCompile(InstanceClassPattern)

// Check returns an error when the schema of a server refuses size: a
// size with neither resources nor instanceClass, an instanceClass that is
// longer than InstanceClassMaxLength or does not match InstanceClassPattern, a
// negative CPU or memory amount, in a request or a limit, or a limit that is
// less than the request of the same resource. The message names each problem.
// Zero is a valid amount.
func Check(size v1.ServerSize) error {
	if size.Resources == nil && size.InstanceClass == "" {
		return errors.New("size needs resources, instanceClass, or both")
	}

	problems := []string{instanceClassProblem(size.InstanceClass)}
	if r := size.Resources; r != nil {
		requests, limits := r.Requests, r.Limits
		if requests == nil {
			requests = &v1.CPUAndMemory{}
		}
		if limits == nil {
			limits = &v1.CPUAndMemory{}
		}

		problems = append(
			problems,
			negative("CPU request", requests.CPU),
			negative("memory request", requests.Memory),
			negative("CPU limit", limits.CPU),
			negative("memory limit", limits.Memory),
			limitBelowRequest("CPU", requests.CPU, limits.CPU),
			limitBelowRequest("memory", requests.Memory, limits.Memory),
		)
	}
	problems = slices.DeleteFunc(problems, func(p string) bool { return p == "" })

	if len(problems) == 0 {
		return nil
	}

	return errors.New(strings.Join(problems, ", and "))
}

// instanceClassProblem returns the problem of an instance class that is too
// long or of the wrong shape, or "" when there is none. An empty class has
// none.
func instanceClassProblem(class string) string {
	switch {
	case class == "":
		return ""
	case len(class) > InstanceClassMaxLength:
		return fmt.Sprintf(
			"instanceClass is %d characters long, and the most is %d",
			len(class),
			InstanceClassMaxLength,
		)
	case !instanceClassFormat.MatchString(class):
		return fmt.Sprintf("instanceClass %q does not match %s", class, InstanceClassPattern)
	}

	return ""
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

// Requirements maps the resources of a server size to the resources of a
// container. size must not be nil. It keeps only cpu and memory, and leaves
// out a list that sets neither.
func Requirements(size *v1.ServerResources) *corev1.ResourceRequirements {
	return &corev1.ResourceRequirements{
		Requests: resourceList(size.Requests),
		Limits:   resourceList(size.Limits),
	}
}

func resourceList(amounts *v1.CPUAndMemory) corev1.ResourceList {
	if amounts == nil || (amounts.CPU == nil && amounts.Memory == nil) {
		return nil
	}

	list := corev1.ResourceList{}
	if amounts.CPU != nil {
		list[corev1.ResourceCPU] = amounts.CPU.DeepCopy()
	}
	if amounts.Memory != nil {
		list[corev1.ResourceMemory] = amounts.Memory.DeepCopy()
	}

	return list
}
