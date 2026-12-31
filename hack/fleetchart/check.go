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
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

const (
	// componentLabel and componentValue mark each object of the app.
	componentLabel = "app.kubernetes.io/component"
	componentValue = "fleet-manager"
	// settingsConfigMap holds the settings of the app (contract 6.1, CL9).
	settingsConfigMap = "fleet-manager-settings"
	// classSettingsSuffix ends the names of the ClusterRole and the
	// ClusterRoleBinding that let the app read the settings objects of
	// database classes of plugins.
	classSettingsSuffix = "-class-settings"
	// classSettingsLabel marks a ClusterRole of a plugin chart that the
	// ClusterRole for class settings aggregates.
	classSettingsLabel = "fleet.camunda.io/read-class-settings"
	// forClassSettings ends the kind of an object of the class settings in
	// a message.
	forClassSettings = " for class settings"
	// appPort is the port of the server in the pod, and portName is its name
	// in the pod and on the Service.
	appPort  = 3000
	portName = "http"
	// clientSecretVariable holds the client secret of the login, and
	// clientSecretKey is its key in the Secret of the user.
	clientSecretVariable = "FLEET_AUTH_CLIENT_SECRET"
	clientSecretKey      = "client-secret"
	// loginLabel is on the pod only with login. publicSuffix ends the names
	// of the Service and the NetworkPolicy that lead traffic from outside to
	// a pod with that label.
	loginLabel   = "fleet.camunda.io/login"
	publicSuffix = "-public"
	// externalURLVariable holds the address that people open.
	externalURLVariable = "FLEET_EXTERNAL_URL"
)

// loginVariables are empty in a render without login.
var loginVariables = []string{
	externalURLVariable,
	"FLEET_AUTH_ISSUER_URL",
	"FLEET_AUTH_CLIENT_ID",
	"FLEET_AUTH_ADMIN_GROUP",
	"FLEET_AUTH_CLUSTER_MANAGER_GROUP",
}

// defaultedVariables have a value in every render.
var defaultedVariables = []string{"FLEET_AUTH_GROUPS_CLAIM", "FLEET_AUTH_SCOPES"}

// chart holds the objects of the app in one render, one of each kind.
type chart struct {
	deployment         appsv1.Deployment
	service            corev1.Service
	serviceAccount     corev1.ServiceAccount
	clusterRole        rbacv1.ClusterRole
	clusterRoleBinding rbacv1.ClusterRoleBinding
	role               rbacv1.Role
	roleBinding        rbacv1.RoleBinding
	networkPolicy      networkingv1.NetworkPolicy
	// classSettingsRole aggregates the ClusterRoles of plugin charts that
	// grant a read of a settings kind, and classSettingsBinding binds it.
	classSettingsRole    rbacv1.ClusterRole
	classSettingsBinding rbacv1.ClusterRoleBinding
	// The public objects are the exception to one of each kind: a render
	// without login has none.
	publicServices []corev1.Service
	publicPolicies []networkingv1.NetworkPolicy
	ingresses      []networkingv1.Ingress
}

// checkEnabled returns a problem for each rule of the app that the render
// breaks. kinds are the operator kinds that the app must read. login says
// that the render set every login value and the Ingress.
func checkEnabled(objects []*unstructured.Unstructured, kinds []groupResource, login bool) []string {
	for _, o := range objects {
		if o.GetKind() == "ConfigMap" && o.GetName() == settingsConfigMap {
			return []string{
				"the chart renders the ConfigMap fleet-manager-settings, so an upgrade would overwrite the settings of the admin",
			}
		}
	}

	c, problems := collect(objects)
	if len(problems) > 0 {
		return problems
	}
	problems = append(problems, checkWorkload(c)...)
	problems = append(problems, checkBindings(c)...)
	problems = append(problems, checkClusterRole(c.clusterRole.Rules, kinds)...)
	problems = append(problems, checkClassSettings(c)...)
	problems = append(problems, checkSettingsRole(c.role.Rules)...)

	problems = append(problems, checkLoginVariables(c, login)...)
	problems = append(problems, checkNetwork(c)...)
	problems = append(problems, checkPublicAccess(c, login)...)

	return append(problems, checkIngress(c, login)...)
}

