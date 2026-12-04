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

package cloudnativepg

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// parametersField is the field of a CloudNativePG cluster that carries the
// PostgreSQL parameters, as the webhook of CloudNativePG names it in a cause.
const parametersField = "spec.postgresql.parameters"

// RefusedParameters returns each PostgreSQL parameter that err refuses, with
// the cause, for RefuseParameters. err is the answer of the API server to an
// apply of the cluster. Any other error, and an invalid cluster whose causes
// name no parameter, return nil.
func RefusedParameters(err error) map[string]string {
	var status apierrors.APIStatus
	if !apierrors.IsInvalid(err) || !errors.As(err, &status) || status.Status().Details == nil {
		return nil
	}

	var refused map[string]string
	for _, cause := range status.Status().Details.Causes {
		name, ok := parameterOf(cause.Field)
		if !ok {
			continue
		}
		if refused == nil {
			refused = map[string]string{}
		}
		refused[name] = "CloudNativePG refused it: " + clip(cause.Message, maxShownCause)
	}

	return refused
}

// parameterOf returns the parameter that a field of the cluster names, as
// spec.postgresql.parameters.<name> or spec.postgresql.parameters[<name>].
func parameterOf(path string) (string, bool) {
	rest, ok := strings.CutPrefix(path, parametersField)
	if !ok {
		return "", false
	}

	if name, ok := strings.CutPrefix(rest, "."); ok && name != "" {
		return name, true
	}
	if name, ok := strings.CutPrefix(rest, "["); ok && strings.HasSuffix(name, "]") && len(name) > 1 {
		return strings.TrimSuffix(name, "]"), true
	}

	return "", false
}

// RefuseParameters takes each name of refused off Parameters and records it,
// with its cause, in RefusedParameters.
func (r *Resolved) RefuseParameters(refused map[string]string) {
	for name, cause := range refused {
		delete(r.Parameters, name)
		if r.RefusedParameters == nil {
			r.RefusedParameters = map[string]string{}
		}
		r.RefusedParameters[name] = cause
	}
}

// HoldRejectedParameters keeps each parameter of rejected off Parameters while
// its resolved value and the PostgreSQL major are still the ones that
// PostgreSQL did not apply, and records its cause in NotAppliedParameters. It
// returns the records that still hold. A record whose parameter has another
// value now, or none, or another major, is dropped, so the parameter reaches
// the cluster again.
func (r *Resolved) HoldRejectedParameters(rejected map[string]RejectedParameter) map[string]RejectedParameter {
	var held map[string]RejectedParameter
	for name, record := range rejected {
		value, ok := r.Parameters[name]
		if !ok || value != record.Value || record.Major != r.Version {
			continue
		}

		delete(r.Parameters, name)
		if held == nil {
			held = map[string]RejectedParameter{}
			r.NotAppliedParameters = map[string]string{}
		}
		held[name] = record
		r.NotAppliedParameters[name] = rejectedCause(record)
	}

	return held
}

// RejectParameters records each parameter of found, with its value in
// Parameters, the PostgreSQL major, and the cause that found gives, in
// rejected and in NotAppliedParameters, and returns rejected. The cluster
// still carries these parameters, and HoldRejectedParameters takes them off on
// the next pass.
func (r *Resolved) RejectParameters(
	rejected map[string]RejectedParameter,
	found map[string]string,
) map[string]RejectedParameter {
	for name, cause := range found {
		record := RejectedParameter{Value: r.Parameters[name], Major: r.Version, Cause: cause}
		if rejected == nil {
			rejected = map[string]RejectedParameter{}
		}
		if r.NotAppliedParameters == nil {
			r.NotAppliedParameters = map[string]string{}
		}
		rejected[name] = record
		r.NotAppliedParameters[name] = rejectedCause(record)
	}

	return rejected
}

