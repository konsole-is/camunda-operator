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
	"strconv"
	"strings"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/cnpgcluster"
)

// settingsStorageSize is the data volume of the servers that serverOnSettings
// creates.
const settingsStorageSize = "10Gi"

// serverInNamespace creates a namespace and a minimal DatabaseServer in it,
// and returns the server. The caller drives the CloudNativePG objects.
func serverInNamespace(archive *components.Archive) *v1.DatabaseServer {
	GinkgoHelper()

	namespace := "dbs-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	})).To(Succeed())

	return serverNamed(namespace, "camunda", "camunda", archive)
}

// serverNamed creates a minimal DatabaseServer in a namespace that exists
// already, under a name and a contract name of its own. Two of them is how a
// spec puts two servers on one contract name.
func serverNamed(
	namespace, name, contract string,
	archive *components.Archive,
) *v1.DatabaseServer {
	GinkgoHelper()

	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec: v1.DatabaseServerSpec{
			Class:                components.ShippedClass,
			Version:              "17",
			Size:                 serverSize(),
			Instances:            new(int32(1)),
			Storage:              &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			DatabaseServerConfig: contract,
		},
	}
	applyArchive(&server.Spec, archive)
	createServer(server)

	return server
}

// createServer creates server and deletes it when the spec ends.
func createServer(server *v1.DatabaseServer) {
	GinkgoHelper()

	Expect(k8sClient.Create(ctx, server)).To(Succeed())
	// A server left running reconciles on its retry timer, and the one worker makes later specs wait.
	DeferCleanup(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, server))).To(Succeed())
	})
}

// serverInBucketNamespace creates the minimal DatabaseServer that archives to
// bucket, in the namespace bucket lives in. A server resolves
// spec.backupStorage.objectStorageRef in its own namespace, so the two must
// match.
func serverInBucketNamespace(
	bucket *v1.ObjectStorageConfig, archive *components.Archive,
) *v1.DatabaseServer {
	GinkgoHelper()

	return serverNamed(bucket.Namespace, "camunda", "camunda", archive)
}

// externalContract creates the DatabaseServerConfig that a person writes for a
// PostgreSQL server the operator does not run. Nothing controls it, and a
// DatabaseServer of that name derives it.
func externalContract(namespace string) *v1.DatabaseServerConfig {
	GinkgoHelper()

	contract := &v1.DatabaseServerConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
		Spec: v1.DatabaseServerConfigSpec{
			Engine: v1.DatabaseEnginePostgres,
			Host:   "postgres.example.com",
			Port:   5432,
			AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        "external-admin",
				UsernameKey: "username",
				PasswordKey: "password",
			},
		},
	}
	Expect(k8sClient.Create(ctx, contract)).To(Succeed())

	return contract
}

// boundClaim creates a PersistentVolumeClaim of the CloudNativePG cluster
// "camunda" that reports a capacity, as a claim bound to a volume does. The
// reconcile reads the claims of a cluster by the label that CloudNativePG puts
// on them.
func boundClaim(namespace, name, capacity string) {
	GinkgoHelper()

	claim := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels:    map[string]string{components.CNPGClusterNameLabel: "camunda"},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(capacity)},
			},
		},
	}
	Expect(k8sClient.Create(ctx, claim)).To(Succeed())

	claim.Status.Phase = corev1.ClaimBound
	claim.Status.Capacity = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(capacity)}
	Expect(k8sClient.Status().Update(ctx, claim)).To(Succeed())
}

// serverOnSettings creates a namespace, cluster-scoped settings that hold the
// write-ahead log volume, a class that points to them, a cluster-scoped
// release that holds the version, and a DatabaseServer of that class with a
// data volume of settingsStorageSize. An empty walStorageSize leaves the
// write-ahead log on the data volume. It returns the server, the settings,
// and the release.
func serverOnSettings(walStorageSize string) (
	*v1.DatabaseServer,
	*providersv1.CloudNativePGSettings,
	*v1.CamundaRelease,
) {
	GinkgoHelper()

	settings := &providersv1.CloudNativePGSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "dbss-" + utilrand.String(8)},
	}
	if walStorageSize != "" {
		settings.Spec.WALStorageSize = new(resource.MustParse(walStorageSize))
	}
	Expect(k8sClient.Create(ctx, settings)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })

	class := classOf(settings)
	release := createDatabaseServerRelease("17")

	namespace := "dbs-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	})).To(Succeed())

	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
		Spec: v1.DatabaseServerSpec{
			Class:                class.Name,
			ReleaseRef:           release.Name,
			Size:                 serverSize(),
			Instances:            new(int32(1)),
			Storage:              &v1.ServerStorage{Size: new(resource.MustParse(settingsStorageSize))},
			DatabaseServerConfig: "camunda",
		},
	}
	createServer(server)

	return server, settings, release
}

// classOf creates a class of the CloudNativePG controller that points to
// settings, and registers its deletion.
func classOf(settings *providersv1.CloudNativePGSettings) *v1.DatabaseServerClass {
	GinkgoHelper()

	class := &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "dbsc-" + utilrand.String(8)},
		Spec: v1.DatabaseServerClassSpec{
			Controller: components.ControllerName,
			ParametersRef: &v1.ClassParametersRef{
				Group: providersv1.GroupVersion.Group,
				Kind:  components.SettingsKind,
				Name:  settings.Name,
			},
		},
	}
	Expect(k8sClient.Create(ctx, class)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, class) })

	return class
}

// createDatabaseServerRelease creates a uniquely named CamundaRelease that
// names the given PostgreSQL major, and registers its deletion.
func createDatabaseServerRelease(version string) *v1.CamundaRelease {
	GinkgoHelper()

	release := &v1.CamundaRelease{
		ObjectMeta: metav1.ObjectMeta{Name: "dbsr-" + utilrand.String(8)},
		Spec: v1.CamundaReleaseSpec{
			Version:        "8.9.18",
			DatabaseServer: &v1.ReleaseDatabaseServerSpec{Version: version},
		},
	}
	Expect(k8sClient.Create(ctx, release)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, release) })

	return release
}

func serverWithVersion(version, release, management string, suspended bool) *v1.DatabaseServer {
	GinkgoHelper()

	namespace := "dbs-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}})).To(Succeed())
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
		Spec: v1.DatabaseServerSpec{
			Class:                components.ShippedClass,
			Version:              version,
			ReleaseRef:           release,
			ManagementReleaseRef: management,
			Size:                 serverSize(),
			Storage:              &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			DatabaseServerConfig: "camunda",
			Suspend:              suspended,
		},
	}
	createServer(server)

	return server
}

// updateSettings applies mutate to the latest revision of the settings.
func updateSettings(settings *providersv1.CloudNativePGSettings, mutate func(*providersv1.CloudNativePGSettings)) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest providersv1.CloudNativePGSettings
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(settings), &latest)).To(Succeed())
		mutate(&latest)
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// renameContract puts name on spec.databaseServerConfig of the latest revision
// of the server.
func renameContract(server *v1.DatabaseServer, name string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.DatabaseServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		latest.Spec.DatabaseServerConfig = name
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// expectShrinkWarning waits until the controller recorded the
// StorageShrinkIgnored Warning about the named field. The field is read off the
// start of the message, because "storageSize" is a substring of
// "walStorageSize" and each volume is clamped on its own.
func expectShrinkWarning(server *v1.DatabaseServer, field string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var events corev1.EventList
		g.Expect(k8sClient.List(ctx, &events, client.InNamespace(server.Namespace))).To(Succeed())
		g.Expect(events.Items).To(ContainElement(SatisfyAll(
			HaveField("Reason", "StorageShrinkIgnored"),
			HaveField("InvolvedObject.Name", server.Name),
			HaveField("Type", corev1.EventTypeWarning),
			HaveField("Message", HavePrefix(field+" ")),
		)))
	}, timeout, interval).Should(Succeed())
}

// countEvents returns the number of times an event with the given reason was
// recorded for the server: the sum of the counts of the matching Event
// objects, because the recorder aggregates repeats of one event into one
// object.
func countEvents(g Gomega, server *v1.DatabaseServer, reason string) int32 {
	GinkgoHelper()

	var recorded corev1.EventList
	g.Expect(k8sClient.List(ctx, &recorded, client.InNamespace(server.Namespace))).To(Succeed())

	var count int32
	for _, event := range recorded.Items {
		if event.Reason != reason || event.InvolvedObject.Name != server.Name {
			continue
		}
		times := max(event.Count, 1)
		if event.Series != nil {
			times = max(times, event.Series.Count)
		}
		count += times
	}

	return count
}

// expectOneEventPerRequest waits until the cluster under clusterKey carries
// requested in annotation, then runs one more reconcile and asserts that the
// server still has one event with reason.
func expectOneEventPerRequest(
	server *v1.DatabaseServer,
	clusterKey client.ObjectKey,
	reason, annotation, requested string,
) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
		g.Expect(cluster.Annotations).To(HaveKeyWithValue(annotation, requested))
	}, timeout, interval).Should(Succeed())

	reconcileAgain(server, 1)

	Consistently(func(g Gomega) {
		g.Expect(countEvents(g, server, reason)).To(Equal(int32(1)))
	}, 2*time.Second, interval).Should(Succeed())
}

// reconcileAgain edits a spec field that the version refusal does not touch,
// and waits until status reports that generation. The caller then knows one
// more reconcile ran with whatever the refusal left standing.
func reconcileAgain(server *v1.DatabaseServer, round int) {
	GinkgoHelper()

	var generation int64
	Eventually(func(g Gomega) {
		var latest v1.DatabaseServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		latest.Spec.Size.InstanceClass = "round-" + strconv.Itoa(round)
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		generation = latest.Generation
	}, timeout, interval).Should(Succeed())

	Eventually(func(g Gomega) {
		g.Expect(reconciledServer(server).Status.ObservedGeneration).
			To(BeNumerically(">=", generation))
	}, timeout, interval).Should(Succeed())
}

// makeClusterHealthy writes the status that CloudNativePG reports for a
// healthy cluster, including the system identifier the server mirrors.
func makeClusterHealthy(server *v1.DatabaseServer, systemID string) {
	GinkgoHelper()

	var cluster cnpgv1.Cluster
	key := client.ObjectKey{Namespace: server.Namespace, Name: components.ClusterName(providerState(server))}
	Eventually(func() error { return k8sClient.Get(ctx, key, &cluster) }, timeout, interval).Should(Succeed())

	cluster.Status.Phase = cnpgv1.PhaseHealthy
	cluster.Status.ReadyInstances = cluster.Spec.Instances
	cluster.Status.SystemID = systemID
	major := imageMajorVersion(cluster.Spec.ImageName)
	Expect(major).To(BeNumerically(">", 0), cluster.Spec.ImageName)
	cluster.Status.PGDataImageInfo = &cnpgv1.ImageInfo{
		Image: cluster.Spec.ImageName, MajorVersion: major,
	}
	Expect(k8sClient.Status().Update(ctx, &cluster)).To(Succeed())
}

// imageMajorVersion reads the PostgreSQL major off the tag of a CloudNativePG
// image, which is what the operator reports for the data directory the
// instances run on. It returns 0 for an image with no numeric tag, which is
// what a cluster a spec wrote by hand carries. The tag starts after the last
// colon, so a registry that names a port keeps its port.
func imageMajorVersion(image string) int {
	colon := strings.LastIndex(image, ":")
	if colon < 0 {
		return 0
	}

	major, err := strconv.Atoi(image[colon+1:])
	if err != nil {
		return 0
	}

	return major
}

// writeSuperuserSecret supplies the credentials and certificates of the active cluster.
func writeSuperuserSecret(server *v1.DatabaseServer) {
	GinkgoHelper()

	writeCertificates(server, components.ClusterName(providerState(server)))
	writeCredentials(server)
}

func writeCredentials(server *v1.DatabaseServer) {
	GinkgoHelper()

	Expect(k8sClient.Create(ctx, &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      components.SuperuserSecretName(providerState(server)),
			Namespace: server.Namespace,
		},
		Data: map[string][]byte{"username": []byte("postgres"), "password": []byte("s3cret")},
	})).To(Succeed())
}

// completeBaseBackup creates a completed Backup of the cluster that ran at one
// moment, as the CloudNativePG operator would after the ScheduledBackup fired.
func completeBaseBackup(server *v1.DatabaseServer, name string, at metav1.Time) {
	GinkgoHelper()

	completeBaseBackupBetween(server, name, &at, at)
}

// completeBaseBackupBetween creates a completed Backup that ran from startedAt
// to stoppedAt. A backup that began before the server closed an archive
// interval and ended after it writes to the bucket the server left. A nil
// startedAt is a backup that recorded no start, which the CloudNativePG Backup
// type allows.
func completeBaseBackupBetween(
	server *v1.DatabaseServer,
	name string,
	startedAt *metav1.Time,
	stoppedAt metav1.Time,
) {
	GinkgoHelper()

	backup := &cnpgv1.Backup{
		ObjectMeta: metav1.ObjectMeta{
			Name:      components.ClusterName(providerState(server)) + "-" + name,
			Namespace: server.Namespace,
			Labels: map[string]string{
				components.CNPGClusterNameLabel: components.ClusterName(providerState(server)),
			},
		},
		Spec: cnpgv1.BackupSpec{
			Cluster:             cnpgv1.LocalObjectReference{Name: components.ClusterName(providerState(server))},
			Method:              cnpgv1.BackupMethodPlugin,
			PluginConfiguration: &cnpgv1.BackupPluginConfiguration{Name: components.BarmanPluginName},
		},
	}
	Expect(k8sClient.Create(ctx, backup)).To(Succeed())

	backup.Status.Phase = cnpgv1.BackupPhaseCompleted
	backup.Status.StartedAt = startedAt
	backup.Status.StoppedAt = &stoppedAt
	Expect(k8sClient.Status().Update(ctx, backup)).To(Succeed())
}

