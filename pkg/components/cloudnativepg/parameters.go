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

// FileSetting is the last entry of a parameter in the configuration files of
// PostgreSQL, which is the entry that PostgreSQL applies.
type FileSetting struct {
	// Value is the value in the file.
	Value string
	// Error is why PostgreSQL did not apply the value, and it is empty when
	// PostgreSQL applied it.
	Error string
	// RestartOnly says that PostgreSQL reads the parameter only when it
	// starts. Error is then set until PostgreSQL runs the value.
	RestartOnly bool
}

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
// not apply. fileErrors are the errors of other lines of the configuration
// files of PostgreSQL. unchecked is why the server could not ask
// PostgreSQL, and it is empty when it did, or when there was nothing to ask. A
// refusal wins the reason, then what PostgreSQL did not apply, then an
// unchecked look, then a value that waits for a restart. The message can be long: the caller bounds it and sets the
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

	if len(values.RestartParameters) > 0 {
		restart := make(map[string]string, len(values.RestartParameters))
		for name, value := range values.RestartParameters {
			restart[name] = fmt.Sprintf("%q", clip(value, maxShownValue))
		}
		parts = append(parts, "These values wait for a restart of PostgreSQL, which CloudNativePG does on its own: "+
			causes(restart)+".")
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
	case len(values.RestartParameters) > 0:
		condition.Status = metav1.ConditionUnknown
		condition.Reason = v1.ReasonParameterPendingRestart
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

// CheckFileSettings compares the parameters that the cluster carries with
// what the configuration files hold, one name at a time. It returns the
// cause of each value of applied that the files hold and that PostgreSQL did
// not apply, and whether the files hold each value of applied. An entry with
// another value is from before the last change, and its error says nothing
// about the value of applied.
func CheckFileSettings(applied map[string]string, files map[string]FileSetting) (map[string]string, bool) {
	var rejected map[string]string
	written := true
	for name, value := range applied {
		entry, ok := files[name]
		switch {
		case ok && fileHolds(name, entry.Value, value):
			if entry.Error == "" || entry.RestartOnly || emptyMergedPath(name, value) {
				// An empty path list leaves only the entries of
				// CloudNativePG in the file, so the error is not the
				// server's.
				continue
			}
			if rejected == nil {
				rejected = map[string]string{}
			}
			rejected[name] = entry.Error
		case ok && replacedParameter(name):
			// CloudNativePG wrote a value of its own in place of the value
			// of the server, so neither the value nor its error is the
			// server's.
		default:
			written = false
		}
	}

	return rejected, written
}

// WaitingForRestart returns each value of applied that the files hold and that
// PostgreSQL takes only at its next start. CheckFileSettings counts such a
// value as written and not rejected.
func WaitingForRestart(applied map[string]string, files map[string]FileSetting) map[string]string {
	var waiting map[string]string
	for name, value := range applied {
		entry, ok := files[name]
		if !ok || !entry.RestartOnly || entry.Error == "" || !fileHolds(name, entry.Value, value) {
			continue
		}
		if waiting == nil {
			waiting = map[string]string{}
		}
		waiting[name] = value
	}

	return waiting
}

// fileHolds reports whether the value in the file is the value of the server.
// CloudNativePG writes a path list of mergedPathParameter as its own entries
// followed by the entries of the server, without the empty ones.
func fileHolds(name, inFile, value string) bool {
	if inFile == value {
		return true
	}
	head, ok := mergedPathParameter(name)
	if !ok {
		return false
	}

	ours, theirs := pathEntries(value), pathEntries(inFile)
	if len(theirs) <= len(ours) || theirs[0] != head {
		return false
	}
	images, tail := theirs[1:len(theirs)-len(ours)], theirs[len(theirs)-len(ours):]

	return slices.Equal(tail, ours) && !slices.ContainsFunc(images, func(entry string) bool {
		return !strings.HasPrefix(entry, "/extensions/") && !strings.HasPrefix(entry, "/new-extensions/")
	})
}

// pathEntries returns the non-empty entries of a path list.
func pathEntries(list string) []string {
	return strings.FieldsFunc(list, func(r rune) bool { return r == ':' })
}

// emptyMergedPath reports whether value is a path list of mergedPathParameter
// with no entries.
func emptyMergedPath(name, value string) bool {
	_, ok := mergedPathParameter(name)

	return ok && len(pathEntries(value)) == 0
}

// mergedPathParameter reports whether CloudNativePG merges the path list of
// the parameter name with paths of its own when the cluster uses extension
// images, and returns the entry that CloudNativePG writes first.
func mergedPathParameter(name string) (string, bool) {
	switch name {
	case "extension_control_path":
		return "$system", true
	case "dynamic_library_path":
		return "$libdir", true
	}

	return "", false
}

// replacedParameter reports whether CloudNativePG writes a value of its own in
// place of the value of the server for the parameter name, when the cluster
// uses the matching feature.
func replacedParameter(name string) bool {
	switch name {
	case "temp_tablespaces", "synchronized_standby_slots", "pg_failover_slots.standby_slot_names":
		return true
	}

	return false
}
