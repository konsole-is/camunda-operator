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
	"slices"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/test/utils"
)

// hubClusterEnvPrefix starts the environment entries of the first cluster in
// the cluster list of Hub.
const hubClusterEnvPrefix = "CAMUNDA_HUB_CLUSTERS_0_"

// expectHubFirstStart waits until Hub of mc serves, and asserts that it first
// ran on the database at address as one migration pod, by the rules of
// hubMigrationProblems and by the ReplicaSet that the pod leaves. It then
// asserts that Hub serves through its Service, with its probes and its
// websockets pods, and that status.hub lists the database as migrated.
func expectHubFirstStart(mc *v1.CamundaManagementCluster, address string) {
	var migrating int
	var problems []string
	ready := map[string]bool{}
	Eventually(func(g Gomega) {
		found, seen := hubMigrationProblems(g, mc, ready)
		problems = append(problems, found...)
		if seen {
			migrating++
		}
		expectCondition(g, mcResource, mc.Name, mc.Namespace, v1.ConditionHubReady, v1.ReasonHealthy)
	}, mcReadyTimeout, 2*time.Second).Should(Succeed())

	Expect(problems).To(BeEmpty(), "Hub did not start through one migration pod")
	// The migration pod fails its first readiness probe and waits ten
	// seconds for the next, so a read every few seconds finds it not ready.
	Expect(migrating).To(BeNumerically(">", 0), "no sample found the migration pod before it was ready")

	By("keeping the ReplicaSet of the migration pod in the history of Hub")
	var sets appsv1.ReplicaSetList
	Expect(utils.List(
		"replicasets", mc.Namespace, podSelector(components.HubRestapiPodLabels(mc)), &sets,
	)).To(Succeed())
	var migrationSets int
	for _, set := range sets.Items {
		template := set.Spec.Template
		if template.Labels[components.HubMigrationLabel] != "true" {
			continue
		}
		migrationSets++
		Expect(migrationPodProblems(set.Name, template.Labels, template.Spec)).To(BeEmpty())
		Expect(set.Annotations).To(HaveKeyWithValue("deployment.kubernetes.io/desired-replicas", "1"))
	}
	Expect(migrationSets).To(BeNumerically(">", 0), "no ReplicaSet of the restapi Deployment ran the migration")

	By("serving Hub through its Service, with its probes and its websockets pods")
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
	Eventually(func(g Gomega) {
		pods := listPods(g, mc.Namespace, components.HubRestapiPodLabels(mc))
		selector, endpoints := hubServiceEndpoints(g, mc)
		var serving int
		for _, pod := range pods {
			if pod.DeletionTimestamp != nil || !podIsReady(pod) {
				continue
			}
			serving++
			g.Expect(selector.Matches(k8slabels.Set(pod.Labels))).To(
				BeTrue(), "the Service does not select %s", pod.Name,
			)
			g.Expect(endpoints).To(HaveKeyWithValue(pod.Name, true), "the Service does not route to %s", pod.Name)
		}
		g.Expect(serving).To(BeNumerically(">", 0), "no restapi pod of Hub is ready")
	}, 2*time.Minute, 5*time.Second).Should(Succeed())

	By("listing the database as migrated")
	plane := managementPlane(Default, mc.Name)
	Expect(plane.Status.Hub).NotTo(BeNil(), "the plane records no status.hub")
	Expect(plane.Status.Hub.Migration).To(Equal(v1.HubMigrationCompleted))
	Expect(plane.Status.Hub.MigratedDatabases).To(ContainElement(address))
}

