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

package databasebackup

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	batchv1 "k8s.io/api/batch/v1"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	components "github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
)

var _ = Describe("DatabaseBackup admission", func() {
	It("waits with InvalidReference while the DatabaseConfig does not exist", func() {
		w := createWorld()
		backup := createBackup(w, func(b *v1.DatabaseBackup) { b.Spec.DatabaseConfigRef = "missing" })

		expectState(backup, v1.DatabaseBackupPending, v1.ReasonInvalidReference)
		Consistently(func(g Gomega) {
			err := k8sClient.Get(
				ctx, types.NamespacedName{
					Namespace: w.namespace, Name: components.JobName(backup),
				}, &batchv1.Job{},
			)
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("waits with MissingSecret when the DatabaseConfig names no backupCredentialsSecretRef", func() {
		w := createWorld(func(c *v1.DatabaseConfig) { c.Spec.BackupCredentialsSecretRef = nil })
		backup := createBackup(w)

		backup = expectState(backup, v1.DatabaseBackupPending, v1.ReasonMissingSecret)
		Expect(backup.Status.ObjectKey).To(BeEmpty())
	})

	It("waits with InvalidReference until the DatabaseServerConfig is probed for its current spec", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.server), w.server)).To(Succeed())
			w.server.Spec.Port = 5433
			g.Expect(k8sClient.Update(ctx, w.server)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		backup := createBackup(w)

		expectState(backup, v1.DatabaseBackupPending, v1.ReasonInvalidReference)

		probeServer(w.server, "17")
		expectState(backup, v1.DatabaseBackupRunning, v1.ReasonProgressing)
	})

	It("waits with MissingCredentials when the bucket Secret lacks a key", func() {
		w := createWorld()
		var secret corev1.Secret
		Expect(k8sClient.Get(
			ctx, types.NamespacedName{
				Namespace: w.namespace, Name: "minio-credentials",
			}, &secret,
		)).To(Succeed())
		delete(secret.Data, "secretAccessKey")
		Expect(k8sClient.Update(ctx, &secret)).To(Succeed())

		backup := createBackup(w)

		expectState(backup, v1.DatabaseBackupPending, v1.ReasonMissingCredentials)
	})

	It("waits with InvalidReference on an extraEnvFrom without a safe prefix in dumpEnv", func() {
		w := createWorld()
		backup := createBackup(w, func(b *v1.DatabaseBackup) {
			b.Spec.DumpEnv = &v1.DumpEnvSpec{ExtraEnvFrom: []corev1.EnvFromSource{{
				ConfigMapRef: &corev1.ConfigMapEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: "extras"},
				},
			}}}
		})

		backup = expectState(backup, v1.DatabaseBackupPending, v1.ReasonInvalidReference)
		Expect(backup.Status.Conditions[0].Message).To(ContainSubstring("source 0"))
	})

	It("waits with DatabaseBusy while a writer Lease names the database, and starts when it goes", func() {
		w := createWorld()
		writer := w.registerWriter("restoring")
		backup := createBackup(w)

		backup = expectState(backup, v1.DatabaseBackupPending, v1.ReasonDatabaseBusy)
		Expect(backup.Status.Conditions[0].Message).To(ContainSubstring(writer.String()))

		Expect(storagewriter.Release(ctx, k8sClient, claimNamespace, w.claimKey(), writer)).To(Succeed())
		expectState(backup, v1.DatabaseBackupRunning, v1.ReasonProgressing)
	})

	It("records the key, the bucket, and the database before it creates the Job", func() {
		w := createWorld()
		backup := createBackup(w, func(b *v1.DatabaseBackup) {
			b.Spec.ServiceAccountName = "dumper"
			b.Spec.PostgresImage = "mirror.example/postgres:17.4"
		})

		backup = expectState(backup, v1.DatabaseBackupRunning, v1.ReasonProgressing)
		Expect(backup.Status.ObjectKey).To(Equal(
			components.ObjectKey("plane", w.namespace, w.dbConfig.Name, backup.UID),
		))
		Expect(backup.Status.BucketRef).To(Equal(w.bucket.Name))
		Expect(backup.Status.BucketLocation).To(Equal(w.bucket.Location()))
		Expect(backup.Status.Database).To(Equal(&v1.RecordedDatabase{
			Server: w.server.Name, Host: worldHost, Port: worldPort, Name: worldDatabase, ServerVersion: "17",
		}))

		job := jobOf(backup)
		pod := job.Spec.Template.Spec
		Expect(pod.ServiceAccountName).To(Equal("dumper"))
		Expect(pod.InitContainers[0].Image).To(Equal("mirror.example/postgres:17.4"))
		Expect(envValue(pod.InitContainers[0], "PGHOST")).To(Equal(worldHost))
		Expect(envValue(pod.InitContainers[0], "PGDATABASE")).To(Equal(worldDatabase))
		Expect(secretNameOfEnv(pod.InitContainers[0], "PGUSER")).To(Equal("backup-user"))
		Expect(envValue(pod.Containers[0], components.EnvUploadKey)).To(Equal(backup.Status.ObjectKey))
		Expect(metav1.IsControlledBy(job, backup)).To(BeTrue())
		Expect(job.Labels).NotTo(HaveKey(labels.ClusterKey))
	})
})

