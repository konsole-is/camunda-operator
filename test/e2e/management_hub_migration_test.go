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
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/test/utils"
)

// The fixtures of the move from Web Modeler to Hub: a management plane in the
// externalKeycloak mode, on a realm of its own of the Keycloak that the
// keycloak flow runs, which starts with Web Modeler and moves to Hub.
const (
	mcMoveName  = "camunda-management-move"
	mcMoveRealm = "e2e-hub-move"
	mcMoveAdmin = "move-admin"

	// The two databases of the plane. Web Modeler runs on mcMoveModelingDB,
	// and Hub takes it over.
	mcMoveIdentityDB     = "management-move-identity-db"
	mcMoveModelingDB     = "management-move-modeling-db"
	mcMoveModelingDBName = "move_modeling"

	// The client that calls the API of Web Modeler and of Hub. The move
	// registers it in the realm, with the permissions of the API as client
	// roles of mcModelingAPIAudience. Its secret is in mcMoveAPISecretName.
	mcMoveAPIClientID     = "e2e-modeling-api"
	mcMoveAPIClientSecret = "e2e-modeling-api-secret"
	mcMoveAPISecretName   = "e2e-modeling-api-client"
	// mcModelingAPIAudience is the audience of the API of Web Modeler and of
	// Hub in the realms of Management Identity. A permission on that API is
	// a client role of the client with this id.
	mcModelingAPIAudience = "web-modeler-public-api"

	// mcMoveProjectName is the project that the move creates in Web Modeler
	// and reads back from Hub, where it is a workspace with the same key.
	mcMoveProjectName = "e2e-hub-move"

	// mcMoveQuiesceTimeout covers the stop of Web Modeler after the change
	// to Hub.
	mcMoveQuiesceTimeout = 5 * time.Minute
)

