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

package databaserestore

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaserestore"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

var _ = Describe("DatabaseRestore source", func() {
	// A Job that is still terminating can start one more pod before it is
	// gone, so the database stays held until the Job is gone.
	It("holds the database after a failure until its unfinished Job is gone", func() {
		w := createWorld()
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))
		job := jobOf(restore)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
			job.Finalizers = append(job.Finalizers, "test.camunda.io/hold")
			g.Expect(k8sClient.Update(ctx, job)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		pod := createPodOf(job, "stuck")
		pod.Status.Phase = corev1.PodPending
		pod.Status.InitContainerStatuses = []corev1.ContainerStatus{{
			Name: "download",
			State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{
				Reason: "ImagePullBackOff", Message: "the image does not pull",
			}},
		}}
		Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(expectStateNow(g, restore).Status.Phase).To(Equal(v1.DatabaseRestoreFailed))
		}, midRunGrace+timeout, interval).Should(Succeed())
		Expect(k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
			g.Expect(job.DeletionTimestamp).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		Consistently(func(g Gomega) {
			g.Expect(writerLeases(g, restore)).To(HaveLen(1))
		}, 3*time.Second, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
			job.Finalizers = nil
			g.Expect(k8sClient.Update(ctx, job)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(writerLeases(g, restore)).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
	})

	It("waits with InvalidReference while the DatabaseBackup is not Completed", func() {
		w := createWorld()
		backup := createBackup(w, v1.DatabaseBackupRunning)
		restore := createRestore(w, backup)

		expectState(restore, v1.DatabaseRestorePending, v1.ReasonInvalidReference)

		setBackupPhase(w, backup, v1.DatabaseBackupCompleted)
		expectState(restore, v1.DatabaseRestoreRestoring, v1.ReasonProgressing)
	})

	// The Job carries the key in its environment, so a source that changes
	// after the Job exists does not reach the restore.
	It("pins the UID, the key, and the bucket of the backup, and then follows only its Job", func() {
		w := createWorld()
		backup := createBackup(w, v1.DatabaseBackupCompleted)
		restore := createRestore(w, backup)

		restore = expectState(restore, v1.DatabaseRestoreRestoring, v1.ReasonProgressing)
		Expect(restore.Status.BackupUID).To(Equal(backup.UID))
		Expect(restore.Status.ObjectKey).To(Equal(backup.Status.ObjectKey))
		Expect(restore.Status.BucketRef).To(Equal(w.bucket.Name))
		Expect(restore.Status.BucketLocation).To(Equal(w.bucket.Location()))
		Expect(restore.Status.Database).To(Equal(&v1.RecordedDatabase{
			Server: w.server.Name, Host: worldHost, Port: worldPort, Name: worldDatabase, ServerVersion: "17",
		}))
		job := jobOf(restore)

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())
		replacement := &v1.DatabaseBackup{
			ObjectMeta: metav1.ObjectMeta{Name: backup.Name, Namespace: w.namespace},
			Spec:       backup.Spec,
		}
		Eventually(func() error { return k8sClient.Create(ctx, replacement) }, timeout, interval).Should(Succeed())
		setBackupPhase(w, replacement, v1.DatabaseBackupCompleted)

		Consistently(func(g Gomega) {
			current := expectStateNow(g, restore)
			g.Expect(current.Status.Phase).To(Equal(v1.DatabaseRestoreRestoring))
			g.Expect(meta.FindStatusCondition(current.Status.Conditions, v1.ConditionReady).Reason).
				To(Equal(v1.ReasonProgressing))
		}, 3*time.Second, interval).Should(Succeed())

		markJob(job, batchv1.JobComplete)
		expectState(restore, v1.DatabaseRestoreCompleted, v1.ReasonCompleted)
	})

	It(
		"fails after the grace when its pod cannot start, deletes its Job, and holds the database until the pod is gone",
		func() {
			w := createWorld()
			restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))
			job := jobOf(restore)
			pod := createPodOf(job, "stuck")
			pod.Status.Phase = corev1.PodPending
			pod.Status.InitContainerStatuses = []corev1.ContainerStatus{{
				Name: "download",
				State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{
					Reason: "ImagePullBackOff", Message: "the image does not pull",
				}},
			}}
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())

			Eventually(func(g Gomega) {
				g.Expect(expectStateNow(g, restore).Status.Phase).To(Equal(v1.DatabaseRestoreFailed))
			}, midRunGrace+timeout, interval).Should(Succeed())
			Eventually(func(g Gomega) {
				err := k8sClient.Get(ctx, client.ObjectKeyFromObject(job), &batchv1.Job{})
				g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
			}, timeout, interval).Should(Succeed())
			Consistently(func(g Gomega) {
				g.Expect(writerLeases(g, restore)).To(HaveLen(1))
			}, 2*time.Second, interval).Should(Succeed())

			Expect(k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
			Eventually(func(g Gomega) {
				g.Expect(writerLeases(g, restore)).To(BeEmpty())
			}, timeout, interval).Should(Succeed())
		},
	)

	It("reads a raw object key with source.object", func() {
		w := createWorld()
		restore := createRestore(w, nil, func(r *v1.DatabaseRestore) {
			r.Spec.Source.Object = &v1.DatabaseDumpObject{StorageRef: w.bucket.Name, Key: "plane/old/database.dump"}
		})

		restore = expectState(restore, v1.DatabaseRestoreRestoring, v1.ReasonProgressing)
		Expect(restore.Status.BackupUID).To(BeEmpty())
		Expect(restore.Status.ObjectKey).To(Equal("plane/old/database.dump"))
		Expect(restore.Status.BucketLocation).To(Equal(w.bucket.Location()))

		download := jobOf(restore).Spec.Template.Spec.InitContainers[0]
		Expect(envValue(download, components.EnvDownloadKey)).To(Equal("plane/old/database.dump"))
	})

	It("connects as credentialsSecretRef, not the backup role", func() {
		w := createWorld()
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted), func(r *v1.DatabaseRestore) {
			r.Spec.ServiceAccountName = "restorer"
		})

		pod := jobOf(restore).Spec.Template.Spec
		Expect(pod.ServiceAccountName).To(Equal("restorer"))
		for _, container := range []corev1.Container{pod.InitContainers[2], pod.Containers[0]} {
			Expect(secretNameOfEnv(container, "PGUSER")).To(Equal("app-user"), container.Name)
		}
	})
})

