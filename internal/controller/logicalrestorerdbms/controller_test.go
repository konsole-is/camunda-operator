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

package logicalrestorerdbms

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterclaim"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	camundacluster "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/components/databaserestore"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	restorepkg "github.com/konsole-is/camunda-operator/pkg/restore"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
	"github.com/konsole-is/camunda-operator/test/envtest"
)

var _ = Describe("LogicalRestoreRDBMS admission", func() {
	It("suspends a target that still runs, and waits for its brokers to stop", func() {
		w := newWorld(func(cluster *v1.CamundaCluster) { cluster.Spec.Suspend = false })
		w.setRunningBrokers(worldBrokers)
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		By("suspending the target and recording that it did")
		Eventually(func(g Gomega) {
			var cluster v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), &cluster)).To(Succeed())
			g.Expect(cluster.Spec.Suspend).To(BeTrue())
			g.Expect(latest(g, lrr).Status.ClusterSuspended).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		By("touching nothing while the brokers still run")
		Consistently(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.Phase).To(Equal(v1.LogicalRestorePending))
			var jobs batchv1.JobList
			g.Expect(k8sClient.List(ctx, &jobs, client.InNamespace(w.namespace))).To(Succeed())
			g.Expect(jobs.Items).To(BeEmpty())
		}, "2s", interval).Should(Succeed())

		By("continuing once the brokers stopped")
		w.setRunningBrokers(0)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.BackupID).To(Equal(backupID))
		}, timeout, interval).Should(Succeed())
	})

	// A cluster that its owner suspended carries no record of this restore.
	// The restore leaves it suspended when it finishes.
	It("records nothing when the target was already suspended", func() {
		w := newWorld()
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.BackupID).To(Equal(backupID))
			g.Expect(current.Status.ClusterSuspended).To(BeFalse())
		}, timeout, interval).Should(Succeed())
	})

	It("holds a restore whose backup does not exist", func() {
		w := newWorld()

		lrr := createRestore(w, "no-such-backup")

		expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)
	})

	It("holds a restore whose backup is not completed", func() {
		w := newWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) {
			b.Status.Phase = v1.LogicalBackupRunning
		})

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)
		Expect(readyCondition(reached).Message).To(ContainSubstring("Completed backup"))
	})

	It("holds a restore whose backup names no DatabaseBackup, and suspends nothing", func() {
		w := newWorld(func(cluster *v1.CamundaCluster) { cluster.Spec.Suspend = false })
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) { b.Status.DatabaseBackup = "" })

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)
		Expect(readyCondition(reached).Message).To(ContainSubstring("names no DatabaseBackup"))
		Consistently(func(g Gomega) {
			g.Expect(clusterSuspended(g, w)).To(BeFalse())
		}, "1s", interval).Should(Succeed())
	})

	// The dump goes with a DatabaseBackup in deletion.
	It("holds a restore whose DatabaseBackup is in deletion", func() {
		w := newWorld()
		backup := createBackup(w)
		dump := &v1.DatabaseBackup{
			ObjectMeta: metav1.ObjectMeta{Name: backup.Status.DatabaseBackup, Namespace: w.namespace},
		}
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(dump), dump)).To(Succeed())
			controllerutil.AddFinalizer(dump, "test.camunda.io/dump")
			g.Expect(k8sClient.Update(ctx, dump)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Expect(k8sClient.Delete(ctx, dump)).To(Succeed())
		DeferCleanup(func() {
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(dump), dump)).To(Succeed())
				controllerutil.RemoveFinalizer(dump, "test.camunda.io/dump")
				g.Expect(k8sClient.Update(ctx, dump)).To(Succeed())
			}, timeout, interval).Should(Succeed())
		})

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)
		Expect(readyCondition(reached).Message).To(ContainSubstring("in deletion"))
	})

	It("holds a restore whose DatabaseBackup still runs", func() {
		w := newWorld()
		backup := createBackup(w)
		setDumpStatus(w, backup, func(dump *v1.DatabaseBackup) { dump.Status.Phase = v1.DatabaseBackupRunning })

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)
		Expect(readyCondition(reached).Message).To(ContainSubstring(`"Running", not Completed`))
	})

	// A DatabaseBackup of that name that the backup does not control holds
	// another dump.
	It("holds a restore whose DatabaseBackup the backup does not control", func() {
		w := newWorld()
		backup := createBackup(w)
		dump := &v1.DatabaseBackup{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), dump)).To(Succeed())
		dump.OwnerReferences = nil
		Expect(k8sClient.Update(ctx, dump)).To(Succeed())

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)
		Expect(readyCondition(reached).Message).To(ContainSubstring("is gone"))
	})

	It("holds a restore whose target cluster does not exist", func() {
		w := newWorld()
		backup := createBackup(w)

		lrr := &v1.LogicalRestoreRDBMS{
			ObjectMeta: metav1.ObjectMeta{Name: "lrr-no-cluster", Namespace: w.namespace},
			Spec: v1.LogicalRestoreRDBMSSpec{
				BackupRef:        v1.LogicalBackupRef{Name: backup.Name},
				TargetClusterRef: v1.ClusterRef{Name: "no-such-cluster"},
			},
		}
		Expect(k8sClient.Create(ctx, lrr)).To(Succeed())
		deleteAtSpecEnd(lrr)

		expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)
	})

	It("pins what it reads once the target is suspended and the backup is completed", func() {
		w := newWorld()
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.BackupID).To(Equal(backupID))
			g.Expect(current.Status.TargetClusterUID).To(Equal(w.cluster.UID))
		}, timeout, interval).Should(Succeed())
	})

	It("holds a target whose brokers never stop, and touches nothing", func() {
		w := newWorld()
		w.setRunningBrokers(worldBrokers)
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonProgressing)
		Expect(readyMessage(reached)).To(ContainSubstring("brokers still run"))

		// Nothing bounds this hold. The restore erased nothing, so it waits
		// for the cluster instead of ending itself. It pinned what it reads
		// before it wrote to the target, so the pins are set while it waits
		// and the phase is what says it has not started.
		Consistently(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Phase).To(Equal(v1.LogicalRestorePending))
			g.Expect(current.Status.BackupID).To(Equal(backupID))
			g.Expect(current.Status.TargetClusterUID).To(Equal(w.cluster.UID))
			var jobs batchv1.JobList
			g.Expect(k8sClient.List(ctx, &jobs, client.InNamespace(w.namespace))).To(Succeed())
			g.Expect(jobs.Items).To(BeEmpty())
		}, "2s", interval).Should(Succeed())
	})

	// Preparation holds for as many looks as the brokers and the version
	// rollout need, and admission re-enters from the top on every one of them.
	// The pins are what keep a replacement out during that hold.
	It("refuses a target that is replaced while it prepares it", func() {
		w := newWorld()
		w.setRunningBrokers(worldBrokers)
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)
		expectReason(lrr, v1.LogicalRestorePending, v1.ReasonProgressing)

		By("replacing the target under its name while the brokers still run")
		Expect(k8sClient.Delete(ctx, w.cluster)).To(Succeed())
		Eventually(func(g Gomega) {
			var gone v1.CamundaCluster
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), &gone)
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		replacement := &v1.CamundaCluster{
			ObjectMeta: metav1.ObjectMeta{Name: w.cluster.Name, Namespace: w.namespace},
			Spec:       *w.cluster.Spec.DeepCopy(),
		}
		Expect(k8sClient.Create(ctx, replacement)).To(Succeed())

		// The delete and the create are two acts, and a look between them reads
		// no cluster at all. That hold is legitimate and carries the same
		// reason, so the spec waits for the state that settles rather than the
		// first one it sees. A restore that never reaches the settled state
		// fails here, which is what a missing pin does.
		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Phase).To(Equal(v1.LogicalRestorePending))
			condition := readyCondition(current)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal(v1.ReasonInvalidReference))
			g.Expect(condition.Message).To(ContainSubstring("another cluster"))
		}, timeout, interval).Should(Succeed())
	})

	// The controller watches CamundaCluster and enqueues the restores that
	// name it. Without that watch, a restore whose target appears later waits
	// for the retry timer instead. watchWindow is shorter than the retry
	// interval of the suite, so a restore that moves inside it was woken by
	// the watch and by nothing else.
	It("wakes a waiting restore through the cluster watch when its target appears", func() {
		w := newWorld()
		backup := createBackup(w)

		By("removing the target of the restore")
		Expect(k8sClient.Delete(ctx, w.cluster)).To(Succeed())
		Eventually(func(g Gomega) {
			var gone v1.CamundaCluster
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), &gone)
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		lrr := createRestore(w, backup.Name)
		expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)

		By("creating the target again")
		replacement := &v1.CamundaCluster{
			ObjectMeta: metav1.ObjectMeta{Name: w.cluster.Name, Namespace: w.namespace},
			Spec:       *w.cluster.Spec.DeepCopy(),
		}
		Expect(k8sClient.Create(ctx, replacement)).To(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.BackupID).To(Equal(backupID))
		}, watchWindow, interval).Should(Succeed())
	})

	It("wakes a waiting restore through the backup watch when the backup completes", func() {
		w := newWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) {
			b.Status.Phase = v1.LogicalBackupRunning
		})

		lrr := createRestore(w, backup.Name)
		expectReason(lrr, v1.LogicalRestorePending, v1.ReasonInvalidReference)

		By("completing the backup")
		Eventually(func(g Gomega) {
			var current v1.LogicalBackupRDBMS
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), &current)).To(Succeed())
			current.Status.Phase = v1.LogicalBackupCompleted
			g.Expect(k8sClient.Status().Update(ctx, &current)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		// watchWindow is shorter than the retry interval of the suite, so
		// only the watch can move the restore in time.
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.BackupID).To(Equal(backupID))
		}, watchWindow, interval).Should(Succeed())
	})
})

