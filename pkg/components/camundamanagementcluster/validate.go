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
	"fmt"
	"strings"

	"github.com/Masterminds/semver/v3"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// camundaField is one Camunda version field of the spec.
type camundaField struct {
	field   string
	version string
}

// referencedDatabase is one databaseConfigRef of the spec.
type referencedDatabase struct {
	field string
	ref   string
}

// ValidateSpec checks supported versions, the web apps for the Identity
// minor, distinct database and service account names, and a stable Hub
// database address on planes that follow a release. It returns nil on
// success or a failure naming the field with reason UnsupportedVersion
// or InvalidReference.
func ValidateSpec(mc *v1.CamundaManagementCluster) *conditions.PreCheckFailure {
	fields := []camundaField{{field: "spec.identity.version", version: mc.Spec.Identity.Version}}
	if console := mc.Spec.Console; console != nil {
		fields = append(fields, camundaField{field: "spec.console.version", version: console.Version})
	}
	if webModeler := mc.Spec.WebModeler; webModeler != nil {
		fields = append(fields, camundaField{field: "spec.webModeler.version", version: webModeler.Version})
	}
	if hub := mc.Spec.Hub; hub != nil {
		fields = append(fields, camundaField{field: "spec.hub.version", version: hub.Version})
	}

	missing := func(field string) *conditions.PreCheckFailure {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonInvalidReference,
			Message: field + " is missing from both the plane and its management release",
		}
	}
	if k := mc.Spec.IdentityProvider.Keycloak; k != nil && k.Version == "" {
		return missing("spec.identityProvider.keycloak.version")
	}
	var problems []string
	for _, f := range fields {
		if f.version == "" {
			return missing(f.field)
		}
		if err := camundaversion.Supported(f.version); err != nil {
			problems = append(problems, f.field+": "+err.Error())
		}
	}
	problems = append(problems, checkWebApplications(mc)...)

	if keycloak := mc.Spec.IdentityProvider.Keycloak; keycloak != nil {
		if problem := checkKeycloakVersion(mc.Spec.Identity.Version, keycloak.Version); problem != "" {
			problems = append(problems, problem)
		}
	}

	if len(problems) > 0 {
		return &conditions.PreCheckFailure{
			Reason:  v1.ReasonUnsupportedVersion,
			Message: strings.Join(problems, "; "),
		}
	}

	if hub := mc.Spec.Hub; mc.Spec.ReleaseRef != "" && hub != nil && hub.Restapi != nil {
		for _, env := range hub.Restapi.ExtraEnv {
			if env.Name != envDatasourceURL {
				continue
			}
			address, _, _ := strings.Cut(env.Value, "?")
			if strings.Contains(address, "$(") {
				return &conditions.PreCheckFailure{
					Reason: v1.ReasonInvalidReference,
					Message: "spec.hub.restapi.extraEnv: set the address in " + envDatasourceURL +
						" without variable expansion so Hub can identify the database for migration",
				}
			}
		}
	}

	if failure := checkDistinctDatabases(mc); failure != nil {
		return failure
	}

	return checkDistinctServiceAccounts(mc)
}

// checkWebApplications returns a problem for each web application that the
// minor of its version does not run, and for each that Management Identity
// cannot serve. A version whose minor the operator does not support has a
// problem of its own, so it adds none here.
func checkWebApplications(mc *v1.CamundaManagementCluster) []string {
	spec := mc.Spec

	var legacy []camundaField
	if spec.Console != nil {
		legacy = append(legacy, camundaField{field: "spec.console.version", version: spec.Console.Version})
	}
	if spec.WebModeler != nil {
		legacy = append(legacy, camundaField{field: "spec.webModeler.version", version: spec.WebModeler.Version})
	}

	var problems []string
	for _, f := range legacy {
		if hub, known := runsHub(f.version); known && hub {
			problems = append(problems, fmt.Sprintf(
				"%s is %s; Camunda 8.10 replaces Console and Web Modeler with Hub, so set spec.hub instead",
				f.field, f.version,
			))
		}
	}

	identityHub, identityKnown := runsHub(spec.Identity.Version)
	if spec.Hub != nil {
		if hub, known := runsHub(spec.Hub.Version); known && !hub {
			problems = append(problems, fmt.Sprintf(
				"spec.hub.version is %s; Hub needs Camunda 8.10 or later", spec.Hub.Version,
			))
		}
		if identityKnown && !identityHub {
			problems = append(problems, fmt.Sprintf(
				"spec.identity.version is %s; Hub needs Management Identity 8.10 or later",
				spec.Identity.Version,
			))
		}
	}
	if len(legacy) > 0 && identityKnown && identityHub {
		problems = append(problems, fmt.Sprintf(
			"spec.identity.version is %s; Management Identity 8.10 serves Hub only, so set spec.hub "+
				"instead of console and webModeler",
			spec.Identity.Version,
		))
	}

	return problems
}

