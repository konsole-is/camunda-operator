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
	"encoding/json"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
)

var _ = Describe("The move from Web Modeler to Hub", func() {
	It("preserves release defaults across the Web Modeler status write", func() {
		release := &v1.CamundaManagementRelease{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "management-"},
			Spec: v1.CamundaManagementReleaseSpec{
				Identity:   v1.ManagementAppRelease{Version: "8.9.14"},
				WebModeler: &v1.ManagementWebRelease{Version: "8.9.15"},
				Images:     &v1.ManagementReleaseImages{WebModelerRestapi: "mirror.example.com/modeler:pinned"},
			},
		}
		Expect(k8sClient.Create(ctx, release)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, release) })
		s := newScenario(withWebModeler, func(f *fixture) {
			f.mc.Spec.ReleaseRef = release.Name
			f.mc.Spec.Identity.Version = ""
			f.mc.Spec.WebModeler.Version = ""
		})
		Eventually(func(g Gomega) {
			live := readManagementCluster(g, s.mc)
			g.Expect(live.Status.Versions).To(Equal(&v1.ManagementVersions{Identity: "8.9.14", WebModeler: "8.9.15"}))
			g.Expect(live.Spec.Identity.Version).To(BeEmpty())
			identity := readDeployment(g, s.namespace, components.IdentityName(s.mc))
			g.Expect(identity.Spec.Template.Spec.Containers[0].Image).To(HaveSuffix(":8.9.14"))
			modeler := readDeployment(g, s.namespace, components.WebModelerRestapiName(s.mc))
			g.Expect(modeler.Spec.Template.Spec.Containers[0].Image).To(Equal("mirror.example.com/modeler:pinned"))
		}, timeout, interval).Should(Succeed())
	})

	It("records that the plane runs Web Modeler", func() {
		s := newScenario(withWebModeler)

		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Status.Hub).To(Equal(&v1.HubStatus{RanWebModeler: true}))
		}, timeout, interval).Should(Succeed())
	})

	// The record must hold before Web Modeler writes, so a Web Modeler whose
	// apply the API server refuses is recorded all the same.
	It("records a Web Modeler that the API server refuses", func() {
		s := newScenario(withWebModeler, func(f *fixture) {
			refuseDeployment(client.ObjectKey{Namespace: f.mc.Namespace, Name: components.WebModelerRestapiName(f.mc)})
		})

		awaitWebModelerDatabase(s)
		Consistently(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.WebModelerRestapiName(s.mc))
		}, "2s", interval).Should(Succeed())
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
			status := readManagementCluster(g, s.mc).Status.Hub
			g.Expect(hub.Message).To(ContainSubstring("the database at " + status.MigrationDatabaseAddress))
			g.Expect(status.Migration).To(Equal(v1.HubMigrationQuiesced))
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
			latest := readManagementCluster(g, s.mc)
			g.Expect(latest.Status.Hub.Migration).To(Equal(v1.HubMigrationCompleted))
			g.Expect(latest.Annotations).NotTo(HaveKey(components.HubMigrationBackupAnnotation))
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

	It("starts a fresh Hub with one migration pod and no annotation", func() {
		s := newScenario(withHub)

		migrating := awaitMigrationDeployment(s)
		markPodReady(startDeploymentPod(client.ObjectKeyFromObject(migrating)))

		Eventually(func(g Gomega) {
			hub := readManagementCluster(g, s.mc).Status.Hub
			g.Expect(hub.Migration).To(Equal(v1.HubMigrationCompleted))
			g.Expect(hub.MigratedDatabases).To(ConsistOf(hub.MigrationDatabaseAddress))
		}, timeout, interval).Should(Succeed())
		expectNoMove(s)
	})

	It("waits for a backup when Hub starts on another database than Web Modeler", func() {
		s := newScenario(withWebModeler)
		awaitWebModelerDatabase(s)

		moveToHub(s.mc)

		Eventually(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.WebModelerRestapiName(s.mc))
			g.Expect(conditionOf(g, s.mc, v1.ConditionHubReady).Reason).To(Equal(v1.ReasonAwaitingBackup))
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.HubRestapiName(s.mc))
		}, "2s", interval).Should(Succeed())
	})

	It("starts no migration and asks for no backup while a Web Modeler pod is left", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		leftover := startWebModelerPod(s)

		moveToHubOn(s.mc, database, true)

		Eventually(func(g Gomega) {
			hub := conditionOf(g, s.mc, v1.ConditionHubReady)
			g.Expect(hub.Reason).To(Equal(string(component.PrerequisiteNotMet)))
			g.Expect(hub.Message).To(ContainSubstring("Pod " + leftover.Name))
			g.Expect(hub.Message).NotTo(ContainSubstring("then set the annotation"))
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

	// A lost status write after the apply of the migration would leave the
	// record at Quiesced, and a later pass could stop Hub in the middle of it.
	It("records the start of the migration before Hub applies", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		moveToHubOn(s.mc, database, false)
		Eventually(func(g Gomega) {
			g.Expect(conditionOf(g, s.mc, v1.ConditionHubReady).Reason).To(Equal(v1.ReasonAwaitingBackup))
		}, timeout, interval).Should(Succeed())
		refuseDeployment(client.ObjectKey{Namespace: s.namespace, Name: components.HubRestapiName(s.mc)})

		confirmBackup(s.mc, true)

		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationMigrating))
			hub := conditionOf(g, s.mc, v1.ConditionHubReady)
			g.Expect(hub.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(hub.Reason).NotTo(Equal(v1.ReasonMigrating))
		}, timeout, interval).Should(Succeed())
		expectDeploymentGone(Default, s.namespace, components.HubRestapiName(s.mc))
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

	It("asks for a new backup when a started migration's DatabaseConfig names another database", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		moveToHubOn(s.mc, database, true)
		awaitMigrationDeployment(s)
		confirmBackup(s.mc, false)

		var moved string
		Eventually(func(g Gomega) {
			var config v1.DatabaseConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: s.namespace, Name: database}, &config)).
				To(Succeed())
			config.Spec.DatabaseName = "hub-" + utilrand.String(6)
			g.Expect(k8sClient.Update(ctx, &config)).To(Succeed())
			moved = config.Spec.DatabaseName
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			expectDeploymentGone(g, s.namespace, components.HubRestapiName(s.mc))
			hub := conditionOf(g, s.mc, v1.ConditionHubReady)
			g.Expect(hub.Reason).To(Equal(v1.ReasonAwaitingBackup))
			g.Expect(hub.Message).To(ContainSubstring("/" + moved + ", then set"))
			g.Expect(hub.Message).To(ContainSubstring("stopped before it completed, so keep its backup"))
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationQuiesced))
		}, timeout, interval).Should(Succeed())
	})

	It("starts a confirmed migration once Hub reads its Secret, and keeps the migration pod", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		modeler := removeWebModeler(s)

		startHub(s.mc, modeler, database, true)

		expectSteadyMigration(s)
	})

	It("starts a migration confirmed on a suspended plane once Hub reads its Secret", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		modeler := removeWebModeler(s)
		updatePlane(s.mc, func(mc *v1.CamundaManagementCluster) { mc.Spec.Suspend = true })

		startHub(s.mc, modeler, database, true)
		Eventually(func(g Gomega) {
			latest := readManagementCluster(g, s.mc)
			g.Expect(conditionOf(g, s.mc, v1.ConditionReady).ObservedGeneration).To(Equal(latest.Generation))
		}, timeout, interval).Should(Succeed())
		updatePlane(s.mc, func(mc *v1.CamundaManagementCluster) { mc.Spec.Suspend = false })

		expectSteadyMigration(s)
	})

	It("starts Web Modeler only once no Hub pod is left", func() {
		var left *corev1.Pod
		s := newScenario(withWebModeler, func(f *fixture) {
			left = &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Name: "hub-left", Namespace: f.mc.Namespace, Labels: components.HubRestapiPodLabels(f.mc),
				},
				Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "restapi", Image: "camunda/hub"}}},
			}
			Expect(k8sClient.Create(ctx, left)).To(Succeed())
		})

		Eventually(func(g Gomega) {
			webModeler := conditionOf(g, s.mc, v1.ConditionWebModelerReady)
			g.Expect(webModeler.Reason).To(Equal(string(component.PrerequisiteNotMet)))
			g.Expect(webModeler.Message).To(ContainSubstring("Pod hub-left"))
		}, timeout, interval).Should(Succeed())
		expectDeploymentGone(Default, s.namespace, components.WebModelerRestapiName(s.mc))

		Expect(k8sClient.Delete(ctx, left, client.GracePeriodSeconds(0))).To(Succeed())
		Eventually(func(g Gomega) {
			readDeployment(g, s.namespace, components.WebModelerRestapiName(s.mc))
		}, timeout, interval).Should(Succeed())
	})

	It("waits for a backup again after the plane ran Web Modeler on a migrated database", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		latest := readManagementCluster(Default, s.mc)
		modeler, identity := latest.Spec.WebModeler.DeepCopy(), latest.Spec.Identity.Version
		moveToHubOn(s.mc, database, true)
		serveHub(s)

		updatePlane(s.mc, func(mc *v1.CamundaManagementCluster) {
			mc.Spec.Hub, mc.Spec.WebModeler, mc.Spec.Identity.Version = nil, modeler, identity
		})
		expectReadyReason(s.mc, v1.ReasonVersionDowngradeRefused)
		updatePlane(s.mc, func(mc *v1.CamundaManagementCluster) {
			confirmation, err := json.Marshal(v1.ManagementDowngrade{
				PlaneUID: mc.UID, Sequence: 1, Versions: components.Versions(mc.Spec),
			})
			Expect(err).NotTo(HaveOccurred())
			if mc.Annotations == nil {
				mc.Annotations = map[string]string{}
			}
			mc.Annotations[components.AllowVersionDowngradeAnnotation] = string(confirmation)
		})
		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.MigratedDatabases).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
		Expect(k8sClient.DeleteAllOf(
			ctx, &corev1.Pod{}, client.InNamespace(s.namespace),
			client.MatchingLabels(components.HubRestapiPodLabels(s.mc)), client.GracePeriodSeconds(0),
		)).To(Succeed())

		startHub(s.mc, modeler, database, false)

		Eventually(func(g Gomega) {
			g.Expect(conditionOf(g, s.mc, v1.ConditionHubReady).Reason).To(Equal(v1.ReasonAwaitingBackup))
		}, timeout, interval).Should(Succeed())
		expectDeploymentGone(Default, s.namespace, components.HubRestapiName(s.mc))
	})

	It("does not wait for a backup again after the move completed", func() {
		s := newScenario(withWebModeler)
		database := awaitWebModelerDatabase(s)
		moveToHubOn(s.mc, database, true)
		markPodReady(startDeploymentPod(client.ObjectKeyFromObject(awaitMigrationDeployment(s))))
		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationCompleted))
		}, timeout, interval).Should(Succeed())

		confirmBackup(s.mc, true)

		Eventually(func(g Gomega) {
			g.Expect(readManagementCluster(g, s.mc).Annotations).NotTo(HaveKey(components.HubMigrationBackupAnnotation))
		}, timeout, interval).Should(Succeed())
		expectNoMove(s)
	})
})

