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

package main

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const (
	testName      = "verify-camunda-operator-fleet-manager"
	testNamespace = "default"
)

// testKinds stands for the CRD bases.
var testKinds = []groupResource{{"core.camunda.io", "camundaclusters"}}

var appLabels = map[string]string{
	"app.kubernetes.io/name":      "camunda-operator",
	"app.kubernetes.io/instance":  "verify",
	"app.kubernetes.io/component": "fleet-manager",
}

func rulesFor(grants []grant) []rbacv1.PolicyRule {
	rules := make([]rbacv1.PolicyRule, 0, len(grants))
	for _, g := range grants {
		rules = append(
			rules,
			rbacv1.PolicyRule{APIGroups: []string{g.group}, Resources: []string{g.resource}, Verbs: g.verbs},
		)
	}

	return rules
}

// validChart is a render without login that passes every check.
func validChart() chart {
	meta := metav1.ObjectMeta{Name: testName, Namespace: testNamespace, Labels: appLabels}
	cluster := metav1.ObjectMeta{Name: testName, Labels: appLabels}
	classSettings := metav1.ObjectMeta{Name: testName + classSettingsSuffix, Labels: appLabels}
	account := rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Name: testName, Namespace: testNamespace}

	return chart{
		deployment: appsv1.Deployment{
			TypeMeta:   metav1.TypeMeta{APIVersion: "apps/v1", Kind: "Deployment"},
			ObjectMeta: meta,
			Spec: appsv1.DeploymentSpec{
				Selector: &metav1.LabelSelector{MatchLabels: appLabels},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: appLabels},
					Spec: corev1.PodSpec{
						ServiceAccountName: testName,
						SecurityContext:    &corev1.PodSecurityContext{RunAsNonRoot: new(true)},
						Containers: []corev1.Container{{
							Name:  "fleet-manager",
							Ports: []corev1.ContainerPort{{Name: "http", ContainerPort: 3000}},
							Env: []corev1.EnvVar{
								{Name: "HOSTNAME", Value: "0.0.0.0"},
								{Name: "FLEET_EXTERNAL_URL"},
								{Name: "FLEET_AUTH_ISSUER_URL"},
								{Name: "FLEET_AUTH_CLIENT_ID"},
								{Name: "FLEET_AUTH_CLIENT_SECRET"},
								{Name: "FLEET_AUTH_ADMIN_GROUP"},
								{Name: "FLEET_AUTH_CLUSTER_MANAGER_GROUP"},
								{Name: "FLEET_AUTH_GROUPS_CLAIM", Value: "groups"},
								{Name: "FLEET_AUTH_SCOPES", Value: "openid profile email"},
							},
							SecurityContext: &corev1.SecurityContext{ReadOnlyRootFilesystem: new(true)},
							VolumeMounts: []corev1.VolumeMount{
								{Name: "next-cache", MountPath: "/app/.next/cache"},
								{Name: "tmp", MountPath: "/tmp"},
							},
						}},
					},
				},
			},
		},
		service: corev1.Service{
			TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Service"},
			ObjectMeta: meta,
			Spec:       corev1.ServiceSpec{Type: corev1.ServiceTypeClusterIP},
		},
		serviceAccount: corev1.ServiceAccount{
			TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "ServiceAccount"},
			ObjectMeta: meta,
		},
		clusterRole: rbacv1.ClusterRole{
			TypeMeta:   metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "ClusterRole"},
			ObjectMeta: cluster,
			Rules: append(
				rulesFor(appRules),
				rulesFor([]grant{{"core.camunda.io", "camundaclusters", readVerbs}})...),
		},
		clusterRoleBinding: rbacv1.ClusterRoleBinding{
			TypeMeta:   metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "ClusterRoleBinding"},
			ObjectMeta: cluster,
			RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: testName},
			Subjects:   []rbacv1.Subject{account},
		},
		role: rbacv1.Role{
			TypeMeta:   metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "Role"},
			ObjectMeta: meta,
			Rules: []rbacv1.PolicyRule{
				{APIGroups: []string{""}, Resources: []string{"configmaps"}, Verbs: []string{"create"}},
				{
					APIGroups:     []string{""},
					Resources:     []string{"configmaps"},
					ResourceNames: []string{settingsConfigMap},
					Verbs:         []string{"get", "update", "patch"},
				},
			},
		},
		roleBinding: rbacv1.RoleBinding{
			TypeMeta:   metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "RoleBinding"},
			ObjectMeta: meta,
			RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: testName},
			Subjects:   []rbacv1.Subject{account},
		},
		networkPolicy: networkingv1.NetworkPolicy{
			TypeMeta:   metav1.TypeMeta{APIVersion: "networking.k8s.io/v1", Kind: "NetworkPolicy"},
			ObjectMeta: meta,
			Spec: networkingv1.NetworkPolicySpec{
				PodSelector: metav1.LabelSelector{MatchLabels: appLabels},
				PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress},
			},
		},
		classSettingsRole: rbacv1.ClusterRole{
			TypeMeta:   metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "ClusterRole"},
			ObjectMeta: classSettings,
			AggregationRule: &rbacv1.AggregationRule{
				ClusterRoleSelectors: []metav1.LabelSelector{
					{MatchLabels: map[string]string{classSettingsLabel: "true"}},
				},
			},
		},
		classSettingsBinding: rbacv1.ClusterRoleBinding{
			TypeMeta:   metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "ClusterRoleBinding"},
			ObjectMeta: classSettings,
			RoleRef: rbacv1.RoleRef{
				APIGroup: rbacv1.GroupName,
				Kind:     "ClusterRole",
				Name:     testName + classSettingsSuffix,
			},
			Subjects: []rbacv1.Subject{account},
		},
	}
}

