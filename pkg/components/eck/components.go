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

package eck

import (
	"fmt"
	"maps"
	"time"

	commonv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/common/v1"
	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/mutation/editors"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/secret"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/serviceaccount"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/accounthash"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/eckelasticsearch"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/searchconfig"
)

const (
	// ECKClusterNameLabel is the label that ECK puts on every object of an
	// Elasticsearch cluster, with the name of the ECK resource as its value.
	ECKClusterNameLabel = "elasticsearch.k8s.elastic.co/cluster-name"
	// DataVolumeClaimName is the fixed claim name of ECK for the data volume.
	// A volumeClaimTemplate under this name overrides the default claim of
	// ECK.
	DataVolumeClaimName = "elasticsearch-data"
	// RequestedStorageSizeAnnotation is the annotation of the ECK resource
	// that carries the storage size that the server asks for. The claim keeps
	// a larger size that is already there, so this is where the requested
	// size is visible.
	RequestedStorageSizeAnnotation = "camunda.io/requested-storage-size"
	// RequestedStorageClassAnnotation is the annotation of the ECK resource
	// that carries the StorageClass that the server asks for. It is absent
	// when the server asks for the default StorageClass. The claim keeps the
	// class of the applied resource, so this is where the requested class is
	// visible.
	RequestedStorageClassAnnotation = "camunda.io/requested-storage-class"
)

// RequestedStorage is the data volume that the server asks for, before the
// controller keeps the size and the class of the volume that is already
// there. A nil field asks for nothing, and the ECK resource carries no
// annotation for it.
type RequestedStorage struct {
	Size             *resource.Quantity
	StorageClassName *string
}

func (r RequestedStorage) annotations() map[string]string {
	if r.Size == nil && r.StorageClassName == nil {
		return nil
	}

	annotations := map[string]string{}
	if r.Size != nil {
		annotations[RequestedStorageSizeAnnotation] = r.Size.String()
	}
	if r.StorageClassName != nil {
		annotations[RequestedStorageClassAnnotation] = *r.StorageClassName
	}

	return annotations
}

// ElasticsearchComponent builds the elasticsearch component of server from
// values: the ServiceAccount of the pods and the ECK Elasticsearch resource.
// values.Suspend suspends the component, which deletes the ECK resource and
// keeps its data volumes. A nil storage names no bucket.
//
// Unless clusterTaken is set, the ServiceAccount is always rendered, and the
// pods always run under it. When another owner controls an account of that
// name, the component reports Blocked and applies neither resource. An
// account of that name that no owner controls gets the owner reference of
// server, so it is deleted with server.
//
// The clusterTaken message is the ClusterTakenMessage while an ECK resource of
// that name exists and server does not control it, and empty otherwise. While
// it is set, the component reports Blocked, leaves that resource as it is,
// deletes a derived ServiceAccount that carries an owner reference of server,
// and is never suspended. An account that identity.serviceAccountName names
// stays as it is. The caller reports v1.ReasonClusterTaken over the block.
//
// The ECK resource carries requested in RequestedStorageSizeAnnotation and
// RequestedStorageClassAnnotation, and no annotation for a nil field.
//
// gracePeriod is the time that the server has to become ready before
// ElasticsearchReady reports Degraded or Down. Zero keeps the progress reason.
func ElasticsearchComponent(
	server *v1.SearchServer,
	values Resolved,
	requested RequestedStorage,
	storage *SnapshotStorage,
	clusterTaken string,
	gracePeriod time.Duration,
) (*component.Component, error) {
	// The pods of the holder can run under the derived name, so an account of
	// that name loses the identity of the server. An account that the user
	// named serves other workloads too, and it stays.
	userNamed := server.Spec.Identity != nil && server.Spec.Identity.ServiceAccountName != ""
	var accountTaken string
	if userNamed {
		accountTaken = clusterTaken
	}
	account, err := serviceaccount.NewBuilder(serviceAccount(server, values, storage)).
		WithGuard(takenGuard[corev1.ServiceAccount](accountTaken)).
		Build()
	if err != nil {
		return nil, err
	}

	baseline := elasticsearch(server, values)
	baseline.Annotations = requested.annotations()

	elasticsearch, err := eckelasticsearch.NewBuilder(baseline).
		WithMutation(elasticsearchMutations(server, values, storage)...).
		WithGuard(takenGuard[esv1.Elasticsearch](clusterTaken)).
		Build()
	if err != nil {
		return nil, err
	}

	return component.NewComponentBuilder().
		WithName("elasticsearch").
		WithConditionType(v1.ConditionElasticsearchReady).
		WithResource(
			account,
			component.GatedBy(feature.NewBooleanGate(clusterTaken == "" || userNamed)),
			component.BlockOnForeignController(),
			component.DeleteOnlyIfOwned(),
		).
		WithResource(elasticsearch, component.BlockOnForeignController(), component.DeleteOnlyIfOwned()).
		WithGracePeriod(gracePeriod).
		Suspend(values.Suspend && clusterTaken == "").
		Build()
}

