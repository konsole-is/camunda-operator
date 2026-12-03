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
		refused[name] = "CloudNativePG refused it: " + cause.Message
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

// ParametersCondition returns the ParametersReady condition of a server. The
// maps hold the parameters that the cluster does not carry, and the ones whose
// value PostgreSQL did not apply, each with the cause. A refusal wins the
// reason, and the message names each parameter of both maps. The caller sets
// the observed generation.
func ParametersCondition(refused, notApplied map[string]string) metav1.Condition {
	condition := metav1.Condition{
		Type:    v1.ConditionParametersReady,
		Status:  metav1.ConditionTrue,
		Reason:  v1.ReasonHealthy,
		Message: "No parameter of the server is refused or rejected.",
	}

	var parts []string
	if len(refused) > 0 {
		parts = append(parts, "These parameters are not given to PostgreSQL: "+causes(refused)+".")
	}
	if len(notApplied) > 0 {
		parts = append(parts, "PostgreSQL did not apply these values and keeps the previous ones: "+
			causes(notApplied)+".")
	}

	switch {
	case len(refused) > 0:
		condition.Reason = v1.ReasonParameterRefused
	case len(notApplied) > 0:
		condition.Reason = v1.ReasonParameterNotApplied
	default:
		return condition
	}
	condition.Status = metav1.ConditionFalse
	condition.Message = strings.Join(parts, " ")

	return condition
}

// causes returns each name of byName with its cause, sorted by name.
func causes(byName map[string]string) string {
	parts := make([]string, 0, len(byName))
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		parts = append(parts, name+": "+byName[name])
	}

	return strings.Join(parts, ", ")
}
