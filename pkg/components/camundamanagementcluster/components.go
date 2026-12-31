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

package camundamanagementcluster

import (
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/deployment"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/workloadmutations"
)

// Built is what Build returns.
type Built struct {
	// Components is every component, in reconcile order.
	Components []*component.Component
	// Ready are the components that the Ready condition aggregates over.
	Ready []*component.Component
	// Budgets are the PodDisruptionBudgets of the workloads. Their components
	// are in Ready and not in Components.
	Budgets disruptionbudget.Budgets

	// budgetWorkloads are the workloads that a builder hands to the
	// PodDisruptionBudgets.
	budgetWorkloads []disruptionbudget.Workload
}

// The probe timings of the management plane. The startup probe allows five
// minutes, which covers the first start, where Management Identity, Web
// Modeler, and Hub migrate their database schema, and readiness and liveness
// poll only after it passes.
const (
	startupFailureThreshold int32 = 60
	startupPeriodSeconds    int32 = 5
	readinessPeriodSeconds  int32 = 10
	livenessPeriodSeconds   int32 = 10
)

// builders render the components of the management plane, in reconcile order:
// the copied and the generated Secrets first, because the workloads mount
// them, and the ServiceAccounts that the workloads run under, then Keycloak,
// whose operator writes the Secret that Management Identity signs in with,
// then one entry per remaining workload. A builder
// reports which of its components take part in Ready, so that a component the
// spec turned off still reconciles and deletes what it left behind without
// its Disabled reason becoming the reason of the whole management plane. This
// list is the extension point of the package.
var builders = []func(Input) (Built, error){
	mirroredSecretComponent,
	secretsComponents,
	serviceAccountsComponents,
	keycloakComponents,
	identityComponents,
	consoleComponents,
	webModelerComponents,
	hubComponents,
}

// Build renders every component of one management plane, in reconcile order.
func Build(in Input) (Built, error) {
	var built Built
	for _, build := range builders {
		rendered, err := build(in)
		if err != nil {
			return Built{}, err
		}
		built.Components = append(built.Components, rendered.Components...)
		built.Ready = append(built.Ready, rendered.Ready...)
		built.budgetWorkloads = append(built.budgetWorkloads, rendered.budgetWorkloads...)
	}

	budgets, err := disruptionbudget.Build(built.budgetWorkloads, in.OtherBudgets)
	if err != nil {
		return Built{}, err
	}
	built.Ready = append(built.Ready, budgets.Components...)
	built.Budgets = budgets

	return built, nil
}

func (in Input) buildDeployment(
	comp string,
	object *appsv1.Deployment,
	mutations ...deployment.Mutation,
) (*deployment.Resource, error) {
	workload := in.workload(comp)
	container := &object.Spec.Template.Spec.Containers[0]
	if in.Cluster.Spec.ReleaseRef != "" && len(workload.ExtraEnv) > 0 {
		// The container editor replaces variables in place. A generated variable
		// can then precede a dependency that its override introduces.
		env, cycle := mergeReleaseEnv(container.Env, workload.ExtraEnv)
		if cycle != "" {
			return nil, &conditions.PreCheckFailure{
				Reason:  v1.ReasonInvalidReference,
				Message: comp + ": circular variable reference involving " + cycle,
			}
		}
		container.Env = env
		workload.ExtraEnv = nil
	}

	return deployment.NewBuilder(object).
		WithMutation(workloadmutations.Mutations(workload, container.Name)...).
		WithMutation(mutations...).
		Build()
}

// budgetWorkload describes the workload comp, which is called name, to its
// PodDisruptionBudget. podLabels are the labels that the operator sets on the
// pods. The labels of the workload block join them.
func budgetWorkload(
	in Input,
	comp, name string,
	podLabels map[string]string,
	runs bool,
) disruptionbudget.Workload {
	spec := in.workload(comp)
	budgetSpec := spec.PodDisruptionBudget
	selector := discoveryLabels(in, comp)
	if keycloak := in.Cluster.Spec.IdentityProvider.Keycloak; comp == ComponentKeycloak && keycloak != nil {
		budgetSpec = keycloak.PodDisruptionBudget
		// The pods of a KeycloakRealmImport carry the discovery labels too.
		selector[keycloakAppLabel] = keycloakApp
	}

	return disruptionbudget.Workload{
		Namespace: in.Cluster.Namespace,
		Name:      name,
		Labels:    managedLabels(in, comp),
		Selector:  selector,
		PodLabels: labels.Merge(spec.PodLabels, podLabels),
		Runs:      runs,
		Replicas:  in.replicas(comp),
		Spec:      budgetSpec,
	}
}

// managedLabels returns the labels of an object that the operator applies for
// a component of the management plane.
func managedLabels(in Input, comp string) map[string]string {
	return labels.Managed(labels.ManagementCluster(in.Cluster.Name), comp)
}

// discoveryLabels returns the labels of the pods and the selectors of a
// component.
func discoveryLabels(in Input, comp string) map[string]string {
	return labels.Discovery(labels.ManagementCluster(in.Cluster.Name), comp)
}

// podTemplate returns the base pod template of the workload comp: the
// discovery labels, the config hash, what the ServiceAccount of the pods asks
// for, and the container.
func podTemplate(in Input, comp string, container corev1.Container) corev1.PodTemplateSpec {
	_, accountAnnotations := podAccountMetadata(in.Cluster, comp)

	return corev1.PodTemplateSpec{
		ObjectMeta: metav1.ObjectMeta{
			Labels: podLabels(in, comp),
			Annotations: labels.Merge(
				accountAnnotations, map[string]string{ConfigHashAnnotation: ConfigHash(in, comp)},
			),
		},
		Spec: corev1.PodSpec{
			ServiceAccountName: PodServiceAccountName(in.Cluster, comp),
			Containers:         []corev1.Container{container},
		},
	}
}

// podLabels returns the labels that the operator sets on the pods of the
// workload comp.
func podLabels(in Input, comp string) map[string]string {
	accountLabels, _ := podAccountMetadata(in.Cluster, comp)

	return labels.Merge(accountLabels, discoveryLabels(in, comp))
}

// probe builds an HTTP probe on a health endpoint of a named port. A zero
// failureThreshold keeps the Kubernetes default.
func probe(port, path string, periodSeconds, failureThreshold int32) *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{
			Path: path,
			Port: intstr.FromString(port),
		}},
		PeriodSeconds:    periodSeconds,
		FailureThreshold: failureThreshold,
	}
}

// secretSource builds the source of an environment variable that reads one key
// of a Secret in the pod's namespace. Every reference in Input already points
// at a Secret of that namespace, because the controller copies the ones that
// live elsewhere.
func secretSource(name, key string) *corev1.EnvVarSource {
	return &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: name},
		Key:                  key,
	}}
}

// configMapSource builds the source of an environment variable that reads one
// key of a ConfigMap in the pod's namespace.
func configMapSource(name, key string) *corev1.EnvVarSource {
	return &corev1.EnvVarSource{ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: name},
		Key:                  key,
	}}
}