// itMovesAPlaneFromWebModelerToHub registers the move of a management plane
// from Web Modeler to Hub, with a project of Web Modeler, on the Keycloak that
// keycloak runs. The plane starts on the minor before the one of the run, with
// the versions of its matrix entry, so a run whose minor follows the last
// minor with Web Modeler runs the move.
func itMovesAPlaneFromWebModelerToHub(keycloak *v1.CamundaManagementCluster) {
	It("moves a plane from Web Modeler to Hub after a confirmed backup and keeps its projects", func() {
		from, ok := previousMinor(camundaversion.Minor(os.Getenv(envCamundaMinor)))
		facts, _ := camundaversion.FactsFor(from)
		if !runsHub() || !ok || facts.Management != camundaversion.ConsoleAndWebModeler {
			Skip("the move starts on a minor with Web Modeler and ends on one with Hub")
		}

		start, err := matrixEnv(from)
		Expect(err).NotTo(HaveOccurred())
		mc := movePlane(keycloak, start)
		address := managementDatabaseAddress(mcKeycloakNamespace, mcMoveModelingDBName)

		By("creating the databases of Management Identity and Web Modeler")
		for _, database := range []*v1.Database{
			managementDatabase(mcMoveIdentityDB, mcKeycloakServer, mcKeycloakNamespace, "move_identity"),
			managementDatabase(mcMoveModelingDB, mcKeycloakServer, mcKeycloakNamespace, mcMoveModelingDBName),
		} {
			Expect(apply(database)).To(Succeed())
		}
		Eventually(func(g Gomega) {
			for _, name := range []string{mcMoveIdentityDB, mcMoveModelingDB} {
				expectReady(g, dbResource, name, mcKeycloakNamespace, v1.ReasonHealthy)
				expectReady(g, dbConfigResource, name, mcKeycloakNamespace, v1.ReasonHealthy)
			}
		}, 5*time.Minute, 5*time.Second).Should(Succeed())

		By("starting the plane with Management Identity, Console, and Web Modeler of the earlier minor")
		Expect(apply(mc)).To(Succeed())
		Eventually(func(g Gomega) {
			for _, condition := range []string{
				v1.ConditionIdentityReady,
				v1.ConditionConsoleReady,
				v1.ConditionWebModelerReady,
			} {
				expectCondition(g, mcResource, mcMoveName, mcKeycloakNamespace, condition, v1.ReasonHealthy)
			}
			expectReady(g, mcResource, mcMoveName, mcKeycloakNamespace, v1.ReasonHealthy)
		}, mcReadyTimeout, 10*time.Second).Should(Succeed())

		By("registering a client of the Web Modeler API in the realm")
		Expect(apply(moveAPIClientSecret())).To(Succeed())
		out, err := registerModelingAPIClient(keycloak)
		Expect(err).NotTo(HaveOccurred(), out)

		By("creating a project through the Web Modeler API")
		var projectKey string
		Eventually(func(g Gomega) {
			resp, err := utils.CamundaREST(utils.CamundaRequest{
				Namespace: mcKeycloakNamespace,
				Name:      "web-modeler-project",
				Method:    http.MethodPost,
				URL:       webModelerRestapiURL(mc) + "/api/v1/projects",
				Auth:      moveAPIAuth(keycloak),
				Args: []string{
					"-H", "Content-Type: application/json",
					"-d", `{"name":"` + mcMoveProjectName + `"}`,
				},
				Timeout: podTimeout,
			})
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(resp.Status).To(BeElementOf(http.StatusOK, http.StatusCreated), resp.Body)

			var project struct {
				ID       string `json:"id"`
				Metadata struct {
					ID string `json:"id"`
				} `json:"metadata"`
			}
			g.Expect(json.Unmarshal([]byte(resp.Body), &project)).To(Succeed(), resp.Body)
			projectKey = cmp.Or(project.ID, project.Metadata.ID)
			g.Expect(projectKey).NotTo(BeEmpty(), resp.Body)
		}, 3*time.Minute, 10*time.Second).Should(Succeed())

		// The plane counts a Web Modeler ReplicaSet as a process that can
		// still write to the database, so a ReplicaSet that the test holds
		// keeps the plane waiting for as long as the test needs.
		By("holding the ReplicaSets of Web Modeler with a finalizer of the test")
		DeferCleanup(releaseWebModeler, mc)
		held := holdWebModeler(mc)

		By("moving the plane to Management Identity 8.10 and Hub on the database of Web Modeler")
		patch, err := json.Marshal(map[string]any{"spec": map[string]any{
			"identity":   map[string]any{"version": os.Getenv(envIdentityVersion)},
			"console":    nil,
			"webModeler": nil,
			"hub":        hubSpec(mc, mcMoveModelingDB),
		}})
		Expect(err).NotTo(HaveOccurred())
		_, err = utils.Kubectl(
			"patch", mcResource, mcMoveName, "-n", mcKeycloakNamespace, "--type=merge", "-p", string(patch),
		)
		Expect(err).NotTo(HaveOccurred())

		// Every sample reads the condition before the pods. A pod that
		// the later read finds was there when the plane wrote the
		// condition, because no Web Modeler pod starts again.
		By("waiting for the held Web Modeler, with no Hub pod")
		var samples []moveSample
		Eventually(func(g Gomega) {
			sample := readMoveSample(g, mc)
			samples = append(samples, sample)
			g.Expect(sample.reason).To(Equal(string(component.PrerequisiteNotMet)), sample.message)
			for _, name := range held {
				g.Expect(sample.message).To(ContainSubstring("ReplicaSet "+name), sample.message)
			}
		}, mcMoveQuiesceTimeout, 2*time.Second).Should(Succeed())
		Consistently(func(g Gomega) {
			sample := readMoveSample(g, mc)
			samples = append(samples, sample)
			g.Expect(sample.reason).To(Equal(string(component.PrerequisiteNotMet)), sample.message)
			g.Expect(sample.hubPods).To(BeZero(), "a Hub pod runs while Web Modeler is left")
		}, 20*time.Second, 5*time.Second).Should(Succeed())

		By("releasing Web Modeler and waiting for the backup, with no Hub pod")
		releaseWebModeler(mc)
		Eventually(func(g Gomega) {
			sample := readMoveSample(g, mc)
			samples = append(samples, sample)
			g.Expect(sample.reason).To(Equal(v1.ReasonAwaitingBackup), sample.message)
		}, mcMoveQuiesceTimeout, 2*time.Second).Should(Succeed())
		expectQuiesce(samples)

		By("recording the database of the move and holding Hub until the backup is confirmed")
		moving := managementPlane(Default, mcMoveName)
		Expect(moving.Status.Hub).NotTo(BeNil(), "the plane records no status.hub")
		Expect(moving.Status.Hub.RanWebModeler).To(BeTrue())
		Expect(moving.Status.Hub.Migration).To(Equal(v1.HubMigrationQuiesced))
		Expect(moving.Status.Hub.MigrationDatabaseAddress).To(Equal(address))
		Consistently(func(g Gomega) {
			sample := readMoveSample(g, mc)
			g.Expect(sample.reason).To(Equal(v1.ReasonAwaitingBackup), sample.message)
			g.Expect(sample.hubPods).To(BeZero(), "a Hub pod runs before the backup is confirmed")
		}, 30*time.Second, 5*time.Second).Should(Succeed())

		By("removing the Deployments of Console and Web Modeler")
		Eventually(func(g Gomega) {
			for _, name := range []string{
				components.ConsoleName(mc),
				components.WebModelerRestapiName(mc),
				components.WebModelerWebsocketsName(mc),
			} {
				exists, err := utils.Exists("deployment", name, mcKeycloakNamespace)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(exists).To(BeFalse(), "Deployment %q is still there", name)
			}
		}, 2*time.Minute, 5*time.Second).Should(Succeed())

		By("confirming the backup")
		_, err = utils.Kubectl(
			"annotate", mcResource, mcMoveName, "-n", mcKeycloakNamespace,
			components.HubMigrationBackupAnnotation+"=true",
		)
		Expect(err).NotTo(HaveOccurred())

		By("migrating the database of Web Modeler in one Hub pod, then serving")
		expectHubFirstStart(mc, address)
		Eventually(func(g Gomega) {
			expectReady(g, mcResource, mcMoveName, mcKeycloakNamespace, v1.ReasonHealthy)
		}, mcReadyTimeout, 10*time.Second).Should(Succeed())

		By("removing the annotation once the migration completed")
		Eventually(func(g Gomega) {
			g.Expect(managementPlane(g, mcMoveName).Annotations).NotTo(
				HaveKey(components.HubMigrationBackupAnnotation),
			)
		}, 2*time.Minute, 5*time.Second).Should(Succeed())

		By("reading the project as a workspace through the Hub API")
		Eventually(func(g Gomega) {
			resp, err := utils.CamundaREST(utils.CamundaRequest{
				Namespace: mcKeycloakNamespace,
				Name:      "hub-workspace",
				Method:    http.MethodGet,
				URL:       hubRestapiURL(mc) + "/api/v2/workspaces/" + projectKey,
				Auth:      moveAPIAuth(keycloak),
				Timeout:   podTimeout,
			})
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(resp.Status).To(Equal(http.StatusOK), resp.Body)

			var workspace struct {
				Workspace struct {
					WorkspaceKey string `json:"workspaceKey"`
					Name         string `json:"name"`
				} `json:"workspace"`
			}
			g.Expect(json.Unmarshal([]byte(resp.Body), &workspace)).To(Succeed(), resp.Body)
			g.Expect(workspace.Workspace.WorkspaceKey).To(Equal(projectKey), resp.Body)
			g.Expect(workspace.Workspace.Name).To(Equal(mcMoveProjectName), resp.Body)
		}, 3*time.Minute, 10*time.Second).Should(Succeed())

		// The specs that follow run the orchestration cluster and Optimize of
		// the flow, and the node carries them beside one management plane.
		By("removing the plane")
		_, err = utils.Kubectl("delete", mcResource, mcMoveName, "-n", mcKeycloakNamespace, "--wait=false")
		Expect(err).NotTo(HaveOccurred())
	})
}

