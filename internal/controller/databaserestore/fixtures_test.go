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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	batchv1 "k8s.io/api/batch/v1"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	backupcomponents "github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaserestore"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/storagewriter"
	"github.com/konsole-is/camunda-operator/test/envtest"
)

// The address of the database of every world. The host is a Service of the
// namespace of the world, so no two worlds share a database or its Leases.
const (
	worldHost     = "postgres"
	worldPort     = int32(5432)
	worldDatabase = "keycloak"
)

// world is the set of contracts of one spec: a probed DatabaseServerConfig,
// a DatabaseConfig, a bucket with static credentials, and every Secret that
// they name.
type world struct {
	namespace string
	server    *v1.DatabaseServerConfig
	dbConfig  *v1.DatabaseConfig
	bucket    *v1.ObjectStorageConfig
}

func newNamespace() string {
	GinkgoHelper()
	name := "dbr-ns-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: name},
	})).To(Succeed())

	return name
}

func createWorld() *world {
	GinkgoHelper()
	namespace := newNamespace()
	suffix := utilrand.String(6)

	server := &v1.DatabaseServerConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "dbsc-" + suffix, Namespace: namespace},
		Spec: v1.DatabaseServerConfigSpec{
			Engine: v1.DatabaseEnginePostgres,
			Host:   worldHost,
			Port:   worldPort,
			AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name: "admin", UsernameKey: "username", PasswordKey: "password",
			},
		},
	}
	Expect(k8sClient.Create(ctx, server)).To(Succeed())
	probeServer(server, "17")

	for _, name := range []string{"backup-user", "app-user"} {
		Expect(k8sClient.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
			Data:       map[string][]byte{"username": []byte(name), "password": []byte("s3cr3t")},
		})).To(Succeed())
	}

	dbConfig := &v1.DatabaseConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "dbc-" + suffix, Namespace: namespace},
		Spec: v1.DatabaseConfigSpec{
			ServerRef:    server.Name,
			DatabaseName: worldDatabase,
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name: "app-user", UsernameKey: "username", PasswordKey: "password",
			},
			BackupCredentialsSecretRef: &v1.LocalCredentialsSecretRef{
				Name: "backup-user", UsernameKey: "username", PasswordKey: "password",
			},
		},
	}
	Expect(k8sClient.Create(ctx, dbConfig)).To(Succeed())

	bucket := &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "osc-" + suffix, Namespace: namespace},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3: &v1.S3Storage{
				BucketName: "camunda-backups",
				BasePath:   "plane",
				Endpoint:   "http://minio.minio.svc:9000",
				Auth: v1.S3StorageAuth{
					Type: v1.ObjectStorageAuthTypeCredentials,
					Credentials: &v1.S3Credentials{
						SecretRef: v1.S3CredentialsSecretRef{
							Name:           "minio-credentials",
							AccessKeyIDKey: "accessKeyId", SecretAccessKeyKey: "secretAccessKey",
						},
					},
				},
			},
		},
	}
	Expect(k8sClient.Create(ctx, bucket)).To(Succeed())
	Expect(k8sClient.Create(ctx, &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "minio-credentials", Namespace: namespace},
		Data: map[string][]byte{
			"accessKeyId": []byte("minio-root"), "secretAccessKey": []byte("minio-secret"),
		},
	})).To(Succeed())

	return &world{namespace: namespace, server: server, dbConfig: dbConfig, bucket: bucket}
}

// claimKey is the claim key of the database of the world.
func (w *world) claimKey() string {
	return clusterstorage.DatabaseClaimKey(w.namespace, worldHost, worldPort, worldDatabase)
}

// contract is the contract string of the database of the world.
func (w *world) contract() string {
	return clusterstorage.DatabaseContract(
		types.NamespacedName{Namespace: w.namespace, Name: w.server.Name}, worldDatabase,
	)
}

