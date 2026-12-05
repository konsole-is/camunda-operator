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

package camundamanagementcluster

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
)

var _ = Describe("The move from Web Modeler to Hub", func() {
	It("remembers the database that Web Modeler runs on", func() {
		s := newScenario(withWebModeler)

		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Status.Hub).To(Equal(
				&v1.HubStatus{WebModelerDatabase: s.mc.Spec.WebModeler.DatabaseConfigRef},
			))
		}, timeout, interval).Should(Succeed())
	})

	It("stops Web Modeler, waits for the backup, migrates with one pod, and then serves", func() {
		s := newScenario(withConsole, withWebModeler)
		database := awaitWebModelerDatabase(s)

		moveToHubOn(s.mc, database, false)

		Eventually(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.WebModelerRestapiName(s.mc))
			expectDeploymentGone(g, s.namespace, components.WebModelerWebsocketsName(s.mc))
			expectDeploymentGone(g, s.namespace, components.ConsoleName(s.mc))
			expectDeploymentGone(g, s.namespace, components.HubRestapiName(s.mc))
			expectDeploymentGone(g, s.namespace, components.HubWebsocketsName(s.mc))

			hub := conditionOf(g, s.mc, v1.ConditionHubReady)
			g.Expect(hub.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(hub.Reason).To(Equal(v1.ReasonAwaitingBackup))
			g.Expect(hub.Message).To(ContainSubstring(database))
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationQuiesced))
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			stampDeploymentReady(g, client.ObjectKey{Namespace: s.namespace, Name: components.IdentityName(s.mc)})
			ready := conditionOf(g, s.mc, v1.ConditionReady)
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(ready.Reason).To(Equal(v1.ReasonAwaitingBackup))
		}, timeout, interval).Should(Succeed())

		confirmBackup(s.mc, true)

		var migrating *appsv1.Deployment
		Eventually(func(g Gomega) {
			migrating = readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
			g.Expect(*migrating.Spec.Replicas).To(Equal(int32(1)))
			g.Expect(migrating.Spec.Template.Spec.Containers[0].LivenessProbe).To(BeNil())
			g.Expect(migrating.Spec.Template.Spec.Containers[0].StartupProbe).To(BeNil())
			g.Expect(selects(g, s.namespace, components.HubRestapiName(s.mc), migrating)).To(BeFalse())
			websockets := readDeployment(g, s.namespace, components.HubWebsocketsName(s.mc))
			g.Expect(*websockets.Spec.Replicas).To(BeZero())

			hub := conditionOf(g, s.mc, v1.ConditionHubReady)
			g.Expect(hub.Reason).To(Equal(v1.ReasonMigrating))
			g.Expect(conditionOf(g, s.mc, v1.ConditionReady).Status).To(Equal(metav1.ConditionFalse))
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationMigrating))
		}, timeout, interval).Should(Succeed())

		markPodReady(startDeploymentPod(client.ObjectKeyFromObject(migrating)))

		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationCompleted))
			serving := readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
			g.Expect(serving.Spec.Template.Spec.Containers[0].LivenessProbe).NotTo(BeNil())
			g.Expect(selects(g, s.namespace, components.HubRestapiName(s.mc), serving)).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		expectReadyWhileStamping(
			s.mc,
			client.ObjectKey{Namespace: s.namespace, Name: components.IdentityName(s.mc)},
			client.ObjectKey{Namespace: s.namespace, Name: components.HubRestapiName(s.mc)},
			client.ObjectKey{Namespace: s.namespace, Name: components.HubWebsocketsName(s.mc)},
		)
	})

	It("starts a Hub of a fresh plane at once", func() {
		s := newScenario(withHub)

		Eventually(func(g Gomega) {
			readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
			g.Expect(readManagementCluster(g, s.mc).Status.Hub).To(Equal(
				&v1.HubStatus{Migration: v1.HubMigrationCompleted},
			))
		}, timeout, interval).Should(Succeed())
		expectNoMove(s)
	})

	It("starts a Hub on another database than Web Modeler at once", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)

		moveToHub(s.mc)

		Eventually(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.WebModelerRestapiName(s.mc))
			readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
			g.Expect(readManagementCluster(g, s.mc).Status.Hub).To(Equal(
				&v1.HubStatus{WebModelerDatabase: database},
			))
		}, timeout, interval).Should(Succeed())
		expectNoMove(s)
	})

	It("starts no migration while a Web Modeler pod is left, even with the backup confirmed", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		leftover := startWebModelerPod(s)

		moveToHubOn(s.mc, database, true)

		Eventually(func(g Gomega) {
			hub := conditionOf(g, s.mc, v1.ConditionHubReady)
			g.Expect(hub.Reason).To(Equal(v1.ReasonMigrating))
			g.Expect(hub.Message).To(ContainSubstring("Pod " + leftover.Name))
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.HubRestapiName(s.mc))
		}, "3s", interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, leftover, client.GracePeriodSeconds(0))).To(Succeed())

		Eventually(func(g Gomega) {
			readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationMigrating))
		}, timeout, interval).Should(Succeed())
	})

	It("keeps a failed migration in place and reports the failure", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		moveToHubOn(s.mc, database, true)
		migrating := awaitMigrationDeployment(s)

		pod := startDeploymentPod(client.ObjectKeyFromObject(migrating))
		Eventually(func(g Gomega) {
			var latest corev1.Pod
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(pod), &latest)).To(Succeed())
			latest.Status.ContainerStatuses[0].RestartCount = 3
			latest.Status.ContainerStatuses[0].LastTerminationState = corev1.ContainerState{
				Terminated: &corev1.ContainerStateTerminated{
					ExitCode: 1, Reason: "Error", Message: "Validate failed: Migrations have failed validation",
				},
			}
			g.Expect(k8sClient.Status().Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			hub := conditionOf(g, s.mc, v1.ConditionHubReady)
			g.Expect(hub.Reason).To(Equal(v1.ReasonMigrating))
			g.Expect(hub.Message).To(ContainSubstring("Migrations have failed validation"))
		}, timeout, interval).Should(Succeed())

		confirmBackup(s.mc, false)
		Consistently(func(g Gomega) {
			restapi := readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
			g.Expect(restapi.Spec.Template.Labels).To(HaveKeyWithValue(components.HubMigrationLabel, "true"))
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationMigrating))
		}, "3s", interval).Should(Succeed())
	})

	It("does not wait for a backup again after the move completed", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		moveToHubOn(s.mc, database, true)
		markPodReady(startDeploymentPod(client.ObjectKeyFromObject(awaitMigrationDeployment(s))))
		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationCompleted))
		}, timeout, interval).Should(Succeed())

		confirmBackup(s.mc, false)
		confirmBackup(s.mc, true)

		expectNoMove(s)
	})
})

