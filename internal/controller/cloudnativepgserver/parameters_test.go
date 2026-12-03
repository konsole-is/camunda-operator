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

package cloudnativepgserver

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// setParameters puts parameters on spec.parameters of the latest revision of
// the server.
func setParameters(server *v1.DatabaseServer, parameters map[string]string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.DatabaseServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		latest.Spec.Parameters = parameters
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// expectClusterParameters waits until the CloudNativePG cluster of the server
// carries exactly the given parameters, and the server reports them in
// status.parameters.
func expectClusterParameters(server *v1.DatabaseServer, parameters map[string]string) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: server.Name}
	Eventually(func(g Gomega) {
		cluster := mustCluster(g, key)
		if len(parameters) == 0 {
			g.Expect(cluster.Spec.PostgresConfiguration.Parameters).To(BeEmpty())
		} else {
			g.Expect(cluster.Spec.PostgresConfiguration.Parameters).To(Equal(parameters))
		}

		var latest v1.DatabaseServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		if len(parameters) == 0 {
			g.Expect(latest.Status.Parameters).To(BeEmpty())
		} else {
			g.Expect(latest.Status.Parameters).To(Equal(parameters))
		}
	}, timeout, interval).Should(Succeed())
}

var _ = Describe("PostgreSQL parameters of a server", func() {
	It("runs the parameters of the class with those of the server over them, one by one", func() {
		server, settings, _ := serverOnSettings("")
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)

		updateSettings(settings, func(s *providersv1.CloudNativePGSettings) {
			s.Spec.Parameters = map[string]string{"work_mem": "8MB", "log_min_duration_statement": "1s"}
		})
		setParameters(server, map[string]string{"work_mem": "16MB", "max_connections": "300"})

		expectClusterParameters(server, map[string]string{
			"work_mem":                   "16MB",
			"max_connections":            "300",
			"log_min_duration_statement": "1s",
		})
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)

		By("bringing the class default back when the server removes its own value")
		setParameters(server, map[string]string{"max_connections": "300"})
		expectClusterParameters(server, map[string]string{
			"work_mem":                   "8MB",
			"max_connections":            "300",
			"log_min_duration_statement": "1s",
		})

		By("removing the parameters from the cluster when neither sets one")
		setParameters(server, nil)
		updateSettings(settings, func(s *providersv1.CloudNativePGSettings) { s.Spec.Parameters = nil })
		expectClusterParameters(server, nil)
	})

	It("applies the other parameters when CloudNativePG refuses one, and keeps Ready", func() {
		server := serverInNamespace(nil)
		objectStoreApplies.refuseParameter(server.Namespace, "log_destination")
		setParameters(server, map[string]string{"work_mem": "16MB", "log_destination": "stderr"})

		condition := expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionFalse, v1.ReasonParameterRefused,
		)
		Expect(condition.Message).To(ContainSubstring("log_destination"))
		Expect(condition.Message).To(ContainSubstring("Can't set fixed configuration parameter"))
		Expect(condition.Message).NotTo(ContainSubstring("work_mem"))
		expectClusterParameters(server, map[string]string{"work_mem": "16MB"})

		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000101")
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionFalse, v1.ReasonParameterRefused)

		By("checking with the field manager of the apply, so the check sees the cluster that the apply leaves")
		cluster := mustCluster(Default, client.ObjectKey{Namespace: server.Namespace, Name: server.Name})
		var managers []string
		for _, entry := range cluster.ManagedFields {
			managers = append(managers, entry.Manager)
		}
		dryRuns := objectStoreApplies.dryRunsIn(server.Namespace)
		Expect(dryRuns).NotTo(BeEmpty())
		for _, manager := range dryRuns {
			Expect(managers).To(ContainElement(manager))
		}

		By("reporting Healthy once the refused parameter is gone")
		setParameters(server, map[string]string{"work_mem": "16MB"})
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)
	})

	It("does not give the provider a name with an upper-case letter", func() {
		server := serverInNamespace(nil)
		setParameters(server, map[string]string{"work_mem": "16MB", "Max_Connections": "300"})

		condition := expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionFalse, v1.ReasonParameterRefused,
		)
		Expect(condition.Message).To(ContainSubstring("Max_Connections"))
		expectClusterParameters(server, map[string]string{"work_mem": "16MB"})
	})

	It("reports a value that PostgreSQL did not apply, and keeps Ready", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000102")
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)

		postgresSettings.reject(server.Namespace, "work_mem", `value "lots": setting could not be applied`)
		setParameters(server, map[string]string{"work_mem": "lots"})

		condition := expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionFalse, v1.ReasonParameterNotApplied,
		)
		Expect(condition.Message).To(ContainSubstring(`work_mem: value "lots"`))
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)
		expectClusterParameters(server, map[string]string{"work_mem": "lots"})

		By("reporting Healthy once PostgreSQL applies the corrected value")
		postgresSettings.reject(server.Namespace, "work_mem", "")
		setParameters(server, map[string]string{"work_mem": "16MB"})
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)
	})

	It("keeps a value that PostgreSQL did not apply on the condition while it cannot look", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000103")

		postgresSettings.reject(server.Namespace, "work_mem", `value "lots": setting could not be applied`)
		setParameters(server, map[string]string{"work_mem": "lots"})
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionFalse, v1.ReasonParameterNotApplied)

		suspend(server)
		hibernate(server)
		expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionTrue, "Suspended")

		// A pass that reads the new generation cannot look at PostgreSQL,
		// because the instances are down.
		reconcileAgain(server, 1)
		Expect(conditionOf(server, v1.ConditionParametersReady).Reason).To(Equal(v1.ReasonParameterNotApplied))
	})
})
