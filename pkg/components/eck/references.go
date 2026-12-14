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

package eck

import (
	"slices"

	"k8s.io/utils/ptr"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
)

// The kinds of a Reference.
const (
	ReferenceKindSecret    = "Secret"
	ReferenceKindConfigMap = "ConfigMap"
)

// Reference is a Secret or a ConfigMap in the namespace of each server that
// the settings need, with the keys that must be in it.
type Reference struct {
	// Kind is ReferenceKindSecret or ReferenceKindConfigMap.
	Kind string
	Name string
	// Keys are the keys that must be in the data of the object. Empty means
	// that only the object must exist.
	Keys []string
}

// RequiredReferences returns the references of settings that a pod cannot
// start without: each secureSettings Secret with its entry keys, and each
// extraEnv and extraEnvFrom source that is not optional. The order is the
// order of those fields and of their items. An object named more than once is
// listed once, at its first place, with the keys of every place. Nil settings
// have none.
func RequiredReferences(settings *providersv1.ECKSettingsSpec) []Reference {
	if settings == nil {
		return nil
	}

	var refs []Reference
	add := func(kind, name string, keys ...string) {
		i := slices.IndexFunc(refs, func(ref Reference) bool { return ref.Kind == kind && ref.Name == name })
		if i < 0 {
			refs = append(refs, Reference{Kind: kind, Name: name})
			i = len(refs) - 1
		}
		for _, key := range keys {
			if !slices.Contains(refs[i].Keys, key) {
				refs[i].Keys = append(refs[i].Keys, key)
			}
		}
	}

	for _, source := range settings.SecureSettings {
		keys := make([]string, 0, len(source.Entries))
		for _, entry := range source.Entries {
			keys = append(keys, entry.Key)
		}
		add(ReferenceKindSecret, source.SecretName, keys...)
	}

	for _, env := range settings.ExtraEnv {
		from := env.ValueFrom
		if from == nil {
			continue
		}

		switch {
		case from.SecretKeyRef != nil && !ptr.Deref(from.SecretKeyRef.Optional, false):
			add(ReferenceKindSecret, from.SecretKeyRef.Name, from.SecretKeyRef.Key)
		case from.ConfigMapKeyRef != nil && !ptr.Deref(from.ConfigMapKeyRef.Optional, false):
			add(ReferenceKindConfigMap, from.ConfigMapKeyRef.Name, from.ConfigMapKeyRef.Key)
		}
	}

	for _, source := range settings.ExtraEnvFrom {
		switch {
		case source.SecretRef != nil && !ptr.Deref(source.SecretRef.Optional, false):
			add(ReferenceKindSecret, source.SecretRef.Name)
		case source.ConfigMapRef != nil && !ptr.Deref(source.ConfigMapRef.Optional, false):
			add(ReferenceKindConfigMap, source.ConfigMapRef.Name)
		}
	}

	return refs
}