// serviceAccount renders the ServiceAccount of the pods. Its annotations are
// the identity of the snapshot bucket with the annotations of the server
// identity over it.
func serviceAccount(server *v1.SearchServer, values Resolved, storage *SnapshotStorage) *corev1.ServiceAccount {
	// Not labels.Merge: that helper lets the operator win, because selectors
	// depend on operator labels. Here the user wins, so an identity stated on
	// the server overrides the one derived from the bucket.
	var annotations map[string]string
	derived := storage.IdentityAnnotations()
	if len(derived) > 0 || len(values.ServiceAccountAnnotations) > 0 {
		annotations = make(map[string]string, len(derived)+len(values.ServiceAccountAnnotations))
		maps.Copy(annotations, derived)
		maps.Copy(annotations, values.ServiceAccountAnnotations)
	}

	return &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:        values.ServiceAccountName,
			Namespace:   server.Namespace,
			Labels:      managedLabels(server),
			Annotations: annotations,
		},
	}
}

// elasticsearch renders the baseline ECK Elasticsearch resource: the version,
// the single node set with the instance count, the labeled pod template that
// runs under the ServiceAccount, the data volume claim, and the file-realm
// auth block. elasticsearchMutations adds the optional parts.
func elasticsearch(server *v1.SearchServer, values Resolved) *esv1.Elasticsearch {
	return &esv1.Elasticsearch{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ElasticsearchName(server),
			Namespace: server.Namespace,
			Labels:    managedLabels(server),
		},
		Spec: esv1.ElasticsearchSpec{
			Version: values.Version,
			// The ECK default: the data volumes go with the resource. The
			// VolumeRetention mutation switches to retention for a Retain
			// policy, and suspension switches to it before it deletes the
			// resource.
			VolumeClaimDeletePolicy: esv1.DeleteOnScaledownAndClusterDeletionPolicy,
			Auth: esv1.Auth{
				FileRealm: []esv1.FileRealmSource{
					{SecretRef: commonv1.SecretRef{SecretName: UserSecretName(server)}},
				},
				Roles: []esv1.RoleSource{
					{SecretRef: commonv1.SecretRef{SecretName: RolesSecretName(server)}},
				},
			},
			NodeSets: []esv1.NodeSet{{
				Name:  NodeSetName,
				Count: values.Instances,
				PodTemplate: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: discoveryLabels(server)},
					Spec:       corev1.PodSpec{ServiceAccountName: values.ServiceAccountName},
				},
				VolumeClaimTemplates: []corev1.PersistentVolumeClaim{{
					ObjectMeta: metav1.ObjectMeta{
						Name:   DataVolumeClaimName,
						Labels: discoveryLabels(server),
					},
					Spec: corev1.PersistentVolumeClaimSpec{
						AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
						Resources: corev1.VolumeResourceRequirements{
							Requests: corev1.ResourceList{corev1.ResourceStorage: values.StorageSize},
						},
						StorageClassName: values.StorageClassName,
					},
				}},
			}},
		},
	}
}