// hubMigrationProblems reads the Hub pods of mc once and lists the rules of a
// first start that they break: a migration pod has no liveness or startup
// probe, no cluster list, and no place in the Service or its endpoints, and
// while a migration pod is not ready, no other restapi pod and no websockets
// pod runs, of the pods that can run and do not stop. It reports true when it
// found such a migration pod, and ready collects the ones found ready.
//
// The plane starts the other pods only after it read the migration pod as
// ready, so the websockets pods are read first and the restapi pods in one
// list. A ready pod turns not ready only after three failed probes, ten
// seconds apart, so a caller that reads every few seconds records it in ready
// first.
func hubMigrationProblems(
	g Gomega,
	mc *v1.CamundaManagementCluster,
	ready map[string]bool,
) ([]string, bool) {
	var websockets []corev1.Pod
	exists, err := utils.Exists("deployment", components.HubWebsocketsName(mc), mc.Namespace)
	g.Expect(err).NotTo(HaveOccurred())
	if exists {
		var deployment appsv1.Deployment
		g.Expect(utils.Get("deployment", components.HubWebsocketsName(mc), mc.Namespace, &deployment)).To(Succeed())
		websockets = listPods(g, mc.Namespace, deployment.Spec.Selector.MatchLabels)
	}
	restapi := listPods(g, mc.Namespace, components.HubRestapiPodLabels(mc))
	selector, endpoints := hubServiceEndpoints(g, mc)

	var problems []string
	waiting := false
	for _, pod := range restapi {
		if pod.Labels[components.HubMigrationLabel] != "true" {
			continue
		}
		problems = append(problems, migrationPodProblems(pod.Name, pod.Labels, pod.Spec)...)
		if selector != nil && selector.Matches(k8slabels.Set(pod.Labels)) {
			problems = append(problems, "the Service of Hub selects the migration pod "+pod.Name)
		}
		if _, ok := endpoints[pod.Name]; ok {
			problems = append(problems, "the Service of Hub routes to the migration pod "+pod.Name)
		}
		if podIsReady(pod) {
			ready[pod.Name] = true
		}
		waiting = waiting || (podCanRun(pod) && pod.DeletionTimestamp == nil && !ready[pod.Name])
	}
	if !waiting {
		return problems, false
	}

	if running := countPods(restapi, false); running > 1 {
		problems = append(problems, fmt.Sprintf(
			"%d restapi pods run beside a migration pod that is not ready", running,
		))
	}
	if running := countPods(websockets, false); running > 0 {
		problems = append(problems, fmt.Sprintf(
			"%d websockets pods run while the migration pod is not ready", running,
		))
	}

	return problems, true
}

// migrationPodProblems lists how the pod name, with labels and spec, departs
// from the migration pod of Hub.
func migrationPodProblems(name string, labels map[string]string, spec corev1.PodSpec) []string {
	var problems []string
	if labels[components.HubServingLabel] != "false" {
		problems = append(problems, name+" does not carry the label that keeps it out of the Service")
	}
	for _, container := range spec.Containers {
		if container.LivenessProbe != nil || container.StartupProbe != nil {
			problems = append(problems, name+": container "+container.Name+" has a liveness or a startup probe")
		}
		if slices.ContainsFunc(container.Env, func(env corev1.EnvVar) bool {
			return strings.HasPrefix(env.Name, "CAMUNDA_HUB_CLUSTERS_")
		}) {
			problems = append(problems, name+": container "+container.Name+" carries the cluster list")
		}
	}

	return problems
}

// hubServiceEndpoints reads the restapi Service of Hub. It returns the
// selector of the Service, nil while the Service does not exist, and the pods
// that its EndpointSlices name, with the readiness of each.
func hubServiceEndpoints(g Gomega, mc *v1.CamundaManagementCluster) (k8slabels.Selector, map[string]bool) {
	name := components.HubRestapiName(mc)
	exists, err := utils.Exists("service", name, mc.Namespace)
	g.Expect(err).NotTo(HaveOccurred())
	if !exists {
		return nil, nil
	}

	var service corev1.Service
	g.Expect(utils.Get("service", name, mc.Namespace, &service)).To(Succeed())

	var endpointSlices discoveryv1.EndpointSliceList
	g.Expect(utils.List(
		"endpointslices", mc.Namespace, discoveryv1.LabelServiceName+"="+name, &endpointSlices,
	)).To(Succeed())
	endpoints := map[string]bool{}
	for _, slice := range endpointSlices.Items {
		for _, endpoint := range slice.Endpoints {
			if endpoint.TargetRef != nil && endpoint.TargetRef.Kind == "Pod" {
				endpoints[endpoint.TargetRef.Name] = endpoint.Conditions.Ready != nil && *endpoint.Conditions.Ready
			}
		}
	}

	return k8slabels.SelectorFromSet(service.Spec.Selector), endpoints
}

