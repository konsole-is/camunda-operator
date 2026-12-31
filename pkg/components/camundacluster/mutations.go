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
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/mutation/editors"
	"github.com/sourcehawk/operator-component-framework/pkg/mutation/selectors"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/deployment"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/statefulset"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/accounthash"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/scheduling"
)

// The names of the mutations that layer the override surfaces of the spec
// onto the base workload of a process.
const (
	// MutationResources sets the container resources of the process
	// (resources of its component block).
	MutationResources = "Resources"
	// MutationSchedulingConstraints sets the affinity, the tolerations, and the
	// topology spread of the pods (scheduling of the component block, else of
	// the cluster). When scheduling sets no podAntiAffinity, it adds the default
	// rule that prefers separate nodes.
	MutationSchedulingConstraints = "SchedulingConstraints"
	// MutationPodMetadata adds the user pod labels and annotations of the
	// cluster and the component block; a discovery label always wins.
	MutationPodMetadata = "PodMetadata"
	// MutationServiceAccount names the ServiceAccount of the pods: the
	// account of the cluster, or the account of the connectors for the
	// connectors process.
	MutationServiceAccount = "ServiceAccount"
	// MutationServiceAccountHash puts ServiceAccountHashAnnotation on the pods
	// when the operator renders annotations on their ServiceAccount, so that
	// a change of those annotations restarts the pods.
	MutationServiceAccountHash = "ServiceAccountHash"
	// MutationVolumeRetention keeps the broker volumes on deletion when
	// spec.zeebe.persistentVolumeClaimRetentionPolicy.whenDeleted is Retain.
	MutationVolumeRetention = "VolumeRetention"
	// MutationSecrets mounts the Secrets of the file secret store on the
	// process, see secretsMutation.
	MutationSecrets = "Secrets"
	// MutationTrustStore builds the JVM trust store of the process when the
	// secondary storage names a certificate authority, see
	// trustStoreMutation.
	MutationTrustStore = "TrustStore"
)

// workloadMutation is a mutation that applies to a StatefulSet and to a
// Deployment alike; the builders lift it into their own mutation type.
type workloadMutation = feature.Mutation[primitives.WorkloadMutator]

// statefulSetMutations returns the mutations of the broker StatefulSet: the
// workload mutations plus VolumeRetention.
func statefulSetMutations(in Input, p Process) []statefulset.Mutation {
	shared := workloadMutations(in, p)
	mutations := make([]statefulset.Mutation, 0, len(shared)+1)
	for _, m := range shared {
		mutations = append(mutations, statefulset.LiftMutation(m))
	}

	retain := in.Effective.VolumeRetention() == v1.RetainPersistentVolumeClaimRetentionPolicyType
	return append(mutations, statefulset.Mutation{
		Name:    MutationVolumeRetention,
		Feature: feature.NewBooleanGate(retain),
		Mutate: func(m *statefulset.Mutator) error {
			m.EditStatefulSetSpec(func(spec *editors.StatefulSetSpecEditor) error {
				spec.SetPersistentVolumeClaimRetentionPolicy(&appsv1.StatefulSetPersistentVolumeClaimRetentionPolicy{
					WhenDeleted: appsv1.RetainPersistentVolumeClaimRetentionPolicyType,
					WhenScaled:  appsv1.RetainPersistentVolumeClaimRetentionPolicyType,
				})
				return nil
			})
			return nil
		},
	})
}

