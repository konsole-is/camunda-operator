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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
)

// The specs share the shipped class and settings that the start task of the
// suite created, so they run in order.
var _ = Describe("Shipped", Ordered, func() {
	shippedClass := client.ObjectKey{Name: components.ShippedClass}
	shippedSettings := client.ObjectKey{Name: components.ShippedSettings}

	It("creates the class and the settings at the start of the manager", func() {
		var class v1.DatabaseServerClass
		Eventually(func() error {
			return k8sClient.Get(ctx, shippedClass, &class)
		}, timeout, interval).Should(Succeed())
		Expect(class.Spec).To(Equal(v1.DatabaseServerClassSpec{
			Controller: components.ControllerName,
			ParametersRef: &v1.DatabaseServerClassParametersRef{
				Group: providersv1.GroupVersion.Group,
				Kind:  components.SettingsKind,
				Name:  components.ShippedSettings,
			},
		}))

		var settings providersv1.CloudNativePGSettings
		Expect(k8sClient.Get(ctx, shippedSettings, &settings)).To(Succeed())
		Expect(settings.Spec).To(Equal(providersv1.CloudNativePGSettingsSpec{
			ImageRepository: "ghcr.io/cloudnative-pg/postgresql",
			Archive:         &providersv1.CloudNativePGArchive{BaseBackupSchedule: "0 0 2 * * *"},
		}))

		expectAccepted(&class, metav1.ConditionTrue, v1.ReasonAccepted, "")
	})

	It("keeps an edit of a person", func() {
		var settings providersv1.CloudNativePGSettings
		Expect(k8sClient.Get(ctx, shippedSettings, &settings)).To(Succeed())
		original := settings.DeepCopy()
		settings.Spec.PodLabels = map[string]string{"team": "orders"}
		Expect(k8sClient.Patch(ctx, &settings, client.MergeFrom(original))).To(Succeed())

		var class v1.DatabaseServerClass
		Expect(k8sClient.Get(ctx, shippedClass, &class)).To(Succeed())
		originalClass := class.DeepCopy()
		class.Spec.Sizes = []v1.DatabaseServerSizeOffer{{
			Name: "small",
			Size: v1.DatabaseServerSize{InstanceClass: "db.t4g.small"},
		}}
		Expect(k8sClient.Patch(ctx, &class, client.MergeFrom(originalClass))).To(Succeed())

		Expect(NewShipped(k8sClient).Apply(ctx)).To(Succeed())

		Expect(k8sClient.Get(ctx, shippedSettings, &settings)).To(Succeed())
		Expect(settings.Spec.PodLabels).To(Equal(map[string]string{"team": "orders"}))
		Expect(k8sClient.Get(ctx, shippedClass, &class)).To(Succeed())
		Expect(class.Spec.Sizes).To(HaveLen(1))
	})

	It("keeps a deleted settings object deleted until the next start", func() {
		Expect(k8sClient.Delete(ctx, &providersv1.CloudNativePGSettings{
			ObjectMeta: metav1.ObjectMeta{Name: components.ShippedSettings},
		})).To(Succeed())

		Consistently(func() bool {
			err := k8sClient.Get(ctx, shippedSettings, &providersv1.CloudNativePGSettings{})
			return apierrors.IsNotFound(err)
		}, 3*time.Second, interval).Should(BeTrue())

		class := &v1.DatabaseServerClass{ObjectMeta: metav1.ObjectMeta{Name: components.ShippedClass}}
		expectAccepted(class, metav1.ConditionFalse, v1.ReasonInvalidParameters, "not found")

		By("starting again, which creates the settings")
		Expect(NewShipped(k8sClient).Apply(ctx)).To(Succeed())

		Expect(k8sClient.Get(ctx, shippedSettings, &providersv1.CloudNativePGSettings{})).To(Succeed())
		expectAccepted(class, metav1.ConditionTrue, v1.ReasonAccepted, "")
	})

	It("needs the leader election", func() {
		Expect(NewShipped(k8sClient).NeedLeaderElection()).To(BeTrue())
	})
})
