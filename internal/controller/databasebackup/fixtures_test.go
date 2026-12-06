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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	components "github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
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
// a DatabaseConfig with a backup user, a bucket with static credentials, and
// every Secret that they name.
type world struct {
	namespace string
	server    *v1.DatabaseServerConfig
	dbConfig  *v1.DatabaseConfig
	bucket    *v1.ObjectStorageConfig
}

func newNamespace() string {
	GinkgoHelper()
	name := "dbb-ns-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: name},
	})).To(Succeed())

	return name
}

// createWorld creates the contracts of a backup. Mutators shape the
// DatabaseConfig before it is created.
func createWorld(mutate ...func(*v1.DatabaseConfig)) *world {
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
	for _, m := range mutate {
		m(dbConfig)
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

// useWorkloadIdentity turns the bucket of the world to workload identity, so
// a deleted backup removes its dump through a cleanup Job.
func (w *world) useWorkloadIdentity() {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.bucket), w.bucket)).To(Succeed())
		w.bucket.Spec.S3.Auth = v1.S3StorageAuth{
			Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
			WorkloadIdentity: &v1.S3WorkloadIdentity{RoleARN: "arn:aws:iam::1:role/backup"},
		}
		g.Expect(k8sClient.Update(ctx, w.bucket)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// readers lists the reader Leases of the database of the world.
func (w *world) readers(g Gomega) []string {
	key := w.claimKey()
	readers, err := storagewriter.Readers(ctx, k8sClient, claimNamespace, key, clusterstorage.ClaimLeaseName(key), "")
	g.Expect(err).NotTo(HaveOccurred())

	return readers
}

// registerWriter stands in for a restore of the database of the world. It
// registers a writer Lease with no cluster, as a restore without a cluster
// does, and returns the writer.
func (w *world) registerWriter(name string) storagewriter.Writer {
	GinkgoHelper()
	writer := storagewriter.Writer{
		Kind:      "DatabaseRestore",
		Namespace: w.namespace,
		Name:      name,
		UID:       types.UID("uid-" + utilrand.String(8)),
		Contract: clusterstorage.DatabaseContract(
			types.NamespacedName{Namespace: w.namespace, Name: w.server.Name}, worldDatabase,
		),
	}
	key := w.claimKey()
	Expect(storagewriter.Register(
		ctx, k8sClient, k8sClient, claimNamespace, key, clusterstorage.ClaimLeaseName(key), writer,
	)).To(Succeed())

	return writer
}

// probeServer stands in for the DatabaseServerConfig controller. It publishes
// the probed version and a Ready condition observed at the current generation
// of the server.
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

// createBackup creates a DatabaseBackup of the world and removes it past its
// finalizer when the spec ends.
func createBackup(w *world, mutate ...func(*v1.DatabaseBackup)) *v1.DatabaseBackup {
	GinkgoHelper()
	backup := &v1.DatabaseBackup{
		ObjectMeta: metav1.ObjectMeta{Name: "backup-" + utilrand.String(6), Namespace: w.namespace},
		Spec: v1.DatabaseBackupSpec{
			DatabaseConfigRef: w.dbConfig.Name,
			StorageRef:        w.bucket.Name,
		},
	}
	for _, m := range mutate {
		m(backup)
	}

	Expect(k8sClient.Create(ctx, backup)).To(Succeed())
	// The controller removes the backup, so its reader Lease goes with it.
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, backup))).To(Succeed())
		expectGone(backup)
	})

	return backup
}

// expectState waits until backup reaches phase with a Ready condition of
// reason, and returns the last read.
func expectState(backup *v1.DatabaseBackup, phase v1.DatabaseBackupPhase, reason string) *v1.DatabaseBackup {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
		ready := meta.FindStatusCondition(backup.Status.Conditions, v1.ConditionReady)
		g.Expect(backup.Status.Phase).To(Equal(phase), "Ready: %+v", ready)
		g.Expect(ready).NotTo(BeNil())
		g.Expect(ready.Reason).To(Equal(reason), ready.Message)
	}, timeout, interval).Should(Succeed())

	return backup
}

// jobOf waits for the dump Job of backup and returns it.
func jobOf(backup *v1.DatabaseBackup) *batchv1.Job {
	GinkgoHelper()

	return jobNamed(backup.Namespace, components.JobName(backup))
}

func jobNamed(namespace, name string) *batchv1.Job {
	GinkgoHelper()
	var job batchv1.Job
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, &job)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	return &job
}

// markJob flips the Job to the given terminal condition. It stands in for
// the Job controller and a kubelet that ran the pod.
func markJob(job *batchv1.Job, kind batchv1.JobConditionType) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
		// The API server demands the full bookkeeping of a finished Job: the
		// precursor condition, the start time, and, for a completed one, the
		// completion time.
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

// completeBackup runs backup to Completed through its dump Job.
func completeBackup(backup *v1.DatabaseBackup) *v1.DatabaseBackup {
	GinkgoHelper()
	markJob(jobOf(backup), batchv1.JobComplete)

	return expectState(backup, v1.DatabaseBackupCompleted, v1.ReasonCompleted)
}

// createPodOf creates a pod of job, as the Job controller does, and removes
// it when the spec ends.
func createPodOf(job *batchv1.Job, suffix string) *corev1.Pod {
	GinkgoHelper()
	pod := envtest.PodOfJob(job, job.Name+"-"+suffix, corev1.Container{Name: "upload", Image: "cli"})
	Expect(k8sClient.Create(ctx, pod)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0)) })

	return pod
}

// expectGone waits until obj no longer exists.
func expectGone(obj client.Object) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), obj)
		g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "%v", err)
	}, timeout, interval).Should(Succeed())
}

// eventReasons lists the reasons of the events about the object named name in
// namespace.
func eventReasons(namespace, name string) []string {
	var list eventsv1.EventList
	Expect(k8sClient.List(ctx, &list, client.InNamespace(namespace))).To(Succeed())

	var reasons []string
	for i := range list.Items {
		if list.Items[i].Regarding.Name == name {
			reasons = append(reasons, list.Items[i].Reason)
		}
	}

	return reasons
}

// eventNotes lists the notes of the ArtifactCleanupFailed events about the
// object named name in namespace.
func eventNotes(namespace, name string) []string {
	var list eventsv1.EventList
	Expect(k8sClient.List(ctx, &list, client.InNamespace(namespace))).To(Succeed())

	var notes []string
	for i := range list.Items {
		if list.Items[i].Regarding.Name == name && list.Items[i].Reason == "ArtifactCleanupFailed" {
			notes = append(notes, list.Items[i].Note)
		}
	}

	return notes
}

func envValue(container corev1.Container, name string) string {
	for _, env := range container.Env {
		if env.Name == name {
			return env.Value
		}
	}

	return ""
}

func secretNameOfEnv(container corev1.Container, name string) string {
	for _, env := range container.Env {
		if env.Name == name && env.ValueFrom != nil && env.ValueFrom.SecretKeyRef != nil {
			return env.ValueFrom.SecretKeyRef.Name
		}
	}

	return ""
}
