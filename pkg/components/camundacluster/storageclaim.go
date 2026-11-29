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
	"context"
	"fmt"
	"slices"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/leaseclaim"
)

// StorageClaimComponent is the component label value of a storage claim
// Lease.
const StorageClaimComponent = "storage-claim"

// podPhaseField is the field of a pod that the API server serves as a field
// selector, so a list can leave the pods that ended to the API server.
const podPhaseField = "status.phase"

// storageClaimLeasePrefix starts the name of every storage claim Lease.
const storageClaimLeasePrefix = "camunda-storage-"

// The annotations of a storage claim Lease. The first three name the
// CamundaCluster that holds the backend, the fourth the backend itself. A
// Lease without all three holder annotations is not one of ours.
const (
	StorageClaimHolderNamespaceAnnotation = "camunda.io/storage-claim-holder-namespace"
	StorageClaimHolderNameAnnotation      = "camunda.io/storage-claim-holder-name"
	StorageClaimHolderUIDAnnotation       = "camunda.io/storage-claim-holder-uid"
	StorageClaimKeyAnnotation             = "camunda.io/storage-claim-key"
)

// PodClaims are the storage claims that the pods of one cluster carry.
type PodClaims map[string]bool

// Carries reports whether a pod of the cluster carries the storage claim named
// name.
func (p PodClaims) Carries(name string) bool {
	return p[labels.OwnerName(name)]
}

// StorageClaimSchema is the shape of the storage claim Leases. One
// CamundaCluster writes one backend, so the claim key is the backend and
// every cluster that resolves it meets on one Lease, whatever contract it
// names.
func StorageClaimSchema() leaseclaim.Schema[*v1.CamundaCluster] {
	return leaseclaim.Schema[*v1.CamundaCluster]{
		Prefix:                    storageClaimLeasePrefix,
		Noun:                      "storage claim",
		HolderNamespaceAnnotation: StorageClaimHolderNamespaceAnnotation,
		HolderNameAnnotation:      StorageClaimHolderNameAnnotation,
		HolderUIDAnnotation:       StorageClaimHolderUIDAnnotation,
		KeyAnnotation:             StorageClaimKeyAnnotation,
		Labels:                    StorageClaimLeaseLabels,
	}
}

// StorageClaimLeaseLabels returns the labels of the storage claim Leases of
// the CamundaClusters named name. They carry the name alone, so two clusters
// of two namespaces that share a name share these labels. A caller reads
// HolderOf of StorageClaimSchema on a listed Lease to learn which cluster
// holds it.
func StorageClaimLeaseLabels(name string) map[string]string {
	return labels.Managed(labels.Cluster(name), StorageClaimComponent)
}

