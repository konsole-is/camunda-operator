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

package camundacluster

import (
	"fmt"

	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/deployment"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/service"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/serviceaccount"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/statefulset"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/disruptionbudget"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/servicemonitor"
)

// The container and port names of the rendered workloads.
const (
	// ContainerCamunda is the container of every unified process. A restore
	// and the version guard find the broker container of the live StatefulSet
	// by this name.
	ContainerCamunda = "camunda"
	// connectorsContainer is the container of the connectors runtime.
	connectorsContainer = "connectors"

	portNameGRPC       = "grpc"
	portNameHTTP       = "http"
	portNameManagement = "management"
	portNameCommand    = "command"
	portNameInternal   = "internal"
)

// The health endpoints (HealthConfigurationInitializer.java:58-61 for the
// unified binary on the management port; connector-runtime-bundle 8.9.7
// BOOT-INF/classes/application.properties for connectors on its HTTP port).
//
// The connectors runtime puts a different health indicator behind each group:
//
//	readiness = zeebeClient, processDefinitionImport
//	liveness  = zeebeClient
//	startup   = startupCheck
//
// Only startupCheck answers from the process itself. zeebeClient and
// processDefinitionImport both go over the network to the gateway, so they
// report the state of the cluster around the container as much as the state
// of the container.
const (
	healthStartupPath   = "/actuator/health/startup"
	healthReadinessPath = "/actuator/health/readiness"
	healthLivenessPath  = "/actuator/health/liveness"
)

// metricsPath is the Prometheus endpoint. The unified binary exposes every
// actuator endpoint on the management port and enables the prometheus one
// (dist/src/main/resources/application.properties:29,35-36); the connectors
// runtime exposes it under the same context path on its HTTP port (helm
// chart 14.8.3 templates/connectors/files/_application.yaml:12-17).
const metricsPath = "/actuator/prometheus"

// The probe timings of the unified processes. Kubernetes runs no readiness
// probe until a startup probe succeeds, so the boot of the JVM is measured
// against the budget of the startup probe rather than the readiness one.
const (
	startupFailureThreshold int32 = 60
	startupPeriodSeconds    int32 = 5
	readinessPeriodSeconds  int32 = 10
	livenessPeriodSeconds   int32 = 30
)

// camundaUID is the user and group of the camunda/camunda image
// (camunda.Dockerfile:154, USER 1001:1001) and of the connectors runtime
// (helm chart 14.8.3 values.yaml:2438 fsGroup, :2455 runAsUser).
const camundaUID int64 = 1001

// ProcessComponent is the ocf component of one process, together with the
// process it renders.
type ProcessComponent struct {
	Process   Process
	Component *component.Component
	// BudgetYield is the PodDisruptionBudget that takes the place of the one
	// of the process, or nil.
	BudgetYield *disruptionbudget.Yield
}

// namedPort is one port of a process, shared by the container and the
// Service.
type namedPort struct {
	name string
	port int32
}

// Build returns one component per process, in Resolve order, for every
// process of the cluster. The component of a disabled process is gated off:
// its reconcile deletes the workload, the Service, and the ServiceMonitor
// that an earlier topology created and reports Disabled. Only the components
// of enabled processes take part in Ready. The admin Secret and the mirrored
// Secrets are separate components, see AdminSecretComponent and
// MirroredSecretComponent. The zeebe component also carries the
// ServiceAccount of the cluster, so it exists before any pod references it:
// it is rendered when spec.serviceAccount is set or a referenced bucket
// derives a workload-identity annotation. The connectors component carries
// the ServiceAccount of the connectors when spec.connectors.serviceAccount
// is set. With create false, neither component renders its account. It
// only releases an account that it created before.
func Build(in Input) ([]ProcessComponent, error) {
	processes := Resolve(in.Effective)
	comps := make([]ProcessComponent, 0, len(processes))

	for _, p := range processes {
		budget, err := disruptionbudget.Build(budgetWorkload(in, p), in.OtherBudgets)
		if err != nil {
			return nil, fmt.Errorf("building %s component: %w", p.Component, err)
		}

		var comp *component.Component
		if p.Kind == ProcessStatefulSet {
			comp, err = zeebeComponent(in, p, budget)
		} else {
			comp, err = deploymentComponent(in, p, budget)
		}
		if err != nil {
			return nil, fmt.Errorf("building %s component: %w", p.Component, err)
		}
		comps = append(comps, ProcessComponent{Process: p, Component: comp, BudgetYield: budget.YieldsTo})
	}

	return comps, nil
}

