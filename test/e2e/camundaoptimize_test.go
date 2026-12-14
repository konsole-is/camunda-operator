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
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	clustercomponents "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundaoptimize"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/test/utils"
)

const (
	// optimizeNamespace hosts the Optimize flow: its own Elasticsearch, its
	// own Keycloak, the cluster under test, and the Optimize instance.
	optimizeNamespace = "camunda-optimize-e2e"
	// optimizeName is the CamundaOptimize under test, optimizePlatform the
	// cluster-scoped platform config of its cluster, and optimizeAuthConfig
	// the cluster-scoped Management Identity contract it authenticates
	// through.
	optimizeName       = "camunda-optimize"
	optimizePlatform   = "camunda-optimize-e2e"
	optimizeAuthConfig = "camunda-optimize-e2e-auth"
	// optimizeStorage is the SearchConfig of the flow. optimizeSearchClass
	// names the SearchServerClass of its server and the ECKSettings that the
	// class reads.
	optimizeStorage     = "camunda-optimize-storage"
	optimizeSearchClass = "camunda-optimize-e2e-es"
	// optimizeSecretName is the Secret of the namespace that holds the client
	// secret of the realm, and optimizeClientKey the key inside it.
	optimizeSecretName = "camunda-optimize-client"

	// userEnvName and userEnvValue are the entry that the flow puts on
	// spec.zeebe.extraEnv of the cluster before Optimize attaches. It proves
	// the co-ownership of that list: the exporter settings arrive next to it,
	// and it outlives their withdrawal.
	userEnvName  = "E2E_USER_MARKER"
	userEnvValue = "keep-me"

	optimizeResource   = "camundaoptimizes.core.camunda.io"
	authConfigResource = "managementauthconfigs.core.camunda.io"

	// optimizeReadyTimeout covers the pull of the Optimize image and the
	// schema that a first start writes into Elasticsearch.
	optimizeReadyTimeout = 15 * time.Minute
	// optimizeImportTimeout bounds the wait for records to travel: the broker
	// exports them, and the importer reads them into the Optimize indices.
	optimizeImportTimeout = 10 * time.Minute
)

// optimizeContract is the SearchConfig that the SearchServer of this flow
// publishes. BeforeAll reads it, and every call against
// Elasticsearch authenticates and trusts through it.
var optimizeContract v1.SearchConfig

// optimizeSearchServer is the search server of this flow. Its class runs it
// with ECK, so its endpoint is HTTPS with the private certificate authority
// of ECK, and the storage contract it publishes names that authority. This
// is the shape that the trust store of the brokers exists for: the legacy
// Zeebe Elasticsearch exporter carries no TLS setting of its own, so the
// records reach Elasticsearch only when the JVM of the broker trusts that
// authority.
func optimizeSearchServer() *v1.SearchServer {
	return &v1.SearchServer{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "SearchServer"},
		ObjectMeta: metav1.ObjectMeta{Name: esName, Namespace: optimizeNamespace},
		Spec: v1.SearchServerSpec{
			Class:        optimizeSearchClass,
			Engine:       v1.SearchEngineElasticsearch,
			Version:      os.Getenv(envElasticsearchVersion),
			Instances:    new(int32(1)),
			Storage:      &v1.ServerStorage{Size: new(resource.MustParse(esStorageSize))},
			Size:         cappedSize("500m", "1Gi", "1536Mi"),
			SearchConfig: optimizeStorage,
		},
	}
}

// optimizeIssuerURL is the issuer of the realm that testdata/keycloak.yaml
// serves, reachable from the pods of this namespace.
func optimizeIssuerURL() string {
	return optimizeIdentityBaseURL() + "/realms/" + ccOIDCRealm
}

// optimizeIdentityBaseURL is the root of the service that stands in for
// Management Identity in this flow.
//
// baseUrl is the root of a service, not an issuer, so it keeps that shape here.
// Optimize sends the Identity SDK calls /api/tenants/for-token and /api/users
// to this URL, and Keycloak serves neither. No assertion of this suite reaches
// those calls, so the value is harmless here. Do not read it as a correct
// baseUrl: the real one is the root of Management Identity (#133).
func optimizeIdentityBaseURL() string {
	return fmt.Sprintf("http://keycloak.%s.svc:8080", optimizeNamespace)
}

