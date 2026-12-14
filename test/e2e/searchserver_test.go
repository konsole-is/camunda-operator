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
	"fmt"
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	utilrand "k8s.io/apimachinery/pkg/util/rand"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/test/utils"
)

const (
	esNamespace = "elasticsearch-e2e"
	esName      = "camunda-es"
	// esClass names the SearchServerClass of this flow and the ECKSettings
	// that the class reads.
	esClass = "search-server-e2e"
	// esRelease carries the Elasticsearch version of this flow, so the
	// server runs the layered configuration that a fleet uses.
	esRelease = "elasticsearch-e2e-release"
	// esStorageConfig is the SearchConfig that the server publishes.
	esStorageConfig = "camunda-es-storage"
	// esStorageSize is small: kind binds it from the local-path provisioner.
	esStorageSize = "1Gi"
	// esIndex holds the document that must survive suspend and resume. It has
	// no replicas, so a single node stays green.
	esIndex    = "documents"
	esDocument = `{"message":"survives suspension"}`
	// esResource is the kubectl resource name of the ElasticsearchCluster
	// kind, and eckResource the name of the ECK Elasticsearch kind.
	esResource  = "elasticsearchclusters.providers.camunda.io"
	eckResource = "elasticsearches.elasticsearch.k8s.elastic.co"
	// esReadyTimeout covers the Elasticsearch image pull and the bootstrap
	// of the server on a fresh kind node.
	esReadyTimeout = 15 * time.Minute
)

// dataVolumeSelector selects the data volumes of the server through the
// discovery labels that the operator puts on the ECK volume claim template.
var dataVolumeSelector = k8slabels.SelectorFromSet(
	labels.Discovery(labels.SearchServer(esName), "elasticsearch"),
).String()

// esHeapEnv pins the heap of an Elasticsearch node at 512 MB. Elasticsearch
// gives the heap half of the memory it sees, and a container with no limit
// sees the whole node. A fixture pairs this helper with a memory limit that
// leaves room above the heap.
func esHeapEnv() []corev1.EnvVar {
	return []corev1.EnvVar{{Name: "ES_JAVA_OPTS", Value: "-Xms512m -Xmx512m"}}
}

// cappedSize is the ServerSize twin of capped: requests of cpu and memory,
// and a memory limit of memoryLimit.
func cappedSize(cpu, memory, memoryLimit string) *v1.ServerSize {
	return &v1.ServerSize{Resources: &v1.ServerResources{
		Requests: &v1.CPUAndMemory{
			CPU:    new(resource.MustParse(cpu)),
			Memory: new(resource.MustParse(memory)),
		},
		Limits: &v1.CPUAndMemory{Memory: new(resource.MustParse(memoryLimit))},
	}}
}

