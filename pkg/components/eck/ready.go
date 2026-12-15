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

package eck

import (
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// ReadyWithRepository returns the Ready condition of owner, aggregated from
// core, and stages repository, the SnapshotRepositoryReady condition, on
// owner. A repository that is not True turns a True Ready to False with its
// own reason and message, because a server whose backups cannot be written is
// not ready. A Ready that is False already keeps its reason. A zero repository
// means that owner has no bucket: the function then removes a
// SnapshotRepositoryReady condition left from an earlier bucket.
func ReadyWithRepository(
	owner component.OperatorCRD,
	repository metav1.Condition,
	core []*component.Component,
) metav1.Condition {
	ready := conditions.Aggregate(owner, core...)
	if repository.Type == "" {
		meta.RemoveStatusCondition(owner.GetStatusConditions(), v1.ConditionSnapshotRepositoryReady)
		return ready
	}

	meta.SetStatusCondition(owner.GetStatusConditions(), repository)
	if repository.Status == metav1.ConditionTrue || ready.Status != metav1.ConditionTrue {
		return ready
	}

	return conditions.Ready(metav1.ConditionFalse, repository.Reason, repository.Message, owner.GetGeneration())
}
