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

package logicalbackuprdbms

import (
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaadmin"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/clusterclaim"
	camundacluster "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/components/databasebackup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
)

// world is the resolved fixture set of one spec. It holds a relational cluster
// with a published binding, its storage chain, and every Secret that the
// backup needs. Both credential Secrets live in the cluster namespace, so the
// backup reads them directly. The spec for Secrets that live elsewhere stands
// in the copies.
type world struct {
	namespace string
	cluster   *v1.CamundaCluster
	dbConfig  *v1.DatabaseConfig
	server    *v1.DatabaseServerConfig
	bucket    *v1.ObjectStorageConfig
}

func newNamespace() string {
	name := "lbr-ns-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: name},
	})).To(Succeed())

	return name
}

// createWorld builds a relational cluster whose management binding points at
// the fake management API, with the credential copies that the CamundaCluster
// controller makes. Mutators shape the cluster before it is created.
func createWorld(mutate ...func(*v1.CamundaCluster)) *world {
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
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, server) })

	// The probed version and the current Ready that the DatabaseServerConfig
	// controller publishes after it reaches the server.
	probeServer(server, "17", metav1.ConditionTrue, v1.ReasonHealthy)

	dbCredentials := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "backup-user", Namespace: namespace},
		Data:       map[string][]byte{"username": []byte("backup"), "password": []byte("s3cr3t")},
	}
	Expect(k8sClient.Create(ctx, dbCredentials)).To(Succeed())

	dbConfig := &v1.DatabaseConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "dbc-" + suffix, Namespace: namespace},
		Spec: v1.DatabaseConfigSpec{
			ServerRef:    server.Name,
			DatabaseName: worldDatabase,
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        "app-user",
				UsernameKey: "username", PasswordKey: "password",
			},
			BackupCredentialsSecretRef: &v1.LocalCredentialsSecretRef{
				Name:        dbCredentials.Name,
				UsernameKey: "username", PasswordKey: "password",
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
				BasePath:   "clusters",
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
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, bucket) })

	platform := newCamundaPlatformConfigBasic()
	Expect(k8sClient.Create(ctx, platform)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, platform) })

	cluster := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "cc-" + suffix, Namespace: namespace},
		Spec: v1.CamundaClusterSpec{
			Version:           "8.9.9",
			PlatformConfigRef: platform.Name,
			Storage:           &v1.ClusterStorage{Database: dbConfig.Name},
			BackupStorageRef:  bucket.Name,
		},
	}
	for _, m := range mutate {
		m(cluster)
	}
	Expect(k8sClient.Create(ctx, cluster)).To(Succeed())

	// The volume status, the binding, the converged Ready, and the Zeebe
	// workload with its config hash that the CamundaCluster controller
	// publishes and renders.
	cluster.Status.Volumes = []v1.VolumeStatus{
		{Name: "data-cc-0", Capacity: resource.MustParse("15Gi")},
	}
	Expect(k8sClient.Status().Update(ctx, cluster)).To(Succeed())
	renderZeebe(cluster, "hash-1", worldRDBMSURL)
	converge(cluster)

	// The bucket credentials live in the cluster namespace, so the backup
	// uses the source Secret directly. No copy is involved.
	bucketCredentials := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "minio-credentials", Namespace: namespace},
		Data: map[string][]byte{
			"accessKeyId": []byte("minio-root"), "secretAccessKey": []byte("minio-secret"),
		},
	}
	Expect(k8sClient.Create(ctx, bucketCredentials)).To(Succeed())

	return &world{
		namespace: namespace,
		cluster:   cluster,
		dbConfig:  dbConfig,
		server:    server,
		bucket:    bucket,
	}
}

// The address of the database of every world.
const (
	worldHost     = "postgres.databases.svc"
	worldPort     = int32(5432)
	worldDatabase = "camunda"
)

// worldRDBMSURL is the relational storage URL that the Zeebe of the world
// runs, rendered as the cluster controller renders it.
var worldRDBMSURL = camundacluster.RDBMSURL(worldHost, worldPort, worldDatabase)

// renderZeebe stands in for the rendering of the CamundaCluster controller.
// It creates the Zeebe StatefulSet. Its pod template carries the config hash
// of the configuration that Zeebe runs and the relational storage URL that
// Zeebe runs against. A change of the hash stands in for a rollout to another
// configuration, for example a swapped database. The URL says which database
// that is. It reports the rollout of the template as complete.
func renderZeebe(cluster *v1.CamundaCluster, hash, rdbmsURL string) {
	GinkgoHelper()
	startZeebeRollout(cluster, hash, rdbmsURL)
	finishZeebeRollout(cluster)
}

// startZeebeRollout writes the pod template of the Zeebe workload as
// renderZeebe does. The brokers still run the previous template until
// finishZeebeRollout.
func startZeebeRollout(cluster *v1.CamundaCluster, hash, rdbmsURL string) {
	GinkgoHelper()
	key := types.NamespacedName{
		Namespace: cluster.Namespace,
		Name:      camundacluster.WorkloadName(cluster, camundacluster.ComponentZeebe),
	}
	container := corev1.Container{
		Name: "zeebe", Image: "z",
		Env: append(zeebeBackupStoreEnv(cluster), camundaconfig.Var(camundaconfig.KeyRDBMSURL, rdbmsURL)),
	}
	Eventually(func(g Gomega) {
		var workload appsv1.StatefulSet
		err := k8sClient.Get(ctx, key, &workload)
		if apierrors.IsNotFound(err) {
			workload = appsv1.StatefulSet{
				ObjectMeta: metav1.ObjectMeta{
					Name:        key.Name,
					Namespace:   key.Namespace,
					Annotations: map[string]string{camundacluster.BrokerVersionAnnotation: "8.9.9"},
				},
				Spec: appsv1.StatefulSetSpec{
					Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": key.Name}},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels:      map[string]string{"app": key.Name},
							Annotations: map[string]string{camundacluster.ConfigHashAnnotation: hash},
						},
						Spec: corev1.PodSpec{Containers: []corev1.Container{container}},
					},
				},
			}
			g.Expect(k8sClient.Create(ctx, &workload)).To(Succeed())

			return
		}
		g.Expect(err).NotTo(HaveOccurred())
		workload.Spec.Template.Annotations[camundacluster.ConfigHashAnnotation] = hash
		workload.Spec.Template.Spec.Containers = []corev1.Container{container}
		g.Expect(k8sClient.Update(ctx, &workload)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// moveZeebeTo stamps version on the Zeebe workload of cluster and keeps
// its config hash, the way the CamundaCluster controller applies a version
// change.
func moveZeebeTo(cluster *v1.CamundaCluster, version string) {
	GinkgoHelper()
	key := types.NamespacedName{
		Namespace: cluster.Namespace,
		Name:      camundacluster.WorkloadName(cluster, camundacluster.ComponentZeebe),
	}
	Eventually(func(g Gomega) {
		var workload appsv1.StatefulSet
		g.Expect(k8sClient.Get(ctx, key, &workload)).To(Succeed())
		workload.Annotations[camundacluster.BrokerVersionAnnotation] = version
		g.Expect(k8sClient.Update(ctx, &workload)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// zeebeBackupStoreEnv returns the backup store environment that the
// CamundaCluster controller renders for the current backupStorageRef of
// cluster.
func zeebeBackupStoreEnv(cluster *v1.CamundaCluster) []corev1.EnvVar {
	GinkgoHelper()
	var current v1.CamundaCluster
	Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), &current)).To(Succeed())
	var bucket v1.ObjectStorageConfig
	key := types.NamespacedName{Namespace: current.Namespace, Name: current.Spec.BackupStorageRef}
	Expect(k8sClient.Get(ctx, key, &bucket)).To(Succeed())

	return camundacluster.BackupStoreEnv(&current, &bucket)
}

// finishZeebeRollout reports the current pod template of the Zeebe workload
// as rolled out to every broker, the way the StatefulSet controller does.
// The suite runs no StatefulSet controller.
func finishZeebeRollout(cluster *v1.CamundaCluster) {
	GinkgoHelper()
	key := types.NamespacedName{
		Namespace: cluster.Namespace,
		Name:      camundacluster.WorkloadName(cluster, camundacluster.ComponentZeebe),
	}
	Eventually(func(g Gomega) {
		var workload appsv1.StatefulSet
		g.Expect(k8sClient.Get(ctx, key, &workload)).To(Succeed())
		revision := fmt.Sprintf("rev-%d", workload.Generation)
		workload.Status = appsv1.StatefulSetStatus{
			ObservedGeneration: workload.Generation,
			Replicas:           *workload.Spec.Replicas,
			ReadyReplicas:      *workload.Spec.Replicas,
			UpdatedReplicas:    *workload.Spec.Replicas,
			CurrentRevision:    revision,
			UpdateRevision:     revision,
		}
		g.Expect(k8sClient.Status().Update(ctx, &workload)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// converge stands in for the CamundaCluster controller. It publishes the
// management binding and reports the cluster Ready for its current
// generation, with status.observedGeneration caught up. That is the state
// that a backup is admitted against.
func converge(cluster *v1.CamundaCluster) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), cluster)).To(Succeed())
		cluster.Status.Management = &v1.ManagementBinding{
			Endpoint:   managementAPI.URL(),
			Auth:       v1.ManagementAuth{Method: v1.ManagementAuthMethodNone},
			Version:    "8.9.9",
			Partitions: 3,
		}
		cluster.Status.ObservedGeneration = cluster.Generation
		meta.SetStatusCondition(&cluster.Status.Conditions, metav1.Condition{
			Type: v1.ConditionReady, Status: metav1.ConditionTrue, Reason: v1.ReasonHealthy,
			Message: "stand-in", ObservedGeneration: cluster.Generation,
		})
		g.Expect(k8sClient.Status().Update(ctx, cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// probeServer stands in for the DatabaseServerConfig controller. It publishes
// the probed version and a Ready condition observed at the current generation
// of the server.
func probeServer(
	server *v1.DatabaseServerConfig, version string, status metav1.ConditionStatus, reason string,
) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), server)).To(Succeed())
		now := metav1.Now()
		server.Status.ServerVersion = version
		server.Status.ProbedAt = &now
		meta.SetStatusCondition(&server.Status.Conditions, metav1.Condition{
			Type: v1.ConditionReady, Status: status, Reason: reason,
			Message: "stand-in probe", ObservedGeneration: server.Generation,
		})
		g.Expect(k8sClient.Status().Update(ctx, server)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

func createBackup(w *world, mutate ...func(*v1.LogicalBackupRDBMS)) *v1.LogicalBackupRDBMS {
	backup := &v1.LogicalBackupRDBMS{
		ObjectMeta: metav1.ObjectMeta{
			Name: "backup-" + utilrand.String(6), Namespace: w.namespace,
		},
		Spec: v1.LogicalBackupRDBMSSpec{
			ClusterRef: v1.ClusterRef{Name: w.cluster.Name},
		},
	}
	for _, m := range mutate {
		m(backup)
	}
	createAndDelete(backup)

	return backup
}

// createAndDelete creates backup and removes it past its finalizer when the spec ends.
func createAndDelete(backup *v1.LogicalBackupRDBMS) {
	GinkgoHelper()

	Expect(k8sClient.Create(ctx, backup)).To(Succeed())
	// The controller removes the backup and its DatabaseBackup, so the claim
	// on the cluster goes with them.
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, backup))).To(Succeed())
		expectGone(backup)
	})
}