var _ = Describe("DatabaseBackup dump", func() {
	It("completes when the Job completes and deletes the Job", func() {
		w := createWorld()
		backup := createBackup(w)
		job := jobOf(backup)

		completeBackup(backup)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.JobName).To(BeEmpty())
			g.Expect(backup.Status.CompletionTime).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		expectGone(job)
		Expect(eventReasons(w.namespace, backup.Name)).To(ContainElements("BackupStarted", "BackupCompleted"))
	})

	It("fails when the Job fails, and keeps the Job", func() {
		w := createWorld()
		backup := createBackup(w)
		job := jobOf(backup)

		markJob(job, batchv1.JobFailed)

		backup = expectState(backup, v1.DatabaseBackupFailed, v1.ReasonFailed)
		Expect(backup.Status.FailureMessage).To(ContainSubstring("the dump Job failed"))
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
		}, 2*time.Second, interval).Should(Succeed())
		Expect(backup.Status.JobName).To(Equal(job.Name))
	})

	It("fails at once on a Job of that name with another UID label", func() {
		w := createWorld()
		stranger := &v1.DatabaseBackup{ObjectMeta: metav1.ObjectMeta{
			Name: "taken", Namespace: w.namespace, UID: "uid-of-another-backup",
		}}
		job, err := components.BuildJob(components.JobInput{
			Backup:        stranger,
			Bucket:        w.bucket,
			DBSecretName:  "backup-user",
			DBUsernameKey: "username",
			DBPasswordKey: "password",
			ServerVersion: "17",
			CLIImage:      "cli",
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Create(ctx, job)).To(Succeed())

		backup := createBackup(w, func(b *v1.DatabaseBackup) { b.Name = "taken" })

		backup = expectState(backup, v1.DatabaseBackupFailed, v1.ReasonFailed)
		Expect(backup.Status.FailureMessage).To(ContainSubstring("belongs to another backup"))
	})

	It("fails after the grace when its pod cannot start", func() {
		w := createWorld()
		backup := createBackup(w)
		pod := createPodOf(jobOf(backup), "stuck")
		pod.Status.Phase = corev1.PodPending
		pod.Status.InitContainerStatuses = []corev1.ContainerStatus{{
			Name: "dump",
			State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{
				Reason: "ImagePullBackOff", Message: "the image does not pull",
			}},
		}}
		Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())

		backup = expectState(backup, v1.DatabaseBackupRunning, v1.ReasonInvalidReference)
		Expect(backup.Status.FirstFailedAt).NotTo(BeNil())

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.DatabaseBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("ImagePullBackOff"))
		}, midRunGrace+timeout, interval).Should(Succeed())
	})
})