var _ = Describe("LogicalRestoreRDBMS suspension of its target", func() {
	// The restore owns the suspension it applied. It gives it back when the
	// target holds the backup again.
	It("unsuspends the target it suspended when it completes", func() {
		w := newWorld(func(cluster *v1.CamundaCluster) { cluster.Spec.Suspend = false })
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)
		Expect(latestOf(lrr).Status.ClusterSuspended).To(BeTrue())

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(HaveLen(int(worldBrokers)))
		}, timeout, interval).Should(Succeed())
		// envtest runs no garbage collector, so a Job that the collector
		// deleted with foreground propagation keeps its finalizer for ever and
		// the restore would never report its volumes free.
		collectDeletedJobs(w.namespace)

		for ordinal := range worldBrokers {
			markJob(w.namespace, restorepkg.JobName(owner, ordinal), batchv1.JobComplete)
		}

		expectReason(lrr, v1.LogicalRestoreCompleted, v1.ReasonCompleted)
		Eventually(func(g Gomega) {
			g.Expect(clusterSuspended(g, w)).To(BeFalse())
			_, held := holdOf(g, w, lrr)
			g.Expect(held).To(BeFalse(), "a completed restore removes its hold")
		}, timeout, interval).Should(Succeed())
	})

	// The broker volumes of a failed restore can be empty or half written.
	// Brokers that start over them are worse than a cluster that is down.
	It("leaves the target suspended when it fails", func() {
		w := newWorld(func(cluster *v1.CamundaCluster) { cluster.Spec.Suspend = false })
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(HaveLen(int(worldBrokers)))
		}, timeout, interval).Should(Succeed())
		markJob(w.namespace, restorepkg.JobName(owner, 0), batchv1.JobFailed)

		expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Consistently(func(g Gomega) {
			g.Expect(clusterSuspended(g, w)).To(BeTrue())
			_, held := holdOf(g, w, lrr)
			g.Expect(held).To(BeTrue(), "a failed restore keeps its hold")
		}, "1s", interval).Should(Succeed())
	})

	It("keeps its hold when somebody clears spec.suspend of the target", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)

		By("clearing spec.suspend once the restore holds the target")
		Eventually(func(g Gomega) {
			reason, held := holdOf(g, w, lrr)
			g.Expect(held).To(BeTrue())
			g.Expect(reason).To(ContainSubstring("LogicalRestoreRDBMS " + w.namespace + "/" + lrr.Name))
		}, timeout, interval).Should(Succeed())
		w.suspend(false)

		By("clearing it again once the DatabaseRestore exists")
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.DatabaseRestore).NotTo(BeEmpty())
		}, timeout, interval).Should(Succeed())
		startChild(lrr)
		w.suspend(false)

		Consistently(func(g Gomega) {
			_, held := holdOf(g, w, lrr)
			g.Expect(held).To(BeTrue())
			condition := readyCondition(latest(g, lrr))
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).NotTo(Equal(v1.ReasonClusterNotSuspended))
		}, "2s", interval).Should(Succeed())
		expectPhase(lrr, v1.LogicalRestoreRestoringSecondaryStorage)
	})

	// Deleting a restore is how a user lets go of the target.
	It("removes its hold when it is deleted, and keeps the target suspended", func() {
		w := newWorld(func(cluster *v1.CamundaCluster) { cluster.Spec.Suspend = false })
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		Eventually(func(g Gomega) {
			_, held := holdOf(g, w, lrr)
			g.Expect(held).To(BeTrue())
			g.Expect(latest(g, lrr).Finalizers).To(ContainElement(restorepkg.HoldFinalizer))
			g.Expect(clusterSuspended(g, w)).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		uid := latestOf(lrr).UID
		collectDeletedJobs(w.namespace)

		Expect(k8sClient.Delete(ctx, lrr)).To(Succeed())

		Eventually(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(lrr), &v1.LogicalRestoreRDBMS{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
			var cluster v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), &cluster)).To(Succeed())
			g.Expect(cluster.Annotations).NotTo(HaveKey(v1.SuspensionHoldPrefix + string(uid)))
			g.Expect(cluster.Spec.Suspend).To(BeTrue())
		}, timeout, interval).Should(Succeed())
	})

	// The pg_restore pod of the DatabaseRestore writes the database until the
	// DatabaseRestore is gone. The Lease reads as renewed a year ago with a
	// one-second duration, so an expiry that a reader measured would have
	// freed the backend long ago.
	It("deletes its child and keeps its backend and its hold until the child is gone", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)
		startChild(lrr)
		holdChild(child)
		ageWriterLeases(latestOf(lrr).UID)

		Expect(k8sClient.Delete(ctx, lrr)).To(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(child), child)).To(Succeed())
			g.Expect(child.DeletionTimestamp).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(latest(g, lrr).DeletionTimestamp).NotTo(BeNil())
			g.Expect(writersNaming(lrr)).To(HaveLen(1))
			_, held := holdOf(g, w, lrr)
			g.Expect(held).To(BeTrue())
		}, "3s", interval).Should(Succeed())

		By("saying once why the deletion waits, however long it waits")
		Eventually(func() []string {
			return waitNotes(w.namespace, lrr.Name)
		}, timeout, interval).Should(ConsistOf(ContainSubstring("DatabaseRestore " + child.Name)))
		Consistently(func() []string {
			return waitNotes(w.namespace, lrr.Name)
		}, "1s", interval).Should(HaveLen(1))

		releaseChild(child)
		Eventually(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(lrr), &v1.LogicalRestoreRDBMS{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
			g.Expect(writersNaming(lrr)).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
		expectGone(child)
	})

	// A target that its owner suspended stays suspended. The restore recorded
	// no suspension of its own, so it withdraws none.
	It("leaves a target that its owner suspended suspended", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)
		Expect(latestOf(lrr).Status.ClusterSuspended).To(BeFalse())

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(HaveLen(int(worldBrokers)))
		}, timeout, interval).Should(Succeed())
		// envtest runs no garbage collector, so a Job that the collector
		// deleted with foreground propagation keeps its finalizer for ever and
		// the restore would never report its volumes free.
		collectDeletedJobs(w.namespace)

		for ordinal := range worldBrokers {
			markJob(w.namespace, restorepkg.JobName(owner, ordinal), batchv1.JobComplete)
		}

		expectReason(lrr, v1.LogicalRestoreCompleted, v1.ReasonCompleted)
		Consistently(func(g Gomega) {
			g.Expect(clusterSuspended(g, w)).To(BeTrue())
		}, "1s", interval).Should(Succeed())
	})
})

