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
	appsv1 "k8s.io/api/apps/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/test/utils"
)

// hubClusterEnvPrefix starts the environment entries of the first cluster in
// the cluster list of Hub.
const hubClusterEnvPrefix = "CAMUNDA_HUB_CLUSTERS_0_"

// expectHubFirstStart waits until Hub of mc serves, and asserts that Hub first
// ran on the database at address as one migration pod: one restapi pod that
// no Service selects, without a liveness or a startup probe and without a
// cluster list, while no websockets pod ran. It then asserts that Hub serves
// with its probes and its websockets pods, and that status.hub lists the
// database as migrated.
func expectHubFirstStart(mc *v1.CamundaManagementCluster, address string) {
	var migrating int
	var problems []string
	Eventually(func(g Gomega) {
		if found, ok := hubMigrationProblems(mc); ok {
			migrating++
			problems = append(problems, found...)
		}
		expectCondition(g, mcResource, mc.Name, mc.Namespace, v1.ConditionHubReady, v1.ReasonHealthy)
	}, mcReadyTimeout, 2*time.Second).Should(Succeed())

	Expect(migrating).To(BeNumerically(">", 0), "no sample found the Hub migration pod")
	Expect(problems).To(BeEmpty(), "the Hub migration pod ran in another shape")

	By("keeping the ReplicaSet of the migration pod in the history of Hub")
	var sets appsv1.ReplicaSetList
	Expect(utils.List(
		"replicasets", mc.Namespace, podSelector(components.HubRestapiPodLabels(mc)), &sets,
	)).To(Succeed())
	Expect(sets.Items).To(ContainElement(HaveField(
		"Spec.Template.Labels", HaveKeyWithValue(components.HubMigrationLabel, "true"),
	)))

	By("serving Hub with its probes and its websockets pods")
	var restapi, websockets appsv1.Deployment
	Expect(utils.Get("deployment", components.HubRestapiName(mc), mc.Namespace, &restapi)).To(Succeed())
	Expect(utils.Get("deployment", components.HubWebsocketsName(mc), mc.Namespace, &websockets)).To(Succeed())
	Expect(restapi.Spec.Template.Labels).To(HaveKeyWithValue(components.HubServingLabel, "true"))
	Expect(restapi.Spec.Template.Labels).NotTo(HaveKey(components.HubMigrationLabel))
	Expect(restapi.Spec.Template.Spec.Containers).To(HaveLen(1))
	Expect(restapi.Spec.Template.Spec.Containers[0].LivenessProbe).NotTo(BeNil())
	Expect(restapi.Spec.Template.Spec.Containers[0].StartupProbe).NotTo(BeNil())
	Expect(websockets.Spec.Replicas).To(HaveValue(BeNumerically(">", 0)))
	Expect(websockets.Status.ReadyReplicas).To(Equal(*websockets.Spec.Replicas))

	By("listing the database as migrated")
	plane := managementPlane(Default, mc.Name)
	Expect(plane.Status.Hub).NotTo(BeNil(), "the plane records no status.hub")
	Expect(plane.Status.Hub.Migration).To(Equal(v1.HubMigrationCompleted))
	Expect(plane.Status.Hub.MigratedDatabases).To(ContainElement(address))
}

