//go:build e2e
// +build e2e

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

package e2e

import (
	"os"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/test/utils"
)

const (
	// dsNamespace holds the whole chain of this flow: the server, the logical
	// database, and the orchestration cluster that runs on it.
	dsNamespace = "databaseserver-e2e"
	// dsServer names the DatabaseServer, the CloudNativePG cluster it creates,
	// and the DatabaseServerConfig it publishes. One name for the three is
	// what a user writes, and it makes every derived name readable.
	dsServer = "camunda-cnpg"
	// dsDatabase is the Database on that server. The cluster names the
	// DatabaseConfig that it publishes under the same name.
	dsDatabase = "camunda-cnpg-db"
	// dsPlatform is the cluster-scoped platform config of this flow.
	dsPlatform = "databaseserver-e2e"
	// dsRelease carries the PostgreSQL major, so the server runs the layered
	// configuration that a fleet uses.
	dsRelease = "databaseserver-e2e-release"
	// dsRetentionDays is how far back the archive of the server reaches. The
	// point this flow restores to is minutes old, so one day is enough, and a
	// short retention keeps the bucket small.
	dsRetentionDays = 1
	// dsArchivePathSegment separates the archives of a DatabaseServer from the
	// backup layout inside one bucket. The operator writes the archive under
	// <basePath>/<segment>/<namespace>/<ArchiveSegment>/<cluster>.
	dsArchivePathSegment = "databaseserver"

	dsResource = "databaseservers.core.camunda.io"

	// dsReadyTimeout covers the pull of the PostgreSQL image, the bootstrap of
	// the instance, and the first base backup, which the archive waits for
	// before it reports ready.
	dsReadyTimeout = 10 * time.Minute
)