// budgetWorkload describes the workload of p to its PodDisruptionBudget.
func budgetWorkload(in Input, p Process) disruptionbudget.Workload {
	return disruptionbudget.Workload{
		Namespace: in.Cluster.Namespace,
		Name:      WorkloadName(in.Cluster, p.Component),
		Labels:    managedLabels(in.Cluster, p.Component),
		Selector:  discoveryLabels(in.Cluster, p.Component),
		PodLabels: labels.Merge(userPodLabels(in, p), podLabels(in, p)),
		Runs:      p.Enabled,
		Replicas:  p.Replicas,
		Spec:      in.Effective.Workload(p.Component).PodDisruptionBudget,
	}
}

// zeebeComponent builds the brokers: the optional ServiceAccount, the
// StatefulSet, the headless Service, the client Service while the brokers
// run the gateway, the optional ServiceMonitor, and budget. It is gated on
// p.Enabled like every process component.
func zeebeComponent(in Input, p Process, budget disruptionbudget.Budget) (*component.Component, error) {
	account, err := serviceaccount.NewBuilder(serviceAccountFor(in)).Build()
	if err != nil {
		return nil, err
	}

	sts, err := statefulset.NewBuilder(zeebeStatefulSet(in, p)).
		WithMutation(statefulSetMutations(in, p)...).
		Build()
	if err != nil {
		return nil, err
	}

	svc, err := service.NewBuilder(serviceFor(in, p)).Build()
	if err != nil {
		return nil, err
	}

	client, err := service.NewBuilder(clientServiceFor(in, p)).Build()
	if err != nil {
		return nil, err
	}

	monitor, err := servicemonitor.NewBuilder(serviceMonitorFor(in, p)).Build()
	if err != nil {
		return nil, err
	}

	return component.NewComponentBuilder().
		WithName(p.Component).
		WithConditionType(component.ConditionType(p.ConditionType)).
		WithFeatureGate(feature.NewBooleanGate(p.Enabled)).
		WithResource(account, accountOptions(in.Effective.ServiceAccount, usesServiceAccount(in))...).
		WithResource(svc).
		// Gated, not excluded: a gateway that moves out of the brokers
		// deletes the Service that routed to them.
		WithResource(
			client,
			component.GatedBy(feature.NewBooleanGate(p.EmbeddedGateway)),
			component.DeleteOnlyIfOwned(),
		).
		IncludeWhen(
			in.ServiceMonitorSupported,
			func() component.Resource { return monitor },
			monitoringGate(in),
			component.DeleteOnlyIfOwned(),
		).
		// The workload goes after what its pods need, and the budget after
		// the workload: a budget that the API server refuses then never holds
		// back a change of the workload. The status relies on this order: it
		// counts the workload as applied when only the budget apply failed.
		WithResource(sts).
		WithResource(budget.Resource, budget.Options...).
		WithGracePeriod(in.GracePeriod).
		Suspend(in.Effective.Suspend).
		Build()
}

// accountOptions registers a ServiceAccount that the spec block account
// configures. With create true the operator owns the account. While used is
// false it deletes the account only when the account carries the owner
// reference of the cluster, so an account of the user with that name stays.
// With create false the account is the user's: the operator never applies or
// deletes it, and removes its owner reference from an account that it created
// before, so the account outlives the cluster.
func accountOptions(account *v1.ServiceAccountSpec, used bool) []component.ResourceOption {
	if !account.Creates() {
		return []component.ResourceOption{component.OrphanWhen(true)}
	}
	return []component.ResourceOption{component.GatedBy(feature.NewBooleanGate(used)), component.DeleteOnlyIfOwned()}
}

// serviceAccountFor renders the ServiceAccount of every workload pod except
// the connectors, with the annotations of clusterAccountAnnotations.
func serviceAccountFor(in Input) *corev1.ServiceAccount {
	return &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:        ServiceAccountName(in.Cluster, in.Effective),
			Namespace:   in.Cluster.Namespace,
			Labels:      managedLabels(in.Cluster, ComponentZeebe),
			Annotations: clusterAccountAnnotations(in),
		},
	}
}