// registerWriter registers a writer Lease of kind on the database of the
// world, as a writer that this suite does not run.
func (w *world) registerWriter(kind, name string, cluster types.UID) storagewriter.Writer {
	GinkgoHelper()
	writer := storagewriter.Writer{
		Kind:       kind,
		Namespace:  w.namespace,
		Name:       name,
		UID:        types.UID("uid-" + utilrand.String(8)),
		ClusterUID: cluster,
		Contract:   w.contract(),
	}
	key := w.claimKey()
	Expect(storagewriter.Register(
		ctx, k8sClient, k8sClient, claimNamespace, key, clusterstorage.ClaimLeaseName(key), writer,
	)).To(Succeed())
	DeferCleanup(func() {
		Expect(storagewriter.Release(ctx, k8sClient, claimNamespace, key, writer)).To(Succeed())
	})

	return writer
}

// holdFor stands in for a LogicalRestoreRDBMS that holds the database of the
// world for its DatabaseRestore: it registers the writer Lease of owner and
// releases it when the spec ends.
func (w *world) holdFor(owner *v1.LogicalRestoreRDBMS) {
	GinkgoHelper()
	writer := storagewriter.Writer{
		Kind:      "LogicalRestoreRDBMS",
		Namespace: owner.Namespace,
		Name:      owner.Name,
		UID:       owner.UID,
		Contract:  w.contract(),
	}
	key := w.claimKey()
	Expect(storagewriter.Register(
		ctx, k8sClient, k8sClient, claimNamespace, key, clusterstorage.ClaimLeaseName(key), writer,
	)).To(Succeed())
	DeferCleanup(func() {
		Expect(storagewriter.Release(ctx, k8sClient, claimNamespace, key, writer)).To(Succeed())
	})
}

// probeServer stands in for the DatabaseServerConfig controller.
func probeServer(server *v1.DatabaseServerConfig, version string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), server)).To(Succeed())
		now := metav1.Now()
		server.Status.ServerVersion = version
		server.Status.ProbedAt = &now
		meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
			Type: v1.ConditionReady, Status: metav1.ConditionTrue, Reason: v1.ReasonHealthy,
			Message: "stand-in probe", ObservedGeneration: server.Generation,
		})
		g.Expect(k8sClient.Status().Update(ctx, server)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// createBackup creates a DatabaseBackup of the world. No backup controller
// runs in this suite, so the spec writes its status.
func createBackup(w *world, phase v1.DatabaseBackupPhase) *v1.DatabaseBackup {
	GinkgoHelper()
	backup := &v1.DatabaseBackup{
		ObjectMeta: metav1.ObjectMeta{Name: "backup-" + utilrand.String(6), Namespace: w.namespace},
		Spec: v1.DatabaseBackupSpec{
			DatabaseConfigRef: w.dbConfig.Name,
			StorageRef:        w.bucket.Name,
		},
	}
	Expect(k8sClient.Create(ctx, backup)).To(Succeed())
	setBackupPhase(w, backup, phase)

	return backup
}

// setBackupPhase writes the status that the backup controller writes for a
// backup of the world in phase.
func setBackupPhase(w *world, backup *v1.DatabaseBackup, phase v1.DatabaseBackupPhase) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
		backup.Status.Phase = phase
		backup.Status.ObjectKey = backupcomponents.ObjectKey("plane", w.namespace, w.dbConfig.Name, backup.UID)
		backup.Status.BucketRef = w.bucket.Name
		backup.Status.BucketLocation = w.bucket.Location()
		g.Expect(k8sClient.Status().Update(ctx, backup)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// createRestore creates a standalone restore of the world from backup and
// removes it past its finalizer when the spec ends.
func createRestore(w *world, backup *v1.DatabaseBackup, mutate ...func(*v1.DatabaseRestore)) *v1.DatabaseRestore {
	GinkgoHelper()
	restore := &v1.DatabaseRestore{
		ObjectMeta: metav1.ObjectMeta{Name: "restore-" + utilrand.String(6), Namespace: w.namespace},
		Spec: v1.DatabaseRestoreSpec{
			DatabaseConfigRef: w.dbConfig.Name,
		},
	}
	if backup != nil {
		restore.Spec.Source.BackupRef = &v1.LogicalBackupRef{Name: backup.Name}
	}
	for _, m := range mutate {
		m(restore)
	}

	Expect(k8sClient.Create(ctx, restore)).To(Succeed())
	// The controller removes the restore, so its writer Lease goes with it
	// and holds no database of a later spec.
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, restore))).To(Succeed())
		Eventually(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(restore), &v1.DatabaseRestore{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}, timeout, interval).Should(Succeed())
	})

	return restore
}

