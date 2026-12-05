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

	"github.com/sourcehawk/operator-component-framework/pkg/component"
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

// hubMigrationReasons are the reasons that a step of the move from Web
// Modeler to Hub stages on HubReady. The Hub component has no prerequisite, so
// PrerequisiteNotMet on HubReady comes from the move alone.
var hubMigrationReasons = map[string]bool{
	string(component.PrerequisiteNotMet): true,
	v1.ReasonAwaitingBackup:              true,
	v1.ReasonMigrating:                   true,
}

// hubMigration decides the step of the move from Web Modeler to Hub that this
// reconcile renders, with the resolved databases of mc. It writes what the
// step relies on before any component applies: the database that Web Modeler
// runs on, and Migrating before Hub starts the migration. It also takes off a
// backup annotation that no move waits for.
//
// The reads go through APIReader. The caches of the operator hold only the
// objects that carry its managed-by label, and the pods and the ReplicaSets
// carry the discovery labels alone.
func (r *Reconciler) hubMigration(
	ctx context.Context,
	rec component.ReconcileContext,
	mc *v1.CamundaManagementCluster,
	databases components.Databases,
) (components.HubMigration, error) {
	var seen components.HubObservation
	var writers []corev1.PodSpec
	if mc.Spec.Hub != nil {
		var err error
		if writers, seen.WebModeler, err = r.webModelerWriters(ctx, mc); err != nil {
			return components.HubMigration{}, err
		}
	}

	// A lost write at the end of the pass would let Hub migrate, without a
	// backup, a database that the record does not name.
	if components.SetWebModelerDatabase(mc, databases, writers) {
		if err := component.FlushStatus(ctx, rec); err != nil {
			return components.HubMigration{}, fmt.Errorf("recording the database of Web Modeler: %w", err)
		}
	}

	if components.SpentHubBackup(mc, databases.Hub) {
		if err := r.removeAnnotation(ctx, mc, components.HubMigrationBackupAnnotation); err != nil {
			return components.HubMigration{}, err
		}
	}
	if components.RetargetHubMove(mc, databases.Hub) {
		if err := component.FlushStatus(ctx, rec); err != nil {
			return components.HubMigration{}, fmt.Errorf("recording the database that Hub moves to: %w", err)
		}
	}

	if components.HubMigrationPending(mc, databases.Hub) {
		restapi, sets, pods, err := r.restapiObjects(
			ctx, mc, "Hub", components.HubRestapiName(mc), components.HubRestapiPodLabels(mc),
		)
		if err != nil {
			return components.HubMigration{}, err
		}
		seen.Hub = components.RestapiWriters(restapi, sets, pods)
		seen.HubPods = pods
	}

	step := components.DecideHubMigration(mc, databases, seen)
	// Without the record, a later pass without the annotation would stop the
	// migration pod in the middle of the migration.
	if step.Phase == components.HubPhaseMigrate && mc.Status.Hub.Migration != v1.HubMigrationMigrating {
		mc.Status.Hub.Migration = v1.HubMigrationMigrating
		if err := component.FlushStatus(ctx, rec); err != nil {
			return components.HubMigration{}, fmt.Errorf("recording the start of the migration: %w", err)
		}
	}

	return step, nil
}

// webModelerWriters returns the pod specs and the names of the Web Modeler
// restapi Deployment, ReplicaSets, and pods of mc that can still write the Web
// Modeler database.
func (r *Reconciler) webModelerWriters(
	ctx context.Context,
	mc *v1.CamundaManagementCluster,
) ([]corev1.PodSpec, []string, error) {
	restapi, sets, pods, err := r.restapiObjects(
		ctx, mc, "Web Modeler", components.WebModelerRestapiName(mc), components.WebModelerRestapiPodLabels(mc),
	)
	if err != nil {
		return nil, nil, err
	}

	var specs []corev1.PodSpec
	if restapi != nil {
		specs = append(specs, restapi.Spec.Template.Spec)
	}
	for i := range sets {
		specs = append(specs, sets[i].Spec.Template.Spec)
	}
	for i := range pods {
		specs = append(specs, pods[i].Spec)
	}

	return specs, components.RestapiWriters(restapi, sets, pods), nil
}

// restapiObjects reads the restapi Deployment called name of the application
// app of mc, nil when it does not exist, and the ReplicaSets and the pods that
// selector selects.
func (r *Reconciler) restapiObjects(
	ctx context.Context,
	mc *v1.CamundaManagementCluster,
	app, name string,
	selector map[string]string,
) (*appsv1.Deployment, []appsv1.ReplicaSet, []corev1.Pod, error) {
	var restapi *appsv1.Deployment
	var deployment appsv1.Deployment
	switch err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: mc.Namespace, Name: name}, &deployment); {
	case err == nil:
		restapi = &deployment
	case !apierrors.IsNotFound(err):
		return nil, nil, nil, fmt.Errorf("reading the %s Deployment: %w", app, err)
	}

	var sets appsv1.ReplicaSetList
	if err := r.APIReader.List(
		ctx, &sets, client.InNamespace(mc.Namespace), client.MatchingLabels(selector),
	); err != nil {
		return nil, nil, nil, fmt.Errorf("listing the %s ReplicaSets: %w", app, err)
	}

	var pods corev1.PodList
	if err := r.APIReader.List(
		ctx, &pods, client.InNamespace(mc.Namespace), client.MatchingLabels(selector),
	); err != nil {
		return nil, nil, nil, fmt.Errorf("listing the %s pods: %w", app, err)
	}

	return restapi, sets.Items, pods.Items, nil
}

// clearHubMigration removes a HubReady that a step of the move staged on an
// earlier pass, when step reports nothing. The Hub component would otherwise
// time its grace period from the transition time of that condition, and read
// Down at once after a long migration.
func clearHubMigration(mc *v1.CamundaManagementCluster, step components.HubMigration) {
	if step.Reason != "" {
		return
	}

	if hub := meta.FindStatusCondition(mc.Status.Conditions, v1.ConditionHubReady); hub != nil &&
		hubMigrationReasons[hub.Reason] {
		meta.RemoveStatusCondition(mc.GetStatusConditions(), v1.ConditionHubReady)
	}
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
	meta.SetStatusCondition(mc.GetStatusConditions(), condition)
	// The Hub component stamps a new time on a condition that it took over from
	// a step, and SetStatusCondition keeps that time while the status stays
	// False.
	if prior != nil && prior.Status == metav1.ConditionFalse {
		meta.FindStatusCondition(mc.Status.Conditions, v1.ConditionHubReady).LastTransitionTime = prior.LastTransitionTime
	}
}