// completeVolumeSnapshotBackup creates a completed Backup of the cluster that
// somebody took by hand with another method. It names the same cluster and
// carries the same label, and it puts nothing in the archive of the server.
func completeVolumeSnapshotBackup(server *v1.DatabaseServer, name string, at metav1.Time) {
	GinkgoHelper()

	backup := &cnpgv1.Backup{
		ObjectMeta: metav1.ObjectMeta{
			Name:      components.ClusterName(providerState(server)) + "-" + name,
			Namespace: server.Namespace,
			Labels: map[string]string{
				components.CNPGClusterNameLabel: components.ClusterName(providerState(server)),
			},
		},
		Spec: cnpgv1.BackupSpec{
			Cluster: cnpgv1.LocalObjectReference{Name: components.ClusterName(providerState(server))},
			Method:  cnpgv1.BackupMethodVolumeSnapshot,
		},
	}
	Expect(k8sClient.Create(ctx, backup)).To(Succeed())

	backup.Status.Phase = cnpgv1.BackupPhaseCompleted
	backup.Status.StartedAt = &at
	backup.Status.StoppedAt = &at
	Expect(k8sClient.Status().Update(ctx, backup)).To(Succeed())
}

// suspend asks the server to stop. Its instances stay up until CloudNativePG
// confirms the hibernation, which hibernate writes.
func suspend(server *v1.DatabaseServer) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.DatabaseServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		latest.Spec.Suspend = true
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// resume waits for the operator to release the cluster before the test simulates startup.
func resume(server *v1.DatabaseServer) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		latest := reconciledServer(server)
		latest.Spec.Suspend = false
		g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	key := client.ObjectKey{Namespace: server.Namespace, Name: components.ClusterName(providerState(server))}
	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		g.Expect(cluster.Annotations).To(HaveKeyWithValue("cnpg.io/hibernation", "off"))
	}, timeout, interval).Should(Succeed())
}

// hibernate writes the hibernation condition that CloudNativePG reports once
// every instance pod of the cluster is gone. It waits for the operator to ask
// for the hibernation first.
func hibernate(server *v1.DatabaseServer) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: components.ClusterName(providerState(server))}
	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		g.Expect(cluster.Annotations).To(HaveKeyWithValue("cnpg.io/hibernation", "on"))
		meta.SetStatusCondition(&cluster.Status.Conditions, metav1.Condition{
			Type:    "cnpg.io/hibernation",
			Status:  metav1.ConditionTrue,
			Reason:  "Hibernated",
			Message: "Cluster hibernated",
		})
		g.Expect(k8sClient.Status().Update(ctx, &cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// setVersion puts version on the latest revision of the server.
func setVersion(server *v1.DatabaseServer, version string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.DatabaseServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		latest.Spec.Version = version
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// setArchive puts archive on the latest revision of the server.
func setArchive(server *v1.DatabaseServer, archive *components.Archive) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.DatabaseServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
		applyArchive(&latest.Spec, archive)
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// moveBucket points the ObjectStorageConfig at another bucket, keeping its
// name. An ObjectStorageConfig is mutable, and a delete and create keeps the
// name too, so the name says nothing about where the objects are.
func moveBucket(bucket *v1.ObjectStorageConfig, bucketName string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.ObjectStorageConfig
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(bucket), &latest)).To(Succeed())
		latest.Spec.S3.BucketName = bucketName
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// archiveHistory reads the archive history of the reconciled server.
func archiveHistory(server *v1.DatabaseServer) []components.ArchiveRecord {
	GinkgoHelper()

	var latest v1.DatabaseServer
	Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
	if archive := providerState(&latest).Archive; archive != nil {
		return archive.History
	}

	return nil
}

// mustCluster reads the CloudNativePG cluster at key, for an assertion about
// the object rather than about its presence.
func mustCluster(g Gomega, key client.ObjectKey) *cnpgv1.Cluster {
	var cluster cnpgv1.Cluster
	g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())

	return &cluster
}

// conditionOf reads one condition of the reconciled server.
func conditionOf(server *v1.DatabaseServer, conditionType string) *metav1.Condition {
	GinkgoHelper()

	var latest v1.DatabaseServer
	Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())

	return meta.FindStatusCondition(latest.Status.Conditions, conditionType)
}

// expectCondition waits until the named condition of the server carries the
// given status, and returns it.
func expectCondition(
	server *v1.DatabaseServer,
	conditionType string,
	status metav1.ConditionStatus,
) *metav1.Condition {
	GinkgoHelper()

	var condition *metav1.Condition
	Eventually(func(g Gomega) {
		condition = conditionOf(server, conditionType)
		g.Expect(condition).NotTo(BeNil(), conditionType)
		g.Expect(condition.Status).To(Equal(status), conditionType+": "+condition.Message)
	}, timeout, interval).Should(Succeed())

	return condition
}

// expectConditionReason waits until the condition carries the given status
// and reason, and returns it. A status alone is not enough when a condition
// moves between two reasons of the same status: the resources of the new
// reason are applied before the status is flushed, so a spec that saw them
// can still read the old reason.
func expectConditionReason(
	server *v1.DatabaseServer,
	conditionType string,
	status metav1.ConditionStatus,
	reason string,
) *metav1.Condition {
	GinkgoHelper()

	var condition *metav1.Condition
	Eventually(func(g Gomega) {
		condition = conditionOf(server, conditionType)
		g.Expect(condition).NotTo(BeNil(), conditionType)
		g.Expect(condition.Status).To(Equal(status), conditionType+": "+condition.Message)
		g.Expect(condition.Reason).To(Equal(reason), conditionType+": "+condition.Message)
	}, timeout, interval).Should(Succeed())

	return condition
}

// reportArchiving writes the ContinuousArchiving condition that CloudNativePG
// reports about the write-ahead log uploads of the cluster, as it has stood
// since the given moment.
func reportArchiving(server *v1.DatabaseServer, status metav1.ConditionStatus, since metav1.Time) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: components.ClusterName(providerState(server))}
	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		meta.SetStatusCondition(&cluster.Status.Conditions, metav1.Condition{
			Type:    string(cnpgv1.ConditionContinuousArchiving),
			Status:  status,
			Reason:  "ContinuousArchivingFailing",
			Message: "unexpected failure invoking barman-cloud-wal-archive",
		})
		// CloudNativePG stamps the moment the uploads changed. A spec cannot
		// wait out the grace period, so it writes that moment itself.
		condition := meta.FindStatusCondition(
			cluster.Status.Conditions, string(cnpgv1.ConditionContinuousArchiving),
		)
		condition.LastTransitionTime = since
		g.Expect(k8sClient.Status().Update(ctx, &cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// archiveBucket creates a namespace of its own and a bucket contract in it. A
// server archives to a bucket contract of its own namespace, so a caller puts
// its server there too, for example with serverInBucketNamespace.
func archiveBucket() *v1.ObjectStorageConfig {
	GinkgoHelper()

	namespace := "dbs-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	})).To(Succeed())

	return bucketInNamespace(namespace)
}

// bucketInNamespace creates a bucket contract with static credentials, and
// the Secret those credentials live in, in a namespace that exists already.
// Each contract names a bucket of its own, so two of them describe two
// locations, which is what the archive history compares.
func bucketInNamespace(namespace string) *v1.ObjectStorageConfig {
	GinkgoHelper()

	name := "bucket-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Data: map[string][]byte{
			"accessKeyId":     []byte("minio-root"),
			"secretAccessKey": []byte("minio-secret"),
		},
	})).To(Succeed())

	bucket := &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3: &v1.S3Storage{
				BucketName: name,
				BasePath:   "clusters",
				Region:     "eu-west-1",
				Auth: v1.S3StorageAuth{
					Type: v1.ObjectStorageAuthTypeCredentials,
					Credentials: &v1.S3Credentials{
						SecretRef: v1.S3CredentialsSecretRef{
							Name:               name,
							AccessKeyIDKey:     "accessKeyId",
							SecretAccessKeyKey: "secretAccessKey",
						},
					},
				},
			},
		},
	}
	Expect(k8sClient.Create(ctx, bucket)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, bucket) })

	return bucket
}

