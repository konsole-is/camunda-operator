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

package eckclass

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// maxOffers is the most size offers that a class can hold.
const maxOffers = 32

// quantity returns a pointer to the parsed quantity s.
func quantity(s string) *resource.Quantity {
	q := resource.MustParse(s)
	return &q
}

// offers returns n size offers with distinct names.
func offers(n int) []v1.ServerSizeOffer {
	out := make([]v1.ServerSizeOffer, 0, n)
	for i := range n {
		out = append(out, v1.ServerSizeOffer{
			Name: fmt.Sprintf("size-%d", i),
			Size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: quantity("1"), Memory: quantity("2Gi")},
				Limits:   &v1.CPUAndMemory{Memory: quantity("2Gi")},
			}},
		})
	}

	return out
}

// smallOffer returns one valid size offer with the given name and
// description.
func smallOffer(name, description string) []v1.ServerSizeOffer {
	return []v1.ServerSizeOffer{{
		Name:        name,
		Description: description,
		Size: v1.ServerSize{Resources: &v1.ServerResources{
			Requests: &v1.CPUAndMemory{Memory: quantity("2Gi")},
		}},
	}}
}

// withoutField returns obj as an unstructured object without the field at
// path, so that the request leaves the field out where the typed client
// sends an empty value.
func withoutField(obj client.Object, kind string, path ...string) *unstructured.Unstructured {
	GinkgoHelper()

	content, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
	Expect(err).NotTo(HaveOccurred())
	u := &unstructured.Unstructured{Object: content}
	u.SetGroupVersionKind(v1.GroupVersion.WithKind(kind))
	unstructured.RemoveNestedField(u.Object, path...)

	return u
}

// expectAdmission creates obj and expects the API server to accept it when
// wantErr is empty, or to refuse it with an error that contains wantErr.
func expectAdmission(obj client.Object, wantErr string) {
	GinkgoHelper()

	err := k8sClient.Create(ctx, obj)
	if wantErr == "" {
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
		return
	}

	Expect(err).To(MatchError(ContainSubstring(wantErr)))
}

var _ = Describe("SearchServerClass schema", func() {
	DescribeTable(
		"admission",
		func(mutate func(*v1.SearchServerClass), wantErr string) {
			class := newClass("default")
			mutate(class)
			expectAdmission(class, wantErr)
		},
		Entry(
			"accepts a class with a size offer", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = []v1.ServerSizeOffer{{
					Name:        "small",
					Description: "For development.",
					Size: v1.ServerSize{Resources: &v1.ServerResources{
						Requests: &v1.CPUAndMemory{CPU: quantity("500m"), Memory: quantity("2Gi")},
						Limits:   &v1.CPUAndMemory{Memory: quantity("2Gi")},
					}},
				}}
			}, "",
		),
		Entry(
			"refuses a controller without a domain prefix", func(c *v1.SearchServerClass) {
				c.Spec.Controller = "eck"
			}, "spec.controller",
		),
		Entry(
			"accepts a controller of 253 characters", func(c *v1.SearchServerClass) {
				c.Spec.Controller = "example.com/" + strings.Repeat("a", 241)
			}, "",
		),
		Entry(
			"refuses a controller of 254 characters", func(c *v1.SearchServerClass) {
				c.Spec.Controller = "example.com/" + strings.Repeat("a", 242)
			}, "spec.controller",
		),
		Entry(
			"refuses a settings name with upper-case letters", func(c *v1.SearchServerClass) {
				c.Spec.ParametersRef.Name = "Default"
			}, "spec.parametersRef.name",
		),
		Entry(
			"refuses a size with no form", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = []v1.ServerSizeOffer{{Name: "small"}}
			}, "size needs resources, instanceClass, or both",
		),
		Entry(
			"accepts as many offers as the cap", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = offers(maxOffers)
			}, "",
		),
		Entry(
			"refuses one offer more than the cap", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = offers(maxOffers + 1)
			}, "spec.sizes",
		),
		Entry(
			"refuses two offers of one name", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = append(smallOffer("small", ""), smallOffer("small", "")...)
			}, "Duplicate value",
		),
		Entry(
			"refuses an offer name with upper-case letters", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = smallOffer("Small", "")
			}, "spec.sizes[0].name",
		),
		Entry(
			"accepts an offer name of 63 characters", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = smallOffer(strings.Repeat("a", 63), "")
			}, "",
		),
		Entry(
			"refuses an offer name of 64 characters", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = smallOffer(strings.Repeat("a", 64), "")
			}, "spec.sizes[0].name",
		),
		Entry(
			"accepts a description of 256 characters", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = smallOffer("small", strings.Repeat("a", 256))
			}, "",
		),
		Entry(
			"refuses a description of 257 characters", func(c *v1.SearchServerClass) {
				c.Spec.Sizes = smallOffer("small", strings.Repeat("a", 257))
			}, "spec.sizes[0].description",
		),
	)

	DescribeTable(
		"admission of a class without a required field",
		func(path []string, wantErr string) {
			expectAdmission(withoutField(newClass("default"), "SearchServerClass", path...), wantErr)
		},
		Entry("refuses a class without controller", []string{"spec", "controller"}, "spec.controller"),
		Entry(
			"refuses a parametersRef without group",
			[]string{"spec", "parametersRef", "group"}, "spec.parametersRef.group",
		),
		Entry(
			"refuses a parametersRef without kind",
			[]string{"spec", "parametersRef", "kind"}, "spec.parametersRef.kind",
		),
		Entry(
			"refuses a parametersRef without name",
			[]string{"spec", "parametersRef", "name"}, "spec.parametersRef.name",
		),
	)

	It("refuses a change of controller", func() {
		class := newClass("default")
		create(class)

		original := class.DeepCopy()
		class.Spec.Controller = "example.com/other"

		Expect(k8sClient.Patch(ctx, class, client.MergeFrom(original))).
			To(MatchError(ContainSubstring("controller is immutable")))
	})

	It("is cluster-scoped", func() {
		namespaced, err := k8sClient.IsObjectNamespaced(&v1.SearchServerClass{})
		Expect(err).NotTo(HaveOccurred())
		Expect(namespaced).To(BeFalse())
	})
})