// movePlane returns the plane of the move as it starts: Management Identity,
// Console, and Web Modeler at the versions of start, a matrix entry.
func movePlane(keycloak *v1.CamundaManagementCluster, start map[string]string) *v1.CamundaManagementCluster {
	for _, name := range []string{envIdentityVersion, envConsoleVersion, envWebModelerVersion} {
		Expect(start).To(HaveKeyWithValue(name, Not(BeEmpty())), "the matrix entry of the start has no %s", name)
	}

	mc := externalKeycloakPlane(mcMoveName, mcMoveRealm, mcMoveIdentityDB, mcMoveAdmin, keycloak)
	mc.Spec.Identity.Version = start[envIdentityVersion]
	mc.Spec.Console = consoleSpec(mc, start[envConsoleVersion])
	mc.Spec.WebModeler = webModelerSpec(mc, start[envWebModelerVersion], mcMoveModelingDB)

	return mc
}

// moveSample is what one read of the plane of the move finds: the HubReady
// condition, and the Web Modeler and Hub restapi pods that can run. A pod that
// stops counts, because it can still write to the database until it is gone.
type moveSample struct {
	reason, message         string
	webModelerPods, hubPods int
}

// readMoveSample reads one moveSample of mc. It reads the condition before
// the pods.
func readMoveSample(g Gomega, mc *v1.CamundaManagementCluster) moveSample {
	var sample moveSample
	if cond := meta.FindStatusCondition(
		managementPlane(g, mc.Name).Status.Conditions, v1.ConditionHubReady,
	); cond != nil {
		sample.reason, sample.message = cond.Reason, cond.Message
	}

	var webModeler, hub corev1.PodList
	g.Expect(utils.List(
		"pods", mc.Namespace, podSelector(components.WebModelerRestapiPodLabels(mc)), &webModeler,
	)).To(Succeed())
	g.Expect(utils.List(
		"pods", mc.Namespace, podSelector(components.HubRestapiPodLabels(mc)), &hub,
	)).To(Succeed())
	sample.webModelerPods, sample.hubPods = countPods(webModeler.Items, true), countPods(hub.Items, true)

	return sample
}