// collect converts the objects of the app into a chart. It returns a problem
// for each kind that the render does not hold exactly once, except the public
// objects. A ClusterRole and a ClusterRoleBinding whose names end with
// classSettingsSuffix count as the objects of the class settings.
func collect(objects []*unstructured.Unstructured) (chart, []string) {
	var c chart
	targets := map[string]any{
		"Deployment":                            &c.deployment,
		"Service":                               &c.service,
		"ServiceAccount":                        &c.serviceAccount,
		"ClusterRole":                           &c.clusterRole,
		"ClusterRoleBinding":                    &c.clusterRoleBinding,
		"Role":                                  &c.role,
		"RoleBinding":                           &c.roleBinding,
		"NetworkPolicy":                         &c.networkPolicy,
		"ClusterRole" + forClassSettings:        &c.classSettingsRole,
		"ClusterRoleBinding" + forClassSettings: &c.classSettingsBinding,
	}
	found := map[string]int{}
	var problems []string
	for _, o := range objects {
		if isApp(o) {
			public, err := c.collectPublic(o)
			if err != nil {
				problems = append(problems, fmt.Sprintf("%s %s: %v", o.GetKind(), o.GetName(), err))
			}
			if public {
				continue
			}
		}
		key := o.GetKind()
		if strings.HasSuffix(o.GetName(), classSettingsSuffix) {
			key += forClassSettings
		}
		target, ok := targets[key]
		if !ok || !isApp(o) {
			continue
		}
		found[key]++
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(o.Object, target); err != nil {
			problems = append(problems, fmt.Sprintf("%s %s: %v", o.GetKind(), o.GetName(), err))
		}
	}
	for _, kind := range slices.Sorted(maps.Keys(targets)) {
		if found[kind] != 1 {
			problems = append(problems, fmt.Sprintf("want one %s of the fleet manager, found %d", kind, found[kind]))
		}
	}

	return c, problems
}

// collectPublic adds o to the public objects of c, and reports whether o is one.
func (c *chart) collectPublic(o *unstructured.Unstructured) (bool, error) {
	converter := runtime.DefaultUnstructuredConverter
	named := strings.HasSuffix(o.GetName(), publicSuffix)
	switch {
	case o.GetKind() == "Ingress":
		c.ingresses = append(c.ingresses, networkingv1.Ingress{})
		return true, converter.FromUnstructured(o.Object, &c.ingresses[len(c.ingresses)-1])
	case o.GetKind() == "Service" && named:
		c.publicServices = append(c.publicServices, corev1.Service{})
		return true, converter.FromUnstructured(o.Object, &c.publicServices[len(c.publicServices)-1])
	case o.GetKind() == "NetworkPolicy" && named:
		c.publicPolicies = append(c.publicPolicies, networkingv1.NetworkPolicy{})
		return true, converter.FromUnstructured(o.Object, &c.publicPolicies[len(c.publicPolicies)-1])
	}

	return false, nil
}

func isApp(o *unstructured.Unstructured) bool {
	return o.GetLabels()[componentLabel] == componentValue
}

func checkWorkload(c chart) []string {
	var problems []string
	pod := c.deployment.Spec.Template.Spec
	if pod.SecurityContext == nil || !ptr.Deref(pod.SecurityContext.RunAsNonRoot, false) {
		problems = append(problems, "the fleet manager pod does not set runAsNonRoot: true")
	}
	if pod.ServiceAccountName != c.serviceAccount.Name {
		problems = append(
			problems,
			fmt.Sprintf("the pod runs as ServiceAccount %q, want %q", pod.ServiceAccountName, c.serviceAccount.Name),
		)
	}
	if c.service.Spec.Type != "" && c.service.Spec.Type != corev1.ServiceTypeClusterIP {
		problems = append(problems, fmt.Sprintf("the Service has type %s, want ClusterIP", c.service.Spec.Type))
	}
	if len(pod.Containers) != 1 {
		return append(problems, fmt.Sprintf("the pod has %d containers, want 1", len(pod.Containers)))
	}

	container := pod.Containers[0]
	// The kubelet sets HOSTNAME to the pod name, and the standalone server
	// binds to HOSTNAME. kubectl port-forward connects to localhost.
	if !slices.Contains(container.Env, corev1.EnvVar{Name: "HOSTNAME", Value: "0.0.0.0"}) {
		problems = append(
			problems,
			"the container does not set HOSTNAME=0.0.0.0, so kubectl port-forward cannot reach the server",
		)
	}
	if container.SecurityContext == nil || !ptr.Deref(container.SecurityContext.ReadOnlyRootFilesystem, false) {
		return append(problems, "the container does not set readOnlyRootFilesystem: true")
	}
	for _, path := range []string{"/app/.next/cache", "/tmp"} {
		mounted := slices.ContainsFunc(container.VolumeMounts, func(m corev1.VolumeMount) bool {
			return m.MountPath == path
		})
		if !mounted {
			problems = append(problems, "the container has a read-only root file system and no volume at "+path)
		}
	}

	return problems
}