var _ = Describe("LogicalRestoreRDBMS cluster claim", func() {
	// One backup or restore of a cluster runs at a time. A restore that
	// started while a backup runs would rewrite the database under it.
	It("holds a restore whose cluster another operation holds, and touches nothing", func() {
		w := newWorld()
		holder := holdCluster(w)
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonClusterClaimed)
		Expect(readyCondition(reached).Message).To(ContainSubstring(holder.Name))
		Expect(claimHolder(w)).To(Equal("LogicalBackupRDBMS/" + holder.Name))

		var jobs batchv1.JobList
		Expect(k8sClient.List(ctx, &jobs, client.InNamespace(w.namespace))).To(Succeed())
		Expect(jobs.Items).To(BeEmpty())
	})

	It("holds a restore whose backend another cluster holds, and starts once the target holds it", func() {
		w := newWorld()
		other := &v1.CamundaCluster{
			ObjectMeta: metav1.ObjectMeta{Namespace: w.namespace, Name: "other", UID: "uid-other"},
		}
		w.holdBackend(other)
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)
		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonStorageAlreadyAttached)
		Expect(readyCondition(reached).Message).To(ContainSubstring(w.namespace + "/other"))
		Expect(reached.Status.Backend).To(BeEmpty(), "the backend is pinned when the restore leaves Pending")
		Expect(writersNaming(lrr)).To(BeEmpty(), "a restore in Pending writes nothing, so it holds no backend")

		w.holdBackend(w.cluster)
		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Phase).NotTo(Equal(v1.LogicalRestorePending))
			g.Expect(current.Status.Backend).NotTo(BeEmpty())
		}, timeout, interval).Should(Succeed())
		Expect(writersNaming(lrr)).To(HaveLen(1), "the restore holds its backend from the pin on")

		failRestore(lrr)
		Eventually(func() []string {
			return writersNaming(lrr)
		}, timeout, interval).Should(BeEmpty(), "a terminal restore gives its backend back")
	})

	// A look can create the writer Lease and crash before status records the
	// backend. A restore in Pending writes nothing, so it gives that Lease back
	// without a delete.
	It("gives back a writer Lease that status never recorded while it waits in Pending", func() {
		w := newWorld()
		other := &v1.CamundaCluster{
			ObjectMeta: metav1.ObjectMeta{Namespace: w.namespace, Name: "other", UID: "uid-other"},
		}
		w.holdBackend(other)
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		reached := expectReason(lrr, v1.LogicalRestorePending, v1.ReasonStorageAlreadyAttached)
		Expect(reached.Status.Backend).To(BeEmpty())

		By("standing in for a look that registered the writer and crashed before its status write")
		crashed := "rdbms|crashed.example.svc:5432/camunda"
		Expect(restorepkg.RegisterWriter(
			ctx, k8sClient, k8sClient, claimNamespace, crashed, "", reached, reached.Status.TargetClusterUID,
		)).To(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(writersSeenByAnotherCluster(g, crashed, "")).To(BeEmpty())
			g.Expect(writersNaming(lrr)).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
		current := latestOf(lrr)
		Expect(current.DeletionTimestamp).To(BeNil())
		Expect(current.Status.Phase).To(Equal(v1.LogicalRestorePending))
	})

	// A crash can also leave a Lease that status does not name after the
	// restore left Pending. The finalizer finds it by the UID of the restore.
	It("gives back every writer Lease when it is deleted, also one that status never recorded", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.DatabaseRestore).NotTo(BeEmpty())
		}, timeout, interval).Should(Succeed())
		startChild(lrr)
		current := latestOf(lrr)

		By("standing in for a look that registered a second writer and crashed before its status write")
		crashed := "rdbms|crashed.example.svc:5432/camunda"
		Expect(restorepkg.RegisterWriter(
			ctx, k8sClient, k8sClient, claimNamespace, crashed, "", current, current.Status.TargetClusterUID,
		)).To(Succeed())
		Expect(writersNaming(lrr)).To(HaveLen(2))

		collectDeletedJobs(w.namespace)
		Expect(k8sClient.Delete(ctx, lrr)).To(Succeed())

		Eventually(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(lrr), &v1.LogicalRestoreRDBMS{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
			g.Expect(writersNaming(lrr)).To(BeEmpty())
			g.Expect(writersSeenByAnotherCluster(g, crashed, "")).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
	})

	// The hold stays on the contract of the database, so a cluster on it waits
	// at every address that the DatabaseServerConfig moves to.
	It("pins the contract of its database and holds it at every address", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		contract := clusterstorage.DatabaseContract(client.ObjectKeyFromObject(w.server), w.dbConfig.Spec.DatabaseName)
		var backend string
		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Backend).NotTo(BeEmpty())
			g.Expect(current.Status.Contract).To(Equal(contract))
			backend = current.Status.Backend
		}, timeout, interval).Should(Succeed())
		elsewhere := "rdbms|elsewhere.example.svc:5432/camunda"
		Eventually(func(g Gomega) {
			g.Expect(writersSeenByAnotherCluster(g, elsewhere, contract)).To(HaveLen(1))
		}, timeout, interval).Should(Succeed())

		By("stripping the contract from its Lease")
		key := client.ObjectKey{Namespace: claimNamespace, Name: storagewriter.LeaseName(backend, latestOf(lrr).UID)}
		Eventually(func(g Gomega) {
			var lease coordinationv1.Lease
			g.Expect(k8sClient.Get(ctx, key, &lease)).To(Succeed())
			delete(lease.Annotations, storagewriter.ContractAnnotation)
			g.Expect(k8sClient.Update(ctx, &lease)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(writersSeenByAnotherCluster(g, elsewhere, contract)).To(HaveLen(1))
		}, timeout, interval).Should(Succeed(), "a later pass restores the pinned contract")
	})

	// A restore whose registration fails stays in Pending with no backend, so
	// the next look does not keep a writer Lease for it.
	It("pins no backend while its writer registration fails", func() {
		w := newWorld()
		w.holdBackend(w.cluster)
		backup := createBackup(w)
		denyWriterLeases()

		lrr := createRestore(w, backup.Name)
		Consistently(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Phase).To(Or(BeEmpty(), Equal(v1.LogicalRestorePending)))
			g.Expect(current.Status.Backend).To(BeEmpty())
		}, "5s", interval).Should(Succeed())
		Expect(writersNaming(lrr)).To(BeEmpty())

		allowWriterLeases()
		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Phase).NotTo(Equal(v1.LogicalRestorePending))
			g.Expect(current.Status.Backend).NotTo(BeEmpty())
		}, timeout, interval).Should(Succeed())
		Expect(writersNaming(lrr)).To(HaveLen(1))
	})

	// Nothing bounds the hold, and no spec change ends it. No watch of this
	// controller covers a holder that the restore does not reference, so the
	// retry timer is what takes the claim over once the holder is terminal.
	It("starts on its own once the holder finishes", func() {
		w := newWorld()
		holder := holdCluster(w)
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)
		expectReason(lrr, v1.LogicalRestorePending, v1.ReasonClusterClaimed)

		Eventually(func(g Gomega) {
			var current v1.LogicalBackupRDBMS
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(holder), &current)).To(Succeed())
			current.Status.Phase = v1.LogicalBackupCompleted
			g.Expect(k8sClient.Status().Update(ctx, &current)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Eventually(func() string {
			return claimHolder(w)
		}, timeout, interval).Should(Equal("LogicalRestoreRDBMS/" + lrr.Name))
	})

	// Foreground propagation keeps a Job in place until its last pod is gone,
	// and a pod that mounts a broker volume is what holds that volume. The
	// claim is what tells the next operation that the cluster is free, so it
	// waits for the pods and not for the delete call.
	It("keeps the claim while the Jobs of the completed restore still terminate", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		names := []string{restorepkg.JobName(owner, 0), restorepkg.JobName(owner, 1)}
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(Equal(names))
		}, timeout, interval).Should(Succeed())

		for _, name := range names {
			markJob(w.namespace, name, batchv1.JobComplete)
		}
		expectReason(lrr, v1.LogicalRestoreCompleted, v1.ReasonCompleted)
		expectJobsCollected(w.namespace, names)

		By("holding the claim while the Jobs are still there")
		Consistently(func() string {
			return claimHolder(w)
		}, "1s", interval).Should(Equal("LogicalRestoreRDBMS/" + lrr.Name))

		By("giving the claim back once the collector removed them")
		collectDeletedJobs(w.namespace)
		Eventually(func() string {
			return claimHolder(w)
		}, timeout, interval).Should(BeEmpty())
	})

	// The DatabaseRestore holds no claim of its own, and its Job can start
	// a pod after the restore failed.
	It("keeps the claim after it failed until the Job of its child ends", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)
		startChild(lrr)
		job := childJob(w, child)

		failChild(lrr, "pg_restore exited with code 1")
		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		self := clusterclaim.Claimant{Kind: "LogicalRestoreRDBMS", Name: lrr.Name, UID: reached.UID}
		Eventually(func(g Gomega) {
			g.Expect(readyMessage(latest(g, lrr))).To(HaveSuffix(
				". The restore keeps the cluster and the database until DatabaseRestore " + lrr.Name + " has stopped",
			))
		}, timeout, interval).Should(Succeed())

		By("blocking another operation while the Job runs")
		other := rival(w)
		Consistently(func(g Gomega) {
			holder, err := clusterclaim.Claim(ctx, k8sClient, k8sClient, w.namespace, w.cluster.Name, other)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(holder).To(Equal(self.String()))
		}, "2s", interval).Should(Succeed())

		By("letting it take the cluster once the Job ended")
		markJob(w.namespace, job.Name, batchv1.JobFailed)
		Eventually(func(g Gomega) {
			holder, err := clusterclaim.Claim(ctx, k8sClient, k8sClient, w.namespace, w.cluster.Name, other)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(holder).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
		Expect(latestOf(lrr).Annotations).NotTo(HaveKey(clusterclaim.KeepClaimAnnotation))
		Expect(readyMessage(latestOf(lrr))).NotTo(ContainSubstring("keeps the cluster"))
	})

	It("gives the claim back when it completes", func() {
		w := newWorld()
		collectDeletedJobs(w.namespace)
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(HaveLen(int(worldBrokers)))
		}, timeout, interval).Should(Succeed())
		for ordinal := range worldBrokers {
			markJob(w.namespace, restorepkg.JobName(owner, ordinal), batchv1.JobComplete)
		}

		expectReason(lrr, v1.LogicalRestoreCompleted, v1.ReasonCompleted)
		Eventually(func() string {
			return claimHolder(w)
		}, timeout, interval).Should(BeEmpty())
	})
})

