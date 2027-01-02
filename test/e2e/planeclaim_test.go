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
	"strconv"
	"strings"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	fleetv1alpha1 "github.com/konsole-is/camunda-operator/api/fleet/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundamanagementcluster"
	"github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/planedatabases"
	"github.com/konsole-is/camunda-operator/test/utils"
)

const (
	// planeClaimNamespace holds the claim, the Keycloak of
	// testdata/keycloak.yaml, and everything that the claim creates.
	planeClaimNamespace = "plane-claim-e2e"
	planeClaimName      = "plane"
	// The cluster-scoped objects of the flow. The Environment gives the
	// platform config and the values of the database server, on the shipped
	// class, so the claim starts without parameters.
	planeClaimEnvironment = "plane-claim-e2e"
	planeClaimPlatform    = "plane-claim-e2e"

	planeClaimResource = "camundamanagementclusterclaims.fleet.camunda.io"

	// planeClaimReadyTimeout covers the PostgreSQL server, whose databases
	// the plane waits for, and then the start of the plane.
	planeClaimReadyTimeout = dsReadyTimeout + mcReadyTimeout
)

var _ = Describe("CamundaManagementClusterClaim", Ordered, Label(utils.LabelPlaneClaim), func() {
	BeforeAll(func() {
		By("creating the namespace of the claim in the Environment")
		Expect(apply(&corev1.Namespace{
			TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Namespace"},
			ObjectMeta: metav1.ObjectMeta{
				Name:   planeClaimNamespace,
				Labels: map[string]string{fleetv1alpha1.LabelEnvironment: planeClaimEnvironment},
			},
		})).To(Succeed())

		By("deploying Keycloak with the e2e realm")
		_, err := utils.Kubectl("apply", "-n", planeClaimNamespace, "-f", "test/e2e/testdata/keycloak.yaml")
		Expect(err).NotTo(HaveOccurred())
		_, err = utils.Kubectl(
			"rollout", "status", "deployment/keycloak", "-n", planeClaimNamespace, "--timeout", "6m",
		)
		Expect(err).NotTo(HaveOccurred())

		if runsHub() {
			By("deploying the SMTP sink of Hub")
			_, err = utils.Kubectl("apply", "-n", planeClaimNamespace, "-f", "test/e2e/testdata/smtp.yaml")
			Expect(err).NotTo(HaveOccurred())
			_, err = utils.Kubectl(
				"rollout", "status", "deployment/smtp", "-n", planeClaimNamespace, "--timeout", "5m",
			)
			Expect(err).NotTo(HaveOccurred())
		}

		By("creating the client secret and the platform config")
		Expect(apply(oidcManagementClientSecret())).To(Succeed())
		Expect(apply(oidcManagementPlatformConfig(planeClaimPlatform, planeClaimNamespace))).To(Succeed())

		By("creating the Environment and waiting until it finds every object it names")
		release := &v1.CamundaManagementRelease{
			TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaManagementRelease"},
			ObjectMeta: metav1.ObjectMeta{Name: planeClaimEnvironment},
			Spec: v1.CamundaManagementReleaseSpec{
				Identity:       v1.ManagementAppRelease{Version: os.Getenv(envIdentityVersion)},
				DatabaseServer: &v1.ManagementDatabaseRelease{Version: os.Getenv(envPostgresVersion)},
			},
		}
		if runsHub() {
			release.Spec.Hub = &v1.ManagementWebRelease{Version: os.Getenv(envHubVersion)}
		}
		Expect(apply(release)).To(Succeed())
		Expect(apply(planeClaimEnvironmentObject())).To(Succeed())
		Eventually(func(g Gomega) {
			expectReady(g, environmentResource, planeClaimEnvironment, "", v1.ReasonHealthy)
		}, 2*time.Minute, 5*time.Second).Should(Succeed())
	})

	AfterAll(func() {
		By("removing the claim, the cluster-scoped objects, and the namespace")
		_, _ = utils.Kubectl(
			"delete", planeClaimResource, planeClaimName, "-n", planeClaimNamespace,
			"--ignore-not-found", "--wait=false",
		)
		_, _ = utils.Kubectl("delete", environmentResource, planeClaimEnvironment, "--ignore-not-found")
		_, _ = utils.Kubectl(
			"delete",
			"camundamanagementreleases.core.camunda.io",
			planeClaimEnvironment,
			"--ignore-not-found",
		)
		_, _ = utils.Kubectl("delete", ccPlatformResource, planeClaimPlatform, "--ignore-not-found")
		_, _ = utils.Kubectl(
			"delete", "secret", mcOIDCClientSecretName, "-n", namespace, "--ignore-not-found",
		)
		_, _ = utils.Kubectl("delete", "ns", planeClaimNamespace, "--ignore-not-found", "--wait=false")
	})

	AfterEach(func() {
		dumpDiagnostics(planeClaimNamespace)
	})

	It("runs a management plane on the built-in database server with no access from outside", func() {
		By("creating the claim")
		Expect(apply(planeClaimObject())).To(Succeed())

		By("waiting for the database server, the plane, and the claim to report Healthy")
		server := planeClaimName + pluginstartup.BackingSuffixManagementDatabaseServer
		Eventually(func(g Gomega) {
			expectReady(g, dsResource, server, planeClaimNamespace, v1.ReasonHealthy)
			expectReady(g, mcResource, planeClaimName, planeClaimNamespace, v1.ReasonHealthy)
			expectReady(g, planeClaimResource, planeClaimName, planeClaimNamespace, v1.ReasonHealthy)
		}, planeClaimReadyTimeout, 10*time.Second).Should(Succeed())

		By("running the database server on CloudNativePG")
		var current v1.DatabaseServer
		Expect(utils.Get(dsResource, server, planeClaimNamespace, &current)).To(Succeed())
		Expect(current.Spec.Class).To(Equal(cloudnativepg.ShippedClass))
		Expect(current.Spec.ManagementReleaseRef).To(Equal(planeClaimEnvironment))
		Expect(current.Spec.Version).To(BeEmpty())
		Expect(current.Status.Version).To(Equal(os.Getenv(envPostgresVersion)))
		exists, err := utils.Exists(
			"clusters.postgresql.cnpg.io",
			cloudnativepg.ClusterName(serverState(Default, &current)),
			planeClaimNamespace,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(exists).To(BeTrue(), "no CloudNativePG cluster runs the database server")

		By("selecting no access option and giving Identity the database of the request")
		var database string
		Eventually(func(g Gomega) {
			requests := claimRequests(g, planeClaimResource, planeClaimName, planeClaimNamespace)
			g.Expect(requests).To(HaveLen(1), "the claim must select only the database section")
			database = requestOutput(
				g,
				requests[pluginstartup.SectionManagementDatabase],
				planeClaimNamespace,
				planedatabases.Of(planedatabases.Identity).Output,
			)
			g.Expect(database).NotTo(BeEmpty())
		}, time.Minute, 5*time.Second).Should(Succeed())

		var plane v1.CamundaManagementCluster
		Expect(utils.Get(mcResource, planeClaimName, planeClaimNamespace, &plane)).To(Succeed())
		Expect(plane.Labels).To(HaveKeyWithValue(fleetv1alpha1.LabelClaim, planeClaimName))
		Expect(plane.Spec.PlatformConfigRef).To(Equal(planeClaimPlatform))
		Expect(plane.Spec.ReleaseRef).To(Equal(planeClaimEnvironment))
		Expect(plane.Spec.Identity.Version).To(BeEmpty())
		Expect(plane.Status.Versions).NotTo(BeNil())
		Expect(plane.Status.Versions.Identity).To(Equal(os.Getenv(envIdentityVersion)))
		Expect(plane.Spec.Identity.DatabaseConfigRef).To(Equal(database))
		Expect(plane.Spec.IdentityProvider.OIDC).NotTo(BeNil())

		if !runsHub() {
			return
		}

		By("running Hub on the database of Web Modeler")
		requests := claimRequests(Default, planeClaimResource, planeClaimName, planeClaimNamespace)
		webModelerDatabase := requestOutput(
			Default,
			requests[pluginstartup.SectionManagementDatabase],
			planeClaimNamespace,
			planedatabases.Of(planedatabases.WebModeler).Output,
		)
		Expect(webModelerDatabase).
			To(Equal(planeClaimName + "-" + planedatabases.Of(planedatabases.WebModeler).NameSuffix))
		Expect(plane.Spec.Hub).NotTo(BeNil())
		Expect(plane.Spec.Hub.DatabaseConfigRef).To(Equal(webModelerDatabase))
		Expect(plane.Spec.WebModeler).To(BeNil())
		Expect(plane.Spec.Console).To(BeNil())
	})

	It("adds continuous backups to the running server without losing the data of Identity", func() {
		server := planeClaimName + pluginstartup.BackingSuffixManagementDatabaseServer
		var before v1.DatabaseServer
		Expect(utils.Get(dsResource, server, planeClaimNamespace, &before)).To(Succeed())
		Expect(before.Spec.PITR).To(BeNil())
		Expect(before.Spec.BackupStorage).To(BeNil())
		original := serverState(Default, &before)
		Expect(original.SystemIdentifier).NotTo(BeEmpty())
		Expect(original.Volumes).NotTo(BeEmpty())

		By("writing a row on the original primary")
		_, err := planeIdentitySQL(original, "CREATE TABLE archive_probe AS SELECT 42 AS id")
		Expect(err).NotTo(HaveOccurred())

		By("selecting a destination that the Environment allows but the namespace still lacks")
		claim := planeClaimObject()
		claim.Spec.Plugins[0].Parameters = &apiextensionsv1.JSON{
			Raw: []byte(`{"objectStorageRef":"daily","retentionDays":7}`),
		}
		Expect(apply(claim)).To(Succeed())
		Eventually(func(g Gomega) {
			expectConditionFalse(
				g,
				dsResource,
				server,
				planeClaimNamespace,
				v1.ConditionReady,
				v1.ReasonInvalidReference,
			)
			var pending v1.DatabaseServer
			g.Expect(utils.Get(dsResource, server, planeClaimNamespace, &pending)).To(Succeed())
			g.Expect(pending.Spec.BackupStorage).To(Equal(&v1.ServerBackupStorage{ObjectStorageRef: backupStorage}))
			g.Expect(pending.Spec.PITR).To(Equal(&v1.DatabaseServerPITR{RetentionDays: 7}))
			g.Expect(pending.Status.ReachableFrom).To(BeNil())
		}, 2*time.Minute, 5*time.Second).Should(Succeed())

		createBackupStorage(planeClaimNamespace)
		By("waiting for the first full backup and a recoverable archive")
		var after v1.DatabaseServer
		Eventually(func(g Gomega) {
			g.Expect(utils.Get(dsResource, server, planeClaimNamespace, &after)).To(Succeed())
			g.Expect(after.Status.ReachableFrom).NotTo(BeNil())
			expectCondition(g, dsResource, server, planeClaimNamespace, v1.ConditionArchiveReady, v1.ReasonHealthy)
			expectReady(g, dsResource, server, planeClaimNamespace, v1.ReasonHealthy)
			expectReady(g, planeClaimResource, planeClaimName, planeClaimNamespace, v1.ReasonHealthy)
		}, dsReadyTimeout, 5*time.Second).Should(Succeed())

		var backups cnpgv1.BackupList
		Expect(utils.List("backups.postgresql.cnpg.io", planeClaimNamespace, "", &backups)).To(Succeed())
		Expect(backups.Items).To(ContainElement(SatisfyAll(
			HaveField("Spec.Cluster.Name", cloudnativepg.ClusterName(original)),
			HaveField("Spec.Method", cnpgv1.BackupMethodPlugin),
			HaveField("Status.Phase", cnpgv1.BackupPhase(cnpgv1.BackupPhaseCompleted)),
		)))

		By("reading the original row on the same server")
		current := serverState(Default, &after)
		Expect(after.UID).To(Equal(before.UID))
		Expect(current.SystemIdentifier).To(Equal(original.SystemIdentifier))
		Expect(current.Volumes).To(Equal(original.Volumes))
		out, err := planeIdentitySQL(current, "SELECT id FROM archive_probe")
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.TrimSpace(out)).To(Equal("42"))

		By("losing the storage config after the first full backup")
		_, err = utils.Kubectl("delete", oscResource, backupStorage, "-n", planeClaimNamespace)
		Expect(err).NotTo(HaveOccurred())
		Eventually(func(g Gomega) {
			expectConditionFalse(
				g,
				dsResource,
				server,
				planeClaimNamespace,
				v1.ConditionReady,
				v1.ReasonInvalidReference,
			)
			ready, err := utils.Condition(planeClaimResource, planeClaimName, planeClaimNamespace, v1.ConditionReady)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionFalse))
		}, 2*time.Minute, 5*time.Second).Should(Succeed())

		var unavailable v1.DatabaseServer
		Expect(utils.Get(dsResource, server, planeClaimNamespace, &unavailable)).To(Succeed())
		Expect(unavailable.UID).To(Equal(before.UID))
		out, err = planeIdentitySQL(serverState(Default, &unavailable), "SELECT id FROM archive_probe")
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.TrimSpace(out)).To(Equal("42"))
	})
})

