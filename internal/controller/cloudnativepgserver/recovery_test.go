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
	"encoding/pem"
	"slices"
	"strings"
	"testing"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/client-go/util/cert"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
)

// recoveredSystemIdentifier is the identity that CloudNativePG reports for a
// cluster a recovery built. The suite gives it a value of its own, so a spec
// can tell which cluster the server read the identity from.
const recoveredSystemIdentifier = "7000000000000000002"

// testHoldFinalizer keeps a CloudNativePG cluster terminating, so a spec can
// show what the operator does while one is on its way out. envtest runs no
// CloudNativePG, so nothing else holds a deleted cluster.
const testHoldFinalizer = "camunda.io/test-hold"

// statusWriteTimeout bounds loseRecord and settleStatus. Each write waits
// for the server to go quiet first, so one attempt takes a second or more.
const statusWriteTimeout = 3 * timeout

// quietServer measures how long the server has stayed at one
// resourceVersion.
//
// Every change of the server starts a reconcile, and a write that lands while
// that reconcile runs comes back as its older copy. The older copy is a change
// too, so a write made at once after it lands in the next reconcile, and so on
// for as long as the spec keeps writing. A write waits until the server has
// not changed for longer than a reconcile takes.
type quietServer struct {
	version string
	at      time.Time
}

// since returns how long server has been at its current resourceVersion, as
// far as the earlier calls saw it.
func (q *quietServer) since(server *v1.DatabaseServer) time.Duration {
	if server.ResourceVersion != q.version {
		q.version, q.at = server.ResourceVersion, time.Now()
	}

	return time.Since(q.at)
}

// archivingServer creates a server that archives to a bucket of its own,
// brings its cluster up, and takes one base backup, so its archive is open and
// a recovery has somewhere to start from. It returns the server and the point
// that base backup completed at.
func archivingServer() (*v1.DatabaseServer, metav1.Time) {
	GinkgoHelper()

	bucket := archiveBucket()
	server := serverInBucketNamespace(bucket, &components.Archive{
		ObjectStorageRef:    bucket.Name,
		RetentionPeriodDays: 30,
	})
	writeSuperuserSecret(server)
	makeClusterHealthy(server, "7000000000000000001")

	from := metav1.NewTime(time.Now().Add(-2 * time.Hour).Truncate(time.Second))
	completeBaseBackup(server, "base-1", from)

	Eventually(func() []components.ArchiveRecord {
		return archiveHistory(server)
	}, timeout, interval).Should(HaveLen(1))

	return server, from
}

// archivingServerIn is archivingServer in a namespace that already exists,
// under a name and a contract name of its own. It writes no superuser Secret,
// so the caller decides whether the contract component of this server blocks
// or publishes. Two of them is how a spec puts two servers on one contract.
func archivingServerIn(namespace, name, contract string, from metav1.Time) *v1.DatabaseServer {
	GinkgoHelper()

	bucket := bucketInNamespace(namespace)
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
	applyArchive(&server.Spec, &components.Archive{ObjectStorageRef: bucket.Name, RetentionPeriodDays: 30})
	createServer(server)

	makeClusterHealthy(server, "7000000000000000001")
	completeBaseBackup(server, "base-1", from)

	Eventually(func() []components.ArchiveRecord {
		return archiveHistory(server)
	}, timeout, interval).Should(HaveLen(1))

	return server
}

// archivingServerOnSettings is archivingServer on a class of its own, so a
// spec can edit the settings that the class points to. It returns the server,
// the settings, and the point its archive opens at.
func archivingServerOnSettings() (*v1.DatabaseServer, *providersv1.CloudNativePGSettings, metav1.Time) {
	GinkgoHelper()

	settings := &providersv1.CloudNativePGSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "dbss-" + utilrand.String(8)},
	}
	Expect(k8sClient.Create(ctx, settings)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })
	class := classOf(settings)

	namespace := "dbs-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	})).To(Succeed())
	bucket := bucketInNamespace(namespace)

	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
		Spec: v1.DatabaseServerSpec{
			Class:                class.Name,
			Version:              "17",
			Size:                 serverSize(),
			Instances:            new(int32(1)),
			Storage:              &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			DatabaseServerConfig: "camunda",
		},
	}
	applyArchive(&server.Spec, &components.Archive{ObjectStorageRef: bucket.Name, RetentionPeriodDays: 30})
	createServer(server)

	writeSuperuserSecret(server)
	makeClusterHealthy(server, "7000000000000000001")

	from := metav1.NewTime(time.Now().Add(-2 * time.Hour).Truncate(time.Second))
	completeBaseBackup(server, "base-1", from)

	Eventually(func() []components.ArchiveRecord {
		return archiveHistory(server)
	}, timeout, interval).Should(HaveLen(1))

	return server, settings, from
}

// askForRecovery writes a recovery request on the contract of the server, the
// way a PointInTimeRestore does. It returns the request it wrote.
func askForRecovery(server *v1.DatabaseServer, target time.Time) v1.RecoveryRequest {
	GinkgoHelper()

	return askForRecoveryOn(server, contractKey(server), target)
}

// askForRecoveryOn writes a recovery request on the named contract.
func askForRecoveryOn(
	server *v1.DatabaseServer,
	key client.ObjectKey,
	target time.Time,
) v1.RecoveryRequest {
	GinkgoHelper()

	request := v1.RecoveryRequest{
		RequestID:   uuid.NewString(),
		RequestedBy: server.Namespace + "/pitr-1",
		TargetTime:  target.UTC().Format(time.RFC3339Nano),
	}
	Eventually(func(g Gomega) {
		var contract v1.DatabaseServerConfig
		g.Expect(k8sClient.Get(ctx, key, &contract)).To(Succeed())
		contract.Spec.Recovery = &request
		g.Expect(k8sClient.Update(ctx, &contract)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	return request
}

// renderedArchive is what the archive of a server looks like on the cluster:
// the retention policy of its ObjectStore, the schedule of its
// ScheduledBackup, and the retention its contract publishes. A hold has to
// keep all three at what the rollback recorded, because the retention prunes
// the base backup the rollback starts from.
type renderedArchive struct {
	retentionPolicy string
	schedule        string
	published       int32
}

// archiveOnCluster reads the rendered archive of a server that has not cut
// over yet, so its ObjectStore and its ScheduledBackup both carry its name.
func archiveOnCluster(g Gomega, server *v1.DatabaseServer) renderedArchive {
	key := client.ObjectKey{Namespace: server.Namespace, Name: server.Name}

	var store barmanobjectstore.ObjectStore
	g.Expect(k8sClient.Get(ctx, key, &store)).To(Succeed())

	var baseBackup cnpgv1.ScheduledBackup
	g.Expect(k8sClient.Get(ctx, key, &baseBackup)).To(Succeed())

	pitr := publishedContract(g, server).Spec.PITR
	g.Expect(pitr).NotTo(BeNil())
	g.Expect(pitr.Enabled).To(BeTrue(), "the contract keeps advertising the archive the rollback reads")
	g.Expect(pitr.RetentionPeriodDays).NotTo(BeNil())

	return renderedArchive{
		retentionPolicy: store.Spec.RetentionPolicy,
		schedule:        baseBackup.Spec.Schedule,
		published:       *pitr.RetentionPeriodDays,
	}
}

// setBucketRole moves the bucket contract onto workload identity under the
// named IAM role.
func setBucketRole(bucket *v1.ObjectStorageConfig, roleARN string) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.ObjectStorageConfig
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(bucket), &latest)).To(Succeed())
		latest.Spec.S3.Auth = v1.S3StorageAuth{
			Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
			WorkloadIdentity: &v1.S3WorkloadIdentity{RoleARN: roleARN},
		}
		g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// clusterRole reads the IAM role that the named CloudNativePG cluster gives
// its instance pods through their ServiceAccount, or the empty string when it
// gives them none.
func clusterRole(g Gomega, server *v1.DatabaseServer, name string) string {
	var cluster cnpgv1.Cluster
	g.Expect(k8sClient.Get(
		ctx, client.ObjectKey{Namespace: server.Namespace, Name: name}, &cluster,
	)).To(Succeed())

	var account corev1.ServiceAccount
	g.Expect(k8sClient.Get(
		ctx, client.ObjectKey{Namespace: server.Namespace, Name: cluster.Spec.ServiceAccountName}, &account,
	)).To(Succeed())

	return account.Annotations[v1.IRSARoleARNAnnotation]
}

// probeContract records the probe that the DatabaseServerConfig controller
// writes once it reached the server the contract names. That controller does
// not run in this suite, and the server waits for the probe before it declares
// a rollback complete.
//
// It waits for the contract to name the recovered server first. A probe
// recorded against the endpoint of before the rollback says nothing about the
// one after it. The probe records the endpoint and the admin Secret it used.
func probeContract(server *v1.DatabaseServer) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var contract v1.DatabaseServerConfig
		g.Expect(k8sClient.Get(ctx, contractKey(server), &contract)).To(Succeed())
		g.Expect(contract.Spec.Host).To(Equal(recoveryHost(server)))
		writeSuccessfulProbe(g, &contract)
	}, timeout, interval).Should(Succeed())
}

// probeAnyEndpoint records the probe against whatever endpoint the contract
// names at that moment. probeContract waits for the endpoint of the running
// recovery first, and a spec whose server abandons that recovery cannot wait
// for an endpoint that moves back while it waits.
func probeAnyEndpoint(server *v1.DatabaseServer) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var contract v1.DatabaseServerConfig
		g.Expect(k8sClient.Get(ctx, contractKey(server), &contract)).To(Succeed())
		writeSuccessfulProbe(g, &contract)
	}, timeout, interval).Should(Succeed())
}

func writeSuccessfulProbe(g Gomega, contract *v1.DatabaseServerConfig) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: contract.Namespace, Name: contract.Spec.AdminCredentialsSecretRef.Name}
	var secret corev1.Secret
	g.Expect(k8sClient.Get(ctx, key, &secret)).To(Succeed())
	recordRecoveryProbe(contract, recoveredSystemIdentifier)
	contract.Status.ProbedSecretVersion = secret.ResourceVersion
	g.Expect(k8sClient.Status().Update(ctx, contract)).To(Succeed())
}

// contractKey is the contract that the server publishes.
func contractKey(server *v1.DatabaseServer) client.ObjectKey {
	return client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
}

// publishedContract reads the contract of the server through g: the Gomega
// of the poll that calls it, or Default outside a poll.
func publishedContract(g Gomega, server *v1.DatabaseServer) *v1.DatabaseServerConfig {
	GinkgoHelper()

	var contract v1.DatabaseServerConfig
	g.Expect(k8sClient.Get(ctx, contractKey(server), &contract)).To(Succeed())

	return &contract
}

// reconciledServer reads the server as the operator left it.
func reconciledServer(server *v1.DatabaseServer) *v1.DatabaseServer {
	GinkgoHelper()

	var latest v1.DatabaseServer
	Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())

	return &latest
}

// loseRecord writes lose into the status of server and returns once a
// reconcile repaired the loss. repaired must hold only for a status that a
// reconcile wrote after it read the loss, and lose must give the same result
// each time it runs.
func loseRecord(
	server *v1.DatabaseServer,
	lose func(*components.Server),
	repaired func(*components.Server) bool,
) {
	GinkgoHelper()

	var quiet quietServer
	Eventually(func(g Gomega) {
		loseUntilRepaired(g, &quiet, server, lose, repaired)
	}, statusWriteTimeout, interval).Should(Succeed())
}

// loseUntilRepaired is one poll of loseRecord, for a spec that checks more
// on each poll. quiet carries over from one poll to the next.
func loseUntilRepaired(
	g Gomega,
	quiet *quietServer,
	server *v1.DatabaseServer,
	lose func(*components.Server),
	repaired func(*components.Server) bool,
) {
	var current v1.DatabaseServer
	g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &current)).To(Succeed())

	// A reconcile that read the server before the write flushes its older
	// copy over the write on a conflict. No reconcile then reads the loss,
	// and the old record passes every check of the repair. So the loss is
	// written again whenever the old record is back.
	done := repaired(providerState(&current))
	if !done && quiet.since(&current) >= time.Second {
		lost := providerState(current.DeepCopy())
		lose(lost)
		g.Expect(lost.WriteStatus()).To(Succeed())
		if !sameStatus(lost, providerState(&current)) {
			g.Expect(k8sClient.Status().Update(ctx, lost.DatabaseServer)).To(Succeed())
		}
	}
	g.Expect(done).To(BeTrue(), "no reconcile has repaired the loss yet: %+v", providerState(&current).Recovery)
}

// settleStatus applies mutate to the status of server and returns once no
// reconcile can write an older copy over it. mutate must give the same result
// each time it runs.
func settleStatus(server *v1.DatabaseServer, mutate func(*components.Server)) {
	GinkgoHelper()

	// The write drops Ready. An older copy cannot bring Ready back, because a
	// flush that conflicts takes Ready from the server. Only a reconcile that
	// read the write stages Ready again, and the reconciles of one server run
	// one at a time. So the next write waits for Ready, and a write that holds
	// once Ready is back is final.
	var quiet quietServer
	Eventually(func(g Gomega) {
		var current v1.DatabaseServer
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &current)).To(Succeed())
		g.Expect(meta.FindStatusCondition(current.Status.Conditions, v1.ConditionReady)).
			NotTo(BeNil(), "no reconcile has read the last write yet")

		written := providerState(current.DeepCopy())
		mutate(written)
		g.Expect(written.WriteStatus()).To(Succeed())
		held := sameStatus(written, providerState(&current))
		if !held && quiet.since(&current) >= time.Second {
			meta.RemoveStatusCondition(&written.Status.Conditions, v1.ConditionReady)
			g.Expect(k8sClient.Status().Update(ctx, written.DatabaseServer)).To(Succeed())
		}
		g.Expect(held).To(BeTrue(), "the write does not hold yet")
	}, statusWriteTimeout, interval).Should(Succeed())
}

// moveLastRecovery moves the time of the answer that the contract of server
// publishes a minute back, and returns the new time. The record of a
// reconcile that read the answer back then differs from an older copy of the
// record.
func moveLastRecovery(server *v1.DatabaseServer) metav1.Time {
	GinkgoHelper()

	var moved metav1.Time
	Eventually(func(g Gomega) {
		contract := publishedContract(g, server)
		g.Expect(contract.Spec.PITR).NotTo(BeNil())
		g.Expect(contract.Spec.PITR.LastRecovery).NotTo(BeNil())
		moved = metav1.NewTime(contract.Spec.PITR.LastRecovery.CompletedAt.Add(-time.Minute))
		contract.Spec.PITR.LastRecovery.CompletedAt = moved
		g.Expect(k8sClient.Update(ctx, contract)).To(Succeed())
	}, timeout, interval).Should(Succeed())

	return moved
}