// awaitWebModelerDatabase waits until the plane of s records that it ran Web
// Modeler, and returns the DatabaseConfig of its Web Modeler.
func awaitWebModelerDatabase(s scenario) string {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		hub := readManagementCluster(g, s.mc).Status.Hub
		g.Expect(hub).NotTo(BeNil())
		g.Expect(hub.RanWebModeler).To(BeTrue())
	}, timeout, interval).Should(Succeed())

	return s.mc.Spec.WebModeler.DatabaseConfigRef
}

// moveToHubOn moves a Web Modeler plane to Hub on database in one update, with
// the backup confirmed when confirmed is true.
func moveToHubOn(mc *v1.CamundaManagementCluster, database string, confirmed bool) {
	GinkgoHelper()

	startHub(mc, readManagementCluster(Default, mc).Spec.WebModeler, database, confirmed)
}

// updatePlane applies edit to the latest copy of the plane of mc.
func updatePlane(mc *v1.CamundaManagementCluster, edit func(*v1.CamundaManagementCluster)) {
	GinkgoHelper()

	Eventually(func() error {
		var latest v1.CamundaManagementCluster
		if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(mc), &latest); err != nil {
			return err
		}
		edit(&latest)

		return k8sClient.Update(ctx, &latest)
	}, timeout, interval).Should(Succeed())
}