var _ = Describe("SearchServer", Ordered, Label(utils.LabelSearchServer), func() {
	var (
		settings, class = eckClass(esClass)
		release         = &v1.CamundaRelease{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaRelease"},
			ObjectMeta: metav1.ObjectMeta{Name: esRelease},
			Spec: v1.CamundaReleaseSpec{
				Version: os.Getenv(envCamundaVersion),
				SearchServer: &v1.ReleaseSearchServerSpec{
					Versions: []v1.ReleaseSearchServerVersion{{
						Engine:  v1.SearchEngineElasticsearch,
						Version: os.Getenv(envElasticsearchVersion),
					}},
				},
			},
		}
		server = &v1.SearchServer{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "SearchServer"},
			ObjectMeta: metav1.ObjectMeta{Name: esName, Namespace: esNamespace},
			Spec: v1.SearchServerSpec{
				Class:      esClass,
				Engine:     v1.SearchEngineElasticsearch,
				ReleaseRef: esRelease,
				Instances:  new(int32(1)),
				Storage:    &v1.ServerStorage{Size: new(resource.MustParse(esStorageSize))},
				// This flow runs Elasticsearch alone, and it indexes one
				// document, so the limit stays at the request.
				Size:         cappedSize("500m", "1Gi", "1Gi"),
				SearchConfig: esStorageConfig,
			},
		}
		// dataVolume is the data PersistentVolumeClaim of the single node,
		// as it was bound before suspension.
		dataVolume corev1.PersistentVolumeClaim
	)

	BeforeAll(func() {
		By("creating the test namespace")
		_, err := utils.Kubectl("create", "ns", esNamespace)
		Expect(err).NotTo(HaveOccurred())

		By("creating the class and its settings, with the exporter on")
		// The class runs the exporter only when its settings turn the
		// ServiceMonitor on.
		settings.Spec.Monitoring = &providersv1.MonitoringSpec{
			ServiceMonitor: &v1.ServiceMonitorSpec{Enabled: true},
		}
		Expect(apply(settings)).To(Succeed())
		Expect(apply(class)).To(Succeed())

		By("creating the release that names the Elasticsearch version")
		Expect(apply(release)).To(Succeed())
	})

	AfterAll(func() {
		By("removing the server, the release, the test namespace, the class, and its settings")
		_, _ = utils.Kubectl(
			"delete", searchServerResource, esName, "-n", esNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", ccReleaseResource, esRelease, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", "ns", esNamespace, "--wait=false")
		// The class keeps its finalizer while a server names it.
		_, _ = utils.Kubectl("delete", searchServerClassResource, esClass, "--ignore-not-found", "--wait=false")
		_, _ = utils.Kubectl("delete", eckSettingsResource, esClass, "--ignore-not-found", "--wait=false")
	})

	// The AfterEach dumps before the AfterAll deletes the namespace. A
	// DeferCleanup of a spec runs after every AfterEach, so the cleanup that
	// a BeforeEach registers dumps a failure of such a cleanup, and only when
	// the AfterEach did not dump already.
	var dumped bool
	BeforeEach(func() {
		dumped = false
		DeferCleanup(func() {
			if !dumped {
				dumpDiagnostics(esNamespace)
			}
		})
	})

	AfterEach(func() {
		dumped = CurrentSpecReport().Failed()
		dumpDiagnostics(esNamespace)
	})

	It("reaches Ready Healthy and reports the data volume", func() {
		By("creating the SearchServer")
		Expect(apply(server)).To(Succeed())

		By("waiting for Ready Healthy")
		Eventually(func(g Gomega) {
			expectReady(g, searchServerResource, esName, esNamespace, v1.ReasonHealthy)
		}, esReadyTimeout, 5*time.Second).Should(Succeed())

		By("reading status.volumes")
		Eventually(func(g Gomega) {
			var got v1.SearchServer
			g.Expect(utils.Get(searchServerResource, esName, esNamespace, &got)).To(Succeed())
			g.Expect(got.Status.Volumes).To(HaveLen(1))
			g.Expect(got.Status.Volumes[0].Capacity.String()).To(Equal(esStorageSize))
		}, 2*time.Minute, 5*time.Second).Should(Succeed())
	})

	It("publishes a SearchConfig whose credentials authenticate over HTTPS", func() {
		var contract v1.SearchConfig
		Expect(utils.Get(searchResource, esStorageConfig, esNamespace, &contract)).To(Succeed())
		Expect(contract.Spec.Engine).To(Equal(v1.SearchEngineElasticsearch))
		Expect(contract.Spec.Endpoint).To(HavePrefix("https://"))
		Expect(contract.Spec.CASecretRef).NotTo(BeNil())

		// The operator reaches the server through the published endpoint, with
		// the published credentials and CA. The -es-http Service publishes
		// ready addresses only, so the contract reports ConnectionFailed until
		// the readiness probe of a pod passes, and the operator tries again
		// every 30 seconds.
		By("waiting for the contract to report the version of the server")
		Eventually(func(g Gomega) {
			expectReady(
				g, searchResource, esStorageConfig, esNamespace,
				v1.ReasonHealthy,
			)
			var probed v1.SearchConfig
			g.Expect(utils.Get(searchResource, esStorageConfig, esNamespace, &probed)).To(Succeed())
			g.Expect(probed.Status.ServerVersion).To(Equal(os.Getenv(envElasticsearchVersion)))
		}, 5*time.Minute, 5*time.Second).Should(Succeed())

		By("reading the cluster health with the published credentials and CA")
		Eventually(func(g Gomega) {
			out, err := curlElasticsearch(&contract, "health", "/_cluster/health")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(out).To(ContainSubstring(`"status":"green"`))
		}, 5*time.Minute, 5*time.Second).Should(Succeed())

		By("indexing a document")
		_, err := curlElasticsearch(
			&contract, "index", "/"+esIndex,
			"-X", "PUT", "-H", "Content-Type: application/json", "-d", `{"settings":{"number_of_replicas":0}}`,
		)
		Expect(err).NotTo(HaveOccurred())
		_, err = curlElasticsearch(
			&contract, "document", "/"+esIndex+"/_doc/1?refresh=true",
			"-X", "PUT", "-H", "Content-Type: application/json", "-d", esDocument,
		)
		Expect(err).NotTo(HaveOccurred())
	})

	It("serves Elasticsearch metrics through the exporter", func() {
		By("waiting for the metrics component")
		Eventually(func(g Gomega) {
			cond, err := utils.Condition(searchServerResource, esName, esNamespace, "MetricsReady")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(cond).NotTo(BeNil())
			g.Expect(cond.Status).To(Equal(metav1.ConditionTrue), cond.Message)
		}, 5*time.Minute).Should(Succeed())

		By("scraping the exporter Service")
		Eventually(func(g Gomega) {
			out, err := utils.RunPod(&corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{Name: "curl-exporter", Namespace: esNamespace},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  "curl",
						Image: utils.CurlImage,
						Args: []string{
							"-fsS", fmt.Sprintf("http://%s-es-metrics.%s.svc:9114/metrics", esName, esNamespace),
						},
					}},
				},
			}, podTimeout)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(out).To(MatchRegexp(`elasticsearch_cluster_health_status\{[^}]*color="green"[^}]*\} 1`))
		}, 3*time.Minute).Should(Succeed())
	})

	itHandsTheStorageBackendOver()

	It("suspends by deleting the Elasticsearch resource and keeping the data volumes", func() {
		By("recording the bound data volume")
		var claims corev1.PersistentVolumeClaimList
		Expect(utils.List("pvc", esNamespace, dataVolumeSelector, &claims)).To(Succeed())
		Expect(claims.Items).To(HaveLen(1))
		Expect(claims.Items[0].Status.Phase).To(Equal(corev1.ClaimBound))
		dataVolume = claims.Items[0]

		By("setting spec.suspend")
		_, err := utils.Kubectl(
			"patch", searchServerResource, esName, "-n", esNamespace,
			"--type=merge", "-p", `{"spec":{"suspend":true}}`,
		)
		Expect(err).NotTo(HaveOccurred())

		By("waiting for Ready Suspended and the Elasticsearch resource to be gone")
		Eventually(func(g Gomega) {
			expectReady(g, searchServerResource, esName, esNamespace, "Suspended")
			expectGone(g, eckResource, esName, esNamespace)
		}, 5*time.Minute).Should(Succeed())

		By("checking that the data volume stays bound")
		var claim corev1.PersistentVolumeClaim
		Expect(utils.Get("pvc", dataVolume.Name, esNamespace, &claim)).To(Succeed())
		Expect(claim.UID).To(Equal(dataVolume.UID))
		Expect(claim.Status.Phase).To(Equal(corev1.ClaimBound))
	})

	It("resumes against the same data volume with the data intact", func() {
		By("clearing spec.suspend")
		_, err := utils.Kubectl(
			"patch", searchServerResource, esName, "-n", esNamespace,
			"--type=merge", "-p", `{"spec":{"suspend":false}}`,
		)
		Expect(err).NotTo(HaveOccurred())

		By("waiting for Ready Healthy")
		Eventually(func(g Gomega) {
			expectReady(g, searchServerResource, esName, esNamespace, v1.ReasonHealthy)
		}, esReadyTimeout, 5*time.Second).Should(Succeed())

		By("checking that the node runs on the same data volume")
		var claim corev1.PersistentVolumeClaim
		Expect(utils.Get("pvc", dataVolume.Name, esNamespace, &claim)).To(Succeed())
		Expect(claim.UID).To(Equal(dataVolume.UID))

		By("reading the document that was indexed before suspension")
		var contract v1.SearchConfig
		Expect(utils.Get(searchResource, esStorageConfig, esNamespace, &contract)).To(Succeed())
		Eventually(func(g Gomega) {
			out, err := curlElasticsearch(&contract, "document", "/"+esIndex+"/_doc/1")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(out).To(ContainSubstring(`"message":"survives suspension"`))
		}, 3*time.Minute).Should(Succeed())
	})

	It("garbage-collects its bindings and, by default, the data volume on deletion", func() {
		_, err := utils.Kubectl("delete", searchServerResource, esName, "-n", esNamespace, "--wait=false")
		Expect(err).NotTo(HaveOccurred())

		By("waiting for the owned resources to be gone")
		Eventually(func(g Gomega) {
			expectGone(g, searchServerResource, esName, esNamespace)
			expectGone(g, eckResource, esName, esNamespace)
			expectGone(g, searchResource, esStorageConfig, esNamespace)
			expectGone(g, "secret", esName+"-es-user", esNamespace)
			expectGone(g, "deployment", esName+"-es-exporter", esNamespace)
			expectGone(g, "service", esName+"-es-metrics", esNamespace)
		}, 5*time.Minute).Should(Succeed())

		By("waiting for ECK to remove the data volume")
		Eventually(func(g Gomega) {
			expectGone(g, "pvc", dataVolume.Name, esNamespace)
		}, 3*time.Minute).Should(Succeed())
	})
})