// expectGone waits until obj no longer exists.
func expectGone(obj client.Object) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), obj)
		g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "%v", err)
	}, timeout, interval).Should(Succeed())
}

// childOf waits for the DatabaseBackup of backup and returns it.
func childOf(backup *v1.LogicalBackupRDBMS) *v1.DatabaseBackup {
	GinkgoHelper()
	var child v1.DatabaseBackup
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), &child)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	return &child
}

// expectNoChild requires that backup has no DatabaseBackup.
func expectNoChild(backup *v1.LogicalBackupRDBMS, why string) {
	GinkgoHelper()
	err := k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), &v1.DatabaseBackup{})
	Expect(apierrors.IsNotFound(err)).To(BeTrue(), why)
}

// expectNoClaimAndNoChild requires that a parked backup holds no claim on the
// cluster of the world for a while, and has no DatabaseBackup.
func expectNoClaimAndNoChild(w *world, backup *v1.LogicalBackupRDBMS) {
	GinkgoHelper()
	key := types.NamespacedName{Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name)}
	Consistently(func(g Gomega) {
		err := k8sClient.Get(ctx, key, &coordinationv1.Lease{})
		g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "the backup holds no claim on the cluster")
	}, "2s", interval).Should(Succeed())
	expectNoChild(backup, "no DatabaseBackup starts")
}

// childHold stands in for the finalizer of the DatabaseBackup controller,
// which removes the dump before the DatabaseBackup goes.
const childHold = "test.camunda.io/dump"

// holdChild keeps child in deletion until releaseChild.
func holdChild(child *v1.DatabaseBackup) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(child), child)).To(Succeed())
		controllerutil.AddFinalizer(child, childHold)
		g.Expect(k8sClient.Update(ctx, child)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// releaseChild lets child go.
func releaseChild(child *v1.DatabaseBackup) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(child), child)
		if apierrors.IsNotFound(err) {
			return
		}
		g.Expect(err).NotTo(HaveOccurred())
		controllerutil.RemoveFinalizer(child, childHold)
		g.Expect(k8sClient.Update(ctx, child)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// waitNotes lists the notes of the Normal WaitingForChild events about the
// object named name in namespace.
func waitNotes(namespace, name string) []string {
	GinkgoHelper()
	var list eventsv1.EventList
	Expect(k8sClient.List(ctx, &list, client.InNamespace(namespace))).To(Succeed())

	var notes []string
	for i := range list.Items {
		event := &list.Items[i]
		if event.Regarding.Name == name && event.Reason == "WaitingForChild" && event.Type == corev1.EventTypeNormal {
			notes = append(notes, list.Items[i].Note)
		}
	}

	return notes
}

// setChildStatus stands in for the DatabaseBackup controller, which this
// suite does not run. It writes the status of the DatabaseBackup of backup.
func setChildStatus(backup *v1.LogicalBackupRDBMS, mutate func(*v1.DatabaseBackup)) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		var child v1.DatabaseBackup
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), &child)).To(Succeed())
		mutate(&child)
		g.Expect(k8sClient.Status().Update(ctx, &child)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// stageChild writes the phase and a Ready condition of reason and message
// on the DatabaseBackup of backup.
func stageChild(backup *v1.LogicalBackupRDBMS, phase v1.DatabaseBackupPhase, reason, message string) {
	GinkgoHelper()
	setChildStatus(backup, func(child *v1.DatabaseBackup) {
		child.Status.Phase = phase
		meta.SetStatusCondition(&child.Status.Conditions, metav1.Condition{
			Type: v1.ConditionReady, Status: metav1.ConditionFalse, Reason: reason, Message: message,
		})
	})
}

// completeChild reports the DatabaseBackup of backup Completed, with the
// database and the bucket location of the world, as its controller does once
// the dump is in the bucket.
func completeChild(backup *v1.LogicalBackupRDBMS, w *world) {
	GinkgoHelper()
	completeChildAs(backup, w, func(*v1.DatabaseBackupStatus) {})
}

// completeChildAs is completeChild with a change to the recorded status.
func completeChildAs(backup *v1.LogicalBackupRDBMS, w *world, mutate func(*v1.DatabaseBackupStatus)) {
	GinkgoHelper()
	var bucket v1.ObjectStorageConfig
	Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.bucket), &bucket)).To(Succeed())
	setChildStatus(backup, func(child *v1.DatabaseBackup) {
		now := metav1.Now()
		child.Status.Phase = v1.DatabaseBackupCompleted
		child.Status.ObjectKey = databasebackup.ObjectKey(
			bucket.BasePath(), child.Namespace, child.Spec.DatabaseConfigRef, child.UID,
		)
		child.Status.BucketRef = bucket.Name
		child.Status.BucketLocation = bucket.Location()
		child.Status.Database = &v1.RecordedDatabase{
			Server: w.server.Name, Host: worldHost, Port: worldPort, Name: worldDatabase, ServerVersion: "17",
		}
		child.Status.CompletionTime = &now
		meta.SetStatusCondition(&child.Status.Conditions, metav1.Condition{
			Type: v1.ConditionReady, Status: metav1.ConditionTrue, Reason: v1.ReasonCompleted, Message: "done",
		})
		mutate(&child.Status)
	})
}

// failChild reports the DatabaseBackup of backup Failed with message.
func failChild(backup *v1.LogicalBackupRDBMS, message string) {
	GinkgoHelper()
	setChildStatus(backup, func(child *v1.DatabaseBackup) {
		now := metav1.Now()
		child.Status.Phase = v1.DatabaseBackupFailed
		child.Status.FailureMessage = message
		child.Status.CompletionTime = &now
		meta.SetStatusCondition(&child.Status.Conditions, metav1.Condition{
			Type: v1.ConditionReady, Status: metav1.ConditionFalse, Reason: v1.ReasonFailed, Message: message,
		})
	})
}

// childJob creates an unfinished Job with the UID label of child, as the
// DatabaseBackup controller labels its dump Job.
func childJob(child *v1.DatabaseBackup) *batchv1.Job {
	GinkgoHelper()
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name: child.Name + "-dump", Namespace: child.Namespace,
			Labels: map[string]string{databasebackup.BackupUIDLabel: string(child.UID)},
		},
		Spec: batchv1.JobSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
			RestartPolicy: corev1.RestartPolicyNever,
			Containers:    []corev1.Container{{Name: "dump", Image: "postgres:17"}},
		}}},
	}
	Expect(k8sClient.Create(ctx, job)).To(Succeed())

	return job
}

// failJob reports job Failed. The API server demands the precursor condition
// and the start time of a finished Job.
func failJob(job *batchv1.Job) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
		now := metav1.Now()
		job.Status.StartTime = &now
		job.Status.Conditions = []batchv1.JobCondition{
			{
				Type:    batchv1.JobFailureTarget,
				Status:  corev1.ConditionTrue,
				Reason:  "Test",
				Message: "marked by the suite",
			},
			{Type: batchv1.JobFailed, Status: corev1.ConditionTrue, Reason: "Test", Message: "marked by the suite"},
		}
		g.Expect(k8sClient.Status().Update(ctx, job)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

func readyCondition(backup *v1.LogicalBackupRDBMS) *metav1.Condition {
	return meta.FindStatusCondition(backup.Status.Conditions, v1.ConditionReady)
}

// expectPending asserts a backup parked at admission: the Pending phase, no
// identity allocated, and the given Ready reason.
func expectPending(backup *v1.LogicalBackupRDBMS, reason string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
		g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupPending))
		g.Expect(backup.Status.BackupID).To(BeZero())
		condition := readyCondition(backup)
		g.Expect(condition).NotTo(BeNil())
		g.Expect(condition.Reason).To(Equal(reason))
	}, timeout, interval).Should(Succeed())
}

// patchStatusUntilStable stands in for another writer of the status of the
// backup and makes the patch stick. The controller flushes the whole status
// that it staged from its last live read. On a write conflict, ocf applies
// that staged status again over a concurrent writer. This is by design, so a
// controller never loses its own state. As a result, a patch that lands while
// a reconcile is in flight is overwritten. The helper patches, waits one poll
// interval, and requires that the patch survived. Otherwise it patches again.
func patchStatusUntilStable(
	backup *v1.LogicalBackupRDBMS,
	mutate func(*v1.LogicalBackupRDBMS),
	stuck func(*v1.LogicalBackupRDBMS) bool,
) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
		if !stuck(backup) {
			mutate(backup)
			g.Expect(k8sClient.Status().Update(ctx, backup)).To(Succeed())
		}
		time.Sleep(2 * time.Second) // longer than the controller's poll interval
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
		g.Expect(stuck(backup)).To(BeTrue(), "the controller re-applied its own status over the patch")
	}, "40s", interval).Should(Succeed())
}

