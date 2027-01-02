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
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/test/utils"
)

const (
	// ccNamespace hosts the Elasticsearch flow, ccRDBMSNamespace the RDBMS
	// flow. Each flow brings its own storage backend, so the two are
	// independent of each other and of the storage flows of the suite.
	ccNamespace      = "camunda-e2e"
	ccRDBMSNamespace = "camunda-rdbms-e2e"
	// ccName is the CamundaCluster of both flows; the namespace tells them
	// apart. ccPlatform and ccRDBMSPlatform are the cluster-scoped platform
	// configs.
	ccName          = "camunda"
	ccPlatform      = "camunda-e2e"
	ccRDBMSPlatform = "camunda-rdbms-e2e"
	// ccRDBMSPreset and ccRDBMSRelease split the RDBMS cluster into the
	// shape and the versions, so the flow proves the preset and release
	// layering end to end.
	ccRDBMSPreset  = "camunda-rdbms-e2e-preset"
	ccRDBMSRelease = "camunda-rdbms-e2e-release"
	// ccStorageConfig is the SearchConfig of the Elasticsearch flow,
	// published by its SearchServer. ccSearchClass names the SearchServerClass
	// of that server and the ECKSettings that the class reads.
	ccStorageConfig = "camunda-storage"
	ccSearchClass   = "camunda-e2e-es"
	// ccRDBMSServer and ccRDBMSDatabase are the DatabaseServerConfig and the
	// Database of the RDBMS flow. The cluster names the DatabaseConfig that the
	// Database publishes under its own name.
	ccRDBMSServer   = "camunda-rdbms-postgres"
	ccRDBMSDatabase = "camunda-rdbms"
	// processID is the BPMN process id of testdata/process.bpmn.
	processID   = "e2e-process"
	processFile = "process.bpmn"

	ccResource         = "camundaclusters.core.camunda.io"
	ccPlatformResource = "camundaplatformconfigs.core.camunda.io"
	ccPresetResource   = "camundaclusterpresets.core.camunda.io"
	ccReleaseResource  = "camundareleases.core.camunda.io"

	// ccReadyTimeout covers the pulls of the Camunda images (about 2 GB) and
	// the broker and gateway startup on a fresh kind node.
	ccReadyTimeout = 15 * time.Minute
	// ccAPITimeout bounds the wait for a REST answer through the gateway
	// Service, for example the export of an instance to secondary storage.
	ccAPITimeout = 3 * time.Minute
)

// The Orchestration Cluster REST API paths of Camunda 8.9, on the HTTP port
// of the gateway:
//   - GET /v2/topology
//     https://docs.camunda.io/docs/apis-tools/orchestration-cluster-api-rest/specifications/get-topology/
//   - POST /v2/deployments (multipart, form part "resources")
//     https://docs.camunda.io/docs/apis-tools/orchestration-cluster-api-rest/specifications/create-deployment/
//   - POST /v2/process-instances ({"processDefinitionId": ...})
//     https://docs.camunda.io/docs/apis-tools/orchestration-cluster-api-rest/specifications/create-process-instance/
//   - POST /v2/process-instances/search ({"filter": {"processDefinitionId": ...}})
//     https://docs.camunda.io/docs/apis-tools/orchestration-cluster-api-rest/specifications/search-process-instances/
//   - GET /v2/authentication/me
//     https://docs.camunda.io/docs/apis-tools/orchestration-cluster-api-rest/specifications/get-authentication/
//   - POST /v2/jobs/activation ({"type": ..., "maxJobsToActivate": ..., "timeout": ...})
//     https://docs.camunda.io/docs/apis-tools/orchestration-cluster-api-rest/specifications/activate-jobs/
//   - POST /v2/jobs/{jobKey}/completion
//     https://docs.camunda.io/docs/apis-tools/orchestration-cluster-api-rest/specifications/complete-job/
//
// The web applications answer under /operate/, /tasklist/, and /admin/
// (https://docs.camunda.io/docs/reference/announcements-release-notes/890/890-announcements/#identity).
const (
	pathTopology         = "/v2/topology"
	pathDeployments      = "/v2/deployments"
	pathProcessInstances = "/v2/process-instances"
	pathInstanceSearch   = "/v2/process-instances/search"
	// pathAuthenticationMe names the caller of the request. It answers 401
	// without credentials, and the user of a browser session with the value
	// of the username claim.
	pathAuthenticationMe = "/v2/authentication/me"
	pathJobActivation    = "/v2/jobs/activation"
	// pathJobCompletion takes the job key.
	pathJobCompletion = "/v2/jobs/%s/completion"
)

var webAppPaths = []string{"/operate/", "/tasklist/", "/admin/"}

// activatedJob is a job as the job activation of the gateway returns it.
// Variables holds every variable of the task scope, with each secret
// reference of an input mapping replaced by the value from the secret store.
type activatedJob struct {
	JobKey             string         `json:"jobKey"`
	ProcessInstanceKey string         `json:"processInstanceKey"`
	Variables          map[string]any `json:"variables"`
}

