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
	"errors"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/serversize"
)

// serverAdmitted reports whether the API server admits a DatabaseServer
// whose spec mutate changes. The create is a dry run.
func serverAdmitted(mutate func(*v1.DatabaseServerSpec)) bool {
	GinkgoHelper()

	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "size-" + utilrand.String(6), Namespace: "default"},
		Spec: v1.DatabaseServerSpec{
			Class:                "cloudnative-pg",
			Version:              "17",
			Storage:              &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			DatabaseServerConfig: "orders",
		},
	}
	mutate(&server.Spec)

	return k8sClient.Create(ctx, server, client.DryRunAll) == nil
}

// searchServerAdmitted reports whether the API server admits a SearchServer
// whose spec mutate changes. The create is a dry run.
func searchServerAdmitted(mutate func(*v1.SearchServerSpec)) bool {
	GinkgoHelper()

	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "size-" + utilrand.String(6), Namespace: "default"},
		Spec: v1.SearchServerSpec{
			Class:        "eck",
			Engine:       v1.SearchEngineElasticsearch,
			ReleaseRef:   "camunda",
			SearchConfig: "orders",
		},
	}
	mutate(&server.Spec)

	return k8sClient.Create(ctx, server, client.DryRunAll) == nil
}

// databaseOptions holds the required parameters of each database server
// registration.
var databaseOptions = map[string]string{
	pluginstartup.RegistrationDatabaseServer:           `"class":"cloudnative-pg","releaseRef":"camunda-8-9"`,
	pluginstartup.RegistrationManagementDatabaseServer: `"class":"cloudnative-pg","releaseRef":"plane"`,
}

// searchOptions holds the required parameters of the search server
// registration.
var searchOptions = map[string]string{
	pluginstartup.RegistrationSearchServer: `"class":"eck","releaseRef":"camunda"`,
}

// builtinAccepts reports, for each database server registration and for the
// parameters of the registration and of the overrides, whether the built-in
// accepts a request whose parameters hold the JSON member member.
func builtinAccepts(member string) map[string]bool {
	GinkgoHelper()
	return optionsAccept(databaseOptions, member)
}

// optionsAccept reports, for each registration of options and for the
// parameters of the registration and of the overrides, whether the built-in
// accepts a request whose parameters hold the required parameters of options
// and the JSON member member.
func optionsAccept(options map[string]string, member string) map[string]bool {
	GinkgoHelper()

	verdicts := map[string]bool{}
	for registration, required := range options {
		for place, parameters := range map[string]string{
			"parameters": "{" + required + "," + member + "}",
			"overrides":  "{" + required + `,"overrides":{` + member + "}}",
		} {
			verdicts[registration+" "+place] = builtinBuild(registration, parameters) == nil
		}
	}

	return verdicts
}

// builtinBuild returns the error of the built-in for a request of the
// registration with parameters.
func builtinBuild(registration, parameters string) error {
	GinkgoHelper()

	schema, err := newParameterSchema(schemaOfRegistration(registration))
	Expect(err).NotTo(HaveOccurred())
	r := &Reconciler{
		APIReader: k8sClient,
		schemas:   map[string]*parameterSchema{registration: schema},
	}

	request := requestFor(registration, parameters)
	request.Spec.ClaimRef = pluginsv1alpha1.ClaimRef{Name: "orders"}
	_, err = r.build(ctx, request, handlers()[registration])
	return err
}

// schemaOfRegistration returns the parameter schema of the built-in
// registration name.
func schemaOfRegistration(name string) *apiextensionsv1.JSON {
	GinkgoHelper()

	for _, reg := range pluginstartup.Registrations("0.3.0", testServiceAccount) {
		if reg.Name == name {
			return reg.Spec.Parameters
		}
	}

	Fail("no built-in registration " + name)
	return nil
}