// awaitWebModelerDatabase waits until the plane of s records the database of
// its Web Modeler, and returns it.
func awaitWebModelerDatabase(s scenario) string {
	GinkgoHelper()

	database := s.mc.Spec.WebModeler.DatabaseConfigRef
	Eventually(func(g Gomega) {
		hub := readManagementCluster(g, s.mc).Status.Hub
		g.Expect(hub).NotTo(BeNil())
		g.Expect(hub.WebModelerDatabase).To(Equal(database))
	}, timeout, interval).Should(Succeed())

	return database
}

// moveToHubOn moves a Web Modeler plane to Hub on database in one update, with
// the backup confirmed when confirmed is true.
func moveToHubOn(mc *v1.CamundaManagementCluster, database string, confirmed bool) {
	GinkgoHelper()

	Eventually(func() error {
		var latest v1.CamundaManagementCluster
		if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(mc), &latest); err != nil {
			return err
		}
		modeler := latest.Spec.WebModeler
		latest.Spec.Identity.Version = identity810
		latest.Spec.Console = nil
		latest.Spec.WebModeler = nil
		latest.Spec.Hub = &v1.HubSpec{
			Version:               "8.10.9",
			ExternalURL:           modeler.ExternalURL,
			WebsocketsExternalURL: modeler.WebsocketsExternalURL,
			DatabaseConfigRef:     database,
			Mail:                  modeler.Mail,
		}
		if confirmed {
			if latest.Annotations == nil {
				latest.Annotations = map[string]string{}
			}
			latest.Annotations[components.HubMigrationBackupAnnotation] = "true"
		}

		return k8sClient.Update(ctx, &latest)
	}, timeout, interval).Should(Succeed())
}

// confirmBackup sets the backup annotation on the plane, or removes it.
func confirmBackup(mc *v1.CamundaManagementCluster, confirmed bool) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		latest := readManagementCluster(g, mc)
		if latest.Annotations == nil {
			latest.Annotations = map[string]string{}
		}
		delete(latest.Annotations, components.HubMigrationBackupAnnotation)
		if confirmed {
			latest.Annotations[components.HubMigrationBackupAnnotation] = "true"
		}
		g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// awaitMigrationDeployment waits for the Hub restapi Deployment of the
// migration, and returns it.
func awaitMigrationDeployment(s scenario) *appsv1.Deployment {
	GinkgoHelper()

	var migrating *appsv1.Deployment
	Eventually(func(g Gomega) {
		migrating = readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
		g.Expect(migrating.Spec.Template.Labels).To(HaveKeyWithValue(components.HubMigrationLabel, "true"))
	}, timeout, interval).Should(Succeed())

	return migrating
}

// expectNoMove asserts for a while that the plane of s never waits for a
// backup and never migrates.
func expectNoMove(s scenario) {
	GinkgoHelper()

	Consistently(func(g Gomega) {
		hub := conditionOf(g, s.mc, v1.ConditionHubReady)
		g.Expect(hub.Reason).NotTo(BeElementOf(v1.ReasonAwaitingBackup, v1.ReasonMigrating))
		restapi := readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
		g.Expect(restapi.Spec.Template.Labels).NotTo(HaveKey(components.HubMigrationLabel))
	}, "3s", interval).Should(Succeed())
}

// selects reports whether the Service called name sends traffic to the pods
// of workload.
func selects(g Gomega, namespace, name string, workload *appsv1.Deployment) bool {
	var svc corev1.Service
	g.Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, &svc)).To(Succeed())

	return k8slabels.SelectorFromSet(svc.Spec.Selector).Matches(k8slabels.Set(workload.Spec.Template.Labels))
}

// startWebModelerPod creates a pod of the Web Modeler restapi Deployment of
// s, the way a Deployment controller leaves one behind while it stops.
func startWebModelerPod(s scenario) *corev1.Pod {
	GinkgoHelper()

	return startDeploymentPod(client.ObjectKey{Namespace: s.namespace, Name: components.WebModelerRestapiName(s.mc)})
}