// listPods returns the pods of namespace that carry labels.
func listPods(g Gomega, namespace string, labels map[string]string) []corev1.Pod {
	var pods corev1.PodList
	g.Expect(utils.List("pods", namespace, podSelector(labels), &pods)).To(Succeed())

	return pods.Items
}

// podCanRun reports whether a process of pod can still run. The plane counts
// a pod as a writer by the same rule: a pod that Succeeded or Failed, such as
// an evicted one, runs nothing, and a pod that stops runs until it is gone.
func podCanRun(pod corev1.Pod) bool {
	return pod.Status.Phase != corev1.PodSucceeded && pod.Status.Phase != corev1.PodFailed
}

// countPods counts the pods that can run, stopping ones only withStopping.
func countPods(pods []corev1.Pod, withStopping bool) int {
	var count int
	for _, pod := range pods {
		if podCanRun(pod) && (withStopping || pod.DeletionTimestamp == nil) {
			count++
		}
	}

	return count
}

// podIsReady reports the Ready condition of pod.
func podIsReady(pod corev1.Pod) bool {
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady {
			return condition.Status == corev1.ConditionTrue
		}
	}

	return false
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

	}, 5*time.Minute, 5*time.Second).Should(Succeed())

	expectHubServesClusterList(mc, cluster)

	By("leaving the cluster without a ping setting")
	Consistently(func(g Gomega) {
		var attached v1.CamundaCluster
		g.Expect(utils.Get(ccResource, cluster.Name, cluster.Namespace, &attached)).To(Succeed())
		for _, env := range attached.Spec.ExtraEnv {
			g.Expect(env.Name).NotTo(MatchRegexp(`^CAMUNDA_[A-Z]+_PING_`))
		}
	}, 30*time.Second, 5*time.Second).Should(Succeed())
}

// expectHubServesClusterList waits until Hub of mc serves from restapi pods
// that started with cluster in their cluster list, and then asserts HubReady
// Healthy. A new list rolls the restapi pods, and HubReady can still read
// Healthy from before the roll, so the wait reads the rollout and the pods
// first.
func expectHubServesClusterList(mc *v1.CamundaManagementCluster, cluster *v1.CamundaCluster) {
	By("serving Hub from pods that started with the cluster list")
	Eventually(func(g Gomega) {
		var attached v1.CamundaCluster
		g.Expect(utils.Get(ccResource, cluster.Name, cluster.Namespace, &attached)).To(Succeed())

		var restapi appsv1.Deployment
		g.Expect(utils.Get("deployment", components.HubRestapiName(mc), mc.Namespace, &restapi)).To(Succeed())
		g.Expect(restapi.Status.ObservedGeneration).To(Equal(restapi.Generation), "the rollout is not observed yet")
		g.Expect(restapi.Spec.Replicas).NotTo(BeNil())
		replicas := *restapi.Spec.Replicas
		g.Expect(restapi.Status.UpdatedReplicas).To(Equal(replicas), "the rollout has not replaced every pod")
		g.Expect(restapi.Status.ReadyReplicas).To(Equal(replicas))
		g.Expect(restapi.Status.Replicas).To(Equal(replicas), "a pod of an earlier template is left")

		var listed int
		for _, pod := range listPods(g, mc.Namespace, components.HubRestapiPodLabels(mc)) {
			if pod.DeletionTimestamp != nil || !podCanRun(pod) {
				continue
			}
			g.Expect(pod.Spec.Containers).To(HaveLen(1))
			g.Expect(envByName(pod.Spec.Containers[0].Env)).To(
				HaveKeyWithValue(hubClusterEnvPrefix+"ID", string(attached.UID)),
				"pod %s started without the cluster list", pod.Name,
			)
			if podIsReady(pod) {
				listed++
			}
		}
		g.Expect(listed).To(BeNumerically(">", 0), "no pod with the cluster list is ready")

		expectCondition(g, mcResource, mc.Name, mc.Namespace, v1.ConditionHubReady, v1.ReasonHealthy)
	}, 5*time.Minute, 5*time.Second).Should(Succeed())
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
