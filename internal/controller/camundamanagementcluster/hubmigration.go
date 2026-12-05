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

package camundamanagementcluster

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// hubMigration decides the step of the move from Web Modeler to Hub that this
// reconcile renders. It reads the Web Modeler restapi pods and the Hub pods
// that migrate the database only while the move is pending.
//
// The reads go through APIReader. The pod cache of the operator holds only
// the pods that carry its managed-by label, and these pods carry the discovery
// labels alone.
func (r *Reconciler) hubMigration(
	ctx context.Context,
	mc *v1.CamundaManagementCluster,
) (components.HubMigration, error) {
	if !components.HubMigrationPending(mc) {
		return components.DecideHubMigration(mc, nil, nil), nil
	}

	webModeler, err := r.listPods(ctx, mc, components.WebModelerRestapiPodLabels(mc))
	if err != nil {
		return components.HubMigration{}, fmt.Errorf("listing the Web Modeler pods: %w", err)
	}

	migration, err := r.listPods(ctx, mc, components.HubMigrationPodLabels(mc))
	if err != nil {
		return components.HubMigration{}, fmt.Errorf("listing the Hub migration pods: %w", err)
	}

	return components.DecideHubMigration(mc, webModeler, migration), nil
}

// listPods lists the pods of the namespace of mc that carry selector.
func (r *Reconciler) listPods(
	ctx context.Context,
	mc *v1.CamundaManagementCluster,
	selector map[string]string,
) ([]corev1.Pod, error) {
	var pods corev1.PodList
	if err := r.APIReader.List(
		ctx, &pods, client.InNamespace(mc.Namespace), client.MatchingLabels(selector),
	); err != nil {
		return nil, err
	}

	return pods.Items, nil
}

// stageHubMigration reports a step of the move on HubReady, over the
// condition that the Hub component staged, and leaves HubReady alone when
// the step reports nothing. prior is HubReady as the server held it at the
// start of the reconcile.
//
// The component stages a condition of its own on every pass, so a step that
// replaces a True one would move the transition time on each pass, and each
// status write would start another reconcile. The step keeps the time of a
// prior False condition instead.
func stageHubMigration(mc *v1.CamundaManagementCluster, step components.HubMigration, prior *metav1.Condition) {
	if step.Reason == "" {
		return
	}

	condition := metav1.Condition{
		Type:               v1.ConditionHubReady,
		Status:             metav1.ConditionFalse,
		Reason:             step.Reason,
		Message:            conditions.BoundMessage(step.Message),
		ObservedGeneration: mc.GetGeneration(),
	}
	if prior != nil && prior.Status == metav1.ConditionFalse {
		condition.LastTransitionTime = prior.LastTransitionTime
	}
	meta.SetStatusCondition(mc.GetStatusConditions(), condition)
}