// planeIdentitySQL uses the local PostgreSQL socket on the current primary.
func planeIdentitySQL(server *cloudnativepg.Server, sql string) (string, error) {
	name := cloudnativepg.ClusterName(server)
	var cluster cnpgv1.Cluster
	if err := utils.Get("clusters.postgresql.cnpg.io", name, planeClaimNamespace, &cluster); err != nil {
		return "", fmt.Errorf("finding the primary of %s: %w", name, err)
	}

	return utils.Kubectl(
		"exec", "-n", planeClaimNamespace, cluster.Status.CurrentPrimary, "-c", "postgres", "--",
		"psql", "-X", "-U", "postgres", "-d", "identity", "-tA", "-v", "ON_ERROR_STOP=1", "-c", sql,
	)
}

func planeClaimEnvironmentObject() *fleetv1alpha1.Environment {
	return &fleetv1alpha1.Environment{
		TypeMeta:   metav1.TypeMeta{APIVersion: fleetv1alpha1.GroupVersion.String(), Kind: "Environment"},
		ObjectMeta: metav1.ObjectMeta{Name: planeClaimEnvironment},
		Spec: fleetv1alpha1.EnvironmentSpec{
			PlatformConfigRef: planeClaimPlatform,
			ManagementReleases: &fleetv1alpha1.EnvironmentReleases{
				Allowed: []string{planeClaimEnvironment},
				Default: planeClaimEnvironment,
			},
			DatabaseServerClasses: []string{cloudnativepg.ShippedClass},
			Sections: map[string]fleetv1alpha1.SectionPolicy{
				pluginstartup.SectionManagementDatabase: {
					Required: true,
					Default:  pluginstartup.RegistrationManagementDatabaseServer,
					Allowed:  []string{pluginstartup.RegistrationManagementDatabaseServer},
				},
			},
			Parameters: map[string]fleetv1alpha1.ParameterPolicies{
				pluginstartup.RegistrationManagementDatabaseServer: {
					"class": {Value: &apiextensionsv1.JSON{Raw: []byte(strconv.Quote(cloudnativepg.ShippedClass))}},
					"size": {Value: &apiextensionsv1.JSON{
						Raw: []byte(`{"resources":{"requests":{"cpu":"250m","memory":"512Mi"}}}`),
					}},
					"instances":   {Value: &apiextensionsv1.JSON{Raw: []byte(`1`)}},
					"storageSize": {Value: &apiextensionsv1.JSON{Raw: []byte(`"2Gi"`)}},
					"objectStorageRef": {
						ClaimEditable: true,
						Allowed: []fleetv1alpha1.NamedValue{{
							Name: "daily", Label: "Daily backups",
							Value: &apiextensionsv1.JSON{Raw: []byte(strconv.Quote(backupStorage))},
						}},
					},
					"retentionDays": {ClaimEditable: true},
				},
			},
		},
	}
}

