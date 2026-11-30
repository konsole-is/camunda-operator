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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
)

// newClass returns a class of the CloudNativePG controller with a unique name
// that points to the settings of the given name.
func newClass(settings string) *v1.DatabaseServerClass {
	return &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "class-" + utilrand.String(8)},
		Spec: v1.DatabaseServerClassSpec{
			Controller: components.ControllerName,
			ParametersRef: &v1.DatabaseServerClassParametersRef{
				Group: providersv1.GroupVersion.Group,
				Kind:  components.SettingsKind,
				Name:  settings,
			},
		},
	}
}

// newSettings returns an empty settings object with a unique name.
func newSettings() *providersv1.CloudNativePGSettings {
	return &providersv1.CloudNativePGSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "settings-" + utilrand.String(8)},
	}
}

// create creates obj and registers its deletion.
func create(obj client.Object) {
	GinkgoHelper()
	Expect(k8sClient.Create(ctx, obj)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
}

// expectAccepted polls until the Accepted condition of class has the given
// status and reason, and a message that contains message. It returns the
// class as last read.
func expectAccepted(
	class *v1.DatabaseServerClass,
	status metav1.ConditionStatus,
	reason, message string,
) *v1.DatabaseServerClass {
	GinkgoHelper()

	var latest v1.DatabaseServerClass
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(class), &latest)).To(Succeed())
		accepted := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionAccepted)
		g.Expect(accepted).NotTo(BeNil())
		g.Expect(accepted.Status).To(Equal(status))
		g.Expect(accepted.Reason).To(Equal(reason))
		g.Expect(accepted.Message).To(ContainSubstring(message))
	}, timeout, interval).Should(Succeed())

	return &latest
}
