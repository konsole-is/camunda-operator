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

package serversize_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

// amount returns a pointer to the parsed quantity s.
func amount(s string) *resource.Quantity {
	q := resource.MustParse(s)
	return &q
}

func TestCheckPassesAValidSize(t *testing.T) {
	t.Parallel()

	cases := map[string]v1.ServerSize{
		"no resources":                       {InstanceClass: "db.t4g.medium"},
		"resources without amounts":          {Resources: &v1.ServerResources{}},
		"an instance class of 63 characters": {InstanceClass: strings.Repeat("a", 63)},
		"requests only": {Resources: &v1.ServerResources{
			Requests: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
		}},
		"limits only": {Resources: &v1.ServerResources{
			Limits: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
		}},
		"a limit equal to its request": {Resources: &v1.ServerResources{
			Requests: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
			Limits:   &v1.CPUAndMemory{CPU: amount("1000m"), Memory: amount("2048Mi")},
		}},
		"a memory request without a memory limit": {Resources: &v1.ServerResources{
			Requests: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
			Limits:   &v1.CPUAndMemory{CPU: amount("2")},
		}},
		"zero amounts": {Resources: &v1.ServerResources{
			Requests: &v1.CPUAndMemory{CPU: amount("0"), Memory: amount("0")},
			Limits:   &v1.CPUAndMemory{CPU: amount("0"), Memory: amount("0")},
		}},
	}

	for name, size := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.NoError(t, serversize.Check(size))
		})
	}
}

func TestCheckNamesEachWrongAmount(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		size v1.ServerSize
		want string
	}{
		"cpu": {
			size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: amount("2")},
				Limits:   &v1.CPUAndMemory{CPU: amount("500m")},
			}},
			want: "the CPU limit 500m is less than the CPU request 2",
		},
		"memory": {
			size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{Memory: amount("2Gi")},
				Limits:   &v1.CPUAndMemory{Memory: amount("1Gi")},
			}},
			want: "the memory limit 1Gi is less than the memory request 2Gi",
		},
		"both": {
			size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: amount("2"), Memory: amount("2Gi")},
				Limits:   &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("1Gi")},
			}},
			want: "the CPU limit 1 is less than the CPU request 2, " +
				"and the memory limit 1Gi is less than the memory request 2Gi",
		},
		"no form": {
			size: v1.ServerSize{},
			want: "size needs resources, instanceClass, or both",
		},
		"an instance class with a character the pattern refuses": {
			size: v1.ServerSize{InstanceClass: "db_t4g"},
			want: `instanceClass "db_t4g" does not match ` + serversize.InstanceClassPattern,
		},
		"an uppercase instance class": {
			size: v1.ServerSize{InstanceClass: "DB.T4G.MEDIUM"},
			want: `instanceClass "DB.T4G.MEDIUM" does not match ` + serversize.InstanceClassPattern,
		},
		"an instance class of 64 characters": {
			size: v1.ServerSize{InstanceClass: strings.Repeat("a", 64)},
			want: "instanceClass is 64 characters long, and the most is 63",
		},
		"a negative request alone": {
			size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: amount("-1")},
			}},
			want: "the CPU request -1 is negative",
		},
		"a negative limit alone": {
			size: v1.ServerSize{Resources: &v1.ServerResources{
				Limits: &v1.CPUAndMemory{Memory: amount("-1Gi")},
			}},
			want: "the memory limit -1Gi is negative",
		},
		"a negative request and a negative limit": {
			size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{Memory: amount("-2Gi")},
				Limits:   &v1.CPUAndMemory{CPU: amount("-500m")},
			}},
			want: "the memory request -2Gi is negative, and the CPU limit -500m is negative",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := serversize.Check(c.size)

			require.Error(t, err)
			assert.Equal(t, c.want, err.Error())
		})
	}
}

func TestRequirementsKeepsCPUAndMemory(t *testing.T) {
	t.Parallel()

	got := serversize.Requirements(&v1.ServerResources{
		Requests: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
		Limits:   &v1.CPUAndMemory{Memory: amount("4Gi")},
	})

	want := &corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse("1"),
			corev1.ResourceMemory: resource.MustParse("2Gi"),
		},
		Limits: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("4Gi")},
	}
	assert.Equal(t, want, got)
}

func TestRequirementsLeavesOutAnEmptyList(t *testing.T) {
	t.Parallel()

	got := serversize.Requirements(&v1.ServerResources{Requests: &v1.CPUAndMemory{}})

	assert.Equal(t, &corev1.ResourceRequirements{}, got)
}