// elasticsearchMutations adds the optional parts of values onto the baseline
// ECK resource. Each mutation is gated on its field.
func elasticsearchMutations(
	server *v1.SearchServer,
	values Resolved,
	storage *SnapshotStorage,
) []eckelasticsearch.Mutation {
	secureSettings := secureSettings(server, values, storage)
	// A value from the settings keeps an old hash on the template while the
	// ServiceAccountHash mutation is off, and then the pods do not roll.
	podAnnotations := maps.Clone(values.PodAnnotations)
	delete(podAnnotations, accounthash.Annotation)
	accountHash := accounthash.Of(serviceAccount(server, values, storage).Annotations)

	mutations := []eckelasticsearch.Mutation{
		{
			Name:    "SecureSettings",
			Feature: feature.NewBooleanGate(len(secureSettings) > 0),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.Edit(func(es *esv1.Elasticsearch) error {
					es.Spec.SecureSettings = secureSettings
					return nil
				})
				return nil
			},
		},
		{
			Name:    "NodeResources",
			Feature: feature.NewBooleanGate(values.Resources != nil),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.EditContainer(NodeSetName, func(c *editors.ContainerEditor) error {
					c.SetResources(*values.Resources)
					return nil
				})
				return nil
			},
		},
		{
			Name:    "ExtraEnvironment",
			Feature: feature.NewBooleanGate(len(values.ExtraEnv) > 0 || len(values.ExtraEnvFrom) > 0),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.EditContainer(NodeSetName, func(c *editors.ContainerEditor) error {
					c.EnsureEnvVars(values.ExtraEnv)
					c.Raw().EnvFrom = values.ExtraEnvFrom
					return nil
				})
				return nil
			},
		},
		{
			Name:    "PodMetadata",
			Feature: feature.NewBooleanGate(len(values.PodLabels) > 0 || len(podAnnotations) > 0),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.Edit(func(es *esv1.Elasticsearch) error {
					template := &es.Spec.NodeSets[0].PodTemplate
					template.Labels = labels.Merge(
						labels.Merge(template.Labels, values.PodLabels),
						discoveryLabels(server),
					)
					if len(podAnnotations) > 0 {
						if template.Annotations == nil {
							template.Annotations = map[string]string{}
						}
						maps.Copy(template.Annotations, podAnnotations)
					}
					return nil
				})
				return nil
			},
		},
		{
			Name:    "SchedulingConstraints",
			Feature: feature.NewBooleanGate(values.Scheduling != nil),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.Edit(func(es *esv1.Elasticsearch) error {
					pod := &es.Spec.NodeSets[0].PodTemplate.Spec
					if values.Scheduling.NodeAffinity != nil || values.Scheduling.PodAffinity != nil {
						pod.Affinity = &corev1.Affinity{
							NodeAffinity: values.Scheduling.NodeAffinity,
							PodAffinity:  values.Scheduling.PodAffinity,
						}
					}
					pod.Tolerations = values.Scheduling.Tolerations
					return nil
				})
				return nil
			},
		},
		{
			Name:    "VolumeRetention",
			Feature: feature.NewBooleanGate(retainsVolumes(values)),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.RetainVolumesOnDeletion()
				return nil
			},
		},
		{
			Name:    "ServiceAccountHash",
			Feature: feature.NewBooleanGate(accountHash != ""),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.Edit(func(es *esv1.Elasticsearch) error {
					template := &es.Spec.NodeSets[0].PodTemplate
					if template.Annotations == nil {
						template.Annotations = map[string]string{}
					}
					template.Annotations[accounthash.Annotation] = accountHash
					return nil
				})
				return nil
			},
		},
	}

	return append(mutations, storage.Mutations()...)
}

// secureSettings returns the keystore sources of the server: the Secret with
// the bucket credentials first, then the sources of the settings. ECK loads
// every one of them into the keystore of every node.
func secureSettings(server *v1.SearchServer, values Resolved, storage *SnapshotStorage) []commonv1.SecretSource {
	var sources []commonv1.SecretSource
	if storage.Keystore() {
		// No entries: the keys of the Secret are already the keystore entry
		// names, so ECK projects each one under its own name.
		sources = append(sources, commonv1.SecretSource{SecretName: KeystoreSecretName(server)})
	}

	for _, source := range values.SecureSettings {
		entries := make([]commonv1.KeyToPath, 0, len(source.Entries))
		for _, entry := range source.Entries {
			entries = append(entries, commonv1.KeyToPath{Key: entry.Key, Path: entry.Path})
		}

		mapped := commonv1.SecretSource{SecretName: source.SecretName}
		if len(entries) > 0 {
			mapped.Entries = entries
		}
		sources = append(sources, mapped)
	}

	return sources
}

// retainsVolumes reports whether the retention policy keeps the data volumes
// when the server is deleted.
func retainsVolumes(values Resolved) bool {
	policy := values.RetentionPolicy
	return policy != nil && policy.WhenDeleted == v1.RetainPersistentVolumeClaimRetentionPolicyType
}

