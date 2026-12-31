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
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
	appsv1 "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/images"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/keycloak"
)

type workloadVersion struct {
	app, name, container string
	target, previous     string
}

func planeWorkloads(mc *v1.CamundaManagementCluster) []workloadVersion {
	t := components.Versions(mc.Spec)
	p := mc.Status.Versions
	if p == nil {
		p = &v1.ManagementVersions{}
	}
	workloads := []workloadVersion{
		{"identity", components.IdentityName(mc), "identity", t.Identity, p.Identity},
		{"keycloak", components.KeycloakName(mc), "", t.Keycloak, p.Keycloak},
		{"console", components.ConsoleName(mc), "console", t.Console, p.Console},
		{"webModeler", components.WebModelerRestapiName(mc), "restapi", t.WebModeler, p.WebModeler},
		{"webModeler", components.WebModelerWebsocketsName(mc), "websockets", t.WebModeler, p.WebModeler},
		{"hub", components.HubRestapiName(mc), "restapi", t.Hub, p.Hub},
		{"hub", components.HubWebsocketsName(mc), "websockets", t.Hub, p.Hub},
	}
	if state := mc.Status.Downgrade; state != nil {
		for i, w := range workloads {
			if previous := state.Inactive[w.app]; previous != "" {
				workloads[i].previous = previous
			}
		}
	}
	return workloads
}

func (r *Reconciler) readWorkload(
	ctx context.Context,
	mc *v1.CamundaManagementCluster,
	w workloadVersion,
) (client.Object, error) {
	var obj client.Object = &appsv1.Deployment{}
	if w.container == "" {
		obj = &keycloak.Keycloak{}
	}
	err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: mc.Namespace, Name: w.name}, obj)
	if apierrors.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", w.name, err)
	}
	return obj, nil
}

// A legacy tag can establish a baseline only before the operator has stamped a version.
func legacyVersion(image string, managedKeycloak bool) string {
	pos := strings.LastIndexByte(image, ':')
	if pos < 0 || strings.Contains(image, "@") {
		return ""
	}
	tag := image[pos+1:]
	if managedKeycloak {
		var ok bool
		tag, ok = strings.CutPrefix(tag, images.TagPrefix(images.Keycloak))
		if !ok {
			return ""
		}
	}
	if parseVersion(tag) == nil {
		return ""
	}
	return tag
}

var declaredVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func parseVersion(value string) *semver.Version {
	if !declaredVersion.MatchString(value) {
		return nil
	}
	v, err := semver.NewVersion(value)
	if err != nil {
		return nil
	}
	return v
}

func workloadBaseline(obj client.Object, w workloadVersion) string {
	if obj == nil {
		return w.previous
	}
	if version, ok := obj.GetAnnotations()[components.ManagementVersionAnnotation]; ok {
		return version
	}
	switch live := obj.(type) {
	case *keycloak.Keycloak:
		return legacyVersion(live.Spec.Image, true)
	case *appsv1.Deployment:
		for _, c := range live.Spec.Template.Spec.Containers {
			if c.Name == w.container {
				return legacyVersion(c.Image, false)
			}
		}
	}
	return ""
}