// OtherPodsOnClaim returns, as sorted "namespace/name" paths, the pods that
// carry the storage claim named claim and that own does not claim, and the
// ReplicaSets, Deployments, StatefulSets and Jobs that can still start such a
// pod. Every entry writes the backend of that claim or starts what does. A
// terminating pod counts until it is gone, which on a lost node means until it
// is forced away.
//
// The lists cover every namespace. The reader must read the API server
// directly: a decision from a stale cache starts a second writer.
func OtherPodsOnClaim(
	ctx context.Context,
	reader client.Reader,
	claim string,
	own func(podLabels map[string]string) bool,
) ([]string, error) {
	pods := podMetadataList()
	err := reader.List(
		ctx,
		pods,
		client.MatchingLabels(map[string]string{labels.StorageClaimKey: labels.OwnerName(claim)}),
		client.MatchingFieldsSelector{Selector: endedPodsExcluded()},
	)
	if err != nil {
		return nil, fmt.Errorf("listing the pods on storage claim %q: %w", claim, err)
	}

	var names []string
	for i := range pods.Items {
		if own(pods.Items[i].Labels) {
			continue
		}
		names = append(names, pods.Items[i].Namespace+"/"+pods.Items[i].Name)
	}

	// A workload whose pod is gone for a moment recreates it with the claim,
	// so the pods alone can pass while a writer is about to return.
	var replicaSets appsv1.ReplicaSetList
	err = reader.List(
		ctx,
		&replicaSets,
		client.MatchingLabels(map[string]string{labels.StorageClaimKey: labels.OwnerName(claim)}),
	)
	if err != nil {
		return nil, fmt.Errorf("listing the ReplicaSets on storage claim %q: %w", claim, err)
	}
	for i := range replicaSets.Items {
		rs := &replicaSets.Items[i]
		if own(rs.Labels) || (rs.Spec.Replicas != nil && *rs.Spec.Replicas == 0) {
			continue
		}
		names = append(names, rs.Namespace+"/"+rs.Name)
	}

	// A Deployment and a StatefulSet carry the claim on their template only,
	// so the lists take every one of the operator and read the template.
	var deployments appsv1.DeploymentList
	err = reader.List(
		ctx,
		&deployments,
		client.MatchingLabels(map[string]string{labels.ManagedByKey: labels.ManagedBy}),
	)
	if err != nil {
		return nil, fmt.Errorf("listing the Deployments on storage claim %q: %w", claim, err)
	}
	for i := range deployments.Items {
		d := &deployments.Items[i]
		if templateStarts(claim, d.Spec.Template.Labels, d.Spec.Replicas, own) {
			names = append(names, d.Namespace+"/"+d.Name)
		}
	}
	var statefulSets appsv1.StatefulSetList
	err = reader.List(
		ctx,
		&statefulSets,
		client.MatchingLabels(map[string]string{labels.ManagedByKey: labels.ManagedBy}),
	)
	if err != nil {
		return nil, fmt.Errorf("listing the StatefulSets on storage claim %q: %w", claim, err)
	}
	for i := range statefulSets.Items {
		sts := &statefulSets.Items[i]
		if templateStarts(claim, sts.Spec.Template.Labels, sts.Spec.Replicas, own) {
			names = append(names, sts.Namespace+"/"+sts.Name)
		}
	}
	// A Job starts its next pod after a pod failed, until it reaches its
	// backoff limit. The pg_restore Job of a restore that failed can do that
	// after the restore itself stopped counting.
	var jobs batchv1.JobList
	err = reader.List(
		ctx,
		&jobs,
		client.MatchingLabels(map[string]string{labels.ManagedByKey: labels.ManagedBy}),
	)
	if err != nil {
		return nil, fmt.Errorf("listing the Jobs on storage claim %q: %w", claim, err)
	}
	for i := range jobs.Items {
		job := &jobs.Items[i]
		if jobStarts(job) && templateStarts(claim, job.Spec.Template.Labels, nil, own) {
			names = append(names, job.Namespace+"/"+job.Name)
		}
	}
	slices.Sort(names)

	return names, nil
}

func jobStarts(job *batchv1.Job) bool {
	suspended := job.Spec.Suspend != nil && *job.Spec.Suspend
	if suspended || (job.Spec.Parallelism != nil && *job.Spec.Parallelism == 0) {
		return false
	}
	for _, condition := range job.Status.Conditions {
		finished := condition.Type == batchv1.JobComplete || condition.Type == batchv1.JobFailed
		if finished && condition.Status == corev1.ConditionTrue {
			return false
		}
	}

	return true
}

// templateStarts reports whether a workload with the given pod template and
// desired replicas can start a pod that carries claim and that own does not
// claim. A nil replica count asks for one.
func templateStarts(
	claim string,
	template map[string]string,
	replicas *int32,
	own func(podLabels map[string]string) bool,
) bool {
	if template[labels.StorageClaimKey] != labels.OwnerName(claim) || own(template) {
		return false
	}

	return replicas == nil || *replicas > 0
}

// PodsOfCluster returns the predicate of OtherPodsOnClaim that a cluster
// passes: every pod that carries its UID is its own, its processes and the
// workloads of its Optimize instance alike.
func PodsOfCluster(self types.UID) func(podLabels map[string]string) bool {
	return func(podLabels map[string]string) bool {
		return podLabels[labels.ClusterUIDKey] == string(self)
	}
}

// ClaimsOnOwnPods returns the storage claims that the pods of the cluster in
// namespace carry. Two decisions read it, and both are about what this cluster
// itself still writes: a backend it left goes back only when no pod of it
// writes that backend any more, and a takeover is over once its own pods write
// the backend it took.
//
// match narrows the list to a part of the cluster, for example the importer of
// a CamundaOptimize, and a nil match takes every pod of it.
//
// The pods of the cluster live in its namespace, so the list stays there. It
// leaves out the pods that ended, like OtherPodsOnClaim.
func ClaimsOnOwnPods(
	ctx context.Context,
	reader client.Reader,
	namespace string,
	self types.UID,
	match map[string]string,
) (PodClaims, error) {
	pods := podMetadataList()
	err := reader.List(
		ctx,
		pods,
		client.InNamespace(namespace),
		client.MatchingLabels(labels.Merge(match, map[string]string{labels.ClusterUIDKey: string(self)})),
		client.MatchingFieldsSelector{Selector: endedPodsExcluded()},
	)
	if err != nil {
		return nil, fmt.Errorf("listing the pods of the cluster in namespace %q: %w", namespace, err)
	}

	carried := make(PodClaims, len(pods.Items))
	for i := range pods.Items {
		if claim := pods.Items[i].Labels[labels.StorageClaimKey]; claim != "" {
			carried[claim] = true
		}
	}

	return carried, nil
}