// expectQuiesce asserts the samples of a plane that went from Web Modeler to
// AwaitingBackup: no Hub pod ran, and the plane neither asked for the backup
// nor reported Hub as migrating or serving while a Web Modeler pod was left.
func expectQuiesce(samples []moveSample) {
	var reasons []string
	for _, sample := range samples {
		line := fmt.Sprintf(
			"%s webModelerPods=%d hubPods=%d", cmp.Or(sample.reason, "-"), sample.webModelerPods, sample.hubPods,
		)
		reasons = append(reasons, line)
	}
	report := strings.Join(reasons, "\n")
	_, _ = fmt.Fprintf(GinkgoWriter, "samples of the move:\n%s\n", report)

	for _, sample := range samples {
		Expect(sample.hubPods).To(BeZero(), "a Hub pod ran before the backup was confirmed:\n%s", report)
		if sample.webModelerPods > 0 {
			Expect(sample.reason).NotTo(
				BeElementOf(v1.ReasonAwaitingBackup, v1.ReasonMigrating, v1.ReasonHealthy),
				"the plane reported %s while Web Modeler ran:\n%s", sample.reason, report,
			)
		}
	}
}

// webModelerHold is the finalizer that holds the Web Modeler ReplicaSets of
// the move.
const webModelerHold = "e2e.camunda.io/hold-web-modeler"

// holdWebModeler puts webModelerHold on every Web Modeler restapi ReplicaSet
// of mc, and returns their names. A held ReplicaSet stays after the plane
// deletes it, and so do its pods.
func holdWebModeler(mc *v1.CamundaManagementCluster) []string {
	var sets appsv1.ReplicaSetList
	Expect(utils.List(
		"replicasets", mc.Namespace, podSelector(components.WebModelerRestapiPodLabels(mc)), &sets,
	)).To(Succeed())
	Expect(sets.Items).NotTo(BeEmpty(), "Web Modeler runs no ReplicaSet")

	names := make([]string, 0, len(sets.Items))
	for _, set := range sets.Items {
		_, err := utils.Kubectl(
			"patch", "replicaset", set.Name, "-n", mc.Namespace, "--type=json",
			"-p", `[{"op":"add","path":"/metadata/finalizers","value":["`+webModelerHold+`"]}]`,
		)
		Expect(err).NotTo(HaveOccurred())
		names = append(names, set.Name)
	}

	return names
}