func (r *Reconciler) observeVersions(
	ctx context.Context,
	mc *v1.CamundaManagementCluster,
	workloads []workloadVersion,
) (map[string]*semver.Version, bool, error) {
	highest := map[string]*semver.Version{}
	changed := false
	for _, w := range workloads {
		if w.target == "" && w.container == "" && !r.keycloakServed {
			continue
		}
		if w.target != "" && parseVersion(w.target) == nil {
			return nil, false, &conditions.PreCheckFailure{
				Reason:  v1.ReasonUnsupportedVersion,
				Message: fmt.Sprintf("Cannot verify the target version of %s: %q", w.name, w.target),
			}
		}
		obj, err := r.readWorkload(ctx, mc, w)
		if err != nil {
			return nil, false, err
		}
		// The renderer can adopt a restored workload without a controller.
		if obj != nil && !metav1.IsControlledBy(obj, mc) {
			if w.target == "" {
				obj = nil
			} else if owner := metav1.GetControllerOf(obj); owner != nil {
				return nil, false, conditions.NewUnwatchedFailure(
					v1.ReasonInvalidReference,
					fmt.Sprintf("%s is controlled by %s %s", w.name, owner.Kind, owner.Name),
				)
			}
		}
		v := parseVersion(workloadBaseline(obj, w))
		if obj == nil {
			if state := mc.Status.Downgrade; state != nil {
				if seen := parseVersion(state.Observed[w.app]); seen != nil && (v == nil || seen.GreaterThan(v)) {
					v = seen
				}
			}
			if v == nil && w.previous == "" {
				continue
			}
		}
		if v == nil {
			message := fmt.Sprintf(
				"Cannot verify the version of %s. Set %s to its verified version on that workload.",
				w.name,
				components.ManagementVersionAnnotation,
			)
			if obj != nil && !metav1.IsControlledBy(obj, mc) {
				return nil, false, conditions.NewUnwatchedFailure(v1.ReasonInvalidReference, message)
			}
			return nil, false, &conditions.PreCheckFailure{Reason: v1.ReasonInvalidReference, Message: message}
		}
		recorded := rememberHigherVersion(mc, w, v)
		if w.target == "" {
			changed = changed || recorded
			continue
		}
		if prev := highest[w.app]; prev == nil || v.GreaterThan(prev) {
			highest[w.app] = v
		}
	}
	return highest, changed, nil
}

// guardVersions checks both halves of a split app before any component writes.
// A new approval must survive the status flush before it can authorize an apply.
func (r *Reconciler) guardVersions(ctx context.Context, mc *v1.CamundaManagementCluster) (bool, error) {
	target := components.Versions(mc.Spec)
	state := mc.Status.Downgrade
	if state != nil {
		if state.Target != nil && *state.Target != target {
			// Persist cancellation before any higher version can reach a workload.
			state.Target = nil
			return true, nil
		}
	}
	workloads := planeWorkloads(mc)
	highest, changed, err := r.observeVersions(ctx, mc, workloads)
	if err != nil || changed {
		return changed, err
	}
	observed := make(map[string]string, len(highest))
	for app, version := range highest {
		observed[app] = version.String()
	}
	var changes []string
	for _, w := range workloads {
		if version := highest[w.app]; version != nil {
			if parseVersion(w.target).LessThan(version) {
				changes = append(changes, fmt.Sprintf("%s from %s to %s", w.app, version, w.target))
			}
			delete(highest, w.app)
		}
	}
	if len(changes) == 0 {
		return false, nil
	}
	if !mc.Spec.Suspend {
		if state != nil && state.Target != nil {
			return false, nil
		}
		var approval v1.ManagementDowngrade
		if json.Unmarshal([]byte(mc.Annotations[components.AllowVersionDowngradeAnnotation]), &approval) == nil &&
			approval.PlaneUID == mc.UID && approval.Sequence == components.NextSequence(mc) && approval.Versions == target {
			if state == nil {
				state = &v1.ManagementDowngradeStatus{}
				mc.Status.Downgrade = state
			}
			state.Sequence = approval.Sequence
			state.Observed = observed
			state.Target = &target
			return true, nil
		}
	}
	if state == nil {
		mc.Status.Downgrade = &v1.ManagementDowngradeStatus{}
	}
	mc.Status.Downgrade.Observed = observed
	return false, &conditions.PreCheckFailure{
		Reason: v1.ReasonVersionDowngradeRefused,
		Message: fmt.Sprintf(
			"Refused downgrade of %s. Confirm the full target with %s for plane UID %s and sequence %d.",
			strings.Join(changes, ", "),
			components.AllowVersionDowngradeAnnotation,
			mc.UID,
			components.NextSequence(mc),
		),
	}
}

