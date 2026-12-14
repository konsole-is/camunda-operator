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

package eckserver

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/meta"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// expectConditionFalse waits until server reports conditionType as False.
func expectConditionFalse(server *v1.SearchServer, conditionType string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		g.Expect(meta.IsStatusConditionFalse(latestServer(g, server).Status.Conditions, conditionType)).To(BeTrue())
	}, timeout, interval).Should(Succeed())
}

// expectRequeueNear reconciles server once and expects a requeue at most
// period away, and less than a minute short of it.
func expectRequeueNear(server *v1.SearchServer, period time.Duration) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(result.RequeueAfter).To(BeNumerically(">", period-time.Minute))
		g.Expect(result.RequeueAfter).To(BeNumerically("<=", period+time.Second))
	}, timeout, interval).Should(Succeed())
}

var _ = Describe("SearchServer grace periods", func() {
	It("comes back when the grace period of a component that is not ready runs out", func() {
		server, settings := serverOnSettings(providersv1.ECKSettingsSpec{})
		expectConditionFalse(server, v1.ConditionElasticsearchReady)

		By("waiting on the datastore period while only Elasticsearch is not ready")
		expectRequeueNear(server, suiteGracePeriods.Datastore)

		By("waiting on the workload period once the exporter is not ready either")
		updateSettings(settings, func(s *providersv1.ECKSettings) {
			s.Spec.Monitoring = &providersv1.MonitoringSpec{ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true}}
		})
		expectConditionFalse(server, v1.ConditionMetricsReady)
		expectRequeueNear(server, suiteGracePeriods.Workload)
	})
})