func checkBindings(c chart) []string {
	var problems []string
	account := rbacv1.Subject{
		Kind:      rbacv1.ServiceAccountKind,
		Name:      c.serviceAccount.Name,
		Namespace: c.serviceAccount.Namespace,
	}
	if ref := c.clusterRoleBinding.RoleRef; ref.Kind != "ClusterRole" || ref.Name != c.clusterRole.Name {
		problems = append(
			problems,
			fmt.Sprintf(
				"the ClusterRoleBinding refers to %s %q, want ClusterRole %q",
				ref.Kind,
				ref.Name,
				c.clusterRole.Name,
			),
		)
	}
	if !slices.Contains(c.clusterRoleBinding.Subjects, account) {
		problems = append(problems, "the ClusterRoleBinding does not bind the ServiceAccount of the app")
	}
	if ref := c.roleBinding.RoleRef; ref.Kind != "Role" || ref.Name != c.role.Name {
		problems = append(
			problems,
			fmt.Sprintf("the RoleBinding refers to %s %q, want Role %q", ref.Kind, ref.Name, c.role.Name),
		)
	}
	if !slices.Contains(c.roleBinding.Subjects, account) {
		problems = append(problems, "the RoleBinding does not bind the ServiceAccount of the app")
	}
	for kind, namespace := range map[string]string{
		"Role":           c.role.Namespace,
		"RoleBinding":    c.roleBinding.Namespace,
		"ServiceAccount": c.serviceAccount.Namespace,
		"NetworkPolicy":  c.networkPolicy.Namespace,
	} {
		if namespace != c.deployment.Namespace {
			problems = append(
				problems,
				fmt.Sprintf(
					"the %s is in namespace %q, want the app namespace %q",
					kind,
					namespace,
					c.deployment.Namespace,
				),
			)
		}
	}
	slices.Sort(problems)

	return problems
}

func checkClusterRole(rules []rbacv1.PolicyRule, kinds []groupResource) []string {
	required := slices.Clone(appRules)
	for _, k := range kinds {
		required = append(required, grant{k.group, k.resource, readVerbs})
	}

	var problems []string
	for _, g := range required {
		for _, verb := range g.verbs {
			if !allows(rules, g.group, g.resource, verb, "") {
				problems = append(
					problems,
					fmt.Sprintf("the ClusterRole does not allow %s on %s", verb, qualified(g.group, g.resource)),
				)
			}
		}
	}
	for _, r := range rules {
		if slices.Contains(r.APIGroups, "*") || slices.Contains(r.Resources, "*") || slices.Contains(r.Verbs, "*") {
			problems = append(
				problems,
				fmt.Sprintf(
					"the ClusterRole has a wildcard rule on apiGroups %v, resources %v, verbs %v",
					r.APIGroups,
					r.Resources,
					r.Verbs,
				),
			)
		}
		if slices.Contains(r.APIGroups, "") && slices.Contains(r.Resources, "configmaps") {
			problems = append(
				problems,
				"the ClusterRole grants ConfigMaps, but the settings rules belong in the Role of the app namespace",
			)
		}
	}
	for _, denied := range deniedRules {
		for _, verb := range denied.verbs {
			if grantsAny(rules, denied.group, denied.resource, verb) {
				problems = append(
					problems,
					fmt.Sprintf(
						"the ClusterRole allows %s on %s, %s",
						verb,
						qualified(denied.group, denied.resource),
						denied.reason,
					),
				)
			}
		}
	}

	return problems
}

// allows reports whether a rule grants verb on resource of group. A rule
// with resourceNames counts only when name is one of them. Pass an empty name
// to ask for a rule that covers every name.
func allows(rules []rbacv1.PolicyRule, group, resource, verb, name string) bool {
	return slices.ContainsFunc(rules, func(r rbacv1.PolicyRule) bool {
		if !slices.Contains(r.APIGroups, group) || !slices.Contains(r.Resources, resource) ||
			!slices.Contains(r.Verbs, verb) {
			return false
		}

		return len(r.ResourceNames) == 0 || (name != "" && slices.Contains(r.ResourceNames, name))
	})
}