// loseWholeRecord takes away the record of a recovery that completed, and
// the name of the cluster it moved the server to.
func loseWholeRecord(status *components.Server) {
	status.Recovery = nil
	status.Cluster = "camunda"
}

// readBackOffContract reports whether a reconcile read the record back off
// the contract after loseWholeRecord. Only the record that the recovery
// wrote names the cluster it came from, and the contract does not carry it.
func readBackOffContract(status *components.Server) bool {
	return status.Recovery != nil && status.Recovery.PreviousCluster == ""
}

// expectLastRecovery waits for the published and recorded outcome. After
// completion it simulates the probe of the new contract generation.
func expectLastRecovery(server *v1.DatabaseServer, result v1.RecoveryResult) *v1.RecoveryOutcome {
	GinkgoHelper()

	var outcome *v1.RecoveryOutcome
	Eventually(func(g Gomega) {
		contract := publishedContract(g, server)
		g.Expect(contract.Spec.PITR).NotTo(BeNil())
		outcome = contract.Spec.PITR.LastRecovery
		g.Expect(outcome).NotTo(BeNil())
		g.Expect(outcome.Result).To(Equal(result))

		// The answer reaches the contract before it reaches the server: the
		// operator publishes it first, so a status write that is lost leaves
		// the answer published. Every caller reads status.recovery next, so
		// the record is waited on here.
		recorded := providerState(reconciledServer(server)).Recovery
		g.Expect(recorded).NotTo(BeNil())
		g.Expect(recorded.RequestID).To(Equal(outcome.RequestID))
		g.Expect(recorded.CompletedAt).To(Equal(&outcome.CompletedAt))
	}, timeout, interval).Should(Succeed())

	if result == v1.RecoveryResultCompleted {
		probeAnyEndpoint(server)
	}
	return outcome
}

// expectAnsweredRecovery waits until the status of the server records the
// answer to the given request, and returns that record. The outcome reaches
// the contract before the status of the server is written, so a spec that
// waited on the contract alone can read a status from before the answer.
func expectAnsweredRecovery(server *v1.DatabaseServer, requestID string) *components.Recovery {
	GinkgoHelper()

	var recovery *components.Recovery
	Eventually(func(g Gomega) {
		recovery = providerState(reconciledServer(server)).Recovery
		g.Expect(recovery).NotTo(BeNil())
		g.Expect(recovery.RequestID).To(Equal(requestID))
		g.Expect(recovery.CompletedAt).NotTo(BeNil())
	}, timeout, interval).Should(Succeed())

	return recovery
}

// recoveryCluster is the CloudNativePG cluster that the recorded recovery
// builds.
func recoveryCluster(server *v1.DatabaseServer) string {
	GinkgoHelper()

	var name string
	Eventually(func(g Gomega) {
		recovery := providerState(reconciledServer(server)).Recovery
		g.Expect(recovery).NotTo(BeNil())
		g.Expect(recovery.Cluster).NotTo(BeEmpty())
		name = recovery.Cluster
	}, timeout, interval).Should(Succeed())

	return name
}

// recoveryHost is the endpoint of the cluster that the recorded recovery
// builds.
func recoveryHost(server *v1.DatabaseServer) string {
	GinkgoHelper()

	return recoveryCluster(server) + "-rw." + server.Namespace + ".svc"
}

// bringRecoveryClusterUp supplies the credentials, certificates and status of a bootstrapped recovery cluster.
func bringRecoveryClusterUp(server *v1.DatabaseServer, name string) {
	GinkgoHelper()

	writeCertificates(server, name)
	writeRecoveryCredentials(server, name)
	setRecoveryClusterPhase(server, name, cnpgv1.PhaseHealthy, recoveredSystemIdentifier)
}

func writeRecoveryCredentials(server *v1.DatabaseServer, name string) {
	GinkgoHelper()

	Expect(k8sClient.Create(ctx, &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name + "-superuser", Namespace: server.Namespace},
		Data:       map[string][]byte{"username": []byte("postgres"), "password": []byte("s3cret")},
	})).To(Succeed())
}

// recoverySucceeds brings the recovery cluster of the server up and records the
// probe of the endpoint it moves the contract to.
func recoverySucceeds(server *v1.DatabaseServer) {
	GinkgoHelper()

	bringRecoveryClusterUp(server, recoveryCluster(server))
	probeContract(server)
}

// setRecoveryClusterPhase writes the phase that CloudNativePG reports for the
// recovery cluster, once the operator has created it.
func setRecoveryClusterPhase(server *v1.DatabaseServer, name, phase, systemID string) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: name}
	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		cluster.Status.Phase = phase
		cluster.Status.ReadyInstances = cluster.Spec.Instances
		cluster.Status.SystemID = systemID
		// A cluster that a spec wrote by hand carries no image of ours, and
		// CloudNativePG reports the major of a data directory it wrote.
		if major := imageMajorVersion(cluster.Spec.ImageName); major > 0 {
			cluster.Status.PGDataImageInfo = &cnpgv1.ImageInfo{
				Image: cluster.Spec.ImageName, MajorVersion: major,
			}
		}
		g.Expect(k8sClient.Status().Update(ctx, &cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// expectRecoveryCluster waits until the operator built the cluster that the
// recorded recovery names.
func expectRecoveryCluster(server *v1.DatabaseServer) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: recoveryCluster(server)}
	Eventually(func() error {
		return k8sClient.Get(ctx, key, &cnpgv1.Cluster{})
	}, timeout, interval).Should(Succeed())
}

// expectAbsent asserts that no CloudNativePG cluster of the given name exists.
func expectAbsent(server *v1.DatabaseServer, name string) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: name}
	Expect(k8sClient.Get(ctx, key, &cnpgv1.Cluster{})).To(MatchError(apierrors.IsNotFound, "not found"))
}

// holdRecoveryCluster puts a finalizer on the recovery cluster, so a delete
// leaves it terminating the way CloudNativePG does while it takes the
// instances down.
func holdRecoveryCluster(server *v1.DatabaseServer, name string) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: name}
	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		cluster.Finalizers = append(cluster.Finalizers, testHoldFinalizer)
		g.Expect(k8sClient.Update(ctx, &cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// releaseRecoveryCluster takes the finalizer off, so the cluster goes.
func releaseRecoveryCluster(server *v1.DatabaseServer, name string) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: name}
	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		cluster.Finalizers = nil
		g.Expect(k8sClient.Update(ctx, &cluster)).To(Succeed())
	}, timeout, interval).Should(Succeed())
}

// expectTerminating waits until the named cluster carries a deletion stamp.
func expectTerminating(server *v1.DatabaseServer, name string) {
	GinkgoHelper()

	key := client.ObjectKey{Namespace: server.Namespace, Name: name}
	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, key, &cluster)).To(Succeed())
		g.Expect(cluster.DeletionTimestamp.IsZero()).To(BeFalse())
	}, timeout, interval).Should(Succeed())
}

// recoveryEventReasons lists the reasons of the events that the operator
// recorded about the server.
func recoveryEventReasons(server *v1.DatabaseServer) []string {
	GinkgoHelper()

	var events eventsv1.EventList
	Expect(k8sClient.List(ctx, &events, client.InNamespace(server.Namespace))).To(Succeed())

	reasons := make([]string, 0, len(events.Items))
	for _, event := range events.Items {
		if event.Regarding.Name != server.Name {
			continue
		}
		reasons = append(reasons, event.Reason)
	}

	return reasons
}

// expectGone waits until obj no longer exists.
func expectGone(key client.ObjectKey, obj client.Object) {
	GinkgoHelper()

	Eventually(func() bool {
		return apierrors.IsNotFound(k8sClient.Get(ctx, key, obj))
	}, timeout, interval).Should(BeTrue())
}