var _ = Describe("LogicalRestoreRDBMS compatibility", func() {
	It("walks a compatible pair into the secondary storage phase", func() {
		w := newWorld()
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		expectPhase(lrr, v1.LogicalRestoreRestoringSecondaryStorage)
	})

	It("fails a target that stores its data in a search engine", func() {
		w := newWorld(func(c *v1.CamundaCluster) {
			search := &v1.SearchConfig{
				ObjectMeta: metav1.ObjectMeta{Name: c.Name + "-search", Namespace: c.Namespace},
				Spec: v1.SearchConfigSpec{
					Engine:   v1.SearchEngineElasticsearch,
					Endpoint: "https://" + c.Name + "-es-http." + c.Namespace + ".svc:9200",
					CredentialsSecretRef: v1.LocalCredentialsSecretRef{
						Name: "es-user", UsernameKey: "username", PasswordKey: "password",
					},
				},
			}
			Expect(k8sClient.Create(ctx, search)).To(Succeed())
			c.Spec.Storage = &v1.ClusterStorage{Search: search.Name}
		})
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonIncompatibleTarget)
		Expect(reached.Status.FailureMessage).To(ContainSubstring(
			"in spec.storage.search, and a relational restore needs a relational database",
		))
	})

	It("fails a pair whose backup bucket differs from the target's", func() {
		w := newWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) {
			b.Status.BucketRef = "another-bucket"
		})

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonIncompatibleTarget)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("another-bucket"))
		Expect(reached.Status.FailureMessage).To(ContainSubstring(w.bucket.Name))
	})

	It("fails a backup that recorded no Camunda version", func() {
		w := newWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) { b.Status.Version = "" })

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonIncompatibleTarget)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("did not record"))
	})

	// The restore carries the target to the version of the backup in every
	// case, so a target of an older minor is moved forward instead of refused.
	It("moves a target of an older Camunda minor to the version of the backup", func() {
		w := newWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) { b.Status.Version = "8.10.0" })

		lrr := createRestore(w, backup.Name)

		By("writing the version of the backup on the target")
		// The restore writes the version before the status write that first sets
		// its phase, so a version on the target does not yet mean a phase.
		Eventually(func(g Gomega) {
			var cluster v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), &cluster)).To(Succeed())
			g.Expect(cluster.Spec.Version).To(Equal("8.10.0"))
			g.Expect(latest(g, lrr).Status.Phase).To(Equal(v1.LogicalRestorePending))
		}, timeout, interval).Should(Succeed())

		By("holding until the brokers carry that version")
		Consistently(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.Phase).To(Equal(v1.LogicalRestorePending))
		}, "1s", interval).Should(Succeed())

		By("continuing once the CamundaCluster controller rolled it out")
		w.rollBrokerImage("8.10.0")
		expectPhase(lrr, v1.LogicalRestoreRestoringSecondaryStorage)
	})

	// The cluster comes back one minor behind where it was, and the owner
	// upgrades forward again.
	It("moves a target of a newer Camunda minor back to the version of the backup", func() {
		w := newWorld()
		w.rollBrokerImage("8.10.0")
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		Eventually(func(g Gomega) {
			var cluster v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), &cluster)).To(Succeed())
			g.Expect(cluster.Spec.Version).To(Equal(worldVersion))
		}, timeout, interval).Should(Succeed())

		w.rollBrokerImage(worldVersion)
		expectPhase(lrr, v1.LogicalRestoreRestoringSecondaryStorage)
	})

	// The restore application runs with the version of the backup, so the
	// minor that the target ran before the restore is no rule.
	It("moves a target two Camunda minors newer back to the version of the backup", func() {
		w := newWorld(func(c *v1.CamundaCluster) { c.Spec.Version = "8.11.2" })
		w.rollBrokerImage("8.11.2")
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		Eventually(func(g Gomega) {
			var cluster v1.CamundaCluster
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), &cluster)).To(Succeed())
			g.Expect(cluster.Spec.Version).To(Equal(worldVersion))
		}, timeout, interval).Should(Succeed())

		w.rollBrokerImage(worldVersion)
		expectPhase(lrr, v1.LogicalRestoreRestoringSecondaryStorage)
	})

	// The CamundaCluster controller refuses a version more than one minor above
	// the version that the brokers carry, so the brokers would never reach the
	// version of the backup.
	It("fails a backup two Camunda minors newer than the brokers and leaves the cluster as it was", func() {
		w := newWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) { b.Status.Version = "8.11.0" })

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonIncompatibleTarget)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("8.11.0"))
		Expect(reached.Status.FailureMessage).To(ContainSubstring("run " + worldVersion))
		Expect(reached.Status.FailureMessage).To(ContainSubstring("create a new restore"))

		var cluster v1.CamundaCluster
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), &cluster)).To(Succeed())
		Expect(cluster.Spec.Version).To(Equal(worldVersion))
		Expect(cluster.Annotations).NotTo(HaveKey(camundacluster.AllowVersionDowngradeAnnotation))
		Expect(cluster.Annotations).NotTo(HaveKey(v1.SuspensionHoldPrefix + string(lrr.UID)))
	})

	// A version that the restore cannot write is not a wait. Such a backup
	// breaks the version rule, and the rule still ends the restore.
	It("fails a backup whose recorded version is not a version", func() {
		w := newWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) { b.Status.Version = "latest" })

		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonIncompatibleTarget)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("not a version"))
	})
})

