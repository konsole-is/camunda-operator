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

package databaseserverclass

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/resource"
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

// offers returns n size offers with distinct names, each with both forms.
func offers(n int) []v1.DatabaseServerSizeOffer {
	out := make([]v1.DatabaseServerSizeOffer, 0, n)
	for i := range n {
		out = append(out, v1.DatabaseServerSizeOffer{
			Name: fmt.Sprintf("size-%d", i),
			Size: v1.DatabaseServerSize{
				Resources: &v1.DatabaseServerResources{
					Requests: &v1.CPUAndMemory{CPU: quantity("1"), Memory: quantity("2Gi")},
					Limits:   &v1.CPUAndMemory{CPU: quantity("2"), Memory: quantity("2Gi")},
				},
				InstanceClass: "db.t4g.medium",
			},
		})
	}

	return out
}

var _ = Describe("DatabaseServerClass schema", func() {
	DescribeTable(
		"admission",
		func(mutate func(*v1.DatabaseServerClass), wantErr string) {
			class := newClass("default")
			mutate(class)
			err := k8sClient.Create(ctx, class)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, class) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry(
			"accepts the example of the design", func(c *v1.DatabaseServerClass) {
				c.Spec.Sizes = []v1.DatabaseServerSizeOffer{{
					Name:        "small",
					Description: "For development.",
					Size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
						Requests: &v1.CPUAndMemory{CPU: quantity("1"), Memory: quantity("2Gi")},
						Limits:   &v1.CPUAndMemory{Memory: quantity("2Gi")},
					}},
				}}
			}, "",
		),
		Entry(
			"refuses a class without controller", func(c *v1.DatabaseServerClass) {
				c.Spec.Controller = ""
			}, "spec.controller",
		),
		Entry(
			"refuses a controller without a domain prefix", func(c *v1.DatabaseServerClass) {
				c.Spec.Controller = "cloudnative-pg"
			}, "spec.controller",
		),
		Entry(
			"refuses a size with no form", func(c *v1.DatabaseServerClass) {
				c.Spec.Sizes = []v1.DatabaseServerSizeOffer{{Name: "small"}}
			}, "size needs resources, instanceClass, or both",
		),
		Entry(
			"accepts as many offers as the cap", func(c *v1.DatabaseServerClass) {
				c.Spec.Sizes = offers(maxOffers)
			}, "",
		),
		Entry(
			"refuses one offer more than the cap", func(c *v1.DatabaseServerClass) {
				c.Spec.Sizes = offers(maxOffers + 1)
			}, "spec.sizes",
		),
		Entry(
			"refuses two offers of one name", func(c *v1.DatabaseServerClass) {
				size := v1.DatabaseServerSize{InstanceClass: "db.t4g.small"}
				c.Spec.Sizes = []v1.DatabaseServerSizeOffer{
					{Name: "small", Size: size},
					{Name: "small", Size: size},
				}
			}, "Duplicate value",
		),
		Entry(
			"refuses an instance class with upper-case letters", func(c *v1.DatabaseServerClass) {
				c.Spec.Sizes = []v1.DatabaseServerSizeOffer{{
					Name: "small",
					Size: v1.DatabaseServerSize{InstanceClass: "DB.T4G.SMALL"},
				}}
			}, "instanceClass",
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
})

var _ = Describe("CloudNativePGSettings schema", func() {
	It("defaults the image repository and the base backup schedule of an empty object", func() {
		settings := newSettings()
		create(settings)

		var latest providersv1.CloudNativePGSettings
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(settings), &latest)).To(Succeed())
		Expect(latest.Spec.ImageRepository).To(Equal("ghcr.io/cloudnative-pg/postgresql"))
		Expect(latest.Spec.Archive).To(Equal(&providersv1.CloudNativePGArchive{BaseBackupSchedule: "0 0 2 * * *"}))
	})

	It("refuses the five-field cron of a Kubernetes CronJob", func() {
		settings := newSettings()
		settings.Spec.Archive = &providersv1.CloudNativePGArchive{BaseBackupSchedule: "0 2 * * *"}

		Expect(k8sClient.Create(ctx, settings)).To(MatchError(ContainSubstring("spec.archive.baseBackupSchedule")))
	})
})