var _ = Describe("DatabaseRestore writers", func() {
	It("registers a writer Lease before the Job exists", func() {
		w := createWorld()
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))

		job := jobOf(restore)
		Eventually(func(g Gomega) {
			leases := writerLeases(g, restore)
			g.Expect(leases).To(HaveLen(1))
			g.Expect(leases[0].Annotations[storagewriter.KeyAnnotation]).To(Equal(w.claimKey()))
			g.Expect(leases[0].Annotations[storagewriter.ContractAnnotation]).To(Equal(w.contract()))
			g.Expect(leases[0].CreationTimestamp.Time).To(BeTemporally("<=", job.CreationTimestamp.Time))
		}, timeout, interval).Should(Succeed())
	})

	It("waits with DatabaseBusy while another writer holds the database", func() {
		w := createWorld()
		writer := w.registerWriter("DatabaseRestore", "other", "")
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))

		restore = expectState(restore, v1.DatabaseRestorePending, v1.ReasonDatabaseBusy)
		Expect(restore.Status.Conditions[0].Message).To(ContainSubstring(writer.String()))
		Consistently(func(g Gomega) {
			g.Expect(jobExists(g, restore)).To(BeFalse())
			g.Expect(writerLeases(g, restore)).To(BeEmpty())
		}, 2*time.Second, interval).Should(Succeed())

		Expect(storagewriter.Release(ctx, k8sClient, claimNamespace, w.claimKey(), writer)).To(Succeed())
		jobOf(restore)
	})

	It("of two standalone restores of one database, one runs and the other waits, then runs", func() {
		w := createWorld()
		backup := createBackup(w, v1.DatabaseBackupCompleted)
		first := createRestore(w, backup)
		second := createRestore(w, backup)

		running := func(g Gomega) []*v1.DatabaseRestore {
			var out []*v1.DatabaseRestore
			for _, restore := range []*v1.DatabaseRestore{first, second} {
				if jobExists(g, restore) {
					out = append(out, restore)
				}
			}

			return out
		}

		var winner *v1.DatabaseRestore
		Eventually(func(g Gomega) {
			jobs := running(g)
			g.Expect(jobs).To(HaveLen(1))
			winner = jobs[0]
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(len(running(g))).To(BeNumerically("<=", 1))
		}, 3*time.Second, interval).Should(Succeed())

		loser := first
		if winner == first {
			loser = second
		}
		expectState(loser, v1.DatabaseRestorePending, v1.ReasonDatabaseBusy)

		markJob(jobOf(winner), batchv1.JobComplete)
		expectState(winner, v1.DatabaseRestoreCompleted, v1.ReasonCompleted)

		markJob(jobOf(loser), batchv1.JobComplete)
		expectState(loser, v1.DatabaseRestoreCompleted, v1.ReasonCompleted)
	})

	It("the pod carries camunda.io/storage-claim of the database", func() {
		w := createWorld()
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))

		template := jobOf(restore).Spec.Template
		Expect(template.Labels[labels.StorageClaimKey]).
			To(Equal(labels.OwnerName(clusterstorage.ClaimLeaseName(w.claimKey()))))
		Expect(template.Labels).NotTo(HaveKey(labels.ClusterUIDKey))
	})

	It("registers no writer Lease and ignores other writers when a controller owner of core.camunda.io exists", func() {
		w := createWorld()
		w.registerWriter("DatabaseRestore", "other", "")
		owner := &v1.LogicalRestoreRDBMS{
			ObjectMeta: metav1.ObjectMeta{Name: "owner-" + utilrand.String(6), Namespace: w.namespace},
			Spec: v1.LogicalRestoreRDBMSSpec{
				BackupRef:        v1.LogicalBackupRef{Name: "backup"},
				TargetClusterRef: v1.ClusterRef{Name: "cluster"},
			},
		}
		Expect(k8sClient.Create(ctx, owner)).To(Succeed())
		w.holdFor(owner)

		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted), func(r *v1.DatabaseRestore) {
			Expect(controllerutil.SetControllerReference(owner, r, k8sClient.Scheme())).To(Succeed())
		})

		job := jobOf(restore)
		Expect(job.Spec.Template.Labels[labels.StorageClaimKey]).
			To(Equal(labels.OwnerName(clusterstorage.ClaimLeaseName(w.claimKey()))))
		Consistently(func(g Gomega) {
			g.Expect(writerLeases(g, restore)).To(BeEmpty())
		}, 2*time.Second, interval).Should(Succeed())
	})

	// The owner takes the place of the writer Lease of the restore. A
	// DatabaseConfig that moved to a database the owner does not hold must
	// not be written.
	It("waits with DatabaseBusy until its controller owner holds the database, then starts", func() {
		w := createWorld()
		owner := &v1.LogicalRestoreRDBMS{
			ObjectMeta: metav1.ObjectMeta{Name: "owner-" + utilrand.String(6), Namespace: w.namespace},
			Spec: v1.LogicalRestoreRDBMSSpec{
				BackupRef:        v1.LogicalBackupRef{Name: "backup"},
				TargetClusterRef: v1.ClusterRef{Name: "cluster"},
			},
		}
		Expect(k8sClient.Create(ctx, owner)).To(Succeed())
		w.registerWriter("LogicalRestoreRDBMS", owner.Name, "")

		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted), func(r *v1.DatabaseRestore) {
			Expect(controllerutil.SetControllerReference(owner, r, k8sClient.Scheme())).To(Succeed())
		})

		restore = expectState(restore, v1.DatabaseRestoreRestoring, v1.ReasonDatabaseBusy)
		Expect(restore.Status.Conditions[0].Message).To(ContainSubstring("LogicalRestoreRDBMS " + owner.Name))
		Consistently(func(g Gomega) {
			g.Expect(jobExists(g, restore)).To(BeFalse(), "a writer Lease of another UID is not the owner's")
		}, 2*time.Second, interval).Should(Succeed())

		w.holdFor(owner)
		jobOf(restore)
	})

	It("holds the database like a standalone restore when its controller owner is of another group", func() {
		w := createWorld()
		writer := w.registerWriter("DatabaseRestore", "other", "")
		owner := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: "owner-" + utilrand.String(6), Namespace: w.namespace},
		}
		Expect(k8sClient.Create(ctx, owner)).To(Succeed())

		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted), func(r *v1.DatabaseRestore) {
			Expect(controllerutil.SetControllerReference(owner, r, k8sClient.Scheme())).To(Succeed())
		})

		restore = expectState(restore, v1.DatabaseRestorePending, v1.ReasonDatabaseBusy)
		Expect(restore.Status.Conditions[0].Message).To(ContainSubstring(writer.String()))

		Expect(storagewriter.Release(ctx, k8sClient, claimNamespace, w.claimKey(), writer)).To(Succeed())
		jobOf(restore)
		Eventually(func(g Gomega) {
			g.Expect(writerLeases(g, restore)).To(HaveLen(1))
		}, timeout, interval).Should(Succeed())
	})

	It("waits with DatabaseBusy while a backup of the database runs, and starts when it ends", func() {
		w := createWorld()
		dump := storagewriter.Writer{
			Kind: "DatabaseBackup", Namespace: w.namespace, Name: "running", UID: "uid-running",
			Contract: w.contract(),
		}
		key := w.claimKey()
		Expect(storagewriter.RegisterReader(
			ctx, k8sClient, k8sClient, claimNamespace, key, clusterstorage.ClaimLeaseName(key), dump,
		)).To(Succeed())
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))

		restore = expectState(restore, v1.DatabaseRestorePending, v1.ReasonDatabaseBusy)
		Expect(restore.Status.Conditions[0].Message).To(ContainSubstring(dump.String()))
		Consistently(func(g Gomega) {
			g.Expect(jobExists(g, restore)).To(BeFalse())
		}, 2*time.Second, interval).Should(Succeed())

		Expect(storagewriter.ReleaseAllReaders(ctx, k8sClient, k8sClient, claimNamespace, dump.UID)).To(Succeed())
		jobOf(restore)
	})

	It("a standalone restore waits with DatabaseBusy beside an owned restore of the same database", func() {
		w := createWorld()
		parent := w.registerWriter("LogicalRestoreRDBMS", "cluster-restore", "uid-of-the-cluster")
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))

		restore = expectState(restore, v1.DatabaseRestorePending, v1.ReasonDatabaseBusy)
		Expect(restore.Status.Conditions[0].Message).To(ContainSubstring(parent.String()))
	})
})