// grantsAny reports whether a rule grants verb on resource of group, for
// every name or for some names.
func grantsAny(rules []rbacv1.PolicyRule, group, resource, verb string) bool {
	return slices.ContainsFunc(rules, func(r rbacv1.PolicyRule) bool {
		return slices.Contains(r.APIGroups, group) && slices.Contains(r.Resources, resource) &&
			slices.Contains(r.Verbs, verb)
	})
}

// qualified writes a resource as kubectl does, such as
// environments.fleet.camunda.io, or pods for the core group.
func qualified(group, resource string) string {
	if group == "" {
		return resource
	}

	return resource + "." + group
}

// checkClassSettings returns a problem when the ClusterRole for class
// settings grants a rule of its own, does not aggregate the ClusterRoles
// with classSettingsLabel, or is not bound to the ServiceAccount of the app.
func checkClassSettings(c chart) []string {
	var problems []string
	role := c.classSettingsRole
	if len(role.Rules) > 0 {
		problems = append(
			problems,
			"the ClusterRole for class settings has rules of its own, want only aggregated rules",
		)
	}

	// Another selector, an empty one above all, would add the rules of
	// other ClusterRoles, such as cluster-admin, to the app.
	want := []metav1.LabelSelector{{MatchLabels: map[string]string{classSettingsLabel: "true"}}}
	if role.AggregationRule == nil ||
		!equality.Semantic.DeepEqual(role.AggregationRule.ClusterRoleSelectors, want) {
		problems = append(
			problems,
			fmt.Sprintf(
				"the ClusterRole for class settings must aggregate only the label %s: \"true\"",
				classSettingsLabel,
			),
		)
	}

	binding := c.classSettingsBinding
	if ref := binding.RoleRef; ref.Kind != "ClusterRole" || ref.Name != role.Name {
		problems = append(
			problems,
			fmt.Sprintf(
				"the ClusterRoleBinding for class settings refers to %s %q, want ClusterRole %q",
				ref.Kind,
				ref.Name,
				role.Name,
			),
		)
	}
	account := rbacv1.Subject{
		Kind:      rbacv1.ServiceAccountKind,
		Name:      c.serviceAccount.Name,
		Namespace: c.serviceAccount.Namespace,
	}
	if !slices.Contains(binding.Subjects, account) {
		problems = append(
			problems,
			"the ClusterRoleBinding for class settings does not bind the ServiceAccount of the app",
		)
	}

	return problems
}

func checkSettingsRole(rules []rbacv1.PolicyRule) []string {
	var problems []string
	if !allows(rules, "", "configmaps", "create", "") {
		problems = append(problems, "the Role does not allow create on configmaps")
	}
	for _, verb := range []string{"get", "update", "patch"} {
		if !allows(rules, "", "configmaps", verb, settingsConfigMap) {
			problems = append(
				problems,
				fmt.Sprintf("the Role does not allow %s on the ConfigMap %s", verb, settingsConfigMap),
			)
		}
		if allows(rules, "", "configmaps", verb, "") {
			problems = append(
				problems,
				fmt.Sprintf("the Role allows %s on every ConfigMap, want only %s", verb, settingsConfigMap),
			)
		}
	}

	return problems
}

// checkLoginVariables returns a problem for each login variable that the
// container does not set, or that has a value without login or none with
// login. The client secret must come from a Secret, so that the render and
// the Helm release never hold it.
func checkLoginVariables(c chart, login bool) []string {
	var problems []string
	for _, name := range loginVariables {
		v := variable(c, name)
		switch {
		case v == nil:
			problems = append(problems, "the container does not set "+name)
		case login && v.Value == "":
			problems = append(problems, fmt.Sprintf("the container sets no value for %s with login", name))
		case !login && *v != (corev1.EnvVar{Name: name}):
			problems = append(problems, fmt.Sprintf("the container sets %s without login", name))
		}
	}

	secret := variable(c, clientSecretVariable)
	switch {
	case secret == nil:
		problems = append(problems, "the container does not set "+clientSecretVariable)
	case login && !fromClientSecretKey(secret):
		problems = append(
			problems,
			fmt.Sprintf("%s does not come from the key %s of a Secret", clientSecretVariable, clientSecretKey),
		)
	case !login && *secret != (corev1.EnvVar{Name: clientSecretVariable}):
		problems = append(problems, fmt.Sprintf("the container sets %s without login", clientSecretVariable))
	}

	for _, name := range defaultedVariables {
		if v := variable(c, name); v == nil || v.Value == "" {
			problems = append(problems, "the container sets no value for "+name)
		}
	}

	return problems
}