// publicObjects are the objects of a render with login that a render without
// login does not have.
type publicObjects struct {
	service corev1.Service
	policy  networkingv1.NetworkPolicy
	ingress networkingv1.Ingress
}

func (o *publicObjects) all() []runtime.Object {
	return []runtime.Object{&o.service, &o.policy, &o.ingress}
}

// loginChart is a render with login that passes every check.
func loginChart() (chart, *publicObjects) {
	loginLabels := maps.Clone(appLabels)
	loginLabels["fleet.camunda.io/login"] = "true"
	public := metav1.ObjectMeta{Name: testName + "-public", Namespace: testNamespace, Labels: appLabels}

	c := validChart()
	c.deployment.Spec.Template.Labels = loginLabels
	c.deployment.Spec.Template.Spec.Containers[0].Env = []corev1.EnvVar{
		{Name: "HOSTNAME", Value: "0.0.0.0"},
		{Name: "FLEET_EXTERNAL_URL", Value: "https://Fleet.example.com:8443"},
		{Name: "FLEET_AUTH_ISSUER_URL", Value: "https://login.example.com/realms/camunda"},
		{Name: "FLEET_AUTH_CLIENT_ID", Value: "fleet-manager"},
		{
			Name: "FLEET_AUTH_CLIENT_SECRET",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: "fleet-manager-oidc"},
					Key:                  "client-secret",
				},
			},
		},
		{Name: "FLEET_AUTH_ADMIN_GROUP", Value: "platform-admins"},
		{Name: "FLEET_AUTH_CLUSTER_MANAGER_GROUP", Value: "camunda-operators"},
		{Name: "FLEET_AUTH_GROUPS_CLAIM", Value: "groups"},
		{Name: "FLEET_AUTH_SCOPES", Value: "openid profile email"},
	}

	return c, &publicObjects{
		service: corev1.Service{
			TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Service"},
			ObjectMeta: public,
			Spec: corev1.ServiceSpec{
				Type:     corev1.ServiceTypeClusterIP,
				Selector: loginLabels,
				Ports:    []corev1.ServicePort{{Name: "http", Port: 3000, TargetPort: intstr.FromString("http")}},
			},
		},
		policy: networkingv1.NetworkPolicy{
			TypeMeta:   metav1.TypeMeta{APIVersion: "networking.k8s.io/v1", Kind: "NetworkPolicy"},
			ObjectMeta: public,
			Spec: networkingv1.NetworkPolicySpec{
				PodSelector: metav1.LabelSelector{MatchLabels: loginLabels},
				PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress},
				Ingress: []networkingv1.NetworkPolicyIngressRule{{
					Ports: []networkingv1.NetworkPolicyPort{{
						Protocol: new(corev1.ProtocolTCP),
						Port:     new(intstr.FromInt32(3000)),
					}},
				}},
			},
		},
		ingress: networkingv1.Ingress{
			TypeMeta:   metav1.TypeMeta{APIVersion: "networking.k8s.io/v1", Kind: "Ingress"},
			ObjectMeta: metav1.ObjectMeta{Name: testName, Namespace: testNamespace, Labels: appLabels},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{Hosts: []string{"fleet.example.com"}, SecretName: "fleet-manager-tls"}},
				Rules: []networkingv1.IngressRule{{
					Host: "fleet.example.com",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/",
								PathType: new(networkingv1.PathTypePrefix),
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: testName + "-public",
										Port: networkingv1.ServiceBackendPort{Name: "http"},
									},
								},
							}},
						},
					},
				}},
			},
		},
	}
}