// sizeEntries returns the sizes that both server kinds check, each with
// whether the schema admits it.
func sizeEntries() []TableEntry {
	return []TableEntry{
		Entry("a valid size", `{"resources":{"requests":{"cpu":"1"},"limits":{"cpu":"2"}}}`, true),
		Entry("an instance class", `{"instanceClass":"db.t4g.medium"}`, true),
		Entry("an empty size", `{}`, false),
		Entry("a limit below its request", `{"resources":{"requests":{"cpu":"2"},"limits":{"cpu":"1"}}}`, false),
		Entry("a negative amount", `{"resources":{"requests":{"memory":"-1Gi"}}}`, false),
		Entry("an instance class with a character the pattern refuses", `{"instanceClass":"db_t4g"}`, false),
		Entry("an uppercase instance class", `{"instanceClass":"DB.T4G.MEDIUM"}`, false),
		Entry("an instance class of 63 characters", `{"instanceClass":"`+strings.Repeat("a", 63)+`"}`, true),
		Entry("an instance class of 64 characters", `{"instanceClass":"`+strings.Repeat("a", 64)+`"}`, false),
	}
}

// The built-in options and serversize hold their own copy of each rule that
// the DatabaseServer schema states, so every row must get the same verdict
// from each of them.
var _ = Describe("The size rules of the database server options", func() {
	DescribeTable(
		"agree with the DatabaseServer schema on a size",
		func(size string, valid bool) {
			var parsed v1.ServerSize
			Expect(json.Unmarshal([]byte(size), &parsed)).To(Succeed())

			admitted := serverAdmitted(func(spec *v1.DatabaseServerSpec) { spec.Size = &parsed })
			Expect(admitted).To(Equal(valid), "the API server")

			Expect(serversize.Check(parsed) == nil).To(Equal(admitted), "serversize.Check")
			for place, accepted := range builtinAccepts(`"size":` + size) {
				Expect(accepted).To(Equal(admitted), place)
			}
		},
		sizeEntries(),
	)

	DescribeTable(
		"agree with the DatabaseServer schema on the instances",
		func(instances int32, valid bool) {
			admitted := serverAdmitted(func(spec *v1.DatabaseServerSpec) { spec.Instances = &instances })
			Expect(admitted).To(Equal(valid), "the API server")

			for place, accepted := range builtinAccepts(`"instances":` + strconv.Itoa(int(instances))) {
				Expect(accepted).To(Equal(admitted), place)
			}
		},
		Entry("one instance", int32(1), true),
		Entry("no instance", int32(0), false),
	)
})

// The search server option holds its own copy of each rule that the
// SearchServer schema states, so every row must get the same verdict from
// each of them.
var _ = Describe("The size rules of the search server option", func() {
	DescribeTable(
		"agree with the SearchServer schema on a size",
		func(size string, valid bool) {
			var parsed v1.ServerSize
			Expect(json.Unmarshal([]byte(size), &parsed)).To(Succeed())

			admitted := searchServerAdmitted(func(spec *v1.SearchServerSpec) { spec.Size = &parsed })
			Expect(admitted).To(Equal(valid), "the API server")

			Expect(serversize.Check(parsed) == nil).To(Equal(admitted), "serversize.Check")
			for place, accepted := range optionsAccept(searchOptions, `"size":`+size) {
				Expect(accepted).To(Equal(admitted), place)
			}
		},
		sizeEntries(),
	)

	DescribeTable(
		"agree with the SearchServer schema on the instances",
		func(instances int32, valid bool) {
			admitted := searchServerAdmitted(func(spec *v1.SearchServerSpec) { spec.Instances = &instances })
			Expect(admitted).To(Equal(valid), "the API server")

			member := `"instances":` + strconv.Itoa(int(instances))
			for place, accepted := range optionsAccept(searchOptions, member) {
				Expect(accepted).To(Equal(admitted), place)
			}
		},
		Entry("one instance", int32(1), true),
		Entry("no instance", int32(0), false),
	)

	DescribeTable(
		"accept only an engine that a SearchServer accepts, and default an absent one",
		func(engine string, valid bool) {
			parameters := `{` + searchOptions[pluginstartup.RegistrationSearchServer] + engine + `}`
			err := builtinBuild(pluginstartup.RegistrationSearchServer, parameters)
			if valid {
				Expect(err).NotTo(HaveOccurred())
				return
			}

			var failure *conditions.PreCheckFailure
			Expect(errors.As(err, &failure)).To(BeTrue(), "a refusal of the parameters")
			Expect(failure.Reason).To(Equal(pluginsv1alpha1.ReasonInvalidParameters))
		},
		Entry("elasticsearch", `,"engine":"elasticsearch"`, true),
		Entry("no engine", ``, true),
		Entry("opensearch", `,"engine":"opensearch"`, false),
	)
})