var _ = Describe("DatabaseServer recovery", func() {
	It("recovers the server to the requested point and repoints its contract", func() {
		server, from := archivingServer()
		target := from.Add(time.Hour)
		request := askForRecovery(server, target)

		By("recording the request before it builds anything")
		Eventually(func(g Gomega) {
			recovery := providerState(reconciledServer(server)).Recovery
			g.Expect(recovery).NotTo(BeNil())
			g.Expect(recovery.RequestID).To(Equal(request.RequestID))
			g.Expect(recovery.RequestedBy).To(Equal(request.RequestedBy))
			g.Expect(recovery.Contract).To(Equal("camunda"))
			g.Expect(recovery.Cluster).To(Equal("camunda-r1"))
			g.Expect(recovery.CompletedAt).To(BeNil())
		}, timeout, interval).Should(Succeed())

		By("building a cluster that recovers from the archive of the cluster it replaces")
		var recovered cnpgv1.Cluster
		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}
		Eventually(func() error {
			return k8sClient.Get(ctx, key, &recovered)
		}, timeout, interval).Should(Succeed())

		// A cloud binding names the ServiceAccount, so a rollback that moved
		// the pods to another one would cut them off from the bucket.
		var replaced cnpgv1.Cluster
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &replaced,
		)).To(Succeed())
		Expect(replaced.Spec.ServiceAccountName).To(Equal("camunda-postgres"))
		Expect(recovered.Spec.ServiceAccountName).To(Equal("camunda-postgres"))
		Expect(recovered.Spec.Bootstrap.Recovery.Source).To(Equal("camunda"))
		Expect(recovered.Spec.Bootstrap.Recovery.RecoveryTarget.TargetTime).
			To(Equal(target.UTC().Format(time.RFC3339)))
		Expect(recovered.Spec.Plugins[0].Parameters).To(HaveKeyWithValue("serverName", "camunda-r1"))
		Expect(recovered.Spec.ExternalClusters[0].PluginConfiguration.Parameters).
			To(HaveKeyWithValue("serverName", "camunda"))

		By("keeping the original endpoint and CA until the replacement has certificates")
		original := publishedContract(Default, server)
		writeRecoveryCredentials(server, "camunda-r1")
		setRecoveryClusterPhase(server, "camunda-r1", cnpgv1.PhaseHealthy, recoveredSystemIdentifier)
		Consistently(func(g Gomega) string {
			current := publishedContract(g, server)
			g.Expect(current.Spec.CASecretRef).To(Equal(original.Spec.CASecretRef))
			return current.Spec.Host
		}, "1s", interval).Should(Equal("camunda-rw." + server.Namespace + ".svc"))

		By("withdrawing trust in the published endpoint if it loses its CA before cutover")
		oldCA := writeCertificates(server, "camunda")
		Expect(k8sClient.Delete(ctx, oldCA)).To(Succeed())
		Eventually(func(g Gomega) {
			current := publishedContract(g, server)
			g.Expect(current.Spec.Host).To(Equal(original.Spec.Host))
			g.Expect(current.Spec.CASecretRef).To(BeNil())
		}, timeout, interval).Should(Succeed())

		source := writeCertificates(server, "camunda-r1")

		By("pointing the contract at the recovered server")
		Eventually(func(g Gomega) {
			contract := publishedContract(g, server)
			g.Expect(contract.Spec.Host).To(Equal("camunda-r1-rw." + server.Namespace + ".svc"))
			g.Expect(contract.Spec.AdminCredentialsSecretRef.Name).To(Equal("camunda-r1-superuser"))
			g.Expect(contract.Spec.CASecretRef).NotTo(Equal(original.Spec.CASecretRef))
			g.Expect(publicCA(g, server, contract).Name).To(HavePrefix("camunda-r1-"))
		}, timeout, interval).Should(Succeed())

		By("waiting for the contract to reach the server it names now")
		Consistently(func(g Gomega) *v1.RecoveryOutcome {
			contract := publishedContract(g, server)
			if contract.Spec.PITR == nil {
				return nil
			}

			return contract.Spec.PITR.LastRecovery
		}, "1s", interval).Should(BeNil())

		probeContract(server)

		By("publishing the outcome")
		outcome := expectLastRecovery(server, v1.RecoveryResultCompleted)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		Expect(outcome.RequestedBy).To(Equal(request.RequestedBy))
		Expect(outcome.TargetTime).To(Equal(request.TargetTime))

		By("keeping the request and outcome if the replacement loses its CA")
		afterRecovery := publishedContract(Default, server)
		Expect(afterRecovery.Spec.Recovery).NotTo(BeNil())
		Expect(afterRecovery.Spec.PITR.LastRecovery).NotTo(BeNil())
		Expect(k8sClient.Delete(ctx, source)).To(Succeed())
		afterRecovery.Spec.CASecretRef = nil
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec).To(Equal(afterRecovery.Spec))
		}, timeout, interval).Should(Succeed())
		source.ObjectMeta = metav1.ObjectMeta{Name: source.Name, Namespace: server.Namespace}
		Expect(k8sClient.Create(ctx, source)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		By("removing the cluster and the base backup schedule it replaced")
		probeAnyEndpoint(server)
		expectGone(client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cnpgv1.Cluster{})
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-postgres"}, &corev1.ServiceAccount{},
		)).To(Succeed(), "the ServiceAccount of the server outlives the cluster it replaced")
		expectGone(
			client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cnpgv1.ScheduledBackup{},
		)

		var schedule cnpgv1.ScheduledBackup
		Eventually(func() error {
			return k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &schedule,
			)
		}, timeout, interval).Should(Succeed())
		Expect(schedule.Spec.Cluster.Name).To(Equal("camunda-r1"))

		By("recording the answer, so the request is not answered twice")
		Eventually(func(g Gomega) {
			latest := reconciledServer(server)
			g.Expect(providerState(latest).Cluster).To(Equal("camunda-r1"))
			g.Expect(providerState(latest).SystemIdentifier).To(Equal(recoveredSystemIdentifier))
			g.Expect(providerState(latest).Recovery.CompletedAt).NotTo(BeNil())
			// The answer keeps the whole record: nothing else holds the
			// cluster the server came from or the archive it read.
			g.Expect(providerState(latest).Recovery.PreviousCluster).To(Equal("camunda"))
			g.Expect(providerState(latest).Recovery.Archive).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		By("closing the archive it recovered from at the moment the contract moved")
		var closedAt metav1.Time
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].ServerName).To(Equal("camunda"))
			g.Expect(history[0].To).NotTo(BeNil())
			closedAt = *history[0].To
		}, timeout, interval).Should(Succeed())

		By("opening the archive it writes now at its first base backup")
		firstBackup := metav1.NewTime(closedAt.Add(time.Minute).Truncate(time.Second))
		completeBaseBackup(reconciledServer(server), "base-2", firstBackup)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(2))
			g.Expect(history[1].ServerName).To(Equal("camunda-r1"))
			g.Expect(history[1].From.Time).To(BeTemporally("==", firstBackup.Time))
		}, timeout, interval).Should(Succeed())

		By("keeping the outcome and the request on the contract it republishes")
		Consistently(func(g Gomega) {
			contract := publishedContract(g, server)
			g.Expect(contract.Spec.PITR.LastRecovery).NotTo(BeNil())
			g.Expect(contract.Spec.PITR.LastRecovery.Result).To(Equal(v1.RecoveryResultCompleted))
			g.Expect(contract.Spec.Recovery).NotTo(BeNil())
		}, "2s", interval).Should(Succeed())

		// The old cluster stopped writing at the cutover and the new archive
		// reaches no point before its first base backup, so the window between
		// the two lies in no interval.
		// The end of an interval is exclusive, so the moment the old archive
		// closed at is the first point of the gap. It has already passed,
		// which keeps this spec on the gap rule and off the future rule.
		gap := askForRecovery(server, closedAt.Time)
		Eventually(func(g Gomega) {
			outcome := publishedContract(g, server).Spec.PITR.LastRecovery
			g.Expect(outcome).NotTo(BeNil())
			g.Expect(outcome.RequestID).To(Equal(gap.RequestID))
			g.Expect(outcome.Result).To(Equal(v1.RecoveryResultUnavailable))
			g.Expect(outcome.Message).To(ContainSubstring("lies in none of those windows"))
		}, timeout, interval).Should(Succeed())

	})

	It("keeps the verified contract ready when it publishes a recovery refusal", func() {
		server, from := archivingServer()
		// Wait for earlier reconciles to finish before changing the contract.
		var quiet quietServer
		Eventually(func() time.Duration {
			return quiet.since(reconciledServer(server))
		}, timeout, interval).Should(BeNumerically(">", time.Second))
		ready := expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)

		request := askForRecovery(server, from.Add(-time.Hour))
		outcome := expectLastRecovery(server, v1.RecoveryResultUnavailable)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		current := conditionOf(server, v1.ConditionContractReady)
		Expect(current.Status).To(Equal(metav1.ConditionTrue))
		Expect(current.LastTransitionTime).To(Equal(ready.LastTransitionTime))
	})

	It("refuses a point that no archive of the server holds", func() {
		server, from := archivingServer()

		request := askForRecovery(server, from.Add(-time.Hour))

		outcome := expectLastRecovery(server, v1.RecoveryResultUnavailable)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		Expect(outcome.Message).To(ContainSubstring("lies in none of those windows"))

		// Nothing was built, so nothing has to be cleaned up.
		Expect(expectAnsweredRecovery(server, request.RequestID).Cluster).To(BeEmpty())
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
		)).To(MatchError(apierrors.IsNotFound, "not found"))
	})

	It("refuses a point that has not happened yet", func() {
		server, _ := archivingServer()

		// The record the server writes to is open, so its interval holds
		// every point after its first base backup. A point after now is one
		// of those, and no write-ahead log of it exists.
		request := askForRecovery(server, time.Now().Add(time.Hour))

		outcome := expectLastRecovery(server, v1.RecoveryResultUnavailable)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		Expect(outcome.Message).To(ContainSubstring("lies in the future"))

		Expect(expectAnsweredRecovery(server, request.RequestID).Cluster).To(BeEmpty())
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
		)).To(MatchError(apierrors.IsNotFound, "not found"))
	})

	It("refuses a point the retention period no longer reaches", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 7,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000001")

		// The interval of the record opens 30 days back. The bucket keeps 7
		// days, so the record reaches further than the objects do.
		from := metav1.NewTime(time.Now().Add(-30 * day).Truncate(time.Second))
		completeBaseBackup(server, "base-1", from)
		Eventually(func() []components.ArchiveRecord {
			return archiveHistory(server)
		}, timeout, interval).Should(HaveLen(1))

		request := askForRecovery(server, from.Add(day))

		outcome := expectLastRecovery(server, v1.RecoveryResultUnavailable)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		Expect(outcome.Message).To(ContainSubstring("older than the retention period"))
		Expect(outcome.Message).To(ContainSubstring("7 days"))

		Expect(expectAnsweredRecovery(server, request.RequestID).Cluster).To(BeEmpty())
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
		)).To(MatchError(apierrors.IsNotFound, "not found"))
	})

	It("reaches a raised retention period only as the archive writes past the prune", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 7,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000001")

		// The interval opens 30 days back, so every point this spec asks for
		// lies inside it. What the bucket still holds is the only question.
		from := metav1.NewTime(time.Now().Add(-30 * day).Truncate(time.Second))
		completeBaseBackup(server, "base-1", from)
		Eventually(func() []components.ArchiveRecord {
			return archiveHistory(server)
		}, timeout, interval).Should(HaveLen(1))

		By("recording the floor that a retention period of 7 days prunes to")
		Eventually(func(g Gomega) {
			archive := providerState(reconciledServer(server)).Archive
			g.Expect(archive).NotTo(BeNil())
			g.Expect(archive.ReachableFrom).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())

		By("raising the retention period to 30 days")
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			latest.Spec.PITR.RetentionDays = 30
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Eventually(func(g Gomega) {
			pitr := publishedContract(g, server).Spec.PITR
			g.Expect(pitr).NotTo(BeNil())
			g.Expect(pitr.RetentionPeriodDays).To(HaveValue(BeEquivalentTo(30)))
		}, timeout, interval).Should(Succeed())

		By("refusing a point of 20 days ago, which the shorter period pruned")
		request := askForRecovery(server, time.Now().Add(-20*day))

		outcome := expectLastRecovery(server, v1.RecoveryResultUnavailable)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		Expect(outcome.Message).To(ContainSubstring("pruned the archive to"))

		// The floor stops moving under the longer period, so the point the
		// message names is the one the server holds now.
		latest := reconciledServer(server)
		Expect(providerState(latest).Archive.ReachableFrom).NotTo(BeNil())
		Expect(outcome.Message).To(ContainSubstring(
			providerState(latest).Archive.ReachableFrom.UTC().Format(time.RFC3339),
		))
		Expect(providerState(latest).Recovery.Cluster).To(BeEmpty())

		By("recovering to a point of 3 days ago, which the archive still holds")
		askForRecovery(server, time.Now().Add(-3*day))
		expectRecoveryCluster(server)
	})

	It("keeps waiting while CloudNativePG reports a plugin phase it retries", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		// CloudNativePG registers this phase on a plugin error and requeues
		// in seconds. A recovery cluster that is seconds old reports it while
		// the plugin loads, so grading it as a failure answers the request
		// from a state the operator recovers from on its own.
		By("reporting a plugin error on the cluster the recovery built")
		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}
		Eventually(func(g Gomega) {
			var recovered cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &recovered)).To(Succeed())
			recovered.Status.Phase = cnpgv1.PhaseFailurePlugin
			recovered.Status.ReadyInstances = 0
			g.Expect(k8sClient.Status().Update(ctx, &recovered)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		By("answering nothing and keeping the cluster")
		Consistently(func(g Gomega) {
			contract := publishedContract(g, server)
			if contract.Spec.PITR != nil {
				g.Expect(contract.Spec.PITR.LastRecovery).To(BeNil())
			}
			g.Expect(k8sClient.Get(ctx, key, &cnpgv1.Cluster{})).To(Succeed())
		}, "2s", interval).Should(Succeed())

		By("completing once the plugin loads and the instances are ready")
		recoverySucceeds(server)

		outcome := expectLastRecovery(server, v1.RecoveryResultCompleted)
		Expect(outcome.Result).To(Equal(v1.RecoveryResultCompleted))
		Expect(publishedContract(Default, server).Spec.Host).
			To(Equal("camunda-r1-rw." + server.Namespace + ".svc"))
	})

	It("reports a recovery that CloudNativePG cannot finish, and removes what it built", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		setRecoveryClusterPhase(server, "camunda-r1", cnpgv1.PhaseUnrecoverable, "")

		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.Message).To(ContainSubstring(cnpgv1.PhaseUnrecoverable))

		expectGone(
			client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
		)

		// The server the restore started from is untouched.
		var running cnpgv1.Cluster
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &running,
		)).To(Succeed())
		Expect(publishedContract(Default, server).Spec.Host).To(Equal("camunda-rw." + server.Namespace + ".svc"))
	})

	It("takes no request from a contract that says nobody rolls the server back", func() {
		server := serverInNamespace(nil)
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)

		// A server without an archive publishes pitr.recovery: external. A
		// request on that contract was written against a server that never
		// offered to roll itself back, so the server does not take it.
		Expect(publishedContract(Default, server).Spec.PITR.Recovery).To(Equal(v1.RecoveryModeExternal))
		askForRecovery(server, time.Now().Add(-time.Hour))

		Consistently(func(g Gomega) {
			contract := publishedContract(g, server)
			g.Expect(contract.Spec.PITR.LastRecovery).To(BeNil())
			g.Expect(providerState(reconciledServer(server)).Recovery).To(BeNil())
		}, "2s", interval).Should(Succeed())
	})

	It("takes no request from a contract that another server owns", func() {
		namespace := "dbs-" + utilrand.String(8)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: namespace},
		})).To(Succeed())

		from := metav1.NewTime(time.Now().Add(-2 * time.Hour).Truncate(time.Second))
		shared := client.ObjectKey{Namespace: namespace, Name: "shared"}

		// The first server publishes the contract, so it is the controller of
		// it.
		owner := archivingServerIn(namespace, "camunda", "shared", from)
		writeSuperuserSecret(owner)
		expectCondition(owner, v1.ConditionContractReady, metav1.ConditionTrue)

		// The second names the same contract. The guard of its contract
		// component blocks while the first server holds the name, so it
		// publishes nothing and the contract stays as the first wrote it.
		loser := archivingServerIn(namespace, "second", "shared", from)
		writeSuperuserSecret(loser)
		Eventually(func(g Gomega) {
			var contract v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, shared, &contract)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&contract, reconciledServer(owner))).To(BeTrue())
			g.Expect(metav1.IsControlledBy(&contract, reconciledServer(loser))).To(BeFalse())
		}, timeout, interval).Should(Succeed())

		askForRecoveryOn(owner, shared, from.Add(time.Hour))

		Eventually(func(g Gomega) {
			recovery := providerState(reconciledServer(owner)).Recovery
			g.Expect(recovery).NotTo(BeNil())
			g.Expect(recovery.Cluster).To(Equal("camunda-r1"))
		}, timeout, interval).Should(Succeed())

		// The request names the archive and the endpoint of the first server.
		// A server that reads it off a contract it does not own recovers its
		// own archive and answers a question nobody asked it.
		Consistently(func(g Gomega) {
			g.Expect(providerState(reconciledServer(loser)).Recovery).To(BeNil())
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: namespace, Name: "second-r1"}, &cnpgv1.Cluster{},
			)).To(MatchError(apierrors.IsNotFound, "not found"))

			var contract v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, shared, &contract)).To(Succeed())
			g.Expect(contract.Spec.PITR).NotTo(BeNil())
			g.Expect(contract.Spec.PITR.LastRecovery).To(BeNil())
		}, "2s", interval).Should(Succeed())
	})

	It("keeps the archive of a running recovery that the spec takes away", func() {
		server, from := archivingServer()
		request := askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		recorded := providerState(reconciledServer(server)).Recovery.Archive
		Expect(recorded).NotTo(BeNil())

		storeKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		var store barmanobjectstore.ObjectStore
		Expect(k8sClient.Get(ctx, storeKey, &store)).To(Succeed())
		reading := store.Spec.Configuration.DestinationPath
		rendered := archiveOnCluster(Default, server)

		By("removing the archive while the rollback is unanswered")
		setArchive(server, nil)

		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(ready.Message).To(ContainSubstring("Put spec.pitr and spec.backupStorage back"))

		// The rollback recovers out of this archive, so the removal reaches
		// neither the archive it reads nor the record that holds the point it
		// asked for, and nobody is answered that there is no archive.
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, storeKey, &store)).To(Succeed())
			g.Expect(store.Spec.Configuration.DestinationPath).To(Equal(reading))
			g.Expect(archiveOnCluster(g, server)).To(Equal(rendered))

			archive := providerState(reconciledServer(server)).Archive
			g.Expect(archive).NotTo(BeNil())
			g.Expect(archive.History).To(HaveLen(1))
			g.Expect(archive.History[0].To).To(BeNil())

			g.Expect(publishedContract(g, server).Spec.PITR.LastRecovery).To(BeNil())
		}, "2s", interval).Should(Succeed())

		By("finishing the rollback the removal was held for")
		recoverySucceeds(server)

		outcome := expectLastRecovery(server, v1.RecoveryResultCompleted)
		Expect(outcome.RequestID).To(Equal(request.RequestID))

		By("applying the removal once the rollback is answered")
		expectGone(storeKey, &barmanobjectstore.ObjectStore{})
		Eventually(func(g Gomega) {
			contract := publishedContract(g, server)
			g.Expect(contract.Spec.PITR).NotTo(BeNil())
			g.Expect(contract.Spec.PITR.Enabled).To(BeFalse())
		}, timeout, interval).Should(Succeed())
	})

	It("keeps building the cluster it recorded when the archive history moves", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		expectRecoveryCluster(server)

		// The name of the recovery cluster is derived from the number of
		// archives. A recovery that read it again after the history grew would
		// build a second cluster and abandon the first.
		settleStatus(server, func(state *components.Server) {
			grown := func(record components.ArchiveRecord) bool { return record.ServerName == "camunda-x" }
			if !slices.ContainsFunc(state.Archive.History, grown) {
				state.Archive.History = append(state.Archive.History, components.ArchiveRecord{
					ServerName: "camunda-x",
					From:       from,
					To:         &from,
				})
			}
		})

		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		Expect(providerState(reconciledServer(server)).Cluster).To(Equal("camunda-r1"))
		expectAbsent(server, "camunda-r2")
	})

	It("keeps the answer of a refusal when its status write is lost", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		setRecoveryClusterPhase(server, "camunda-r1", cnpgv1.PhaseUnrecoverable, "")
		expectLastRecovery(server, v1.RecoveryResultFailed)
		published := moveLastRecovery(server)

		// The look that finds the record incomplete reads the answer back off
		// the contract. It neither answers again nor builds a second cluster.
		By("losing the record of the answer")
		loseRecord(
			server,
			func(status *components.Server) {
				status.Recovery.CompletedAt = nil
				status.Recovery.Result = ""
			},
			func(status *components.Server) bool {
				return status.Recovery.CompletedAt != nil && status.Recovery.CompletedAt.Equal(&published)
			},
		)
		Expect(providerState(reconciledServer(server)).Recovery.Result).To(Equal(v1.RecoveryResultFailed))
		Expect(expectLastRecovery(server, v1.RecoveryResultFailed).Message).
			To(ContainSubstring(cnpgv1.PhaseUnrecoverable))

		// The refusal is answered before the cluster it abandons goes: the
		// cleanup runs on the look that reads the answer back, not on the one
		// that wrote it. So the removal is waited for, not assumed.
		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}
		Eventually(func() error {
			return k8sClient.Get(ctx, key, &cnpgv1.Cluster{})
		}, timeout, interval).ShouldNot(Succeed())

		// It stays gone. A look that read the record as unanswered builds it
		// again under the same name.
		Consistently(func() error {
			return k8sClient.Get(ctx, key, &cnpgv1.Cluster{})
		}, "2s", interval).ShouldNot(Succeed())
	})

	It("publishes the answer again on a contract that was replaced under its name", func() {
		server, from := archivingServer()
		request := askForRecovery(server, from.Add(-time.Hour))
		expectLastRecovery(server, v1.RecoveryResultUnavailable)

		By("losing the answer that the contract carried")
		Eventually(func(g Gomega) {
			var contract v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, contractKey(server), &contract)).To(Succeed())
			contract.Spec.PITR.LastRecovery = nil
			g.Expect(k8sClient.Update(ctx, &contract)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		outcome := expectLastRecovery(server, v1.RecoveryResultUnavailable)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		Expect(outcome.Message).To(ContainSubstring("lies in none of those windows"))
	})

	It("finishes the recovery it started before it answers one that arrived later", func() {
		server, from := archivingServer()
		first := askForRecovery(server, from.Add(time.Hour))

		expectRecoveryCluster(server)

		By("asking for another point while the first recovery builds")
		second := askForRecovery(server, from.Add(90*time.Minute))
		Consistently(func() string {
			return providerState(reconciledServer(server)).Recovery.RequestID
		}, "1s", interval).Should(Equal(first.RequestID))

		recoverySucceeds(server)

		By("answering the first, then starting the second under a name of its own")
		Eventually(func(g Gomega) {
			outcome := publishedContract(g, server).Spec.PITR.LastRecovery
			g.Expect(outcome).NotTo(BeNil())
			g.Expect(outcome.RequestID).To(Equal(first.RequestID))
			g.Expect(outcome.Result).To(Equal(v1.RecoveryResultCompleted))
		}, timeout, interval).Should(Succeed())
		probeAnyEndpoint(server)

		completeBaseBackup(reconciledServer(server), "base-2", metav1.Now())
		Eventually(func(g Gomega) {
			recovery := providerState(reconciledServer(server)).Recovery
			g.Expect(recovery.RequestID).To(Equal(second.RequestID))
			g.Expect(recovery.Cluster).NotTo(Equal("camunda-r1"))
		}, timeout, interval).Should(Succeed())
	})

	It("refuses a recovery whose name is taken by a cluster it does not own", func() {
		server, from := archivingServer()

		// It carries the label of this server and no owner reference. A label
		// is a value anybody can write, so it is not what says who owns a
		// cluster that holds a database.
		Expect(k8sClient.Create(ctx, &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda-r1",
				Namespace: server.Namespace,
				Labels:    map[string]string{labels.DatabaseServerKey: server.Name},
			},
			Spec: cnpgv1.ClusterSpec{
				Instances:            1,
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "1Gi"},
			},
		})).To(Succeed())

		askForRecovery(server, from.Add(time.Hour))

		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.Message).To(ContainSubstring("does not own it"))

		// The occupant holds somebody else's data. It stays.
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
		)).To(Succeed())
	})

	It("refuses a recovery while another owner controls its ServiceAccount", func() {
		server, from := archivingServer()

		other := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "holder", Namespace: server.Namespace}}
		Expect(k8sClient.Create(ctx, other)).To(Succeed())
		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-postgres"}
		Eventually(func(g Gomega) {
			var account corev1.ServiceAccount
			g.Expect(k8sClient.Get(ctx, key, &account)).To(Succeed())
			account.OwnerReferences = []metav1.OwnerReference{{
				APIVersion: "v1",
				Kind:       "ConfigMap",
				Name:       other.Name,
				UID:        other.UID,
				Controller: new(true),
			}}
			g.Expect(k8sClient.Update(ctx, &account)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		askForRecovery(server, from.Add(time.Hour))

		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.Message).To(ContainSubstring(`ServiceAccount "camunda-postgres"`))
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
		)).To(MatchError(apierrors.IsNotFound, "not found"))
	})

	It("waits for both credential keys before moving to the recovered cluster", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		name := recoveryCluster(server)
		writeCertificates(server, name)
		credentials := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: server.Namespace, Name: name + "-superuser"},
			Data:       map[string][]byte{"username": []byte("postgres")},
		}
		Expect(k8sClient.Create(ctx, credentials)).To(Succeed())
		setRecoveryClusterPhase(server, name, cnpgv1.PhaseHealthy, recoveredSystemIdentifier)
		Consistently(func(g Gomega) string {
			return publishedContract(g, server).Spec.Host
		}, "2s", interval).Should(Equal("camunda-rw." + server.Namespace + ".svc"))
		credentials.Data["password"] = []byte("secret")
		Expect(k8sClient.Update(ctx, credentials)).To(Succeed())
		probeContract(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
	})

	It("abandons a rollback whose cluster another owner took after the cutover", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		bringRecoveryClusterUp(server, "camunda-r1")

		By("waiting until the contract points at the recovered cluster")
		host := "camunda-r1-rw." + server.Namespace + ".svc"
		Eventually(func(g Gomega) {
			g.Expect(providerState(reconciledServer(server)).Cluster).To(Equal("camunda-r1"))
			g.Expect(publishedContract(g, server).Spec.Host).To(Equal(host))
		}, timeout, interval).Should(Succeed())

		By("losing the CA of the original cluster before the replacement changes owners")
		original := writeCertificates(server, server.Name)
		Expect(k8sClient.Delete(ctx, original)).To(Succeed())

		// What a delete and a create under the derived name leaves behind: a
		// converged cluster of that name that holds the database of somebody
		// else. The name of a recovery cluster comes back once the number of
		// archives comes back, so it is a name anybody can take.
		By("giving the recovered cluster to another server")
		stranger := serverNamed(server.Namespace, "stranger", "stranger", nil)
		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}
		Eventually(func(g Gomega) {
			var taken cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &taken)).To(Succeed())
			taken.OwnerReferences = []metav1.OwnerReference{{
				APIVersion: v1.GroupVersion.String(),
				Kind:       "DatabaseServer",
				Name:       stranger.Name,
				UID:        reconciledServer(stranger).UID,
				Controller: new(true),
			}}
			g.Expect(k8sClient.Update(ctx, &taken)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		// The probe is the last thing the server waits for before it declares
		// a rollback complete, so writing it leaves the ownership test as the
		// only thing that can stop the cutover.
		probeAnyEndpoint(server)

		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.Message).To(ContainSubstring("does not own it"))

		By("withdrawing trust in the abandoned cluster until the original CA is repaired")
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
		}, timeout, interval).Should(Succeed())
		original.ObjectMeta = metav1.ObjectMeta{Name: original.Name, Namespace: server.Namespace}
		Expect(k8sClient.Create(ctx, original)).To(Succeed())

		By("running from the cluster it came from again")
		Eventually(func(g Gomega) {
			g.Expect(providerState(reconciledServer(server)).Cluster).To(Equal("camunda"))
			g.Expect(publishedContract(g, server).Spec.Host).
				To(Equal("camunda-rw." + server.Namespace + ".svc"))
		}, timeout, interval).Should(Succeed())

		Consistently(func(g Gomega) {
			// The cluster that holds the data of this server is still there.
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cnpgv1.Cluster{},
			)).To(Succeed())

			// So is the one it does not own, with the owner it was given.
			var taken cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, key, &taken)).To(Succeed())
			g.Expect(metav1.IsControlledBy(&taken, reconciledServer(stranger))).To(BeTrue())
		}, "2s", interval).Should(Succeed())
	})

	It("abandons a rollback whose cluster is on its way out after the cutover", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		bringRecoveryClusterUp(server, "camunda-r1")

		By("waiting until the contract points at the recovered cluster")
		host := "camunda-r1-rw." + server.Namespace + ".svc"
		Eventually(func(g Gomega) {
			g.Expect(providerState(reconciledServer(server)).Cluster).To(Equal("camunda-r1"))
			g.Expect(publishedContract(g, server).Spec.Host).To(Equal(host))
		}, timeout, interval).Should(Succeed())

		// A cluster that is going keeps the phase it last reached, and that
		// phase is healthy here. Publishing it and removing what it replaced
		// leaves the server with no cluster at all.
		By("removing the recovered cluster while it still reports a healthy phase")
		holdRecoveryCluster(server, "camunda-r1")
		Expect(k8sClient.Delete(ctx, &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda-r1", Namespace: server.Namespace},
		})).To(Succeed())
		expectTerminating(server, "camunda-r1")

		// The probe is the last thing the server waits for before it declares
		// a rollback complete, so writing it leaves the deletion stamp as the
		// only thing that can stop the cutover.
		probeAnyEndpoint(server)

		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.Message).To(ContainSubstring("is being removed"))

		By("running from the cluster it came from again")
		Eventually(func(g Gomega) {
			g.Expect(providerState(reconciledServer(server)).Cluster).To(Equal("camunda"))
			g.Expect(publishedContract(g, server).Spec.Host).
				To(Equal("camunda-rw." + server.Namespace + ".svc"))
		}, timeout, interval).Should(Succeed())

		// The cluster that holds the data of this server is still there.
		Consistently(func() error {
			return k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cnpgv1.Cluster{},
			)
		}, "2s", interval).Should(Succeed())

		releaseRecoveryCluster(server, "camunda-r1")
	})

	It("refuses the cluster it goes back to when another owner took that one", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		bringRecoveryClusterUp(server, "camunda-r1")

		Eventually(func() string {
			return providerState(reconciledServer(server)).Cluster
		}, timeout, interval).Should(Equal("camunda-r1"))

		// Nothing applies over the cluster the rollback replaced while the
		// rollback runs, so it keeps whatever owner it is given here.
		By("taking the previous cluster away from the server")
		previous := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, previous, &cluster)).To(Succeed())
			cluster.OwnerReferences = nil
			g.Expect(k8sClient.Update(ctx, &cluster)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		// The server goes back to the previous cluster in the same pass that
		// abandons the rollback, so that pass is the one that has to read the
		// name it goes back to.
		//
		// The cluster component applies a cluster of that name on every look
		// once status.cluster names it, and a delete that lands inside a look
		// is put back by the same look. Deleting on every poll leaves the read
		// that abandons the rollback the one that wins.
		//
		// The answer is read off the record, not off the contract. The server
		// goes back to a name it does not own, and it withdraws the contract
		// with everything else that names that cluster.
		By("removing the cluster the rollback built until the server reads it gone")
		recovered := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}
		Eventually(func(g Gomega) {
			var cluster cnpgv1.Cluster
			if err := k8sClient.Get(ctx, recovered, &cluster); err == nil {
				g.Expect(k8sClient.Delete(ctx, &cluster)).To(Succeed())
			}

			recorded := providerState(reconciledServer(server)).Recovery
			g.Expect(recorded).NotTo(BeNil())
			g.Expect(recorded.CompletedAt).NotTo(BeNil())
			g.Expect(recorded.Result).To(Equal(v1.RecoveryResultFailed))
			g.Expect(recorded.Message).To(ContainSubstring("was removed"))
		}, timeout, interval).Should(Succeed())

		taken := expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		Expect(taken.Message).To(ContainSubstring(`CloudNativePG cluster "camunda"`))

		Consistently(func(g Gomega) {
			var cluster cnpgv1.Cluster
			g.Expect(k8sClient.Get(ctx, previous, &cluster)).To(Succeed())
			g.Expect(cluster.OwnerReferences).To(BeEmpty())
		}, "2s", interval).Should(Succeed())
	})

	It("keeps a retained recovery answer readable when a rename also stops archiving", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		key := client.ObjectKey{Namespace: server.Namespace, Name: "replacement"}
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			latest.Spec.DatabaseServerConfig = key.Name
			applyArchive(&latest.Spec, nil)
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
		Eventually(func(g Gomega) {
			var current v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, key, &current)).To(Succeed())
			g.Expect(current.Spec.PITR.Enabled).To(BeFalse())
		}, timeout, interval).Should(Succeed())

		// The restore checks who answers the request before it reads the result.
		Consistently(func(g Gomega) {
			held := publishedContract(g, server)
			g.Expect(held.OperatorRecovers()).To(BeTrue())
			g.Expect(held.Spec.PITR.LastRecovery).NotTo(BeNil())
			g.Expect(held.Spec.PITR.LastRecovery.Result).To(Equal(v1.RecoveryResultCompleted))
		}, "2s", interval).Should(Succeed())
	})

	It("holds the contract it publishes until the recovery on it is answered", func() {
		server, from := archivingServer()
		previousRoot := publicCA(Default, server, publishedContract(Default, server)).Data[components.CAKey]
		askForRecovery(server, from.Add(time.Hour))

		expectRecoveryCluster(server)

		By("naming another contract while the recovery runs")
		renamed := "camunda-" + strings.ToLower(utilrand.String(5))
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			latest.Spec.DatabaseServerConfig = renamed
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		ready := expectCondition(server, v1.ConditionReady, metav1.ConditionFalse)
		Expect(ready.Message).To(ContainSubstring("Set spec.databaseServerConfig back"))

		// Nothing is published under the new name while the rollback runs.
		renamedKey := client.ObjectKey{Namespace: server.Namespace, Name: renamed}
		Consistently(func() error {
			return k8sClient.Get(ctx, renamedKey, &v1.DatabaseServerConfig{})
		}, "1s", interval).ShouldNot(Succeed())

		By("finishing the recovery on the contract that asked for it")
		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		By("publishing the new name")
		Eventually(func() error {
			return k8sClient.Get(ctx, renamedKey, &v1.DatabaseServerConfig{})
		}, timeout, interval).Should(Succeed())

		// The contract that asked is the only place the answer is published,
		// so the rename leaves it where it is. Whoever asked reads the result
		// there, however long they take to look.
		Consistently(func(g Gomega) {
			contract := publishedContract(g, server)
			g.Expect(contract.Spec.PITR.LastRecovery).NotTo(BeNil())
			g.Expect(contract.Spec.PITR.LastRecovery.Result).To(Equal(v1.RecoveryResultCompleted))
		}, "2s", interval).Should(Succeed())

		By("rotating trust on both names before the restore reads its answer")
		answered := publishedContract(Default, server).Spec
		source := writeCertificates(server, recoveryCluster(server))
		source.Data["ca.crt"] = append(source.Data["ca.crt"], previousRoot...)
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		Eventually(func(g Gomega) {
			var current v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, renamedKey, &current)).To(Succeed())
			g.Expect(publicCA(g, server, &current).Data[components.CAKey]).To(Equal(source.Data["ca.crt"]))
			held := publishedContract(g, server)
			g.Expect(held.Spec.CASecretRef).To(Equal(current.Spec.CASecretRef))
			held.Spec.CASecretRef = answered.CASecretRef
			g.Expect(held.Spec).To(Equal(answered))
		}, timeout, interval).Should(Succeed())

		By("withdrawing trust from both names if a quota blocks the next rotation during an archive failure")
		retained := publishedContract(Default, server)
		Expect(retained.Spec.Recovery).NotTo(BeNil())
		Expect(retained.Spec.PITR.LastRecovery).To(Equal(answered.PITR.LastRecovery))
		shareCA(retained)
		Expect(k8sClient.Delete(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      server.Spec.BackupStorage.ObjectStorageRef,
				Namespace: server.Namespace,
			},
		})).To(Succeed())
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		backupLists.refuseSecrets(server.Namespace)
		DeferCleanup(backupLists.refuseSecrets, "")
		chain, _, err := cert.GenerateSelfSignedCertKey(answered.Host, nil, nil)
		Expect(err).NotTo(HaveOccurred())
		_, next := pem.Decode(chain)
		source.Data["ca.crt"] = append(source.Data["ca.crt"], next...)
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		Eventually(func(g Gomega) {
			var current v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, renamedKey, &current)).To(Succeed())
			g.Expect(current.Spec.CASecretRef).To(BeNil())
		}, timeout, interval).Should(Succeed())
		expectCAWithdrawn(server, retained)
	})

	It("leaves a cluster it does not own where it is when it cleans up", func() {
		server, from := archivingServer()

		// The label of this server, and no owner reference. The cleanup runs
		// over a label selector, and a label is a value anybody can write.
		stranger := &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda-stranger",
				Namespace: server.Namespace,
				Labels:    map[string]string{labels.DatabaseServerKey: server.Name},
			},
			Spec: cnpgv1.ClusterSpec{
				Instances:            1,
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "1Gi"},
			},
		}
		Expect(k8sClient.Create(ctx, stranger)).To(Succeed())

		askForRecovery(server, from.Add(time.Hour))
		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		expectGone(client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cnpgv1.Cluster{})
		Consistently(func() error {
			return k8sClient.Get(ctx, client.ObjectKeyFromObject(stranger), &cnpgv1.Cluster{})
		}, "2s", interval).Should(Succeed())
	})

	It("waits for the cluster of a refused recovery to go before it builds again", func() {
		server, from := archivingServer()
		first := askForRecovery(server, from.Add(time.Hour))

		// CloudNativePG holds its cluster while it takes the instances down.
		// The name of the next recovery is the name this one is still using.
		holdRecoveryCluster(server, "camunda-r1")
		setRecoveryClusterPhase(server, "camunda-r1", cnpgv1.PhaseUnrecoverable, "")
		Expect(expectLastRecovery(server, v1.RecoveryResultFailed).RequestID).To(Equal(first.RequestID))
		expectTerminating(server, "camunda-r1")

		By("asking again while the cluster of the refusal is still going")
		second := askForRecovery(server, from.Add(90*time.Minute))
		Eventually(func(g Gomega) {
			g.Expect(providerState(reconciledServer(server)).Recovery.RequestID).To(Equal(second.RequestID))
		}, timeout, interval).Should(Succeed())

		// Grading the cluster that is going answers the new request from the
		// state of the dead one, and it answers it at once.
		Consistently(func(g Gomega) string {
			return publishedContract(g, server).Spec.PITR.LastRecovery.RequestID
		}, "2s", interval).Should(Equal(first.RequestID))

		By("letting it go")
		releaseRecoveryCluster(server, "camunda-r1")

		Eventually(func(g Gomega) {
			var rebuilt cnpgv1.Cluster
			key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}
			g.Expect(k8sClient.Get(ctx, key, &rebuilt)).To(Succeed())
			g.Expect(rebuilt.DeletionTimestamp.IsZero()).To(BeTrue())
			g.Expect(rebuilt.Spec.Bootstrap.Recovery.RecoveryTarget.TargetTime).
				To(Equal(second.TargetTime))
		}, timeout, interval).Should(Succeed())
	})

	It("restores from the archive without recreating a missing source as an empty database", func() {
		server, from := archivingServer()
		key := client.ObjectKeyFromObject(server)
		original := mustCluster(Default, key)
		Expect(k8sClient.Delete(ctx, original)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
		}, timeout, interval).Should(Succeed())

		request := askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)
		expectAbsent(server, server.Name)
		Expect(providerState(reconciledServer(server)).SystemIdentifier).To(Equal(original.Status.SystemID))

		recoverySucceeds(server)
		Expect(expectLastRecovery(server, v1.RecoveryResultCompleted).RequestID).To(Equal(request.RequestID))
		expectAbsent(server, server.Name)
		Expect(publishedContract(Default, server).Spec.Host).To(Equal(recoveryHost(server)))
	})

	It("recreates a lost contract on the verified original when the replacement fails", func() {
		server, from := archivingServer()
		original := publishedContract(Default, server).Spec
		request := askForRecovery(server, from.Add(time.Hour))
		name := recoveryCluster(server)
		bringRecoveryClusterUp(server, name)
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.Host).To(Equal(recoveryHost(server)))
		}, timeout, interval).Should(Succeed())

		By("losing the contract and the replacement before the next recovery check")
		liveReads.denyContract(contractKey(server))
		DeferCleanup(liveReads.denyContract, client.ObjectKey{})
		setRecoveryClusterPhase(server, name, cnpgv1.PhaseUnrecoverable, recoveredSystemIdentifier)
		ca := writeCertificates(server, server.Name)
		Expect(k8sClient.Delete(ctx, ca)).To(Succeed())
		Expect(k8sClient.Delete(ctx, publishedContract(Default, server))).To(Succeed())
		liveReads.denyContract(client.ObjectKey{})

		By("keeping the cutover record until the original endpoint can prove its identity")
		expectConditionReason(server, v1.ConditionContractReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
		Expect(providerState(reconciledServer(server)).Cluster).To(Equal(name))
		Expect(k8sClient.Get(ctx, contractKey(server), &v1.DatabaseServerConfig{})).
			To(MatchError(apierrors.IsNotFound, "not found"))
		ca.ObjectMeta = metav1.ObjectMeta{Name: ca.Name, Namespace: server.Namespace}
		Expect(k8sClient.Create(ctx, ca)).To(Succeed())
		Expect(expectLastRecovery(server, v1.RecoveryResultFailed).RequestID).To(Equal(request.RequestID))
		restored := publishedContract(Default, server).Spec
		Expect(restored.Host).To(Equal(original.Host))
		Expect(restored.CASecretRef).To(Equal(original.CASecretRef))
		Expect(restored.AdminCredentialsSecretRef).To(Equal(original.AdminCredentialsSecretRef))
		Expect(providerState(reconciledServer(server)).Cluster).To(Equal(server.Name))
		Expect(mustCluster(Default, client.ObjectKeyFromObject(server)).DeletionTimestamp).To(BeNil())
	})

	It("keeps the original endpoint until the cutover identities reach status", func() {
		server, from := archivingServer()
		request := askForRecovery(server, from.Add(time.Hour))
		name := recoveryCluster(server)
		original := publishedContract(Default, server)
		attempted := objectStoreApplies.blockCutover(client.ObjectKeyFromObject(server))
		DeferCleanup(func() { objectStoreApplies.blockCutover(client.ObjectKey{}) })
		bringRecoveryClusterUp(server, name)
		Eventually(attempted, timeout, interval).Should(Receive())
		Expect(publishedContract(Default, server).Spec.Host).To(Equal(original.Spec.Host))
		Expect(publishedContract(Default, server).Spec.CASecretRef).To(Equal(original.Spec.CASecretRef))
		state := providerState(reconciledServer(server))
		Expect(state.Cluster).To(Equal(server.Name))
		Expect(state.Recovery.ClusterUID).To(BeEmpty())

		By("suspending the server before the next status write can succeed")
		suspend(server)
		objectStoreApplies.blockCutover(client.ObjectKey{})
		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		Expect(publishedContract(Default, server).Spec.Host).To(Equal(original.Spec.Host))
		Expect(mustCluster(Default, client.ObjectKeyFromObject(server)).DeletionTimestamp).To(BeNil())
	})

	It("waits to suspend until a fresh probe permits source cleanup", func() {
		server, from := archivingServer()
		request := askForRecovery(server, from.Add(time.Hour))
		recoverySucceeds(server)
		record := expectAnsweredRecovery(server, request.RequestID)
		Expect(record.Result).To(Equal(v1.RecoveryResultCompleted))
		previous := client.ObjectKeyFromObject(server)
		active := client.ObjectKey{Namespace: server.Namespace, Name: record.Cluster}

		By("rotating the credentials while the completion still needs a current probe")
		var secret corev1.Secret
		key := client.ObjectKey{Namespace: server.Namespace, Name: active.Name + "-superuser"}
		Expect(k8sClient.Get(ctx, key, &secret)).To(Succeed())
		secret.Data["password"] = []byte("rotated")
		Expect(k8sClient.Update(ctx, &secret)).To(Succeed())
		suspend(server)
		Eventually(func(g Gomega) {
			latest := reconciledServer(server)
			g.Expect(latest.Status.ObservedGeneration).To(Equal(latest.Generation))
			g.Expect(mustCluster(g, active).Annotations).To(HaveKeyWithValue("cnpg.io/hibernation", "off"))
			g.Expect(mustCluster(g, previous).UID).To(Equal(record.PreviousClusterUID))
			g.Expect(apierrors.IsNotFound(k8sClient.Get(ctx, previous, &cnpgv1.ScheduledBackup{}))).To(BeTrue())
		}, timeout, interval).Should(Succeed())
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, string(component.PendingSuspension))

		By("guarding the first backup and reporting a WAL outage while the replacement still runs")
		latest := reconciledServer(server)
		stoppedAt := metav1.NewTime(metav1.Now().Rfc3339Copy().Add(-2 * components.ArchiveOutageGracePeriod))
		completeBaseBackup(latest, "base-2", stoppedAt)
		Eventually(func(g Gomega) {
			g.Expect(archiveHistory(server)).To(HaveLen(2))
		}, timeout, interval).Should(Succeed())
		reportArchiving(latest, metav1.ConditionFalse, stoppedAt)
		expectConditionReason(server, v1.ConditionArchiveReady, metav1.ConditionFalse, v1.ReasonArchiveFailing)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(2))
			g.Expect(history[1].ServerName).To(Equal(active.Name))
			g.Expect(history[1].UnverifiedFrom).NotTo(BeNil())
			g.Expect(history[1].UnverifiedFrom.Time).To(BeTemporally("==", stoppedAt.Time))
		}, timeout, interval).Should(Succeed())
		var schedule cnpgv1.ScheduledBackup
		Expect(k8sClient.Get(ctx, active, &schedule)).To(Succeed())
		Expect(schedule.Spec.Suspend).To(HaveValue(BeTrue()))

		probeContract(server)
		expectGone(previous, &cnpgv1.Cluster{})
		hibernate(reconciledServer(server))
		expectConditionReason(server, v1.ConditionClusterReady, metav1.ConditionTrue, string(component.Suspended))
	})

	It("finishes a recovery that the spec suspends after the contract moved", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		bringRecoveryClusterUp(server, "camunda-r1")
		Eventually(func() string {
			return providerState(reconciledServer(server)).Cluster
		}, timeout, interval).Should(Equal("camunda-r1"))

		// Past the cutover the contract already names the recovered server and
		// the old cluster is on its way out. Refusing here leaves the server
		// on a cluster nothing points at.
		suspend(server)

		probeContract(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
		expectGone(client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cnpgv1.Cluster{})
	})

	It("rejects a recreated original when the replacement fails", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		bringRecoveryClusterUp(server, "camunda-r1")
		host := "camunda-r1-rw." + server.Namespace + ".svc"
		Eventually(func(g Gomega) string {
			return publishedContract(g, server).Spec.Host
		}, timeout, interval).Should(Equal(host))

		By("recreating the original under a different UID with the same owner, major and system identifier")
		key := client.ObjectKeyFromObject(server)
		original := mustCluster(Default, key)
		Expect(k8sClient.Delete(ctx, original)).To(Succeed())
		expectGone(key, &cnpgv1.Cluster{})
		recreated := &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{
				Name: key.Name, Namespace: key.Namespace,
				Labels: original.Labels, OwnerReferences: original.OwnerReferences,
			},
			Spec: original.Spec,
		}
		Expect(k8sClient.Create(ctx, recreated)).To(Succeed())
		Expect(recreated.UID).NotTo(Equal(original.UID))
		recreated.Status = original.Status
		Expect(k8sClient.Status().Update(ctx, recreated)).To(Succeed())

		By("losing the replacement and its CA before the probe")
		Expect(k8sClient.Delete(ctx, writeCertificates(server, "camunda-r1"))).To(Succeed())
		setRecoveryClusterPhase(server, "camunda-r1", cnpgv1.PhaseUnrecoverable, recoveredSystemIdentifier)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonPostgresVersionUncertain)
		Eventually(func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
		}, timeout, interval).Should(Succeed())
		Consistently(func(g Gomega) {
			g.Expect(mustCluster(g, key).ResourceVersion).To(Equal(recreated.ResourceVersion))
			g.Expect(publishedContract(g, server).Spec.Host).To(Equal(host))
			g.Expect(publishedContract(g, server).Spec.CASecretRef).To(BeNil())
			g.Expect(providerState(reconciledServer(server)).Recovery.PreviousClusterUID).To(Equal(original.UID))
		}, "2s", interval).Should(Succeed())
	})

	It("gives the server back to the cluster it came from when the new one fails", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		bringRecoveryClusterUp(server, "camunda-r1")
		Eventually(func() string {
			return providerState(reconciledServer(server)).Cluster
		}, timeout, interval).Should(Equal("camunda-r1"))

		// It broke after the contract moved to it. The cluster it replaced is
		// still there and still holds the data, so that is where the server
		// goes back to.
		setRecoveryClusterPhase(server, "camunda-r1", cnpgv1.PhaseUnrecoverable, "")

		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.Message).To(ContainSubstring("runs from \"camunda\" again"))

		Eventually(func(g Gomega) {
			latest := reconciledServer(server)
			g.Expect(providerState(latest).Cluster).To(Equal("camunda"))
			g.Expect(providerState(latest).SystemIdentifier).To(Equal("7000000000000000001"))
			g.Expect(providerState(latest).Recovery.Cluster).To(BeEmpty())
		}, timeout, interval).Should(Succeed())

		Eventually(func(g Gomega) string {
			return publishedContract(g, server).Spec.Host
		}, timeout, interval).Should(Equal("camunda-rw." + server.Namespace + ".svc"))

		// The archive of the cluster the server runs from stays open: the
		// contract never settled on the recovered one.
		history := archiveHistory(server)
		Expect(history).To(HaveLen(1))
		Expect(history[0].To).To(BeNil())
	})

	It("names no cluster in the record when it refuses one it does not own", func() {
		server, from := archivingServer()

		Expect(k8sClient.Create(ctx, &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda-r1",
				Namespace: server.Namespace,
				Labels:    map[string]string{labels.DatabaseServerKey: server.Name},
			},
			Spec: cnpgv1.ClusterSpec{
				Instances:            1,
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "1Gi"},
			},
		})).To(Succeed())

		askForRecovery(server, from.Add(time.Hour))
		expectLastRecovery(server, v1.RecoveryResultFailed)

		// The cleanup reads that name. A refusal owns no cluster.
		Eventually(func(g Gomega) {
			g.Expect(providerState(reconciledServer(server)).Recovery.Cluster).To(BeEmpty())
		}, timeout, interval).Should(Succeed())
		Consistently(func() error {
			return k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
			)
		}, "2s", interval).Should(Succeed())
	})

	It("keeps the original cluster when the probed contract loses its CA before completion", func() {
		server, from := archivingServer()
		original := mustCluster(Default, client.ObjectKeyFromObject(server))
		originalArchive := archiveHistory(server)[0]
		Expect(originalArchive.ServerName).To(Equal(original.Name))
		Expect(originalArchive.To).To(BeNil())

		request := askForRecovery(server, from.Add(time.Hour))
		bringRecoveryClusterUp(server, "camunda-r1")

		By("withdrawing trust on the same contract after the successful probe")
		withdrawn := make(chan error, 1)
		backupLists.onNextOutcome(func() {
			var live v1.DatabaseServerConfig
			if err := k8sClient.Get(ctx, contractKey(server), &live); err != nil {
				withdrawn <- err
				return
			}
			live.Spec.CASecretRef = nil
			withdrawn <- k8sClient.Update(ctx, &live)
		})
		DeferCleanup(func() { backupLists.onNextOutcome(nil) })
		probeContract(server)
		Eventually(withdrawn, timeout, interval).Should(Receive(Succeed()))

		By("waiting for the republished contract to report Ready before retiring the original")
		Eventually(func(g Gomega) {
			contract := publishedContract(g, server)
			g.Expect(contract.Spec.CASecretRef).NotTo(BeNil())
			g.Expect(contract.Status.ObservedGeneration).To(BeNumerically("<", contract.Generation))
		}, timeout, interval).Should(Succeed())
		expectPending := func(g Gomega) {
			g.Expect(publishedContract(g, server).Spec.PITR.LastRecovery).To(BeNil())
			g.Expect(providerState(reconciledServer(server)).Recovery.CompletedAt).To(BeNil())
			g.Expect(archiveHistory(server)).To(ContainElement(originalArchive))
			g.Expect(mustCluster(g, client.ObjectKeyFromObject(server)).UID).To(Equal(original.UID))
		}
		Consistently(expectPending, "1s", interval).Should(Succeed())

		By("keeping the original when the contract cannot read the restored CA")
		Eventually(func(g Gomega) {
			contract := publishedContract(g, server)
			g.Expect(contract.Status.SystemIdentifier).To(Equal(recoveredSystemIdentifier))
			conditions.Stage(contract, conditions.Ready(
				metav1.ConditionFalse, v1.ReasonInvalidReference, "Cannot read the CA", contract.Generation,
			))
			g.Expect(k8sClient.Status().Update(ctx, contract)).To(Succeed())
		}, timeout, interval).Should(Succeed())
		Consistently(expectPending, "1s", interval).Should(Succeed())

		By("closing the original archive at the completion time published on retry")
		Expect(publishedContract(Default, server).Spec.Host).To(Equal(recoveryHost(server)))
		probeAnyEndpoint(server)
		outcome := expectLastRecovery(server, v1.RecoveryResultCompleted)
		Expect(outcome.RequestID).To(Equal(request.RequestID))
		recorded := expectAnsweredRecovery(server, request.RequestID)
		Expect(recorded.PreviousCluster).To(Equal(original.Name))
		Expect(recorded.CompletedAt).To(Equal(&outcome.CompletedAt))
		originalArchive.To = &outcome.CompletedAt
		Expect(archiveHistory(server)).To(ContainElement(originalArchive))
		expectGone(client.ObjectKeyFromObject(server), &cnpgv1.Cluster{})
	})

	It("keeps the archive of the cluster it replaces open until the contract moved", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		bringRecoveryClusterUp(server, "camunda-r1")
		Eventually(func() string {
			return providerState(reconciledServer(server)).Cluster
		}, timeout, interval).Should(Equal("camunda-r1"))

		// The pointer moved and nothing has reached the new server yet. A
		// record closed here strands every point after it if the move never
		// becomes visible.
		Consistently(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].To).To(BeNil())
		}, "2s", interval).Should(Succeed())

		probeContract(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].To).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
	})

	// The cutover closes the archive of the cluster it replaces and publishes
	// the outcome on the contract in one pass, and the contract is written
	// first. A status write that is lost there leaves the answer published and
	// the record open, and the archive of that cluster ended all the same. The
	// pass that reads the answer back off the contract is what closes it.
	It("closes the archive it replaced when the status write of the cutover is lost", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		bringRecoveryClusterUp(server, "camunda-r1")
		probeContract(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(1))
			g.Expect(history[0].To).NotTo(BeNil())
		}, timeout, interval).Should(Succeed())
		published := moveLastRecovery(server)

		By("losing the status write of the pass that answered")
		loseRecord(
			server,
			func(status *components.Server) {
				status.Recovery.CompletedAt = nil
				status.Recovery.Result = ""
				status.Archive.History[0].To = nil
			},
			func(status *components.Server) bool {
				return status.Recovery.CompletedAt != nil && status.Recovery.CompletedAt.Equal(&published)
			},
		)

		// The record closes at the moment the outcome carries, which is when
		// the contract moved off that cluster.
		history := archiveHistory(server)
		Expect(history).To(HaveLen(1))
		Expect(history[0].ServerName).To(Equal("camunda"))
		Expect(history[0].To).To(Equal(&published))
	})

	It("keeps the archive of the cluster it built open when the base backup lands first", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		bringRecoveryClusterUp(server, "camunda-r1")
		Eventually(func() string {
			return providerState(reconciledServer(server)).Cluster
		}, timeout, interval).Should(Equal("camunda-r1"))

		// CloudNativePG takes the first base backup of the recovered cluster
		// before the contract has reached it, so the archive of that cluster
		// opens before the cutover finishes.
		//
		// The record of the cluster it replaces closes there, at the start of
		// the record that opens, and not at the cutover further down.
		backupAt := metav1.NewTime(time.Now().Truncate(time.Second))
		completeBaseBackup(reconciledServer(server), "base-2", backupAt)
		Eventually(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(2))
			g.Expect(history[0].ServerName).To(Equal("camunda"))
			g.Expect(history[0].To).To(Equal(&backupAt))
			g.Expect(history[1].ServerName).To(Equal("camunda-r1"))
			g.Expect(history[1].From).To(Equal(backupAt))
			g.Expect(history[1].To).To(BeNil())
		}, timeout, interval).Should(Succeed())

		probeContract(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		// The cutover closes the archive of the cluster it replaces and no
		// other. A closed archive of the cluster the server runs from now
		// leaves it with no point to roll back to, for good.
		Consistently(func(g Gomega) {
			history := archiveHistory(server)
			g.Expect(history).To(HaveLen(2))
			g.Expect(history[0].ServerName).To(Equal("camunda"))
			g.Expect(history[0].To).NotTo(BeNil())
			g.Expect(history[1].ServerName).To(Equal("camunda-r1"))
			g.Expect(history[1].To).To(BeNil())
		}, "2s", interval).Should(Succeed())

		expectCondition(server, v1.ConditionArchiveReady, metav1.ConditionTrue)
	})

	// The name of the bucket contract does not move here, so the hold that
	// pins the name never fires. The ObjectStore is one object, and rewriting
	// it points the cluster that is recovering at objects the archive it asked
	// for is not in.
	It("holds a rollback while the archive moves under its bucket contract", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		var bucket v1.ObjectStorageConfig
		Expect(k8sClient.Get(
			ctx,
			client.ObjectKey{Namespace: server.Namespace, Name: server.Spec.BackupStorage.ObjectStorageRef},
			&bucket,
		)).To(Succeed())

		recorded := providerState(reconciledServer(server)).Recovery.Archive
		Expect(recorded).NotTo(BeNil())
		Expect(recorded.Location).To(ContainSubstring("s3://" + bucket.Name + "/"))

		storeKey := client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}
		var store barmanobjectstore.ObjectStore
		Expect(k8sClient.Get(ctx, storeKey, &store)).To(Succeed())
		reading := store.Spec.Configuration.DestinationPath

		By("moving the bucket under the name the rollback recorded")
		moveBucket(&bucket, bucket.Name+"-moved")

		ready := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(ready.Message).To(ContainSubstring(recorded.Location))
		Expect(ready.Message).To(ContainSubstring("-moved"))

		// The archive the rollback reads is at the old location, so the
		// ObjectStore that describes it must not follow the contract. Nothing
		// applies the location the contract names now, so no record of the
		// server belongs to it either: the interval stays open and no move is
		// recorded.
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, storeKey, &store)).To(Succeed())
			g.Expect(store.Spec.Configuration.DestinationPath).To(Equal(reading))

			archive := providerState(reconciledServer(server)).Archive
			g.Expect(archive).NotTo(BeNil())
			g.Expect(archive.History).To(HaveLen(1))
			g.Expect(archive.History[0].To).To(BeNil())
			g.Expect(archive.History[0].Location).To(Equal(recorded.Location))
			g.Expect(archive.Boundary).To(BeNil())
		}, "2s", interval).Should(Succeed())

		By("finishing the rollback once the bucket is back")
		moveBucket(&bucket, bucket.Name)

		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		// The hold left the history as it was. The rollback closes the record
		// of the cluster it replaces itself, at the moment the contract moves,
		// and it is still the record of the location the server wrote to.
		archive := providerState(reconciledServer(server)).Archive
		Expect(archive.History).To(HaveLen(1))
		Expect(archive.History[0].Location).To(Equal(recorded.Location))
		Expect(archive.Boundary).To(BeNil())
	})

	// The identity of a bucket with workload identity is on the pods, not in
	// the ObjectStore, so the hold on that object holds nothing of it. What
	// the rollback recorded is what keeps the pods on the bucket they read.
	It("keeps the identity a rollback started with while the archive is held", func() {
		const before = "arn:aws:iam::123456789012:role/before"
		const after = "arn:aws:iam::123456789012:role/after"

		server, from := archivingServer()

		var bucket v1.ObjectStorageConfig
		Expect(k8sClient.Get(
			ctx,
			client.ObjectKey{Namespace: server.Namespace, Name: server.Spec.BackupStorage.ObjectStorageRef},
			&bucket,
		)).To(Succeed())

		By("putting the bucket on workload identity before the rollback starts")
		setBucketRole(&bucket, before)
		Eventually(func(g Gomega) string {
			return clusterRole(g, server, server.Name)
		}, timeout, interval).Should(Equal(before))

		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		recorded := providerState(reconciledServer(server)).Recovery.Archive
		Expect(recorded).NotTo(BeNil())
		Expect(recorded.Identity).NotTo(BeNil())
		Expect(recorded.Identity.Annotations).
			To(HaveKeyWithValue(v1.IRSARoleARNAnnotation, before))

		By("moving the bucket and its identity while the rollback is unanswered")
		moveBucket(&bucket, bucket.Name+"-moved")
		setBucketRole(&bucket, after)

		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)

		// The identity of the bucket the contract names now opens nothing in
		// the bucket the rollback reads. The cluster that runs writes its
		// archive there, and the cluster that recovers reads it there.
		Consistently(func(g Gomega) {
			g.Expect(clusterRole(g, server, server.Name)).To(Equal(before))
			g.Expect(clusterRole(g, server, recoveryCluster(server))).To(Equal(before))
		}, "2s", interval).Should(Succeed())

		By("letting the new identity through once the bucket is back")
		moveBucket(&bucket, bucket.Name)
		Eventually(func(g Gomega) string {
			return clusterRole(g, server, server.Name)
		}, timeout, interval).Should(Equal(after))

		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
	})

	// A credential is not part of where the archive is, so a rollback holds
	// nothing of it. A held credential leaves both clusters presenting a key
	// that the bucket no longer takes.
	It("takes a credential rotation while a rollback is unanswered", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		var bucket v1.ObjectStorageConfig
		Expect(k8sClient.Get(
			ctx,
			client.ObjectKey{Namespace: server.Namespace, Name: server.Spec.BackupStorage.ObjectStorageRef},
			&bucket,
		)).To(Succeed())

		By("pointing the contract at a rotated key pair")
		rotated := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: bucket.Name + "-rotated", Namespace: bucket.Namespace},
			Data: map[string][]byte{
				"accessKeyId":     []byte("rotated-root"),
				"secretAccessKey": []byte("rotated-secret"),
			},
		}
		Expect(k8sClient.Create(ctx, rotated)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, rotated) })

		Eventually(func(g Gomega) {
			var latest v1.ObjectStorageConfig
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&bucket), &latest)).To(Succeed())
			latest.Spec.S3.Auth.Credentials.SecretRef.Name = rotated.Name
			g.Expect(k8sClient.Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())

		key := client.ObjectKey{
			Namespace: server.Namespace, Name: components.ArchiveSecretName(providerState(server)),
		}
		Eventually(func(g Gomega) []byte {
			var secret corev1.Secret
			g.Expect(k8sClient.Get(ctx, key, &secret)).To(Succeed())

			return secret.Data["accessKeyId"]
		}, timeout, interval).Should(Equal([]byte("rotated-root")))

		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
	})

	It("reports the invalid CA of the recovery cluster and keeps the original contract", func() {
		server, from := archivingServer()
		active := publishedContract(Default, server).Spec
		askForRecovery(server, from.Add(time.Hour))
		name := recoveryCluster(server)
		source := writeCertificates(server, name)
		valid := source.Data["ca.crt"]
		source.Data["ca.crt"] = []byte("invalid")
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		writeRecoveryCredentials(server, name)
		setRecoveryClusterPhase(server, name, cnpgv1.PhaseHealthy, recoveredSystemIdentifier)

		failed := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(failed.Message).To(ContainSubstring(source.Name))
		Expect(failed.Message).To(ContainSubstring(recoveryHost(server)))
		Consistently(func() metav1.Time {
			return conditionOf(server, v1.ConditionReady).LastTransitionTime
		}, "2s", interval).Should(Equal(failed.LastTransitionTime))
		current := publishedContract(Default, server).Spec
		Expect(current.Host).To(Equal(active.Host))
		Expect(current.CASecretRef).To(Equal(active.CASecretRef))

		source.Data["ca.crt"] = valid
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		probeContract(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
	})

	It("rotates archive credentials while quota blocks the recovery CA", func() {
		server, from := archivingServer()
		active := publishedContract(Default, server).Spec
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		backupLists.refuseSecrets(server.Namespace)
		DeferCleanup(backupLists.refuseSecrets, "")
		bringRecoveryClusterUp(server, recoveryCluster(server))

		By("rotating the bucket credentials in place while the active server still archives")
		var source corev1.Secret
		key := client.ObjectKey{Namespace: server.Namespace, Name: server.Spec.BackupStorage.ObjectStorageRef}
		Expect(k8sClient.Get(ctx, key, &source)).To(Succeed())
		source.Data["secretAccessKey"] = []byte("rotated-secret")
		Expect(k8sClient.Update(ctx, &source)).To(Succeed())

		key.Name = components.ArchiveSecretName(providerState(server))
		Eventually(func(g Gomega) {
			var archive corev1.Secret
			g.Expect(k8sClient.Get(ctx, key, &archive)).To(Succeed())
			g.Expect(archive.Data["secretAccessKey"]).To(Equal(source.Data["secretAccessKey"]))
			current := publishedContract(g, server).Spec
			g.Expect(current.Host).To(Equal(active.Host))
			g.Expect(current.CASecretRef).To(Equal(active.CASecretRef))
		}, timeout, interval).Should(Succeed())

		backupLists.refuseSecrets("")
		probeContract(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
	})

	It("keeps the bucket of a running recovery while the spec names another", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		recorded := providerState(reconciledServer(server)).Recovery.Archive
		Expect(recorded).NotTo(BeNil())
		Expect(recorded.ServerName).To(Equal("camunda"))
		Expect(recorded.RetentionPeriodDays).To(BeEquivalentTo(30))
		Expect(recorded.BaseBackupSchedule).To(Equal(components.DefaultBaseBackupSchedule))

		rendered := archiveOnCluster(Default, server)

		By("pointing the archive at another bucket, and shrinking it, while the recovery runs")
		other := bucketInNamespace(server.Namespace)
		setArchive(server, &components.Archive{
			ObjectStorageRef:    other.Name,
			RetentionPeriodDays: 1,
			BaseBackupSchedule:  "0 0 5 * * *",
		})

		ready := expectCondition(server, v1.ConditionReady, metav1.ConditionFalse)
		Expect(ready.Message).To(ContainSubstring("Set spec.backupStorage.objectStorageRef back"))

		// A shrunk retention would become the retention policy of the bucket
		// and prune the base backup the rollback starts from, so the hold
		// keeps every setting of the archive and not the bucket alone.
		var store barmanobjectstore.ObjectStore
		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &store,
			)).To(Succeed())
			g.Expect(store.Spec.Configuration.DestinationPath).
				To(ContainSubstring(recorded.ObjectStorageRef))
			g.Expect(archiveOnCluster(g, server)).To(Equal(rendered))
		}, "2s", interval).Should(Succeed())

		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
	})

	It("keeps the archive of a running recovery whose settings change the schedule", func() {
		server, settings, from := archivingServerOnSettings()
		askForRecovery(server, from.Add(time.Hour))
		expectRecoveryCluster(server)

		recorded := providerState(reconciledServer(server)).Recovery.Archive
		Expect(recorded).NotTo(BeNil())
		Expect(recorded.RetentionPeriodDays).To(BeEquivalentTo(30))
		Expect(recorded.BaseBackupSchedule).To(Equal(components.DefaultBaseBackupSchedule))

		rendered := archiveOnCluster(Default, server)
		Expect(rendered.retentionPolicy).To(Equal("30d"))

		// The settings resolve before the hold, so a schedule that the
		// settings change reaches the values the same way an edit of the
		// server does, and the hold has to catch it there.
		By("changing the schedule of the settings while the recovery runs")
		updateSettings(settings, func(s *providersv1.CloudNativePGSettings) {
			s.Spec.Archive = &providersv1.CloudNativePGArchive{BaseBackupSchedule: "0 0 5 * * *"}
		})

		Consistently(func(g Gomega) {
			g.Expect(archiveOnCluster(g, server)).To(Equal(rendered))
		}, "2s", interval).Should(Succeed())

		By("letting the schedule through once the rollback is answered")
		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		Eventually(func(g Gomega) {
			var baseBackups cnpgv1.ScheduledBackupList
			g.Expect(k8sClient.List(ctx, &baseBackups, client.InNamespace(server.Namespace))).To(Succeed())
			g.Expect(baseBackups.Items).To(ContainElement(HaveField("Spec.Schedule", "0 0 5 * * *")))
		}, timeout, interval).Should(Succeed())
	})

	It("keeps removing what an answered recovery replaced", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
		expectGone(
			client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cnpgv1.ScheduledBackup{},
		)

		// The delete of a superseded object can fail, and the answer is
		// written before it runs. What is left of the cluster that went has to
		// go on a later look, not only on the look that answered.
		latest := reconciledServer(server)
		Expect(k8sClient.Create(ctx, &cnpgv1.ScheduledBackup{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "camunda",
				Namespace: server.Namespace,
				Labels:    map[string]string{labels.DatabaseServerKey: server.Name},
				OwnerReferences: []metav1.OwnerReference{
					*metav1.NewControllerRef(latest, v1.GroupVersion.WithKind("DatabaseServer")),
				},
			},
			Spec: cnpgv1.ScheduledBackupSpec{
				Schedule: components.DefaultBaseBackupSchedule,
				Cluster:  cnpgv1.LocalObjectReference{Name: "camunda"},
			},
		})).To(Succeed())

		expectGone(
			client.ObjectKey{Namespace: server.Namespace, Name: "camunda"}, &cnpgv1.ScheduledBackup{},
		)
	})

	It("reads the cluster it runs from back off the contract when its record is lost", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)

		By("losing the whole record of the recovery")
		loseRecord(server, loseWholeRecord, readBackOffContract)

		// The contract names the recovered server. Reading status back from
		// the record alone calls the recovered cluster the one to remove.
		Expect(providerState(reconciledServer(server)).Cluster).To(Equal("camunda-r1"))

		Consistently(func() error {
			return k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
			)
		}, "2s", interval).Should(Succeed())
	})

	It("gives the server back when the cluster it moved to is removed", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))

		bringRecoveryClusterUp(server, "camunda-r1")
		Eventually(func() string {
			return providerState(reconciledServer(server)).Cluster
		}, timeout, interval).Should(Equal("camunda-r1"))

		// Somebody removed it after the contract moved to it. Reading a
		// missing cluster as an error holds the request for ever.
		//
		// The cluster component applies a cluster of this name on every look
		// once status.cluster names it, and it reads that name after
		// completeRecovery has already read the live object. A delete that lands
		// between the two is put back by the same look, and the removal is never
		// seen again, because a spec deletes once. Removing it on every poll
		// leaves the read that abandons the rollback the one that wins.
		By("removing the recovered cluster until the server reads it gone")
		key := client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}
		Eventually(func(g Gomega) {
			var recovered cnpgv1.Cluster
			if err := k8sClient.Get(ctx, key, &recovered); err == nil {
				g.Expect(k8sClient.Delete(ctx, &recovered)).To(Succeed())
			}

			g.Expect(providerState(reconciledServer(server)).Cluster).To(Equal("camunda"))
		}, timeout, interval).Should(Succeed())

		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.Message).To(ContainSubstring("was removed"))
		Expect(outcome.Message).To(ContainSubstring("runs from \"camunda\" again"))
	})

	It("keeps running from its own cluster when the contract names one it does not own", func() {
		server, from := archivingServer()
		askForRecovery(server, from.Add(time.Hour))
		recoverySucceeds(server)
		expectLastRecovery(server, v1.RecoveryResultCompleted)
		expectGone(client.ObjectKeyFromObject(server), &cnpgv1.Cluster{})

		// Two servers can name one contract. The one that loses the race reads
		// the endpoint of the other, and adopting that name makes it delete
		// its own live cluster as the superseded one.
		stranger := &cnpgv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{Name: "camunda-r9", Namespace: server.Namespace},
			Spec: cnpgv1.ClusterSpec{
				Instances:            1,
				StorageConfiguration: cnpgv1.StorageConfiguration{Size: "1Gi"},
			},
		}
		Expect(k8sClient.Create(ctx, stranger)).To(Succeed())

		// The contract stops being republished while the superuser Secret of
		// the cluster it names is missing, which is what lets the endpoint of
		// another server stand long enough to be read.
		var superuser corev1.Secret
		Expect(k8sClient.Get(
			ctx, client.ObjectKey{
				Namespace: server.Namespace, Name: "camunda-r1-superuser",
			}, &superuser,
		)).To(Succeed())
		Expect(k8sClient.Delete(ctx, &superuser)).To(Succeed())

		strangerHost := "camunda-r9-rw." + server.Namespace + ".svc"

		// Nothing tells the operator that the superuser Secret went:
		// CloudNativePG owns that Secret, and no watch of this controller maps
		// it. The write below is what wakes the next look. A look that read
		// the Secret before it went can still publish the endpoint of this
		// server over that write, so the endpoint is written until
		// ContractReady reports the Secret gone. Every look after that one
		// blocks on the same Secret.
		Eventually(func(g Gomega) {
			var contract v1.DatabaseServerConfig
			g.Expect(k8sClient.Get(ctx, contractKey(server), &contract)).To(Succeed())
			if contract.Spec.Host != strangerHost {
				contract.Spec.Host = strangerHost
				g.Expect(k8sClient.Update(ctx, &contract)).To(Succeed())
			}

			// The reason, not the status alone: ContractReady is also False
			// while the contract is still being published, and a look that
			// exits here on that False leaves the endpoint able to move again.
			ready := conditionOf(server, v1.ConditionContractReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse), ready.Message)
			g.Expect(ready.Reason).To(Equal(string(component.GuardBlocked)), ready.Message)
			g.Expect(publishedContract(g, server).Spec.Host).To(Equal(strangerHost))
		}, timeout, interval).Should(Succeed())

		Consistently(func(g Gomega) string {
			return publishedContract(g, server).Spec.Host
		}, "1s", interval).Should(Equal(strangerHost))

		// The endpoint is read back only on a look that finds the record
		// missing, so the record goes last, once that endpoint is the one
		// every look reads. A look that was already running writes the status
		// it holds back over this one, record and all, so the record is
		// removed until the refusal that follows it is recorded.
		//
		// The refusal is its own reason. A reader of kubectl describe learns
		// that two servers are writing one contract, which is not what a
		// refused rollback means.
		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			if state := providerState(&latest); state.Recovery != nil {
				state.Recovery = nil
				g.Expect(state.WriteStatus()).To(Succeed())
				g.Expect(k8sClient.Status().Update(ctx, state.DatabaseServer)).To(Succeed())
			}

			g.Expect(recoveryEventReasons(server)).To(ContainElement("RecoveryClusterNotOwned"))
		}, timeout, interval).Should(Succeed())

		Consistently(func(g Gomega) {
			g.Expect(providerState(reconciledServer(server)).Cluster).To(Equal("camunda-r1"))
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(stranger), &cnpgv1.Cluster{})).
				To(Succeed())
			g.Expect(k8sClient.Get(
				ctx, client.ObjectKey{Namespace: server.Namespace, Name: "camunda-r1"}, &cnpgv1.Cluster{},
			)).To(Succeed())
		}, "3s", interval).Should(Succeed())
	})

	It("answers a request while the server is suspended and its bucket is gone", func() {
		bucket := archiveBucket()
		server := serverInBucketNamespace(bucket, &components.Archive{
			ObjectStorageRef:    bucket.Name,
			RetentionPeriodDays: 30,
		})
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000001")
		expectCondition(server, v1.ConditionContractReady, metav1.ConditionTrue)

		suspend(server)
		hibernate(server)

		// The reason, not the status: a suspension that is still running
		// reports PendingSuspension or Suspending, and both of those are True
		// as well. The hold below is entered on the suspension the server
		// reached, so a bucket removed before it reads as a plain dangling
		// reference and the request is never answered.
		expectConditionReason(
			server, v1.ConditionClusterReady, metav1.ConditionTrue, string(component.Suspended),
		)

		// A suspended server whose bucket stops resolving holds its whole
		// reconcile. The answer to a request has to come out from in front of
		// that hold, or whoever asked waits for ever.
		Expect(k8sClient.Delete(ctx, bucket)).To(Succeed())

		askForRecovery(server, time.Now())

		outcome := expectLastRecovery(server, v1.RecoveryResultFailed)
		Expect(outcome.Message).To(ContainSubstring("suspended"))
	})

	// A contract can be deleted and recreated under the same name between
	// the read and the outcome write.
	// An answer on the replacement answers a request that nobody made on it,
	// and the replacement can belong to another server.
	It("answers a recovery only on the contract it read", func() {
		contract := &v1.DatabaseServerConfig{
			ObjectMeta: metav1.ObjectMeta{
				Name: "dbsc-" + utilrand.String(8), Namespace: "default",
			},
			Spec: v1.DatabaseServerConfigSpec{
				Engine:                    v1.DatabaseEnginePostgres,
				Host:                      "camunda-rw.default.svc",
				Port:                      5432,
				AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{Name: "superuser"},
			},
		}
		Expect(k8sClient.Create(ctx, contract)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, contract) })

		outcome := components.RecoveryOutcomeFor(
			v1.RecoveryRequest{
				RequestID:   uuid.NewString(),
				RequestedBy: "camunda-ns/pitr-1",
				TargetTime:  "2026-08-20T14:30:00Z",
			},
			v1.RecoveryResultCompleted, "", metav1.Now(),
		)
		reconciler := &Reconciler{Client: k8sClient}

		By("answering on the contract that was read")
		Expect(reconciler.publishRecoveryOutcome(ctx, contract, outcome)).To(Succeed())
		Expect(publishedRecovery(contract)).NotTo(BeNil())

		By("replacing it under its name")
		replacement := contract.DeepCopy()
		replacement.ObjectMeta = metav1.ObjectMeta{
			Name: contract.Name, Namespace: contract.Namespace,
		}
		Expect(k8sClient.Delete(ctx, contract)).To(Succeed())
		Expect(k8sClient.Create(ctx, replacement)).To(Succeed())
		Expect(replacement.UID).NotTo(Equal(contract.UID))

		// The read the server holds is the one from before the replacement.
		Expect(reconciler.publishRecoveryOutcome(ctx, contract, outcome)).NotTo(Succeed())
		Expect(publishedRecovery(replacement)).To(BeNil())

		// An answer that reached no contract must leave no record behind
		// either. A record that says answered stops the server from asking
		// again, and it releases the cleanup of the clusters the recovery
		// replaced.
		By("recording nothing while no contract carries the answer")
		server := &components.Server{
			DatabaseServer: &v1.DatabaseServer{
				ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: contract.Namespace},
			},
			Recovery: &components.Recovery{
				RequestID:   outcome.RequestID,
				Contract:    contract.Name,
				RequestedBy: outcome.RequestedBy,
				TargetTime:  outcome.TargetTime,
				Cluster:     "camunda-r1",
			},
		}
		request := v1.RecoveryRequest{
			RequestID:   outcome.RequestID,
			RequestedBy: outcome.RequestedBy,
			TargetTime:  outcome.TargetTime,
		}

		err := reconciler.answerRecovery(
			ctx, server, contract, request, v1.RecoveryResultCompleted, "",
		)
		Expect(err).To(HaveOccurred())
		Expect(server.Recovery.CompletedAt).To(BeNil())
		Expect(server.Recovery.Cluster).To(Equal("camunda-r1"))

		By("answering on the replacement once it is read")
		Expect(reconciler.publishRecoveryOutcome(ctx, replacement, outcome)).To(Succeed())
		Expect(publishedRecovery(replacement)).NotTo(BeNil())
	})
})