func planeClaimObject() *fleetv1alpha1.CamundaManagementClusterClaim {
	// The claim gives the plane its own name.
	plane := &v1.CamundaManagementCluster{
		ObjectMeta: metav1.ObjectMeta{Name: planeClaimName, Namespace: planeClaimNamespace},
	}

	claim := &fleetv1alpha1.CamundaManagementClusterClaim{
		TypeMeta: metav1.TypeMeta{
			APIVersion: fleetv1alpha1.GroupVersion.String(),
			Kind:       "CamundaManagementClusterClaim",
		},
		ObjectMeta: metav1.ObjectMeta{Name: planeClaimName, Namespace: planeClaimNamespace},
		Spec: fleetv1alpha1.CamundaManagementClusterClaimSpec{
			Environments: []string{planeClaimEnvironment},
			Management: fleetv1alpha1.ManagementOverrides{
				IdentityProvider: fleetv1alpha1.ManagementIdentityProvider{OIDC: &v1.ManagementOIDCSpec{}},
				// Without an access option, the claim sets the URL itself.
				Identity: fleetv1alpha1.IdentityOverrides{
					ExternalURL: components.IdentityServiceURL(plane),
					Admin: v1.IdentityAdminSpec{
						ClaimName:  mcOIDCAdminClaimName,
						ClaimValue: mcOIDCAdminClaimValue,
					},
					WorkloadSpec: v1.WorkloadSpec{Resources: capped("150m", "512Mi", "1280Mi")},
				},
			},
			Plugins: []fleetv1alpha1.PluginSelection{{
				Section:      pluginstartup.SectionManagementDatabase,
				Registration: pluginstartup.RegistrationManagementDatabaseServer,
			}},
		},
	}
	if runsHub() {
		claim.Spec.Management.Hub = planeClaimHub(plane)
	}

	return claim
}