// workloadMutations returns the mutations of a process that a StatefulSet and
// a Deployment share: the override mutations, each gated on its field
// (Resources, PodMetadata, ServiceAccount), SchedulingConstraints with no gate,
// ServiceAccountHash, Secrets, and TrustStore. Every builder registers them,
// so a process with no overrides, no annotations on a rendered
// ServiceAccount, no file secret store, and no private certificate authority
// renders the base workload and the default scheduling rule only.
func workloadMutations(in Input, p Process) []workloadMutation {
	e := in.Effective
	workload := e.Workload(p.Component)

	schedulingSpec := e.Scheduling
	if workload.Scheduling != nil {
		schedulingSpec = workload.Scheduling
	}
	constraints := scheduling.ForWorkload(schedulingSpec, discoveryLabels(in.Cluster, p.Component))

	userLabels := userPodLabels(in, p)
	userAnnotations := labels.Merge(e.PodAnnotations, workload.PodAnnotations)
	// A user value would keep an old hash on the template when the
	// ServiceAccountHash mutation is off, and the pods would not roll.
	delete(userAnnotations, ServiceAccountHashAnnotation)
	account := podServiceAccountName(in, p)
	accountHash := serviceAccountHash(in, p)

	return []workloadMutation{
		{
			Name:    MutationResources,
			Feature: feature.NewBooleanGate(workload.Resources != nil),
			Mutate: func(m primitives.WorkloadMutator) error {
				m.EditContainers(selectors.ContainerNamed(containerName(p)), func(c *editors.ContainerEditor) error {
					c.SetResources(*workload.Resources)
					return nil
				})
				return nil
			},
		},
		{
			Name: MutationSchedulingConstraints,
			Mutate: func(m primitives.WorkloadMutator) error {
				m.EditPodSpec(func(spec *editors.PodSpecEditor) error {
					constraints.SetOn(spec.Raw())
					return nil
				})
				return nil
			},
		},
		{
			Name:    MutationPodMetadata,
			Feature: feature.NewBooleanGate(len(userLabels) > 0 || len(userAnnotations) > 0),
			Mutate: func(m primitives.WorkloadMutator) error {
				m.EditPodTemplateMetadata(func(meta *editors.ObjectMetaEditor) error {
					// The discovery labels and the config hash of the base
					// template win over a user entry with the same key.
					meta.Raw().Labels = labels.Merge(userLabels, meta.Raw().Labels)
					meta.Raw().Annotations = labels.Merge(userAnnotations, meta.Raw().Annotations)
					return nil
				})
				return nil
			},
		},
		{
			Name:    MutationServiceAccount,
			Feature: feature.NewBooleanGate(account != ""),
			Mutate: func(m primitives.WorkloadMutator) error {
				m.EditPodSpec(func(spec *editors.PodSpecEditor) error {
					spec.SetServiceAccountName(account)
					return nil
				})
				return nil
			},
		},
		{
			Name:    MutationServiceAccountHash,
			Feature: feature.NewBooleanGate(accountHash != ""),
			Mutate: func(m primitives.WorkloadMutator) error {
				m.EditPodTemplateMetadata(func(meta *editors.ObjectMetaEditor) error {
					meta.EnsureAnnotation(ServiceAccountHashAnnotation, accountHash)
					return nil
				})
				return nil
			},
		},
		secretsMutation(in, p),
		trustStoreMutation(in, p),
	}
}

// ensureVolumeMount puts mount on container. It replaces the mount of the
// same volume when the container carries one already, and appends the mount
// when the container carries none. The volume name is the identity, so a
// mount of that volume at another path becomes the mount the operator owns.
//
// The framework replays a mutation onto the object of the previous pass, so a
// plain append doubles the entry. Server-side apply keys volumeMounts by
// mountPath, and a duplicate key fails the typed patch, so the whole apply
// never lands and the workload stops converging. editors.ContainerEditor
// carries no EnsureVolumeMount, so this rule lives here.
func ensureVolumeMount(container *corev1.Container, mount corev1.VolumeMount) {
	for i, existing := range container.VolumeMounts {
		if existing.Name == mount.Name {
			container.VolumeMounts[i] = mount
			return
		}
	}

	container.VolumeMounts = append(container.VolumeMounts, mount)
}

// podServiceAccountName returns the ServiceAccount that the pods of p run
// under, or the empty string for the default account of the namespace.
func podServiceAccountName(in Input, p Process) string {
	if p.Component == ComponentConnectors {
		return PodConnectorsServiceAccountName(in)
	}

	return PodServiceAccountName(in)
}

// userPodLabels returns the pod labels that the merged spec sets for p.
func userPodLabels(in Input, p Process) map[string]string {
	return labels.Merge(in.Effective.PodLabels, in.Effective.Workload(p.Component).PodLabels)
}

// serviceAccountHash returns the hash of the annotations that the operator
// renders on the ServiceAccount of the pods of p, or the empty string when it
// renders none there. An account with create false is the user's, so a change
// to it is not the operator's to roll.
func serviceAccountHash(in Input, p Process) string {
	if p.Component == ComponentConnectors {
		if !rendersConnectorsServiceAccount(in) {
			return ""
		}
		return accounthash.Of(connectorsAccountAnnotations(in))
	}

	if !rendersServiceAccount(in) {
		return ""
	}
	return accounthash.Of(clusterAccountAnnotations(in))
}

// deploymentMutations returns the workload mutations of a Deployment-backed
// process.
func deploymentMutations(in Input, p Process) []deployment.Mutation {
	shared := workloadMutations(in, p)
	mutations := make([]deployment.Mutation, 0, len(shared))
	for _, m := range shared {
		mutations = append(mutations, deployment.LiftMutation(m))
	}
	return mutations
}