// releaseWebModeler takes webModelerHold off every Web Modeler restapi
// ReplicaSet of mc and keeps every other finalizer. A ReplicaSet that is gone
// needs nothing. The test pins the resourceVersion of the read, so a
// finalizer that the garbage collector adds in between is not lost.
func releaseWebModeler(mc *v1.CamundaManagementCluster) {
	Eventually(func(g Gomega) {
		var sets appsv1.ReplicaSetList
		g.Expect(utils.List(
			"replicasets", mc.Namespace, podSelector(components.WebModelerRestapiPodLabels(mc)), &sets,
		)).To(Succeed())

		for _, set := range sets.Items {
			if !slices.Contains(set.Finalizers, webModelerHold) {
				continue
			}
			kept := slices.DeleteFunc(slices.Clone(set.Finalizers), func(f string) bool { return f == webModelerHold })
			patch, err := json.Marshal([]map[string]any{
				{"op": "test", "path": "/metadata/resourceVersion", "value": set.ResourceVersion},
				{"op": "replace", "path": "/metadata/finalizers", "value": kept},
			})
			g.Expect(err).NotTo(HaveOccurred())
			_, err = utils.Kubectl(
				"patch", "replicaset", set.Name, "-n", mc.Namespace, "--type=json", "-p", string(patch),
			)
			g.Expect(err).NotTo(HaveOccurred())
		}
	}, time.Minute, 2*time.Second).Should(Succeed())
}

// moveAPIClientSecret returns the Secret that holds the secret of the client
// of the Web Modeler API.
func moveAPIClientSecret() *corev1.Secret {
	return &corev1.Secret{
		TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{Name: mcMoveAPISecretName, Namespace: mcKeycloakNamespace},
		Type:       corev1.SecretTypeOpaque,
		StringData: map[string]string{ccOIDCSecretKey: mcMoveAPIClientSecret},
	}
}

// moveAPIAuth is the client credentials grant of the client of the Web
// Modeler API, on the realm of the move. Hub takes the same tokens.
func moveAPIAuth(keycloak *v1.CamundaManagementCluster) utils.ClientCredentials {
	return utils.ClientCredentials{
		TokenURL:  keycloakServiceURL(keycloak) + "/realms/" + mcMoveRealm + "/protocol/openid-connect/token",
		ClientID:  mcMoveAPIClientID,
		Audience:  mcModelingAPIAudience,
		Secret:    mcMoveAPISecretName,
		SecretKey: ccOIDCSecretKey,
	}
}

// registerModelingAPIClient registers the client of the Web Modeler API in
// the realm of the move, through the Keycloak admin API, and grants its
// service account every permission of that API. It returns the output of the
// script.
func registerModelingAPIClient(keycloak *v1.CamundaManagementCluster) (string, error) {
	adminSecret := components.KeycloakInitialAdminSecretName(keycloak)

	return utils.RunPod(&corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "keycloak-modeling-api-" + utilrand.String(5),
			Namespace: keycloak.Namespace,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{
				Name:    "curl",
				Image:   utils.CurlImage,
				Command: []string{"sh"},
				Args:    []string{"-ec", registerModelingAPIClientScript},
				Env: []corev1.EnvVar{
					{Name: "KC_URL", Value: keycloakServiceURL(keycloak)},
					{Name: "KC_REALM", Value: mcMoveRealm},
					{Name: "KC_CLIENT", Value: modelingAPIClientRepresentation()},
					{Name: "KC_CLIENT_ID", Value: mcMoveAPIClientID},
					{Name: "KC_API_CLIENT_ID", Value: mcModelingAPIAudience},
					utils.SecretEnv("KC_USER", adminSecret, components.KeycloakAdminUsernameKey),
					utils.SecretEnv("KC_PASSWORD", adminSecret, components.KeycloakAdminPasswordKey),
				},
			}},
		},
	}, podTimeout)
}