// planeClaimHub returns the Hub of the claimed plane, on the SMTP sink of the
// namespace. No browser reaches Hub in this flow, and Hub refuses to start
// without its two URLs, so they are the addresses of its Services.
func planeClaimHub(plane *v1.CamundaManagementCluster) *fleetv1alpha1.HubOverrides {
	return &fleetv1alpha1.HubOverrides{
		ExternalURL: fmt.Sprintf(
			"http://%s.%s.svc:%d",
			components.HubRestapiName(plane), plane.Namespace, components.HubRestapiServicePortHTTP,
		),
		WebsocketsExternalURL: fmt.Sprintf(
			"http://%s.%s.svc:%d",
			components.HubWebsocketsName(plane), plane.Namespace, components.HubWebsocketsServicePortHTTP,
		),
		Mail: v1.WebModelerMailSpec{
			SMTPHost:    "smtp." + plane.Namespace + ".svc",
			SMTPPort:    smtpPort,
			FromAddress: mcMailFromAddress,
			// The SMTP sink speaks no STARTTLS.
			TLS: new(false),
		},
		Restapi:    &v1.WorkloadSpec{Resources: capped("150m", "512Mi", "1280Mi")},
		Websockets: &v1.WorkloadSpec{Resources: capped("50m", "128Mi", "256Mi")},
	}
}
