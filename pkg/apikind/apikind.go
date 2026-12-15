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

// Package apikind tells whether the API server serves a kind that another
// operator installs.
package apikind

import (
	"fmt"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Served reports whether mapper maps the kind of gvk at the version of gvk. A
// cluster that serves the kind only at another version is not serving it,
// because an apply at that version fails. A nil mapper serves nothing.
//
// Only a no-match error means that the kind is absent. Served returns any other
// error of mapper, such as a failed discovery, so that the caller does not
// take a transient failure for an absent kind.
func Served(mapper meta.RESTMapper, gvk schema.GroupVersionKind) (bool, error) {
	if mapper == nil {
		return false, nil
	}

	_, err := mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	switch {
	case err == nil:
		return true, nil
	case meta.IsNoMatchError(err):
		return false, nil
	default:
		return false, fmt.Errorf("checking whether %s is served: %w", gvk, err)
	}
}