// render turns c, and the extra objects, into the objects of a render.
func render(t *testing.T, c chart, extra ...runtime.Object) []*unstructured.Unstructured {
	t.Helper()

	all := append([]runtime.Object{
		&c.deployment, &c.service, &c.serviceAccount, &c.clusterRole,
		&c.clusterRoleBinding, &c.role, &c.roleBinding, &c.networkPolicy,
		&c.classSettingsRole, &c.classSettingsBinding,
	}, extra...)
	objects := make([]*unstructured.Unstructured, 0, len(all))
	for _, o := range all {
		content, err := runtime.DefaultUnstructuredConverter.ToUnstructured(o)
		require.NoError(t, err)
		objects = append(objects, &unstructured.Unstructured{Object: content})
	}

	return objects
}

func TestCheckEnabledAcceptsTheAppWithEveryRule(t *testing.T) {
	t.Parallel()

	assert.Empty(t, checkEnabled(render(t, validChart()), testKinds, false))
}

func TestCheckEnabledRequiresEachObjectOfTheApp(t *testing.T) {
	t.Parallel()

	objects := render(t, validChart())
	withoutPolicy := slices.DeleteFunc(slices.Clone(objects), func(o *unstructured.Unstructured) bool {
		return o.GetKind() == "NetworkPolicy"
	})
	withoutClassSettings := slices.DeleteFunc(slices.Clone(objects), func(o *unstructured.Unstructured) bool {
		return o.GetName() == testName+classSettingsSuffix && o.GetKind() == "ClusterRole"
	})

	assert.Contains(
		t,
		checkEnabled(withoutPolicy, testKinds, false),
		"want one NetworkPolicy of the fleet manager, found 0",
	)
	assert.Contains(
		t,
		checkEnabled(withoutClassSettings, testKinds, false),
		"want one ClusterRole for class settings of the fleet manager, found 0",
	)
}

func TestCheckEnabledRequiresTheClassSettingsRoleToAggregateOnlyTheLabel(t *testing.T) {
	t.Parallel()

	label := map[string]string{classSettingsLabel: "true"}
	tests := map[string][]metav1.LabelSelector{
		"another label":     {{MatchLabels: map[string]string{"other": "true"}}},
		"no selector":       nil,
		"an extra selector": {{MatchLabels: label}, {MatchLabels: map[string]string{"other": "true"}}},
		"an empty selector": {{MatchLabels: label}, {}},
	}
	for name, selectors := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := validChart()
			c.classSettingsRole.AggregationRule.ClusterRoleSelectors = selectors

			assert.Equal(
				t,
				[]string{
					`the ClusterRole for class settings must aggregate only the label ` +
						`fleet.camunda.io/read-class-settings: "true"`,
				},
				checkEnabled(render(t, c), testKinds, false),
			)
		})
	}
}