// removeWebModeler takes Web Modeler out of the plane of s, waits until its
// restapi Deployment is gone, and returns the spec it had.
func removeWebModeler(s scenario) *v1.WebModelerSpec {
	GinkgoHelper()

	modeler := readManagementCluster(Default, s.mc).Spec.WebModeler.DeepCopy()
	updatePlane(s.mc, func(mc *v1.CamundaManagementCluster) { mc.Spec.WebModeler = nil })
	Eventually(func(g Gomega) {
		expectDeploymentGone(g, s.namespace, components.WebModelerRestapiName(s.mc))
	}, timeout, interval).Should(Succeed())

	return modeler
}

// expectSteadyMigration waits for the migration Deployment of s, and asserts
// for a while that the config hash of its template does not change.
func expectSteadyMigration(s scenario) {
	GinkgoHelper()

	hash := awaitMigrationDeployment(s).Spec.Template.Annotations[components.ConfigHashAnnotation]
	Consistently(func(g Gomega) {
		restapi := readDeployment(g, s.namespace, components.HubRestapiName(s.mc))
		g.Expect(restapi.Spec.Template.Annotations).To(HaveKeyWithValue(components.ConfigHashAnnotation, hash))
	}, "3s", interval).Should(Succeed())
}

// startHub moves the plane of mc to Hub on database in one update, with the
// URLs and the mail of modeler, and with the backup confirmed when confirmed
// is true.
func startHub(mc *v1.CamundaManagementCluster, modeler *v1.WebModelerSpec, database string, confirmed bool) {
	GinkgoHelper()

	Eventually(func() error {
		var latest v1.CamundaManagementCluster
		if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(mc), &latest); err != nil {
			return err
		}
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

// serveHub completes the first migration of the Hub of s with a ready pod of
// the migration Deployment, and waits until Hub serves.
func serveHub(s scenario) {
	GinkgoHelper()

	markPodReady(startDeploymentPod(client.ObjectKeyFromObject(awaitMigrationDeployment(s))))
	Eventually(func(g Gomega) {
		g.Expect(readManagementCluster(g, s.mc).Status.Hub.Migration).To(Equal(v1.HubMigrationCompleted))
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

// refuseDeployment makes the API server refuse every create and update of the
// Deployment at key, and waits until it does. The policy goes away with the
// spec.
func refuseDeployment(key client.ObjectKey) {
	GinkgoHelper()

	selector := map[string]string{"probe": "refused"}
	refuseWrites(
		"refuse-"+key.Name,
		admissionregistrationv1.Rule{
			APIGroups:   []string{"apps"},
			APIVersions: []string{"v1"},
			Resources:   []string{"deployments"},
		},
		"object.metadata.namespace != '"+key.Namespace+"' || object.metadata.name != '"+key.Name+"'",
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			Spec: appsv1.DeploymentSpec{
				Selector: &metav1.LabelSelector{MatchLabels: selector},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: selector},
					Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "probe", Image: "probe"}}},
				},
			},
		},
	)
}