// modelingAPIClientRepresentation is the client of the Web Modeler API, in the
// shape the admin API takes.
//
// Its two protocol mappers put into the access token what Web Modeler and Hub
// read from a machine token of Management Identity: the audience of the API in
// "aud", and the client roles of that API, which are its permissions, under
// "permissions" with the client id of the API as the key.
func modelingAPIClientRepresentation() string {
	return `{
  "clientId": "` + mcMoveAPIClientID + `",
  "enabled": true,
  "protocol": "openid-connect",
  "publicClient": false,
  "clientAuthenticatorType": "client-secret",
  "secret": "` + mcMoveAPIClientSecret + `",
  "standardFlowEnabled": false,
  "directAccessGrantsEnabled": false,
  "serviceAccountsEnabled": true,
  "protocolMappers": [
    {
      "name": "` + mcMoveAPIClientID + `-audience",
      "protocol": "openid-connect",
      "protocolMapper": "oidc-audience-mapper",
      "config": {
        "included.client.audience": "` + mcModelingAPIAudience + `",
        "access.token.claim": "true",
        "id.token.claim": "false"
      }
    },
    {
      "name": "` + mcMoveAPIClientID + `-permissions",
      "protocol": "openid-connect",
      "protocolMapper": "oidc-usermodel-client-role-mapper",
      "config": {
        "usermodel.clientRoleMapping.clientId": "` + mcModelingAPIAudience + `",
        "claim.name": "permissions.${client_id}",
        "jsonType.label": "String",
        "multivalued": "true",
        "access.token.claim": "true",
        "id.token.claim": "false",
        "userinfo.token.claim": "false"
      }
    }
  ]
}`
}

// registerModelingAPIClientScript posts the client KC_CLIENT to KC_REALM, and
// maps every client role of the client KC_API_CLIENT_ID to the service account
// of the client KC_CLIENT_ID. A 409 is a client the realm already holds, and a
// role mapping that exists already is kept, so a repeated run is harmless.
//
// The curl image carries no jq, so the internal ids are cut out with sed. An
// object of the admin API starts with its id.
const registerModelingAPIClientScript = keycloakTokenScript + `KC_BASE="$KC_URL/admin/realms/$KC_REALM"
kc() { curl -sS -f -H "Authorization: Bearer $KC_TOKEN" "$@"; }
KC_CODE=$(printf '%s' "$KC_CLIENT" | curl -sS -o /tmp/response -w '%{http_code}' ` +
	`-H "Authorization: Bearer $KC_TOKEN" -H 'Content-Type: application/json' ` +
	`--data-binary @- "$KC_BASE/clients")
case "$KC_CODE" in
  201|409) ;;
  *) echo "creating client $KC_CLIENT_ID: $KC_CODE" >&2; cat /tmp/response >&2; exit 1 ;;
esac
client_uuid() {
  kc "$KC_BASE/clients?clientId=$1" | tr -d ' ' | sed -n 's/^\[{"id":"\([^"]*\)".*/\1/p'
}
KC_CLIENT_UUID=$(client_uuid "$KC_CLIENT_ID")
KC_API_UUID=$(client_uuid "$KC_API_CLIENT_ID")
if [ -z "$KC_CLIENT_UUID" ] || [ -z "$KC_API_UUID" ]; then
  echo "realm $KC_REALM holds no client $KC_CLIENT_ID or $KC_API_CLIENT_ID" >&2; exit 1
fi
KC_ACCOUNT=$(kc "$KC_BASE/clients/$KC_CLIENT_UUID/service-account-user" | tr -d ' ' | ` +
	`sed -n 's/^{"id":"\([^"]*\)".*/\1/p')
if [ -z "$KC_ACCOUNT" ]; then echo "client $KC_CLIENT_ID has no service account" >&2; exit 1; fi
kc "$KC_BASE/clients/$KC_API_UUID/roles" > /tmp/roles
kc -X POST -H 'Content-Type: application/json' --data-binary @/tmp/roles ` +
	`"$KC_BASE/users/$KC_ACCOUNT/role-mappings/clients/$KC_API_UUID"
cat /tmp/roles`
