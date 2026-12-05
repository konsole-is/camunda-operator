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

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// hubMigration decides the step of the move from Web Modeler to Hub that this
// reconcile renders. It reads what can still run Web Modeler, and the Hub pods
// that migrate the database, only while the move is pending.
//
// The reads go through APIReader. The caches of the operator hold only the
// objects that carry its managed-by label, and the pods and the ReplicaSets
// carry the discovery labels alone.
func (r *Reconciler) hubMigration(
	ctx context.Context,
	mc *v1.CamundaManagementCluster,
) (components.HubMigration, error) {
	if !components.HubMigrationPending(mc) {
		return components.DecideHubMigration(mc, nil, nil), nil
	}

	webModeler, err := r.webModelerWriters(ctx, mc)
	if err != nil {
		return components.HubMigration{}, err
	}

	var migration corev1.PodList
	if err := r.APIReader.List(
		ctx, &migration, client.InNamespace(mc.Namespace), client.MatchingLabels(components.HubMigrationPodLabels(mc)),
	); err != nil {
		return components.HubMigration{}, fmt.Errorf("listing the Hub migration pods: %w", err)
	}

	return components.DecideHubMigration(mc, webModeler, migration.Items), nil
}

// webModelerWriters names the Web Modeler restapi Deployment, ReplicaSets, and
// pods of mc that can still write the Web Modeler database.
func (r *Reconciler) webModelerWriters(ctx context.Context, mc *v1.CamundaManagementCluster) ([]string, error) {
	var restapi *appsv1.Deployment
	var deployment appsv1.Deployment
	key := client.ObjectKey{Namespace: mc.Namespace, Name: components.WebModelerRestapiName(mc)}
	switch err := r.APIReader.Get(ctx, key, &deployment); {
	case err == nil:
		restapi = &deployment
	case !apierrors.IsNotFound(err):
		return nil, fmt.Errorf("reading the Web Modeler Deployment: %w", err)
	}

	selector := components.WebModelerRestapiPodLabels(mc)
	var sets appsv1.ReplicaSetList
	if err := r.APIReader.List(
		ctx, &sets, client.InNamespace(mc.Namespace), client.MatchingLabels(selector),
	); err != nil {
		return nil, fmt.Errorf("listing the Web Modeler ReplicaSets: %w", err)
	}

	var pods corev1.PodList
	if err := r.APIReader.List(
		ctx, &pods, client.InNamespace(mc.Namespace), client.MatchingLabels(selector),
	); err != nil {
		return nil, fmt.Errorf("listing the Web Modeler pods: %w", err)
	}

	return components.WebModelerWriters(restapi, sets.Items, pods.Items), nil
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
