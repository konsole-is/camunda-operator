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

package cloudnativepgclass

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

// numberedParameters returns n PostgreSQL parameters that no rule denies.
func numberedParameters(n int) map[string]string {
	set := make(map[string]string, n)
	for i := range n {
		set[fmt.Sprintf("custom.setting_%d", i)] = "on"
	}

	return set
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

	DescribeTable(
		"admission of the base backup schedule",
		func(schedule string, accepted bool) {
			settings := newSettings()
			settings.Spec.Archive = &providersv1.CloudNativePGArchive{BaseBackupSchedule: schedule}

			err := k8sClient.Create(ctx, settings)
			if accepted {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })
			} else {
				Expect(err).To(MatchError(ContainSubstring("spec.archive.baseBackupSchedule")))
			}
		},
		Entry("accepts the documented default", "0 0 2 * * *", true),
		Entry("accepts a step", "0 */15 * * * *", true),
		Entry("accepts a named weekday", "0 0 3 * * SUN", true),
		// CloudNativePG reads the first field as seconds, so the five-field
		// cron of a Kubernetes CronJob runs at a different time from the one
		// its author meant.
		Entry("refuses the five-field cron of a Kubernetes CronJob", "0 2 * * *", false),
		Entry("refuses a word", "0 0 2 * * daily", false),
		Entry("refuses seven fields", "0 0 2 * * * 2026", false),
		Entry("accepts a descriptor", "@daily", true),
		Entry("accepts a schedule that a manifest indented", "  0 0 2 * * *  ", true),
		// Each field is bounded to what CloudNativePG takes there, so a value
		// that reads plausibly but names no hour, no weekday, or no second is
		// refused rather than left to stop the base backups.
		Entry("refuses an hour of 24", "0 0 24 * * *", false),
		Entry("refuses a weekday of 7", "0 0 2 * * 7", false),
		Entry("refuses a month name in the seconds field", "JAN 0 0 * * *", false),
		// A number long enough to overflow the parser of CloudNativePG stops
		// the base backups, which is what the bounds on the field exist to
		// prevent. The numbers a schedule is written with are far shorter.
		Entry("refuses an @every interval of twenty-four digits", "@every 999999999999999999999999h", false),
		Entry("refuses a step of twenty digits", "0 0 2 * * */99999999999999999999", false),
		Entry("accepts a fractional @every interval", "@every 1.5h", true),
		Entry("accepts a step in the weekday field", "0 0 2 * * */2", true),
	)

	DescribeTable(
		"admission of the PostgreSQL parameters",
		func(parameters map[string]string, wantErr string) {
			settings := newSettings()
			settings.Spec.Parameters = parameters

			err := k8sClient.Create(ctx, settings)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry("accepts a parameter", map[string]string{"work_mem": "8MB"}, ""),
		Entry(
			"refuses a parameter that the archive depends on, and names it",
			map[string]string{"work_mem": "8MB", "archive_mode": "off"},
			"parameter archive_mode belongs to the operator or the provider and cannot be set",
		),
		Entry("accepts an extension parameter", map[string]string{"pg_stat_statements.max": "10000"}, ""),
		Entry(
			"refuses a name of CloudNativePG, and names it",
			map[string]string{"cnpg.config_sha256": "x"},
			"parameter cnpg.config_sha256 belongs to the operator or the provider and cannot be set",
		),
		Entry("accepts 64 parameters", numberedParameters(64), ""),
		Entry("refuses 65 parameters", numberedParameters(65), "spec.parameters"),
	)

	It("refuses a scrape interval that is not a Prometheus duration", func() {
		settings := newSettings()
		settings.Spec.Monitoring = &providersv1.CloudNativePGMonitoring{
			PodMonitor: &v1.PodMonitorSpec{Enabled: true, Interval: "every 30 seconds"},
		}

		Expect(k8sClient.Create(ctx, settings)).To(MatchError(ContainSubstring("interval")))
	})
})