var _ = Describe("ECKSettings schema", func() {
	DescribeTable(
		"admission",
		func(mutate func(*providersv1.ECKSettings), wantErr string) {
			settings := newSettings()
			mutate(settings)
			expectAdmission(settings, wantErr)
		},
		Entry(
			"accepts the retention policy Retain", func(s *providersv1.ECKSettings) {
				s.Spec.PersistentVolumeClaimRetentionPolicy = &v1.PersistentVolumeClaimRetentionPolicy{
					WhenDeleted: v1.RetainPersistentVolumeClaimRetentionPolicyType,
				}
			}, "",
		),
		Entry(
			"refuses a retention policy outside the enum", func(s *providersv1.ECKSettings) {
				s.Spec.PersistentVolumeClaimRetentionPolicy = &v1.PersistentVolumeClaimRetentionPolicy{
					WhenDeleted: v1.PersistentVolumeClaimRetentionPolicyType("Keep"),
				}
			}, "spec.persistentVolumeClaimRetentionPolicy.whenDeleted",
		),
		Entry(
			"accepts a secure settings Secret with an entry", func(s *providersv1.ECKSettings) {
				s.Spec.SecureSettings = []providersv1.SecureSettingsSource{{
					SecretName: "keystore",
					Entries:    []providersv1.SecureSettingEntry{{Key: "token", Path: "xpack.token"}},
				}}
			}, "",
		),
		Entry(
			"refuses an empty secretName", func(s *providersv1.ECKSettings) {
				s.Spec.SecureSettings = []providersv1.SecureSettingsSource{{}}
			}, "spec.secureSettings[0].secretName",
		),
		Entry(
			"refuses an entry with an empty key", func(s *providersv1.ECKSettings) {
				s.Spec.SecureSettings = []providersv1.SecureSettingsSource{{
					SecretName: "keystore",
					Entries:    []providersv1.SecureSettingEntry{{Path: "xpack.token"}},
				}}
			}, "spec.secureSettings[0].entries[0].key",
		),
		Entry(
			"refuses an entry with an empty path", func(s *providersv1.ECKSettings) {
				s.Spec.SecureSettings = []providersv1.SecureSettingsSource{{
					SecretName: "keystore",
					Entries:    []providersv1.SecureSettingEntry{{Key: "token"}},
				}}
			}, "spec.secureSettings[0].entries[0].path",
		),
	)

	It("is cluster-scoped", func() {
		namespaced, err := k8sClient.IsObjectNamespaced(&providersv1.ECKSettings{})
		Expect(err).NotTo(HaveOccurred())
		Expect(namespaced).To(BeFalse())
	})
})