// clusterAccountAnnotations returns the annotations of the cluster
// ServiceAccount: the workload-identity annotations that the referenced
// buckets derive, with the annotations of spec.serviceAccount merged over
// them, so an explicit user value on the same key wins. Nil when there are
// none.
func clusterAccountAnnotations(in Input) map[string]string {
	var user map[string]string
	if in.Effective.ServiceAccount != nil {
		user = in.Effective.ServiceAccount.Annotations
	}

	return nilWhenEmpty(labels.Merge(in.ServiceAccountAnnotations, user))
}

// nilWhenEmpty returns nil for an empty map, so a rendered object carries no
// empty annotations field.
func nilWhenEmpty(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return m
}

// managedLabels returns the labels of an object that the operator applies
// for a component.
func managedLabels(cluster *v1.CamundaCluster, comp string) map[string]string {
	return labels.Managed(labels.Cluster(cluster.Name), comp)
}

// zeebeStatefulSet renders the base broker StatefulSet: parallel pod
// management, a rolling update, the data volume claim template with the size
// and class of in.AppliedVolumeClaim (the effective ones when unset), the
// requested storage size annotation, and the default retention
// policy (the volumes go with the cluster; a scale-down always retains).
// statefulSetMutations layer the overrides on top.
func zeebeStatefulSet(in Input, p Process) *appsv1.StatefulSet {
	e := in.Effective
	storageSize := e.StorageSize()
	storageClassName := e.StorageClassName()

	claimSize, claimClass := storageSize, storageClassName
	if applied := in.AppliedVolumeClaim; applied != nil {
		claimClass = applied.StorageClassName
		if size, ok := applied.Resources.Requests[corev1.ResourceStorage]; ok {
			claimSize = size
		}
	}

	annotations := map[string]string{
		RequestedStorageSizeAnnotation: storageSize.String(),
		BrokerVersionAnnotation:        e.Version,
	}
	if storageClassName != nil {
		annotations[RequestedStorageClassAnnotation] = *storageClassName
	}

	template := podTemplate(in, p)
	template.Spec.Containers[0].VolumeMounts = append(
		[]corev1.VolumeMount{{Name: DataVolumeName, MountPath: DataMountPath}},
		template.Spec.Containers[0].VolumeMounts...,
	)

	return &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:        WorkloadName(in.Cluster, p.Component),
			Namespace:   in.Cluster.Namespace,
			Labels:      managedLabels(in.Cluster, p.Component),
			Annotations: annotations,
		},
		Spec: appsv1.StatefulSetSpec{
			Replicas:            new(p.Replicas),
			Selector:            &metav1.LabelSelector{MatchLabels: discoveryLabels(in.Cluster, p.Component)},
			ServiceName:         WorkloadName(in.Cluster, p.Component),
			PodManagementPolicy: appsv1.ParallelPodManagement,
			UpdateStrategy: appsv1.StatefulSetUpdateStrategy{
				Type: appsv1.RollingUpdateStatefulSetStrategyType,
			},
			PersistentVolumeClaimRetentionPolicy: &appsv1.StatefulSetPersistentVolumeClaimRetentionPolicy{
				WhenDeleted: appsv1.DeletePersistentVolumeClaimRetentionPolicyType,
				WhenScaled:  appsv1.RetainPersistentVolumeClaimRetentionPolicyType,
			},
			Template: template,
			VolumeClaimTemplates: []corev1.PersistentVolumeClaim{{
				ObjectMeta: metav1.ObjectMeta{
					Name:   DataVolumeName,
					Labels: discoveryLabels(in.Cluster, p.Component),
				},
				Spec: corev1.PersistentVolumeClaimSpec{
					AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
					StorageClassName: claimClass,
					Resources: corev1.VolumeResourceRequirements{
						Requests: corev1.ResourceList{corev1.ResourceStorage: claimSize},
					},
				},
			}},
		},
	}
}

