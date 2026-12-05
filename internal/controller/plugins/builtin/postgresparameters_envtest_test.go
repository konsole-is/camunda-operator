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

package builtin

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
)

// settingsAdmitted reports whether the API server admits CloudNativePG
// settings with parameters. The create is a dry run.
func settingsAdmitted(parameters map[string]string) bool {
	GinkgoHelper()

	settings := &providersv1.CloudNativePGSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "parameters-" + utilrand.String(6)},
		Spec:       providersv1.CloudNativePGSettingsSpec{Parameters: parameters},
	}

	return k8sClient.Create(ctx, settings, client.DryRunAll) == nil
}

// numberedParameters returns the JSON object of n PostgreSQL parameters that
// no rule denies.
func numberedParameters(n int) string {
	members := make([]string, 0, n)
	for i := range n {
		members = append(members, `"custom.setting_`+strconv.Itoa(i)+`":"on"`)
	}

	return "{" + strings.Join(members, ",") + "}"
}

// deniedNames returns the names that the denylist rule of the API refuses, as
// the rule names them, so a name added to the list is checked in each place
// at once.
func deniedNames() []string {
	quoted := regexp.MustCompile(`'([a-z_]+)'`).FindAllStringSubmatch(v1.DeniedPostgresParametersRule, -1)
	names := make([]string, 0, len(quoted))
	for _, match := range quoted {
		names = append(names, match[1])
	}

	return names
}

// parameterEntries returns the rows of the table: the parameters, whether the
// API server admits them, and whether the options accept them.
func parameterEntries() []TableEntry {
	entries := []TableEntry{
		Entry("a parameter", `{"work_mem":"16MB"}`, true, true),
		Entry("an extension parameter", `{"pg_stat_statements.max":"10000"}`, true, true),
		Entry("no parameter", `{}`, true, true),
		Entry("64 parameters", numberedParameters(64), true, true),
		Entry("65 parameters", numberedParameters(65), false, false),
		Entry("a value that is not a string", `{"max_connections":300}`, false, false),
		// The CRDs cannot check a name or a value: their rule costs more
		// than the budget of the API server. The server leaves such a
		// parameter off its cluster, and the options refuse it at the claim.
		Entry("a name with a trailing space", `{"wal_level ":"minimal"}`, true, false),
		Entry("a name with a tab", `{"work_mem\t":"1MB"}`, true, false),
		Entry("a name with a line break", `{"work_mem\narchive_command":"sh"}`, true, false),
		Entry("a name with a NUL", `{"work_mem\u0000":"1MB"}`, true, false),
		Entry("a name with a leading digit", `{"1work_mem":"1MB"}`, true, false),
		Entry("a name with an upper-case letter", `{"PORT":"5433"}`, true, false),
		Entry("a value with a line break", `{"work_mem":"1MB'\narchive_command = 'sh"}`, true, false),
		Entry("a value with a backslash", `{"search_path":"a\\b"}`, true, false),
		Entry("a name of CloudNativePG", `{"cnpg.config_sha256":"x"}`, false, false),
	}
	for _, name := range deniedNames() {
		entries = append(entries, Entry("the denied "+name, `{"work_mem":"16MB","`+name+`":"x"}`, false, false))
	}

	return entries
}

// The built-in options check the parameters of a claim against the rules of
// the DatabaseServer schema and the rules the server applies itself, so a
// refused parameter fails at the claim and not at each pass of the server.
var _ = Describe("The PostgreSQL parameter rules of the database server options", func() {
	It("checks each name of the denylist", func() {
		Expect(deniedNames()).To(HaveLen(23))
	})

	DescribeTable(
		"agree with the DatabaseServer and the CloudNativePG settings schemas",
		func(parameters string, admittedByAPI, acceptedByOptions bool) {
			var parsed map[string]any
			Expect(json.Unmarshal([]byte(parameters), &parsed)).To(Succeed())

			// A value that is not a string never reaches a typed map, so
			// the API server gets the raw object.
			Expect(rawServerAdmitted(parsed)).To(Equal(admittedByAPI), "the DatabaseServer schema")

			if typed, ok := stringMap(parsed); ok {
				Expect(settingsAdmitted(typed)).To(Equal(admittedByAPI), "the CloudNativePG settings schema")
			}
			for place, accepted := range builtinAccepts(`"parameters":` + parameters) {
				Expect(accepted).To(Equal(acceptedByOptions), place)
			}
		},
		parameterEntries(),
	)

	It("names the refused parameter on the request", func() {
		schema, err := newParameterSchema(schemaOfRegistration(pluginstartup.RegistrationDatabaseServer))
		Expect(err).NotTo(HaveOccurred())
		r := &Reconciler{
			APIReader: k8sClient,
			schemas:   map[string]*parameterSchema{pluginstartup.RegistrationDatabaseServer: schema},
		}

		request := requestFor(
			pluginstartup.RegistrationDatabaseServer,
			`{"class":"cloudnative-pg","releaseRef":"camunda-8-9","overrides":{"parameters":{"port":"5433"}}}`,
		)
		request.Spec.ClaimRef = pluginsv1alpha1.ClaimRef{Name: "orders"}
		_, err = r.build(ctx, request, handlers()[pluginstartup.RegistrationDatabaseServer])

		Expect(err).To(MatchError(ContainSubstring(
			"parameter port belongs to the operator or the provider and cannot be set",
		)))
		Expect(err).To(MatchError(ContainSubstring("spec.parameters.overrides.parameters")))
	})
})

// rawServerAdmitted reports whether the API server admits a DatabaseServer
// whose spec.parameters is the JSON value parameters. The create is a dry run.
func rawServerAdmitted(parameters map[string]any) bool {
	GinkgoHelper()

	server := map[string]any{
		"apiVersion": v1.GroupVersion.String(),
		"kind":       "DatabaseServer",
		"metadata":   map[string]any{"name": "parameters-" + utilrand.String(6), "namespace": "default"},
		"spec": map[string]any{
			"class":                "cloudnative-pg",
			"version":              "17",
			"databaseServerConfig": "orders",
			"parameters":           parameters,
		},
	}

	return k8sClient.Create(ctx, &unstructured.Unstructured{Object: server}, client.DryRunAll) == nil
}

// stringMap returns parameters as a map of strings, and whether each value is
// a string.
func stringMap(parameters map[string]any) (map[string]string, bool) {
	out := make(map[string]string, len(parameters))
	for name, value := range parameters {
		s, ok := value.(string)
		if !ok {
			return nil, false
		}
		out[name] = s
	}

	return out, true
}
