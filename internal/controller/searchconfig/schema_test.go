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

package searchconfig

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

var _ = Describe("SearchConfig schema", func() {
	DescribeTable(
		"admission",
		func(mutate func(*v1.SearchConfig), wantErr string) {
			obj := newSearchConfig()
			obj.Namespace = schemaTestNamespace
			mutate(obj)
			err := k8sClient.Create(ctx, obj)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry(
			"accepts the example of the design", func(o *v1.SearchConfig) {
				o.Spec.CASecretRef = &v1.LocalSecretKeyRef{Name: "orders-es-http-certs-public", Key: "ca.crt"}
				o.Spec.SnapshotRepository = "orders-backups"
				o.Spec.NodeCount = new(int32(3))
			}, "",
		),
		Entry(
			"refuses an engine other than elasticsearch", func(o *v1.SearchConfig) {
				o.Spec.Engine = "opensearch"
			}, "spec.engine",
		),
		Entry(
			"refuses no engine", func(o *v1.SearchConfig) {
				o.Spec.Engine = ""
			}, "spec.engine",
		),
		Entry(
			"refuses caSecretRef with an http endpoint", func(o *v1.SearchConfig) {
				o.Spec.Endpoint = "http://orders-es-http.orders.svc:9200"
				o.Spec.CASecretRef = &v1.LocalSecretKeyRef{Name: "orders-es-http-certs-public", Key: "ca.crt"}
			}, "caSecretRef requires an https endpoint",
		),
		Entry(
			"refuses caSecretRef with an empty key", func(o *v1.SearchConfig) {
				o.Spec.CASecretRef = &v1.LocalSecretKeyRef{Name: "orders-es-http-certs-public"}
			}, "key",
		),
		Entry(
			"refuses an endpoint that is no URL", func(o *v1.SearchConfig) {
				o.Spec.Endpoint = "not a url"
			}, "endpoint must be a valid http or https URL",
		),
		Entry(
			"refuses an ftp endpoint", func(o *v1.SearchConfig) {
				o.Spec.Endpoint = "ftp://orders-es-http:9200"
			}, "endpoint must be a valid http or https URL",
		),
		Entry(
			"refuses a node count of 0", func(o *v1.SearchConfig) {
				o.Spec.NodeCount = new(int32(0))
			}, "spec.nodeCount",
		),
		Entry(
			"refuses a snapshot repository that starts with a dash", func(o *v1.SearchConfig) {
				o.Spec.SnapshotRepository = "-bad"
			}, "spec.snapshotRepository",
		),
		Entry(
			// The name is a URL path segment of the Elasticsearch API, and a
			// slash would send the request to another path.
			"refuses a snapshot repository with a slash",
			func(o *v1.SearchConfig) { o.Spec.SnapshotRepository = "prod/main" },
			"spec.snapshotRepository",
		),
	)

	// The API server skips CEL rules after an enum error, so an update to an
	// engine that the enum does not hold fails on the enum, not on the rule
	// that keeps the engine immutable.
	It("refuses an update to an engine that the API server does not know", func() {
		obj := newSearchConfig()
		obj.Namespace = schemaTestNamespace
		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		base := obj.DeepCopy()
		obj.Spec.Engine = "opensearch"

		Expect(k8sClient.Patch(ctx, obj, client.MergeFrom(base))).
			To(MatchError(ContainSubstring("spec.engine: Unsupported value")))
	})

	// No update reaches this rule while the enum holds one engine, so the
	// spec reads the served schema.
	It("serves engine with a rule that keeps it immutable", func() {
		served := &unstructured.Unstructured{}
		served.SetGroupVersionKind(apiextensionsv1.SchemeGroupVersion.WithKind("CustomResourceDefinition"))
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: "searchconfigs.core.camunda.io"}, served)).To(Succeed())

		var crd apiextensionsv1.CustomResourceDefinition
		Expect(runtime.DefaultUnstructuredConverter.FromUnstructured(served.Object, &crd)).To(Succeed())

		Expect(crd.Spec.Versions).To(HaveLen(1))
		engine := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties["spec"].Properties["engine"]
		Expect(engine.XValidations).To(ContainElement(SatisfyAll(
			HaveField("Rule", "self == oldSelf"),
			HaveField("Message", "engine is immutable"),
		)))
	})

	It("admits an update of the endpoint that keeps the engine", func() {
		obj := newSearchConfig()
		obj.Namespace = schemaTestNamespace
		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		base := obj.DeepCopy()
		obj.Spec.Endpoint = "https://other-es-http.orders.svc:9200"

		Expect(k8sClient.Patch(ctx, obj, client.MergeFrom(base))).To(Succeed())
	})

	It("round-trips caSecretRef", func() {
		obj := newSearchConfig()
		obj.Namespace = schemaTestNamespace
		obj.Spec.CASecretRef = &v1.LocalSecretKeyRef{Name: "orders-es-http-certs-public", Key: "ca.crt"}

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		var fetched v1.SearchConfig
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), &fetched)).To(Succeed())
		Expect(fetched.Spec.CASecretRef).To(Equal(obj.Spec.CASecretRef))
	})
})
