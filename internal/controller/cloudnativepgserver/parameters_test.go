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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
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
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000100")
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

	// The CRD cannot check a name or a value, so the server stops the ones
	// that CloudNativePG would write as a line of their own.
	It("does not give the provider a name or a value that can write a line of its own", func() {
		server := serverInNamespace(nil)
		setParameters(server, map[string]string{
			"work_mem":        "16MB",
			"Max_Connections": "300",
			"wal_level ":      "minimal",
			"shared_buffers":  "1GB'\narchive_command = 'sh",
		})

		condition := expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionFalse, v1.ReasonParameterRefused,
		)
		Expect(condition.Message).To(ContainSubstring("Max_Connections"))
		Expect(condition.Message).To(ContainSubstring("wal_level "))
		Expect(condition.Message).To(ContainSubstring("shared_buffers"))
		expectClusterParameters(server, map[string]string{"work_mem": "16MB"})
	})

	It("runs without a value that PostgreSQL did not apply, keeps Ready, and takes the next value", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000102")
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)

		postgresSettings.reject(server.Namespace, "work_mem", "lots")
		setParameters(server, map[string]string{"work_mem": "lots", "max_connections": "300"})

		condition := expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionFalse, v1.ReasonParameterNotApplied,
		)
		Expect(condition.Message).To(ContainSubstring(`work_mem: value "lots"`))
		Expect(condition.Message).To(ContainSubstring("runs without these parameters"))
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)

		By("taking the value off the cluster, so the next start of PostgreSQL does not fail on it")
		expectClusterParameters(server, map[string]string{"max_connections": "300"})
		Expect(providerState(reconciledServer(server)).RejectedParameters).To(Equal(
			map[string]components.RejectedParameter{
				"work_mem": {Value: "lots", Major: "17", Cause: "setting could not be applied"},
			},
		))

		By("giving PostgreSQL the next value of the parameter")
		setParameters(server, map[string]string{"work_mem": "16MB", "max_connections": "300"})
		expectClusterParameters(server, map[string]string{"work_mem": "16MB", "max_connections": "300"})
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)
		Expect(providerState(reconciledServer(server)).RejectedParameters).To(BeEmpty())
	})

	// Nothing that the server watches reports the moment a read of PostgreSQL
	// can answer again, so the server asks again on its own.
	It("asks PostgreSQL again after a read that failed", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000106")
		postgresSettings.fail(server.Namespace, true)
		DeferCleanup(postgresSettings.fail, server.Namespace, false)

		setParameters(server, map[string]string{"work_mem": "16MB"})
		condition := expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionUnknown, v1.ReasonParametersNotChecked,
		)
		Expect(condition.Message).To(ContainSubstring("did not answer"))

		postgresSettings.fail(server.Namespace, false)
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)
	})

	// PostgreSQL reports the old files until CloudNativePG writes the new
	// ones, and their error is about the old value.
	It("waits for the files of a correction before it judges the new value", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000107")
		postgresSettings.reject(server.Namespace, "work_mem", "lots")
		setParameters(server, map[string]string{"work_mem": "lots"})
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionFalse, v1.ReasonParameterNotApplied)

		By("correcting the value while PostgreSQL still reports the old files")
		postgresSettings.freeze(server.Namespace, map[string]string{"work_mem": "lots"})
		DeferCleanup(postgresSettings.freeze, server.Namespace, map[string]string(nil))
		setParameters(server, map[string]string{"work_mem": "16MB"})

		expectClusterParameters(server, map[string]string{"work_mem": "16MB"})
		expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionUnknown, v1.ReasonParametersNotChecked,
		)
		Consistently(func(g Gomega) {
			g.Expect(providerState(reconciledServer(server)).RejectedParameters).To(BeEmpty())
		}, 2*time.Second, interval).Should(Succeed())

		By("judging the value once CloudNativePG wrote it")
		postgresSettings.freeze(server.Namespace, nil)
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)
		expectClusterParameters(server, map[string]string{"work_mem": "16MB"})
	})

	It("keeps a value that PostgreSQL did not apply on the condition while it cannot look", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000103")

		postgresSettings.reject(server.Namespace, "work_mem", "lots")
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

	It("reports the parameters as not checked while the cluster is not ready", func() {
		server := serverInNamespace(nil)
		setParameters(server, map[string]string{"work_mem": "16MB"})

		condition := expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionUnknown, v1.ReasonParametersNotChecked,
		)
		Expect(condition.Message).To(ContainSubstring("ClusterReady"))
		Expect(postgresSettings.askedIn(server.Namespace)).To(BeZero())
	})

	It("reports the parameters as not checked while the server is suspended", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000104")
		setParameters(server, map[string]string{"work_mem": "16MB"})
		expectClusterParameters(server, map[string]string{"work_mem": "16MB"})
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)

		suspend(server)
		hibernate(server)

		condition := expectConditionReason(
			server, v1.ConditionParametersReady, metav1.ConditionUnknown, v1.ReasonParametersNotChecked,
		)
		Expect(condition.Message).To(ContainSubstring("suspended"))
	})

	It("reports the parameters as not checked on a pass that stops before the check", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000105")
		setParameters(server, map[string]string{"work_mem": "16MB"})
		// A server with no parameters reads Healthy too, so the spec waits
		// for the pass that applied them first.
		expectClusterParameters(server, map[string]string{"work_mem": "16MB"})
		expectConditionReason(server, v1.ConditionParametersReady, metav1.ConditionTrue, v1.ReasonHealthy)

		By("naming a release that does not exist, which stops the pass at the pre-check")
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			latest.Spec.Version = ""
			latest.Spec.ReleaseRef = "no-such-release"
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		expectConditionReason(
			server,
			v1.ConditionParametersReady,
			metav1.ConditionUnknown,
			v1.ReasonParametersNotChecked,
		)
		Expect(reconciledServer(server).Status.Parameters).To(
			Equal(map[string]string{"work_mem": "16MB"}),
			"the cluster still carries what the last pass gave it",
		)
	})
})
