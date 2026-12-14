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
	"slices"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/test/utils"
)

const (
	// secretsNamespace hosts the secrets flow with its own Elasticsearch, so
	// that it is independent of the other flows of the suite.
	secretsNamespace = "camunda-secrets-e2e"
	// secretsPlatform is the cluster-scoped platform config of the flow.
	secretsPlatform = "camunda-secrets-e2e"
	// secretsStorageConfig is the SearchConfig that the search server of the
	// flow publishes. secretsSearchClass names the SearchServerClass of that
	// server and the ECKSettings that the class reads.
	secretsStorageConfig = "camunda-secrets-storage"
	secretsSearchClass   = "camunda-secrets-e2e-es"
	// processSecrets is the Secret that the file store of the cluster names.
	// Its key secretName holds secretValue.
	processSecrets = "process-secrets"
	secretName     = "token"
	secretValue    = "s3cr3t"
	// secretProcessID is the BPMN process id of testdata/secret-process.bpmn,
	// and secretJobType the job type of its service task.
	secretProcessID   = "e2e-secret-process"
	secretProcessFile = "secret-process.bpmn"
	secretJobType     = "e2e-secret"
)

// The secrets flow runs in the job of each minor that has the file secret
// store. A process references a secret of the store in an input mapping, and
// the job that a worker activates carries the value of the secret.
var _ = Describe("CamundaCluster secrets", Ordered, Label(utils.LabelCamundaCluster), func() {
	var (
		settings, class = eckClass(secretsSearchClass)
		server          = &v1.SearchServer{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "SearchServer"},
			ObjectMeta: metav1.ObjectMeta{Name: esName, Namespace: secretsNamespace},
			Spec: v1.SearchServerSpec{
				Class:        secretsSearchClass,
				Engine:       v1.SearchEngineElasticsearch,
				Version:      os.Getenv(envElasticsearchVersion),
				Instances:    new(int32(1)),
				Storage:      &v1.ServerStorage{Size: new(resource.MustParse(esStorageSize))},
				Size:         cappedSize("500m", "1Gi", "1536Mi"),
				SearchConfig: secretsStorageConfig,
			},
		}
		cluster = newCluster(
			secretsNamespace,
			secretsPlatform,
			&v1.ClusterStorage{Search: secretsStorageConfig},
			"",
			false,
		)
		secret = &corev1.Secret{
			TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
			ObjectMeta: metav1.ObjectMeta{Name: processSecrets, Namespace: secretsNamespace},
			StringData: map[string]string{secretName: secretValue},
		}
	)

	cluster.Spec.Secrets = &v1.SecretsSpec{
		Store: v1.SecretStoreSpec{
			File: &v1.FileSecretStoreSpec{SecretRefs: []v1.LocalSecretRef{{Name: processSecrets}}},
		},
	}

	BeforeAll(func() {
		minor := camundaversion.Minor(os.Getenv(envCamundaMinor))
		if !slices.Contains(camundaconfig.DeclaredFor(minor), camundaconfig.KeySecretsFilePath) {
			Skip("Camunda " + string(minor) + " has no file secret store")
		}

		By("creating the test namespace and the Secret of the file store")
		_, err := utils.Kubectl("create", "ns", secretsNamespace)
		Expect(err).NotTo(HaveOccurred())
		Expect(apply(secret)).To(Succeed())

		By("creating the class and its settings")
		Expect(apply(settings)).To(Succeed())
		Expect(apply(class)).To(Succeed())

		By("creating the SearchServer and waiting for Ready Healthy")
		Expect(apply(server)).To(Succeed())
		Eventually(func(g Gomega) {
			expectReady(g, searchServerResource, esName, secretsNamespace, v1.ReasonHealthy)
			expectReady(g, searchResource, secretsStorageConfig, secretsNamespace, v1.ReasonHealthy)
		}, esReadyTimeout, 5*time.Second).Should(Succeed())

		By("creating the platform config")
		Expect(apply(basicPlatform(secretsPlatform))).To(Succeed())
	})

	AfterAll(func() {
		By("removing the cluster, the server, the platform config, the test namespace, the class, and its settings")
		_, _ = utils.Kubectl("delete", ccResource, ccName, "-n", secretsNamespace, "--ignore-not-found", "--wait=false")
		_, _ = utils.Kubectl(
			"delete", searchServerResource, esName, "-n", secretsNamespace, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", ccPlatformResource, secretsPlatform, "--ignore-not-found")
		_, _ = utils.Kubectl("delete", "ns", secretsNamespace, "--ignore-not-found", "--wait=false")
		// The class keeps its finalizer while a server names it.
		_, _ = utils.Kubectl(
			"delete", searchServerClassResource, secretsSearchClass, "--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", eckSettingsResource, secretsSearchClass, "--ignore-not-found", "--wait=false")
	})

	AfterEach(func() {
		dumpDiagnostics(secretsNamespace)
	})

	It("reaches Ready Healthy with the file store", func() {
		By("creating the CamundaCluster")
		Expect(apply(cluster)).To(Succeed())

		By("waiting for Ready Healthy")
		Eventually(func(g Gomega) {
			expectReconciledReady(g, ccResource, ccName, secretsNamespace)
		}, ccReadyTimeout, 5*time.Second).Should(Succeed())
	})

	It("hands the value of the secret to the worker of the job", func() {
		By("deploying the process and starting an instance")
		deployProcess(cluster, secretProcessFile, secretProcessID)
		key := startInstanceOf(cluster, secretProcessID)

		By("activating the job and reading the secret from its variables")
		Eventually(func(g Gomega) {
			job := activateJob(g, cluster, secretJobType)
			g.Expect(job.ProcessInstanceKey).To(Equal(key))
			g.Expect(job.Variables).To(HaveKeyWithValue(secretName, secretValue))
		}, ccAPITimeout).Should(Succeed())
	})
})