var _ = Describe("CloudNativePG server controller", func() {
	It("runs a server without an archive and publishes its contract", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000001")

		expectCondition(server, v1.ConditionClusterReady, metav1.ConditionTrue)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)

		var contract v1.DatabaseServerConfig
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &contract,
		)).To(Succeed())
		Expect(contract.Spec.Host).To(Equal("camunda-rw." + server.Namespace + ".svc"))
		Expect(contract.Spec.Port).To(Equal(int32(5432)))
		Expect(contract.Spec.AdminCredentialsSecretRef.Name).To(Equal("camunda-superuser"))
		Expect(contract.Spec.PITR).NotTo(BeNil())
		Expect(contract.Spec.PITR.Enabled).To(BeFalse())

		// The typed read cannot tell an absent enabled from a false one, and
		// the CRD doc promises the published contract reads
		// pitr.enabled: false. The schema default is what puts it there.
		var raw unstructured.Unstructured
		raw.SetGroupVersionKind(v1.GroupVersion.WithKind("DatabaseServerConfig"))
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &raw,
		)).To(Succeed())
		pitr, found, err := unstructured.NestedMap(raw.Object, "spec", "pitr")
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(pitr).To(Equal(map[string]any{"enabled": false, "recovery": "external"}))

		// A server with no archive block has nothing to archive, so the
		// condition reports the component as disabled rather than failing.
		expectConditionReason(server, v1.ConditionArchiveReady, metav1.ConditionTrue, "Disabled")

		// A part the spec switched off is reported on its own condition and
		// never on Ready. The reason a reader sees for a server that runs is
		// Healthy, whether or not it archives and whether or not it scrapes.
		expectConditionReason(server, v1.ConditionMonitoringReady, metav1.ConditionTrue, "Disabled")
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)

		// A server with no archive takes no base backups, so reading them
		// every reconcile would be a cluster-wide read for nothing.
		Expect(backupLists.countIn(server.Namespace)).To(BeZero())
	})

	// CloudNativePG starts no instance pod without the ServiceAccount, and a
	// healthy server has nothing else that brings it back.
	It("puts back the ServiceAccount of a healthy server when it is deleted", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)

		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-postgres"}
		var account corev1.ServiceAccount
		Expect(k8sClient.Get(ctx, key, &account)).To(Succeed())
		Expect(k8sClient.Delete(ctx, &account)).To(Succeed())

		Eventually(func(g Gomega) {
			var restored corev1.ServiceAccount
			g.Expect(k8sClient.Get(ctx, key, &restored)).To(Succeed())
			g.Expect(restored.UID).NotTo(Equal(account.UID))
		}, timeout, interval).Should(Succeed())
	})

	It("takes over a ServiceAccount made beforehand and keeps its pull Secrets", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())
		Expect(k8sClient.Create(ctx, &corev1.ServiceAccount{
			ObjectMeta:       metav1.ObjectMeta{Name: "camunda-postgres", Namespace: namespace},
			ImagePullSecrets: []corev1.LocalObjectReference{{Name: "my-mirror-pull"}},
		})).To(Succeed())

		server := serverNamed(namespace, "camunda", "camunda", nil)

		Eventually(func(g Gomega) {
			var account corev1.ServiceAccount
			key := client.ObjectKey{Namespace: namespace, Name: "camunda-postgres"}
			g.Expect(k8sClient.Get(ctx, key, &account)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&account, reconciledServer(server))).To(BeTrue())
			g.Expect(account.ImagePullSecrets).To(ConsistOf(corev1.LocalObjectReference{Name: "my-mirror-pull"}))
		}, timeout, interval).Should(Succeed())
	})

	It("mirrors the system identifier and the cluster CloudNativePG reports", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000042")

		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(providerState(&latest).Cluster).To(Equal("camunda"))
			g.Expect(providerState(&latest).SystemIdentifier).To(Equal("7000000000000000042"))
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation))
		}, timeout, interval).Should(Succeed())
	})

	It("holds the first contract until CloudNativePG reports the server CA", func() {
		server := serverInNamespace(nil)
		writeCredentials(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		Expect(apierrors.IsNotFound(k8sClient.Get(ctx, contractKey(server), &v1.DatabaseServerConfig{}))).To(BeTrue())
	})

	It("holds the contract until CloudNativePG has written the superuser Secret", func() {
		server := serverInNamespace(nil)
		writeCertificates(server, server.Name)

		contract := expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, "Blocked")
		Expect(contract.Message).To(ContainSubstring("camunda-superuser"))

		var published v1.DatabaseServerConfig
		err := k8sClient.Get(ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &published)
		Expect(err).To(HaveOccurred(), "no contract before the credentials exist")

		writeSuperuserSecret(server)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
	})

	DescribeTable(
		"starts the immediate base backup when Barman runs on the primary", func(existing bool) {
			bucket := archiveBucket()
			archive := &components.Archive{ObjectStorageRef: bucket.Name, RetentionPeriodDays: 7}
			var server *v1.DatabaseServer
			if existing {
				server = serverInBucketNamespace(bucket, nil)
			} else {
				server = serverInBucketNamespace(bucket, archive)
			}
			writeSuperuserSecret(server)
			makeClusterHealthy(server, "7000000000000000001")

			key := client.ObjectKeyFromObject(server)
			cluster := mustCluster(Default, key)
			primary := server.Name + "-1"
			cluster.Status.CurrentPrimary = primary
			cluster.Status.TargetPrimary = primary
			cluster.Status.InstancesStatus = map[cnpgv1.PodStatus][]string{cnpgv1.PodHealthy: {primary}}
			Expect(k8sClient.Status().Update(ctx, cluster)).To(Succeed())

			pod := &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Name:      primary,
					Namespace: server.Namespace,
					Labels: map[string]string{
						components.CNPGClusterNameLabel: cluster.Name,
						cnpgPodRoleLabel:                cnpgInstanceRole,
					},
					OwnerReferences: []metav1.OwnerReference{
						*metav1.NewControllerRef(cluster, cnpgv1.SchemeGroupVersion.WithKind("Cluster")),
					},
				},
				Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "postgres", Image: "postgres:17"}}},
			}
			ready := corev1.PodStatus{
				Phase:      corev1.PodRunning,
				Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}},
			}
			if existing {
				old := pod.DeepCopy()
				Expect(k8sClient.Create(ctx, old)).To(Succeed())
				old.Status = ready
				Expect(k8sClient.Status().Update(ctx, old)).To(Succeed())
				setArchive(server, archive)
			}

			var schedule cnpgv1.ScheduledBackup
			Eventually(func(g Gomega) {
				g.Expect(mustCluster(g, key).Spec.Plugins).To(HaveLen(1))
				g.Expect(k8sClient.Get(ctx, key, &schedule)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			uid := schedule.UID

			By("keeping the first run pending even after CloudNativePG loads the plugin")
			cluster = mustCluster(Default, key)
			cluster.Status.PluginStatus = []cnpgv1.PluginStatus{{Name: components.BarmanPluginName, Version: "0.16.0"}}
			Expect(k8sClient.Status().Update(ctx, cluster)).To(Succeed())
			Consistently(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, &schedule)).To(Succeed())
				g.Expect(schedule.Spec.Suspend).To(HaveValue(BeTrue()))
				g.Expect(schedule.Spec.Immediate).To(HaveValue(BeTrue()))
			}, time.Second, interval).Should(Succeed())

			By("targeting the verified primary while a standby is starting")
			if existing {
				Expect(k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
			}
			pod.Spec.InitContainers = []corev1.Container{
				{
					Name:          barmanSidecarName,
					Image:         "barman:latest",
					RestartPolicy: new(corev1.ContainerRestartPolicyAlways),
				},
			}
			standby := pod.DeepCopy()
			standby.Name = server.Name + "-2"
			Expect(k8sClient.Create(ctx, standby)).To(Succeed())
			Expect(k8sClient.Create(ctx, pod)).To(Succeed())
			pod.Status = ready
			pod.Status.InitContainerStatuses = []corev1.ContainerStatus{{
				Name: barmanSidecarName, Ready: true, Started: new(true),
				State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
			}}
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, &schedule)).To(Succeed())
				g.Expect(schedule.UID).To(Equal(uid))
				g.Expect(schedule.Spec.Suspend).To(HaveValue(BeFalse()))
				g.Expect(schedule.Spec.Immediate).To(HaveValue(BeTrue()))
				g.Expect(schedule.Spec.Target).To(Equal(cnpgv1.BackupTargetPrimary))
			}, timeout, interval).Should(Succeed())

			By("returning later backups to the cluster policy on the same schedule")
			schedule.Status.LastCheckTime = new(metav1.Now())
			Expect(k8sClient.Status().Update(ctx, &schedule)).To(Succeed())
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, &schedule)).To(Succeed())
				g.Expect(schedule.UID).To(Equal(uid))
				g.Expect(schedule.Spec.Target).To(BeEmpty())
			}, timeout, interval).Should(Succeed())

			By("keeping the running schedule through a later pod replacement")
			Expect(k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
			reconcileAgain(server, 1)
			Expect(k8sClient.Get(ctx, key, &schedule)).To(Succeed())
			Expect(schedule.UID).To(Equal(uid))
			Expect(schedule.Spec.Suspend).To(HaveValue(BeFalse()))
		},
		Entry("when a running server enables archiving", true),
		Entry("when a new server starts with archiving", false),
	)

	It("archives to a bucket and reports the archive ready after the first base backup", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
			BaseBackupSchedule:  components.DefaultBaseBackupSchedule,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000002")

		var store barmanobjectstore.ObjectStore
		Eventually(func() error {
			return k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &store,
			)
		}, timeout, interval).Should(Succeed())
		Expect(store.Spec.Configuration.DestinationPath).To(Equal(
			"s3://" + bucket.Name + "/clusters/databaseserver/" + server.Namespace + "/" +
				components.ArchiveSegment(providerState(server)),
		))
		Expect(store.Spec.RetentionPolicy).To(Equal("30d"))

		var schedule cnpgv1.ScheduledBackup
		Eventually(func() error {
			return k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &schedule,
			)
		}, timeout, interval).Should(Succeed())
		Expect(schedule.Spec.Method).To(Equal(cnpgv1.BackupMethodPlugin))
		Expect(schedule.Spec.Immediate).To(HaveValue(BeTrue()))

		var cluster cnpgv1.Cluster
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cluster,
		)).To(Succeed())
		Expect(cluster.Spec.Plugins).To(HaveLen(1))
		Expect(cluster.Spec.Plugins[0].Parameters).To(HaveKeyWithValue("serverName", "camunda"))

		blocked := expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionFalse)
		Expect(blocked.Message).To(ContainSubstring("base backup"))

		// An archive the spec asks for takes part in Ready, so a server that
		// cannot be recovered to any point yet is not ready.
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, string(component.GuardBlocked))

		completedAt := metav1.NewTime(metav1.Now().Rfc3339Copy().Time)
		completeBaseBackup(server, "base", completedAt)

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)

		// Scraping is off here, and a part the spec switched off is reported
		// on its own condition and never on Ready.
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)

		var contract v1.DatabaseServerConfig
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &contract,
		)).To(Succeed())
		Expect(contract.Spec.PITR.Enabled).To(BeTrue())
		Expect(contract.Spec.PITR.RetentionPeriodDays).To(HaveValue(Equal(int32(30))))

		// The archive interval opens at the first base backup: nothing before
		// it can be recovered to.
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(providerState(&latest).Archive).NotTo(BeNil())
			g.Expect(providerState(&latest).Archive.History).To(HaveLen(1))
			g.Expect(providerState(&latest).Archive.History[0].ServerName).To(Equal("camunda"))
			g.Expect(providerState(&latest).Archive.History[0].From.Time).To(BeTemporally("==", completedAt.Time))
			g.Expect(providerState(&latest).Archive.History[0].To).To(BeNil())
		}, timeout, interval).Should(Succeed())

		Expect(backupLists.countIn(server.Namespace)).To(BeNumerically(">", 0))
	})

	It("holds the archive until a base backup of the archive plugin completes", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
			BaseBackupSchedule:  components.DefaultBaseBackupSchedule,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000012")

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionFalse)

		completeVolumeSnapshotBackup(server, "snapshot", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		// The snapshot recovers the volumes of one moment. It puts no base
		// backup in the bucket, so the archive still reaches no point and the
		// history stays empty.
		Consistently(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			archive := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionArchiveReady)
			g.Expect(archive).NotTo(BeNil())
			g.Expect(archive.Status).To(Equal(metav1.ConditionFalse), archive.Message)

			var history []components.ArchiveRecord
			if providerState(&latest).Archive != nil {
				history = providerState(&latest).Archive.History
			}
			g.Expect(history).To(BeEmpty())
		}, "2s", interval).Should(Succeed())

		completedAt := metav1.NewTime(metav1.Now().Rfc3339Copy().Time)
		completeBaseBackup(server, "base", completedAt)

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)

		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(providerState(&latest).Archive).NotTo(BeNil())
			g.Expect(providerState(&latest).Archive.History).To(HaveLen(1))
			g.Expect(providerState(&latest).Archive.History[0].From.Time).To(BeTemporally("==", completedAt.Time))
		}, timeout, interval).Should(Succeed())
	})

	It("closes the archive record when the archive block is removed", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000005")
		completeBaseBackup(server, "base", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(providerState(&latest).Archive).NotTo(BeNil())
			g.Expect(providerState(&latest).Archive.History).To(HaveLen(1))
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			applyArchive(&latest.Spec, nil)
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		// The record the server was writing closes, the list keeps it, and no
		// record is written again: the bucket still holds what it wrote.
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(providerState(&latest).Archive).NotTo(BeNil())
			g.Expect(providerState(&latest).Archive.History).To(HaveLen(1))
			g.Expect(providerState(&latest).Archive.History[0].To).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		expectConditionReason(server, v1.ConditionArchiveReady, metav1.ConditionTrue, "Disabled")

		Eventually(func(g Gomega) {
			var contract v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &contract,
			)).To(Succeed())
			g.Expect(contract.Spec.PITR).NotTo(BeNil())
			g.Expect(contract.Spec.PITR.Enabled).To(BeFalse())
		}, timeout, interval).Should(Succeed())

		// A closed record stays closed, and nothing reopens it.
		closed := archiveHistory(server)
		Consistently(func(g Gomega) {
			g.Expect(archiveHistory(server)).To(Equal(closed))
		}, time.Second, interval).Should(Succeed())
	})

	It("keeps the archive on the cluster while the server is suspended", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000006")

		archiveKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-archive"}
		clusterKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}

		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.Plugins).To(HaveLen(1))
			g.Expect(k8sClient.Get(ctx, archiveKey, &corev1.Secret{})).To(Succeed())
		}, timeout, interval).Should(Succeed())

		suspend(server)

		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Annotations).To(HaveKeyWithValue("cnpg.io/hibernation", "on"))
		}, timeout, interval).Should(Succeed())

		// The last write-ahead log segments archive while the instances go
		// away, so the plugin entry, the bucket settings, and the ObjectStore
		// all have to outlive the suspension.
		Consistently(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.Plugins).To(HaveLen(1))
			g.Expect(cluster.Spec.Plugins[0].Parameters).To(HaveKeyWithValue("serverName", "camunda"))
			g.Expect(k8sClient.Get(ctx, archiveKey, &corev1.Secret{})).To(Succeed())
			g.Expect(k8sClient.Get(ctx, clusterKey, &barmanobjectstore.ObjectStore{})).To(Succeed())
		}, 2*time.Second, interval).Should(Succeed())

		// The instances are gone, so a slot the schedule reaches would start a
		// backup that cannot run.
		Eventually(func(g Gomega) {
			var schedule cnpgv1.ScheduledBackup
			g.Expect(k8sClient.Get(ctx, clusterKey, &schedule)).To(Succeed())
			g.Expect(schedule.Spec.Suspend).To(HaveValue(BeTrue()))
		}, timeout, interval).Should(Succeed())

		// This server was suspended before its first base backup. That backup
		// can never complete now, so waiting on it would hold the server at
		// not ready for as long as the suspension lasts.
		hibernate(server)
		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, string(component.Suspended))
	})

	// The suspension a server reached is what makes its bucket stop mattering.
	// The suspension it merely asks for does not: its instances are still up,
	// and holding the reconcile there would leave them running under a Ready
	// that claims otherwise.
	It("reports a bucket that goes away before the instances are down", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000008")
		expectCondition(server, v1.ConditionClusterReady, metav1.ConditionTrue)

		suspend(server)
		Expect(k8sClient.Delete(ctx, bucket)).To(Succeed())

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(ready.Reason).To(Equal(v1.ReasonInvalidReference))
			g.Expect(ready.Message).To(ContainSubstring(bucket.Name))
		}, timeout, interval).Should(Succeed())
	})

	It("keeps Suspended when the bucket goes away after the instances are down", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000009")

		suspend(server)
		hibernate(server)

		// The reason, not the status: a suspension that is still running
		// reports PendingSuspension or Suspending, and both of those are True
		// as well. This spec is about the bucket going away after the
		// instances are down, so it waits for the suspension the server
		// reached rather than reading the reason once and asserting on it.
		expectConditionReason(
			server, v1.ConditionReady, metav1.ConditionTrue, string(component.Suspended),
		)

		Expect(k8sClient.Delete(ctx, bucket)).To(Succeed())

		// The server runs nothing, so the bucket matters again only when it
		// comes back. Nothing is rewritten in the meantime.
		clusterKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Consistently(func(g Gomega) {
			held := conditionOf(server, v1.ConditionReady)
			g.Expect(held).NotTo(BeNil())
			g.Expect(held.Status).To(Equal(metav1.ConditionTrue))
			g.Expect(held.Reason).To(Equal(string(component.Suspended)))
			g.Expect(k8sClient.Get(ctx, clusterKey, &barmanobjectstore.ObjectStore{})).To(Succeed())
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-archive"}, &corev1.Secret{},
			)).To(Succeed())
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("starts a new archive record when the archive comes back", func() {
		bucket := archiveBucket()
		archive := &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		}
		server := serverInBucketNamespace(bucket, archive)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000007")
		completeBaseBackup(server, "first", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			g.Expect(archiveHistory(server)).To(HaveLen(1))
		}, timeout, interval).Should(Succeed())

		setArchive(server, nil)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].To).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		closedAt := *archiveHistory(server)[0].To

		setArchive(server, archive)

		// The backups of the archive the server wrote before reach no point in
		// the new one, so the archive is not recoverable again until a base
		// backup of the new one completes.
		blocked := expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionFalse)
		Expect(blocked.Message).To(ContainSubstring("base backup"))
		Consistently(func(g Gomega) {
			g.Expect(archiveHistory(server)).To(HaveLen(1))
		}, time.Second, interval).Should(Succeed())

		reopenedAt := metav1.NewTime(closedAt.Add(5 * time.Second))
		completeBaseBackup(server, "second", reopenedAt)

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(2))
			g.Expect(history[0].To).NotTo(BeNil())
			g.Expect(history[1].ServerName).To(Equal("camunda"))
			g.Expect(history[1].From.Time).To(BeTemporally("==", reopenedAt.Time))
			g.Expect(history[1].To).To(BeNil())
		}, timeout, interval).Should(Succeed())
	})

	It("removes the previous contract after a rename even if the archive apply fails", func() {
		server, _ := archivingServer()
		old := contractKey(server)
		objectStoreApplies.refuse(server.Namespace)
		DeferCleanup(objectStoreApplies.allow, server.Namespace)
		renameContract(server, "camunda-renamed")
		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionFalse)

		Eventually(func(g Gomega) {
			var current v1.DatabaseServerConfig
			key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-renamed"}
			g.Expect(k8sClient.Get(ctx, key, &current)).To(Succeed())
			g.Expect(current.Spec.CASecretRef).NotTo(BeNil())
			g.Expect(k8sClient.Get(ctx, old, &v1.DatabaseServerConfig{})).
				To(MatchError(apierrors.IsNotFound, "not found"))
		}, timeout, interval).Should(Succeed())
	})

	It("removes the contract it published under the previous name", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000011")
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)

		renameContract(server, "camunda-renamed")

		// The contract of the previous name keeps its owner reference and its
		// pitr.recovery: operator declaration, so a PointInTimeRestore that
		// resolves through it asks a server that never reads it again.
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-renamed"},
				&v1.DatabaseServerConfig{},
			)).To(Succeed())
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"},
				&v1.DatabaseServerConfig{},
			)).To(MatchError(apierrors.IsNotFound, "not found"))
		}, timeout, interval).Should(Succeed())
	})

	It("leaves a contract it does not own where it is", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000014")
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)

		// A label alone cannot authorize deletion. Anyone can copy it.
		stranger := &v1.DatabaseServerConfig{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda-stranger",
				Namespace: server.Namespace,
				Labels:    map[string]string{labels.DatabaseServerKey: server.Name},
			},
			Spec: v1.DatabaseServerConfigSpec{
				Engine: v1.DatabaseEnginePostgres,
				Host:   "postgres.example.svc",
				Port:   5432,
				AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
					Name:        "somebody-elses",
					UsernameKey: "username",
					PasswordKey: "password",
				},
			},
		}
		Expect(k8sClient.Create(ctx, stranger)).To(Succeed())

		renameContract(server, "camunda-renamed")

		Eventually(func() error {
			return k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"},
				&v1.DatabaseServerConfig{},
			)
		}, timeout, interval).Should(MatchError(apierrors.IsNotFound, "not found"))

		Consistently(func() error {
			return k8sClient.Get(ctx, client.ObjectKeyFromObject(stranger), &v1.DatabaseServerConfig{})
		}, "2s", interval).Should(Succeed())
	})

	It("keeps the contract of the previous name until the new one is published", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000013")
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)

		// The contract component blocks on the superuser Secret, so nothing is
		// published under the new name while the Secret is away.
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      components.SuperuserSecretName(providerState(server)),
				Namespace: server.Namespace,
			},
		})).To(Succeed())
		renameContract(server, "camunda-renamed")

		expectCondition(server, v1.ConditionContractReady, metav1.ConditionFalse)

		// A sweep on that look leaves the server publishing nothing.
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"},
				&v1.DatabaseServerConfig{},
			)).To(Succeed())
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-renamed"},
				&v1.DatabaseServerConfig{},
			)).To(MatchError(apierrors.IsNotFound, "not found"))
		}, 2*time.Second, interval).Should(Succeed())

		By("sweeping once the new name is published")
		writeSuperuserSecret(server)
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-renamed"},
				&v1.DatabaseServerConfig{},
			)).To(Succeed())
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"},
				&v1.DatabaseServerConfig{},
			)).To(MatchError(apierrors.IsNotFound, "not found"))
		}, timeout, interval).Should(Succeed())
	})

	It("publishes nothing on a contract that another server holds", func() {
		owner := serverInNamespace(nil)
		writeSuperuserSecret(owner)
		expectCondition(owner, v1.ConditionContractReady, metav1.ConditionTrue)
		host := publishedContract(Default, owner).Spec.Host

		// The second server names the contract of the first, and its own
		// superuser Secret is there. Nothing but the guard keeps it off.
		second := serverNamed(owner.Namespace, "second", "camunda", nil)
		writeSuperuserSecret(second)

		taken := expectConditionReason(second, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)
		Expect(taken.Message).To(ContainSubstring(`DatabaseServer "camunda"`))
		Expect(conditionOf(second, v1.ConditionReady).Status).To(Equal(metav1.ConditionFalse))

		// The apply moves the owner reference, the label, and the endpoint
		// together, so a contract the second server wrote shows in all three.
		Consistently(func(g Gomega) {
			contract := publishedContract(g, owner)
			g.Expect(contract.Spec.Host).To(Equal(host))
			g.Expect(contract.Labels).To(HaveKeyWithValue(labels.DatabaseServerKey, "camunda"))
			g.Expect(metav1.IsControlledBy(contract, reconciledServer(owner))).To(BeTrue())
		}, 3*time.Second, interval).Should(Succeed())
	})

	It("publishes the contract once the server that held it is gone", func() {
		owner := serverInNamespace(nil)
		writeSuperuserSecret(owner)
		expectCondition(owner, v1.ConditionContractReady, metav1.ConditionTrue)

		second := serverNamed(owner.Namespace, "second", "camunda", nil)
		writeSuperuserSecret(second)
		expectCondition(second, v1.ConditionContractReady, metav1.ConditionFalse)

		By("deleting the server that holds the contract")
		ownerRef := metav1.GetControllerOf(publishedContract(Default, owner))
		Expect(ownerRef).NotTo(BeNil())
		Expect(k8sClient.Delete(ctx, owner)).To(Succeed())
		// envtest runs no garbage collector, so the spec deletes the contract
		// that the owner reference points at. A reconcile of the owner that
		// was in flight can write it once more, so the poll deletes that one
		// too.
		Eventually(func(g Gomega) {
			var stale v1.DatabaseServerConfig
			err := k8sClient.Get(ctx, contractKey(owner), &stale)
			if err == nil && metav1.IsControlledBy(&stale, &v1.DatabaseServer{
				ObjectMeta: metav1.ObjectMeta{UID: ownerRef.UID},
			}) {
				precondition := client.Preconditions{UID: &stale.UID}
				g.Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &stale, precondition))).To(Succeed())
			}

			condition := conditionOf(second, v1.ConditionContractReady)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Status).To(Equal(metav1.ConditionTrue), condition.Message)
			contract := publishedContract(g, second)
			g.Expect(metav1.IsControlledBy(contract, reconciledServer(second))).To(BeTrue())
			g.Expect(contract.Spec.Host).To(Equal("second-rw." + second.Namespace + ".svc"))
		}, timeout, interval).Should(Succeed())
	})

	// A DatabaseServerConfig that a person wrote is the bring-your-own-server
	// API: it names a PostgreSQL server the operator does not run. Taking it
	// over rewrites that endpoint and those credentials, and the owner
	// reference the apply leaves behind takes the contract with the server
	// when the server goes.
	It("publishes nothing on a contract that a person wrote for another server", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		external := externalContract(namespace)

		server := serverNamed(namespace, "camunda", "camunda", nil)
		// The contract is registered behind this Secret, so without it the
		// server reports the wait and never reaches the name at all.
		writeSuperuserSecret(server)

		taken := expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)
		Expect(taken.Message).To(ContainSubstring("no owner controls it"))

		By("naming the holder on Ready while the cluster still converges")
		Expect(conditionOf(server, v1.ConditionClusterReady).Reason).To(BeElementOf(
			string(component.AliveCreating), string(component.AliveUpdating),
		))
		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonContractTaken)
		Expect(ready.Message).To(Equal(taken.Message))

		key := client.ObjectKeyFromObject(external)
		Consistently(func(g Gomega) {
			var live v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, key, &live)).To(Succeed())
			g.Expect(live.Spec.Host).To(Equal("postgres.example.com"))
			g.Expect(live.Spec.AdminCredentialsSecretRef.Name).To(Equal("external-admin"))
			g.Expect(live.OwnerReferences).To(BeEmpty())
		}, 3*time.Second, interval).Should(Succeed())

		By("deleting the server that never published it")
		Expect(k8sClient.Delete(ctx, server)).To(Succeed())

		// An owner reference is what makes the garbage collector take the
		// contract with the server, and envtest runs no garbage collector, so
		// the reference is what this reads.
		Consistently(func(g Gomega) {
			var live v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, key, &live)).To(Succeed())
			g.Expect(live.OwnerReferences).To(BeEmpty())
		}, 2*time.Second, interval).Should(Succeed())
	})

	// A held cluster name withdraws the contract the server published, because
	// that contract names the endpoint and the superuser Secret of a database
	// the server does not own. A contract the server never published is not
	// its to withdraw, and removing that one deletes an external server's
	// contract on the way out.
	It("keeps a contract it never published while the cluster name is held too", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		external := externalContract(namespace)
		occupant := &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
			Spec: cnpgv1.ClusterSpec{
				Instances:            3,
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "8Gi"},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		server := serverNamed(namespace, "camunda", "camunda", nil)
		writeCredentials(server)

		taken := expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonContractTaken)

		By("naming the taken cluster on Ready, which wins over the taken contract")
		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		Expect(ready.Message).To(Equal(taken.Message))

		Consistently(func(g Gomega) {
			var live v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(external), &live)).To(Succeed())
			g.Expect(live.Spec.Host).To(Equal("postgres.example.com"))
			g.Expect(live.OwnerReferences).To(BeEmpty())
		}, 3*time.Second, interval).Should(Succeed())
	})

	It("leaves a standalone cluster alone when it takes the name during the first apply", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())
		occupant := &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
			Spec: cnpgv1.ClusterSpec{
				Instances: 1, ImageName: "postgres:18",
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "8Gi"},
			},
		}
		key := client.ObjectKeyFromObject(occupant)
		created := make(chan error, 1)
		objectStoreApplies.onClusterApply(func(target client.ObjectKey) {
			if target == key {
				objectStoreApplies.onClusterApply(nil)
				created <- k8sClient.Create(ctx, occupant)
			}
		})
		DeferCleanup(func() { objectStoreApplies.onClusterApply(nil) })

		server := serverNamed(namespace, "camunda", "camunda", nil)
		Eventually(created, timeout, interval).Should(Receive(BeNil()))
		Eventually(func(g Gomega) {
			live := mustCluster(g, key)
			g.Expect(live.Spec.ImageName).To(Equal(occupant.Spec.ImageName))
			g.Expect(live.OwnerReferences).To(BeEmpty())
			g.Expect(live.ResourceVersion).To(Equal(occupant.ResourceVersion))
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonClusterTaken))
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse))
		}, timeout, interval).Should(Succeed())
		Expect(k8sClient.Get(ctx, key, &v1.DatabaseServerConfig{})).To(MatchError(apierrors.IsNotFound, "not found"))
	})

	It("writes nothing on a CloudNativePG cluster that another server holds", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		// The cluster of a DatabaseServer takes the name of the server, so a
		// second server of that name in the namespace derives a name that is
		// already running a database. The occupant carries the label of the
		// server under test too, because a label is a value anybody can write
		// and it is not what says who owns a database.
		holder := serverNamed(namespace, "holder", "holder", nil)
		occupant := &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda",
				Namespace: namespace,
				Labels:    map[string]string{labels.DatabaseServerKey: "camunda"},
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: v1.GroupVersion.String(),
					Kind:       "DatabaseServer",
					Name:       holder.Name,
					UID:        reconciledServer(holder).UID,
					Controller: new(true),
				}},
			},
			Spec: cnpgv1.ClusterSpec{
				Instances:            3,
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "8Gi"},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		bucket := bucketInNamespace(namespace)
		server := serverNamed(namespace, "camunda", "camunda", &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		// CloudNativePG wrote this Secret for the occupant. Nothing but the
		// guard keeps the contract off the endpoint it belongs to.
		writeCredentials(server)

		taken := expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		Expect(taken.Message).To(ContainSubstring(`DatabaseServer "holder"`))
		Expect(conditionOf(server, v1.ConditionReady).Status).To(Equal(metav1.ConditionFalse))

		key := client.ObjectKey{Namespace: namespace, Name: "camunda"}
		Consistently(func(g Gomega) {
			// The apply rewrites the spec and takes the owner reference
			// together, so a write of this server shows in either.
			var live cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &live)).To(Succeed())
			g.Expect(live.Spec.Instances).To(Equal(3))
			g.Expect(live.Spec.StorageConfiguration.Size).To(Equal("8Gi"))
			g.Expect(metav1.IsControlledBy(&live, reconciledServer(holder))).To(BeTrue())

			// The contract sends every consumer to the database of the
			// holder, and the schedule copies that database into the bucket
			// of this server, so neither is published.
			g.Expect(k8sClient.Get(ctx, key, &v1.DatabaseServerConfig{})).
				To(MatchError(apierrors.IsNotFound, "not found"))
			g.Expect(k8sClient.Get(ctx, key, &cnpgv1.ScheduledBackup{})).
				To(MatchError(apierrors.IsNotFound, "not found"))

			// The ObjectStore describes the bucket rather than the cluster,
			// so it stays and the archive of the server keeps its settings.
			g.Expect(k8sClient.Get(ctx, key, &barmanobjectstore.ObjectStore{})).To(Succeed())
		}, 3*time.Second, interval).Should(Succeed())

		By("removing the cluster that holds the name")
		Expect(k8sClient.Delete(ctx, occupant)).To(Succeed())

		Eventually(func(g Gomega) {
			var live cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &live)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&live, reconciledServer(server))).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		writeCertificates(server, server.Name)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionClusterReady, metav1.ConditionTrue)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
	})

	It("leaves a cluster nothing controls alone while the server is suspended", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		// A cluster that nothing controls holds a database all the same, and the
		// guard refuses it while the server runs. A suspended component
		// evaluates no guard, and ocf blocks only on a controller of somebody
		// else, so this is the one the server has to be kept off by declining
		// the suspension itself.
		occupant := &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
			Spec: cnpgv1.ClusterSpec{
				Instances:            3,
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "8Gi"},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		server := &v1.DatabaseServer{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
			Spec: v1.DatabaseServerSpec{
				Class:                components.ShippedClass,
				Version:              "17",
				Size:                 serverSize(),
				Instances:            new(int32(1)),
				Storage:              &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
				DatabaseServerConfig: "camunda",
				Suspend:              true,
			},
		}
		createServer(server)

		taken := expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		Expect(taken.Message).To(ContainSubstring("no owner controls it"))

		// The suspension writes the hibernation annotation and the running apply
		// writes it off, so either one shows on the object of the other owner.
		key := client.ObjectKey{Namespace: namespace, Name: "camunda"}
		Consistently(func(g Gomega) {
			var live cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &live)).To(Succeed())
			g.Expect(live.Annotations).NotTo(HaveKey(cnpgcluster.HibernationAnnotation))
			g.Expect(live.Spec.Instances).To(Equal(3))
			g.Expect(live.Spec.StorageConfiguration.Size).To(Equal("8Gi"))
			g.Expect(metav1.GetControllerOf(&live)).To(BeNil())
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("withdraws what it published when another owner takes its cluster", func() {
		server, _ := archivingServer()

		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Expect(k8sClient.Get(ctx, key, &cnpgv1.ScheduledBackup{})).To(Succeed())
		Expect(publishedContract(Default, server).Spec.Host).To(Equal("camunda-rw." + server.Namespace + ".svc"))
		history := archiveHistory(server)
		Expect(history).To(HaveLen(1))

		// The state that a delete of the cluster and a create under the same
		// name leaves: the object of that name is there, and this server does
		// not control it.
		By("giving the cluster to another owner")
		stranger := serverNamed(server.Namespace, "stranger", "stranger", nil)
		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
			cluster.OwnerReferences = []metav1.OwnerReference{{
				APIVersion: v1.GroupVersion.String(),
				Kind:       "DatabaseServer",
				Name:       stranger.Name,
				UID:        reconciledServer(stranger).UID,
				Controller: new(true),
			}}
			g.Expect(k8sClient.Update(ctx, &cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		taken := expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		Expect(taken.Message).To(ContainSubstring(`DatabaseServer "stranger"`))

		// Both name the cluster of that name. The contract sends consumers to
		// it, and the schedule takes base backups of it into this bucket.
		By("removing the contract and the base backup schedule")
		expectGone(contractKey(server), &v1.DatabaseServerConfig{})
		expectGone(key, &cnpgv1.ScheduledBackup{})

		// The archive the server already wrote is still in the bucket, and
		// the record of it is what a later restore reads.
		Consistently(func(g Gomega) {
			g.Expect(archiveHistory(server)).To(Equal(history))
			g.Expect(k8sClient.Get(ctx, key, &barmanobjectstore.ObjectStore{})).To(Succeed())
			g.Expect(metav1.IsControlledBy(mustCluster(g, key), reconciledServer(stranger))).To(BeTrue())
		}, "2s", interval).Should(Succeed())

		By("giving the name back")
		Expect(k8sClient.Delete(ctx, &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: server.Namespace},
		})).To(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(metav1.IsControlledBy(mustCluster(g, key), reconciledServer(server))).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		writeCertificates(server, server.Name)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionClusterReady, metav1.ConditionTrue)
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		Expect(publishedContract(Default, server).Spec.Host).To(Equal("camunda-rw." + server.Namespace + ".svc"))
		Eventually(func() error {
			return k8sClient.Get(ctx, key, &cnpgv1.ScheduledBackup{})
		}, timeout, interval).Should(Succeed())
		Expect(archiveHistory(server)).To(Equal(history))
	})

	It("leaves a base backup schedule that another owner controls alone", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		// The schedule takes the name of the cluster, and the cluster takes the
		// name of the server, so a second server of that name derives a name
		// that already belongs to somebody. The cluster name itself is free
		// here: nothing but the block on the schedule keeps this server off it.
		holder := serverNamed(namespace, "holder", "holder", nil)
		occupant := &cnpgv1.ScheduledBackup{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda",
				Namespace: namespace,
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: v1.GroupVersion.String(),
					Kind:       "DatabaseServer",
					Name:       holder.Name,
					UID:        reconciledServer(holder).UID,
					Controller: new(true),
				}},
			},
			Spec: cnpgv1.ScheduledBackupSpec{
				Schedule: "0 0 5 * * *",
				Cluster:  cnpgv1.LocalObjectReference{Name: "holder"},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		bucket := bucketInNamespace(namespace)
		server := serverNamed(namespace, "camunda", "camunda", &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)

		blocked := expectConditionReason(
			server,
			v1.ConditionArchiveReady,
			metav1.ConditionFalse,
			string(component.GuardBlocked),
		)
		Expect(blocked.Message).To(ContainSubstring("controlled by DatabaseServer holder"))

		key := client.ObjectKey{Namespace: namespace, Name: "camunda"}
		Consistently(func(g Gomega) {
			// The apply rewrites the schedule and the cluster it names together
			// with the owner reference, so a write of this server shows in any
			// of the three.
			var live cnpgv1.ScheduledBackup
			g.Expect(k8sClient.Get(ctx, key, &live)).To(Succeed())
			g.Expect(live.Spec.Schedule).To(Equal("0 0 5 * * *"))
			g.Expect(live.Spec.Cluster.Name).To(Equal("holder"))
			g.Expect(metav1.IsControlledBy(&live, reconciledServer(holder))).To(BeTrue())
		}, 3*time.Second, interval).Should(Succeed())

		// Dropping the archive turns the component gate off, which removes
		// every object the component manages. The ObjectStore is this server's
		// and goes; the schedule of the other owner stays.
		By("removing the archive")
		setArchive(server, nil)

		expectConditionReason(server, v1.ConditionArchiveReady, metav1.ConditionTrue, "Disabled")
		expectGone(key, &barmanobjectstore.ObjectStore{})

		Consistently(func(g Gomega) {
			var live cnpgv1.ScheduledBackup
			g.Expect(k8sClient.Get(ctx, key, &live)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&live, reconciledServer(holder))).To(BeTrue())
		}, 3*time.Second, interval).Should(Succeed())
	})

	// A cloud binding names the ServiceAccount, so pods that ran under the
	// account of another owner would present an identity that is not theirs.
	It("writes no cluster under a ServiceAccount that another owner controls", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		holder := serverNamed(namespace, "holder", "holder", nil)
		occupant := &corev1.ServiceAccount{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda-postgres",
				Namespace: namespace,
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: v1.GroupVersion.String(),
					Kind:       "DatabaseServer",
					Name:       holder.Name,
					UID:        reconciledServer(holder).UID,
					Controller: new(true),
				}},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		server := serverNamed(namespace, "camunda", "camunda", nil)

		blocked := expectConditionReason(
			server,
			v1.ConditionClusterReady,
			metav1.ConditionFalse,
			string(component.GuardBlocked),
		)
		Expect(blocked.Message).To(ContainSubstring("controlled by DatabaseServer holder"))

		Consistently(func() bool {
			return apierrors.IsNotFound(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: namespace, Name: "camunda"}, &cnpgv1.Cluster{},
			))
		}, 3*time.Second, interval).Should(BeTrue())
	})

	// A healthy server has no retry timer, so only the removal of the account
	// can bring it back.
	It("takes its ServiceAccount back once another owner lets it go", func() {
		server, _ := archivingServer()
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)

		holder := serverNamed(server.Namespace, "holder", "holder", nil)
		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-postgres"}
		Eventually(func(g Gomega) {
			var account corev1.ServiceAccount
			g.Expect(k8sClient.Get(ctx, key, &account)).To(Succeed())
			account.OwnerReferences = []metav1.OwnerReference{{
				APIVersion: v1.GroupVersion.String(),
				Kind:       "DatabaseServer",
				Name:       holder.Name,
				UID:        reconciledServer(holder).UID,
				Controller: new(true),
			}}
			g.Expect(k8sClient.Update(ctx, &account)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		expectConditionReason(
			server, v1.ConditionClusterReady, metav1.ConditionFalse, string(component.GuardBlocked),
		)

		By("rotating the archive credentials while the account blocks the cluster apply")
		secretKey := client.ObjectKey{Namespace: server.Namespace, Name: server.Spec.BackupStorage.ObjectStorageRef}
		var source corev1.Secret
		Expect(k8sClient.Get(ctx, secretKey, &source)).To(Succeed())
		source.Data["secretAccessKey"] = []byte("rotated-secret")
		Expect(k8sClient.Update(ctx, &source)).To(Succeed())

		secretKey.Name = components.ArchiveSecretName(providerState(server))
		Eventually(func(g Gomega) {
			var archive corev1.Secret
			g.Expect(k8sClient.Get(ctx, secretKey, &archive)).To(Succeed())
			g.Expect(archive.Data["secretAccessKey"]).To(Equal(source.Data["secretAccessKey"]))
			g.Expect(conditionOf(server, v1.ConditionReady).Reason).To(Equal(string(component.GuardBlocked)))
		}, timeout, interval).Should(Succeed())

		var taken corev1.ServiceAccount
		Expect(k8sClient.Get(ctx, key, &taken)).To(Succeed())
		Expect(k8sClient.Delete(ctx, &taken)).To(Succeed())

		expectCondition(server, v1.ConditionClusterReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			var account corev1.ServiceAccount
			g.Expect(k8sClient.Get(ctx, key, &account)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&account, reconciledServer(server))).To(BeTrue())
		}, timeout, interval).Should(Succeed())
	})

	It("keeps the cluster off an archive store that another owner controls", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		// The ObjectStore takes the name of the server, so a second server of
		// that name derives an object somebody already holds. The cluster name
		// is free here. The block on the apply keeps the object whole, and
		// nothing but this read keeps the cluster of this server off it: the
		// archive plugin entry names the ObjectStore, and CloudNativePG writes
		// the write-ahead log through whatever object holds the name.
		holder := serverNamed(namespace, "holder", "holder", nil)
		occupant := &barmanobjectstore.ObjectStore{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda",
				Namespace: namespace,
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: v1.GroupVersion.String(),
					Kind:       "DatabaseServer",
					Name:       holder.Name,
					UID:        reconciledServer(holder).UID,
					Controller: new(true),
				}},
			},
			Spec: barmanobjectstore.ObjectStoreSpec{
				Configuration: barmanobjectstore.BarmanObjectStoreConfiguration{
					DestinationPath: "s3://holder-bucket/holder",
				},
				RetentionPolicy: "7d",
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		bucket := bucketInNamespace(namespace)
		server := serverNamed(namespace, "camunda", "camunda", &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)

		taken := expectConditionReason(server, v1.ConditionArchiveReady, metav1.ConditionFalse, v1.ReasonArchiveTaken)
		Expect(taken.Message).To(ContainSubstring(`DatabaseServer "holder"`))
		Expect(conditionOf(server, v1.ConditionReady).Status).To(Equal(metav1.ConditionFalse))

		By("naming the holder on Ready while the cluster still converges")
		Expect(conditionOf(server, v1.ConditionClusterReady).Reason).To(BeElementOf(
			string(component.AliveCreating), string(component.AliveUpdating),
		))
		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonArchiveTaken)
		Expect(ready.Message).To(Equal(taken.Message))

		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)
		key := client.ObjectKey{Namespace: namespace, Name: "camunda"}
		Consistently(func(g Gomega) {
			// No plugin entry, so no write-ahead log of this server reaches
			// the bucket of the holder.
			g.Expect(mustCluster(g, key).Spec.Plugins).To(BeEmpty())

			// The schedule takes its base backups through that same entry, so
			// it goes with it.
			g.Expect(k8sClient.Get(ctx, key, &cnpgv1.ScheduledBackup{})).
				To(MatchError(apierrors.IsNotFound, "not found"))

			// The contract stands. The endpoint and the credentials are this
			// server's own, and the server declares no point to roll back to.
			pitr := publishedContract(g, server).Spec.PITR
			g.Expect(pitr).NotTo(BeNil())
			g.Expect(pitr.Enabled).To(BeFalse())
			g.Expect(pitr.Recovery).To(Equal(v1.RecoveryModeExternal))

			// The apply rewrites the destination and the retention together
			// with the owner reference, so a write of this server shows in any
			// of the three.
			var live barmanobjectstore.ObjectStore
			g.Expect(k8sClient.Get(ctx, key, &live)).To(Succeed())
			g.Expect(live.Spec.Configuration.DestinationPath).To(Equal("s3://holder-bucket/holder"))
			g.Expect(live.Spec.RetentionPolicy).To(Equal("7d"))
			g.Expect(metav1.IsControlledBy(&live, reconciledServer(holder))).To(BeTrue())
		}, 3*time.Second, interval).Should(Succeed())

		By("removing the ObjectStore that holds the name")
		Expect(k8sClient.Delete(ctx, occupant)).To(Succeed())

		Eventually(func(g Gomega) {
			plugins := mustCluster(g, key).Spec.Plugins
			g.Expect(plugins).To(HaveLen(1))
			g.Expect(plugins[0].Parameters).To(HaveKeyWithValue("barmanObjectName", "camunda"))
			g.Expect(k8sClient.Get(ctx, key, &cnpgv1.ScheduledBackup{})).To(Succeed())
		}, timeout, interval).Should(Succeed())

		// The archive then waits on its first base backup, which is where
		// every archiving server starts. ArchiveReady is False on both sides
		// of that move, so the reason is what the wait reads.
		blocked := expectConditionReason(
			server,
			v1.ConditionArchiveReady,
			metav1.ConditionFalse,
			string(component.GuardBlocked),
		)
		Expect(blocked.Message).To(ContainSubstring("base backup"))

		makeClusterHealthy(server, "7000000000000000003")
		completeBaseBackup(server, "base-1", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.PITR.Enabled).To(BeTrue())
		}, timeout, interval).Should(Succeed())
	})

	// The archive keeps every point it received, and it reaches none after the
	// uploads stopped. A server that reports Healthy while the write-ahead log
	// goes nowhere is a server whose recent points are gone.
	It("turns the archive False while the write-ahead log uploads fail", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000031")
		completeBaseBackup(server, "first", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)

		By("failing the uploads for longer than the grace period")
		stoppedAt := metav1.NewTime(
			metav1.Now().Rfc3339Copy().Add(-2 * components.ArchiveOutageGracePeriod),
		)
		reportArchiving(server, metav1.ConditionFalse, stoppedAt)

		failing := expectConditionReason(
			server, v1.ConditionArchiveReady, metav1.ConditionFalse, v1.ReasonArchiveFailing,
		)
		Expect(failing.Message).To(ContainSubstring("ContinuousArchivingFailing"))
		Expect(failing.Message).To(ContainSubstring("barman-cloud-wal-archive"))

		ready := expectCondition(server, v1.ConditionReady, metav1.ConditionFalse)
		Expect(ready.Reason).To(Equal(v1.ReasonArchiveFailing), ready.Message)

		// The open record stops advertising the points the archive never
		// received.
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].UnverifiedFrom).NotTo(BeNil())
			g.Expect(history[0].UnverifiedFrom.Time).To(BeTemporally("==", stoppedAt.Time))
		}, timeout, interval).Should(Succeed())

		By("running the uploads again")
		reportArchiving(server, metav1.ConditionTrue, metav1.Now())

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)

		// The plugin uploads the segments it held back, so the whole interval
		// can be reached again.
		Eventually(func(g Gomega) {
			g.Expect(archiveHistory(server)[0].UnverifiedFrom).To(BeNil())
		}, timeout, interval).Should(Succeed())
	})

	// CloudNativePG reports the condition on the first upload that fails, and
	// the plugin uploads that segment again. A server that reported every one
	// of them would report an archive that is running.
	It("keeps the archive True while a failed upload is inside the grace period", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000032")
		completeBaseBackup(server, "first", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)

		reportArchiving(server, metav1.ConditionFalse, metav1.Now())

		Consistently(func(g Gomega) {
			condition := conditionOf(server, v1.ConditionArchiveReady)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Status).To(Equal(metav1.ConditionTrue), condition.Message)
			g.Expect(archiveHistory(server)[0].UnverifiedFrom).To(BeNil())
		}, 3*time.Second, interval).Should(Succeed())
	})

	It("starts a new archive record when the bucket changes", func() {
		first := archiveBucket()
		server := serverInBucketNamespace(first, &components.Archive{
			ObjectStorageRef:    first.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000010")
		completeBaseBackup(server, "first", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].ObjectStorageRef).To(Equal(first.Name))
		}, timeout, interval).Should(Succeed())

		// The second contract must live where the server resolves it: its own
		// namespace, the same one the first contract lives in.
		second := bucketInNamespace(server.Namespace)
		setArchive(server, &components.Archive{
			ObjectStorageRef:    second.Name,
			RetentionPeriodDays: 30,
		})

		// The interval of the first bucket ends where the second one starts,
		// so a restore of a point inside it knows which bucket holds it.
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].ObjectStorageRef).To(Equal(first.Name))
			g.Expect(history[0].To).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		closedAt := *archiveHistory(server)[0].To

		// A base backup that was already running when the bucket moved keeps
		// the destination it started with, so its object lands in the bucket
		// the server left. Its end falls after the close, and the new interval
		// must not open on it. Only a backup that began after the close does.
		straddlingStart := metav1.NewTime(closedAt.Add(-2 * time.Second))
		completeBaseBackupBetween(
			server, "straddling", &straddlingStart, metav1.NewTime(closedAt.Add(2*time.Second)),
		)

		// A backup that recorded no start sits on neither side of the close.
		// It can have been running in the bucket the server left, so it opens
		// nothing either.
		completeBaseBackupBetween(
			server, "no-start", nil, metav1.NewTime(closedAt.Add(3*time.Second)),
		)

		// The new bucket holds no base backup yet, so no point in it can be
		// reached and no record of it opens.
		blocked := expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionFalse)
		Expect(blocked.Message).To(ContainSubstring("base backup"))
		Consistently(func(g Gomega) {
			g.Expect(archiveHistory(server)).To(HaveLen(1))
		}, 2*time.Second, interval).Should(Succeed())

		openedAt := metav1.NewTime(closedAt.Add(5 * time.Second))
		completeBaseBackup(server, "second", openedAt)

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(2))
			g.Expect(history[1].ServerName).To(Equal("camunda"))
			g.Expect(history[1].ObjectStorageRef).To(Equal(second.Name))
			g.Expect(history[1].From.Time).To(BeTemporally("==", openedAt.Time))
			g.Expect(history[1].To).To(BeNil())
		}, timeout, interval).Should(Succeed())
	})

	// The bucket change and the guard on the archive land in one reconcile. A
	// boundary that waits for the recorded close is not moved yet on that
	// reconcile, so a base backup of the bucket the server leaves reports the
	// new archive ready, and the status write that closes the record carries
	// that ready with it.
	It("blocks the new archive while only the bucket it left holds a base backup", func() {
		first := archiveBucket()
		server := serverInBucketNamespace(first, &components.Archive{
			ObjectStorageRef:    first.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000018")
		completeBaseBackup(server, "first", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)

		second := bucketInNamespace(server.Namespace)
		setArchive(server, &components.Archive{
			ObjectStorageRef:    second.Name,
			RetentionPeriodDays: 30,
		})

		// Every status the server writes from the close onwards reports the
		// archive of the new bucket, which holds nothing.
		Consistently(func(g Gomega) {
			latest := reconciledServer(server)
			if providerState(latest).Archive == nil || providerState(latest).Archive.History[0].To == nil {
				return
			}
			ready := meta.FindStatusCondition(latest.Status.Conditions, v1.ConditionArchiveReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse), ready.Message)
			g.Expect(providerState(latest).Archive.History).To(HaveLen(1))
		}, 3*time.Second, "5ms").Should(Succeed())

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionFalse)
	})

	// The name of an ObjectStorageConfig says nothing about where the objects
	// are: it can be edited in place, and a delete and create keeps the name.
	// The interval is compared by the location it was written to.
	It("closes the record when the bucket moves under one ObjectStorageConfig", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000020")
		completeBaseBackup(server, "first", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].Location).To(ContainSubstring("s3://" + bucket.Name + "/"))
		}, timeout, interval).Should(Succeed())

		By("moving the bucket the ObjectStorageConfig names")
		moved := bucket.Name + "-moved"
		moveBucket(bucket, moved)

		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].To).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		closedAt := *archiveHistory(server)[0].To

		blocked := expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionFalse)
		Expect(blocked.Message).To(ContainSubstring("base backup"))

		// The reconcile that closes the record also applies the ObjectStore of
		// the new location. The boundary is read after that, so a base backup
		// that began while the old one still stood is behind it.
		var store barmanobjectstore.ObjectStore
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &store,
			)).To(Succeed())
			g.Expect(store.Spec.Configuration.DestinationPath).To(ContainSubstring("s3://" + moved + "/"))
		}, timeout, interval).Should(Succeed())

		By("opening a record of the new location on the next base backup")
		openedStart := metav1.NewTime(closedAt.Add(time.Second))
		completeBaseBackupBetween(
			server, "after-move", &openedStart, metav1.NewTime(closedAt.Add(2*time.Second)),
		)

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(2))
			// The contract still carries the name it always had.
			g.Expect(history[1].ObjectStorageRef).To(Equal(bucket.Name))
			g.Expect(history[1].Location).To(ContainSubstring("s3://" + moved + "/"))
		}, timeout, interval).Should(Succeed())
	})

	// The ObjectStore is what puts the archive in the new place. Until the
	// apply of it lands, the plugin writes where it wrote before, so a record
	// closed at the move would credit the objects of the old bucket to the new
	// one and a restore of that window would read a bucket that holds nothing.
	It("closes no record while the ObjectStore of the new bucket cannot be applied", func() {
		first := archiveBucket()
		server := serverInBucketNamespace(first, &components.Archive{
			ObjectStorageRef:    first.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000030")
		completeBaseBackup(server, "first", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].ObjectStorageRef).To(Equal(first.Name))
		}, timeout, interval).Should(Succeed())

		By("moving the bucket while every ObjectStore apply fails")
		objectStoreApplies.refuse(server.Namespace)
		DeferCleanup(func() { objectStoreApplies.allow(server.Namespace) })

		second := bucketInNamespace(server.Namespace)
		setArchive(server, &components.Archive{
			ObjectStorageRef:    second.Name,
			RetentionPeriodDays: 30,
		})

		// A base backup that completes in this window writes to the bucket the
		// ObjectStore still names, which is the one the open record holds.
		completeBaseBackup(server, "during", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		Consistently(func(g Gomega) {
			archive := providerState(reconciledServer(server)).Archive
			g.Expect(archive).NotTo(BeNil())
			g.Expect(archive.History).To(HaveLen(1))
			g.Expect(archive.History[0].ObjectStorageRef).To(Equal(first.Name))
			g.Expect(archive.History[0].To).To(BeNil())
			g.Expect(archive.Boundary).To(BeNil())
		}, 3*time.Second, interval).Should(Succeed())

		var store barmanobjectstore.ObjectStore
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &store,
		)).To(Succeed())
		Expect(store.Spec.Configuration.DestinationPath).To(ContainSubstring("s3://" + first.Name + "/"))

		By("closing the record once the apply lands")
		objectStoreApplies.allow(server.Namespace)
		reconcileAgain(server, 1)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &store,
			)).To(Succeed())
			g.Expect(store.Spec.Configuration.DestinationPath).
				To(ContainSubstring("s3://" + second.Name + "/"))

			archive := providerState(reconciledServer(server)).Archive
			g.Expect(archive.History).To(HaveLen(1))
			g.Expect(archive.History[0].To).NotTo(BeNil())
			g.Expect(archive.Boundary).NotTo(BeNil())
			g.Expect(archive.Boundary.ObjectStorageRef).To(Equal(second.Name))
		}, timeout, interval).Should(Succeed())
	})

	// Removing spec.archive closes every record, so a re-enable elsewhere finds
	// nothing open to close. The move has nowhere to live but
	// status.archive.boundary, and without it the server accepts any backup
	// that began after the old close, including one still writing to the
	// location it left.
	It("keeps the boundary of an archive re-enabled on another location", func() {
		first := archiveBucket()
		server := serverInBucketNamespace(first, &components.Archive{
			ObjectStorageRef:    first.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000019")
		completeBaseBackup(server, "first", metav1.NewTime(metav1.Now().Rfc3339Copy().Time))

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)

		By("closing the record when the archive is removed")
		setArchive(server, nil)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].To).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		closedAt := *archiveHistory(server)[0].To

		// status.archive stamps whole seconds, so the close and the move land
		// in one second unless the spec separates them. A backup that began
		// after the close and before the move needs them apart.
		time.Sleep(1500 * time.Millisecond)

		By("recording the move when the archive comes back on another location")
		second := bucketInNamespace(server.Namespace)
		setArchive(server, &components.Archive{
			ObjectStorageRef:    second.Name,
			RetentionPeriodDays: 30,
		})

		var movedAt metav1.Time
		Eventually(func(g Gomega) {
			boundary := providerState(reconciledServer(server)).Archive.Boundary
			g.Expect(boundary).NotTo(BeNil())
			g.Expect(boundary.ObjectStorageRef).To(Equal(second.Name))
			movedAt = boundary.At
		}, timeout, interval).Should(Succeed())
		Expect(movedAt.Time).To(BeTemporally(">=", closedAt.Add(time.Second)))

		By("refusing a backup that began before the move")
		inFlightStart := metav1.NewTime(closedAt.Add(time.Second))
		completeBaseBackupBetween(
			server, "in-flight", &inFlightStart, metav1.NewTime(movedAt.Add(2*time.Second)),
		)
		blocked := expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionFalse)
		Expect(blocked.Message).To(ContainSubstring("base backup"))
		Consistently(func(g Gomega) {
			g.Expect(archiveHistory(server)).To(HaveLen(1))
		}, 2*time.Second, interval).Should(Succeed())

		By("opening the record on a backup that began after it")
		openedStart := metav1.NewTime(movedAt.Add(5 * time.Second))
		completeBaseBackupBetween(
			server, "after-move", &openedStart, metav1.NewTime(movedAt.Add(6*time.Second)),
		)

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			latest := reconciledServer(server)
			g.Expect(providerState(latest).Archive.History).To(HaveLen(2))
			g.Expect(providerState(latest).Archive.History[1].ObjectStorageRef).To(Equal(second.Name))
			g.Expect(providerState(latest).Archive.History[1].Location).To(ContainSubstring(second.Name))
			// The record holds the move from here on.
			g.Expect(providerState(latest).Archive.Boundary).To(BeNil())
		}, timeout, interval).Should(Succeed())
	})

	// status.startedAt is optional on a CloudNativePG Backup. The first archive
	// of a server has no boundary to place a backup against, so a completed
	// backup counts by its end rather than being left out for good.
	It("opens the first archive record on a backup that recorded no start", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000016")

		at := metav1.NewTime(metav1.Now().Rfc3339Copy().Time)
		completeBaseBackupBetween(server, "no-start", nil, at)

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].ObjectStorageRef).To(Equal(bucket.Name))
			g.Expect(history[0].From.Time).To(BeTemporally("==", at.Time))
		}, timeout, interval).Should(Succeed())
	})

	// A server that never converged has no honest condition to keep, so a
	// dangling reference under it must be reported rather than tolerated.
	It("reports a dangling bucket on a server created suspended", func() {
		server := serverInNamespace(&components.Archive{
			ObjectStorageRef:    "no-such-bucket",
			RetentionPeriodDays: 30,
		})
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			latest.Spec.Suspend = true
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(ready.Reason).To(Equal(v1.ReasonInvalidReference))
			g.Expect(ready.Message).To(ContainSubstring("no-such-bucket"))
		}, timeout, interval).Should(Succeed())
	})

	// The pattern on the field cannot compare the two ends of a range, so a
	// range that reads downward passes admission. CloudNativePG refuses the
	// ScheduledBackup it reaches, which stops base backups while the contract
	// goes on advertising point-in-time recovery.
	It("reports ClassNotAccepted for a base backup schedule that CloudNativePG refuses", func() {
		settings := &providersv1.CloudNativePGSettings{
			ObjectMeta: metav1.ObjectMeta{Name: "dbss-" + utilrand.String(8)},
			Spec: providersv1.CloudNativePGSettingsSpec{
				Archive: &providersv1.CloudNativePGArchive{BaseBackupSchedule: "0 0 2 * * FRI-MON"},
			},
		}
		Expect(k8sClient.Create(ctx, settings)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })
		class := classOf(settings)

		bucket := archiveBucket()
		server := &v1.DatabaseServer{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: bucket.Namespace},
			Spec: v1.DatabaseServerSpec{
				Class:                class.Name,
				Version:              "17",
				Size:                 serverSize(),
				Storage:              &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
				DatabaseServerConfig: "camunda",
			},
		}
		applyArchive(&server.Spec, &components.Archive{ObjectStorageRef: bucket.Name, RetentionPeriodDays: 30})
		createServer(server)

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(ready.Reason).To(Equal(v1.ReasonClassNotAccepted))
			g.Expect(ready.Message).To(ContainSubstring("0 0 2 * * FRI-MON"))
		}, timeout, interval).Should(Succeed())

		// The refusal comes before anything is applied, so no schedule of that
		// server reaches the cluster at all.
		key := client.ObjectKey{Namespace: server.Namespace, Name: server.Name}
		Consistently(func(g Gomega) {
			err := k8sClient.Get(ctx, key, &cnpgv1.ScheduledBackup{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "the schedule was applied")
		}, "1s", interval).Should(Succeed())
	})

	// Admission cannot catch this shrink. The CEL transition rule binds
	// storage.size, and a volume that grew outside the spec never touches it.
	It("keeps a data volume that grew beyond storage.size", func() {
		server, _, _ := serverOnSettings("")
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000009")

		clusterKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.StorageConfiguration.Size).To(Equal(settingsStorageSize))
		}, timeout, interval).Should(Succeed())

		boundClaim(server.Namespace, "camunda-1", "20Gi")

		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.StorageConfiguration.Size).To(Equal("20Gi"))
		}, timeout, interval).Should(Succeed())

		// CloudNativePG refuses a cluster whose storage is smaller than the
		// one it applied, so a server that let the smaller size through stops
		// converging.
		Consistently(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.StorageConfiguration.Size).To(Equal("20Gi"))
		}, 2*time.Second, interval).Should(Succeed())

		ready := conditionOf(server, v1.ConditionReady)
		Expect(ready).NotTo(BeNil())
		Expect(ready.Reason).NotTo(Equal(v1.ReasonInvalidReference))
	})

	// The write-ahead log volume is measured on its own. A clamp that read the
	// data claims for it raises walStorageSize to the data size, which is
	// larger here on purpose.
	It("keeps the applied write-ahead log size when the settings lower it", func() {
		server, settings, _ := serverOnSettings("4Gi")
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000012")

		clusterKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.WalStorage).NotTo(BeNil())
			g.Expect(cluster.Spec.WalStorage.Size).To(Equal("4Gi"))
		}, timeout, interval).Should(Succeed())

		updateSettings(settings, func(s *providersv1.CloudNativePGSettings) {
			s.Spec.WALStorageSize = new(resource.MustParse("1Gi"))
		})

		expectShrinkWarning(server, "walStorageSize of the settings")
		expectOneEventPerRequest(
			server, clusterKey, eventReasonStorageShrinkIgnored, components.RequestedWALStorageSizeAnnotation, "1Gi",
		)

		Consistently(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.WalStorage).NotTo(BeNil())
			g.Expect(cluster.Spec.WalStorage.Size).To(Equal("4Gi"))
			g.Expect(cluster.Spec.StorageConfiguration.Size).To(Equal(settingsStorageSize))
		}, 2*time.Second, interval).Should(Succeed())

		ready := conditionOf(server, v1.ConditionReady)
		Expect(ready).NotTo(BeNil())
		Expect(ready.Reason).NotTo(Equal(v1.ReasonInvalidReference))
	})

	// CloudNativePG refuses a cluster that gives up its write-ahead log volume,
	// with "walStorage cannot be disabled once configured". Settings that
	// clear the field must therefore not reach it.
	It("keeps the write-ahead log volume that the settings try to remove", func() {
		server, settings, _ := serverOnSettings("4Gi")
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000015")

		clusterKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.WalStorage).NotTo(BeNil())
			g.Expect(cluster.Spec.WalStorage.Size).To(Equal("4Gi"))
		}, timeout, interval).Should(Succeed())

		updateSettings(settings, func(s *providersv1.CloudNativePGSettings) {
			s.Spec.WALStorageSize = nil
		})

		Eventually(func(g Gomega) {
			var recorded corev1.EventList
			g.Expect(k8sClient.List(ctx, &recorded, client.InNamespace(server.Namespace))).To(Succeed())
			g.Expect(recorded.Items).To(ContainElement(SatisfyAll(
				HaveField("Reason", "WALStorageKept"),
				HaveField("InvolvedObject.Name", server.Name),
				HaveField("Type", corev1.EventTypeWarning),
			)))
		}, timeout, interval).Should(Succeed())
		expectOneEventPerRequest(
			server, clusterKey, eventReasonWALStorageKept, components.RequestedWALStorageSizeAnnotation, "",
		)

		Consistently(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.WalStorage).NotTo(BeNil())
			g.Expect(cluster.Spec.WalStorage.Size).To(Equal("4Gi"))
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("runs the major that the release names, with the shape of the settings", func() {
		server, _, _ := serverOnSettings("")
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000018")

		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)

		var cluster cnpgv1.Cluster
		clusterKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
		Expect(cluster.Spec.ImageName).To(HaveSuffix(":17"))
		Expect(cluster.Spec.Instances).To(Equal(1))

		By("publishing it in status.version, which the Version column reads")
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(latest.Status.Version).To(Equal("17"))
		}, timeout, interval).Should(Succeed())
	})

	DescribeTable(
		"keeps the initial major", func(management, suspended bool) {
			name := "dbsr-" + utilrand.String(8)
			release := &v1.CamundaRelease{
				ObjectMeta: metav1.ObjectMeta{Name: name},
				Spec:       v1.CamundaReleaseSpec{Version: "8.9.18"},
			}
			plane := &v1.CamundaManagementRelease{
				ObjectMeta: metav1.ObjectMeta{Name: name},
				Spec:       v1.CamundaManagementReleaseSpec{Identity: v1.ManagementAppRelease{Version: "8.10.7"}},
			}
			var source client.Object = release
			orchestrationRef, managementRef := name, ""
			if management {
				source = plane
				orchestrationRef, managementRef = "", name
			}
			server := serverWithVersion("", orchestrationRef, managementRef, suspended)
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
			Expect(conditionOf(server, v1.ConditionReady).Message).To(ContainSubstring(name))

			By("waiting for the release to supply a default")
			Expect(k8sClient.Create(ctx, source)).To(Succeed())
			DeferCleanup(func() { _ = k8sClient.Delete(ctx, source) })
			reconcileAgain(server, 1)
			expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
			key := client.ObjectKeyFromObject(server)
			var cluster cnpgv1.Cluster
			Expect(apierrors.IsNotFound(k8sClient.Get(ctx, key, &cluster))).To(BeTrue())

			setDefault := func(major string) {
				release.Spec.DatabaseServer = &v1.ReleaseDatabaseServerSpec{Version: major}
				plane.Spec.DatabaseServer = &v1.ManagementDatabaseRelease{Version: major}
				Expect(k8sClient.Update(ctx, source)).To(Succeed())
			}
			setDefault("17")
			Eventually(func() error { return k8sClient.Get(ctx, key, &cluster) }, timeout, interval).Should(Succeed())
			Expect(cluster.Spec.ImageName).To(HaveSuffix(":17"))

			By("changing the default before the first pod starts")
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
				cluster.Status.PGDataImageInfo = &cnpgv1.ImageInfo{Image: cluster.Spec.ImageName, MajorVersion: 17}
				g.Expect(k8sClient.Status().Update(ctx, &cluster)).To(Succeed())
			}, timeout, interval).Should(Succeed())
			setDefault("18")
			reconcileAgain(server, 2)
			Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
			Expect(cluster.Spec.ImageName).To(HaveSuffix(":17"))
			latest := reconciledServer(server)
			Expect(latest.Status.InitialVersion).To(Equal("17"))
			Expect(latest.Status.InitialVersionExplicit).To(BeFalse())
			Expect(latest.Status.Version).To(BeEmpty())
			Expect(latest.Spec.Version).To(BeEmpty())
			if suspended {
				resume(server)
			}

			writeSuperuserSecret(server)
			makeClusterHealthy(server, "7000000000000000014")
			expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
			By("changing and deleting the release after startup")
			setDefault("16")
			reconcileAgain(server, 3)
			expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
			Expect(k8sClient.Delete(ctx, source)).To(Succeed())
			reconcileAgain(server, 4)
			expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
			Expect(reconciledServer(server).Status.Version).To(Equal("17"))
			Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
			Expect(cluster.Spec.ImageName).To(HaveSuffix(":17"))
			Expect(countEvents(Default, server, v1.ReasonVersionChangeRefused)).To(BeZero())
		},
		Entry("from a CamundaRelease", false, false),
		Entry("from a CamundaManagementRelease while suspended", true, true),
	)

	It("retries version selection after the last retained recovery volume disappears", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}})).To(Succeed())
		boundClaim(namespace, "camunda-r1-1", "1Gi")
		claim := &corev1.PersistentVolumeClaim{}
		key := client.ObjectKey{Namespace: namespace, Name: "camunda-r1-1"}
		Expect(k8sClient.Get(ctx, key, claim)).To(Succeed())
		claim.Labels[components.CNPGClusterNameLabel] = "camunda-r1"
		claim.Labels[labels.DatabaseServerKey] = "camunda"
		// envtest has no volume protection controller to release the claim.
		claim.Finalizers = nil
		Expect(k8sClient.Update(ctx, claim)).To(Succeed())

		server := serverNamed(namespace, "camunda", "camunda", nil)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonPostgresVersionUncertain)
		Consistently(func() string {
			return reconciledServer(server).Status.InitialVersion
		}, time.Second, interval).Should(BeEmpty())

		Expect(k8sClient.Delete(ctx, claim)).To(Succeed())
		Expect(apierrors.IsNotFound(k8sClient.Get(ctx, key, claim))).To(BeTrue())
		Eventually(func() string {
			return reconciledServer(server).Status.InitialVersion
		}, timeout, interval).Should(Equal("17"))
	})

	It("uses an explicit major even when the release is missing", func() {
		server := serverWithVersion("18", "missing", "", false)
		var cluster cnpgv1.Cluster
		Eventually(func() error {
			return k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &cluster)
		}, timeout, interval).Should(Succeed())
		Expect(cluster.Spec.ImageName).To(HaveSuffix(":18"))
		Expect(reconciledServer(server).Status.Version).To(BeEmpty())

		Expect(reconciledServer(server).Status.InitialVersionExplicit).To(BeTrue())
		setVersion(server, "13")
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonVersionChangeRefused)
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &cluster)).To(Succeed())
		Expect(cluster.Spec.ImageName).To(HaveSuffix(":18"))
	})

	It("refuses a major version change and keeps the image the server runs", func() {
		server, _, release := serverOnSettings("")
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000014")

		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)

		setVersion(server, "18")

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse))
			g.Expect(ready.Reason).To(Equal(v1.ReasonVersionChangeRefused))
			g.Expect(ready.Message).To(ContainSubstring("18"))
			g.Expect(ready.Message).To(ContainSubstring("17"))
		}, timeout, interval).Should(Succeed())

		clusterKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Consistently(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, clusterKey, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.ImageName).To(HaveSuffix(":17"))
		}, 2*time.Second, interval).Should(Succeed())

		var recorded corev1.EventList
		Expect(k8sClient.List(ctx, &recorded, client.InNamespace(server.Namespace))).To(Succeed())
		Expect(recorded.Items).To(ContainElement(SatisfyAll(
			HaveField("Reason", v1.ReasonVersionChangeRefused),
			HaveField("InvolvedObject.Name", server.Name),
			HaveField("Type", corev1.EventTypeWarning),
		)))

		By("keeping the running major in status.version during the refusal")
		Expect(reconciledServer(server).Status.Version).To(Equal("17"))

		By("acknowledging the current major after the release disappears")
		Expect(k8sClient.Delete(ctx, release)).To(Succeed())
		setVersion(server, "17")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
		Expect(reconciledServer(server).Status.InitialVersionExplicit).To(BeFalse())
	})

	// The refusal is one thing that happened, and it stands until the version
	// comes back. Every reconcile while it stands records nothing more, so a
	// reader who runs kubectl describe sees the refusal rather than a page of
	// copies of it.
	It("records the version refusal once while it stands", func() {
		server, _, _ := serverOnSettings("")
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000017")

		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)

		setVersion(server, "18")

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonVersionChangeRefused))
		}, timeout, interval).Should(Succeed())

		reconcileAgain(server, 1)
		reconcileAgain(server, 2)

		Consistently(func(g Gomega) {
			g.Expect(countEvents(g, server, v1.ReasonVersionChangeRefused)).To(Equal(int32(1)))
		}, 2*time.Second, interval).Should(Succeed())
	})

	// The cluster a rollback replaced is gone. status.cluster is the record of
	// the one the server runs from now, and a status write that is lost leaves
	// it on the removed one. The guard has to reach the running cluster
	// anyway, or the version it refuses is applied to it.
	It("refuses a major change after a rollback whose recorded cluster was lost", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)
		recovered := recoveryCluster(server)
		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		setVersion(server, "18")
		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonVersionChangeRefused))
		}, timeout, interval).Should(Succeed())

		// The contract still names the recovered server, so the refusal reads
		// the major off that cluster and it keeps the image it runs.
		//
		// The poll is fast because the reconcile that reads the lost record is
		// one reconcile: a guard that gives up there renders the new major
		// once, and the reconcile after it repairs status.cluster and puts the
		// image back. Once is all CloudNativePG needs.
		key := client.ObjectKey{Namespace: server.Namespace, Name: recovered}
		replacedKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		keepsMajor := func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.ImageName).To(HaveSuffix(":17"))

			// That reconcile renders the cluster status.cluster names, which
			// is the one the rollback removed. A guard that gave up puts it
			// back on the major it refuses.
			var replaced cnpgv1.Cluster
			if err := k8sClient.Get(ctx, replacedKey, &replaced); err == nil {
				g.Expect(replaced.Spec.ImageName).To(HaveSuffix(":17"))
			} else {
				g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), err.Error())
			}
		}

		By("losing the record of the cluster the rollback moved to")
		// The major is read every 5ms between the steps of the loss.
		var quiet quietServer
		Eventually(func(g Gomega) {
			if err := InterceptGomegaFailure(func() {
				Consistently(keepsMajor, interval, "5ms").Should(Succeed())
			}); err != nil {
				StopTrying("the guard let the refused major through").Wrap(err).Now()
			}
			loseUntilRepaired(g, &quiet, server, loseWholeRecord, readBackOffContract)
		}, statusWriteTimeout, time.Millisecond).Should(Succeed())
		Consistently(keepsMajor, 3*time.Second, "5ms").Should(Succeed())

		ready := conditionOf(server, v1.ConditionReady)
		Expect(ready).NotTo(BeNil())
		Expect(ready.Reason).To(Equal(v1.ReasonVersionChangeRefused))
	})

	// The name of the cluster is derived, so a cluster under it can hold the
	// data directory of somebody else. Everything the reconcile reads off that
	// one describes a database this server never built: the major it runs, the
	// sizes it applies, and the claims behind it. A server that reads them is
	// pinned to a version it never ran and clamped to volumes it never asked
	// for, and Ready tells the reader the version was refused where the name
	// being held is what they have to act on.
	It("reads nothing off a cluster of the derived name it does not own", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		occupant := &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda",
				Namespace: namespace,
				Labels:    map[string]string{labels.DatabaseServerKey: "camunda"},
			},
			Spec: cnpgv1.ClusterSpec{
				Instances:            3,
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "8Gi"},
				WalStorage:           &cnpgv1.StorageConfiguration{Size: "4Gi"},
			},
		}
		Expect(k8sClient.Create(ctx, occupant)).To(Succeed())

		occupant.Status.PGDataImageInfo = &cnpgv1.ImageInfo{
			Image:        "ghcr.io/cloudnative-pg/postgresql:16",
			MajorVersion: 16,
		}
		Expect(k8sClient.Status().Update(ctx, occupant)).To(Succeed())

		// CloudNativePG puts the cluster name on every claim of the occupant,
		// so the claims answer the same selector this server lists by.
		boundClaim(namespace, "camunda-1", "8Gi")
		boundClaim(namespace, "camunda-1-wal", "4Gi")

		// The server asks for 17 and 1Gi, and for no write-ahead log volume.
		server := serverNamed(namespace, "camunda", "camunda", nil)

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonClusterTaken))
		}, timeout, interval).Should(Succeed())

		Consistently(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonClusterTaken))
		}, 2*time.Second, interval).Should(Succeed())

		// The volumes of the occupant are not this server's to report.
		Expect(providerState(reconciledServer(server)).Volumes).To(BeEmpty())

		// Each of the three reads records an event of its own when it takes a
		// value off the occupant, so the events say whether anything of that
		// cluster reached the merged spec. The clamp raises storageSize to
		// 8Gi and keeps a 4Gi write-ahead log volume the spec never asked for.
		var recorded corev1.EventList
		Expect(k8sClient.List(ctx, &recorded, client.InNamespace(namespace))).To(Succeed())
		Expect(recorded.Items).NotTo(ContainElement(SatisfyAny(
			HaveField("Reason", v1.ReasonVersionChangeRefused),
			HaveField("Reason", eventReasonStorageShrinkIgnored),
			HaveField("Reason", eventReasonWALStorageKept),
		)))
	})

	// A refusal must not stop the server. A rollback in flight has to finish on
	// the major the archive holds, and whoever asked for it waits on the
	// contract for the answer.
	It("finishes a rollback in flight while the version refusal stands", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		setVersion(server, "18")

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonVersionChangeRefused))
		}, timeout, interval).Should(Succeed())

		recovered := recoveryCluster(server)
		recoverySucceeds(server)

		expectLastRecovery(server, v1.RecoveryResultCompleted)

		// The contract moved to the recovered server, and the refusal still
		// stands over it.
		Expect(publishedContract(Default, server).Spec.Host).
			To(Equal(recovered + "-rw." + server.Namespace + ".svc"))
		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonVersionChangeRefused))
		}, timeout, interval).Should(Succeed())

		// Both clusters keep the major the archive holds. A rollback onto
		// another major reads nothing.
		key := client.ObjectKey{Namespace: server.Namespace, Name: recovered}
		Consistently(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
			g.Expect(cluster.Spec.ImageName).To(HaveSuffix(":17"))
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("reports InvalidReference for a bucket that does not exist", func() {
		server := serverInNamespace(&components.Archive{
			ObjectStorageRef:    "no-such-bucket",
			RetentionPeriodDays: 30,
		})

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonInvalidReference))
			g.Expect(ready.Message).To(ContainSubstring("no-such-bucket"))
		}, timeout, interval).Should(Succeed())
	})

	It("hibernates the cluster while spec.suspend is true", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000003")
		expectCondition(server, v1.ConditionClusterReady, metav1.ConditionTrue)
		Eventually(func() string {
			return reconciledServer(server).Status.Version
		}, timeout, interval).Should(Equal("17"))

		var cluster cnpgv1.Cluster
		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		Expect(cluster.Annotations).To(HaveKeyWithValue("cnpg.io/hibernation", "off"))

		suspend(server)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
			g.Expect(cluster.Annotations).To(HaveKeyWithValue("cnpg.io/hibernation", "on"))
		}, timeout, interval).Should(Succeed())

		// CloudNativePG reports the hibernation condition only once every pod
		// is gone, so until the spec writes it the component is still
		// suspending.
		Eventually(func(g Gomega) {
			condition := conditionOf(server, v1.ConditionClusterReady)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal("Suspending"))
		}, timeout, interval).Should(Succeed())

		cluster.Status.PGDataImageInfo = nil
		cluster.Status.ReadyInstances = 0
		meta.SetStatusCondition(&cluster.Status.Conditions, metav1.Condition{
			Type:    "cnpg.io/hibernation",
			Status:  metav1.ConditionTrue,
			Reason:  "Hibernated",
			Message: "Cluster hibernated",
		})
		Expect(k8sClient.Status().Update(ctx, &cluster)).To(Succeed())

		Eventually(func(g Gomega) {
			condition := conditionOf(server, v1.ConditionClusterReady)
			g.Expect(condition).NotTo(BeNil())
			g.Expect(condition.Reason).To(Equal("Suspended"))
		}, timeout, interval).Should(Succeed())
		Expect(reconciledServer(server).Status.Version).To(Equal("17"))

		By("keeping the last confirmed major until the pods report again")
		resume(server)
		reconcileAgain(server, 1)
		Expect(reconciledServer(server).Status.Version).To(Equal("17"))
	})

	// CloudNativePG reads the ServiceAccount of a cluster before it hibernates
	// it, so a server created suspended stays Suspending without the account.
	It("applies the ServiceAccount of a server that is created suspended", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())
		server := &v1.DatabaseServer{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
			Spec: v1.DatabaseServerSpec{
				Class:                components.ShippedClass,
				Version:              "17",
				Size:                 serverSize(),
				Instances:            new(int32(1)),
				Storage:              &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
				DatabaseServerConfig: "camunda",
				Suspend:              true,
			},
		}
		createServer(server)

		key := client.ObjectKey{Namespace: namespace, Name: "camunda-postgres"}
		Eventually(func(g Gomega) {
			var account corev1.ServiceAccount
			g.Expect(k8sClient.Get(ctx, key, &account)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&account, reconciledServer(server))).To(BeTrue())
		}, timeout, interval).Should(Succeed())

		By("putting the ServiceAccount back when it is deleted during the suspension")
		var account corev1.ServiceAccount
		Expect(k8sClient.Get(ctx, key, &account)).To(Succeed())
		Expect(k8sClient.Delete(ctx, &account)).To(Succeed())
		Eventually(func(g Gomega) {
			var restored corev1.ServiceAccount
			g.Expect(k8sClient.Get(ctx, key, &restored)).To(Succeed())
			g.Expect(restored.UID).NotTo(Equal(account.UID))
		}, timeout, interval).Should(Succeed())
	})

	// The control plane of this suite serves no prometheus-operator CRDs,
	// which is the cluster a user without Prometheus has. Enabling scraping
	// there must leave the server running rather than fail every reconcile
	// against a kind the API server does not know.
	It("stays ready with scraping enabled on a cluster without the PodMonitor kind", func() {
		server, settings, _ := serverOnSettings("")
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000004")

		expectConditionReason(server, v1.ConditionMonitoringReady, metav1.ConditionTrue, "Disabled")

		updateSettings(settings, func(s *providersv1.CloudNativePGSettings) {
			s.Spec.Monitoring = &providersv1.CloudNativePGMonitoring{
				PodMonitor: &v1.PodMonitorSpec{Enabled: true},
			}
		})

		// Only a reconcile that read the settings moves the reason off
		// Disabled.
		Eventually(func(g Gomega) {
			monitoring := conditionOf(server, v1.ConditionMonitoringReady)
			g.Expect(monitoring).NotTo(BeNil())
			g.Expect(monitoring.Reason).NotTo(Equal("Disabled"))
		}, timeout, interval).Should(Succeed())

		expectCondition(server, v1.ConditionMonitoringReady, metav1.ConditionTrue)
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)
	})
})
