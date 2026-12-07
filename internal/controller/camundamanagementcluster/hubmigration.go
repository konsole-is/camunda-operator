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
// reconcile renders, with the input in that the reconcile resolved. It writes
// what the step relies on before any component applies: that the plane ran
// Web Modeler, the database of the move, and Migrating before Hub starts the
// migration. It also takes off a backup annotation that no move waits for.
//
// The reads go through APIReader. The caches of the operator hold only the
// objects that carry its managed-by label, and the pods and the ReplicaSets
// carry the discovery labels alone.
func (r *Reconciler) hubMigration(
	ctx context.Context,
	rec component.ReconcileContext,
	mc *v1.CamundaManagementCluster,
	in components.Input,
) (components.HubMigration, error) {
	hub := in.Databases.Hub
	seen := components.HubObservation{HubSecretsUnread: components.HubSecretsUnread(in)}
	if components.HubMoveObserved(mc, hub) {
		var err error
		if mc.Spec.Hub != nil {
			if seen.WebModeler, _, err = r.restapiWriters(
				ctx, mc, "Web Modeler", components.WebModelerRestapiName(mc), components.WebModelerRestapiPodLabels(mc),
			); err != nil {
				return components.HubMigration{}, err
			}
		}
		if seen.Hub, seen.HubPods, err = r.restapiWriters(
			ctx, mc, "Hub", components.HubRestapiName(mc), components.HubRestapiPodLabels(mc),
		); err != nil {
			return components.HubMigration{}, err
		}
	}

	// A lost write at the end of the pass would let Hub migrate without a
	// backup.
	if components.RecordWebModeler(mc, seen.WebModeler) {
		if err := component.FlushStatus(ctx, rec); err != nil {
			return components.HubMigration{}, fmt.Errorf("recording that the plane ran Web Modeler: %w", err)
		}
	}
	if components.SpentHubBackup(mc, hub) {
		if err := r.removeAnnotation(ctx, mc, components.HubMigrationBackupAnnotation); err != nil {
			return components.HubMigration{}, err
		}
	}
	// A lost write at the end of the pass would make a later pass remove the
	// annotation that confirms a backup of the new database.
	if components.AimHubMove(mc, hub) {
		if err := component.FlushStatus(ctx, rec); err != nil {
			return components.HubMigration{}, fmt.Errorf("recording the database of the move: %w", err)
		}
	}

	step := components.DecideHubMigration(mc, in.Databases, seen)
	// Without the record, a later pass without the annotation would stop the
	// migration pod in the middle of the migration.
	if step.Phase == components.HubPhaseMigrate && step.Record != recordedPhase(mc) {
		if mc.Status.Hub == nil {
			mc.Status.Hub = &v1.HubStatus{}
		}
		mc.Status.Hub.Migration, mc.Status.Hub.MigrationDatabaseAddress = step.Record, step.Target
		if err := component.FlushStatus(ctx, rec); err != nil {
			return components.HubMigration{}, fmt.Errorf("recording the start of the migration: %w", err)
		}
	}

	return step, nil
}

// recordedPhase returns status.hub.migration of mc.
func recordedPhase(mc *v1.CamundaManagementCluster) v1.HubMigrationPhase {
	if mc.Status.Hub == nil {
		return ""
	}

	return mc.Status.Hub.Migration
}

// restapiWriters reads the restapi Deployment called name of the
// application app of mc, and the ReplicaSets and the pods that selector
// selects. It returns RestapiWriters of them, and the pods.
func (r *Reconciler) restapiWriters(
	ctx context.Context,
	mc *v1.CamundaManagementCluster,
	app, name string,
	selector map[string]string,
) ([]string, []corev1.Pod, error) {
	var restapi *appsv1.Deployment
	var deployment appsv1.Deployment
	switch err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: mc.Namespace, Name: name}, &deployment); {
	case err == nil:
		restapi = &deployment
	case !apierrors.IsNotFound(err):
		return nil, nil, fmt.Errorf("reading the %s Deployment: %w", app, err)
	}

	var sets appsv1.ReplicaSetList
	if err := r.APIReader.List(
		ctx, &sets, client.InNamespace(mc.Namespace), client.MatchingLabels(selector),
	); err != nil {
		return nil, nil, fmt.Errorf("listing the %s ReplicaSets: %w", app, err)
	}

	var pods corev1.PodList
	if err := r.APIReader.List(
		ctx, &pods, client.InNamespace(mc.Namespace), client.MatchingLabels(selector),
	); err != nil {
		return nil, nil, fmt.Errorf("listing the %s pods: %w", app, err)
	}

	return components.RestapiWriters(restapi, sets.Items, pods.Items), pods.Items, nil
}

// stepCondition returns the condition that a step of the move on mc reports
// on, and the component that owns it: HubReady on a plane with spec.hub, and
// WebModelerReady otherwise.
func stepCondition(mc *v1.CamundaManagementCluster) (string, string) {
	if mc.Spec.Hub == nil {
		return v1.ConditionWebModelerReady, components.ComponentWebModeler
	}

	return v1.ConditionHubReady, components.ComponentHub
}

// clearHubMigration removes the stepCondition that a step of the move staged
// on an earlier pass, when step reports nothing. The component would
// otherwise time its grace period from the transition time of that
// condition, and read Down at once after a long migration.
func clearHubMigration(mc *v1.CamundaManagementCluster, step components.HubMigration) {
	if step.Reason != "" {
		return
	}

	condition, _ := stepCondition(mc)
	if staged := meta.FindStatusCondition(mc.Status.Conditions, condition); staged != nil &&
		hubMigrationReasons[staged.Reason] {
		meta.RemoveStatusCondition(mc.GetStatusConditions(), condition)
	}
}

// stageHubMigration reports a step of the move on the stepCondition of mc,
// over the condition that its component staged, and leaves that condition
// alone when the step reports nothing. prior is that condition as the server
// held it at the start of the reconcile.
//
// The component stages a condition of its own on every pass, so a step that
// replaces a True one would move the transition time on each pass, and each
// status write would start another reconcile. The step keeps the time of a
// prior False condition instead.
func stageHubMigration(mc *v1.CamundaManagementCluster, step components.HubMigration, prior *metav1.Condition) {
	if step.Reason == "" {
		return
	}

	condition, _ := stepCondition(mc)
	staged := metav1.Condition{
		Type:               condition,
		Status:             metav1.ConditionFalse,
		Reason:             step.Reason,
		Message:            conditions.BoundMessage(step.Message),
		ObservedGeneration: mc.GetGeneration(),
	}
	meta.SetStatusCondition(mc.GetStatusConditions(), staged)
	// The Hub component stamps a new time on a condition that it took over from
	// a step, and SetStatusCondition keeps that time while the status stays
	// False.
	if prior != nil && prior.Status == metav1.ConditionFalse {
		meta.FindStatusCondition(mc.Status.Conditions, condition).LastTransitionTime = prior.LastTransitionTime
	}
}