// podTemplate renders the base pod template of a process: the discovery
// labels, the config hash annotation of the process, the container, the
// volumes of the rendered configuration, and the security context of the
// image user. The override surfaces (user pod metadata, resources,
// scheduling, the ServiceAccount) are mutations, see workloadMutations.
func podTemplate(in Input, p Process) corev1.PodTemplateSpec {
	r := render(in, p)

	return corev1.PodTemplateSpec{
		ObjectMeta: metav1.ObjectMeta{
			Labels:      podLabels(in, p),
			Annotations: map[string]string{ConfigHashAnnotation: configHash(in, p, r)},
		},
		Spec: corev1.PodSpec{
			ServiceAccountName: baseServiceAccountName(p),
			Containers:         []corev1.Container{container(in, p, r)},
			Volumes:            r.volumes,
			SecurityContext:    podSecurityContext(),
		},
	}
}

// podLabels returns the labels that the operator sets on the pods of p. The
// labels of the user join them in workloadMutations.
func podLabels(in Input, p Process) map[string]string {
	return labels.Merge(
		identityPodLabels(in, p),
		StoragePodLabels(in.Cluster.Name, in.Cluster.UID, in.Storage.Claim),
		discoveryLabels(in.Cluster, p.Component),
	)
}

// baseServiceAccountName returns the account that the pods of p name before
// MutationServiceAccount names their own. The API server copies
// serviceAccountName into the deprecated serviceAccount field and back, so
// an apply that drops the name keeps the old account. The connectors name
// the default account of the namespace instead, so that connectors that ran
// under the account of the cluster leave it.
func baseServiceAccountName(p Process) string {
	if p.Component == ComponentConnectors {
		return defaultServiceAccountName
	}
	return ""
}

// identityPodLabels returns the labels that bind the pods of p to the cloud
// identity of the ServiceAccount they run under. The connectors run under an
// account of their own, so the labels that the buckets derive never reach
// them.
func identityPodLabels(in Input, p Process) map[string]string {
	if p.Component == ComponentConnectors {
		return azureUseLabel(connectorsAccountAnnotations(in))
	}

	return labels.Merge(DerivedPodLabels(in.Backup, in.Documents), azureUseLabel(clusterAccountAnnotations(in)))
}

// azureUseLabel returns azure.workload.identity/use: "true" when annotations
// carry an Azure client ID, else nil. Azure binds a pod only when the pod
// carries the label and its account carries the client ID.
func azureUseLabel(annotations map[string]string) map[string]string {
	if _, ok := annotations[v1.AzureClientIDAnnotation]; !ok {
		return nil
	}

	return map[string]string{v1.AzureWorkloadIdentityUseLabel: "true"}
}

// ClusterAccountPodLabels returns the labels that a pod which runs under
// status.serviceAccountName of cluster needs for the identity that
// spec.serviceAccount annotates: azure.workload.identity/use when the
// annotations carry azure.workload.identity/client-id, else nil. The labels
// of a bucket identity are not part of it: the bucket contract gives those.
func ClusterAccountPodLabels(cluster *v1.CamundaCluster) map[string]string {
	if cluster.Spec.ServiceAccount == nil {
		return nil
	}

	return azureUseLabel(cluster.Spec.ServiceAccount.Annotations)
}

// StoragePodLabels returns the labels that find every pod that writes the
// backend of the storage claim named claim: the cluster name, the cluster
// UID, and the claim. A cluster that takes the backend over lists the pods of
// every other cluster by the claim, and tells its own pods apart by the UID.
// The name and the claim are bounded the way a label value demands.
func StoragePodLabels(cluster string, uid types.UID, claim string) map[string]string {
	return map[string]string{
		labels.ClusterKey:      labels.OwnerName(cluster),
		labels.ClusterUIDKey:   string(uid),
		labels.StorageClaimKey: labels.OwnerName(claim),
	}
}

// discoveryLabels returns the labels of the pods, the volume claims, and the
// selectors of a component.
func discoveryLabels(cluster *v1.CamundaCluster, comp string) map[string]string {
	return labels.Discovery(labels.Cluster(cluster.Name), comp)
}