// endedPodsExcluded leaves the pods that reached Failed or Succeeded to the API
// server. An evicted pod of a previous holder keeps its object under a
// ReplicaSet that nobody deleted, and it writes nothing. A pod with a deletion
// timestamp is not excluded: one on a lost node still writes until the node
// comes back or the pod is forced away.
func endedPodsExcluded() fields.Selector {
	return fields.AndSelectors(
		fields.OneTermNotEqualSelector(podPhaseField, string(corev1.PodFailed)),
		fields.OneTermNotEqualSelector(podPhaseField, string(corev1.PodSucceeded)),
	)
}

// podMetadataList returns the list that a pod gate fills. The name, the
// namespace and the labels are all it reads, so the API server sends metadata
// and no pod spec.
func podMetadataList() *metav1.PartialObjectMetadataList {
	list := &metav1.PartialObjectMetadataList{}
	list.SetGroupVersionKind(corev1.SchemeGroupVersion.WithKind("PodList"))

	return list
}

// RolloutClaims lists the storage claims that a workload of the cluster can
// still start a pod with, beyond the pods that run: the claim of every
// ReplicaSet of the cluster that asks for replicas, and the claim in the
// template of every Deployment and StatefulSet of the cluster that asks for
// replicas, because each recreates a pod that goes with the template it has,
// and a Deployment does so through a ReplicaSet it creates again. The
// second value reports a StatefulSet of the cluster mid-update, or one whose
// latest generation the controller has not read yet: a pod it recreates then
// carries the revision the pod had, which the list cannot name, so a caller
// holds every release while one updates. A StatefulSet the controller never
// observed has no earlier revision to recreate a pod from, so it holds only
// the claim of its template.
func RolloutClaims(
	ctx context.Context,
	reader client.Reader,
	namespace, name string,
	self types.UID,
) (PodClaims, bool, error) {
	var replicaSets appsv1.ReplicaSetList
	err := reader.List(
		ctx,
		&replicaSets,
		client.InNamespace(namespace),
		client.MatchingLabels(map[string]string{labels.ClusterUIDKey: string(self)}),
	)
	if err != nil {
		return nil, false, fmt.Errorf("listing the ReplicaSets of the cluster in namespace %q: %w", namespace, err)
	}
	carried := make(PodClaims, len(replicaSets.Items))
	for i := range replicaSets.Items {
		rs := &replicaSets.Items[i]
		if rs.Spec.Replicas != nil && *rs.Spec.Replicas == 0 {
			continue
		}
		if claim := rs.Labels[labels.StorageClaimKey]; claim != "" {
			carried[claim] = true
		}
	}

	ownWorkloads := client.MatchingLabels(map[string]string{labels.ClusterKey: labels.OwnerName(name)})
	var deployments appsv1.DeploymentList
	if err := reader.List(ctx, &deployments, client.InNamespace(namespace), ownWorkloads); err != nil {
		return nil, false, fmt.Errorf("listing the Deployments of the cluster in namespace %q: %w", namespace, err)
	}
	for i := range deployments.Items {
		d := &deployments.Items[i]
		if d.Spec.Replicas == nil || *d.Spec.Replicas > 0 {
			if claim := d.Spec.Template.Labels[labels.StorageClaimKey]; claim != "" {
				carried[claim] = true
			}
		}
	}

	var statefulSets appsv1.StatefulSetList
	if err := reader.List(ctx, &statefulSets, client.InNamespace(namespace), ownWorkloads); err != nil {
		return nil, false, fmt.Errorf("listing the StatefulSets of the cluster in namespace %q: %w", namespace, err)
	}
	updating := false
	for i := range statefulSets.Items {
		sts := &statefulSets.Items[i]
		if sts.Spec.Replicas == nil || *sts.Spec.Replicas > 0 {
			if claim := sts.Spec.Template.Labels[labels.StorageClaimKey]; claim != "" {
				carried[claim] = true
			}
		}
		behind := sts.Status.ObservedGeneration > 0 && sts.Status.ObservedGeneration < sts.Generation
		if behind || sts.Status.CurrentRevision != sts.Status.UpdateRevision {
			updating = true
		}
	}

	return carried, updating, nil
}