// hubMigrationProblems reads the Hub Deployments of mc. It reports false
// unless the restapi Deployment renders the migration pod, and otherwise
// lists how the two Deployments depart from that pod.
//
// It reads the websockets Deployment first, and it judges only a migration
// pod that is not ready yet. The plane starts the websockets pods only after
// the migration pod is ready, so the earlier read is one from before that.
func hubMigrationProblems(mc *v1.CamundaManagementCluster) ([]string, bool) {
	var websockets, restapi appsv1.Deployment
	websocketsErr := utils.Get("deployment", components.HubWebsocketsName(mc), mc.Namespace, &websockets)
	if err := utils.Get("deployment", components.HubRestapiName(mc), mc.Namespace, &restapi); err != nil {
		return nil, false
	}

	template := restapi.Spec.Template
	if template.Labels[components.HubMigrationLabel] != "true" || restapi.Status.ReadyReplicas > 0 {
		return nil, false
	}

	var problems []string
	if replicas := restapi.Spec.Replicas; replicas == nil || *replicas != 1 {
		problems = append(problems, "the restapi Deployment does not run exactly one pod")
	}
	if template.Labels[components.HubServingLabel] != "false" {
		problems = append(problems, "the Service of Hub selects the migration pod")
	}
	for _, container := range template.Spec.Containers {
		if container.LivenessProbe != nil || container.StartupProbe != nil {
			problems = append(problems, "container "+container.Name+" has a liveness or a startup probe")
		}
		for _, env := range container.Env {
			if strings.HasPrefix(env.Name, "CAMUNDA_HUB_CLUSTERS_") {
				problems = append(problems, "container "+container.Name+" carries the cluster list")

				break
			}
		}
	}
	// A websockets Deployment that is not there yet runs no pod either.
	if websocketsErr == nil && (websockets.Spec.Replicas == nil || *websockets.Spec.Replicas != 0) {
		problems = append(problems, "the websockets Deployment runs pods")
	}

	return problems, true
}

// expectClusterListedInHub asserts that Hub of mc lists the OIDC cluster as
// its first cluster, at the version and the REST address that the cluster
// publishes, and that the cluster carries no ping setting. Hub learns of its
// clusters from that list.
func expectClusterListedInHub(mc *v1.CamundaManagementCluster, cluster *v1.CamundaCluster) {
	By("listing the cluster in the Hub restapi environment")
	Eventually(func(g Gomega) {
		var attached v1.CamundaCluster
		g.Expect(utils.Get(ccResource, cluster.Name, cluster.Namespace, &attached)).To(Succeed())
		g.Expect(attached.Status.Gateway).NotTo(BeNil(), "the cluster publishes no gateway endpoints")

		env, err := deploymentEnv(components.HubRestapiName(mc), mc.Namespace)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(env).To(HaveKeyWithValue(hubClusterEnvPrefix+"ID", string(attached.UID)))
		g.Expect(env).To(HaveKeyWithValue(hubClusterEnvPrefix+"NAME", attached.Namespace+"/"+attached.Name))
		g.Expect(env).To(HaveKeyWithValue(hubClusterEnvPrefix+"VERSION", os.Getenv(envCamundaVersion)))
		g.Expect(env).To(HaveKeyWithValue(hubClusterEnvPrefix+"AUTHENTICATION", "BEARER_TOKEN"))
		g.Expect(env).To(HaveKeyWithValue(hubClusterEnvPrefix+"COMPONENTS_0_TYPE", "orchestration"))
		g.Expect(env).To(HaveKeyWithValue(
			hubClusterEnvPrefix+"COMPONENTS_0_URLS_REST", attached.Status.Gateway.RESTEndpoint,
		))

		// A new list rolls the restapi pods, and Hub serves again after it.
		expectCondition(g, mcResource, mc.Name, mc.Namespace, v1.ConditionHubReady, v1.ReasonHealthy)
	}, 5*time.Minute, 5*time.Second).Should(Succeed())

	By("leaving the cluster without a ping setting")
	Consistently(func(g Gomega) {
		var attached v1.CamundaCluster
		g.Expect(utils.Get(ccResource, cluster.Name, cluster.Namespace, &attached)).To(Succeed())
		for _, env := range attached.Spec.ExtraEnv {
			g.Expect(env.Name).NotTo(MatchRegexp(`^CAMUNDA_[A-Z]+_PING_`))
		}
	}, 30*time.Second, 5*time.Second).Should(Succeed())
}

// managementDatabaseAddress is the address that the plane records for the
// database databaseName on the PostgreSQL server of testdata/postgres.yaml in
// namespace, in the form of status.hub.
func managementDatabaseAddress(namespace, databaseName string) string {
	return postgresService + "." + namespace + ".svc:5432/" + databaseName
}

// podSelector returns the label selector of the pods that carry labels.
func podSelector(labels map[string]string) string {
	return k8slabels.SelectorFromSet(labels).String()
}
