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
	"regexp"
	"slices"

	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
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

// ResolveRelease applies defaults to a copy of the enabled apps and refuses cycles in merged extraEnv.
func ResolveRelease(
	spec v1.CamundaManagementClusterSpec,
	release *v1.CamundaManagementReleaseSpec,
) (v1.CamundaManagementClusterSpec, ReleaseSettings, *conditions.PreCheckFailure) {
	var settings ReleaseSettings
	if release == nil {
		return spec, settings, nil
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
	var failure *conditions.PreCheckFailure
	merge := func(field string, workload *v1.WorkloadSpec, defaults *v1.ReleaseEnvSpec) *v1.WorkloadSpec {
		if failure != nil || (workload == nil && defaults == nil) {
			return workload
		}
		workload = cmp.Or(workload, &v1.WorkloadSpec{})
		defaults = cmp.Or(defaults, &v1.ReleaseEnvSpec{})
		env, cycle := mergeReleaseEnv(defaults.ExtraEnv, workload.ExtraEnv)
		if cycle != "" {
			failure = &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidReference,
				Message: field + ".extraEnv: circular variable reference involving " + cycle,
			}
			return workload
		}
		workload.ExtraEnv = env
		workload.ExtraEnvFrom = slices.Concat(defaults.ExtraEnvFrom, workload.ExtraEnvFrom)
		return workload
	}

	use(&s.Identity.Version, r.Identity.Version, images.Identity, pins.Identity)
	merge("spec.identity", &s.Identity.WorkloadSpec, &r.Identity.ReleaseEnvSpec)
	if c := s.Console; c != nil {
		console := cmp.Or(r.Console, &v1.ManagementAppRelease{})
		use(&c.Version, console.Version, images.Console, pins.Console)
		merge("spec.console", &c.WorkloadSpec, &console.ReleaseEnvSpec)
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
	if h := s.Hub; h != nil {
		hub := cmp.Or(r.Hub, &v1.ManagementWebRelease{})
		use(&h.Version, hub.Version, images.HubRestapi, pins.HubRestapi)
		use(&h.Version, hub.Version, images.HubWebsockets, pins.HubWebsockets)
		h.Restapi = merge("spec.hub.restapi", h.Restapi, hub.Restapi)
		h.Websockets = merge("spec.hub.websockets", h.Websockets, hub.Websockets)
	}
	if w := s.WebModeler; w != nil {
		modeler := cmp.Or(r.WebModeler, &v1.ManagementWebRelease{})
		use(&w.Version, modeler.Version, images.WebModelerRestapi, pins.WebModelerRestapi)
		use(&w.Version, modeler.Version, images.WebModelerWebsockets, pins.WebModelerWebsockets)
		w.Restapi = merge("spec.webModeler.restapi", w.Restapi, modeler.Restapi)
		w.Websockets = merge("spec.webModeler.websockets", w.Websockets, modeler.Websockets)
	}
	return *s, settings, failure
}

var envReference = regexp.MustCompile(`\$\$|\$\(([^)]*)\)`)

// Kubernetes expands $(NAME) from earlier entries or external sources. $$ escapes a dollar sign.
func mergeReleaseEnv(defaults, overrides []corev1.EnvVar) ([]corev1.EnvVar, string) {
	vars := slices.Concat(defaults, overrides)
	if len(vars) < 2 {
		return vars, ""
	}
	pending := make(map[string]int, len(vars))
	for i := range vars {
		pending[vars[i].Name] = i
	}
	const visiting = -1
	ordered := make([]corev1.EnvVar, 0, len(pending))
	var visit func(string) string
	visit = func(name string) string {
		i, ok := pending[name]
		if !ok {
			return ""
		}
		if i == visiting {
			return name
		}
		pending[name] = visiting
		for _, match := range envReference.FindAllStringSubmatch(vars[i].Value, -1) {
			// A self-reference can read the original value from envFrom.
			if match[1] == "" || match[1] == name {
				continue
			}
			if cycle := visit(match[1]); cycle != "" {
				return cycle
			}
		}
		delete(pending, name)
		ordered = append(ordered, vars[i])
		return ""
	}
	for i := range vars {
		name := vars[i].Name
		if pos, ok := pending[name]; !ok || pos != i {
			continue
		}
		if cycle := visit(name); cycle != "" {
			return nil, cycle
		}
	}
	return ordered, ""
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