// runsHub reports whether the minor of a Camunda version runs Hub in place of
// Console and Web Modeler. known is false for a minor that the operator does
// not support.
func runsHub(version string) (hub, known bool) {
	minor, err := camundaversion.MinorOf(version)
	if err != nil {
		return false, false
	}
	facts, ok := camundaversion.FactsFor(minor)
	if !ok {
		return false, false
	}

	return facts.Management == camundaversion.Hub, true
}

// checkKeycloakVersion returns the problem of a Keycloak version outside the
// range of the minor of Management Identity, or the empty string. A minor
// that the operator does not support has no range, and its own problem
// names it.
func checkKeycloakVersion(identityVersion, version string) string {
	minor, err := camundaversion.MinorOf(identityVersion)
	if err != nil {
		return ""
	}
	facts, ok := camundaversion.FactsFor(minor)
	if !ok {
		return ""
	}

	const field = "spec.identityProvider.keycloak.version"
	switch {
	case !atLeast(version, facts.KeycloakFloor):
		return fmt.Sprintf("%s is %s; the operator supports %s and later", field, version, facts.KeycloakFloor)
	case atLeast(version, facts.KeycloakCeil):
		return fmt.Sprintf("%s is %s; the operator supports versions below %s", field, version, facts.KeycloakCeil)
	}

	return ""
}

// atLeast reports whether version is floor or later. A version that does not
// parse is below every floor.
func atLeast(version, floor string) bool {
	// The CRD pattern of the field admits a leading zero, such as 26.01.0.
	// NewVersion reads it as 26.1.0, and StrictNewVersion refuses it.
	got, err := semver.NewVersion(version)
	if err != nil {
		return false
	}
	want, err := semver.NewVersion(floor)
	if err != nil {
		return false
	}

	return !got.LessThan(want)
}

// checkDistinctDatabases refuses two components that name one DatabaseConfig.
// Management Identity, Keycloak, Web Modeler, and Hub each own every table of
// the database they open, so two of them in one database overwrite each other.
func checkDistinctDatabases(mc *v1.CamundaManagementCluster) *conditions.PreCheckFailure {
	refs := []referencedDatabase{
		{"spec.identity.databaseConfigRef", mc.Spec.Identity.DatabaseConfigRef},
	}
	if keycloak := mc.Spec.IdentityProvider.Keycloak; keycloak != nil {
		refs = append(refs, referencedDatabase{
			"spec.identityProvider.keycloak.databaseConfigRef", keycloak.DatabaseConfigRef,
		})
	}
	if webModeler := mc.Spec.WebModeler; webModeler != nil {
		refs = append(refs, referencedDatabase{
			"spec.webModeler.databaseConfigRef", webModeler.DatabaseConfigRef,
		})
	}
	if hub := mc.Spec.Hub; hub != nil {
		refs = append(refs, referencedDatabase{"spec.hub.databaseConfigRef", hub.DatabaseConfigRef})
	}

	seen := map[string]string{}
	for _, r := range refs {
		if first, taken := seen[r.ref]; taken {
			return &conditions.PreCheckFailure{
				Reason: v1.ReasonInvalidReference,
				Message: fmt.Sprintf(
					"%s and %s both name DatabaseConfig %q; each component needs a database of its own",
					first, r.field, r.ref,
				),
			}
		}
		seen[r.ref] = r.field
	}

	return nil
}

// checkDistinctServiceAccounts refuses two used accounts of one name. The
// operator would apply one account twice, and a component with an account of
// its own would get the access of the other.
func checkDistinctServiceAccounts(mc *v1.CamundaManagementCluster) *conditions.PreCheckFailure {
	seen := map[string]string{}
	for _, a := range accounts(mc) {
		if !a.used {
			continue
		}
		if first, taken := seen[a.name]; taken {
			return &conditions.PreCheckFailure{
				Reason: v1.ReasonInvalidReference,
				Message: fmt.Sprintf(
					"%s and %s both name ServiceAccount %q; each needs an account of its own",
					first, a.field, a.name,
				),
			}
		}
		seen[a.name] = a.field
	}

	return nil
}

// NewerThanPlane reports whether a CamundaCluster of clusterVersion runs a
// newer Camunda minor than the Management Identity of mc. Such a plane does
// not serve the cluster, because Console and Web Modeler of 8.9 do not know
// 8.10, while Hub of 8.10 lists 8.9 clusters too. A version that does not
// parse, such as the empty version of a cluster that publishes none yet, is
// not newer.
func NewerThanPlane(mc *v1.CamundaManagementCluster, clusterVersion string) bool {
	cluster, err := camundaversion.MinorOf(clusterVersion)
	if err != nil {
		return false
	}
	plane, err := camundaversion.MinorOf(mc.Spec.Identity.Version)
	if err != nil {
		return false
	}
	order, err := cluster.Compare(plane)

	return err == nil && order > 0
}
