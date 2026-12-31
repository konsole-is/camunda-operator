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

package claimrequests

import (
	"fmt"
	"maps"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	fleetv1alpha1 "github.com/konsole-is/camunda-operator/api/fleet/v1alpha1"
	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/claimpolicy"
)

// ReleaseWait names the first required request that has not accepted the selected release.
// A request can still serve the old outputs while its backing server refuses a change.
func ReleaseWait(claim client.Object, in Input) string {
	for _, selection := range in.Order {
		section := find(in.Sections, selection.Section)
		registration := find(in.Registrations, selection.Registration)
		usesRelease := registration != nil && declaresRelease(registration)
		if section == nil || (section.Spec.Slot == "" && !usesRelease) {
			continue
		}
		name := Name(claim.GetName(), selection, section.Spec.Selection)
		waiting := fmt.Sprintf("Waiting for PluginRequest %s to accept release %s", name, in.ReleaseRef)
		request := find(in.Requests, name)
		if request == nil || !request.DeletionTimestamp.IsZero() || registration == nil ||
			request.Spec.Registration != selection.Registration || request.Spec.Section != selection.Section {
			return waiting
		}
		parameters, err := requestParameters(in, selection, registration)
		if err != nil || !claimpolicy.SameParameters(request.Spec.Parameters, parameters) {
			return waiting
		}
		inputs := claimpolicy.Inputs(registration, in.Selections, in.Requests)
		if len(inputs.Waiting) != 0 || !maps.Equal(request.Spec.Inputs, inputs.Values) {
			return waiting
		}
		for _, kind := range []string{v1.ConditionReady, pluginsv1alpha1.ConditionOutputsReady} {
			if kind == v1.ConditionReady && section.Spec.Slot == pluginsv1alpha1.SlotExternalAccess {
				continue
			}
			c := meta.FindStatusCondition(request.Status.Conditions, kind)
			if c == nil || c.ObservedGeneration != request.Generation {
				return waiting
			}
			if c.Status != metav1.ConditionTrue {
				return fmt.Sprintf("%s: %s %s", waiting, c.Reason, c.Message)
			}
		}
	}
	return ""
}

// DatabaseFailure reports a backing database refusal even while its outputs remain usable.
func DatabaseFailure(claim client.Object, in Input) *metav1.Condition {
	for _, selection := range in.Order {
		section := find(in.Sections, selection.Section)
		if section == nil || section.Spec.Slot != pluginsv1alpha1.SlotManagementDatabases {
			continue
		}
		name := Name(claim.GetName(), selection, section.Spec.Selection)
		request := find(in.Requests, name)
		if request == nil || request.Spec.Registration != selection.Registration {
			continue
		}
		c := meta.FindStatusCondition(request.Status.Conditions, v1.ConditionReady)
		if c != nil && c.ObservedGeneration == request.Generation && c.Status == metav1.ConditionFalse {
			return c
		}
	}
	return nil
}

// Statuses returns status.requests: one item for each selection, in claim
// order, with the status of the OutputsReady and Ready conditions of its
// request as in.Requests holds it. A request that is missing or has no such
// condition leaves the status empty. A selection whose section is not in
// in.Sections gets the name of a request of a One section.
func Statuses(claim client.Object, in Input) []fleetv1alpha1.RequestStatus {
	statuses := make([]fleetv1alpha1.RequestStatus, 0, len(in.Selections))
	for _, s := range in.Selections {
		status := fleetv1alpha1.RequestStatus{
			Section:      s.Section,
			Registration: s.Registration,
			Name:         Name(claim.GetName(), s, modeOf(in.Sections, s.Section)),
		}
		if request := find(in.Requests, status.Name); request != nil {
			status.OutputsReady = conditionStatus(request, pluginsv1alpha1.ConditionOutputsReady)
			status.Ready = conditionStatus(request, v1.ConditionReady)
		}
		statuses = append(statuses, status)
	}

	return statuses
}

func conditionStatus(request *pluginsv1alpha1.PluginRequest, conditionType string) metav1.ConditionStatus {
	if c := meta.FindStatusCondition(request.Status.Conditions, conditionType); c != nil {
		return c.Status
	}

	return ""
}