// publishedRecovery is the answer that the contract carries now, read back
// from the API server.
func publishedRecovery(contract *v1.DatabaseServerConfig) *v1.RecoveryOutcome {
	GinkgoHelper()

	var current v1.DatabaseServerConfig
	Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(contract), &current)).To(Succeed())
	if current.Spec.PITR == nil {
		return nil
	}

	return current.Spec.PITR.LastRecovery
}

// Every bound is read against the now the caller passes, so the cases are
// written against one fixed instant.
func TestOutOfReach(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	// The floor that a retention period of 7 days left behind when it was
	// raised to 30 at now.
	pruned := metav1.NewTime(now.Add(-7 * day))

	tests := []struct {
		name          string
		now           time.Time
		target        time.Time
		retentionDays int32
		reachableFrom *metav1.Time
		message       string
	}{
		{
			name:          "a point that has not happened yet",
			now:           now,
			target:        now.Add(time.Hour),
			retentionDays: 7,
			message:       "lies in the future",
		},
		{
			name:          "a point older than the retention period",
			now:           now,
			target:        now.Add(-7*day - time.Minute),
			retentionDays: 7,
			message:       "older than the retention period",
		},
		{
			name:          "a point just inside the retention period",
			now:           now,
			target:        now.Add(-7*day + time.Minute),
			retentionDays: 7,
		},
		{
			name:          "a point in the middle of the retention period",
			now:           now,
			target:        now.Add(-time.Hour),
			retentionDays: 7,
		},
		// The raise from 7 days to 30 at now. The bucket was pruned to the
		// floor while the shorter period was in force, and a raise brings
		// none of those points back.
		{
			name:          "a point that the shorter retention period pruned",
			now:           now,
			target:        now.Add(-8 * day),
			retentionDays: 30,
			reachableFrom: &pruned,
			message:       "pruned the archive to",
		},
		{
			name:          "that same point twenty days after the raise",
			now:           now.Add(20 * day),
			target:        now.Add(-8 * day),
			retentionDays: 30,
			reachableFrom: &pruned,
			message:       "pruned the archive to",
		},
		{
			name:          "a point of eight days ago once the archive wrote past the floor",
			now:           now.Add(20 * day),
			target:        now.Add(12 * day),
			retentionDays: 30,
			reachableFrom: &pruned,
		},
		// The floor ages out: forty days on, the retention period of 30 days
		// reaches nothing that old either, and it is what the message names.
		{
			name:          "a point the retention period passed the floor on",
			now:           now.Add(40 * day),
			target:        now.Add(-8 * day),
			retentionDays: 30,
			reachableFrom: &pruned,
			message:       "older than the retention period",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			refusal := outOfReach(tt.now, tt.target, tt.retentionDays, tt.reachableFrom)

			if tt.message == "" {
				assert.Nil(t, refusal)

				return
			}

			require.NotNil(t, refusal)
			assert.Equal(t, v1.RecoveryResultUnavailable, refusal.result)
			assert.Contains(t, refusal.message, tt.message)
			assert.Contains(t, refusal.message, tt.target.UTC().Format(time.RFC3339))
		})
	}
}