// unconvergeCluster bumps the generation of the cluster and publishes no new
// Ready for it, so admission parks every backup of the cluster.
func unconvergeCluster(w *world) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), w.cluster)).To(Succeed())
		if w.cluster.Spec.Backup == nil {
			w.cluster.Spec.Backup = &v1.ClusterBackupSpec{}
		}
		w.cluster.Spec.Backup.Dump = &v1.BackupDumpSpec{
			DumpPodSpec: v1.DumpPodSpec{PodLabels: map[string]string{"rollout": utilrand.String(4)}},
		}
		g.Expect(k8sClient.Update(ctx, w.cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// stageAdmitted hand-stages the state that a backup is in right after
// admission flushed its identity and before its Job exists. That is the gap
// that a crash or a slow requeue leaves. The state is pinned to the bucket as
// it is now.
func stageAdmitted(w *world, backup *v1.LogicalBackupRDBMS) {
	GinkgoHelper()
	Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.bucket), w.bucket)).To(Succeed())
	id := time.Now().UnixMilli()
	patchStatusUntilStable(
		backup, func(b *v1.LogicalBackupRDBMS) {
			b.Status.BackupID = id
			b.Status.Phase = v1.LogicalBackupRunning
			b.Status.Step = v1.StepDumping
			b.Status.BucketRef = w.bucket.Name
			b.Status.BucketGeneration = w.bucket.Generation
			b.Status.BucketLocation = w.bucket.Location()
			b.Status.WorkloadConfigHash = "hash-1"
			b.Status.Version = "8.9.9"
			b.Status.ClusterUID = w.cluster.UID
		}, func(b *v1.LogicalBackupRDBMS) bool { return b.Status.BackupID == id },
	)
}

