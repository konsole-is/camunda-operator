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

package adapter

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	sigsjson "sigs.k8s.io/json"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

// DecodeFields decodes each value of values into the target of its key in
// targets, matched by exact name. A key without a target, or a value that
// does not decode, returns a *conditions.PreCheckFailure that names prefix
// and the key.
func DecodeFields(values map[string]json.RawMessage, prefix string, targets map[string]any) error {
	for _, key := range slices.Sorted(maps.Keys(values)) {
		target, ok := targets[key]
		if !ok {
			return InvalidParameter(prefix+key, fmt.Errorf("unknown field %q", key))
		}
		if err := DecodeStrict(&apiextensionsv1.JSON{Raw: values[key]}, target); err != nil {
			return InvalidParameter(prefix+key, err)
		}
	}

	return nil
}

// DecodeStrict decodes raw into target and refuses an unknown field and a
// field twice. Nil or empty raw decodes nothing.
func DecodeStrict(raw *apiextensionsv1.JSON, target any) error {
	if raw == nil || len(raw.Raw) == 0 {
		return nil
	}

	strict, err := sigsjson.UnmarshalStrict(raw.Raw, target)
	if err != nil {
		return err
	}

	return errors.Join(strict...)
}

// CheckServerSize checks the size that a server gets from the parameters:
// override, the size in overrides, when it is set, else base, the size of
// the registration. An override replaces base as a whole, so base is not
// checked then. A size that serversize.Check refuses returns a
// *conditions.PreCheckFailure with reason InvalidParameters, whose message
// names the parameter that the size came from. No size passes.
func CheckServerSize(base, override *v1.DatabaseServerSize) error {
	field, size := "spec.parameters.size", base
	if override != nil {
		field, size = "spec.parameters.overrides.size", override
	}
	if size == nil {
		return nil
	}

	if err := serversize.Check(*size); err != nil {
		return InvalidParameter(field, err)
	}

	return nil
}

// InvalidParameter returns the failure with reason InvalidParameters that
// says field does not decode, with err.
func InvalidParameter(field string, err error) *conditions.PreCheckFailure {
	return &conditions.PreCheckFailure{
		Reason:  pluginsv1alpha1.ReasonInvalidParameters,
		Message: field + " does not decode: " + err.Error(),
	}
}

// CheckPostgresParameters checks the PostgreSQL parameters that a server gets
// from base, the parameters of the registration, and overrides, the
// parameters of the claim. Each map passes the schema of the registration,
// and still the merge can hold more names than a DatabaseServer takes. Such a
// merge returns a *conditions.PreCheckFailure with reason InvalidParameters,
// whose message gives both counts.
func CheckPostgresParameters(base, overrides map[string]string) error {
	merged := len(MergePostgresParameters(base, overrides))
	if merged <= v1.MaxPostgresParameters {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason: pluginsv1alpha1.ReasonInvalidParameters,
		Message: fmt.Sprintf(
			"spec.parameters.parameters and spec.parameters.overrides.parameters hold %d PostgreSQL parameters "+
				"together, and a DatabaseServer takes at most %d",
			merged, v1.MaxPostgresParameters,
		),
	}
}

// MergePostgresParameters returns the PostgreSQL parameters that a server
// gets: base, the parameters of the registration, with each parameter of
// overrides over it, name by name. It returns nil when neither sets one, and
// it changes neither map.
func MergePostgresParameters(base, overrides map[string]string) map[string]string {
	if len(base) == 0 && len(overrides) == 0 {
		return nil
	}

	merged := maps.Clone(base)
	if merged == nil {
		merged = map[string]string{}
	}
	maps.Copy(merged, overrides)

	return merged
}