// recoveryWrite is the server, the resolved spec and the archive record that
// the write of a recovery cluster reads. The server records the recovery, so
// the name of the cluster to build is fixed.
func recoveryWrite() (*components.Server, resolvedSpec, components.ArchiveRecord) {
	server := &components.Server{DatabaseServer: &v1.DatabaseServer{ObjectMeta: metav1.ObjectMeta{
		Name: "camunda", Namespace: "camunda-ns", UID: "server-uid",
	}}, Cluster: "camunda", Recovery: &components.Recovery{
		RequestID:   "3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e",
		Contract:    "camunda",
		RequestedBy: "camunda-ns/pitr-1",
		TargetTime:  recoveryWriteTarget,
		Cluster:     "camunda-r1",
	}}

	values := components.Resolved{
		Version:              "17",
		ImageRepository:      components.DefaultImageRepository,
		DatabaseServerConfig: "camunda",
		Instances:            1,
		StorageSize:          resource.MustParse("1Gi"),
		ServiceAccountName:   "camunda-postgres",
		Archive: &components.Archive{
			ObjectStorageRef:    "bucket",
			RetentionPeriodDays: 30,
		},
	}
	archive := &components.ArchiveStorage{
		Config: &v1.ObjectStorageConfig{
			ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
			Spec: v1.ObjectStorageConfigSpec{
				Type: v1.ObjectStorageTypeS3,
				S3: &v1.S3Storage{
					BucketName: "bucket",
					BasePath:   "clusters",
					Region:     "eu-west-1",
					Auth: v1.S3StorageAuth{
						Type: v1.ObjectStorageAuthTypeWorkloadIdentity,
						WorkloadIdentity: &v1.S3WorkloadIdentity{
							RoleARN: "arn:aws:iam::123456789012:role/camunda",
						},
					},
				},
			},
		},
	}

	return server, resolvedSpec{values: values, archive: archive},
		components.ArchiveRecord{ServerName: "camunda", From: metav1.Now()}
}