// newCluster returns the CamundaCluster of a flow: the 8.9 default topology
// (one broker, one standalone gateway that hosts the web applications) on
// storage, sized for a kind node. backupRef names the bucket contract of the
// backups, or is empty for a flow that takes none.
func newCluster(
	namespace, platform string,
	storage *v1.ClusterStorage,
	backupRef string,
	connectors bool,
) *v1.CamundaCluster {
	cluster := &v1.CamundaCluster{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaCluster"},
		ObjectMeta: metav1.ObjectMeta{Name: ccName, Namespace: namespace},
		Spec: v1.CamundaClusterSpec{
			PlatformConfigRef: platform,
			Version:           os.Getenv(envCamundaVersion),
			Storage:           storage,
			BackupStorageRef:  backupRef,
			Zeebe: &v1.ZeebeSpec{
				WorkloadSpec: v1.WorkloadSpec{Resources: requests("1", "1.5Gi")},
				StorageSize:  new(resource.MustParse("1Gi")),
			},
			Gateway: &v1.GatewaySpec{WorkloadSpec: v1.WorkloadSpec{Resources: requests("500m", "512Mi")}},
		},
	}

	if connectors {
		// The connectors runtime is a Spring Boot JVM and needs a real share
		// of the node to start inside the readiness window; 100m starved it
		// on a contended node. The rolling update of a password rotation
		// runs a second pod beside the first, and the room for it comes from
		// the rotation spec waiting for a Ready cluster before it patches,
		// not from starving the pod that has to boot.
		cluster.Spec.Connectors = &v1.ConnectorsSpec{
			Enabled:      new(true),
			Version:      os.Getenv(envConnectorsVersion),
			WorkloadSpec: v1.WorkloadSpec{Resources: requests("250m", "512Mi")},
		}
	}

	return cluster
}

func requests(cpu, memory string) *corev1.ResourceRequirements {
	return &corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(cpu),
			corev1.ResourceMemory: resource.MustParse(memory),
		},
	}
}

// capped adds a memory limit to the requests of a workload. A process that
// sizes its heap from the container reads this limit. The same process reads
// the memory of the whole node when the container carries no limit.
func capped(cpu, memory, memoryLimit string) *corev1.ResourceRequirements {
	res := requests(cpu, memory)
	res.Limits = corev1.ResourceList{corev1.ResourceMemory: resource.MustParse(memoryLimit)}

	return res
}

// basicPlatform returns a platform config with basic authentication and no
// license: the cluster then runs in non-production mode.
func basicPlatform(name string) *v1.CamundaPlatformConfig {
	return &v1.CamundaPlatformConfig{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaPlatformConfig"},
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: v1.CamundaPlatformConfigSpec{
			Auth: &v1.PlatformAuthSpec{Method: v1.AuthenticationMethodBasic},
		},
	}
}