var _ = Describe("DatabaseServer", Ordered, Label(utils.LabelDatabaseServer), func() {
	var (
		// dsVersion is the PostgreSQL major of the matrix entry, which the
		// server runs and the contract reports back.
		dsVersion = os.Getenv(envPostgresVersion)

		release = &v1.CamundaRelease{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaRelease"},
			ObjectMeta: metav1.ObjectMeta{Name: dsRelease},
			Spec: v1.CamundaReleaseSpec{
				Version:        os.Getenv(envCamundaVersion),
				DatabaseServer: &v1.ReleaseDatabaseServerSpec{Version: dsVersion},
			},
		}
		server = &v1.DatabaseServer{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "DatabaseServer"},
			ObjectMeta: metav1.ObjectMeta{Name: dsServer, Namespace: dsNamespace},
			Spec: v1.DatabaseServerSpec{
				Class:      cloudnativepg.ShippedClass,
				ReleaseRef: dsRelease,
				Size: &v1.ServerSize{Resources: &v1.ServerResources{
					Requests: &v1.CPUAndMemory{
						CPU:    new(resource.MustParse("250m")),
						Memory: new(resource.MustParse("512Mi")),
					},
				}},
				Instances:            new(int32(1)),
				Storage:              &v1.ServerStorage{Size: new(resource.MustParse("2Gi"))},
				PITR:                 &v1.DatabaseServerPITR{RetentionDays: dsRetentionDays},
				BackupStorage:        &v1.ServerBackupStorage{ObjectStorageRef: backupStorage},
				DatabaseServerConfig: dsServer,
			},
		}
		database = &v1.Database{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "Database"},
			ObjectMeta: metav1.ObjectMeta{Name: dsDatabase, Namespace: dsNamespace},
			Spec: v1.DatabaseSpec{
				ServerRef:    dsServer,
				DatabaseName: dbDatabaseName,
			},
		}
		cluster = newCluster(dsNamespace, dsPlatform, &v1.ClusterStorage{Database: dsDatabase}, backupStorage, false)
	)

	BeforeAll(func() {
		// Zeebe takes a primary-storage backup every schedule and writes a
		// marker checkpoint every checkpointInterval. A restore comes back at
		// a checkpoint that a backup carries, so the point of this flow needs
		// a backup taken after it. The defaults of one hour and fifteen
		// minutes leave that point, minutes old, outside every backup.
		cluster.Spec.Backup = &v1.ClusterBackupSpec{
			PrimaryStorage: &v1.PrimaryStorageBackupSpec{
				Schedule:           "PT2M",
				CheckpointInterval: "PT1M",
			},
		}

		By("creating the test namespace")
		_, err := utils.Kubectl("create", "ns", dsNamespace)
		Expect(err).NotTo(HaveOccurred())

		createBackupStorage(dsNamespace)

		By("creating the release that names the PostgreSQL major")
		Expect(apply(release)).To(Succeed())

		By("creating the DatabaseServer")
		Expect(apply(server)).To(Succeed())

		By("creating the platform config")
		Expect(apply(basicPlatform(dsPlatform))).To(Succeed())
	})

	AfterAll(func() {
		By("removing the restore, the cluster, the chain, the platform config, and the namespace")
		_, _ = utils.Kubectl(
			"delete", pitrResource, pitrDatabaseServer,
			"-n", dsNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", ccResource, ccName, "-n", dsNamespace, "--ignore-not-found", "--wait=false")
		_, _ = utils.Kubectl("delete", dbResource, dsDatabase, "-n", dsNamespace, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", dsResource, dsServer, "-n", dsNamespace, "--ignore-not-found", "--wait=false")
		_, _ = utils.Kubectl("delete", ccPlatformResource, dsPlatform, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", ccReleaseResource, dsRelease, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", "ns", dsNamespace, "--wait=false")
	})

	AfterEach(func() {
		dumpDiagnostics(dsNamespace)
	})

	It("reaches Ready Healthy and publishes a contract that offers operator recovery", func() {
		By("waiting for Ready Healthy")
		Eventually(func(g Gomega) {
			expectReady(g, dsResource, dsServer, dsNamespace, v1.ReasonHealthy)
		}, dsReadyTimeout, 5*time.Second).Should(Succeed())

		By("reading what the server records about the instance it runs")
		var read v1.DatabaseServer
		Expect(utils.Get(dsResource, dsServer, dsNamespace, &read)).To(Succeed())
		current := serverState(Default, &read)
		Expect(current.Cluster).To(Equal(dsServer))
		Expect(current.SystemIdentifier).NotTo(BeEmpty())
		Expect(current.Archive).NotTo(BeNil())
		Expect(current.Archive.History).To(HaveLen(1))
		Expect(current.Archive.History[0].ServerName).To(Equal(dsServer))
		Expect(current.Archive.History[0].To).To(BeNil(), "the archive the server writes to is closed")
		Expect(current.Volumes).NotTo(BeEmpty())
		Expect(read.Status.ReachableFrom).NotTo(BeNil())
		Expect(read.Status.ObjectStorageRefs).To(Equal([]string{backupStorage}))

		By("reading the published DatabaseServerConfig")
		var contract v1.DatabaseServerConfig
		Expect(utils.Get(dbServerResource, dsServer, dsNamespace, &contract)).To(Succeed())
		Expect(contract.OwnerReferences).To(ContainElement(HaveField("Name", dsServer)))
		Expect(contract.Spec.Engine).To(Equal(v1.DatabaseEnginePostgres))
		Expect(contract.Spec.Host).To(Equal(cloudnativepg.ReadWriteHost(current)))
		Expect(contract.Spec.Port).To(BeEquivalentTo(cloudnativepg.PostgresPort))
		Expect(contract.Spec.AdminCredentialsSecretRef.Name).To(Equal(cloudnativepg.SuperuserSecretName(current)))
		Expect(contract.Spec.PITR).NotTo(BeNil())
		Expect(contract.Spec.PITR.Enabled).To(BeTrue())
		Expect(contract.Spec.PITR.Recovery).To(Equal(v1.RecoveryModeOperator))
		Expect(contract.Spec.PITR.RetentionPeriodDays).To(HaveValue(BeEquivalentTo(dsRetentionDays)))

		By("reading only public CA certificates from the published Secret")
		ref := contract.Spec.CASecretRef
		Expect(ref).NotTo(BeNil())
		Expect(ref.Key).To(Equal("ca.crt"))
		var public corev1.Secret
		Expect(utils.Get("secret", ref.Name, dsNamespace, &public)).To(Succeed())
		Expect(metav1.IsControlledBy(&public, &read)).To(BeTrue())
		Expect(public.Immutable).To(HaveValue(BeTrue()))
		Expect(public.Data).To(HaveLen(1))
		_, err := v1.ParsePostgresCA(public.Data[ref.Key])
		Expect(err).NotTo(HaveOccurred())

		By("waiting for the contract to report the identity of the instance behind it")
		Eventually(func(g Gomega) {
			var probed v1.DatabaseServerConfig
			g.Expect(utils.Get(dbServerResource, dsServer, dsNamespace, &probed)).To(Succeed())
			g.Expect(probed.Status.SystemIdentifier).To(Equal(current.SystemIdentifier))
			g.Expect(probed.Status.ServerVersion).To(Equal(dsVersion))
			expectReady(g, dbServerResource, dsServer, dsNamespace, v1.ReasonHealthy)
		}, 3*time.Minute, 5*time.Second).Should(Succeed())
	})

	It("shows its readiness, its reason, its class, and its version in the resource table", func() {
		out, err := utils.Kubectl("get", dsResource, dsServer, "-n", dsNamespace)
		Expect(err).NotTo(HaveOccurred())

		lines := strings.Split(strings.TrimSpace(out), "\n")
		Expect(lines).To(HaveLen(2), out)
		Expect(strings.Fields(lines[0])).To(Equal([]string{"NAME", "READY", "REASON", "CLASS", "AGE"}), out)
		Expect(strings.Fields(lines[1])).To(
			HaveExactElements(dsServer, "True", v1.ReasonHealthy, cloudnativepg.ShippedClass, Not(BeEmpty())), out,
		)

		out, err = utils.Kubectl("get", dsResource, dsServer, "-n", dsNamespace, "-o", "wide")
		Expect(err).NotTo(HaveOccurred())
		lines = strings.Split(strings.TrimSpace(out), "\n")
		Expect(lines).To(HaveLen(2), out)
		Expect(strings.Fields(lines[0])).To(
			Equal([]string{"NAME", "READY", "REASON", "CLASS", "VERSION", "AGE"}), out,
		)
		Expect(strings.Fields(lines[1])[4]).To(Equal(dsVersion), out)
	})

	It("runs on the shipped class, which the operator accepts", func() {
		var class v1.DatabaseServerClass
		Expect(utils.Get("databaseserverclass", cloudnativepg.ShippedClass, "", &class)).To(Succeed())
		accepted := meta.FindStatusCondition(class.Status.Conditions, v1.ConditionAccepted)
		Expect(accepted).NotTo(BeNil())
		Expect(accepted.Status).To(Equal(metav1.ConditionTrue))
		Expect(accepted.Reason).To(Equal(v1.ReasonAccepted))
	})

	It("holds a base backup in the archive prefix of the bucket", func() {
		var read v1.DatabaseServer
		Expect(utils.Get(dsResource, dsServer, dsNamespace, &read)).To(Succeed())
		current := serverState(Default, &read)

		prefix := strings.Join([]string{
			backupBasePath, dsArchivePathSegment, dsNamespace,
			cloudnativepg.ArchiveSegment(current), cloudnativepg.ClusterName(current), "base",
		}, "/") + "/"

		objects, err := utils.RustFSObjectsWithPrefix(rustfsNamespace, prefix, storeTimeout)
		Expect(err).NotTo(HaveOccurred())
		Expect(objects).NotTo(BeEmpty(), "the archive holds no base backup under %q", prefix)
	})

	It("bootstraps a logical database on the server", func() {
		By("creating the Database")
		Expect(apply(database)).To(Succeed())

		By("waiting for the bindings to be Ready Healthy")
		Eventually(func(g Gomega) {
			expectReady(g, dbResource, dsDatabase, dsNamespace, v1.ReasonHealthy)
			expectReady(g, dbConfigResource, dsDatabase, dsNamespace, v1.ReasonHealthy)
		}, 5*time.Minute, 5*time.Second).Should(Succeed())

		var config v1.DatabaseConfig
		Expect(utils.Get(dbConfigResource, dsDatabase, dsNamespace, &config)).To(Succeed())
		Expect(config.Spec.ServerRef).To(Equal(dsServer))
		Expect(config.Spec.DatabaseName).To(Equal(dbDatabaseName))
	})

	It("accepts a TLS session and rejects plaintext with the same database credentials", func() {
		var contract v1.DatabaseServerConfig
		Expect(utils.Get(dbServerResource, dsServer, dsNamespace, &contract)).To(Succeed())

		var config v1.DatabaseConfig
		Expect(utils.Get(dbConfigResource, dsDatabase, dsNamespace, &config)).To(Succeed())

		connect := func(mode string) (string, error) {
			pod := psqlPod(
				dsNamespace, contract.Spec.Host, mode, config.Spec.CredentialsSecretRef,
				"SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid()",
			)
			client := &pod.Spec.Containers[0]
			client.Env = append(client.Env, corev1.EnvVar{Name: "PGSSLMODE", Value: mode})

			return utils.RunPod(pod, podTimeout)
		}

		out, err := connect("require")
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.TrimSpace(out)).To(Equal("t"))

		out, err = connect("disable")
		Expect(err).To(HaveOccurred())
		Expect(out).To(ContainSubstring("pg_hba.conf rejects connection"))
		Expect(out).To(ContainSubstring("no encryption"))
	})

	// work_mem applies on a reload, so neither step restarts the instance
	// that the flows after this one run on.
	It("applies a PostgreSQL parameter to the running server, and reports one that CloudNativePG refuses", func() {
		By("setting work_mem on the server")
		server.Spec.Parameters = map[string]string{"work_mem": "16MB"}
		Expect(apply(server)).To(Succeed())

		Eventually(func(g Gomega) {
			expectCondition(g, dsResource, dsServer, dsNamespace, v1.ConditionParametersReady, v1.ReasonHealthy)

			var read v1.DatabaseServer
			g.Expect(utils.Get(dsResource, dsServer, dsNamespace, &read)).To(Succeed())
			g.Expect(read.Status.Parameters).To(Equal(map[string]string{"work_mem": "16MB"}))
		}, 3*time.Minute, 5*time.Second).Should(Succeed())

		By("reading the value back from PostgreSQL")
		var contract v1.DatabaseServerConfig
		Expect(utils.Get(dbServerResource, dsServer, dsNamespace, &contract)).To(Succeed())
		Eventually(func(g Gomega) {
			out, err := psqlOn(
				dsNamespace, contract.Spec.Host, "work-mem", contract.Spec.AdminCredentialsSecretRef, "SHOW work_mem",
			)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(strings.TrimSpace(out)).To(Equal("16MB"))
		}, 3*time.Minute, 5*time.Second).Should(Succeed())

		By("setting log_destination, which CloudNativePG fixes")
		server.Spec.Parameters = map[string]string{"work_mem": "16MB", "log_destination": "stderr"}
		Expect(apply(server)).To(Succeed())

		Eventually(func(g Gomega) {
			expectConditionFalse(
				g, dsResource, dsServer, dsNamespace, v1.ConditionParametersReady, v1.ReasonParameterRefused,
			)
			refused, err := utils.Condition(dsResource, dsServer, dsNamespace, v1.ConditionParametersReady)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(refused.Message).To(ContainSubstring("log_destination"))
			expectReady(g, dsResource, dsServer, dsNamespace, v1.ReasonHealthy)
		}, 3*time.Minute, 5*time.Second).Should(Succeed())

		By("removing log_destination again")
		server.Spec.Parameters = map[string]string{"work_mem": "16MB"}
		Expect(apply(server)).To(Succeed())

		Eventually(func(g Gomega) {
			expectCondition(g, dsResource, dsServer, dsNamespace, v1.ConditionParametersReady, v1.ReasonHealthy)
		}, 3*time.Minute, 5*time.Second).Should(Succeed())
	})

	itRunsTheOrchestrationCluster(cluster)
	itRunsAPointInTimeRestoreThroughTheDatabaseServer(cluster, dsServer)

	It("streams WAL over TLS to a standby of the recovered server", func() {
		server.Spec.Instances = new(int32(2))
		Expect(apply(server)).To(Succeed())

		var contract v1.DatabaseServerConfig
		Expect(utils.Get(dbServerResource, dsServer, dsNamespace, &contract)).To(Succeed())

		const query = `SELECT ssl FROM pg_stat_replication JOIN pg_stat_ssl USING (pid)
			WHERE state = 'streaming' AND replay_lsn IS NOT NULL`
		Eventually(func(g Gomega) {
			expectReady(g, dsResource, dsServer, dsNamespace, v1.ReasonHealthy)

			out, err := psqlOn(
				dsNamespace,
				contract.Spec.Host,
				"standby",
				contract.Spec.AdminCredentialsSecretRef,
				query,
			)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(strings.TrimSpace(out)).To(Equal("t"))
		}, dsReadyTimeout, 10*time.Second).Should(Succeed())
	})
})