// variable returns the environment variable called name of the app
// container, or nil.
func variable(c chart, name string) *corev1.EnvVar {
	for _, container := range c.deployment.Spec.Template.Spec.Containers {
		for _, v := range container.Env {
			if v.Name == name {
				return &v
			}
		}
	}

	return nil
}

func fromClientSecretKey(v *corev1.EnvVar) bool {
	return v.Value == "" && v.ValueFrom != nil && v.ValueFrom.SecretKeyRef != nil &&
		v.ValueFrom.SecretKeyRef.Name != "" && v.ValueFrom.SecretKeyRef.Key == clientSecretKey
}

// checkNetwork returns a problem when the policy of each pod allows traffic,
// with login too: only the public policy allows it.
func checkNetwork(c chart) []string {
	policy := c.networkPolicy.Spec
	var problems []string
	selector, err := metav1.LabelSelectorAsSelector(&policy.PodSelector)
	if err != nil || selector.Empty() || !selector.Matches(labels.Set(c.deployment.Spec.Template.Labels)) {
		problems = append(problems, "the NetworkPolicy does not select the fleet manager pod")
	}
	if !slices.Contains(policy.PolicyTypes, networkingv1.PolicyTypeIngress) {
		problems = append(problems, "the NetworkPolicy does not have the policy type Ingress")
	}
	if len(policy.Ingress) > 0 {
		problems = append(problems, "the NetworkPolicy allows ingress, want none")
	}

	return problems
}

// checkPublicAccess returns a problem when traffic from outside can lead to a
// pod without login. During an upgrade that turns login on or off, a pod of
// each kind can run.
func checkPublicAccess(c chart, login bool) []string {
	var problems []string
	want := 0
	if login {
		want = 1
	}
	if _, ok := c.deployment.Spec.Template.Labels[loginLabel]; ok && !login {
		problems = append(problems, fmt.Sprintf("the pod has the label %s without login", loginLabel))
	}
	if len(c.publicServices) != want {
		problems = append(problems, fmt.Sprintf("want %d public Services, found %d", want, len(c.publicServices)))
	}
	if len(c.publicPolicies) != want {
		problems = append(
			problems,
			fmt.Sprintf("want %d public NetworkPolicies, found %d", want, len(c.publicPolicies)),
		)
	}
	if !login || len(problems) > 0 {
		return problems
	}

	if namespace := c.publicServices[0].Namespace; namespace != c.deployment.Namespace {
		problems = append(
			problems,
			fmt.Sprintf(
				"the public Service is in namespace %q, want the app namespace %q",
				namespace,
				c.deployment.Namespace,
			),
		)
	}
	service := c.publicServices[0].Spec
	if service.Type != "" && service.Type != corev1.ServiceTypeClusterIP {
		problems = append(problems, fmt.Sprintf("the public Service has type %s, want ClusterIP", service.Type))
	}
	if !selectsOnlyLogin(c, labels.SelectorFromSet(service.Selector)) {
		problems = append(problems, "the public Service does not select only a fleet manager pod with login")
	}
	if !leadsToApp(c, service.Ports) {
		problems = append(
			problems,
			fmt.Sprintf(
				"the public Service does not lead from its port %s, %d, to the port of the app",
				portName,
				appPort,
			),
		)
	}

	policy := c.publicPolicies[0].Spec
	selector, err := metav1.LabelSelectorAsSelector(&policy.PodSelector)
	if err != nil || !selectsOnlyLogin(c, selector) {
		problems = append(problems, "the public NetworkPolicy does not select only a fleet manager pod with login")
	}
	allowed := []networkingv1.NetworkPolicyIngressRule{{
		Ports: []networkingv1.NetworkPolicyPort{{
			Protocol: new(corev1.ProtocolTCP),
			Port:     new(intstr.FromInt32(appPort)),
		}},
	}}
	if !equality.Semantic.DeepEqual(policy.Ingress, allowed) {
		problems = append(
			problems,
			fmt.Sprintf("the public NetworkPolicy does not allow exactly the port %d from every source", appPort),
		)
	}

	return problems
}