// container renders the container of a process from the rendered
// configuration. The resources are a mutation, see workloadMutations.
func container(in Input, p Process, r rendered) corev1.Container {
	c := corev1.Container{
		Name:           containerName(p),
		Image:          Image(in, p),
		Command:        r.command,
		Env:            r.env,
		EnvFrom:        r.envFrom,
		Ports:          containerPorts(p),
		VolumeMounts:   r.mounts,
		StartupProbe:   probe(portNameManagement, healthStartupPath, startupPeriodSeconds, startupFailureThreshold),
		ReadinessProbe: probe(portNameManagement, healthReadinessPath, readinessPeriodSeconds, 0),
		LivenessProbe:  probe(portNameManagement, healthLivenessPath, livenessPeriodSeconds, 0),
	}

	if p.Component == ComponentConnectors {
		connectorsProbes(&c)
	}

	return c
}

// containerName returns the name of the container of a process: connectors
// for the connectors runtime, camunda for every unified process.
func containerName(p Process) string {
	if p.Component == ComponentConnectors {
		return connectorsContainer
	}
	return ContainerCamunda
}

func containerPorts(p Process) []corev1.ContainerPort {
	named := ports(p)
	result := make([]corev1.ContainerPort, 0, len(named))
	for _, np := range named {
		result = append(
			result,
			corev1.ContainerPort{Name: np.name, ContainerPort: np.port, Protocol: corev1.ProtocolTCP},
		)
	}
	return result
}

// ports returns the ports of a process: connectors serve HTTP only; the
// brokers serve command, internal, and management, plus gRPC and HTTP with an
// embedded gateway; the gateway and web application processes serve HTTP and
// management, plus gRPC for the gateway.
func ports(p Process) []namedPort {
	if p.Component == ComponentConnectors {
		return []namedPort{{portNameHTTP, PortHTTP}}
	}

	var result []namedPort
	if p.ServesGRPC {
		result = append(result, namedPort{portNameGRPC, PortGRPC})
	}
	if p.ServesHTTP {
		result = append(result, namedPort{portNameHTTP, PortHTTP})
	}
	if p.Kind == ProcessStatefulSet {
		result = append(result, namedPort{portNameCommand, PortCommand}, namedPort{portNameInternal, PortInternal})
	}
	return append(result, namedPort{portNameManagement, PortManagement})
}

// probe builds an HTTP probe on a named port. A zero failureThreshold keeps
// the Kubernetes default.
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

// connectorsProbes sets the probes of the connectors container. The runtime
// serves them on its HTTP port, not on a management port, and it groups its
// health indicators differently from the unified binary.
func connectorsProbes(c *corev1.Container) {
	// The startup group holds startupCheck alone. That group answers from the
	// process, so it reports when the runtime is up and says nothing about the
	// gateway.
	c.StartupProbe = probe(portNameHTTP, healthStartupPath, startupPeriodSeconds, startupFailureThreshold)
	c.ReadinessProbe = probe(portNameHTTP, healthReadinessPath, readinessPeriodSeconds, 0)
	// The liveness group of the runtime holds one indicator, zeebeClient, so
	// the probe reports whether the gateway answers, not whether the container
	// is healthy.
	c.LivenessProbe = nil
}

// podSecurityContext runs the pods as the image user 1001:1001, with the
// data volume owned by the same group.
func podSecurityContext() *corev1.PodSecurityContext {
	return &corev1.PodSecurityContext{
		RunAsUser:    new(camundaUID),
		RunAsGroup:   new(camundaUID),
		FSGroup:      new(camundaUID),
		RunAsNonRoot: new(true),
	}
}

// serviceFor renders the Service of a process. The zeebe Service is headless
// and publishes not-ready addresses, so the brokers find each other through
// the contact points before they are ready.
func serviceFor(in Input, p Process) *corev1.Service {
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      WorkloadName(in.Cluster, p.Component),
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in.Cluster, p.Component),
		},
		Spec: corev1.ServiceSpec{
			Selector: discoveryLabels(in.Cluster, p.Component),
			Ports:    servicePorts(ports(p)),
		},
	}

	if p.Kind == ProcessStatefulSet {
		svc.Spec.ClusterIP = corev1.ClusterIPNone
		svc.Spec.PublishNotReadyAddresses = true
	}

	return svc
}