var _ = Describe("LogicalRestoreRDBMS of the logical database", func() {
	It("creates a DatabaseRestore of its name that reads the DatabaseBackup child of the backup", func() {
		w := newWorld()
		backup := createBackup(w)

		lrr := createRestore(w, backup.Name)

		By("creating the DatabaseRestore, controlled by the restore, and recording it")
		child := childOf(lrr)
		Expect(metav1.IsControlledBy(child, latestOf(lrr))).To(BeTrue())
		Expect(child.Spec.DatabaseConfigRef).To(Equal(w.dbConfig.Name))
		Expect(child.Spec.Source).To(Equal(v1.DatabaseRestoreSource{
			BackupRef: &v1.LogicalBackupRef{Name: backup.Status.DatabaseBackup},
		}))
		Expect(child.Labels).To(HaveKeyWithValue(labels.LogicalRestoreRDBMSKey, lrr.Name))
		Expect(child.Labels).To(HaveKeyWithValue(labels.ClusterKey, w.cluster.Name))
		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Phase).To(Equal(v1.LogicalRestoreRestoringSecondaryStorage))
			g.Expect(current.Status.DatabaseRestore).To(Equal(child.Name))
		}, timeout, interval).Should(Succeed())

		By("mirroring the message of the child while it restores")
		setChildStatus(lrr, func(c *v1.DatabaseRestore) {
			c.Status.Phase = v1.DatabaseRestoreRestoring
			meta.SetStatusCondition(&c.Status.Conditions, metav1.Condition{
				Type: v1.ConditionReady, Status: metav1.ConditionFalse,
				Reason: v1.ReasonProgressing, Message: "the pg_restore Job runs",
			})
		})
		expectReason(lrr, v1.LogicalRestoreRestoringSecondaryStorage, v1.ReasonProgressing)
		Eventually(func(g Gomega) {
			g.Expect(readyCondition(latest(g, lrr)).Message).To(Equal("the pg_restore Job runs"))
		}, timeout, interval).Should(Succeed())

		By("moving on to primary storage when the child completed")
		completeChild(w, lrr)
		expectPhase(lrr, v1.LogicalRestoreRestoringPrimaryStorage)
	})

	// The pg_restore pod of the child carries the storage claim of the backend.
	It("does not count the pod of its own child as another writer", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)
		startChild(lrr)
		backend := latestOf(lrr).Status.Backend

		claimPod(w, backend, "own-pg-restore", map[string]string{databaserestore.RestoreUIDLabel: string(child.UID)})
		Consistently(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Phase).To(Equal(v1.LogicalRestoreRestoringSecondaryStorage))
			g.Expect(readyCondition(current).Reason).NotTo(Equal(v1.ReasonWaitingForHandover))
		}, "2s", interval).Should(Succeed())

		By("waiting for the pod of another restore on the backend")
		claimPod(w, backend, "foreign-pg-restore", map[string]string{
			databaserestore.RestoreUIDLabel: "uid-of-another-restore",
		})
		expectReason(lrr, v1.LogicalRestoreRestoringSecondaryStorage, v1.ReasonWaitingForHandover)
		Expect(readyMessage(latestOf(lrr))).To(ContainSubstring("foreign-pg-restore"))
		Expect(readyMessage(latestOf(lrr))).NotTo(ContainSubstring("own-pg-restore"))
	})

	// The pod of the stranger writes the backend, so a restore that checked
	// the backend first would wait for it.
	It("fails at once when a DatabaseRestore of that name with a running Job has another controller, "+
		"and takes and holds nothing", func() {
		w := newWorld()
		backup := createBackup(w)
		name := "lrr-" + utilrand.String(6)
		stranger := &v1.DatabaseRestore{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: w.namespace},
			Spec: v1.DatabaseRestoreSpec{
				DatabaseConfigRef: w.dbConfig.Name,
				Source:            v1.DatabaseRestoreSource{BackupRef: &v1.LogicalBackupRef{Name: backup.Name}},
			},
		}
		Expect(k8sClient.Create(ctx, stranger)).To(Succeed())
		job := childJob(w, stranger)
		claimPod(w, w.backend(), "stranger-pg-restore", map[string]string{
			databaserestore.RestoreUIDLabel: string(stranger.UID),
		})

		lrr := createNamedRestore(w, name, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("DatabaseRestore " + w.namespace + "/" + name))
		Expect(reached.Status.FailureMessage).To(ContainSubstring("does not control it"))
		Expect(reached.Status.FirstFailedAt).To(BeNil(), "the failure comes at once, not after the grace")
		Expect(claimHolder(w)).To(BeEmpty())
		_, held := holdOf(Default, w, lrr)
		Expect(held).To(BeFalse(), "the restore never prepared the target")

		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(stranger), stranger)).To(Succeed())
		Expect(stranger.OwnerReferences).To(BeEmpty(), "the stranger is never adopted")
		Expect(stranger.DeletionTimestamp).To(BeNil())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
		Expect(job.DeletionTimestamp).To(BeNil())
	})

	It("fails at once when its child loses its controller while the target is not suspended", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)
		startChild(lrr)

		w.overrideHolds()
		expectReason(lrr, v1.LogicalRestoreRestoringSecondaryStorage, v1.ReasonClusterNotSuspended)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(child), child)).To(Succeed())
			child.OwnerReferences = nil
			g.Expect(k8sClient.Update(ctx, child)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("does not control it"))
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(child), child)).To(Succeed())
		Expect(
			child.DeletionTimestamp,
		).To(BeNil(), "the restore leaves a DatabaseRestore that it does not control alone")
	})

	// A failed child ends the restore, whatever the target looks like now.
	It("fails at once with the failure message of a failed child while the target is not suspended", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		childOf(lrr)
		startChild(lrr)

		w.overrideHolds()
		expectReason(lrr, v1.LogicalRestoreRestoringSecondaryStorage, v1.ReasonClusterNotSuspended)
		failChild(lrr, "pg_restore exited with code 1")

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(Equal(
			"the DatabaseRestore " + lrr.Name + " failed: pg_restore exited with code 1",
		))
	})

	It("fails when a completed child does not record the dump it read", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		childOf(lrr)

		completeChildAs(w, lrr, func(status *v1.DatabaseRestoreStatus) { status.BackupUID = "" })

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("does not record its database, its dump"))
	})

	It("fails with the failure message of a failed child", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		childOf(lrr)

		failChild(lrr, "pg_restore exited with code 1")

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(Equal(
			"the DatabaseRestore " + lrr.Name + " failed: pg_restore exited with code 1",
		))
	})

	// The logical database then holds a part of the dump that only a new
	// attempt repairs, so the restore must not create a second child.
	It("fails when the child disappears", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.DatabaseRestore).To(Equal(child.Name))
		}, timeout, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, child)).To(Succeed())

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("disappeared"))
	})

	// The child resolves the DatabaseConfig again, and it can name another
	// database than the one that the restore holds by then.
	It("fails and deletes the child when it restores another database than the restore pinned", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)

		setChildStatus(lrr, func(c *v1.DatabaseRestore) {
			c.Status.Phase = v1.DatabaseRestoreRestoring
			c.Status.Database = w.recordedDatabase()
			c.Status.Database.Name = "camunda-next"
		})

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("camunda-next"))
		Expect(reached.Status.FailureMessage).To(ContainSubstring(reached.Status.Backend))
		expectGone(child)
	})

	// A child that no controller picks up holds the database and the cluster
	// as long as a child that waits.
	It("fails after the grace and deletes a child that never reports", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)

		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Phase).To(Equal(v1.LogicalRestoreRestoringSecondaryStorage))
			g.Expect(current.Status.FirstFailedAt).NotTo(BeNil(), "the clock runs for a child that reports nothing")
		}, timeout, interval).Should(Succeed())

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("has not started"))
		expectGone(child)
	})

	It("mirrors the waiting reason of a child that has not started, with its name", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		childOf(lrr)

		setChildStatus(lrr, func(c *v1.DatabaseRestore) {
			c.Status.Phase = v1.DatabaseRestorePending
			meta.SetStatusCondition(&c.Status.Conditions, metav1.Condition{
				Type: v1.ConditionReady, Status: metav1.ConditionFalse,
				Reason: v1.ReasonMissingSecret, Message: "no application user",
			})
		})

		expectReason(lrr, v1.LogicalRestoreRestoringSecondaryStorage, v1.ReasonMissingSecret)
		Expect(readyCondition(latestOf(lrr)).Message).To(Equal("DatabaseRestore " + lrr.Name + ": no application user"))
	})

	// The DatabaseRestore holds no Lease of its own. Until its pod ends, the
	// restore holds the database for it, also after the restore failed.
	It("keeps its writer Lease after it failed until the pod of its failed child is gone", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)
		startChild(lrr)
		backend := latestOf(lrr).Status.Backend
		claimPod(w, backend, "ending-pg-restore", map[string]string{databaserestore.RestoreUIDLabel: string(child.UID)})

		failChild(lrr, "pg_restore exited with code 1")
		expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Consistently(func() []string {
			return writersNaming(lrr)
		}, "2s", interval).Should(HaveLen(1), "the pod of the child still writes")

		Expect(k8sClient.Delete(
			ctx, &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
				Name: "ending-pg-restore", Namespace: w.namespace,
			}}, client.GracePeriodSeconds(0),
		)).To(Succeed())
		Eventually(func() []string {
			return writersNaming(lrr)
		}, timeout, interval).Should(BeEmpty())
	})

	// A child reports Failed before it stops its Job, and an unfinished Job
	// can start another pod.
	It("keeps its writer Lease after its child failed until the unfinished Job of the child ends", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)
		startChild(lrr)
		job := childJob(w, child)

		failChild(lrr, "the pg_restore Job failed: BackoffLimitExceeded")
		expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Consistently(func() []string {
			return writersNaming(lrr)
		}, "2s", interval).Should(HaveLen(1), "the Job of the child can still start a pod")

		markJob(w.namespace, job.Name, batchv1.JobFailed)
		Eventually(func() []string {
			return writersNaming(lrr)
		}, timeout, interval).Should(BeEmpty())
	})

	// The grace must end also when the restore cannot render its child at
	// all.
	It("fails after the grace when the dump block of the target does not resolve", func() {
		w := newWorld(func(cluster *v1.CamundaCluster) { cluster.Spec.PresetRef = "missing-preset" })
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)

		expectReason(lrr, v1.LogicalRestoreRestoringSecondaryStorage, v1.ReasonInvalidReference)
		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("did not recover"))
		Expect(reached.Status.FailureMessage).To(ContainSubstring("missing-preset"))
	})

	It("stops a restoring child of a failed restore and keeps its writer Lease until the child is gone", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)
		startChild(lrr)
		holdChild(child)

		By("failing the restore through the grace while its child restores")
		w.overrideHolds()
		expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(child), child)).To(Succeed())
			g.Expect(child.DeletionTimestamp).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		Consistently(func() []string {
			return writersNaming(lrr)
		}, "2s", interval).Should(HaveLen(1), "the child can still write the database")

		releaseChild(child)
		Eventually(func() []string {
			return writersNaming(lrr)
		}, timeout, interval).Should(BeEmpty())
	})

	// The wait for a running backup can use most of the grace. The child that
	// the restore creates afterwards gets a grace of its own.
	It("gives a child that it creates after a wait for a backup the full grace", func() {
		w := newWorld()
		backup := createBackup(w)
		reader := readDatabase(w)
		lrr := createRestore(w, backup.Name)

		reached := expectReason(lrr, v1.LogicalRestoreRestoringSecondaryStorage, v1.ReasonDatabaseBusy)
		Expect(reached.Status.FirstFailedAt).NotTo(BeNil())
		time.Sleep(time.Until(reached.Status.FirstFailedAt.Add(midRunGrace * 2 / 3)))
		Expect(storagewriter.ReleaseAllReaders(ctx, k8sClient, k8sClient, claimNamespace, reader.UID)).To(Succeed())

		child := childOf(lrr)
		Consistently(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.Phase).To(Equal(v1.LogicalRestoreRestoringSecondaryStorage))
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(child), child)).To(Succeed())
			g.Expect(child.DeletionTimestamp).To(BeNil())
		}, midRunGrace/2, interval).Should(Succeed())
	})

	It("fails and deletes the child when it reads the dump at another bucket location", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)

		setChildStatus(lrr, func(c *v1.DatabaseRestore) {
			c.Status.Phase = v1.DatabaseRestoreRestoring
			c.Status.BucketLocation = "s3://elsewhere/clusters@http://minio.minio.svc:9000"
		})

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("s3://elsewhere"))
		expectGone(child)
	})

	It("fails and deletes the child when it read another dump than the backup recorded", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)

		setChildStatus(lrr, func(c *v1.DatabaseRestore) {
			c.Status.Phase = v1.DatabaseRestoreRestoring
			c.Status.ObjectKey = "clusters/elsewhere/database.dump"
		})

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("clusters/elsewhere/database.dump"))
		expectGone(child)
	})

	// A Completed child that restored another database must not move the
	// restore on to the brokers.
	It("fails when a completed child restored another database than the restore pinned", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		child := childOf(lrr)

		completeChildAs(w, lrr, func(status *v1.DatabaseRestoreStatus) { status.Database.Name = "camunda-next" })

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("camunda-next"))
		expectGone(child)
	})

	// A restore that writes under a running dump leaves a dump of half of
	// each.
	It("waits with DatabaseBusy while a backup reads the database, and starts when it is done", func() {
		w := newWorld()
		backup := createBackup(w)
		reader := readDatabase(w)

		lrr := createRestore(w, backup.Name)

		expectReason(lrr, v1.LogicalRestoreRestoringSecondaryStorage, v1.ReasonDatabaseBusy)
		Expect(readyCondition(latestOf(lrr)).Message).To(ContainSubstring(reader.Name))
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(lrr), &v1.DatabaseRestore{})
		Expect(apierrors.IsNotFound(err)).To(BeTrue(), "no DatabaseRestore starts under a running dump")

		Expect(storagewriter.ReleaseAllReaders(ctx, k8sClient, k8sClient, claimNamespace, reader.UID)).To(Succeed())
		childOf(lrr)
	})
})

