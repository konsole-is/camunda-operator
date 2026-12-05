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

package camundaoptimize

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The oldest CamundaOptimize that names a cluster holds its attachment, and
// the name breaks a tie, so every reader elects the same one. One that names
// another cluster takes no part.
func TestAttachmentHolder(t *testing.T) {
	t.Parallel()

	optimize := func(name, cluster string, created int64) v1.CamundaOptimize {
		o := v1.CamundaOptimize{}
		o.Name = name
		o.CreationTimestamp = metav1.Unix(created, 0)
		o.Spec.ClusterRef = v1.ClusterRef{Name: cluster}

		return o
	}
	optimizes := []v1.CamundaOptimize{
		optimize("c", "prod", 200),
		optimize("b", "prod", 100),
		optimize("a", "prod", 100),
		optimize("old", "staging", 1),
	}

	holder := AttachmentHolder(optimizes, "prod")
	require.NotNil(t, holder)
	assert.Equal(t, "a", holder.Name)

	assert.Equal(t, "old", AttachmentHolder(optimizes, "staging").Name)
	assert.Nil(t, AttachmentHolder(optimizes, "missing"))
}