// clientServiceFor renders the Service that routes reach the brokers through
// when the brokers run the gateway. It has a cluster IP and lists only ready
// brokers, unlike the headless broker Service. It carries the gRPC and HTTP
// ports and no management port.
func clientServiceFor(in Input, p Process) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ZeebeClientServiceName(in.Cluster),
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in.Cluster, p.Component),
		},
		Spec: corev1.ServiceSpec{
			Type:     corev1.ServiceTypeClusterIP,
			Selector: discoveryLabels(in.Cluster, p.Component),
			Ports:    servicePorts([]namedPort{{portNameGRPC, PortGRPC}, {portNameHTTP, PortHTTP}}),
		},
	}
}

func servicePorts(named []namedPort) []corev1.ServicePort {
	result := make([]corev1.ServicePort, 0, len(named))
	for _, np := range named {
		result = append(result, corev1.ServicePort{
			Name:       np.name,
			Port:       np.port,
			TargetPort: intstr.FromString(np.name),
			Protocol:   corev1.ProtocolTCP,
		})
	}
	return result
}

// serviceMonitorFor renders the ServiceMonitor that scrapes
// /actuator/prometheus on the management port of a unified process, or on
// the HTTP port of connectors, through its Service.
func serviceMonitorFor(in Input, p Process) *monitoringv1.ServiceMonitor {
	var userLabels, annotations map[string]string
	if m := in.Effective.Monitoring; m != nil && m.ServiceMonitor != nil {
		userLabels = m.ServiceMonitor.Labels
		annotations = m.ServiceMonitor.Annotations
	}

	port := portNameManagement
	if p.Component == ComponentConnectors {
		port = portNameHTTP
	}

	return &monitoringv1.ServiceMonitor{
		ObjectMeta: metav1.ObjectMeta{
			Name:        WorkloadName(in.Cluster, p.Component),
			Namespace:   in.Cluster.Namespace,
			Labels:      labels.Merge(userLabels, managedLabels(in.Cluster, p.Component)),
			Annotations: annotations,
		},
		Spec: monitoringv1.ServiceMonitorSpec{
			Selector:  metav1.LabelSelector{MatchLabels: discoveryLabels(in.Cluster, p.Component)},
			Endpoints: []monitoringv1.Endpoint{{Port: port, Path: metricsPath}},
		},
	}
}

// usesServiceAccount reports whether the pods run under a named
// ServiceAccount, whether or not the operator renders it. It is the gate form
// of PodServiceAccountName, which is the one rule: an annotation-less
// identity still binds the ServiceAccount by name on the cloud side, so the
// name the pods use is the documented principal and must exist and be
// referenced whenever a workload-identity bucket is.
func usesServiceAccount(in Input) bool {
	return PodServiceAccountName(in) != ""
}

// monitoringGate gates the ServiceMonitor on spec.monitoring.serviceMonitor.enabled.
func monitoringGate(in Input) component.ResourceOption {
	e := in.Effective
	enabled := e.Monitoring != nil && e.Monitoring.ServiceMonitor != nil && e.Monitoring.ServiceMonitor.Enabled
	return component.GatedBy(feature.NewBooleanGate(enabled))
}

// deploymentComponent builds a Deployment-backed process (the gateway, a web
// application, or connectors): the ServiceAccount that the operator creates
// for the connectors, the Deployment, its Service, the optional
// ServiceMonitor, and budget. It is gated on p.Enabled, so an embedded or
// disabled process deletes its resources.
func deploymentComponent(in Input, p Process, budget disruptionbudget.Budget) (*component.Component, error) {
	account, err := serviceaccount.NewBuilder(connectorsServiceAccountFor(in)).Build()
	if err != nil {
		return nil, err
	}

	workload, err := deployment.NewBuilder(deploymentFor(in, p)).
		WithMutation(deploymentMutations(in, p)...).
		Build()
	if err != nil {
		return nil, err
	}

	svc, err := service.NewBuilder(serviceFor(in, p)).Build()
	if err != nil {
		return nil, err
	}

	monitor, err := servicemonitor.NewBuilder(serviceMonitorFor(in, p)).Build()
	if err != nil {
		return nil, err
	}

	return component.NewComponentBuilder().
		WithName(p.Component).
		WithConditionType(component.ConditionType(p.ConditionType)).
		WithFeatureGate(feature.NewBooleanGate(p.Enabled)).
		// Only the connectors run under an account of their own.
		IncludeWhen(
			p.Component == ComponentConnectors && registersConnectorsServiceAccount(in),
			func() component.Resource { return account },
			accountOptions(in.Effective.ConnectorsServiceAccount(), true)...,
		).
		WithResource(svc, component.DeleteOnlyIfOwned()).
		IncludeWhen(
			in.ServiceMonitorSupported,
			func() component.Resource { return monitor },
			monitoringGate(in),
			component.DeleteOnlyIfOwned(),
		).
		// In this order for the reasons zeebeComponent gives.
		WithResource(workload, component.DeleteOnlyIfOwned()).
		WithResource(budget.Resource, budget.Options...).
		WithGracePeriod(in.GracePeriod).
		Suspend(in.Effective.Suspend).
		Build()
}