var _ = Describe("LogicalRestoreRDBMS of primary storage", func() {
	It("recreates the broker volumes, runs one Job per broker, and completes", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		By("recording the broker count and the recreated volumes")
		Eventually(func(g Gomega) {
			current := latest(g, lrr)
			g.Expect(current.Status.Brokers).To(Equal(worldBrokers))
			g.Expect(current.Status.RecreatedClaims).To(ConsistOf(w.claimNames()))
		}, timeout, interval).Should(Succeed())

		By("running one restore Job per broker, labelled as the restore of this cluster")
		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		names := []string{restorepkg.JobName(owner, 0), restorepkg.JobName(owner, 1)}
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(Equal(names))
		}, timeout, interval).Should(Succeed())

		By("sizing every volume from the recorded restore size, with no owner reference")
		for _, name := range w.claimNames() {
			claim := claimNamed(w.namespace, name)
			Expect(claim.Spec.Resources.Requests[corev1.ResourceStorage]).To(
				Equal(resource.MustParse(worldRestoreSize)),
			)
			Expect(claim.OwnerReferences).To(BeEmpty())
		}

		job := jobNamed(w.namespace, names[0])
		Expect(job.Labels).To(HaveKeyWithValue(labels.ComponentKey, restorepkg.ComponentRestore))
		Expect(job.Labels).To(HaveKeyWithValue(labels.LogicalRestoreRDBMSKey, lrr.Name))
		Expect(job.Labels).To(HaveKeyWithValue(labels.ClusterKey, w.cluster.Name))
		// The restore application reads the exporter position from the
		// restored database and picks the primary-storage backups itself.
		Expect(job.Spec.Template.Spec.Containers[0].Args).To(BeEmpty())
		// envtest runs no garbage collector, so the controller reference is
		// what proves that deleting the restore removes its Jobs.
		Expect(job.OwnerReferences).To(HaveLen(1))
		Expect(job.OwnerReferences[0].Name).To(Equal(lrr.Name))
		Expect(job.OwnerReferences[0].Controller).NotTo(BeNil())

		By("completing when every Job completed")
		for _, name := range names {
			markJob(w.namespace, name, batchv1.JobComplete)
		}
		reached := expectReason(lrr, v1.LogicalRestoreCompleted, v1.ReasonCompleted)
		Expect(readyCondition(reached).Status).To(Equal(metav1.ConditionTrue))
		Expect(reached.Status.CompletionTime).NotTo(BeNil())

		By("leaving the recreated volumes behind when the restore is deleted")
		Expect(k8sClient.Delete(ctx, reached)).To(Succeed())
		Consistently(func(g Gomega) {
			for _, name := range w.claimNames() {
				g.Expect(k8sClient.Get(
					ctx, types.NamespacedName{Namespace: w.namespace, Name: name},
					&corev1.PersistentVolumeClaim{},
				)).To(Succeed())
			}
		}, "2s", interval).Should(Succeed())
	})

	// A Job that completed keeps its pod, and a pod that mounts a broker
	// volume holds that volume under the pvc-protection finalizer. The next
	// operation on the cluster then waits on that volume without end.
	It("removes its restore Jobs when it completes", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		names := []string{restorepkg.JobName(owner, 0), restorepkg.JobName(owner, 1)}
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(Equal(names))
		}, timeout, interval).Should(Succeed())

		for _, name := range names {
			markJob(w.namespace, name, batchv1.JobComplete)
		}
		expectReason(lrr, v1.LogicalRestoreCompleted, v1.ReasonCompleted)

		expectJobsCollected(w.namespace, names)
	})

	// The logs of a failed Job are the diagnosis of the failure, and only the
	// pod keeps them readable. A failed restore therefore holds the broker
	// volumes until somebody deletes the restore.
	It("keeps its restore Jobs when it fails", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		names := []string{restorepkg.JobName(owner, 0), restorepkg.JobName(owner, 1)}
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(Equal(names))
		}, timeout, interval).Should(Succeed())

		markJob(w.namespace, names[1], batchv1.JobFailed)
		expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)

		expectJobsKept(w.namespace, names)
	})

	It("sizes the volumes from the claim template when the backup recorded no size", func() {
		w := newWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) {
			b.Status.StorageSizes = v1.LogicalBackupStorageSizes{}
		})
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		expectPhase(lrr, v1.LogicalRestoreRestoringPrimaryStorage)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(HaveLen(int(worldBrokers)))
		}, timeout, interval).Should(Succeed())

		claim := claimNamed(w.namespace, w.claimNames()[0])
		Expect(claim.Spec.Resources.Requests[corev1.ResourceStorage]).To(
			Equal(resource.MustParse(worldClaimSize)),
		)
	})

	It("reports a restore pod that cannot start and fails after the grace", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(HaveLen(int(worldBrokers)))
		}, timeout, interval).Should(Succeed())

		By("standing in for a kubelet that cannot mount a Secret of the pod")
		stuckPod(w, restorepkg.JobName(owner, 0))

		expectReason(lrr, v1.LogicalRestoreRestoringPrimaryStorage, v1.ReasonMissingSecret)

		// The grace runs out only when the clock survives a look that resolved
		// every reference again. A restore that cleared it on each look would
		// hold here for ever.
		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("did not recover"))
	})

	It("stops when the target is unsuspended while the restore runs", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)
		expectPhase(lrr, v1.LogicalRestoreRestoringPrimaryStorage)

		By("clearing spec.suspend and removing the hold of the restore")
		w.overrideHolds()

		// The restore deletes the data volumes of the brokers in this phase.
		// A cluster whose workloads run again must hold it, and the grace
		// then ends it.
		expectReason(lrr, v1.LogicalRestoreRestoringPrimaryStorage, v1.ReasonClusterNotSuspended)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("did not recover"))
	})

	It("refuses a backup that was replaced under its name", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)

		// The refusal belongs to a restore that started. Admission pins the
		// backup id one look before it writes to the cluster, so the pin is
		// readable while the restore is still in Pending. A restore in Pending
		// touched nothing, and a backup that does not match its pin holds it
		// there instead of ending it. The spec therefore starts the restore
		// before it replaces the backup.
		completeSecondaryStorage(w, lrr)
		expectPhase(lrr, v1.LogicalRestoreRestoringPrimaryStorage)
		Expect(latestOf(lrr).Status.BackupID).To(Equal(backupID))

		// The delete opens the mid-run grace of the started restore, because
		// the backup resolves to nothing until the replacement carries its
		// status. The grace ends the restore with whichever failure is
		// current, so the replacement has to be complete before it expires.
		// The three writes take milliseconds. The guard below names the budget
		// when they do not.
		By("replacing the backup with another completed one of the same name")
		replacedAt := time.Now()
		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())
		replacement := &v1.LogicalBackupRDBMS{
			ObjectMeta: metav1.ObjectMeta{Name: backup.Name, Namespace: w.namespace},
			Spec:       v1.LogicalBackupRDBMSSpec{ClusterRef: v1.ClusterRef{Name: w.cluster.Name}},
		}
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Create(ctx, replacement)).To(Succeed())
		}, timeout, 20*time.Millisecond).Should(Succeed())
		replacement.Status = v1.LogicalBackupRDBMSStatus{
			Phase:     v1.LogicalBackupCompleted,
			BackupID:  backupID + 1,
			Version:   worldVersion,
			BucketRef: w.bucket.Name,
			ObjectKey: "clusters/elsewhere/camunda.dump",
		}
		Expect(k8sClient.Status().Update(ctx, replacement)).To(Succeed())
		Expect(time.Since(replacedAt)).To(
			BeNumerically("<", midRunGrace),
			"the replacement has to be complete before the mid-run grace of the restore ends",
		)

		// The dump of the replacement lies under another key. A restore that
		// followed the name would download it and call it the backup it
		// pinned.
		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("another backup"))
	})

	It("refuses a broker Job that another restore left behind under its name", func() {
		w := newWorld()
		backup := createBackup(w)

		// The name of a restore Job comes from the name of the restore and the
		// broker ordinal, so a restore that somebody deleted and created again
		// finds the Jobs of its predecessor. Only the controller reference
		// tells the two apart.
		name := restorepkg.JobName(labels.LogicalRestoreRDBMS("lrr-successor"), 0)
		createForeignJob(w, name)

		lrr := createNamedRestore(w, "lrr-successor", backup.Name)
		completeSecondaryStorage(w, lrr)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring(name))
		Expect(reached.Status.FailureMessage).To(ContainSubstring("Remove the Job"))

		By("writing nothing to the Job of the other restore")
		foreign := jobNamed(w.namespace, name)
		Expect(foreign.OwnerReferences).To(BeEmpty())
		for _, entry := range foreign.ManagedFields {
			Expect(entry.Manager).NotTo(Equal(string(restorepkg.FieldManagerLogicalRestoreRDBMS)))
		}
	})

	It("fails and names the broker when one restore Job fails", func() {
		w := newWorld()
		backup := createBackup(w)
		lrr := createRestore(w, backup.Name)
		completeSecondaryStorage(w, lrr)

		owner := labels.LogicalRestoreRDBMS(lrr.Name)
		Eventually(func(g Gomega) {
			g.Expect(latest(g, lrr).Status.PrimaryJobNames).To(HaveLen(int(worldBrokers)))
		}, timeout, interval).Should(Succeed())

		markJob(w.namespace, restorepkg.JobName(owner, 0), batchv1.JobComplete)
		markJob(w.namespace, restorepkg.JobName(owner, 1), batchv1.JobFailed)

		reached := expectReason(lrr, v1.LogicalRestoreFailed, v1.ReasonFailed)
		Expect(reached.Status.FailureMessage).To(ContainSubstring("broker 1"))
	})
})