var _ = Describe("DatabaseRestore outcome", func() {
	It("fails when the Job fails, keeps the Job", func() {
		w := createWorld()
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))
		job := jobOf(restore)

		markJob(job, batchv1.JobFailed)

		restore = expectState(restore, v1.DatabaseRestoreFailed, v1.ReasonFailed)
		Expect(restore.Status.FailureMessage).To(ContainSubstring(job.Name))
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
		}, 2*time.Second, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(writerLeases(g, restore)).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
	})

	It("completes and releases its writer Lease", func() {
		w := createWorld()
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))

		markJob(jobOf(restore), batchv1.JobComplete)

		restore = expectState(restore, v1.DatabaseRestoreCompleted, v1.ReasonCompleted)
		Expect(restore.Status.CompletionTime).NotTo(BeNil())
		Eventually(func(g Gomega) {
			g.Expect(writerLeases(g, restore)).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
	})

	It("removes the Job, waits for its pods, then removes the writer Lease", func() {
		w := createWorld()
		restore := createRestore(w, createBackup(w, v1.DatabaseBackupCompleted))
		job := jobOf(restore)
		pod := createPodOf(job, "restoring")

		Expect(k8sClient.Delete(ctx, restore)).To(Succeed())

		Eventually(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(job), &batchv1.Job{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(restore), &v1.DatabaseRestore{})).To(Succeed())
			g.Expect(writerLeases(g, restore)).To(HaveLen(1))
		}, 2*time.Second, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
		Eventually(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(restore), &v1.DatabaseRestore{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
			g.Expect(writerLeases(g, restore)).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
	})
})
