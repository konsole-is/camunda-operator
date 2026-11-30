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

package databaseserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
)

// amount returns a pointer to the parsed quantity s.
func amount(s string) *resource.Quantity {
	q := resource.MustParse(s)
	return &q
}

func TestCheckSizePassesAValidSize(t *testing.T) {
	t.Parallel()

	cases := map[string]v1.DatabaseServerSize{
		"no resources": {InstanceClass: "db.t4g.medium"},
		"requests only": {Resources: &v1.DatabaseServerResources{
			Requests: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
		}},
		"limits only": {Resources: &v1.DatabaseServerResources{
			Limits: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
		}},
		"a limit equal to its request": {Resources: &v1.DatabaseServerResources{
			Requests: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
			Limits:   &v1.CPUAndMemory{CPU: amount("1000m"), Memory: amount("2048Mi")},
		}},
		"a memory request without a memory limit": {Resources: &v1.DatabaseServerResources{
			Requests: &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("2Gi")},
			Limits:   &v1.CPUAndMemory{CPU: amount("2")},
		}},
		"zero amounts": {Resources: &v1.DatabaseServerResources{
			Requests: &v1.CPUAndMemory{CPU: amount("0"), Memory: amount("0")},
			Limits:   &v1.CPUAndMemory{CPU: amount("0"), Memory: amount("0")},
		}},
	}

	for name, size := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.NoError(t, components.CheckSize(size))
		})
	}
}

func TestCheckSizeNamesEachWrongAmount(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		size v1.DatabaseServerSize
		want string
	}{
		"cpu": {
			size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Requests: &v1.CPUAndMemory{CPU: amount("2")},
				Limits:   &v1.CPUAndMemory{CPU: amount("500m")},
			}},
			want: "the CPU limit 500m is less than the CPU request 2",
		},
		"memory": {
			size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Requests: &v1.CPUAndMemory{Memory: amount("2Gi")},
				Limits:   &v1.CPUAndMemory{Memory: amount("1Gi")},
			}},
			want: "the memory limit 1Gi is less than the memory request 2Gi",
		},
		"both": {
			size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Requests: &v1.CPUAndMemory{CPU: amount("2"), Memory: amount("2Gi")},
				Limits:   &v1.CPUAndMemory{CPU: amount("1"), Memory: amount("1Gi")},
			}},
			want: "the CPU limit 1 is less than the CPU request 2, " +
				"and the memory limit 1Gi is less than the memory request 2Gi",
		},
		"a negative request alone": {
			size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Requests: &v1.CPUAndMemory{CPU: amount("-1")},
			}},
			want: "the CPU request -1 is negative",
		},
		"a negative limit alone": {
			size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Limits: &v1.CPUAndMemory{Memory: amount("-1Gi")},
			}},
			want: "the memory limit -1Gi is negative",
		},
		"a negative request and a negative limit": {
			size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Requests: &v1.CPUAndMemory{Memory: amount("-2Gi")},
				Limits:   &v1.CPUAndMemory{CPU: amount("-500m")},
			}},
			want: "the memory request -2Gi is negative, and the CPU limit -500m is negative",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := components.CheckSize(c.size)

			require.Error(t, err)
			assert.Equal(t, c.want, err.Error())
		})
	}
}