var _ = Describe("DatabaseBackup deletion", func() {
	It("deletes the object through the manager on a bucket with static credentials", func() {
		w := createWorld()
		backup := completeBackup(createBackup(w))

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		expectGone(backup)
		Expect(bucket.Deleted()).To(ContainElement(backup.Status.ObjectKey))
	})

	It("runs <name>-cleanup under spec.serviceAccountName on a bucket with workload identity", func() {
		w := createWorld()
		w.useWorkloadIdentity()
		Expect(k8sClient.Create(ctx, &corev1.ServiceAccount{
			ObjectMeta: metav1.ObjectMeta{Name: "dumper", Namespace: w.namespace},
		})).To(Succeed())
		backup := completeBackup(createBackup(w, func(b *v1.DatabaseBackup) {
			b.Spec.ServiceAccountName = "dumper"
		}))

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		cleanup := jobNamed(w.namespace, components.CleanupJobName(backup))
		Expect(cleanup.Spec.Template.Spec.ServiceAccountName).To(Equal("dumper"))
		Expect(envValue(cleanup.Spec.Template.Spec.Containers[0], components.EnvUploadKey)).
			To(Equal(backup.Status.ObjectKey))
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), &v1.DatabaseBackup{})).To(Succeed())
		}, 2*time.Second, interval).Should(Succeed())

		markJob(cleanup, batchv1.JobComplete)
		expectGone(backup)
		Expect(bucket.Deleted()).NotTo(ContainElement(backup.Status.ObjectKey))
	})

	// The account of a cluster goes with the cluster. A cleanup pod under an
	// account that does not exist never starts.
	It("leaves the object and records ArtifactCleanupFailed when the account of the cleanup is gone", func() {
		w := createWorld()
		w.useWorkloadIdentity()
		backup := completeBackup(createBackup(w, func(b *v1.DatabaseBackup) {
			b.Spec.ServiceAccountName = "gone-with-the-cluster"
		}))

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		expectGone(backup)
		Expect(bucket.Deleted()).NotTo(ContainElement(backup.Status.ObjectKey))
		Expect(k8sClient.Get(
			ctx, types.NamespacedName{Namespace: w.namespace, Name: components.CleanupJobName(backup)}, &batchv1.Job{},
		)).NotTo(Succeed(), "no cleanup Job waits for a pod that never starts")
		Eventually(func() []string {
			return eventNotes(w.namespace, backup.Name)
		}, timeout, interval).Should(ContainElement(SatisfyAll(
			ContainSubstring(backup.Status.ObjectKey), ContainSubstring("gone-with-the-cluster"),
		)))
	})

	It("leaves the object and records ArtifactCleanupFailed when the bucket contract is gone", func() {
		w := createWorld()
		backup := completeBackup(createBackup(w))
		Expect(k8sClient.Delete(ctx, w.bucket)).To(Succeed())

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		expectGone(backup)
		Expect(bucket.Deleted()).NotTo(ContainElement(backup.Status.ObjectKey))
		Eventually(func() []string {
			return eventReasons(w.namespace, backup.Name)
		}, timeout, interval).Should(ContainElement("ArtifactCleanupFailed"))
	})

	// The owner can outlive the backup, so the key stays readable there.
	It("records the key that stays on the controller owner too", func() {
		w := createWorld()
		owner := &v1.LogicalBackupRDBMS{
			ObjectMeta: metav1.ObjectMeta{Name: "owner-" + utilrand.String(6), Namespace: w.namespace},
			Spec:       v1.LogicalBackupRDBMSSpec{ClusterRef: v1.ClusterRef{Name: "my-cluster"}},
		}
		Expect(k8sClient.Create(ctx, owner)).To(Succeed())
		backup := completeBackup(createBackup(w, func(b *v1.DatabaseBackup) {
			Expect(controllerutil.SetControllerReference(owner, b, k8sClient.Scheme())).To(Succeed())
		}))
		Expect(k8sClient.Delete(ctx, w.bucket)).To(Succeed())

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		expectGone(backup)
		Eventually(func() []string {
			return eventNotes(w.namespace, owner.Name)
		}, timeout, interval).Should(ContainElement(SatisfyAll(
			ContainSubstring(backup.Status.ObjectKey), ContainSubstring("DatabaseBackup "+backup.Name),
		)))
	})

	It("leaves the object when the contract points at another location", func() {
		w := createWorld()
		backup := completeBackup(createBackup(w))
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.bucket), w.bucket)).To(Succeed())
			w.bucket.Spec.S3.BucketName = "another-bucket"
			g.Expect(k8sClient.Update(ctx, w.bucket)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		expectGone(backup)
		Expect(bucket.Deleted()).NotTo(ContainElement(backup.Status.ObjectKey))
		Expect(eventReasons(w.namespace, backup.Name)).To(ContainElement("ArtifactCleanupFailed"))
	})

	It("waits for the pods of the Job before it deletes the object", func() {
		w := createWorld()
		backup := createBackup(w)
		backup = expectState(backup, v1.DatabaseBackupRunning, v1.ReasonProgressing)
		pod := createPodOf(jobOf(backup), "uploading")

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), &v1.DatabaseBackup{})).To(Succeed())
			g.Expect(bucket.Deleted()).NotTo(ContainElement(backup.Status.ObjectKey))
		}, 2*time.Second, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
		expectGone(backup)
		Expect(bucket.Deleted()).To(ContainElement(backup.Status.ObjectKey))
		Expect(w.readers(Default)).To(BeEmpty(), "the deleted backup still reads the database")
	})

	It("removes the finalizer of a backup that never started", func() {
		w := createWorld()
		backup := createBackup(w, func(b *v1.DatabaseBackup) { b.Spec.StorageRef = "missing" })
		expectState(backup, v1.DatabaseBackupPending, v1.ReasonInvalidReference)

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		expectGone(backup)
	})

	It("holds a reader Lease of its database while it runs, and releases it when it completes", func() {
		w := createWorld()
		backup := createBackup(w)
		expectState(backup, v1.DatabaseBackupRunning, v1.ReasonProgressing)

		Expect(w.readers(Default)).To(Equal([]string{"DatabaseBackup " + w.namespace + "/" + backup.Name}))
		writers, err := storagewriter.Live(
			ctx, k8sClient, claimNamespace, w.claimKey(), clusterstorage.ClaimLeaseName(w.claimKey()), "", "a-cluster",
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(writers).To(BeEmpty(), "a CamundaCluster starts beside a backup")

		completeBackup(backup)
		Eventually(func(g Gomega) {
			g.Expect(w.readers(g)).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
	})

	It("registers no writer Lease", func() {
		w := createWorld()
		backup := createBackup(w)
		expectState(backup, v1.DatabaseBackupRunning, v1.ReasonProgressing)

		var leases coordinationv1.LeaseList
		Expect(k8sClient.List(ctx, &leases, client.InNamespace(claimNamespace), client.MatchingLabels{
			labels.StorageHolderUIDKey: string(backup.UID),
			labels.ComponentKey:        storagewriter.Component,
		})).To(Succeed())
		Expect(leases.Items).To(BeEmpty())
	})
})