// curlElasticsearch runs curl in the namespace of contract against path on
// the endpoint that contract publishes. It authenticates with the credentials
// Secret and trusts the CA Secret that the contract references, so it proves
// the contract usable the way a consumer uses it. extra are further curl
// arguments. It returns the response body.
//
// The pod name carries a random suffix. RunPod ignores the error of its own
// cleanup delete, so a transient API failure leaves the pod behind. A fixed
// name then fails the create of the next call with AlreadyExists, and a
// caller inside an Eventually cannot recover.
func curlElasticsearch(contract *v1.SearchConfig, name, path string, extra ...string) (string, error) {
	es := contract.Spec
	env := []corev1.EnvVar{
		utils.SecretEnv("ES_USERNAME", es.CredentialsSecretRef.Name, es.CredentialsSecretRef.UsernameKey),
		utils.SecretEnv("ES_PASSWORD", es.CredentialsSecretRef.Name, es.CredentialsSecretRef.PasswordKey),
		utils.SecretEnv("ES_CA", es.CASecretRef.Name, es.CASecretRef.Key),
	}

	// $0 is "curl", the remaining arguments are the curl arguments.
	script := `printf '%s' "$ES_CA" > /tmp/ca.crt && ` +
		`exec curl -fsS --cacert /tmp/ca.crt -u "$ES_USERNAME:$ES_PASSWORD" "$@"`
	args := append([]string{"-ec", script, "curl", es.Endpoint + path}, extra...)

	return utils.RunPod(&corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "curl-" + name + "-" + utilrand.String(5),
			Namespace: contract.Namespace,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{
				Name:    "curl",
				Image:   utils.CurlImage,
				Command: []string{"sh"},
				Args:    args,
				Env:     env,
			}},
		},
	}, podTimeout)
}