// optimizeClientSecret returns the Secret that holds the client secret of the
// realm, in the namespace of the flow.
func optimizeClientSecret() *corev1.Secret {
	return &corev1.Secret{
		TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{Name: optimizeSecretName, Namespace: optimizeNamespace},
		Type:       corev1.SecretTypeOpaque,
		StringData: map[string]string{ccOIDCSecretKey: ccOIDCClientSecret},
	}
}

// optimizeManagementAuth returns the Management Identity contract of the flow.
// Optimize authenticates against Management Identity, so the realm of
// testdata/keycloak.yaml stands in for it: the endpoints are those of that
// realm, and the client is the confidential client it defines.
func optimizeManagementAuth() *v1.ManagementAuthConfig {
	issuer := optimizeIssuerURL()

	return &v1.ManagementAuthConfig{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "ManagementAuthConfig"},
		ObjectMeta: metav1.ObjectMeta{Name: optimizeAuthConfig},
		Spec: v1.ManagementAuthConfigSpec{
			BaseURL:   optimizeIdentityBaseURL(),
			IssuerURL: issuer,
			AuthURL:   issuer + "/protocol/openid-connect/auth",
			TokenURL:  issuer + "/protocol/openid-connect/token",
			JwksURL:   issuer + "/protocol/openid-connect/certs",
			ClientID:  ccOIDCClientID,
			Audience:  ccOIDCClientID,
			ClientSecretRef: v1.SecretKeyRef{
				Name:      optimizeSecretName,
				Namespace: optimizeNamespace,
				Key:       ccOIDCSecretKey,
			},
		},
	}
}

// newOptimize returns the CamundaOptimize of the flow, sized for a kind node.
func newOptimize() *v1.CamundaOptimize {
	return &v1.CamundaOptimize{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaOptimize"},
		ObjectMeta: metav1.ObjectMeta{Name: optimizeName, Namespace: optimizeNamespace},
		Spec: v1.CamundaOptimizeSpec{
			Version:           os.Getenv(envOptimizeVersion),
			ManagementAuthRef: optimizeAuthConfig,
			ClusterRef:        v1.ClusterRef{Name: ccName},
			Webapp:            &v1.WorkloadSpec{Resources: requests("250m", "1Gi")},
			Importer:          &v1.WorkloadSpec{Resources: requests("250m", "1Gi")},
		},
	}
}