// recoveryWriteTarget is the point the recovery of recoveryWrite asks for.
const recoveryWriteTarget = "2026-08-20T14:30:00Z"

// recoveryWriteAccount is the ServiceAccount of recoveryWrite, carrying the
// identity of its bucket, under the controller with controllerUID.
func recoveryWriteAccount(roleARN string, controllerUID types.UID) *corev1.ServiceAccount {
	return &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{
		Name:        "camunda-postgres",
		Namespace:   "camunda-ns",
		Annotations: map[string]string{v1.IRSARoleARNAnnotation: roleARN},
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: v1.GroupVersion.String(),
			Kind:       "DatabaseServer",
			Name:       "camunda",
			UID:        controllerUID,
			Controller: new(true),
		}},
	}}
}

// recoveryWriter is the reconciler that the write cases run, holding the
// objects the write meets and the ServiceAccount of recoveryWrite.
func recoveryWriter(t *testing.T, objects ...client.Object) *Reconciler {
	t.Helper()

	account := recoveryWriteAccount("arn:aws:iam::123456789012:role/camunda", "server-uid")

	return recoveryWriterWith(t, account, objects...)
}

// recoveryWriterWith is recoveryWriter with the given ServiceAccount.
func recoveryWriterWith(
	t *testing.T,
	account *corev1.ServiceAccount,
	objects ...client.Object,
) *Reconciler {
	t.Helper()

	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1.AddToScheme(s))
	require.NoError(t, cnpgv1.AddToScheme(s))

	c := fake.NewClientBuilder().WithScheme(s).WithObjects(append(objects, account)...).Build()

	return &Reconciler{Client: c, APIReader: c, Scheme: s}
}