// registersConnectorsServiceAccount reports whether the connectors component
// registers the connectors ServiceAccount: while the connectors run under it,
// and with create false also while connectors are off, as one edit can turn
// them off and switch create. While connectors are off, no check keeps the
// connectors account apart from the cluster account, so an account with the
// name of the cluster account is not registered: its release would remove the
// owner reference that the cluster component sets.
func registersConnectorsServiceAccount(in Input) bool {
	if PodConnectorsServiceAccountName(in) != "" {
		return true
	}

	return !in.Effective.ConnectorsServiceAccount().Creates() &&
		ConnectorsServiceAccountName(in.Cluster, in.Effective) != ServiceAccountName(in.Cluster, in.Effective)
}

// connectorsServiceAccountFor renders the ServiceAccount of the connectors.
// It carries the annotations of connectors.serviceAccount only.
func connectorsServiceAccountFor(in Input) *corev1.ServiceAccount {
	return &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:        ConnectorsServiceAccountName(in.Cluster, in.Effective),
			Namespace:   in.Cluster.Namespace,
			Labels:      managedLabels(in.Cluster, ComponentConnectors),
			Annotations: connectorsAccountAnnotations(in),
		},
	}
}

// connectorsAccountAnnotations returns the annotations of
// connectors.serviceAccount, or nil when there are none.
func connectorsAccountAnnotations(in Input) map[string]string {
	account := in.Effective.ConnectorsServiceAccount()
	if account == nil {
		return nil
	}

	return nilWhenEmpty(account.Annotations)
}

// deploymentFor renders the base rolling-update Deployment of a process.
// deploymentMutations layer the overrides on top.
func deploymentFor(in Input, p Process) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      WorkloadName(in.Cluster, p.Component),
			Namespace: in.Cluster.Namespace,
			Labels:    managedLabels(in.Cluster, p.Component),
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: new(p.Replicas),
			Selector: &metav1.LabelSelector{MatchLabels: discoveryLabels(in.Cluster, p.Component)},
			Strategy: appsv1.DeploymentStrategy{Type: appsv1.RollingUpdateDeploymentStrategyType},
			Template: podTemplate(in, p),
		},
	}
}

// BrokerClaimSelector is the label selector of the broker volume claims.
func BrokerClaimSelector(cluster *v1.CamundaCluster) map[string]string {
	return discoveryLabels(cluster, ComponentZeebe)
}

// bucketUsesWorkloadIdentity reports whether the pods authenticate against
// bucket as their ServiceAccount: the contract exists and holds no static
// credentials.
func bucketUsesWorkloadIdentity(bucket *v1.ObjectStorageConfig) bool {
	return bucket != nil && bucket.CredentialsSecret() == nil
}

// rendersServiceAccount reports whether the operator renders the
// ServiceAccount the pods use: it is used at all, and the spec does not name
// a foreign one.
func rendersServiceAccount(in Input) bool {
	return in.Effective.ServiceAccount.Creates() && usesServiceAccount(in)
}

// rendersConnectorsServiceAccount reports whether the operator renders the
// ServiceAccount the connectors pods use: they run under a named account, and
// connectors.serviceAccount.create is not false.
func rendersConnectorsServiceAccount(in Input) bool {
	return PodConnectorsServiceAccountName(in) != "" && in.Effective.ConnectorsServiceAccount().Creates()
}