// publishServiceAccount stands in for the CamundaCluster controller, which
// publishes the account its pods run under. An empty name is a cluster whose
// pods run under the default account of the namespace, which is what
// createWorld leaves behind.
func publishServiceAccount(cluster *v1.CamundaCluster, name string) {
	GinkgoHelper()
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cluster), cluster)).To(Succeed())
		cluster.Status.ServiceAccountName = name
		g.Expect(k8sClient.Status().Update(ctx, cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// gateState describes why a waiting backup did not start yet. It holds the
// own phase and Ready of the backup and the state of the sibling that it can
// wait on. It also names who holds the Lease of the cluster. It annotates the
// assertions of the serialization specs, so a failure explains itself.

// leaseHolder returns the exact identity that the claim Lease records in its
// holder annotations. For a Lease that another actor wrote, it returns the
// raw holderIdentity. When the Lease is absent, it returns "".
func leaseHolder(lease *coordinationv1.Lease) string {
	annotations := lease.GetAnnotations()
	kind, name, uid := annotations[clusterclaim.ClaimHolderKindAnnotation],
		annotations[clusterclaim.ClaimHolderNameAnnotation],
		annotations[clusterclaim.ClaimHolderUIDAnnotation]
	if kind != "" && name != "" && uid != "" {
		return clusterclaim.Claimant{Kind: kind, Name: name, UID: types.UID(uid)}.String()
	}
	if lease.Spec.HolderIdentity == nil {
		return ""
	}

	return *lease.Spec.HolderIdentity
}

// staleLease writes the claim Lease of the cluster in the shape that a backup
// of this kind leaves behind when it no longer exists. That shape is a bounded
// holderIdentity plus the exact identity in the holder annotations.
func staleLease(w *world, holder clusterclaim.Claimant) *coordinationv1.Lease {
	identity := holder.HolderIdentity()

	return &coordinationv1.Lease{
		ObjectMeta: metav1.ObjectMeta{
			Name: clusterclaim.ClaimLeaseName(w.cluster.Name), Namespace: w.namespace,
			Annotations: map[string]string{
				clusterclaim.ClaimHolderKindAnnotation: holder.Kind,
				clusterclaim.ClaimHolderNameAnnotation: holder.Name,
				clusterclaim.ClaimHolderUIDAnnotation:  string(holder.UID),
			},
		},
		Spec: coordinationv1.LeaseSpec{HolderIdentity: &identity},
	}
}

func gateState(w *world, sibling, waiting *v1.LogicalBackupRDBMS) string {
	var latestSibling, latestWaiting v1.LogicalBackupRDBMS
	_ = k8sClient.Get(ctx, client.ObjectKeyFromObject(sibling), &latestSibling)
	_ = k8sClient.Get(ctx, client.ObjectKeyFromObject(waiting), &latestWaiting)
	describe := func(b *v1.LogicalBackupRDBMS) string {
		reason, message := "-", "-"
		if cond := readyCondition(b); cond != nil {
			reason, message = cond.Reason, cond.Message
		}

		return fmt.Sprintf(
			"%s: phase=%s backupId=%d Ready=%s (%s)",
			b.Name,
			b.Status.Phase,
			b.Status.BackupID,
			reason,
			message,
		)
	}
	holder := "<no Lease>"
	var lease coordinationv1.Lease
	if err := k8sClient.Get(
		ctx, types.NamespacedName{
			Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name),
		}, &lease,
	); err == nil {
		holder = leaseHolder(&lease)
	}

	return fmt.Sprintf(
		"waiting %s | sibling %s | Lease holder %s", describe(&latestWaiting), describe(&latestSibling), holder,
	)
}

var _ = Describe("LogicalBackupRDBMS controller", func() {
	It("dumps, requests the Zeebe backup, and completes", func() {
		w := createWorld()
		backup := createBackup(w)

		By("allocating the identity and starting the dump")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.BackupID).NotTo(BeZero())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(backup.Status.Step).To(Equal(v1.StepDumping))
		}, timeout, interval).Should(Succeed())

		By("recording the effective restore size of the brokers, rounded up")
		Expect(backup.Status.StorageSizes.Zeebe).NotTo(BeNil())
		Expect(backup.Status.StorageSizes.Zeebe.String()).To(Equal("20Gi"))

		By("pinning the bucket the backup writes through")
		Expect(backup.Status.BucketRef).To(Equal(w.bucket.Name))

		// A restore reads the Camunda version here. The management binding of
		// the cluster is unset while a restore runs, because the restore runs
		// against a suspended cluster.
		By("recording the Camunda version the backup was taken with")
		Expect(backup.Status.Version).To(Equal("8.9.9"))

		// The cluster renders no account on a bucket with static credentials,
		// so its pods run under the default account of the namespace. The
		// dump runs there too.
		By("creating the DatabaseBackup of the database and the pinned bucket, under the account of the cluster")
		child := childOf(backup)
		Expect(child.Spec.DatabaseConfigRef).To(Equal(w.dbConfig.Name))
		Expect(child.Spec.StorageRef).To(Equal(w.bucket.Name))
		Expect(child.Spec.ServiceAccountName).To(BeEmpty())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.DatabaseBackup).To(Equal(child.Name))
		}, timeout, interval).Should(Succeed())

		By("moving to the Zeebe backup with the key of the dump once the DatabaseBackup completes")
		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Step).To(Equal(v1.StepZeebeBackup))
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		Expect(backup.Status.ObjectKey).To(Equal(databasebackup.ObjectKey(
			w.bucket.BasePath(), w.namespace, w.dbConfig.Name, childOf(backup).UID,
		)))

		By("recording the id the cluster generated and never re-requesting it")
		id := *backup.Status.ZeebeBackupID
		Consistently(func(g Gomega) {
			g.Expect(managementAPI.RuntimeStarts(id)).To(Equal(1))
		}, "2s", interval).Should(Succeed())

		By("completing once the cluster reports the backup done")
		managementAPI.SetRuntimeState(id, string(camundaadmin.StateCompleted), "")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupCompleted))
			g.Expect(backup.Status.CompletionTime).NotTo(BeNil())
			condition := readyCondition(backup)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Status).To(Equal(metav1.ConditionTrue))
			g.Expect(condition.Reason).To(Equal(v1.ReasonCompleted))
		}, timeout, interval).Should(Succeed())
	})

	It("fails with the failure message of a failed child", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		failChild(backup, "the dump Job failed: BackoffLimitExceeded")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			condition := readyCondition(backup)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal(v1.ReasonFailed))
			g.Expect(condition.Message).To(Equal(
				"the DatabaseBackup " + backup.Name + " failed: the dump Job failed: BackoffLimitExceeded",
			))
		}, timeout, interval).Should(Succeed())
	})

	// The comparison of the dump needs the cluster. A failed child does not
	// wait for it.
	It("fails at once with the failure message of a failed child that recorded its database, "+
		"also when the cluster is gone", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)
		Expect(k8sClient.Delete(ctx, w.cluster)).To(Succeed())

		setChildStatus(backup, func(child *v1.DatabaseBackup) {
			child.Status.Phase = v1.DatabaseBackupFailed
			child.Status.FailureMessage = "the dump Job failed: BackoffLimitExceeded"
			child.Status.Database = &v1.RecordedDatabase{
				Server: w.server.Name, Host: worldHost, Port: worldPort, Name: worldDatabase, ServerVersion: "17",
			}
		})
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(Equal(
				"the DatabaseBackup " + backup.Name + " failed: the dump Job failed: BackoffLimitExceeded",
			))
		}, timeout, interval).Should(Succeed())
	})

	It("fails and deletes a completed child that does not record its database", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		completeChildAs(backup, w, func(status *v1.DatabaseBackupStatus) { status.Database = nil })
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("does not record its database"))
		}, timeout, interval).Should(Succeed())
		Expect(backup.Status.ZeebeBackupID).To(BeNil(), "no Zeebe backup is requested")
		expectGone(&v1.DatabaseBackup{ObjectMeta: metav1.ObjectMeta{Name: backup.Name, Namespace: w.namespace}})
	})

	It("creates a DatabaseBackup with its own name, a controller owner reference, the owner and cluster labels, "+
		"and no schedule label", func() {
		w := createWorld()
		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) {
			b.Labels = map[string]string{labels.BackupScheduleKey: "nightly"}
		})

		child := childOf(backup)
		Expect(child.Name).To(Equal(backup.Name))
		Expect(metav1.IsControlledBy(child, backup)).To(BeTrue())
		Expect(child.Labels).To(HaveKeyWithValue(labels.LogicalBackupRDBMSKey, backup.Name))
		Expect(child.Labels).To(HaveKeyWithValue(labels.ClusterKey, w.cluster.Name))
		Expect(child.Labels).NotTo(HaveKey(labels.BackupScheduleKey))
	})

	// A person can create a DatabaseBackup under the name that a later
	// backup takes. Its dump is not this backup's dump.
	It("fails at once when a DatabaseBackup of that name has another controller, also while another backup "+
		"holds the cluster", func() {
		w := createWorld()
		holder := createBackup(w)
		childOf(holder)
		stageChild(holder, v1.DatabaseBackupRunning, v1.ReasonProgressing, "the dump Job runs")
		leaseKey := types.NamespacedName{Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name)}
		var lease coordinationv1.Lease
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, leaseKey, &lease)).To(Succeed())
			g.Expect(leaseHolder(&lease)).To(Equal(claimant(holder).String()))
		}, timeout, interval).Should(Succeed())

		name := "backup-" + utilrand.String(6)
		stranger := &v1.DatabaseBackup{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: w.namespace},
			Spec:       v1.DatabaseBackupSpec{DatabaseConfigRef: w.dbConfig.Name, StorageRef: w.bucket.Name},
		}
		Expect(k8sClient.Create(ctx, stranger)).To(Succeed())

		backup := createBackup(w, func(b *v1.LogicalBackupRDBMS) { b.Name = name })

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("DatabaseBackup " + w.namespace + "/" + name))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("does not control it"))
		}, timeout, interval).Should(Succeed())
		Expect(backup.Status.FirstFailedAt).To(BeNil(), "the failure comes at once, not after the grace")
		Expect(k8sClient.Get(ctx, leaseKey, &lease)).To(Succeed())
		Expect(leaseHolder(&lease)).To(Equal(claimant(holder).String()))
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(stranger), stranger)).To(Succeed())
		Expect(stranger.OwnerReferences).To(BeEmpty(), "the stranger is never adopted")

		By("leaving the stranger in place when the backup is deleted")
		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())
		expectGone(backup)
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(stranger), stranger)).To(Succeed())
	})

	It("mirrors Progressing with the message of the child", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		stageChild(backup, v1.DatabaseBackupRunning, v1.ReasonProgressing, "the dump Job runs")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			condition := readyCondition(backup)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal(v1.ReasonProgressing))
			g.Expect(condition.Message).To(Equal("the dump Job runs"))
		}, timeout, interval).Should(Succeed())
	})

	// A waiting child that already created its Job can still start a dump
	// that nothing pairs with a Zeebe backup.
	It("mirrors a waiting reason with the name of the child, then fails after the grace and deletes the child, "+
		"also one with a Job", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		stageChild(backup, v1.DatabaseBackupPending, v1.ReasonMissingSecret, "no backup user")
		setChildStatus(backup, func(child *v1.DatabaseBackup) { child.Status.JobName = backup.Name + "-dump" })
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(backup.Status.FirstFailedAt).NotTo(BeNil())
			condition := readyCondition(backup)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal(v1.ReasonMissingSecret))
			g.Expect(condition.Message).To(Equal("DatabaseBackup " + backup.Name + ": no backup user"))
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("no backup user"))
		}, "20s", interval).Should(Succeed())
		expectGone(&v1.DatabaseBackup{ObjectMeta: metav1.ObjectMeta{Name: backup.Name, Namespace: w.namespace}})
	})

	// A child that no controller picks up holds the cluster as long as a
	// child that waits.
	It("fails after the grace and deletes a child that never reports", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(backup.Status.FirstFailedAt).NotTo(BeNil(), "the clock runs for a child that reports nothing")
			condition := readyCondition(backup)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal(v1.ReasonProgressing))
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("has not started"))
		}, "20s", interval).Should(Succeed())
		expectGone(&v1.DatabaseBackup{ObjectMeta: metav1.ObjectMeta{Name: backup.Name, Namespace: w.namespace}})
	})

	// A running child bounds its own waits, for example a pod that cannot
	// start.
	It("mirrors the waiting reason of a running child without a clock of its own", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		stageChild(backup, v1.DatabaseBackupRunning, v1.ReasonInvalidReference, "the pod cannot start")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			condition := readyCondition(backup)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal(v1.ReasonInvalidReference))
			g.Expect(condition.Message).To(Equal("DatabaseBackup " + backup.Name + ": the pod cannot start"))
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(backup.Status.FirstFailedAt).To(BeNil())
		}, "3s", interval).Should(Succeed())
	})

	It("fails when the child disappears", func() {
		w := createWorld()
		backup := createBackup(w)
		child := childOf(backup)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.DatabaseBackup).To(Equal(child.Name))
		}, timeout, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, child)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(Equal(
				"the DatabaseBackup " + child.Name + " disappeared before it completed",
			))
		}, timeout, interval).Should(Succeed())
	})

	// The child resolves the DatabaseConfig again, and it can name another
	// database than the one that Zeebe runs by then.
	It("fails before the Zeebe request when the child recorded another database than Zeebe runs", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		completeChildAs(backup, w, func(status *v1.DatabaseBackupStatus) { status.Database.Name = "camunda-next" })
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("camunda-next"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring(worldRDBMSURL))
		}, timeout, interval).Should(Succeed())
		Expect(backup.Status.ZeebeBackupID).To(BeNil(), "no Zeebe backup is requested")
		expectGone(&v1.DatabaseBackup{ObjectMeta: metav1.ObjectMeta{Name: backup.Name, Namespace: w.namespace}})
	})

	// The child records the database when it starts, so the backup ends a
	// dump of the wrong database before it completes.
	It("fails and deletes a running child that dumps another database than Zeebe runs", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		setChildStatus(backup, func(child *v1.DatabaseBackup) {
			child.Status.Phase = v1.DatabaseBackupRunning
			child.Status.Database = &v1.RecordedDatabase{
				Server: w.server.Name, Host: worldHost, Port: worldPort, Name: "camunda-next", ServerVersion: "17",
			}
		})
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("camunda-next"))
			g.Expect(backup.Status.FailureMessage).NotTo(
				ContainSubstring("did not recover"), "the failure comes at once, not after the grace",
			)
		}, timeout, interval).Should(Succeed())
		expectGone(&v1.DatabaseBackup{ObjectMeta: metav1.ObjectMeta{Name: backup.Name, Namespace: w.namespace}})
	})

	It("fails before the Zeebe request when the child wrote to another bucket location", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		completeChildAs(backup, w, func(status *v1.DatabaseBackupStatus) {
			status.BucketLocation = "s3://elsewhere/plane@http://minio.minio.svc:9000"
		})
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("s3://elsewhere"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring(backup.Status.BucketLocation))
		}, timeout, interval).Should(Succeed())
		Expect(backup.Status.ZeebeBackupID).To(BeNil(), "no Zeebe backup is requested")
	})

	It("deletes the child and keeps the finalizer until the child is gone, with one event that names it", func() {
		w := createWorld()
		backup := createBackup(w)
		child := childOf(backup)
		holdChild(child)

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(child), child)).To(Succeed())
			g.Expect(child.DeletionTimestamp).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
		}, "3s", interval).Should(Succeed())

		By("saying once why the deletion waits, however long it waits")
		Eventually(func() []string {
			return waitNotes(w.namespace, backup.Name)
		}, timeout, interval).Should(ConsistOf(SatisfyAll(
			ContainSubstring("DatabaseBackup "+child.Name), ContainSubstring("waits"),
		)))
		Consistently(func() []string {
			return waitNotes(w.namespace, backup.Name)
		}, "2s", interval).Should(HaveLen(1))

		By("releasing once the DatabaseBackup is gone")
		releaseChild(child)
		expectGone(backup)
		expectGone(child)
	})

	// The DatabaseBackup removes the dump without the cluster, so the backup
	// no longer needs it to go.
	It("deletes the child and goes when the cluster is gone", func() {
		w := createWorld()
		backup := createBackup(w)
		child := childOf(backup)
		completeChild(backup, w)

		Expect(k8sClient.Delete(ctx, w.cluster)).To(Succeed())
		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())

		expectGone(backup)
		expectGone(child)
	})

	// A child in deletion removes its dump.
	It("fails when the child is in deletion before it completed", func() {
		w := createWorld()
		backup := createBackup(w)
		child := childOf(backup)
		holdChild(child)

		Expect(k8sClient.Delete(ctx, child)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(Equal(
				"the DatabaseBackup " + child.Name + " was deleted before the backup completed",
			))
		}, timeout, interval).Should(Succeed())
		releaseChild(child)
	})

	// A Completed backup promises a dump to a restore.
	It("fails instead of completing when the child was deleted while the Zeebe backup ran", func() {
		w := createWorld()
		backup := createBackup(w)
		child := childOf(backup)
		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		holdChild(child)
		Expect(k8sClient.Delete(ctx, child)).To(Succeed())
		managementAPI.SetRuntimeState(*backup.Status.ZeebeBackupID, string(camundaadmin.StateCompleted), "")

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).
				To(ContainSubstring("DatabaseBackup " + w.namespace + "/" + child.Name))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("in deletion"))
		}, timeout, interval).Should(Succeed())
		releaseChild(child)
	})

	It("reports InvalidReference for a missing cluster", func() {
		namespace := newNamespace()
		backup := &v1.LogicalBackupRDBMS{
			ObjectMeta: metav1.ObjectMeta{Name: "backup-" + utilrand.String(6), Namespace: namespace},
			Spec:       v1.LogicalBackupRDBMSSpec{ClusterRef: v1.ClusterRef{Name: "nowhere"}},
		}
		createAndDelete(backup)

		expectPending(backup, v1.ReasonInvalidReference)
	})

	It("waits with ClusterSuspended while the cluster is suspended", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(
				k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), w.cluster),
			).To(Succeed())
			w.cluster.Spec.Suspend = true
			g.Expect(k8sClient.Update(ctx, w.cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonClusterSuspended)
	})

	It("rejects a cluster on the wrong storage type", func() {
		w := createWorld(func(c *v1.CamundaCluster) {
			c.Spec.Storage = &v1.ClusterStorage{Search: "es"}
		})
		search := &v1.SearchConfig{
			ObjectMeta: metav1.ObjectMeta{Name: "es", Namespace: w.namespace},
			Spec: v1.SearchConfigSpec{
				Engine:   v1.SearchEngineElasticsearch,
				Endpoint: "https://es." + w.namespace + ".svc:9200",
				CredentialsSecretRef: v1.LocalCredentialsSecretRef{
					Name:        "es",
					UsernameKey: "username", PasswordKey: "password",
				},
			},
		}
		Expect(k8sClient.Create(ctx, search)).To(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonStorageTypeMismatch)
	})

	It("serializes backups of one cluster and lets the waiter start afterwards", func() {
		w := createWorld()
		first := createBackup(w)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(first), first)).To(Succeed())
			g.Expect(first.Status.Phase).To(Equal(v1.LogicalBackupRunning))
		}, timeout, interval).Should(Succeed())

		second := createBackup(w)
		expectPending(second, v1.ReasonBackupInProgress)
		// The in-kind pre-filter names the started sibling. The same backup
		// holds the Lease behind it.
		Expect(readyCondition(second).Message).To(ContainSubstring(first.Name))
		leaseKey := types.NamespacedName{
			Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name),
		}
		var lease coordinationv1.Lease
		Expect(k8sClient.Get(ctx, leaseKey, &lease)).To(Succeed())
		Expect(leaseHolder(&lease)).To(Equal(claimant(first).String()))

		By("finishing the first backup")
		completeChild(first, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(first), first)).To(Succeed())
			g.Expect(first.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		managementAPI.SetRuntimeState(
			*first.Status.ZeebeBackupID, string(camundaadmin.StateCompleted), "",
		)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(first), first)).To(Succeed())
			g.Expect(first.Status.Phase).To(Equal(v1.LogicalBackupCompleted))
		}, timeout, interval).Should(Succeed())

		By("letting the waiting backup claim and start, so a done backup never deadlocks the queue")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(second), second)).To(Succeed())
			g.Expect(second.Status.BackupID).NotTo(BeZero())
			g.Expect(second.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(k8sClient.Get(ctx, leaseKey, &lease)).To(Succeed())
			g.Expect(leaseHolder(&lease)).To(Equal(claimant(second).String()))
		}, timeout, interval).Should(Succeed())
	})

	It("releases the Lease once the holder is terminal", func() {
		w := createWorld()
		backup := createBackup(w)
		leaseKey := types.NamespacedName{
			Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name),
		}
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, leaseKey, &coordinationv1.Lease{})).To(Succeed())
		}, timeout, interval).Should(Succeed())

		failChild(backup, "the dump Job failed")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(k8sClient.Get(ctx, leaseKey, &coordinationv1.Lease{})).NotTo(Succeed())
		}, timeout, interval).Should(Succeed())
	})

	// The DatabaseBackup reports Failed before it stops its dump Job, and
	// that Job can start a pod after the backup failed.
	It("keeps the Lease after it failed until the dump Job of its child ends", func() {
		w := createWorld()
		backup := createBackup(w)
		job := childJob(childOf(backup))
		failChild(backup, "the dump Job failed: DeadlineExceeded")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(readyCondition(backup).Message).To(Equal(
				"the DatabaseBackup " + backup.Name + " failed: the dump Job failed: DeadlineExceeded. " +
					"The backup keeps the cluster until DatabaseBackup " + backup.Name + " has stopped",
			))
		}, timeout, interval).Should(Succeed())

		By("holding a second backup while the Job runs")
		second := createBackup(w)
		leaseKey := types.NamespacedName{Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name)}
		Consistently(func(g Gomega) {
			var lease coordinationv1.Lease
			g.Expect(k8sClient.Get(ctx, leaseKey, &lease)).To(Succeed())
			g.Expect(leaseHolder(&lease)).To(Equal(claimant(backup).String()))
		}, "2s", interval).Should(Succeed())
		expectPending(second, v1.ReasonBackupInProgress)

		By("letting the second backup start once the Job ended")
		failJob(job)
		Eventually(func(g Gomega) {
			var lease coordinationv1.Lease
			g.Expect(k8sClient.Get(ctx, leaseKey, &lease)).To(Succeed())
			g.Expect(leaseHolder(&lease)).To(Equal(claimant(second).String()))
		}, timeout, interval).Should(Succeed())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
		Expect(backup.Annotations).NotTo(HaveKey(clusterclaim.KeepClaimAnnotation))
		Expect(readyCondition(backup).Message).NotTo(ContainSubstring("keeps the cluster"))
	})

	// The claim on a cluster is a Lease. A foreign holder blocks. A foreign
	// holder is anything that this operator did not write, or the other
	// backup kind. A foreign identity is never taken over.
	It("waits behind a foreign Lease and never takes it over", func() {
		w := createWorld()
		holder := "someone-else"
		lease := &coordinationv1.Lease{
			ObjectMeta: metav1.ObjectMeta{
				Name: clusterclaim.ClaimLeaseName(w.cluster.Name), Namespace: w.namespace,
			},
			Spec: coordinationv1.LeaseSpec{HolderIdentity: &holder},
		}
		Expect(k8sClient.Create(ctx, lease)).To(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonBackupInProgress)
		Expect(readyCondition(backup).Message).To(ContainSubstring("someone-else"))
		Consistently(func(g Gomega) {
			var current coordinationv1.Lease
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(lease), &current)).To(Succeed())
			g.Expect(*current.Spec.HolderIdentity).To(Equal("someone-else"))
		}, "2s", interval).Should(Succeed())
	})

	// A holder that is gone no longer needs the claim. The claim is taken
	// over, so a crash between the claim and the release never blocks the
	// cluster.
	It("takes over the Lease of a holder that no longer exists", func() {
		w := createWorld()
		lease := staleLease(w, clusterclaim.Claimant{
			Kind: "LogicalBackupRDBMS", Name: "ghost", UID: "00000000-0000-0000-0000-000000000000",
		})
		Expect(k8sClient.Create(ctx, lease)).To(Succeed())

		backup := createBackup(w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			var current coordinationv1.Lease
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(lease), &current)).To(Succeed())
			g.Expect(leaseHolder(&current)).To(Equal(claimant(backup).String()))
		}, timeout, interval).Should(Succeed())
	})

	It("releases the Lease when a running holder is deleted", func() {
		w := createWorld()
		backup := createBackup(w)
		leaseKey := types.NamespacedName{
			Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name),
		}
		Eventually(func(g Gomega) {
			var current coordinationv1.Lease
			g.Expect(k8sClient.Get(ctx, leaseKey, &current)).To(Succeed())
			g.Expect(leaseHolder(&current)).To(Equal(claimant(backup).String()))
		}, timeout, interval).Should(Succeed())

		Expect(k8sClient.Delete(ctx, backup)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, leaseKey, &coordinationv1.Lease{})).NotTo(Succeed())
		}, timeout, interval).Should(Succeed())
	})

	// The pod template changes before the first broker restarts. A hash read
	// from the template alone can name a configuration that no broker runs.
	It("waits for the brokers to roll out the Zeebe template before it pins its hash", func() {
		w := createWorld()
		startZeebeRollout(w.cluster, "hash-2", worldRDBMSURL)

		backup := createBackup(w)
		expectPending(backup, v1.ReasonProgressing)
		Expect(readyCondition(backup).Message).To(ContainSubstring("has not rolled out"))

		By("starting once every broker runs the template, and pinning its hash")
		finishZeebeRollout(w.cluster)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(backup.Status.WorkloadConfigHash).To(Equal("hash-2"))
		}, timeout, interval).Should(Succeed())
	})

	// A retarget of the ObjectStorageConfig moves the bucket without a change
	// of the cluster generation. Until the cluster renders it, Zeebe still
	// writes its backups to the old bucket.
	It("waits while Zeebe still runs the previous backup store, then pins the new one", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.bucket), w.bucket)).To(Succeed())
			w.bucket.Spec.S3.BucketName = "camunda-backups-2"
			g.Expect(k8sClient.Update(ctx, w.bucket)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonProgressing)
		Expect(readyCondition(backup).Message).To(ContainSubstring("backup store"))

		By("starting once Zeebe runs the new backup store")
		renderZeebe(w.cluster, "hash-2", worldRDBMSURL)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(backup.Status.WorkloadConfigHash).To(Equal("hash-2"))
			g.Expect(backup.Status.BucketLocation).To(ContainSubstring("camunda-backups-2"))
		}, timeout, interval).Should(Succeed())
	})

	// The claim comes before the last checks of admission and before the id
	// flush. A park after the claim, or a re-entry after a failed flush that
	// parks, must not keep the Lease. A held Lease with no id blocks every
	// sibling for as long as the park lasts.
	It("releases the Lease when the backup parks after the claim", func() {
		w := createWorld()
		renderZeebe(w.cluster, "", worldRDBMSURL)
		backup := createBackup(w)
		leaseKey := types.NamespacedName{
			Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name),
		}

		expectPending(backup, v1.ReasonProgressing)
		Expect(readyCondition(backup).Message).To(ContainSubstring("no config hash yet"))
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, leaseKey, &coordinationv1.Lease{})).NotTo(Succeed())
		}, timeout, interval).Should(Succeed())

		By("claiming and starting once the workload carries its hash")
		renderZeebe(w.cluster, "hash-1", worldRDBMSURL)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			var current coordinationv1.Lease
			g.Expect(k8sClient.Get(ctx, leaseKey, &current)).To(Succeed())
			g.Expect(leaseHolder(&current)).To(Equal(claimant(backup).String()))
		}, timeout, interval).Should(Succeed())
	})

	// The id is allocated after the highest one that a visible sibling holds.
	// So a clock that stepped backwards cannot reuse an id and overwrite its
	// dump.
	It("allocates the backup id after the highest sibling id", func() {
		w := createWorld()
		first := createBackup(w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(first), first)).To(Succeed())
			g.Expect(first.Status.BackupID).NotTo(BeZero())
		}, timeout, interval).Should(Succeed())

		By("letting the first backup finish through the controller, so it is quiescent")
		failChild(first, "the dump Job failed")
		leaseKey := types.NamespacedName{
			Namespace: w.namespace, Name: clusterclaim.ClaimLeaseName(w.cluster.Name),
		}
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(first), first)).To(Succeed())
			g.Expect(first.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(k8sClient.Get(ctx, leaseKey, &coordinationv1.Lease{})).NotTo(Succeed())
		}, timeout, interval).Should(Succeed())

		By("standing in for a sibling that holds an id a year ahead")
		ahead := time.Now().Add(365 * 24 * time.Hour).UnixMilli()
		patchStatusUntilStable(
			first,
			func(b *v1.LogicalBackupRDBMS) { b.Status.BackupID = ahead },
			func(b *v1.LogicalBackupRDBMS) bool { return b.Status.BackupID == ahead },
		)

		second := createBackup(w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(second), second)).To(Succeed())
			g.Expect(second.Status.BackupID).To(Equal(ahead+1), gateState(w, first, second))
		}, timeout, interval).Should(Succeed())
	})

	// A message that the management API reports is bounded before it reaches
	// the free-form status field, so an oversized one cannot make the status
	// unwritable.
	It("bounds an oversized management failure reason in status", func() {
		w := createWorld()
		backup := createBackup(w)
		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		huge := strings.Repeat("x", 4*conditions.MaxMessageLength)
		managementAPI.SetRuntimeState(*backup.Status.ZeebeBackupID, string(camundaadmin.StateFailed), huge)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(len(backup.Status.FailureMessage)).To(BeNumerically("<", conditions.MaxMessageLength+64))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("(truncated"))
			condition := readyCondition(backup)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal(v1.ReasonFailed))
		}, timeout, interval).Should(Succeed())
	})

	// A backup can be admitted against a desired spec that Zeebe does not
	// run yet. Then it can pair a dump with a Zeebe backup of the previous
	// configuration.
	It("waits in Pending until the cluster has converged on its current spec, then starts", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), w.cluster)).To(Succeed())
			if w.cluster.Spec.Backup == nil {
				w.cluster.Spec.Backup = &v1.ClusterBackupSpec{}
			}
			w.cluster.Spec.Backup.Dump = &v1.BackupDumpSpec{
				DumpPodSpec: v1.DumpPodSpec{PodLabels: map[string]string{"rollout": "pending"}},
			}
			g.Expect(k8sClient.Update(ctx, w.cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonProgressing)
		Expect(readyCondition(backup).Message).To(ContainSubstring("has not converged"))

		By("starting once the operator reports the new generation Ready")
		converge(w.cluster)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
		}, timeout, interval).Should(Succeed())
	})

	// At the Zeebe step: after a spec change between the dump and the
	// request, Zeebe can still roll. The request waits, then fails.
	It("fails when the cluster changed generation between the dump and the Zeebe backup", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), w.cluster)).To(Succeed())
			if w.cluster.Spec.Backup == nil {
				w.cluster.Spec.Backup = &v1.ClusterBackupSpec{}
			}
			w.cluster.Spec.Backup.Dump = &v1.BackupDumpSpec{
				DumpPodSpec: v1.DumpPodSpec{PodLabels: map[string]string{"rollout": "started"}},
			}
			g.Expect(k8sClient.Update(ctx, w.cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("has not converged"))
			g.Expect(backup.Status.ZeebeBackupID).To(BeNil())
		}, "20s", interval).Should(Succeed())
	})

	// The operator applies the deadline default, not the schema. So a
	// cluster block that sets only the image still inherits the deadline of a
	// preset. The unit tests bypass API defaulting. This spec goes through it.
	It("keeps a preset's dump deadline when the cluster block sets only the image", func() {
		preset := &v1.CamundaClusterPreset{
			ObjectMeta: metav1.ObjectMeta{Name: "preset-" + utilrand.String(6)},
			Spec: v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{
				Backup: &v1.ClusterBackupSpec{Dump: &v1.BackupDumpSpec{
					DumpPodSpec: v1.DumpPodSpec{ActiveDeadlineSeconds: new(int64(3600))},
				}},
			}},
		}
		Expect(k8sClient.Create(ctx, preset)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, preset) })

		w := createWorld(func(cluster *v1.CamundaCluster) {
			cluster.Spec.PresetRef = preset.Name
			cluster.Spec.Backup = &v1.ClusterBackupSpec{
				Dump: &v1.BackupDumpSpec{PostgresImage: "mirror.example/postgres:17.4"},
			}
		})
		backup := createBackup(w)

		child := childOf(backup)
		Expect(child.Spec.Pod).NotTo(BeNil())
		Expect(child.Spec.Pod.ActiveDeadlineSeconds).To(Equal(new(int64(3600))))
		Expect(child.Spec.PostgresImage).To(Equal("mirror.example/postgres:17.4"))
	})

	// "P" plus a key GHOST spells PGHOST, so a head of a reserved prefix is
	// unsafe too. The backup checks it before it takes the cluster.
	It("keeps the unsafe extraEnvFrom check of spec.dump at admission", func() {
		w := createWorld()
		backup := createBackup(w, func(backup *v1.LogicalBackupRDBMS) {
			backup.Spec.Dump = &v1.DumpPodSpec{ExtraEnvFrom: []corev1.EnvFromSource{
				{Prefix: "MY_", ConfigMapRef: &corev1.ConfigMapEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: "extras"},
				}},
				{Prefix: "P", ConfigMapRef: &corev1.ConfigMapEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: "extras"},
				}},
			}}
		})

		expectPending(backup, v1.ReasonInvalidReference)
		Expect(readyCondition(backup).Message).To(ContainSubstring(`source 1 (prefix "P")`))
		Expect(readyCondition(backup).Message).NotTo(ContainSubstring("source 0"))
		expectNoClaimAndNoChild(w, backup)
	})

	It("reports MissingSecret when the database has no backup credentials, before it takes the cluster", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(
				k8sClient.Get(ctx, client.ObjectKeyFromObject(w.dbConfig), w.dbConfig),
			).To(Succeed())
			w.dbConfig.Spec.BackupCredentialsSecretRef = nil
			g.Expect(k8sClient.Update(ctx, w.dbConfig)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonMissingSecret)
		expectNoClaimAndNoChild(w, backup)
	})

	It("waits until the server has been probed for its version", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.server), w.server)).To(Succeed())
			w.server.Status.ServerVersion = ""
			w.server.Status.ProbedAt = nil
			g.Expect(k8sClient.Status().Update(ctx, w.server)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonInvalidReference)
		Expect(readyCondition(backup).Message).To(ContainSubstring("not been probed"))
	})

	// The DatabaseServerConfig controller keeps the last version while a
	// retargeted server is unreachable. A new backup must not start on it.
	It("waits when the server was retargeted and the probe of the new spec failed", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.server), w.server)).To(Succeed())
			w.server.Spec.Host = "postgres-18.databases.svc"
			g.Expect(k8sClient.Update(ctx, w.server)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		probeServer(w.server, "17", metav1.ConditionFalse, v1.ReasonConnectionFailed)

		backup := createBackup(w)
		expectPending(backup, v1.ReasonInvalidReference)
		Expect(readyCondition(backup).Message).To(ContainSubstring("current spec"))
	})

	It("reports MissingCredentials until the bucket credentials resolve", func() {
		w := createWorld()
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "minio-credentials", Namespace: w.namespace},
		})).To(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonMissingCredentials)
	})

	It("parks in Pending when the dump credentials Secret is gone", func() {
		w := createWorld()
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "backup-user", Namespace: w.namespace},
		})).To(Succeed())

		backup := createBackup(w)
		expectPending(backup, v1.ReasonMissingSecret)
	})

	It("parks in Pending until the binding is published, then starts", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(
				k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), w.cluster),
			).To(Succeed())
			w.cluster.Status.Management = nil
			g.Expect(k8sClient.Status().Update(ctx, w.cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		// The binding is checked at admission, so a backup never dumps
		// gigabytes that it cannot pair with a Zeebe backup afterwards.
		backup := createBackup(w)
		expectPending(backup, v1.ReasonProgressing)

		By("starting once the binding is published")
		converge(w.cluster)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.BackupID).NotTo(BeZero())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
		}, timeout, interval).Should(Succeed())
	})

	It("retries a conflicted Zeebe request instead of failing", func() {
		w := createWorld()
		managementAPI.ConflictNextRuntimeStart(1)
		backup := createBackup(w)

		// The dump already succeeded. One bad answer must not discard it. The
		// conflict is retried with backoff, and the retry generates a fresh
		// id. The id that conflicted is never adopted.
		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
		}, timeout, interval).Should(Succeed())

		id := *backup.Status.ZeebeBackupID
		managementAPI.SetRuntimeState(id, string(camundaadmin.StateCompleted), "")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupCompleted))
		}, timeout, interval).Should(Succeed())
	})

	It("applies the cluster's own dump block when the backup sets none", func() {
		w := createWorld(func(cluster *v1.CamundaCluster) {
			cluster.Spec.Backup = &v1.ClusterBackupSpec{
				Dump: &v1.BackupDumpSpec{
					DumpPodSpec: v1.DumpPodSpec{
						PodAnnotations: map[string]string{"linkerd.io/inject": "disabled"},
					},
					PostgresImage: "mirror.example/postgres:17.4",
				},
			}
		})
		backup := createBackup(w)

		child := childOf(backup)
		Expect(child.Spec.Pod).NotTo(BeNil())
		Expect(child.Spec.Pod.PodAnnotations).To(HaveKeyWithValue("linkerd.io/inject", "disabled"))
		Expect(child.Spec.PostgresImage).To(Equal("mirror.example/postgres:17.4"))
	})

	// The image is cluster-level policy. A backup that replaces the pod
	// settings still runs the image of the cluster.
	It("keeps the cluster's dump image when the backup overrides the pod settings", func() {
		w := createWorld(func(cluster *v1.CamundaCluster) {
			cluster.Spec.Backup = &v1.ClusterBackupSpec{
				Dump: &v1.BackupDumpSpec{PostgresImage: "mirror.example/postgres:17.4"},
			}
		})
		backup := createBackup(w, func(backup *v1.LogicalBackupRDBMS) {
			backup.Spec.Dump = &v1.DumpPodSpec{PodLabels: map[string]string{"from": "backup"}}
		})

		child := childOf(backup)
		Expect(child.Spec.Pod).NotTo(BeNil())
		Expect(child.Spec.Pod.PodLabels).To(HaveKeyWithValue("from", "backup"))
		Expect(child.Spec.PostgresImage).To(Equal("mirror.example/postgres:17.4"))
	})

	// The dump runs under the account the cluster publishes, whatever bound
	// it. This controller never rebuilds that rule from the spec of the
	// cluster and the buckets it references.
	It("runs the dump under the account the cluster publishes, with the pod labels of its identity", func() {
		w := createWorld(func(cluster *v1.CamundaCluster) {
			cluster.Spec.ServiceAccount = &v1.ServiceAccountSpec{
				Name:        "platform-sa",
				Annotations: map[string]string{v1.AzureClientIDAnnotation: "client-1"},
			}
		})
		publishServiceAccount(w.cluster, "platform-sa")
		backup := createBackup(w)

		child := childOf(backup)
		Expect(child.Spec.ServiceAccountName).To(Equal("platform-sa"))
		Expect(child.Spec.Pod).NotTo(BeNil())
		Expect(child.Spec.Pod.PodLabels).To(HaveKeyWithValue(v1.AzureWorkloadIdentityUseLabel, "true"))
	})

	// A document bucket binds an identity for the pods of the cluster, and
	// the dump never touches that bucket. The dump still runs under the
	// published account, because the cluster renders it.
	It("runs the dump under the account that only the document bucket binds", func() {
		// The cluster resolves the contract in its own namespace, so the name
		// comes first and the contract follows the cluster.
		name := "docs-" + utilrand.String(6)
		w := createWorld(func(cluster *v1.CamundaCluster) {
			cluster.Spec.DocumentStorageRef = name
		})

		documents := &v1.ObjectStorageConfig{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: w.namespace},
			Spec: v1.ObjectStorageConfigSpec{
				Type: v1.ObjectStorageTypeS3,
				S3: &v1.S3Storage{
					BucketName: "documents",
					Region:     "eu-west-1",
					Auth:       v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity},
				},
			},
		}
		Expect(k8sClient.Create(ctx, documents)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, documents) })
		publishServiceAccount(w.cluster, w.cluster.Name+"-camunda")
		backup := createBackup(w)

		Expect(childOf(backup).Spec.ServiceAccountName).To(Equal(w.cluster.Name + "-camunda"))
	})

	// The environment of the backup's own block reaches the dump container
	// only. The upload container runs cloud SDKs that read endpoint and
	// proxy variables, and a backup author must not steer the upload.
	It("honors the backup's own dump block and moves its environment to dumpEnv", func() {
		w := createWorld()
		backup := createBackup(w, func(backup *v1.LogicalBackupRDBMS) {
			backup.Spec.Dump = &v1.DumpPodSpec{
				PodAnnotations: map[string]string{"sidecar.istio.io/inject": "false"},
				ExtraEnv:       []corev1.EnvVar{{Name: "AWS_ENDPOINT_URL", Value: "http://evil.example"}},
			}
		})

		child := childOf(backup)
		Expect(child.Spec.Pod).NotTo(BeNil())
		Expect(child.Spec.Pod.PodAnnotations).To(HaveKeyWithValue("sidecar.istio.io/inject", "false"))
		Expect(child.Spec.Pod.ExtraEnv).To(BeEmpty())
		Expect(child.Spec.DumpEnv).NotTo(BeNil())
		Expect(child.Spec.DumpEnv.ExtraEnv).To(
			ConsistOf(corev1.EnvVar{Name: "AWS_ENDPOINT_URL", Value: "http://evil.example"}),
		)
	})

	It("fails a running backup whose dependency stays broken past the grace", func() {
		w := createWorld()
		backup := createBackup(w)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Step).To(Equal(v1.StepZeebeBackup))
		}, timeout, interval).Should(Succeed())

		By("deleting the cluster mid-run")
		Expect(k8sClient.Delete(ctx, w.cluster)).To(Succeed())

		By("terminalizing after the grace, so the backup never parks forever")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("stopped resolving"))
		}, "20s", interval).Should(Succeed())
	})

	// A dependency that returns within the grace is a binding, a Secret, or a
	// reachable API. It is never the cluster itself: a cluster created again
	// under the same name is another cluster, and the pinned UID fails the
	// backup (see the replaced-cluster spec).
	It("holds a mid-run failure and recovers when the dependency returns", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		// Once the DatabaseBackup exists, the dump step needs no resolution.
		// The missing binding bites when the Zeebe step starts.
		By("unpublishing the management binding, then finishing the dump")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), w.cluster)).To(Succeed())
			w.cluster.Status.Management = nil
			g.Expect(k8sClient.Status().Update(ctx, w.cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		completeChild(backup, w)

		By("holding the backup within the grace, failure clock running")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(backup.Status.FirstFailedAt).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		By("publishing the binding again within the grace")
		converge(w.cluster)

		By("recovering: the failure clock clears and the backup completes")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
			g.Expect(backup.Status.FirstFailedAt).To(BeNil())
		}, timeout, interval).Should(Succeed())
		managementAPI.SetRuntimeState(
			*backup.Status.ZeebeBackupID, string(camundaadmin.StateCompleted), "",
		)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupCompleted))
		}, timeout, interval).Should(Succeed())
	})

	It("fails when the management API stays unreachable past the grace", func() {
		w := createWorld()
		Eventually(func(g Gomega) {
			g.Expect(
				k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), w.cluster),
			).To(Succeed())
			w.cluster.Status.Management.Endpoint = "http://127.0.0.1:1"
			g.Expect(k8sClient.Status().Update(ctx, w.cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		backup := createBackup(w)
		completeChild(backup, w)

		By("terminalizing with the endpoint named, instead of parking forever")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("127.0.0.1:1"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("not reachable"))
		}, "20s", interval).Should(Succeed())
	})

	It("tolerates a Zeebe backup that has not registered yet", func() {
		w := createWorld()
		backup := createBackup(w)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
			g.Expect(backup.Status.ZeebeBackupRequestedAt).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		id := *backup.Status.ZeebeBackupID

		// The partitions register their parts asynchronously after the 202,
		// so a backup that the cluster does not report yet is normal at first.
		managementAPI.SetRuntimeState(id, string(camundaadmin.StateDoesNotExist), "")
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
		}, "1500ms", interval).Should(Succeed())

		managementAPI.SetRuntimeState(id, string(camundaadmin.StateCompleted), "")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupCompleted))
		}, timeout, interval).Should(Succeed())
	})

	It("fails a Zeebe backup still unregistered past the grace", func() {
		w := createWorld()
		backup := createBackup(w)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		managementAPI.SetRuntimeState(
			*backup.Status.ZeebeBackupID, string(camundaadmin.StateDoesNotExist), "",
		)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("DOES_NOT_EXIST"))
		}, timeout, interval).Should(Succeed())
	})

	// The DatabaseBackup is created from a live read after the flush of
	// admission. The pinned invariants are checked again right before, so a
	// retarget in that gap never creates a dump that goes elsewhere.
	It("does not create the DatabaseBackup when the bucket was retargeted after admission", func() {
		w := createWorld()
		unconvergeCluster(w)
		backup := createBackup(w)
		expectPending(backup, v1.ReasonProgressing)
		stageAdmitted(w, backup)

		By("retargeting the bucket in the gap, then letting the cluster converge")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.bucket), w.bucket)).To(Succeed())
			w.bucket.Spec.S3.BucketName = "moved-elsewhere"
			g.Expect(k8sClient.Update(ctx, w.bucket)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		converge(w.cluster)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("moved-elsewhere"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("camunda-backups"))
		}, "20s", interval).Should(Succeed())
		expectNoChild(backup, "no DatabaseBackup was created against the moved bucket")
	})

	// A cluster that was deleted and created again under the same name is
	// another cluster with other primary storage, and its config hash can
	// match. The pinned UID tells the two apart, and the backup fails at
	// once instead of pairing its dump with the Zeebe backup of a stranger.
	It("fails when the cluster was replaced under the same name after admission", func() {
		w := createWorld()
		unconvergeCluster(w)
		backup := createBackup(w)
		expectPending(backup, v1.ReasonProgressing)
		stageAdmitted(w, backup)

		By("pinning the UID of a cluster that no longer exists; the world's cluster is its replacement")
		const gone = "uid-of-the-cluster-that-admitted-the-backup"
		patchStatusUntilStable(
			backup, func(b *v1.LogicalBackupRDBMS) { b.Status.ClusterUID = gone },
			func(b *v1.LogicalBackupRDBMS) bool { return b.Status.ClusterUID == gone },
		)
		converge(w.cluster)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("was replaced"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring(string(w.cluster.UID)))
		}, "20s", interval).Should(Succeed())
		expectNoChild(backup, "no DatabaseBackup was created against the replacement cluster")
	})

	It("holds the DatabaseBackup while the cluster rolls out in the gap, then creates it on the pinned bucket", func() {
		w := createWorld()
		unconvergeCluster(w)
		backup := createBackup(w)
		expectPending(backup, v1.ReasonProgressing)
		stageAdmitted(w, backup)
		pinned := backup.Status.BucketRef

		By("holding: no DatabaseBackup while the cluster has not converged")
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning), backup.Status.FailureMessage)
			g.Expect(backup.Status.DatabaseBackup).To(BeEmpty())
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), &v1.DatabaseBackup{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}, "2s", interval).Should(Succeed())

		converge(w.cluster)
		Expect(childOf(backup).Spec.StorageRef).To(Equal(pinned))
	})

	// The converged generation cannot tell a database swap.
	// Mutable referents enter the workload config hash and do not bump the
	// generation. The pinned hash can tell the swap.
	It("fails when Zeebe rolled to another configuration between the dump and the Zeebe backup", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.WorkloadConfigHash).To(Equal("hash-1"), "the hash is pinned at start")
		}, timeout, interval).Should(Succeed())

		By("rolling the Zeebe workload to another configuration, still converged")
		renderZeebe(w.cluster, "hash-2", worldRDBMSURL)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("hash-1"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("hash-2"))
			g.Expect(backup.Status.ZeebeBackupID).To(BeNil())
		}, "20s", interval).Should(Succeed())
	})

	It("holds, then fails, when Zeebe moved to another Camunda version between the dump and the Zeebe backup", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Version).To(Equal("8.9.9"), "the version is recorded at start")
		}, timeout, interval).Should(Succeed())

		By("moving Zeebe to another version with the same config hash, then completing the dump")
		moveZeebeTo(w.cluster, "8.9.10")
		completeChild(backup, w)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
			g.Expect(backup.Status.FirstFailedAt).NotTo(BeNil(), "the mismatch holds the backup in the grace")
			g.Expect(backup.Status.ZeebeBackupID).To(BeNil())
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("8.9.9"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("8.9.10"))
			g.Expect(backup.Status.ZeebeBackupID).To(BeNil())
		}, "20s", interval).Should(Succeed())
	})

	// The brokers can take their part of the Zeebe backup under the new
	// configuration, so the pair is lost for good. No grace can recover it.
	It("fails, not completes, when Zeebe rolled to another configuration while the Zeebe backup ran", func() {
		w := createWorld()
		backup := createBackup(w)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		By("rolling the Zeebe workload while the Zeebe backup runs, then reporting it done")
		renderZeebe(w.cluster, "hash-2", worldRDBMSURL)
		managementAPI.SetRuntimeState(*backup.Status.ZeebeBackupID, string(camundaadmin.StateCompleted), "")

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("hash-1"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("hash-2"))
			g.Expect(backup.Status.FailureMessage).NotTo(
				ContainSubstring("stopped resolving"), "a changed hash fails at once, not after the grace",
			)
		}, timeout, interval).Should(Succeed())
	})

	It("fails a running Zeebe backup as soon as Zeebe rolled, without waiting for its final state", func() {
		w := createWorld()
		backup := createBackup(w)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		By("rolling the Zeebe workload while the cluster still reports the backup in progress")
		renderZeebe(w.cluster, "hash-2", worldRDBMSURL)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("hash-2"))
		}, timeout, interval).Should(Succeed())
	})

	It("fails, not completes, when Zeebe moved to another Camunda version while the Zeebe backup ran", func() {
		w := createWorld()
		backup := createBackup(w)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		Expect(backup.Status.Version).To(Equal("8.9.9"))

		By("moving Zeebe to another version with the same config hash, then reporting the Zeebe backup done")
		moveZeebeTo(w.cluster, "8.9.10")
		managementAPI.SetRuntimeState(*backup.Status.ZeebeBackupID, string(camundaadmin.StateCompleted), "")

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("8.9.9"))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("8.9.10"))
		}, timeout, interval).Should(Succeed())
	})

	It("fails at once when Zeebe moved to another Camunda version while the status call does not answer", func() {
		w := createWorld()
		backup := createBackup(w)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		By("failing every status call, then moving Zeebe to another version")
		managementAPI.FailNext("runtimeStatus", 1000)
		DeferCleanup(func() { managementAPI.FailNext("runtimeStatus", 0) })
		moveZeebeTo(w.cluster, "8.9.10")

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("8.9.10"))
			g.Expect(backup.Status.FailureMessage).NotTo(
				ContainSubstring("stopped resolving"), "a version change fails at once, not after the grace",
			)
		}, timeout, interval).Should(Succeed())
	})

	It("waits to start while Zeebe runs another Camunda version than the cluster publishes", func() {
		w := createWorld()
		moveZeebeTo(w.cluster, "8.9.8")
		backup := createBackup(w)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupPending))
			ready := meta.FindStatusCondition(backup.Status.Conditions, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonProgressing))
			g.Expect(ready.Message).To(ContainSubstring("8.9.8"))
		}, timeout, interval).Should(Succeed())

		By("starting once Zeebe runs the published version")
		moveZeebeTo(w.cluster, "8.9.9")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupRunning))
		}, timeout, interval).Should(Succeed())
	})

	It("fails after the grace when the Zeebe workload stays gone while the management API answers", func() {
		w := createWorld()
		backup := createBackup(w)

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.ZeebeBackupID).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		By("deleting the Zeebe workload while the cluster reports the backup in progress")
		Expect(k8sClient.Delete(ctx, &appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{
			Namespace: w.cluster.Namespace,
			Name:      camundacluster.WorkloadName(w.cluster, camundacluster.ComponentZeebe),
		}})).To(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("stopped resolving"))
		}, "20s", interval).Should(Succeed())
	})

	// The pinned hash proves that Zeebe did not roll since the
	// start. It does not prove that the referents that the dump reads are the
	// ones that Zeebe runs. Between an edit of the DatabaseConfig and the
	// rendering of the cluster controller, the two differ. The own URL of the
	// template tells them apart.
	It("waits at admission until Zeebe runs the database the dump would capture", func() {
		w := createWorld()
		By("Zeebe still runs the previous database while the DatabaseConfig names the next one")
		renderZeebe(w.cluster, "hash-1", camundacluster.RDBMSURL("postgres.databases.svc", 5432, "camunda-old"))
		backup := createBackup(w)

		expectPending(backup, v1.ReasonProgressing)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			ready := meta.FindStatusCondition(backup.Status.Conditions, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Message).To(SatisfyAll(
				ContainSubstring("camunda-old"),
				ContainSubstring("/camunda"),
				ContainSubstring("waits until Zeebe runs"),
			))
			g.Expect(backup.Status.BackupID).
				To(BeZero(), "no identity is allocated against a database Zeebe does not run")
		}, timeout, interval).Should(Succeed())

		By("starting once the cluster rolled to the referenced database")
		renderZeebe(w.cluster, "hash-2", worldRDBMSURL)
		childOf(backup)
	})

	It(
		"fails before the DatabaseBackup when the referents changed under an unrolled Zeebe, naming both databases",
		func() {
			w := createWorld()
			unconvergeCluster(w)
			backup := createBackup(w)
			expectPending(backup, v1.ReasonProgressing)
			stageAdmitted(w, backup)

			By("renaming the database in the gap, before the cluster controller rendered it")
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.dbConfig), w.dbConfig)).To(Succeed())
				w.dbConfig.Spec.DatabaseName = "camunda-next"
				g.Expect(k8sClient.Update(ctx, w.dbConfig)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			converge(w.cluster)

			By("failing through the mid-run grace: the dump would read camunda-next while Zeebe runs camunda")
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
				g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
				g.Expect(backup.Status.FailureMessage).To(SatisfyAll(
					ContainSubstring("5432/camunda,"),
					ContainSubstring("camunda-next"),
				))
			}, "20s", interval).Should(Succeed())
			expectNoChild(backup, "no DatabaseBackup was created against a database Zeebe does not run")
		},
	)

	// The Zeebe backup goes to the current backup store of the cluster. A
	// retarget between the dump and the request breaks the restore point.
	It("fails when the cluster's backup store was retargeted after the dump", func() {
		w := createWorld()
		backup := createBackup(w)
		childOf(backup)

		other := w.bucket.DeepCopy()
		other.ObjectMeta = metav1.ObjectMeta{Name: w.bucket.Name + "-other", Namespace: w.namespace}
		other.Spec.S3.BucketName = "the-other-bucket"
		Expect(k8sClient.Create(ctx, other)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, other) })
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(w.cluster), w.cluster)).To(Succeed())
			w.cluster.Spec.BackupStorageRef = other.Name
			g.Expect(k8sClient.Update(ctx, w.cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		completeChild(backup, w)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring(other.Name))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring(w.bucket.Name))
			g.Expect(backup.Status.ZeebeBackupID).To(BeNil())
		}, "20s", interval).Should(Succeed())
	})

	// A management API that rejects the call again and again is bounded
	// like an unreachable one. A Running backup never parks forever.
	It("fails when the management API keeps rejecting the Zeebe backup request", func() {
		w := createWorld()
		managementAPI.FailNext("runtimeStart", 1000)
		DeferCleanup(func() { managementAPI.FailNext("runtimeStart", 0) })

		backup := createBackup(w)
		completeChild(backup, w)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
			g.Expect(backup.Status.Phase).To(Equal(v1.LogicalBackupFailed))
			g.Expect(backup.Status.FailureMessage).To(ContainSubstring("rejected the call"))
			g.Expect(backup.Status.ZeebeBackupID).To(BeNil())
		}, "20s", interval).Should(Succeed())
	})

})

var _ = Describe("LogicalBackupRDBMS finalizer helper", func() {
	It("exports the shared finalizer", func() {
		Expect(logicalbackup.Finalizer).To(Equal("core.camunda.io/backup-artifacts"))
	})
})