func TestCheckEnabledRefusesRulesOfTheClassSettingsRoleItself(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.classSettingsRole.Rules = []rbacv1.PolicyRule{
		{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get"}},
	}

	assert.Equal(
		t,
		[]string{"the ClusterRole for class settings has rules of its own, want only aggregated rules"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRequiresTheClassSettingsBindingToTheAppServiceAccount(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.classSettingsBinding.Subjects[0].Name = "someone-else"
	c.classSettingsBinding.RoleRef.Name = testName

	assert.Equal(
		t,
		[]string{
			`the ClusterRoleBinding for class settings refers to ` +
				`ClusterRole "verify-camunda-operator-fleet-manager", ` +
				`want ClusterRole "verify-camunda-operator-fleet-manager-class-settings"`,
			"the ClusterRoleBinding for class settings does not bind the ServiceAccount of the app",
		},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRequiresAReadRuleForEachOperatorKind(t *testing.T) {
	t.Parallel()

	kinds := append(testKinds, groupResource{"core.camunda.io", "newkinds"})

	problems := checkEnabled(render(t, validChart()), kinds, false)

	assert.Contains(t, problems, "the ClusterRole does not allow get on newkinds.core.camunda.io")
	assert.Contains(t, problems, "the ClusterRole does not allow watch on newkinds.core.camunda.io")
}

func TestCheckEnabledRequiresEachVerbOfTheRBACList(t *testing.T) {
	t.Parallel()

	c := validChart()
	for i, r := range c.clusterRole.Rules {
		if r.Resources[0] == "environments" {
			c.clusterRole.Rules[i].Verbs = []string{"get", "list", "watch", "create", "update", "patch"}
		}
	}

	assert.Equal(
		t,
		[]string{"the ClusterRole does not allow delete on environments.fleet.camunda.io"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRefusesSettingsRulesInTheClusterRole(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.clusterRole.Rules = append(c.clusterRole.Rules, rbacv1.PolicyRule{
		APIGroups: []string{""},
		Resources: []string{"configmaps"},
		Verbs:     []string{"get", "update"},
	})

	assert.Equal(
		t,
		[]string{"the ClusterRole grants ConfigMaps, but the settings rules belong in the Role of the app namespace"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRefusesWildcardsAndExternalSecretWrites(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.clusterRole.Rules = append(c.clusterRole.Rules,
		rbacv1.PolicyRule{APIGroups: []string{"apps"}, Resources: []string{"*"}, Verbs: []string{"get"}},
		rbacv1.PolicyRule{
			APIGroups: []string{"external-secrets.io"},
			Resources: []string{"externalsecrets"},
			Verbs:     []string{"create"},
		},
	)

	problems := checkEnabled(render(t, c), testKinds, false)

	assert.Equal(t, []string{
		"the ClusterRole has a wildcard rule on apiGroups [apps], resources [*], verbs [get]",
		"the ClusterRole allows create on externalsecrets.external-secrets.io, which the app does not use",
	}, problems)
}

func TestCheckEnabledRefusesSecretWrites(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.clusterRole.Rules = append(c.clusterRole.Rules, rbacv1.PolicyRule{
		APIGroups: []string{""},
		Resources: []string{"secrets"},
		Verbs:     []string{"create", "update", "patch", "delete"},
	})

	assert.Equal(t, []string{
		"the ClusterRole allows create on secrets, which the app only reads",
		"the ClusterRole allows update on secrets, which the app only reads",
		"the ClusterRole allows patch on secrets, which the app only reads",
		"the ClusterRole allows delete on secrets, which the app only reads",
	}, checkEnabled(render(t, c), testKinds, false))
}

func TestCheckEnabledRefusesACreateOrADeleteOfCloudNativePGSettings(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.clusterRole.Rules = append(c.clusterRole.Rules, rbacv1.PolicyRule{
		APIGroups: []string{"providers.camunda.io"},
		Resources: []string{"cloudnativepgsettings"},
		Verbs:     []string{"create", "delete"},
	})

	assert.Equal(t, []string{
		"the ClusterRole allows create on cloudnativepgsettings.providers.camunda.io, " +
			"which the app only edits: the operator creates the settings",
		"the ClusterRole allows delete on cloudnativepgsettings.providers.camunda.io, " +
			"which the app only edits: the operator creates the settings",
	}, checkEnabled(render(t, c), testKinds, false))
}

func TestCheckEnabledRefusesANamedForbiddenGrant(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.clusterRole.Rules = append(c.clusterRole.Rules,
		rbacv1.PolicyRule{
			APIGroups:     []string{"providers.camunda.io"},
			Resources:     []string{"cloudnativepgsettings"},
			ResourceNames: []string{"default"},
			Verbs:         []string{"delete"},
		},
		rbacv1.PolicyRule{
			APIGroups:     []string{"external-secrets.io"},
			Resources:     []string{"externalsecrets"},
			ResourceNames: []string{"store"},
			Verbs:         []string{"patch"},
		},
	)

	assert.Equal(t, []string{
		"the ClusterRole allows patch on externalsecrets.external-secrets.io, which the app does not use",
		"the ClusterRole allows delete on cloudnativepgsettings.providers.camunda.io, " +
			"which the app only edits: the operator creates the settings",
	}, checkEnabled(render(t, c), testKinds, false))
}

func TestCheckEnabledRequiresAnUnnamedUpdateOfCloudNativePGSettings(t *testing.T) {
	t.Parallel()

	c := validChart()
	for i, r := range c.clusterRole.Rules {
		if r.Resources[0] == "cloudnativepgsettings" {
			c.clusterRole.Rules[i].ResourceNames = []string{"default"}
		}
	}

	problems := checkEnabled(render(t, c), testKinds, false)

	assert.Contains(t, problems, "the ClusterRole does not allow update on cloudnativepgsettings.providers.camunda.io")
	assert.Contains(t, problems, "the ClusterRole does not allow patch on cloudnativepgsettings.providers.camunda.io")
}

func TestCheckEnabledRequiresAnUpdateOfCloudNativePGSettings(t *testing.T) {
	t.Parallel()

	c := validChart()
	for i, r := range c.clusterRole.Rules {
		if r.Resources[0] == "cloudnativepgsettings" {
			c.clusterRole.Rules[i].Verbs = readVerbs
		}
	}

	assert.Equal(t, []string{
		"the ClusterRole does not allow update on cloudnativepgsettings.providers.camunda.io",
		"the ClusterRole does not allow patch on cloudnativepgsettings.providers.camunda.io",
	}, checkEnabled(render(t, c), testKinds, false))
}

func TestCheckEnabledRequiresTheSettingsRoleToNameTheConfigMap(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.role.Rules[1].ResourceNames = nil

	problems := checkEnabled(render(t, c), testKinds, false)

	assert.Contains(t, problems, "the Role allows get on every ConfigMap, want only fleet-manager-settings")
	assert.Contains(t, problems, "the Role allows update on every ConfigMap, want only fleet-manager-settings")
	assert.Contains(t, problems, "the Role allows patch on every ConfigMap, want only fleet-manager-settings")
}

func TestCheckEnabledRequiresPatchOnTheSettingsConfigMap(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.role.Rules[1].Verbs = []string{"get", "update"}

	assert.Equal(
		t,
		[]string{"the Role does not allow patch on the ConfigMap fleet-manager-settings"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRequiresTheSettingsRoleInTheAppNamespace(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.role.Namespace = "other"

	assert.Contains(
		t,
		checkEnabled(render(t, c), testKinds, false),
		`the Role is in namespace "other", want the app namespace "default"`,
	)
}

func TestCheckEnabledRequiresBindingsToTheAppServiceAccount(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.clusterRoleBinding.Subjects[0].Name = "someone-else"

	assert.Equal(
		t,
		[]string{"the ClusterRoleBinding does not bind the ServiceAccount of the app"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRefusesARenderedSettingsConfigMap(t *testing.T) {
	t.Parallel()

	settings := &corev1.ConfigMap{
		TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "ConfigMap"},
		ObjectMeta: metav1.ObjectMeta{Name: settingsConfigMap, Namespace: testNamespace},
	}

	assert.Contains(
		t,
		checkEnabled(render(t, validChart(), settings), testKinds, false),
		"the chart renders the ConfigMap fleet-manager-settings, so an upgrade would overwrite the settings of the admin",
	)
}

func TestCheckEnabledRequiresAPolicyThatRefusesAllIngress(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.networkPolicy.Spec.Ingress = []networkingv1.NetworkPolicyIngressRule{{}}

	assert.Equal(
		t,
		[]string{"the NetworkPolicy allows ingress, want none"},
		checkEnabled(render(t, c), testKinds, false),
	)

	c = validChart()
	c.networkPolicy.Spec.PodSelector = metav1.LabelSelector{
		MatchLabels: map[string]string{"app.kubernetes.io/component": "other"},
	}

	assert.Equal(
		t,
		[]string{"the NetworkPolicy does not select the fleet manager pod"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRequiresAClusterIPService(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.service.Spec.Type = corev1.ServiceTypeNodePort

	assert.Equal(
		t,
		[]string{"the Service has type NodePort, want ClusterIP"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRequiresANonRootPod(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.deployment.Spec.Template.Spec.SecurityContext.RunAsNonRoot = nil

	assert.Equal(
		t,
		[]string{"the fleet manager pod does not set runAsNonRoot: true"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRequiresTheServerToListenOnEveryAddress(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.deployment.Spec.Template.Spec.Containers[0].Env[0].Value = ""

	assert.Equal(
		t,
		[]string{"the container does not set HOSTNAME=0.0.0.0, so kubectl port-forward cannot reach the server"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRequiresAReadOnlyRootFileSystem(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.deployment.Spec.Template.Spec.Containers[0].SecurityContext = nil

	assert.Equal(
		t,
		[]string{"the container does not set readOnlyRootFilesystem: true"},
		checkEnabled(render(t, c), testKinds, false),
	)
}

func TestCheckEnabledRequiresWritableCacheAndTmp(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.deployment.Spec.Template.Spec.Containers[0].VolumeMounts = nil

	problems := checkEnabled(render(t, c), testKinds, false)

	assert.Contains(t, problems, "the container has a read-only root file system and no volume at /app/.next/cache")
	assert.Contains(t, problems, "the container has a read-only root file system and no volume at /tmp")
}

func TestCheckEnabledAcceptsLoginWithItsIngress(t *testing.T) {
	t.Parallel()

	c, public := loginChart()

	assert.Empty(t, checkEnabled(render(t, c, public.all()...), testKinds, true))
}

func TestCheckEnabledTellsARenderWithLoginFromOneWithout(t *testing.T) {
	t.Parallel()

	withLogin, public := loginChart()

	assert.Equal(t, []string{
		"the container sets FLEET_EXTERNAL_URL without login",
		"the container sets FLEET_AUTH_ISSUER_URL without login",
		"the container sets FLEET_AUTH_CLIENT_ID without login",
		"the container sets FLEET_AUTH_ADMIN_GROUP without login",
		"the container sets FLEET_AUTH_CLUSTER_MANAGER_GROUP without login",
		"the container sets FLEET_AUTH_CLIENT_SECRET without login",
		"the pod has the label fleet.camunda.io/login without login",
		"want 0 public Services, found 1",
		"want 0 public NetworkPolicies, found 1",
		"want 0 Ingresses of the fleet manager, found 1",
	}, checkEnabled(render(t, withLogin, public.all()...), testKinds, false))
	assert.Equal(t, []string{
		"the container sets no value for FLEET_EXTERNAL_URL with login",
		"the container sets no value for FLEET_AUTH_ISSUER_URL with login",
		"the container sets no value for FLEET_AUTH_CLIENT_ID with login",
		"the container sets no value for FLEET_AUTH_ADMIN_GROUP with login",
		"the container sets no value for FLEET_AUTH_CLUSTER_MANAGER_GROUP with login",
		"FLEET_AUTH_CLIENT_SECRET does not come from the key client-secret of a Secret",
		"want 1 public Services, found 0",
		"want 1 public NetworkPolicies, found 0",
		"want 1 Ingresses of the fleet manager, found 0",
	}, checkEnabled(render(t, validChart()), testKinds, true))
}

func TestCheckEnabledRequiresEachLoginVariable(t *testing.T) {
	t.Parallel()

	c := validChart()
	c.deployment.Spec.Template.Spec.Containers[0].Env = []corev1.EnvVar{{Name: "HOSTNAME", Value: "0.0.0.0"}}

	assert.Equal(t, []string{
		"the container does not set FLEET_EXTERNAL_URL",
		"the container does not set FLEET_AUTH_ISSUER_URL",
		"the container does not set FLEET_AUTH_CLIENT_ID",
		"the container does not set FLEET_AUTH_ADMIN_GROUP",
		"the container does not set FLEET_AUTH_CLUSTER_MANAGER_GROUP",
		"the container does not set FLEET_AUTH_CLIENT_SECRET",
		"the container sets no value for FLEET_AUTH_GROUPS_CLAIM",
		"the container sets no value for FLEET_AUTH_SCOPES",
	}, checkEnabled(render(t, c), testKinds, false))
}

func TestCheckEnabledRefusesAClientSecretInTheRender(t *testing.T) {
	t.Parallel()

	c, public := loginChart()
	env := c.deployment.Spec.Template.Spec.Containers[0].Env
	env[4] = corev1.EnvVar{Name: "FLEET_AUTH_CLIENT_SECRET", Value: "the-secret"}

	assert.Equal(
		t,
		[]string{"FLEET_AUTH_CLIENT_SECRET does not come from the key client-secret of a Secret"},
		checkEnabled(render(t, c, public.all()...), testKinds, true),
	)
}

func TestCheckEnabledRequiresThePolicyWithLoginToAllowEverySource(t *testing.T) {
	t.Parallel()

	peer := []networkingv1.NetworkPolicyPeer{{PodSelector: &metav1.LabelSelector{}}}
	tests := map[string]func(*networkingv1.NetworkPolicyIngressRule){
		"one source":   func(r *networkingv1.NetworkPolicyIngressRule) { r.From = peer },
		"every port":   func(r *networkingv1.NetworkPolicyIngressRule) { r.Ports = nil },
		"another port": func(r *networkingv1.NetworkPolicyIngressRule) { r.Ports[0].Port = new(intstr.FromInt32(80)) },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, public := loginChart()
			change(&public.policy.Spec.Ingress[0])

			assert.Equal(
				t,
				[]string{"the public NetworkPolicy does not allow exactly the port 3000 from every source"},
				checkEnabled(render(t, c, public.all()...), testKinds, true),
			)
		})
	}
}

func TestCheckEnabledRequiresThePublicObjectsToSelectOnlyAPodWithLogin(t *testing.T) {
	t.Parallel()

	tests := map[string]map[string]string{
		"a pod without login too": appLabels,
		"another pod":             {"fleet.camunda.io/login": "true", "app.kubernetes.io/component": "other"},
		"each pod":                nil,
		"a pod with login of another release": {
			"fleet.camunda.io/login":      "true",
			"app.kubernetes.io/component": "fleet-manager",
		},
		"each pod with login": {"fleet.camunda.io/login": "true"},
	}
	for name, selector := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, public := loginChart()
			public.service.Spec.Selector = selector
			public.policy.Spec.PodSelector.MatchLabels = selector

			assert.Equal(t, []string{
				"the public Service does not select only a fleet manager pod with login",
				"the public NetworkPolicy does not select only a fleet manager pod with login",
			}, checkEnabled(render(t, c, public.all()...), testKinds, true))
		})
	}
}

func TestCheckEnabledRequiresThePolicyOfEachPodToStayClosedWithLogin(t *testing.T) {
	t.Parallel()

	c, public := loginChart()
	c.networkPolicy.Spec.Ingress = public.policy.Spec.Ingress

	assert.Equal(
		t,
		[]string{"the NetworkPolicy allows ingress, want none"},
		checkEnabled(render(t, c, public.all()...), testKinds, true),
	)
}

func TestCheckEnabledRequiresAPublicClusterIPService(t *testing.T) {
	t.Parallel()

	c, public := loginChart()
	public.service.Spec.Type = corev1.ServiceTypeLoadBalancer

	assert.Equal(
		t,
		[]string{"the public Service has type LoadBalancer, want ClusterIP"},
		checkEnabled(render(t, c, public.all()...), testKinds, true),
	)
}

func TestCheckEnabledRequiresThePublicServiceToLeadToThePortOfTheApp(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*chart, *corev1.Service){
		"no port":             func(_ *chart, s *corev1.Service) { s.Spec.Ports = nil },
		"another name":        func(_ *chart, s *corev1.Service) { s.Spec.Ports[0].Name = "web" },
		"another port":        func(_ *chart, s *corev1.Service) { s.Spec.Ports[0].Port = 80 },
		"another target port": func(_ *chart, s *corev1.Service) { s.Spec.Ports[0].TargetPort = intstr.FromInt32(80) },
		"a target port that the container does not have": func(c *chart, _ *corev1.Service) {
			c.deployment.Spec.Template.Spec.Containers[0].Ports = nil
		},
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, public := loginChart()
			change(&c, &public.service)

			assert.Equal(
				t,
				[]string{"the public Service does not lead from its port http, 3000, to the port of the app"},
				checkEnabled(render(t, c, public.all()...), testKinds, true),
			)
		})
	}
}

func TestCheckEnabledAcceptsAPublicServiceWithAShortenedName(t *testing.T) {
	t.Parallel()

	c, public := loginChart()
	public.service.Name = "verify-camunda-op-fleet-manager-public"
	public.ingress.Spec.Rules[0].HTTP.Paths[0].Backend.Service.Name = public.service.Name

	assert.Empty(t, checkEnabled(render(t, c, public.all()...), testKinds, true))
}

func TestCheckEnabledRequiresThePublicServiceInTheAppNamespace(t *testing.T) {
	t.Parallel()

	c, public := loginChart()
	public.service.Namespace = "other"

	assert.Equal(
		t,
		[]string{`the public Service is in namespace "other", want the app namespace "default"`},
		checkEnabled(render(t, c, public.all()...), testKinds, true),
	)
}

func TestCheckEnabledRequiresTheIngressToServeTheHostOfTheExternalURL(t *testing.T) {
	t.Parallel()

	c, public := loginChart()
	ingress := &public.ingress
	ingress.Namespace = "other"
	ingress.Spec.Rules[0].Host = "other.example.com"
	ingress.Spec.TLS[0].Hosts = nil
	ingress.Spec.Rules[0].HTTP.Paths[0].Backend.Service.Name = "other"

	assert.Equal(t, []string{
		`the Ingress is in namespace "other", want the app namespace "default"`,
		`the Ingress does not have exactly one rule, for the host "fleet.example.com"`,
		`the TLS of the Ingress does not cover exactly the host "fleet.example.com"`,
		`the Ingress does not send every path to the port http of the Service "` + testName + `-public"`,
	}, checkEnabled(render(t, c, public.all()...), testKinds, true))
}

func TestCheckDisabledReportsEachAppObject(t *testing.T) {
	t.Parallel()

	operator := &corev1.ServiceAccount{
		TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "ServiceAccount"},
		ObjectMeta: metav1.ObjectMeta{Name: "verify-camunda-operator-controller-manager"},
	}
	objects := render(t, validChart(), operator)

	problems := checkDisabled(objects)

	assert.Len(t, problems, 10, "each object of the app, and not the operator ServiceAccount")
	assert.Empty(t, checkDisabled(objects[10:]))
}