// completeSecondaryStorage drives a restore through its DatabaseRestore, so a
// spec about primary storage starts where that phase ends.
func completeSecondaryStorage(w *world, lrr *v1.LogicalRestoreRDBMS) {
	GinkgoHelper()
	completeChild(w, lrr)
}

// stuckPod creates a pod of a Job of the restore that reports a container
// which cannot start. It copies the labels of the pod template of that Job
// and takes a controller reference to it, the way the Job controller does.
// envtest runs no kubelet, so the suite writes the state that a kubelet
// reports.
func stuckPod(w *world, jobName string) {
	GinkgoHelper()

	// A restore records the name of a Job before it applies the Job, so the
	// name can reach the status before the Job exists.
	var job batchv1.Job
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(
			ctx, types.NamespacedName{Namespace: w.namespace, Name: jobName}, &job,
		)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	pod := envtest.PodOfJob(&job, jobName+"-stuck", corev1.Container{
		Name: "restore", Image: "postgres:17",
	})
	Expect(k8sClient.Create(ctx, pod)).To(Succeed())

	pod.Status.Phase = corev1.PodPending
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{{
		Name: "restore",
		State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{
			Reason:  "CreateContainerConfigError",
			Message: "secret \"app-user\" not found",
		}},
	}}
	Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
}

// createForeignJob creates a completed Job under name that no restore of the
// suite owns. It stands in for the Job of a restore that somebody deleted and
// created again under the same name.
func createForeignJob(w *world, name string) {
	GinkgoHelper()

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: w.namespace},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever,
					Containers:    []corev1.Container{{Name: "restore", Image: "camunda/camunda:8.9.9"}},
				},
			},
		},
	}
	Expect(k8sClient.Create(ctx, job)).To(Succeed())
	markJob(w.namespace, name, batchv1.JobComplete)
}

// claimNamed reads one broker data claim.
func claimNamed(namespace, name string) *corev1.PersistentVolumeClaim {
	GinkgoHelper()

	var claim corev1.PersistentVolumeClaim
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(
			ctx, types.NamespacedName{Namespace: namespace, Name: name}, &claim,
		)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	return &claim
}