// expectState waits until restore reaches phase with a Ready condition of
// reason, and returns the last read.
func expectState(restore *v1.DatabaseRestore, phase v1.DatabaseRestorePhase, reason string) *v1.DatabaseRestore {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(restore), restore)).To(Succeed())
		ready := meta.FindStatusCondition(restore.Status.Conditions, v1.ConditionReady)
		g.Expect(restore.Status.Phase).To(Equal(phase), "Ready: %+v", ready)
		g.Expect(ready).NotTo(BeNil())
		g.Expect(ready.Reason).To(Equal(reason), ready.Message)
	}, timeout, interval).Should(Succeed())

	return restore
}

// expectStateNow reads restore once, for Eventually and Consistently.
func expectStateNow(g Gomega, restore *v1.DatabaseRestore) *v1.DatabaseRestore {
	var current v1.DatabaseRestore
	g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(restore), &current)).To(Succeed())

	return &current
}

// jobOf waits for the pg_restore Job of restore and returns it.
func jobOf(restore *v1.DatabaseRestore) *batchv1.Job {
	GinkgoHelper()
	var job batchv1.Job
	key := types.NamespacedName{Namespace: restore.Namespace, Name: components.JobName(restore)}
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, key, &job)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	return &job
}

// jobExists reports whether the pg_restore Job of restore exists.
func jobExists(g Gomega, restore *v1.DatabaseRestore) bool {
	err := k8sClient.Get(
		ctx, types.NamespacedName{
			Namespace: restore.Namespace, Name: components.JobName(restore),
		}, &batchv1.Job{},
	)
	g.Expect(client.IgnoreNotFound(err)).To(Succeed())

	return err == nil
}

// markJob flips the Job to the given terminal condition. It stands in for
// the Job controller and a kubelet that ran the pod.
func markJob(job *batchv1.Job, kind batchv1.JobConditionType) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
		now := metav1.Now()
		precursor := batchv1.JobSuccessCriteriaMet
		if kind == batchv1.JobFailed {
			precursor = batchv1.JobFailureTarget
		}
		job.Status.StartTime = &now
		job.Status.Conditions = append(
			job.Status.Conditions,
			batchv1.JobCondition{
				Type: precursor, Status: corev1.ConditionTrue, Reason: "Test", Message: "marked by the suite",
			},
			batchv1.JobCondition{
				Type: kind, Status: corev1.ConditionTrue, Reason: "Test", Message: "marked by the suite",
			},
		)
		if kind == batchv1.JobComplete {
			job.Status.Succeeded = 1
			job.Status.CompletionTime = &now
		}
		g.Expect(k8sClient.Status().Update(ctx, job)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// writerLeases lists the writer Leases of restore.
func writerLeases(g Gomega, restore *v1.DatabaseRestore) []coordinationv1.Lease {
	var leases coordinationv1.LeaseList
	g.Expect(k8sClient.List(ctx, &leases, client.InNamespace(claimNamespace), client.MatchingLabels{
		labels.StorageHolderUIDKey: string(restore.UID),
	})).To(Succeed())

	return leases.Items
}

// createPodOf creates a pod of job, as the Job controller does.
func createPodOf(job *batchv1.Job, suffix string) *corev1.Pod {
	GinkgoHelper()
	pod := envtest.PodOfJob(job, job.Name+"-"+suffix, corev1.Container{Name: "restore", Image: "postgres"})
	Expect(k8sClient.Create(ctx, pod)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0)) })

	return pod
}

func secretNameOfEnv(container corev1.Container, name string) string {
	for _, env := range container.Env {
		if env.Name == name && env.ValueFrom != nil && env.ValueFrom.SecretKeyRef != nil {
			return env.ValueFrom.SecretKeyRef.Name
		}
	}

	return ""
}

func envValue(container corev1.Container, name string) string {
	for _, env := range container.Env {
		if env.Name == name {
			return env.Value
		}
	}

	return ""
}