// refuseWrites creates an admission policy called name that refuses each create
// and update of a resource in rule for which the CEL expression allowed is
// false. It waits until the API server refuses probe. The policy goes away with
// the spec.
func refuseWrites(name string, rule admissionregistrationv1.Rule, allowed string, probe client.Object) {
	GinkgoHelper()

	policy := &admissionregistrationv1.ValidatingAdmissionPolicy{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicySpec{
			MatchConstraints: &admissionregistrationv1.MatchResources{
				ResourceRules: []admissionregistrationv1.NamedRuleWithOperations{{
					RuleWithOperations: admissionregistrationv1.RuleWithOperations{
						Operations: []admissionregistrationv1.OperationType{
							admissionregistrationv1.Create,
							admissionregistrationv1.Update,
						},
						Rule: rule,
					},
				}},
			},
			Validations: []admissionregistrationv1.Validation{{Expression: allowed}},
		},
	}
	binding := &admissionregistrationv1.ValidatingAdmissionPolicyBinding{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicyBindingSpec{
			PolicyName:        name,
			ValidationActions: []admissionregistrationv1.ValidationAction{admissionregistrationv1.Deny},
		},
	}
	Expect(k8sClient.Create(ctx, policy)).To(Succeed())
	Expect(k8sClient.Create(ctx, binding)).To(Succeed())
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, binding))).To(Succeed())
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, policy))).To(Succeed())
	})

	Eventually(func(g Gomega) {
		err := k8sClient.Create(ctx, probe.DeepCopyObject().(client.Object), client.DryRunAll)
		g.Expect(apierrors.IsInvalid(err) || apierrors.IsForbidden(err)).To(BeTrue(), "the policy refuses the probe")
	}, timeout, interval).Should(Succeed())
}

