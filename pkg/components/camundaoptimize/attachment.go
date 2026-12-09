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
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// AttachmentHolder returns the CamundaOptimize of optimizes that holds the
// attachment to the CamundaCluster called cluster: the oldest one that names
// it, and among equally old ones the one whose name sorts first. It returns
// nil when none names the cluster. optimizes are the CamundaOptimizes of the
// namespace of the cluster, under deletion included, because one under
// deletion keeps the attachment until its finalizer is done. Only the holder
// runs Optimize, so every reader of the attachment uses this election.
func AttachmentHolder(optimizes []v1.CamundaOptimize, cluster string) *v1.CamundaOptimize {
	var holder *v1.CamundaOptimize
	for i := range optimizes {
		candidate := &optimizes[i]
		if candidate.Spec.ClusterRef.Name != cluster {
			continue
		}
		if holder == nil || olderThan(candidate, holder) {
			holder = candidate
		}
	}

	return holder
}

// olderThan reports whether a was created before b, with the name breaking a
// tie. Two objects created in the same second are common, so the tie-break
// must be deterministic.
func olderThan(a, b *v1.CamundaOptimize) bool {
	if !a.CreationTimestamp.Equal(&b.CreationTimestamp) {
		return a.CreationTimestamp.Before(&b.CreationTimestamp)
	}

	return a.Name < b.Name
}