// rejectedCause returns the cause of a record for ParametersReady.
func rejectedCause(record RejectedParameter) string {
	return fmt.Sprintf("value %q: %s", clip(record.Value, maxShownValue), record.Cause)
}

// ParametersCondition returns the ParametersReady condition of values: the
// parameters that the server refused, and the ones whose value PostgreSQL did
// not apply. fileErrors are the errors of the configuration files of
// PostgreSQL that name no parameter. unchecked is why the server could not ask
// PostgreSQL, and it is empty when it did, or when there was nothing to ask. A
// refusal wins the reason, then what PostgreSQL did not apply, then an
// unchecked look. The message can be long: the caller bounds it and sets the
// observed generation.
func ParametersCondition(values Resolved, fileErrors []string, unchecked string) metav1.Condition {
	var parts []string
	if len(values.RefusedParameters) > 0 {
		parts = append(parts, "The server does not give these parameters to PostgreSQL: "+
			causes(values.RefusedParameters)+".")
	}
	if len(values.NotAppliedParameters) > 0 {
		parts = append(parts, "PostgreSQL did not apply these values, and the server runs without these "+
			"parameters until the value or the PostgreSQL major version changes: "+
			causes(values.NotAppliedParameters)+".")
	}
	if len(fileErrors) > 0 {
		shown := make([]string, 0, len(fileErrors))
		for _, e := range fileErrors {
			shown = append(shown, clip(e, maxShownValue))
		}
		parts = append(parts, "PostgreSQL applies nothing of a configuration file with an error: "+
			strings.Join(shown, ", ")+".")
	}

	condition := metav1.Condition{
		Type:    v1.ConditionParametersReady,
		Status:  metav1.ConditionFalse,
		Message: strings.Join(parts, " "),
	}
	switch {
	case len(values.RefusedParameters) > 0:
		condition.Reason = v1.ReasonParameterRefused
	case len(values.NotAppliedParameters) > 0 || len(fileErrors) > 0:
		condition.Reason = v1.ReasonParameterNotApplied
	case unchecked != "":
		condition.Status = metav1.ConditionUnknown
		condition.Reason = v1.ReasonParametersNotChecked
		condition.Message = unchecked
	default:
		condition.Status = metav1.ConditionTrue
		condition.Reason = v1.ReasonHealthy
		condition.Message = "PostgreSQL runs each parameter of the server."
	}

	return condition
}

// ParametersNotCheckedCondition returns the ParametersReady condition of a
// pass that stopped before it checked the parameters. The caller sets the
// observed generation.
func ParametersNotCheckedCondition() metav1.Condition {
	return metav1.Condition{
		Type:    v1.ConditionParametersReady,
		Status:  metav1.ConditionUnknown,
		Reason:  v1.ReasonParametersNotChecked,
		Message: "The server stopped before it checked its parameters. Ready gives the cause.",
	}
}

// causes returns each name of byName with its cause, sorted by name, each
// clipped to a length that a condition message can carry.
func causes(byName map[string]string) string {
	parts := make([]string, 0, len(byName))
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		parts = append(parts, clip(name, maxShownName)+": "+clip(byName[name], maxShownCause))
	}

	return strings.Join(parts, ", ")
}

// The most characters of a name, a value, and a cause that a message shows. A
// map key has no length limit, and a condition message has one.
const (
	maxShownName  = 64
	maxShownValue = 64
	maxShownCause = 256
)

// clip returns s, or its first n characters and "..." when it is longer.
func clip(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}

	return string(runes[:n]) + "..."
}

// RewrittenParameter reports whether CloudNativePG writes a value of its own
// for the parameter name into the configuration file of PostgreSQL, merged
// with the value of the server, when the cluster uses the matching feature.
// The file then does not hold the value of the server.
func RewrittenParameter(name string) bool {
	switch name {
	case "extension_control_path", "dynamic_library_path", "temp_tablespaces",
		"synchronized_standby_slots", "pg_failover_slots.standby_slot_names":
		return true
	}

	return false
}