// A step of the move that reports nothing takes off the HubReady that an
// earlier step staged, so that the Hub component starts its grace period
// afresh. A condition of the Hub component itself stays.
func TestClearHubMigrationDropsAStaleStep(t *testing.T) {
	t.Parallel()

	staged := func(reason string) *v1.CamundaManagementCluster {
		mc := &v1.CamundaManagementCluster{Spec: v1.CamundaManagementClusterSpec{Hub: &v1.HubSpec{}}}
		meta.SetStatusCondition(mc.GetStatusConditions(), metav1.Condition{
			Type: v1.ConditionHubReady, Status: metav1.ConditionFalse, Reason: reason,
			LastTransitionTime: metav1.NewTime(time.Now().Add(-2 * time.Hour)),
		})
		return mc
	}

	for _, reason := range []string{
		v1.ReasonAwaitingBackup, v1.ReasonMigrating, string(component.PrerequisiteNotMet),
	} {
		mc := staged(reason)
		clearHubMigration(mc, components.HubMigration{Phase: components.HubPhaseNormal})
		assert.Nil(t, meta.FindStatusCondition(mc.Status.Conditions, v1.ConditionHubReady), reason)

		kept := staged(reason)
		clearHubMigration(kept, components.HubMigration{Reason: v1.ReasonMigrating})
		assert.NotNil(t, meta.FindStatusCondition(kept.Status.Conditions, v1.ConditionHubReady), reason)
	}

	own := staged("Updating")
	clearHubMigration(own, components.HubMigration{})
	assert.NotNil(t, meta.FindStatusCondition(own.Status.Conditions, v1.ConditionHubReady))
}

// Each pass of a migration whose pod is not ready keeps the transition time
// of HubReady that the server held, although the Hub component stamps a new
// time on the condition that it took over from the step.
func TestStageHubMigrationKeepsTheTransitionTimeAcrossPasses(t *testing.T) {
	t.Parallel()

	held := metav1.NewTime(time.Now().Add(-time.Hour).Truncate(time.Second))
	prior := metav1.Condition{
		Type: v1.ConditionHubReady, Status: metav1.ConditionFalse, Reason: v1.ReasonMigrating, LastTransitionTime: held,
	}
	step := components.HubMigration{Phase: components.HubPhaseMigrate, Reason: v1.ReasonMigrating, Message: "migrating"}

	mc := &v1.CamundaManagementCluster{Spec: v1.CamundaManagementClusterSpec{Hub: &v1.HubSpec{}}}
	for pass := range 2 {
		mc.Status.Conditions = []metav1.Condition{{
			Type: v1.ConditionHubReady, Status: metav1.ConditionFalse, Reason: "Creating",
			LastTransitionTime: metav1.NewTime(time.Now().Add(time.Duration(pass) * time.Minute)),
		}}

		stageHubMigration(mc, step, &prior)

		staged := meta.FindStatusCondition(mc.Status.Conditions, v1.ConditionHubReady)
		assert.Equal(t, held, staged.LastTransitionTime, "pass %d", pass)
		assert.Equal(t, v1.ReasonMigrating, staged.Reason)
		prior = *staged
	}
}