// The name of the recovery cluster is derived, so it is a name anybody can
// take between the look that finds it free and the write that follows. The
// write must not take that object over: recovering into it writes the archive
// of this server over a database somebody else holds.
func TestCreateRecoveryClusterLeavesTheClusterOfAnotherOwnerAlone(t *testing.T) {
	t.Parallel()

	server, resolved, source := recoveryWrite()
	occupant := &cnpgv1.Cluster{
		ObjectMeta: foreignClusterMeta(server.DatabaseServer, "other-uid"),
		Spec: cnpgv1.ClusterSpec{
			Instances:            3,
			StorageConfiguration: cnpgv1.StorageConfiguration{Size: "10Gi"},
		},
	}
	occupant.Name = server.Recovery.Cluster
	reconciler := recoveryWriter(t, occupant)

	require.NoError(t, reconciler.createRecoveryCluster(
		t.Context(), server, resolved, source, recoveryWriteTarget,
	))

	var read cnpgv1.Cluster
	key := client.ObjectKey{Namespace: server.Namespace, Name: server.Recovery.Cluster}
	require.NoError(t, reconciler.Get(t.Context(), key, &read))

	assert.False(t, ownedByServer(server, &read))
	assert.Equal(t, occupant.OwnerReferences, read.OwnerReferences)
	assert.EqualValues(t, 3, read.Spec.Instances)
	assert.Nil(t, read.Spec.Bootstrap)
}