// selectsOnlyLogin reports whether the selector matches the pod of c, and has
// each label of the Deployment selector and loginLabel. A selector with fewer
// labels can match a pod of another release.
func selectsOnlyLogin(c chart, selector labels.Selector) bool {
	spec := c.deployment.Spec
	if spec.Selector == nil {
		return false
	}

	want := map[string]string{loginLabel: "true"}
	maps.Copy(want, spec.Selector.MatchLabels)

	return selector.String() == labels.SelectorFromSet(want).String() &&
		selector.Matches(labels.Set(spec.Template.Labels))
}

func leadsToApp(c chart, ports []corev1.ServicePort) bool {
	want := []corev1.ServicePort{{Name: portName, Port: appPort, TargetPort: intstr.FromString(portName)}}
	named := func(container corev1.Container) bool {
		return slices.ContainsFunc(container.Ports, func(p corev1.ContainerPort) bool {
			return p.Name == portName && p.ContainerPort == appPort
		})
	}

	return equality.Semantic.DeepEqual(ports, want) &&
		slices.ContainsFunc(c.deployment.Spec.Template.Spec.Containers, named)
}

// checkIngress returns a problem when a render without login has an Ingress,
// or when the Ingress of a render with login does not serve the host of the
// external URL, over TLS, from the public Service.
func checkIngress(c chart, login bool) []string {
	want := 0
	if login {
		want = 1
	}
	if len(c.ingresses) != want {
		return []string{fmt.Sprintf("want %d Ingresses of the fleet manager, found %d", want, len(c.ingresses))}
	}
	if !login {
		return nil
	}

	var problems []string
	var publicName string
	if len(c.publicServices) == 1 {
		publicName = c.publicServices[0].Name
	}
	ingress := c.ingresses[0]
	if ingress.Namespace != c.deployment.Namespace {
		problems = append(
			problems,
			fmt.Sprintf(
				"the Ingress is in namespace %q, want the app namespace %q",
				ingress.Namespace,
				c.deployment.Namespace,
			),
		)
	}

	host := externalHost(c)
	rules := ingress.Spec.Rules
	if len(rules) != 1 || rules[0].Host != host {
		problems = append(
			problems,
			fmt.Sprintf("the Ingress does not have exactly one rule, for the host %q", host),
		)
	}
	if tls := ingress.Spec.TLS; len(tls) != 1 || !slices.Equal(tls[0].Hosts, []string{host}) {
		problems = append(
			problems,
			fmt.Sprintf("the TLS of the Ingress does not cover exactly the host %q", host),
		)
	}

	paths := []networkingv1.HTTPIngressPath{{
		Path:     "/",
		PathType: new(networkingv1.PathTypePrefix),
		Backend: networkingv1.IngressBackend{
			Service: &networkingv1.IngressServiceBackend{
				Name: publicName,
				Port: networkingv1.ServiceBackendPort{Name: portName},
			},
		},
	}}
	if len(rules) != 1 || rules[0].HTTP == nil || !equality.Semantic.DeepEqual(rules[0].HTTP.Paths, paths) {
		problems = append(
			problems,
			fmt.Sprintf(
				"the Ingress does not send every path to the port %s of the Service %q",
				portName,
				publicName,
			),
		)
	}

	return problems
}

// externalHost returns the host of the external URL in lower case, as an
// Ingress needs it, without the port. It is empty when the URL is not valid.
func externalHost(c chart) string {
	v := variable(c, externalURLVariable)
	if v == nil {
		return ""
	}
	parsed, err := url.Parse(v.Value)
	if err != nil {
		return ""
	}

	return strings.ToLower(parsed.Hostname())
}

// checkDisabled returns a problem for each object of the app, found by its
// component label or by fleet-manager in its name.
func checkDisabled(objects []*unstructured.Unstructured) []string {
	var problems []string
	for _, o := range objects {
		if isApp(o) || strings.Contains(o.GetName(), componentValue) {
			problems = append(
				problems,
				fmt.Sprintf("%s %s renders with fleetManager.enabled=false", o.GetKind(), o.GetName()),
			)
		}
	}

	return problems
}