var _ = Describe("CamundaCluster", Ordered, Label(utils.LabelCamundaCluster), func() {
	var (
		settings, class = eckClass(ccSearchClass)
		server          = &v1.SearchServer{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "SearchServer"},
			ObjectMeta: metav1.ObjectMeta{Name: esName, Namespace: ccNamespace},
			Spec: v1.SearchServerSpec{
				Class:         ccSearchClass,
				Engine:        v1.SearchEngineElasticsearch,
				Version:       os.Getenv(envElasticsearchVersion),
				Instances:     new(int32(1)),
				Storage:       &v1.ServerStorage{Size: new(resource.MustParse(esStorageSize))},
				Size:          cappedSize("500m", "1Gi", "1536Mi"),
				BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: backupStorage},
				SearchConfig:  ccStorageConfig,
			},
		}
		cluster = newCluster(ccNamespace, ccPlatform, &v1.ClusterStorage{Search: ccStorageConfig}, backupStorage, true)
		// brokerClaim is the data volume of the single broker, as it was
		// bound before suspension.
		brokerClaim corev1.PersistentVolumeClaim
	)

	BeforeAll(func() {
		By("creating the test namespace")
		_, err := utils.Kubectl("create", "ns", ccNamespace)
		Expect(err).NotTo(HaveOccurred())

		createBackupStorage(ccNamespace)

		By("creating the class and its settings")
		Expect(apply(settings)).To(Succeed())
		Expect(apply(class)).To(Succeed())

		By("creating the SearchServer and waiting for Ready Healthy")
		Expect(apply(server)).To(Succeed())
		Eventually(func(g Gomega) {
			expectReady(g, searchServerResource, esName, ccNamespace, v1.ReasonHealthy)
			expectReady(g, searchResource, ccStorageConfig, ccNamespace, v1.ReasonHealthy)
		}, esReadyTimeout, 5*time.Second).Should(Succeed())

		By("creating the platform config")
		Expect(apply(basicPlatform(ccPlatform))).To(Succeed())
	})

	AfterAll(func() {
		By("removing the restore, its backup, the cluster, the server, the platform config, the test namespace, " +
			"the class, and its settings")
		_, _ = utils.Kubectl(
			"delete", lrsearchResource, esRestore, "-n", ccNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl(
			"delete", lbsearchResource, esRestoreBackup, "-n", ccNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", ccResource, ccName, "-n", ccNamespace, "--ignore-not-found", "--wait=false")
		_, _ = utils.Kubectl(
			"delete", searchServerResource, esName, "-n", ccNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", ccPlatformResource, ccPlatform, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", "ns", ccNamespace, "--wait=false")
		// The class keeps its finalizer while a server names it.
		_, _ = utils.Kubectl("delete", searchServerClassResource, ccSearchClass, "--ignore-not-found", "--wait=false")
		_, _ = utils.Kubectl("delete", eckSettingsResource, ccSearchClass, "--ignore-not-found", "--wait=false")
	})

	AfterEach(func() {
		dumpDiagnostics(ccNamespace)
	})

	itRunsTheOrchestrationCluster(cluster)
	itBacksUpTheSearchCluster(cluster, esName, ccStorageConfig)
	itRestoresTheSearchCluster(cluster, esName, ccStorageConfig)

	It("runs Operate standalone and folds it back into the gateway", func() {
		operate := components.WorkloadName(cluster, components.ComponentOperate)

		By("setting spec.operate.mode to Standalone")
		_, err := utils.Kubectl(
			"patch", ccResource, ccName, "-n", ccNamespace,
			"--type=merge", "-p", `{"spec":{"operate":{"mode":"Standalone"}}}`,
		)
		Expect(err).NotTo(HaveOccurred())

		By("waiting for the Operate Deployment and OperateReady Healthy")
		Eventually(func(g Gomega) {
			exists, err := utils.Exists("deployment", operate, ccNamespace)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(exists).To(BeTrue(), "deployment %q does not exist yet", operate)
			expectCondition(g, ccResource, ccName, ccNamespace, v1.ConditionOperateReady, v1.ReasonHealthy)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		By("serving Operate on its own Service with the admin credentials")
		Eventually(func(g Gomega) {
			resp, err := camundaRESTOn(
				cluster,
				components.ComponentOperate,
				"operate",
				http.MethodGet,
				"/operate/",
				nil,
			)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
		}, ccAPITimeout).Should(Succeed())

		By("setting spec.operate.mode back to Embedded")
		_, err = utils.Kubectl(
			"patch", ccResource, ccName, "-n", ccNamespace,
			"--type=merge", "-p", `{"spec":{"operate":{"mode":"Embedded"}}}`,
		)
		Expect(err).NotTo(HaveOccurred())

		By("waiting for the Operate Deployment and Service to be gone and OperateReady Disabled")
		Eventually(func(g Gomega) {
			expectGone(g, "deployment", operate, ccNamespace)
			expectGone(g, "service", operate, ccNamespace)
			expectCondition(g, ccResource, ccName, ccNamespace, v1.ConditionOperateReady, string(component.Disabled))
		}, 5*time.Minute, 5*time.Second).Should(Succeed())

		By("serving Operate on the gateway again")
		Eventually(func(g Gomega) {
			resp, err := camundaREST(cluster, "webapp", http.MethodGet, "/operate/", nil)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("lets a drain evict one gateway at a time", func() {
		gateway := components.WorkloadName(cluster, components.ComponentGateway)

		By("scaling the gateway to two replicas")
		_, err := utils.Kubectl(
			"patch", ccResource, ccName, "-n", ccNamespace,
			"--type=merge", "-p", `{"spec":{"gateway":{"replicas":2}}}`,
		)
		Expect(err).NotTo(HaveOccurred())

		By("waiting for two ready gateways and a budget that allows one eviction")
		var deployment appsv1.Deployment
		Eventually(func(g Gomega) {
			g.Expect(utils.Get("deployment", gateway, ccNamespace, &deployment)).To(Succeed())
			g.Expect(deployment.Spec.Replicas).To(HaveValue(BeEquivalentTo(2)))
			expectRolledOut(g, deployment)

			var budget policyv1.PodDisruptionBudget
			g.Expect(utils.Get("poddisruptionbudget", gateway, ccNamespace, &budget)).To(Succeed())
			g.Expect(budget.Status.ObservedGeneration).To(Equal(budget.Generation))
			g.Expect(budget.Status.CurrentHealthy).To(BeEquivalentTo(2))
			g.Expect(budget.Status.DisruptionsAllowed).To(BeEquivalentTo(1))
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		var pods corev1.PodList
		Expect(utils.List("pod", ccNamespace, podSelector(deployment.Spec.Selector.MatchLabels), &pods)).To(Succeed())
		Expect(pods.Items).To(HaveLen(2))

		By("evicting the first gateway")
		Expect(evict(pods.Items[0])).To(Succeed())

		By("refusing to evict the second one while the first is down")
		Expect(evict(pods.Items[1])).To(MatchError(ContainSubstring("disruption budget")))

		By("scaling the gateway back to one replica, which gets no budget")
		_, err = utils.Kubectl(
			"patch", ccResource, ccName, "-n", ccNamespace,
			"--type=merge", "-p", `{"spec":{"gateway":{"replicas":null}}}`,
		)
		Expect(err).NotTo(HaveOccurred())
		Eventually(func(g Gomega) {
			expectGone(g, "poddisruptionbudget", gateway, ccNamespace)
			expectReady(g, ccResource, ccName, ccNamespace, v1.ReasonHealthy)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("runs the connectors runtime against the gateway", func() {
		Eventually(func(g Gomega) {
			expectCondition(g, ccResource, ccName, ccNamespace, v1.ConditionConnectorsReady, v1.ReasonHealthy)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("rotates the admin password through the user API and rolls connectors", func() {
		adminSecret := components.AdminSecretName(cluster)
		connectors := components.WorkloadName(cluster, components.ComponentConnectors)

		By("waiting for a Ready cluster, because a rotation needs the user API of the gateway")
		Eventually(func(g Gomega) {
			expectReady(g, ccResource, ccName, ccNamespace, v1.ReasonHealthy)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		By("reading the password and the connectors config hash before the rotation")
		var secret corev1.Secret
		Expect(utils.Get("secret", adminSecret, ccNamespace, &secret)).To(Succeed())
		before := string(secret.Data[components.AdminPasswordKey])
		Expect(before).NotTo(BeEmpty())

		var deployment appsv1.Deployment
		Expect(utils.Get("deployment", connectors, ccNamespace, &deployment)).To(Succeed())
		beforeHash := deployment.Spec.Template.Annotations[components.ConfigHashAnnotation]
		Expect(beforeHash).NotTo(BeEmpty())

		By("requesting one rotation")
		_, err := utils.Kubectl(
			"patch", ccResource, ccName, "-n", ccNamespace,
			"--type=merge", "-p", `{"spec":{"auth":{"basic":{"passwordRotation":"e2e-round-1"}}}}`,
		)
		Expect(err).NotTo(HaveOccurred())

		By("waiting for the recorded rotation and the new password in the Secret")
		Eventually(func(g Gomega) {
			var latest v1.CamundaCluster
			g.Expect(utils.Get(ccResource, ccName, ccNamespace, &latest)).To(Succeed())
			g.Expect(latest.Status.AdminPassword).NotTo(BeNil())
			g.Expect(latest.Status.AdminPassword.Rotation).To(Equal("e2e-round-1"))

			g.Expect(utils.Get("secret", adminSecret, ccNamespace, &secret)).To(Succeed())
			g.Expect(string(secret.Data[components.AdminPasswordKey])).NotTo(Equal(before))
			g.Expect(secret.Data).NotTo(HaveKey(components.AdminPendingPasswordKey))
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		By("authenticating on the gateway with the rotated password")
		Eventually(func(g Gomega) {
			resp, err := camundaREST(cluster, "rotated", http.MethodGet, pathTopology, nil)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
		}, ccAPITimeout).Should(Succeed())

		By("refusing the old password")
		Eventually(func(g Gomega) {
			resp, err := utils.CamundaREST(utils.CamundaRequest{
				Namespace: ccNamespace,
				Name:      "old-password",
				Method:    http.MethodGet,
				URL: fmt.Sprintf(
					"http://%s.%s.svc:%d%s",
					components.WorkloadName(cluster, components.ComponentGateway),
					ccNamespace, components.PortHTTP, pathTopology,
				),
				Args:    []string{"-u", "admin:" + before},
				Timeout: podTimeout,
			})
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(resp.Status).To(Equal(http.StatusUnauthorized), resp.Body)
		}, ccAPITimeout).Should(Succeed())

		By("rolling connectors onto the new password")
		Eventually(func(g Gomega) {
			g.Expect(utils.Get("deployment", connectors, ccNamespace, &deployment)).To(Succeed())
			g.Expect(deployment.Spec.Template.Annotations[components.ConfigHashAnnotation]).NotTo(Equal(beforeHash))

			// The template alone proves nothing: the operator writes it
			// before any pod runs it, and the condition of the reconcile
			// that wrote it still reports the replicas of the old one. Wait
			// for the rollout itself, so that a connectors pod has started
			// and passed its readiness probe against the rotated password.
			expectRolledOut(g, deployment)
			expectCondition(g, ccResource, ccName, ccNamespace, v1.ConditionConnectorsReady, v1.ReasonHealthy)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("refuses a version below the one the brokers run and names the remedy", func() {
		running := cluster.Spec.Version

		By("lowering spec.version")
		lowered := cluster.DeepCopy()
		lowered.Spec.Version = os.Getenv(envCamundaMinor) + ".0"
		Expect(apply(lowered)).To(Succeed())
		Eventually(func(g Gomega) {
			expectConditionFalse(
				g, ccResource, ccName, ccNamespace,
				v1.ConditionReady, v1.ReasonVersionDowngradeRefused,
			)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		By("reading the Warning event of the refusal")
		Eventually(func(g Gomega) {
			out, err := utils.Kubectl(
				"get", "events", "-n", ccNamespace,
				"--field-selector", "reason="+v1.ReasonVersionDowngradeRefused+
					",involvedObject.name="+ccName+",type=Warning",
				"-o", "name",
			)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(out).NotTo(BeEmpty(), "no VersionDowngradeRefused event was recorded")
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		By("setting the version back")
		Expect(apply(cluster)).To(Succeed())
		Eventually(func(g Gomega) {
			expectReady(g, ccResource, ccName, ccNamespace, v1.ReasonHealthy)
			var latest v1.CamundaCluster
			g.Expect(utils.Get(ccResource, ccName, ccNamespace, &latest)).To(Succeed())
			g.Expect(latest.Spec.Version).To(Equal(running))
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("suspends every workload to zero replicas and keeps the broker volume", func() {
		By("recording the bound broker volume")
		var claims corev1.PersistentVolumeClaimList
		Expect(utils.List("pvc", ccNamespace, brokerClaimSelector(cluster), &claims)).To(Succeed())
		Expect(claims.Items).To(HaveLen(1))
		Expect(claims.Items[0].Status.Phase).To(Equal(corev1.ClaimBound))
		brokerClaim = claims.Items[0]

		By("setting spec.suspend")
		_, err := utils.Kubectl(
			"patch", ccResource, ccName, "-n", ccNamespace,
			"--type=merge", "-p", `{"spec":{"suspend":true}}`,
		)
		Expect(err).NotTo(HaveOccurred())

		By("waiting for Ready Suspended and every workload at zero replicas")
		Eventually(func(g Gomega) {
			expectReady(g, ccResource, ccName, ccNamespace, "Suspended")
			expectScaledToZero(
				g,
				"statefulset",
				components.WorkloadName(cluster, components.ComponentZeebe),
				ccNamespace,
			)
			expectScaledToZero(
				g,
				"deployment",
				components.WorkloadName(cluster, components.ComponentGateway),
				ccNamespace,
			)
			expectScaledToZero(
				g, "deployment", components.WorkloadName(cluster, components.ComponentConnectors), ccNamespace,
			)
		}, 5*time.Minute).Should(Succeed())

		By("checking that the broker volume stays bound")
		var claim corev1.PersistentVolumeClaim
		Expect(utils.Get("pvc", brokerClaim.Name, ccNamespace, &claim)).To(Succeed())
		Expect(claim.UID).To(Equal(brokerClaim.UID))
		Expect(claim.Status.Phase).To(Equal(corev1.ClaimBound))
	})

	It("resumes on the same broker volume with the deployed process still present", func() {
		By("clearing spec.suspend")
		_, err := utils.Kubectl(
			"patch", ccResource, ccName, "-n", ccNamespace,
			"--type=merge", "-p", `{"spec":{"suspend":false}}`,
		)
		Expect(err).NotTo(HaveOccurred())

		// A resume starts every process of the cluster in the same second,
		// so this wait is where connectors races the gateway. When it times
		// out on "connectors: Waiting for replicas: 0/1 ready", read the
		// "actuator health of ..." block that dumpDiagnostics writes for the
		// connectors pod. Read it first: it names the indicator that is down,
		// which no log line does (issue #144).
		//
		// The readiness group of the runtime holds two indicators and the
		// document reports both. zeebeClient down means the gateway does not
		// answer. processDefinitionImport down means the inbound import that
		// polls POST /v2/process-definitions/search on the REST API of the
		// gateway every five seconds does not complete. That import holds no
		// failed state and reports up again on the first poll that answers,
		// so a readiness that stays down means the REST calls kept failing.
		//
		// Each indicator narrows the search rather than ending it. A down
		// zeebeClient covers a gateway address this operator rendered wrong
		// and a gateway workload it did not bring up, as well as a gateway
		// that is merely slow. A down processDefinitionImport covers the
		// admin credentials this operator supplies, as well as the REST API
		// of the gateway. Read the indicator, then check what this operator
		// put in front of it.
		By("waiting for Ready Healthy")
		Eventually(func(g Gomega) {
			expectReady(g, ccResource, ccName, ccNamespace, v1.ReasonHealthy)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		By("checking that the broker runs on the same volume")
		var claim corev1.PersistentVolumeClaim
		Expect(utils.Get("pvc", brokerClaim.Name, ccNamespace, &claim)).To(Succeed())
		Expect(claim.UID).To(Equal(brokerClaim.UID))

		By("searching the process instance that was started before suspension")
		expectInstanceSearchable(cluster)
	})

	It("garbage-collects the workloads and, by default, the broker volume on deletion", func() {
		_, err := utils.Kubectl("delete", ccResource, ccName, "-n", ccNamespace, "--wait=false")
		Expect(err).NotTo(HaveOccurred())

		By("waiting for the owned resources to be gone")
		Eventually(func(g Gomega) {
			expectGone(g, ccResource, ccName, ccNamespace)
			expectGone(g, "statefulset", components.WorkloadName(cluster, components.ComponentZeebe), ccNamespace)
			expectGone(g, "deployment", components.WorkloadName(cluster, components.ComponentGateway), ccNamespace)
			expectGone(g, "deployment", components.WorkloadName(cluster, components.ComponentConnectors), ccNamespace)
			expectGone(g, "service", components.WorkloadName(cluster, components.ComponentGateway), ccNamespace)
			expectGone(g, "secret", components.AdminSecretName(cluster), ccNamespace)
		}, 5*time.Minute).Should(Succeed())

		By("waiting for the broker volume to be gone")
		Eventually(func(g Gomega) {
			expectGone(g, "pvc", brokerClaim.Name, ccNamespace)
		}, 3*time.Minute).Should(Succeed())
	})
})

var _ = Describe("CamundaCluster on RDBMS", Ordered, Label(utils.LabelCamundaClusterRDBMS), func() {
	var (
		server = &v1.DatabaseServerConfig{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "DatabaseServerConfig"},
			ObjectMeta: metav1.ObjectMeta{Name: ccRDBMSServer, Namespace: ccRDBMSNamespace},
			Spec: v1.DatabaseServerConfigSpec{
				Engine:      v1.DatabaseEnginePostgres,
				Host:        postgresService + "." + ccRDBMSNamespace + ".svc",
				CASecretRef: &v1.LocalSecretKeyRef{Name: postgresCASecret, Key: "ca.crt"},
				Port:        5432,
				AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
					Name:        postgresAdminSecret,
					UsernameKey: "username",
					PasswordKey: "password",
				},
			},
		}
		database = &v1.Database{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "Database"},
			ObjectMeta: metav1.ObjectMeta{Name: ccRDBMSDatabase, Namespace: ccRDBMSNamespace},
			Spec: v1.DatabaseSpec{
				ServerRef:    ccRDBMSServer,
				DatabaseName: dbDatabaseName,
			},
		}
		cluster = newCluster(
			ccRDBMSNamespace, ccRDBMSPlatform, &v1.ClusterStorage{Database: ccRDBMSDatabase}, backupStorage, false,
		)
		// The sizing of the cluster moves into a preset and the version into
		// a release, so this flow runs the layered configuration that a
		// fleet uses.
		preset = &v1.CamundaClusterPreset{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaClusterPreset"},
			ObjectMeta: metav1.ObjectMeta{Name: ccRDBMSPreset},
			Spec: v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{
				Zeebe:   cluster.Spec.Zeebe,
				Gateway: cluster.Spec.Gateway,
			}},
		}
		release = &v1.CamundaRelease{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaRelease"},
			ObjectMeta: metav1.ObjectMeta{Name: ccRDBMSRelease},
			Spec:       v1.CamundaReleaseSpec{Version: cluster.Spec.Version},
		}
	)

	// The cluster names the preset and the release instead of carrying the
	// sizing and the version inline.
	cluster.Spec.PresetRef = preset.Name
	cluster.Spec.ReleaseRef = release.Name
	cluster.Spec.Version = ""
	cluster.Spec.Zeebe = nil
	cluster.Spec.Gateway = nil

	BeforeAll(func() {
		By("creating the test namespace")
		_, err := utils.Kubectl("create", "ns", ccRDBMSNamespace)
		Expect(err).NotTo(HaveOccurred())

		createBackupStorage(ccRDBMSNamespace)

		By("deploying PostgreSQL")
		writePostgresCertificates(ccRDBMSNamespace)
		_, err = utils.Kubectl("apply", "-n", ccRDBMSNamespace, "-f", "test/e2e/testdata/postgres.yaml")
		Expect(err).NotTo(HaveOccurred())
		_, err = utils.Kubectl(
			"rollout", "status", "deployment/postgres", "-n", ccRDBMSNamespace, "--timeout", "5m",
		)
		Expect(err).NotTo(HaveOccurred())

		By("creating the Database and waiting for its binding")
		Expect(apply(server)).To(Succeed())
		Expect(apply(database)).To(Succeed())
		Eventually(func(g Gomega) {
			expectReady(g, dbResource, ccRDBMSDatabase, ccRDBMSNamespace, v1.ReasonHealthy)
			expectReady(g, dbConfigResource, ccRDBMSDatabase, ccRDBMSNamespace, v1.ReasonHealthy)
		}, 3*time.Minute).Should(Succeed())

		By("creating the platform config, the preset, and the release")
		Expect(apply(basicPlatform(ccRDBMSPlatform))).To(Succeed())
		Expect(apply(preset)).To(Succeed())
		Expect(apply(release)).To(Succeed())
	})

	AfterAll(func() {
		By("removing the restores, their backup, the cluster, the database, the config, and the namespace")
		_, _ = utils.Kubectl(
			"delete", pitrResource, pitrRefused, "-n", ccRDBMSNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl(
			"delete", pitrResource, pitrCurrent, "-n", ccRDBMSNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl(
			"delete", pitrResource, pitrUncovered, "-n", ccRDBMSNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl(
			"delete", lrrdbmsResource, rdbmsRestore, "-n", ccRDBMSNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl(
			"delete", lbrdbmsResource, rdbmsRestoreBackup,
			"-n", ccRDBMSNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", ccResource, ccName, "-n", ccRDBMSNamespace, "--ignore-not-found", "--wait=false")
		_, _ = utils.Kubectl(
			"delete", dbResource, ccRDBMSDatabase, "-n", ccRDBMSNamespace, "--ignore-not-found",
		)
		_, _ = utils.Kubectl(
			"delete", dbServerResource, ccRDBMSServer, "-n", ccRDBMSNamespace, "--ignore-not-found",
		)
		_, _ = utils.Kubectl("delete", ccPlatformResource, ccRDBMSPlatform, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", ccPresetResource, ccRDBMSPreset, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", ccReleaseResource, ccRDBMSRelease, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", "ns", ccRDBMSNamespace, "--wait=false")
	})

	AfterEach(func() {
		dumpDiagnostics(ccRDBMSNamespace)
	})

	itRunsTheOrchestrationCluster(cluster)
	itBacksUpTheRelationalCluster(cluster)
	itSchedulesBackups(cluster)
	itRestoresTheRelationalCluster(cluster)
	// The point-in-time specs come last. They declare point-in-time recovery
	// on the database server, which the other specs of this flow run without.
	// The restore that fails comes last of all: it leaves the cluster without
	// primary storage.
	itRefusesAPointInTimeRestoreOfAnUnrestoredDatabase(cluster)
	itRunsAPointInTimeRestoreAtTheCurrentDatabaseState(cluster)
	itFailsAPointInTimeRestoreAheadOfEveryBackup(cluster)
})

// itRunsTheOrchestrationCluster registers the specs that both flows share:
// the cluster becomes Ready, answers the topology and the web applications
// through the gateway with the admin credentials, and exports a started
// process instance to its secondary storage.
func itRunsTheOrchestrationCluster(cluster *v1.CamundaCluster) {
	It("reaches Ready Healthy", func() {
		By("creating the CamundaCluster")
		Expect(apply(cluster)).To(Succeed())

		By("waiting for Ready Healthy")
		Eventually(func(g Gomega) {
			expectReady(g, ccResource, cluster.Name, cluster.Namespace, v1.ReasonHealthy)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("reports one broker and one partition through the gateway with the admin credentials", func() {
		var topology struct {
			Brokers []struct {
				Partitions []struct {
					Health string `json:"health"`
				} `json:"partitions"`
			} `json:"brokers"`
			ClusterSize     int `json:"clusterSize"`
			PartitionsCount int `json:"partitionsCount"`
		}

		Eventually(func(g Gomega) {
			resp, err := camundaREST(cluster, "topology", http.MethodGet, pathTopology, nil)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
			g.Expect(json.Unmarshal([]byte(resp.Body), &topology)).To(Succeed(), resp.Body)
			g.Expect(topology.Brokers).To(HaveLen(1), resp.Body)
			g.Expect(topology.Brokers[0].Partitions).To(HaveLen(1), resp.Body)
			g.Expect(topology.Brokers[0].Partitions).To(HaveEach(HaveField("Health", "healthy")), resp.Body)
			g.Expect(topology.ClusterSize).To(Equal(1), resp.Body)
			g.Expect(topology.PartitionsCount).To(Equal(1), resp.Body)
		}, ccAPITimeout).Should(Succeed())
	})

	It("serves Operate, Tasklist, and Admin on the gateway", func() {
		for _, path := range webAppPaths {
			Eventually(func(g Gomega) {
				resp, err := camundaREST(cluster, "webapp", http.MethodGet, path, nil)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(resp.Status).To(Equal(http.StatusOK), "%s: %s", path, resp.Body)
			}, ccAPITimeout).Should(Succeed())
		}
	})

	It("deploys a process, starts an instance, and finds it in secondary storage", func() {
		By("deploying the process")
		deployProcess(cluster, processFile, processID)

		By("starting an instance")
		startInstance(cluster)

		By("searching the instance in secondary storage")
		expectInstanceSearchable(cluster)
	})
}

// deployProcess deploys the BPMN file testdata/<file> through the gateway and
// asserts that the deployment holds the process id.
func deployProcess(cluster *v1.CamundaCluster, file, id string) {
	dir, err := utils.GetProjectDir()
	Expect(err).NotTo(HaveOccurred())
	bpmn, err := os.ReadFile(filepath.Join(dir, "test", "e2e", "testdata", file))
	Expect(err).NotTo(HaveOccurred())

	resp := camundaRESTUntilDelivered(
		cluster, "deploy", http.MethodPost, pathDeployments,
		map[string]string{file: string(bpmn)},
		"-F", "resources=@/tmp/"+file,
	)
	Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
	Expect(resp.Body).To(ContainSubstring(`"processDefinitionId":"` + id + `"`))
}

// startInstance starts one instance of the e2e process through the gateway
// and returns its process instance key.
func startInstance(cluster *v1.CamundaCluster) string {
	return startInstanceOf(cluster, processID)
}

// startInstanceOf starts one instance of the process with id through the
// gateway and returns its process instance key.
func startInstanceOf(cluster *v1.CamundaCluster, id string) string {
	resp := camundaRESTUntilDelivered(
		cluster, "start", http.MethodPost, pathProcessInstances, nil,
		"-H", "Content-Type: application/json", "-d", `{"processDefinitionId":"`+id+`"}`,
	)
	Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)

	var started struct {
		ProcessInstanceKey string `json:"processInstanceKey"`
	}
	Expect(json.Unmarshal([]byte(resp.Body), &started)).To(Succeed(), resp.Body)
	Expect(started.ProcessInstanceKey).NotTo(BeEmpty(), resp.Body)

	return started.ProcessInstanceKey
}

// camundaRESTUntilDelivered is camundaREST, repeated while the gateway answers
// that it could not deliver the request. A cluster reports Ready before its
// broker leads a partition, and until then the gateway gives that answer. Any
// other answer ends the retry. An error stops at once: the request can have
// reached the broker before the helper Pod failed, and a repeat could start a
// second instance.
func camundaRESTUntilDelivered(
	cluster *v1.CamundaCluster,
	name, method, path string,
	files map[string]string,
	args ...string,
) utils.CamundaResponse {
	var resp utils.CamundaResponse
	Eventually(func(g Gomega) {
		var err error
		resp, err = camundaREST(cluster, name, method, path, files, args...)
		if err != nil {
			StopTrying(fmt.Sprintf("%s %s", method, path)).Wrap(err).Now()
		}
		g.Expect(resp.Undelivered()).To(BeFalse(), resp.Body)
	}, ccAPITimeout).Should(Succeed())

	return resp
}

// expectInstanceSearchable waits until the process instance search returns
// an instance of the e2e process. The search reads secondary storage, so it
// proves the export.
func expectInstanceSearchable(cluster *v1.CamundaCluster) {
	var result struct {
		Items []struct {
			ProcessDefinitionID string `json:"processDefinitionId"`
		} `json:"items"`
	}

	Eventually(func(g Gomega) {
		resp, err := camundaREST(
			cluster, "search", http.MethodPost, pathInstanceSearch, nil,
			"-H", "Content-Type: application/json", "-d", `{"filter":{"processDefinitionId":"`+processID+`"}}`,
		)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
		g.Expect(json.Unmarshal([]byte(resp.Body), &result)).To(Succeed(), resp.Body)
		g.Expect(result.Items).NotTo(BeEmpty(), resp.Body)
		g.Expect(result.Items).To(HaveEach(HaveField("ProcessDefinitionID", processID)), resp.Body)
	}, ccAPITimeout).Should(Succeed())
}

// expectInstanceExported waits until the process instance search returns the
// instance with key. The search reads secondary storage, so it proves that the
// exporter wrote this instance, and not only an earlier one of the same
// process.
func expectInstanceExported(cluster *v1.CamundaCluster, key string) {
	var result struct {
		Items []struct {
			ProcessInstanceKey string `json:"processInstanceKey"`
		} `json:"items"`
	}

	Eventually(func(g Gomega) {
		resp, err := camundaREST(
			cluster, "search-key", http.MethodPost, pathInstanceSearch, nil,
			"-H", "Content-Type: application/json", "-d", `{"filter":{"processInstanceKey":"`+key+`"}}`,
		)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
		g.Expect(json.Unmarshal([]byte(resp.Body), &result)).To(Succeed(), resp.Body)
		g.Expect(result.Items).To(HaveLen(1), resp.Body)
		g.Expect(result.Items[0].ProcessInstanceKey).To(Equal(key), resp.Body)
	}, ccAPITimeout).Should(Succeed())
}

// expectInstanceGone asserts that the process instance search returns no
// instance with key. It is written for Eventually and for Consistently: an
// instance that a point-in-time restore left on the far side of the point has
// to stay gone while the exporter works through the log again.
func expectInstanceGone(g Gomega, cluster *v1.CamundaCluster, key string) {
	var result struct {
		Items []struct {
			ProcessInstanceKey string `json:"processInstanceKey"`
		} `json:"items"`
	}

	resp, err := camundaREST(
		cluster, "search-gone", http.MethodPost, pathInstanceSearch, nil,
		"-H", "Content-Type: application/json", "-d", `{"filter":{"processInstanceKey":"`+key+`"}}`,
	)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
	g.Expect(json.Unmarshal([]byte(resp.Body), &result)).To(Succeed(), resp.Body)
	g.Expect(result.Items).To(BeEmpty(), resp.Body)
}

// expectInstanceCompleted waits until the process instance search reports the
// instance with key as completed. The search reads secondary storage, so it
// proves that the exporter wrote the completion.
func expectInstanceCompleted(cluster *v1.CamundaCluster, key string) {
	var result struct {
		Items []struct {
			ProcessInstanceKey string `json:"processInstanceKey"`
			State              string `json:"state"`
		} `json:"items"`
	}

	Eventually(func(g Gomega) {
		resp, err := camundaREST(
			cluster, "search-completed", http.MethodPost, pathInstanceSearch, nil,
			"-H", "Content-Type: application/json", "-d", `{"filter":{"processInstanceKey":"`+key+`"}}`,
		)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
		g.Expect(json.Unmarshal([]byte(resp.Body), &result)).To(Succeed(), resp.Body)
		g.Expect(result.Items).To(HaveLen(1), resp.Body)
		g.Expect(result.Items[0].State).To(Equal("COMPLETED"), resp.Body)
	}, ccAPITimeout).Should(Succeed())
}

// activateJob activates one job of jobType through the gateway and returns
// it. It is written for Eventually: it fails while no job of the type is
// ready. The job stays with this call for a minute. After that, another call
// can activate it again.
func activateJob(g Gomega, cluster *v1.CamundaCluster, jobType string) activatedJob {
	request := fmt.Sprintf(
		`{"type":%q,"worker":"e2e","maxJobsToActivate":1,"timeout":60000,"requestTimeout":10000}`,
		jobType,
	)
	resp, err := camundaREST(
		cluster, "activate", http.MethodPost, pathJobActivation, nil,
		"-H", "Content-Type: application/json", "-d", request,
	)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)

	var result struct {
		Jobs []activatedJob `json:"jobs"`
	}
	g.Expect(json.Unmarshal([]byte(resp.Body), &result)).To(Succeed(), resp.Body)
	g.Expect(result.Jobs).To(HaveLen(1), "no job of type %q is ready: %s", jobType, resp.Body)

	return result.Jobs[0]
}

// completeJob completes the job with key through the gateway, with no
// variables. It is written for Eventually.
func completeJob(g Gomega, cluster *v1.CamundaCluster, key string) {
	resp, err := camundaREST(
		cluster, "complete", http.MethodPost, fmt.Sprintf(pathJobCompletion, key), nil,
		"-H", "Content-Type: application/json", "-d", `{}`,
	)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(resp.Status).To(Equal(http.StatusNoContent), resp.Body)
}

// camundaREST calls path on the gateway Service of cluster with the
// credentials of the admin Secret. files are uploaded into /tmp of the helper
// pod; args are extra curl arguments.
func camundaREST(
	cluster *v1.CamundaCluster,
	name, method, path string,
	files map[string]string,
	args ...string,
) (utils.CamundaResponse, error) {
	return camundaRESTOn(cluster, components.ComponentGateway, name, method, path, files, args...)
}

// camundaRESTOn is camundaREST against the HTTP port of the Service of the
// named component.
func camundaRESTOn(
	cluster *v1.CamundaCluster,
	component, name, method, path string,
	files map[string]string,
	args ...string,
) (utils.CamundaResponse, error) {
	return utils.CamundaREST(utils.CamundaRequest{
		Namespace: cluster.Namespace,
		Name:      name,
		Method:    method,
		URL: fmt.Sprintf(
			"http://%s.%s.svc:%d%s",
			components.WorkloadName(cluster, component), cluster.Namespace, components.PortHTTP, path,
		),
		Auth: utils.BasicAuth{
			Secret:      components.AdminSecretName(cluster),
			UsernameKey: components.AdminUsernameKey,
			PasswordKey: components.AdminPasswordKey,
		},
		Files:   files,
		Args:    args,
		Timeout: podTimeout,
	})
}

// brokerClaimSelector is the label selector of the broker volume claims of
// cluster, as kubectl takes it.
func brokerClaimSelector(cluster *v1.CamundaCluster) string {
	return k8slabels.SelectorFromSet(components.BrokerClaimSelector(cluster)).String()
}

// expectRolledOut asserts that the rollout of deployment is complete: the
// Deployment controller has seen the current revision, every replica runs the
// current template, no replica of the previous one is left, and they are
// available. It is written for Eventually.
func expectRolledOut(g Gomega, deployment appsv1.Deployment) {
	replicas := int32(1)
	if deployment.Spec.Replicas != nil {
		replicas = *deployment.Spec.Replicas
	}

	g.Expect(deployment.Status.ObservedGeneration).To(
		BeNumerically(">=", deployment.Generation), "the current revision is not observed yet",
	)
	g.Expect(deployment.Status.UpdatedReplicas).To(
		Equal(replicas), "not every replica runs the current template",
	)
	g.Expect(deployment.Status.Replicas).To(
		Equal(replicas), "a replica of the previous template is still running",
	)
	g.Expect(deployment.Status.AvailableReplicas).To(
		Equal(replicas), "the rolled replicas are not available",
	)
}

// evict asks the API server to evict pod, as kubectl drain does. It returns
// the refusal of a PodDisruptionBudget as an error.
func evict(pod corev1.Pod) error {
	eviction := policyv1.Eviction{
		TypeMeta:   metav1.TypeMeta{APIVersion: policyv1.SchemeGroupVersion.String(), Kind: "Eviction"},
		ObjectMeta: metav1.ObjectMeta{Name: pod.Name, Namespace: pod.Namespace},
	}
	manifest, err := json.Marshal(eviction)
	if err != nil {
		return fmt.Errorf("encoding the eviction of pod %q: %w", pod.Name, err)
	}

	path := fmt.Sprintf("/api/v1/namespaces/%s/pods/%s/eviction", pod.Namespace, pod.Name)
	_, err = utils.KubectlWithStdin(string(manifest), "create", "--raw", path, "-f", "-")

	return err
}

// expectScaledToZero asserts that the workload asks for zero replicas and
// runs none. It is written for Eventually.
func expectScaledToZero(g Gomega, resource, name, namespace string) {
	var workload struct {
		Spec struct {
			Replicas *int32 `json:"replicas"`
		} `json:"spec"`
		Status struct {
			Replicas int32 `json:"replicas"`
		} `json:"status"`
	}
	g.Expect(utils.Get(resource, name, namespace, &workload)).To(Succeed())
	g.Expect(workload.Spec.Replicas).To(HaveValue(BeEquivalentTo(0)), "%s %q is not scaled to zero", resource, name)
	g.Expect(workload.Status.Replicas).To(BeZero(), "%s %q still runs pods", resource, name)
}
