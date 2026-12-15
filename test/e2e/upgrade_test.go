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
	"encoding/json"
	"net/http"
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/test/utils"
)

const (
	// upgradeNamespace hosts the upgrade flow with its own Elasticsearch, so
	// that it is independent of the other flows of the suite.
	upgradeNamespace = "camunda-upgrade-e2e"
	// upgradePlatform is the cluster-scoped platform config of the flow.
	upgradePlatform = "camunda-upgrade-e2e"
	// upgradeStorageConfig is the SearchConfig that the search server of the
	// flow publishes. upgradeSearchClass names the SearchServerClass of that
	// server and the ECKSettings that the class reads.
	upgradeStorageConfig = "camunda-upgrade-storage"
	upgradeSearchClass   = "camunda-upgrade-e2e-es"
)

// The upgrade flow runs in the job of each minor that has a supported minor
// before it. It creates the cluster at the versions of the matrix entry of
// that earlier minor, and moves it to the versions of the job's own entry by
// a change of spec.version and of the connectors version. One Elasticsearch
// serves both minors, because the Elasticsearch of the newer entry also meets
// the floor of the earlier minor.
var _ = Describe("CamundaCluster upgrade", Ordered, Label(utils.LabelCamundaCluster), func() {
	var (
		settings, class = eckClass(upgradeSearchClass)
		server          = &v1.SearchServer{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "SearchServer"},
			ObjectMeta: metav1.ObjectMeta{Name: esName, Namespace: upgradeNamespace},
			Spec: v1.SearchServerSpec{
				Class:         upgradeSearchClass,
				Engine:        v1.SearchEngineElasticsearch,
				Version:       os.Getenv(envElasticsearchVersion),
				Instances:     new(int32(1)),
				Storage:       &v1.ServerStorage{Size: new(resource.MustParse(esStorageSize))},
				Size:          cappedSize("500m", "1Gi", "1536Mi"),
				BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: backupStorage},
				SearchConfig:  upgradeStorageConfig,
			},
		}
		// cluster is the cluster at the versions of the matrix entry of the
		// job, the target of the upgrade.
		cluster = newCluster(
			upgradeNamespace,
			upgradePlatform,
			&v1.ClusterStorage{Search: upgradeStorageConfig},
			backupStorage,
			true,
		)
		// earlier is the same cluster at the versions of the earlier minor.
		earlier *v1.CamundaCluster
		// instanceKey is the process instance that starts on the earlier
		// minor and completes after the upgrade.
		instanceKey string
	)

	BeforeAll(func() {
		previous, ok := previousMinor(camundaversion.Minor(os.Getenv(envCamundaMinor)))
		if !ok {
			Skip("no supported minor comes before Camunda " + os.Getenv(envCamundaMinor))
		}

		By("reading the versions of Camunda " + string(previous))
		versions, err := matrixEnv(previous)
		Expect(err).NotTo(HaveOccurred())
		earlier = cluster.DeepCopy()
		earlier.Spec.Version = versions[envCamundaVersion]
		earlier.Spec.Connectors.Version = versions[envConnectorsVersion]
		Expect(earlier.Spec.Version).NotTo(BeEmpty())
		Expect(earlier.Spec.Connectors.Version).NotTo(BeEmpty())

		By("creating the test namespace")
		_, err = utils.Kubectl("create", "ns", upgradeNamespace)
		Expect(err).NotTo(HaveOccurred())

		createBackupStorage(upgradeNamespace)

		By("creating the class and its settings")
		Expect(apply(settings)).To(Succeed())
		Expect(apply(class)).To(Succeed())

		By("creating the SearchServer and waiting for Ready Healthy")
		Expect(apply(server)).To(Succeed())
		Eventually(func(g Gomega) {
			expectReady(g, searchServerResource, esName, upgradeNamespace, v1.ReasonHealthy)
			expectReady(g, searchResource, upgradeStorageConfig, upgradeNamespace, v1.ReasonHealthy)
		}, esReadyTimeout, 5*time.Second).Should(Succeed())

		By("creating the platform config")
		Expect(apply(basicPlatform(upgradePlatform))).To(Succeed())
	})

	AfterAll(func() {
		By("removing the backup, the cluster, the server, the platform config, the test namespace, the class, " +
			"and its settings")
		_, _ = utils.Kubectl(
			"delete", lbsearchResource, esBackupName, "-n", upgradeNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", ccResource, ccName, "-n", upgradeNamespace, "--ignore-not-found", "--wait=false")
		_, _ = utils.Kubectl(
			"delete", searchServerResource, esName, "-n", upgradeNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", ccPlatformResource, upgradePlatform, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", "ns", upgradeNamespace, "--ignore-not-found", "--wait=false")
		// The class keeps its finalizer while a server names it.
		_, _ = utils.Kubectl(
			"delete", searchServerClassResource, upgradeSearchClass, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", eckSettingsResource, upgradeSearchClass, "--ignore-not-found", "--wait=false")
	})

	AfterEach(func() {
		dumpDiagnostics(upgradeNamespace)
	})

	It("runs the earlier minor with a process instance in secondary storage", func() {
		By("creating the CamundaCluster at the versions of the earlier minor")
		Expect(apply(earlier)).To(Succeed())

		By("waiting for Ready Healthy and the earlier version on every broker")
		Eventually(func(g Gomega) {
			expectReconciledReady(g, ccResource, ccName, upgradeNamespace)
			expectRunningVersion(g, cluster, earlier.Spec.Version)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		By("deploying the process and starting an instance")
		deployProcess(cluster, processFile, processID)
		instanceKey = startInstance(cluster)
		expectInstanceExported(cluster, instanceKey)
	})

	It("upgrades when spec.version and the connectors version move to the next minor", func() {
		By("applying the versions of the matrix entry of the job")
		Expect(apply(cluster)).To(Succeed())

		By("waiting for Ready Healthy, the new version on the brokers and the gateway, and new connectors")
		Eventually(func(g Gomega) {
			expectReconciledReady(g, ccResource, ccName, upgradeNamespace)
			expectRunningVersion(g, cluster, cluster.Spec.Version)

			var latest v1.CamundaCluster
			g.Expect(utils.Get(ccResource, ccName, upgradeNamespace, &latest)).To(Succeed())
			g.Expect(latest.Status.ConnectorsVersion).To(Equal(cluster.Spec.Connectors.Version))
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("completes the process instance that started on the earlier minor", func() {
		By("finding the instance in secondary storage")
		expectInstanceExported(cluster, instanceKey)

		By("activating its job and completing it")
		Eventually(func(g Gomega) {
			job := activateJob(g, cluster, "e2e")
			g.Expect(job.ProcessInstanceKey).To(Equal(instanceKey))
			completeJob(g, cluster, job.JobKey)
		}, ccAPITimeout).Should(Succeed())

		By("finding the instance completed in secondary storage")
		expectInstanceCompleted(cluster, instanceKey)
	})

	itBacksUpTheElasticsearchCluster(cluster, esName, upgradeStorageConfig)
})

// expectRunningVersion asserts that the topology of cluster reports version
// on the gateway and on every broker. It is written for Eventually.
func expectRunningVersion(g Gomega, cluster *v1.CamundaCluster, version string) {
	var topology struct {
		Brokers []struct {
			Version string `json:"version"`
		} `json:"brokers"`
		GatewayVersion string `json:"gatewayVersion"`
	}

	resp, err := camundaREST(cluster, "topology", http.MethodGet, pathTopology, nil)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
	g.Expect(json.Unmarshal([]byte(resp.Body), &topology)).To(Succeed(), resp.Body)
	g.Expect(topology.GatewayVersion).To(Equal(version), resp.Body)
	g.Expect(topology.Brokers).NotTo(BeEmpty(), resp.Body)
	g.Expect(topology.Brokers).To(HaveEach(HaveField("Version", version)), resp.Body)
}
