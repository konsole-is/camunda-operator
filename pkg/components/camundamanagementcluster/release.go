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
	"cmp"
	"slices"

	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/images"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/keycloak"
)

// ManagementVersionAnnotation records the declared version even for an image pinned by digest.
const ManagementVersionAnnotation = "camunda.io/management-version"

// AllowVersionDowngradeAnnotation carries one JSON ManagementDowngrade on a plane.
const AllowVersionDowngradeAnnotation = "camunda.io/allow-version-downgrade"

// NextSequence returns the number of the next unused downgrade confirmation.
func NextSequence(mc *v1.CamundaManagementCluster) int64 {
	if state := mc.Status.Downgrade; state != nil {
		return state.Sequence + 1
	}
	return 1
}

func (in Input) versionAnnotations(comp string) map[string]string {
	versions := Versions(in.Cluster.Spec)
	var version string
	switch comp {
	case ComponentIdentity:
		version = versions.Identity
	case ComponentConsole:
		version = versions.Console
	case ComponentKeycloak:
		version = versions.Keycloak
	case ComponentHubRestapi, ComponentHubWebsockets:
		version = versions.Hub
	case ComponentWebModelerRestapi, ComponentWebModelerWebsockets:
		version = versions.WebModeler
	}
	if version == "" {
		return nil
	}
	return map[string]string{ManagementVersionAnnotation: version}
}

// ReleaseSettings holds the release values that have no inline plane field.
type ReleaseSettings struct {
	// Pins maps each image whose version matches the release to its full reference.
	Pins map[images.Image]string
	// KeycloakEnv goes on the managed Keycloak resource.
	KeycloakEnv []keycloak.KeycloakValueOrSecret
}

// ResolveRelease applies defaults to a copy. Only a plane can enable an app.
func ResolveRelease(
	spec v1.CamundaManagementClusterSpec,
	release *v1.CamundaManagementReleaseSpec,
) (v1.CamundaManagementClusterSpec, ReleaseSettings) {
	var settings ReleaseSettings
	if release == nil {
		return spec, settings
	}
	s := spec.DeepCopy()
	r := release.DeepCopy()
	pins := r.Images
	if pins == nil {
		pins = &v1.ManagementReleaseImages{}
	}
	settings.Pins = make(map[images.Image]string)
	use := func(version *string, fallback string, image images.Image, pin v1.ManagementImage) {
		*version = cmp.Or(*version, fallback)
		if *version == fallback && pin != "" {
			settings.Pins[image] = string(pin)
		}
	}
	use(&s.Identity.Version, r.Identity.Version, images.Identity, pins.Identity)
	mergeReleaseEnv(&s.Identity.WorkloadSpec, &r.Identity.ReleaseEnvSpec)
	if c := s.Console; c != nil && r.Console != nil {
		use(&c.Version, r.Console.Version, images.Console, pins.Console)
		mergeReleaseEnv(&c.WorkloadSpec, &r.Console.ReleaseEnvSpec)
	}
	if k := s.IdentityProvider.Keycloak; k != nil && r.Keycloak != nil {
		use(&k.Version, r.Keycloak.Version, images.Keycloak, pins.Keycloak)
		for _, e := range r.Keycloak.ExtraEnv {
			entry := keycloak.KeycloakValueOrSecret{Name: e.Name}
			if e.ValueFrom != nil {
				entry.Secret = e.ValueFrom.SecretKeyRef
			} else {
				entry.Value = new(e.Value)
			}
			settings.KeycloakEnv = append(settings.KeycloakEnv, entry)
		}
	}
	if h := s.Hub; h != nil && r.Hub != nil {
		use(&h.Version, r.Hub.Version, images.HubRestapi, pins.HubRestapi)
		use(&h.Version, r.Hub.Version, images.HubWebsockets, pins.HubWebsockets)
		h.Restapi = mergeReleaseEnv(h.Restapi, r.Hub.Restapi)
		h.Websockets = mergeReleaseEnv(h.Websockets, r.Hub.Websockets)
	}
	if w := s.WebModeler; w != nil && r.WebModeler != nil {
		use(&w.Version, r.WebModeler.Version, images.WebModelerRestapi, pins.WebModelerRestapi)
		use(&w.Version, r.WebModeler.Version, images.WebModelerWebsockets, pins.WebModelerWebsockets)
		w.Restapi = mergeReleaseEnv(w.Restapi, r.WebModeler.Restapi)
		w.Websockets = mergeReleaseEnv(w.Websockets, r.WebModeler.Websockets)
	}
	return *s, settings
}

func mergeReleaseEnv(workload *v1.WorkloadSpec, defaults *v1.ReleaseEnvSpec) *v1.WorkloadSpec {
	if defaults == nil {
		return workload
	}
	if workload == nil {
		workload = &v1.WorkloadSpec{}
	}
	positions := make(map[string]int)
	var merged []corev1.EnvVar
	for _, vars := range [][]corev1.EnvVar{defaults.ExtraEnv, workload.ExtraEnv} {
		for _, variable := range vars {
			if i, ok := positions[variable.Name]; ok {
				merged[i] = variable
				continue
			}
			positions[variable.Name] = len(merged)
			merged = append(merged, variable)
		}
	}
	workload.ExtraEnv = merged
	workload.ExtraEnvFrom = slices.Concat(defaults.ExtraEnvFrom, workload.ExtraEnvFrom)
	return workload
}

func (in Input) image(name images.Image, version string) string {
	if pin := in.Release.Pins[name]; pin != "" {
		return pin
	}
	return images.Resolve(in.Platform, name, version)
}

// Versions returns the versions of the apps enabled on the plane.
func Versions(spec v1.CamundaManagementClusterSpec) v1.ManagementVersions {
	out := v1.ManagementVersions{Identity: spec.Identity.Version}
	if k := spec.IdentityProvider.Keycloak; k != nil {
		out.Keycloak = k.Version
	}
	if c := spec.Console; c != nil {
		out.Console = c.Version
	}
	if w := spec.WebModeler; w != nil {
		out.WebModeler = w.Version
	}
	if h := spec.Hub; h != nil {
		out.Hub = h.Version
	}
	return out
}