var _ = Describe("CamundaOptimize", Ordered, Label(utils.LabelCamundaOptimize), func() {
	var (
		settings, class = eckClass(optimizeSearchClass)
		cluster         = newCluster(
			optimizeNamespace,
			optimizePlatform,
			&v1.ClusterStorage{Search: optimizeStorage},
			"",
			false,
		)
		optimize = newOptimize()
		// exporterEnv are the entries that the operator applies to
		// spec.zeebe.extraEnv of the cluster. The credentials of the contract
		// live in the namespace of the cluster, so the broker reads them
		// directly and the applied entries are these.
		exporterEnv []corev1.EnvVar
	)

	BeforeAll(func() {
		By("creating the test namespace")
		_, err := utils.Kubectl("create", "ns", optimizeNamespace)
		Expect(err).NotTo(HaveOccurred())

		By("deploying Keycloak with the e2e realm")
		_, err = utils.Kubectl("apply", "-n", optimizeNamespace, "-f", "test/e2e/testdata/keycloak.yaml")
		Expect(err).NotTo(HaveOccurred())

		By("creating the class and its settings")
		Expect(apply(settings)).To(Succeed())
		Expect(apply(class)).To(Succeed())

		By("creating the SearchServer and waiting for Ready Healthy")
		Expect(apply(optimizeSearchServer())).To(Succeed())
		Eventually(func(g Gomega) {
			expectReady(g, searchServerResource, esName, optimizeNamespace, v1.ReasonHealthy)
			expectReady(g, searchResource, optimizeStorage, optimizeNamespace, v1.ReasonHealthy)
		}, esReadyTimeout, 5*time.Second).Should(Succeed())

		By("reading the published storage contract")
		Expect(utils.Get(searchResource, optimizeStorage, optimizeNamespace, &optimizeContract)).To(Succeed())
		Expect(optimizeContract.Spec.Endpoint).To(HavePrefix("https://"))
		Expect(optimizeContract.Spec.CASecretRef).NotTo(BeNil())
		resolved, failure := clusterstorage.NewSearchStorage(&optimizeContract)
		Expect(failure).To(BeNil())
		// The Optimize of this flow sets no indexReplicas.
		storage := optimizeContract.Spec
		exporterEnv = components.ExporterEnv(resolved.Engine, storage, storage.IndexReplicas(nil))

		By("waiting for Elasticsearch to answer with the credentials of the contract")
		Eventually(func(g Gomega) {
			out, err := curlElasticsearch(&optimizeContract, "health", "/_cluster/health")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(out).To(ContainSubstring(`"status":"green"`))
		}, 5*time.Minute).Should(Succeed())

		By("creating the platform config")
		Expect(apply(basicPlatform(optimizePlatform))).To(Succeed())

		By("creating the CamundaCluster with an extraEnv entry of its own")
		cluster.Spec.Zeebe.ExtraEnv = []corev1.EnvVar{{Name: userEnvName, Value: userEnvValue}}
		Expect(apply(cluster)).To(Succeed())
		Eventually(func(g Gomega) {
			expectReady(g, ccResource, ccName, optimizeNamespace, v1.ReasonHealthy)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		By("waiting for the Keycloak realm to be served")
		_, err = utils.Kubectl(
			"rollout", "status", "deployment/keycloak", "-n", optimizeNamespace, "--timeout", "6m",
		)
		Expect(err).NotTo(HaveOccurred())

		By("creating the client secret and the Management Identity contract")
		Expect(apply(optimizeClientSecret())).To(Succeed())
		Expect(apply(optimizeManagementAuth())).To(Succeed())
	})

	AfterAll(func() {
		By("removing the Optimize instance, the cluster, the server, the cluster-scoped contracts, the namespace, " +
			"the class, and its settings")
		_, _ = utils.Kubectl(
			"delete", optimizeResource, optimizeName, "-n", optimizeNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl(
			"delete", ccResource, ccName, "-n", optimizeNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl(
			"delete", searchServerResource, esName, "-n", optimizeNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", authConfigResource, optimizeAuthConfig, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", ccPlatformResource, optimizePlatform, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", "ns", optimizeNamespace, "--wait=false")
		// The class keeps its finalizer while a server names it.
		_, _ = utils.Kubectl(
			"delete", searchServerClassResource, optimizeSearchClass, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl(
			"delete", eckSettingsResource, optimizeSearchClass, "--ignore-not-found", "--wait=false",
		)
	})

	AfterEach(func() {
		dumpDiagnostics(optimizeNamespace)
	})

	// The brokers reach the HTTPS endpoint of the search server only
	// because the operator builds a JVM trust store from the certificate
	// authority that the contract names. The exporter of the broker carries
	// no TLS setting of its own, so without that store the export below
	// never writes a record.
	It("runs the brokers with a JVM trust store built from the private authority", func() {
		var brokers appsv1.StatefulSet
		Expect(utils.Get(
			"statefulset",
			clustercomponents.WorkloadName(cluster, clustercomponents.ComponentZeebe),
			optimizeNamespace,
			&brokers,
		)).To(Succeed())

		pod := brokers.Spec.Template.Spec
		Expect(pod.InitContainers).To(ContainElement(
			HaveField("Name", clustercomponents.InitContainerTrustStore),
		))
		Expect(pod.Containers[0].VolumeMounts).To(ContainElement(corev1.VolumeMount{
			Name:      clustercomponents.InitContainerTrustStore,
			MountPath: clustercomponents.TrustStoreMountPath,
			ReadOnly:  true,
		}))
		Expect(pod.Containers[0].Env).To(ContainElement(SatisfyAll(
			HaveField("Name", "JAVA_TOOL_OPTIONS"),
			HaveField("Value", ContainSubstring(
				"-Djavax.net.ssl.trustStore="+clustercomponents.TrustStorePath,
			)),
		)))
	})

	It("reaches Ready Healthy", func() {
		By("creating the CamundaOptimize")
		Expect(apply(optimize)).To(Succeed())

		By("waiting for Ready Healthy")
		Eventually(func(g Gomega) {
			expectReady(g, optimizeResource, optimizeName, optimizeNamespace, v1.ReasonHealthy)
		}, optimizeReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("runs a webapp and an importer Deployment that carry the labels of the cluster", func() {
		for component, name := range map[string]string{
			components.ComponentWebapp:   components.WorkloadName(optimize, components.ComponentWebapp),
			components.ComponentImporter: components.WorkloadName(optimize, components.ComponentImporter),
		} {
			var deployment appsv1.Deployment
			Expect(utils.Get("deployment", name, optimizeNamespace, &deployment)).To(Succeed())
			Expect(deployment.Labels).To(HaveKeyWithValue(labels.ClusterKey, ccName))
			Expect(deployment.Labels).To(HaveKeyWithValue(labels.ComponentKey, component))
			Expect(deployment.Status.AvailableReplicas).To(
				BeNumerically(">=", 1), "Deployment %q runs no ready pod", name,
			)
		}
	})

	// This is the co-ownership of spec.zeebe.extraEnv: the operator owns the
	// exporter entries under its own field manager, and the entry of the user
	// stands untouched next to them.
	It("adds the exporter settings to the cluster and keeps the entry of the user", func() {
		var got v1.CamundaCluster
		Expect(utils.Get(ccResource, ccName, optimizeNamespace, &got)).To(Succeed())
		Expect(got.Spec.Zeebe).NotTo(BeNil())

		for _, entry := range exporterEnv {
			Expect(got.Spec.Zeebe.ExtraEnv).To(ContainElement(entry), "exporter entry %q", entry.Name)
		}
		Expect(got.Spec.Zeebe.ExtraEnv).To(ContainElement(corev1.EnvVar{Name: userEnvName, Value: userEnvValue}))
	})

	It("deploys a process, starts an instance, and exports the records to Elasticsearch", func() {
		// Attaching Optimize writes spec.zeebe.extraEnv of the cluster, and
		// those entries are part of the Zeebe pod template, so the brokers
		// roll. The Ready condition of the CamundaOptimize says nothing about
		// that, and a deployment sent while a broker is away answers 503
		// UNAVAILABLE. Waiting for the cluster to reconcile the generation that
		// carries the exporter settings is what makes this a test of behavior
		// rather than of timing.
		By("waiting for the cluster to reconcile the generation that carries the exporter settings")
		Eventually(func(g Gomega) {
			expectReconciledReady(g, ccResource, ccName, optimizeNamespace)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())

		// Ready on the cluster is not enough on its own. It follows the pods,
		// and a broker answers its probe before it serves a partition again, so
		// a deployment sent in that window reads 503 UNAVAILABLE. The topology
		// is what reports the partition, so it is what this waits on.
		By("waiting for the partition to report healthy through the gateway")
		Eventually(func(g Gomega) {
			resp, err := camundaREST(cluster, "topology", http.MethodGet, pathTopology, nil)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)

			var topology struct {
				Brokers []struct {
					Partitions []struct {
						Health string `json:"health"`
					} `json:"partitions"`
				} `json:"brokers"`
			}
			g.Expect(json.Unmarshal([]byte(resp.Body), &topology)).To(Succeed(), resp.Body)
			g.Expect(topology.Brokers).NotTo(BeEmpty(), resp.Body)
			g.Expect(topology.Brokers[0].Partitions).NotTo(BeEmpty(), resp.Body)
			g.Expect(topology.Brokers[0].Partitions).To(
				HaveEach(HaveField("Health", "healthy")), resp.Body,
			)
		}, ccAPITimeout, 5*time.Second).Should(Succeed())

		By("deploying the process")
		dir, err := utils.GetProjectDir()
		Expect(err).NotTo(HaveOccurred())
		bpmn, err := os.ReadFile(filepath.Join(dir, "test", "e2e", "testdata", processFile))
		Expect(err).NotTo(HaveOccurred())

		resp, err := camundaREST(
			cluster, "deploy", http.MethodPost, pathDeployments,
			map[string]string{processFile: string(bpmn)},
			"-F", "resources=@/tmp/"+processFile,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)
		Expect(resp.Body).To(ContainSubstring(`"processDefinitionId":"` + processID + `"`))

		By("starting an instance")
		resp, err = camundaREST(
			cluster, "start", http.MethodPost, pathProcessInstances, nil,
			"-H", "Content-Type: application/json", "-d", `{"processDefinitionId":"`+processID+`"}`,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)

		By("waiting for the exporter to write the record indices")
		Eventually(func(g Gomega) {
			g.Expect(elasticsearchIndices(g, "records", components.ZeebeRecordPrefix+"*")).NotTo(BeEmpty())
		}, optimizeImportTimeout, 10*time.Second).Should(Succeed())
	})

	It("imports the exported records into the Optimize indices", func() {
		By("waiting for the Optimize indices")
		Eventually(func(g Gomega) {
			g.Expect(elasticsearchIndices(g, "optimize", "*optimize*")).NotTo(BeEmpty())
		}, optimizeImportTimeout, 10*time.Second).Should(Succeed())

		By("waiting for the deployed process definition to arrive in them")
		Eventually(func(g Gomega) {
			out, err := curlElasticsearch(
				&optimizeContract, "definitions", "/*optimize*process-definition*/_count",
			)
			g.Expect(err).NotTo(HaveOccurred())

			var result struct {
				Count int `json:"count"`
			}
			g.Expect(json.Unmarshal([]byte(out), &result)).To(Succeed(), out)
			g.Expect(result.Count).To(BeNumerically(">=", 1), out)
		}, optimizeImportTimeout, 10*time.Second).Should(Succeed())
	})

	It("withdraws the exporter settings on deletion and keeps the entry of the user", func() {
		_, err := utils.Kubectl("delete", optimizeResource, optimizeName, "-n", optimizeNamespace, "--wait=false")
		Expect(err).NotTo(HaveOccurred())

		By("waiting for the CamundaOptimize and its workloads to be gone")
		Eventually(func(g Gomega) {
			expectGone(g, optimizeResource, optimizeName, optimizeNamespace)
			expectGone(
				g, "deployment", components.WorkloadName(optimize, components.ComponentWebapp), optimizeNamespace,
			)
			expectGone(
				g, "deployment", components.WorkloadName(optimize, components.ComponentImporter), optimizeNamespace,
			)
		}, 5*time.Minute).Should(Succeed())

		By("reading spec.zeebe.extraEnv of the cluster")
		Eventually(func(g Gomega) {
			var got v1.CamundaCluster
			g.Expect(utils.Get(ccResource, ccName, optimizeNamespace, &got)).To(Succeed())
			g.Expect(got.Spec.Zeebe).NotTo(BeNil())

			for _, entry := range exporterEnv {
				g.Expect(envNames(got.Spec.Zeebe.ExtraEnv)).NotTo(
					ContainElement(entry.Name), "exporter entry %q is still there", entry.Name,
				)
			}
			g.Expect(got.Spec.Zeebe.ExtraEnv).To(ContainElement(corev1.EnvVar{Name: userEnvName, Value: userEnvValue}))
		}, 3*time.Minute).Should(Succeed())
	})
})

// envNames returns the names of env, in order.
func envNames(env []corev1.EnvVar) []string {
	names := make([]string, 0, len(env))
	for _, entry := range env {
		names = append(names, entry.Name)
	}

	return names
}

// elasticsearchIndices returns the indices of the Elasticsearch of this flow
// that match pattern. It is written for Eventually.
func elasticsearchIndices(g Gomega, name, pattern string) []string {
	out, err := curlElasticsearch(&optimizeContract, name, "/_cat/indices/"+pattern+"?format=json")
	g.Expect(err).NotTo(HaveOccurred())

	var indices []struct {
		Index string `json:"index"`
	}
	g.Expect(json.Unmarshal([]byte(out), &indices)).To(Succeed(), out)

	names := make([]string, 0, len(indices))
	for _, index := range indices {
		names = append(names, index.Index)
	}

	return names
}