// StorageContractComponent builds the storage-contract component of server:
// the SearchConfig called values.SearchConfig, in the namespace of server. It
// carries the engine of values, the in-cluster HTTPS endpoint, the user
// Secret, the CA Secret of ECK, and the instance count, which suspension does
// not change. A read-only registration of the user Secret blocks the
// contract while that Secret is absent.
//
// registered is the snapshot repository that Elasticsearch last confirmed,
// which the caller reads from status.snapshotRepository. The contract carries
// it only when it is the repository that server needs. See
// SnapshotStorage.PublishedRepositoryName.
//
// The contractTaken message is the ContractTakenMessage while a SearchConfig
// of that name exists and the server does not control it, and empty
// otherwise. While it is set, the component reports Blocked with it and
// leaves that SearchConfig as it is. The caller reports v1.ReasonContractTaken
// over the block.
//
// The clusterTaken message is the ClusterTakenMessage while an ECK resource of
// the name of server exists that server does not control, and empty
// otherwise. While it is set and contractTaken is not, the component reports
// Disabled and deletes the SearchConfig that server published.
func StorageContractComponent(
	server *v1.SearchServer,
	values Resolved,
	storage *SnapshotStorage,
	registered string,
	contractTaken string,
	clusterTaken string,
) (*component.Component, error) {
	userSecret, err := secret.NewBuilder(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      UserSecretName(server),
			Namespace: server.Namespace,
		},
	}).Build()
	if err != nil {
		return nil, err
	}

	contract, err := searchconfig.NewBuilder(&v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{
			Name:      values.SearchConfig,
			Namespace: server.Namespace,
			Labels:    managedLabels(server),
		},
		Spec: v1.SearchConfigSpec{
			Engine:   values.Engine,
			Endpoint: HTTPEndpoint(server),
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        UserSecretName(server),
				UsernameKey: UsernameKey,
				PasswordKey: PasswordKey,
			},
			CASecretRef: &v1.LocalSecretKeyRef{
				Name: CACertSecretName(server),
				Key:  CACertKey,
			},
			SnapshotRepository: storage.PublishedRepositoryName(server, registered, values.Suspend),
			NodeCount:          new(values.Instances),
		},
	}).WithGuard(takenGuard[v1.SearchConfig](contractTaken)).Build()
	if err != nil {
		return nil, err
	}

	return component.NewComponentBuilder().
		WithName("storage-contract").
		WithConditionType(v1.ConditionStorageContractReady).
		WithFeatureGate(feature.NewBooleanGate(clusterTaken == "" || contractTaken != "")).
		WithResource(userSecret, component.ReadOnly(), component.BlockOnAbsence(), component.Auxiliary()).
		WithResource(contract, component.BlockOnForeignController(), component.DeleteOnlyIfOwned()).
		Build()
}

// takenGuard blocks a resource while the object of the name the server
// publishes is not this component's to apply, or while the cluster that reads
// it is not the server's. reason says why, and it is empty when the name is
// the component's.
//
// component.BlockOnForeignController covers an object that another owner
// controls. This covers the one it does not: an object that nothing controls
// at all, which the apply would otherwise rewrite and adopt.
func takenGuard[T any](reason string) func(T) (concepts.GuardStatusWithReason, error) {
	return func(T) (concepts.GuardStatusWithReason, error) {
		if reason == "" {
			return concepts.GuardStatusWithReason{Status: concepts.GuardStatusUnblocked}, nil
		}

		return concepts.GuardStatusWithReason{
			Status: concepts.GuardStatusBlocked,
			Reason: reason,
		}, nil
	}
}

// ContractTakenMessage says that a SearchConfig of the name that the resolved
// values ask for exists and is not this server's, and what to do about it.
// holder is the owner that controls it, and it is nil when nothing controls
// it.
//
// A contract with no controller is refused rather than adopted. A person
// writes one for a search engine the operator does not run, and the apply
// would rewrite the endpoint and the credentials that every consumer of it
// reads.
func ContractTakenMessage(name string, holder *metav1.OwnerReference) string {
	return fmt.Sprintf(
		"SearchConfig %q already exists and %s. This server publishes nothing on it, so "+
			"the endpoint and the credentials its consumers read stay what they are. Give this "+
			"server a name of its own in spec.searchConfig, or remove that contract.",
		name, controlledBy(holder),
	)
}

// ClusterTakenMessage says that an ECK Elasticsearch of the name the server
// derives exists and is not this server's, and what to do about it. holder is
// the owner that controls it, and it is nil when nothing controls it.
func ClusterTakenMessage(name string, holder *metav1.OwnerReference) string {
	return fmt.Sprintf(
		"Elasticsearch %q already exists and %s. It holds data this server did not build, so "+
			"the server writes nothing that it reads, publishes no SearchConfig, and registers no "+
			"snapshot repository in it. Remove that Elasticsearch, or give this server a name of its own.",
		name, controlledBy(holder),
	)
}

func controlledBy(holder *metav1.OwnerReference) string {
	if holder == nil {
		return "no owner controls it"
	}

	return fmt.Sprintf("%s %q controls it", holder.Kind, holder.Name)
}
