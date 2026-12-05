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

// Package images resolves the container images that the operator pulls. Every
// component asks this package instead of writing a repository of its own, so
// the platform config governs all of them the same way. make generate writes
// table.json from this package and test/e2e/matrix.
package images

import (
	"strings"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// Image names one container image that the operator pulls.
type Image string

// The images that the operator pulls. The name of each one matches the field
// of spec.images that renames it.
const (
	// Camunda is the unified image of every orchestration cluster process.
	Camunda Image = "camunda"
	// Connectors is the connectors runtime.
	Connectors Image = "connectors"
	// Optimize is Optimize.
	Optimize Image = "optimize"
	// Identity is Management Identity.
	Identity Image = "identity"
	// Console is Console.
	Console Image = "console"
	// WebModelerRestapi is the Web Modeler restapi process.
	WebModelerRestapi Image = "web-modeler-restapi"
	// WebModelerWebsockets is the Web Modeler websockets process.
	WebModelerWebsockets Image = "web-modeler-websockets"
	// HubRestapi is the Hub restapi process, which replaces Web Modeler and
	// Console from Camunda 8.10.
	HubRestapi Image = "hub-restapi"
	// HubWebsockets is the Hub websockets process.
	HubWebsockets Image = "hub-websockets"
	// Keycloak is the Camunda build of Keycloak.
	Keycloak Image = "keycloak"
)

// keycloakTagPrefix is what Camunda publishes its Keycloak build under. The
// tag is quay-optimized-<version>, not the bare version
// (https://docs.camunda.io/docs/self-managed/deployment/helm/configure/operator-based-infrastructure/).
const keycloakTagPrefix = "quay-optimized-"

// repositories holds the default repository of each image. The sources are
// camunda.Dockerfile for the unified image, the values.yaml of the 8.9 Helm
// chart for the other 8.9 images, and the README of the 8.10 Helm chart for
// Hub
// (https://github.com/camunda/camunda-platform-helm/blob/main/charts/camunda-platform-8.10/README.md).
var repositories = map[Image]string{
	Camunda:              "camunda/camunda",
	Connectors:           "camunda/connectors-bundle",
	Optimize:             "camunda/optimize",
	Identity:             "camunda/identity",
	Console:              "camunda/console",
	WebModelerRestapi:    "camunda/web-modeler-restapi",
	WebModelerWebsockets: "camunda/web-modeler-websockets",
	HubRestapi:           "camunda/hub",
	HubWebsockets:        "camunda/hub-websockets",
	Keycloak:             "camunda/keycloak",
}

// Resolve returns the reference of img at version: the repository that
// spec.images renames it to, or the default repository, with a tag derived
// from version. The tag is version itself, except for Keycloak, whose tag is
// quay-optimized-<version>. p can be nil, which resolves the default
// repository.
func Resolve(p *v1.CamundaPlatformConfigSpec, img Image, version string) string {
	tag := TagPrefix(img) + version

	if repo := strings.TrimRight(override(p, img), "/"); repo != "" {
		return repo + ":" + tag
	}

	return DefaultRepository(img) + ":" + tag
}

// TagPrefix returns the text that Camunda puts in front of the version in the
// tag of img: quay-optimized- for Keycloak, and empty for every other image.
func TagPrefix(img Image) string {
	if img == Keycloak {
		return keycloakTagPrefix
	}

	return ""
}

// override returns the repository that spec.images renames img to, or empty
// when the platform config renames nothing.
func override(p *v1.CamundaPlatformConfigSpec, img Image) string {
	if p == nil || p.Images == nil {
		return ""
	}

	switch img {
	case Camunda:
		return p.Images.Camunda
	case Connectors:
		return p.Images.Connectors
	case Optimize:
		return p.Images.Optimize
	case Identity:
		return p.Images.Identity
	case Console:
		return p.Images.Console
	case WebModelerRestapi:
		return p.Images.WebModelerRestapi
	case WebModelerWebsockets:
		return p.Images.WebModelerWebsockets
	case HubRestapi:
		return p.Images.HubRestapi
	case HubWebsockets:
		return p.Images.HubWebsockets
	case Keycloak:
		return p.Images.Keycloak
	}

	return ""
}

// DefaultRepository returns the repository of img when spec.images renames
// nothing, or empty for an image that is not a constant of this package.
func DefaultRepository(img Image) string {
	return repositories[img]
}