// A partial upgrade can leave one process ahead of status.versions. Keep that
// higher version if the workload disappears before the whole plane updates.
func rememberHigherVersion(mc *v1.CamundaManagementCluster, w workloadVersion, version *semver.Version) bool {
	if previous := parseVersion(w.previous); previous != nil && !version.GreaterThan(previous) {
		return false
	}
	if mc.Status.Downgrade == nil {
		mc.Status.Downgrade = &v1.ManagementDowngradeStatus{}
	}
	saved := &mc.Status.Downgrade.Observed
	if w.target == "" {
		saved = &mc.Status.Downgrade.Inactive
	}
	if seen := parseVersion((*saved)[w.app]); seen != nil && !version.GreaterThan(seen) {
		return false
	}
	if *saved == nil {
		*saved = make(map[string]string)
	}
	(*saved)[w.app] = version.String()
	return true
}

// recordApplied waits for all workloads. A prerequisite can block an apply without returning an error.
func (r *Reconciler) recordApplied(ctx context.Context, mc *v1.CamundaManagementCluster, complete bool) error {
	var inactive map[string]string
	for _, w := range planeWorkloads(mc) {
		if w.target == "" {
			if w.previous != "" {
				if inactive == nil {
					inactive = make(map[string]string)
				}
				inactive[w.app] = w.previous
			}
			continue
		}
		obj, err := r.readWorkload(ctx, mc, w)
		if err != nil {
			return err
		}
		if obj == nil || !metav1.IsControlledBy(obj, mc) ||
			obj.GetAnnotations()[components.ManagementVersionAnnotation] != w.target {
			complete = false
			continue
		}
		rememberHigherVersion(mc, w, parseVersion(w.target))
	}
	if !complete {
		return nil
	}
	target := components.Versions(mc.Spec)
	mc.Status.Versions = &target
	if inactive != nil && mc.Status.Downgrade == nil {
		mc.Status.Downgrade = &v1.ManagementDowngradeStatus{}
	}
	if state := mc.Status.Downgrade; state != nil {
		state.Inactive = inactive
		state.Observed = nil
		state.Target = nil
		if state.Sequence == 0 && len(inactive) == 0 {
			mc.Status.Downgrade = nil
		}
	}
	return nil
}

// suspendWorkloads scales down the existing layout during recovery. Rendering
// the requested layout here could apply a refused image or start a migration.
func (r *Reconciler) suspendWorkloads(ctx context.Context, mc *v1.CamundaManagementCluster) error {
	for _, w := range planeWorkloads(mc) {
		if w.container == "" && !r.keycloakServed {
			continue
		}
		obj, err := r.readWorkload(ctx, mc, w)
		if err != nil {
			return err
		}
		if obj == nil || !metav1.IsControlledBy(obj, mc) {
			continue
		}
		kind := appsv1.SchemeGroupVersion.WithKind("Deployment")
		field := "replicas"
		var count *int32
		switch live := obj.(type) {
		case *appsv1.Deployment:
			count = live.Spec.Replicas
		case *keycloak.Keycloak:
			kind = keycloak.GroupVersion.WithKind("Keycloak")
			field, count = "instances", live.Spec.Instances
		default:
			continue
		}
		if count != nil && *count == 0 {
			continue
		}
		scale := &unstructured.Unstructured{Object: map[string]any{
			"spec": map[string]any{field: int64(0)},
		}}
		scale.SetGroupVersionKind(kind)
		scale.SetName(obj.GetName())
		scale.SetNamespace(obj.GetNamespace())
		scale.SetUID(obj.GetUID())
		scale.SetResourceVersion(obj.GetResourceVersion())
		// A separate manager leaves the renderer in control of the image and pod template.
		if err := r.Apply(
			ctx,
			client.ApplyConfigurationFromUnstructured(scale),
			client.FieldOwner(components.FieldManager+"-suspend"),
			client.ForceOwnership,
		); err != nil {
			return fmt.Errorf("suspending %s: %w", w.name, err)
		}
	}
	return nil
}