// A free name is what the recovery is built under.
func TestCreateRecoveryClusterBuildsUnderAFreeName(t *testing.T) {
	t.Parallel()

	server, resolved, source := recoveryWrite()
	reconciler := recoveryWriter(t)

	require.NoError(t, reconciler.createRecoveryCluster(
		t.Context(), server, resolved, source, recoveryWriteTarget,
	))

	var read cnpgv1.Cluster
	key := client.ObjectKey{Namespace: server.Namespace, Name: server.Recovery.Cluster}
	require.NoError(t, reconciler.Get(t.Context(), key, &read))

	assert.True(t, ownedByServer(server, &read))
	require.NotNil(t, read.Spec.Bootstrap)
	require.NotNil(t, read.Spec.Bootstrap.Recovery)
	assert.Equal(t, recoveryWriteTarget, read.Spec.Bootstrap.Recovery.RecoveryTarget.TargetTime)
}

// The recovered cluster carries the request of the server, so the cutover to
// it does not report a kept volume a second time.
func TestCreateRecoveryClusterCarriesTheRequestedSizes(t *testing.T) {
	t.Parallel()

	server, resolved, source := recoveryWrite()
	resolved.requested = components.RequestedStorage{Data: new(resource.MustParse("512Mi"))}
	reconciler := recoveryWriter(t)

	require.NoError(t, reconciler.createRecoveryCluster(
		t.Context(), server, resolved, source, recoveryWriteTarget,
	))

	var read cnpgv1.Cluster
	key := client.ObjectKey{Namespace: server.Namespace, Name: server.Recovery.Cluster}
	require.NoError(t, reconciler.Get(t.Context(), key, &read))

	assert.Equal(t, "512Mi", read.Annotations[components.RequestedStorageSizeAnnotation])
	assert.Contains(t, read.Annotations, components.RequestedWALStorageSizeAnnotation)
}

// The pods of the recovery cluster take the identity that the ServiceAccount
// carries when they start. An account that still carries an older identity
// would put them on it.
func TestCreateRecoveryClusterWaitsForTheIdentityOfTheServiceAccount(t *testing.T) {
	t.Parallel()

	server, resolved, source := recoveryWrite()
	reconciler := recoveryWriterWith(t, recoveryWriteAccount("arn:aws:iam::123456789012:role/old", "server-uid"))

	require.NoError(t, reconciler.createRecoveryCluster(
		t.Context(), server, resolved, source, recoveryWriteTarget,
	))

	key := client.ObjectKey{Namespace: server.Namespace, Name: server.Recovery.Cluster}
	err := reconciler.Get(t.Context(), key, &cnpgv1.Cluster{})
	assert.True(t, apierrors.IsNotFound(err), "no cluster before the account carries the identity")
}

// Another owner can take the ServiceAccount after the pre-check read it. The
// pods would then run under an account that is not the server's.
func TestCreateRecoveryClusterWaitsWhileAnotherOwnerHoldsTheServiceAccount(t *testing.T) {
	t.Parallel()

	server, resolved, source := recoveryWrite()
	reconciler := recoveryWriterWith(t, recoveryWriteAccount("arn:aws:iam::123456789012:role/camunda", "other-uid"))

	require.NoError(t, reconciler.createRecoveryCluster(
		t.Context(), server, resolved, source, recoveryWriteTarget,
	))

	key := client.ObjectKey{Namespace: server.Namespace, Name: server.Recovery.Cluster}
	err := reconciler.Get(t.Context(), key, &cnpgv1.Cluster{})
	assert.True(t, apierrors.IsNotFound(err), "no cluster under an account of another owner")
}
