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
	"errors"
	"fmt"
	"maps"

	commonv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/common/v1"
	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/mutation/editors"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/secret"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
	"github.com/konsole-is/camunda-operator/pkg/snapshotrepository"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/eckelasticsearch"
)

// The keystore entries that each repository client reads its credentials
// from. Elasticsearch accepts them nowhere else: the settings of a repository
// never carry credentials. The client name is shared with the repository
// settings through esadmin, so the two can never drift apart.
var (
	accessKeyKeystorePath       = "s3.client." + esadmin.DefaultClientName + ".access_key"
	secretKeyKeystorePath       = "s3.client." + esadmin.DefaultClientName + ".secret_key"
	credentialsFileKeystorePath = "gcs.client." + esadmin.DefaultClientName + ".credentials_file"
	accountKeystorePath         = "azure.client." + esadmin.DefaultClientName + ".account"
	accountKeyKeystorePath      = "azure.client." + esadmin.DefaultClientName + ".key"
)

// NodeSetName names the single node set of the ECK Elasticsearch that the
// operator renders.
const NodeSetName = "default"

// SnapshotStorage is the resolved bucket of a search server: the
// ObjectStorageConfig that the server names, and the keys read from its
// Secret when it holds static credentials. A nil SnapshotStorage means the
// server names no bucket, so it takes no part in backups.
type SnapshotStorage struct {
	// Config is the referenced contract.
	Config *v1.ObjectStorageConfig
	// Credentials are the static keys of the bucket, or nil when the contract
	// uses workload identity.
	Credentials *objectstore.Credentials
}

// identityMechanism is how the nodes prove who they are to the bucket. It is
// a property of the cloud, not of the storage type: S3 and GCS both read the
// projected ServiceAccount token of the pod, while Azure reads a federated
// token that this operator projects itself.
type identityMechanism int

const (
	// identityFromKeystore means the nodes authenticate with static
	// credentials, which Elasticsearch reads from the keystore.
	identityFromKeystore identityMechanism = iota
	// identityFromServiceAccountToken means the nodes authenticate as their
	// ServiceAccount, through the token that ECK must be told to mount.
	identityFromServiceAccountToken
	// identityFromFederatedToken means the nodes authenticate with a token
	// projected under the configuration directory of Elasticsearch.
	identityFromFederatedToken
)

// snapshotRepository is how the nodes reach the bucket of the snapshot
// repository, reduced to what every renderer in this file reads. One switch
// builds it, in resolve. Nothing else here dispatches on the storage type.
// The repository settings come from snapshotrepository.Resolve.
type snapshotRepository struct {
	// keystore holds the entries that the repository client reads, keyed by
	// the setting each one carries.
	keystore map[string][]byte
	// nodeConfig holds the client settings that the keystore does not take,
	// for elasticsearch.yml. Only azure has any.
	nodeConfig map[string]any
	// identity is how the nodes prove who they are to the bucket.
	identity identityMechanism
	// webIdentityToken reports that the nodes read an AWS web identity token.
	// Elasticsearch takes it from one fixed path under its config directory,
	// whatever AWS_WEB_IDENTITY_TOKEN_FILE names.
	webIdentityToken bool
}

// The federated-token plumbing of Azure workload identity. Elasticsearch
// reads files under its own configuration directory alone, so the projected
// token goes there rather than to the default path of the Azure webhook, and
// the SDK is pointed at it by name.
const (
	azureTokenVolume            = "azure-identity-token"
	azureTokenDir               = "/usr/share/elasticsearch/config/azure/tokens"
	azureTokenAudience          = "api://AzureADTokenExchange"
	azureTokenExpirationSeconds = 3600
	azureFederatedTokenFileEnv  = "AZURE_FEDERATED_TOKEN_FILE"
)

// The web identity plumbing of S3 workload identity. Elasticsearch reads the
// token only at repository-s3/aws-web-identity-token-file under its config
// directory, not at the path where the EKS webhook mounts it. So the operator
// projects a second token there. The webhook still sets AWS_ROLE_ARN and
// AWS_WEB_IDENTITY_TOKEN_FILE, and Elasticsearch needs both to be set.
const (
	awsTokenVolume            = "aws-web-identity-token"
	awsTokenDir               = "/usr/share/elasticsearch/config/repository-s3"
	awsTokenFile              = "aws-web-identity-token-file"
	awsTokenAudience          = "sts.amazonaws.com"
	awsTokenExpirationSeconds = 86400
)

// azureEndpointSuffixSetting is the node setting that names the service
// endpoint of an azure client. It is the one client setting that the keystore
// does not take.
var azureEndpointSuffixSetting = "azure.client." + esadmin.DefaultClientName + ".endpoint_suffix"

// Mutations returns the mutations that the bucket adds to the ECK
// Elasticsearch. They edit the first node set, and the container of the node
// set called NodeSetName, which the Elasticsearch must hold. Each one is gated
// on what the resolved repository needs. A nil SnapshotStorage, or one whose
// bucket does not resolve, gets none of them.
//
// The gates read the identity mechanism, not the storage type. S3 and GCS
// share a branch here because they share a mechanism, which is the reason,
// rather than because neither of them is Azure.
func (s *SnapshotStorage) Mutations() []eckelasticsearch.Mutation {
	repo := s.repositoryOrNil()
	if repo == nil {
		return nil
	}

	return []eckelasticsearch.Mutation{
		{
			// ECK mounts no ServiceAccount token unless the pod template asks
			// for one, and both IRSA and Workload Identity Federation read the
			// projected token of the pod. Azure is not here: it projects a
			// token of its own below, with the audience that Entra ID expects.
			Name:    "ServiceAccountToken",
			Feature: feature.NewBooleanGate(repo.identity == identityFromServiceAccountToken),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.Edit(func(es *esv1.Elasticsearch) error {
					automount := true
					es.Spec.NodeSets[0].PodTemplate.Spec.AutomountServiceAccountToken = &automount
					return nil
				})
				return nil
			},
		},
		{
			Name:    "AzureWorkloadIdentity",
			Feature: feature.NewBooleanGate(repo.identity == identityFromFederatedToken),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.Edit(func(es *esv1.Elasticsearch) error {
					template := &es.Spec.NodeSets[0].PodTemplate
					// Without the label the webhook of Azure injects neither
					// the client id nor the tenant id, whatever the
					// ServiceAccount is annotated with.
					template.Labels = labels.Merge(
						template.Labels, s.Config.WorkloadIdentityPodLabels(),
					)
					expiration := int64(azureTokenExpirationSeconds)
					template.Spec.Volumes = append(template.Spec.Volumes, corev1.Volume{
						Name: azureTokenVolume,
						VolumeSource: corev1.VolumeSource{
							Projected: &corev1.ProjectedVolumeSource{
								Sources: []corev1.VolumeProjection{{
									ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
										Audience:          azureTokenAudience,
										ExpirationSeconds: &expiration,
										Path:              azureTokenVolume,
									},
								}},
							},
						},
					})
					return nil
				})
				m.EditContainer(NodeSetName, func(c *editors.ContainerEditor) error {
					container := c.Raw()
					container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
						Name:      azureTokenVolume,
						MountPath: azureTokenDir,
					})
					c.EnsureEnvVar(corev1.EnvVar{
						Name:  azureFederatedTokenFileEnv,
						Value: azureTokenDir + "/" + azureTokenVolume,
					})
					return nil
				})
				return nil
			},
		},
		{
			Name:    "AWSWebIdentityToken",
			Feature: feature.NewBooleanGate(repo.webIdentityToken),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.Edit(func(es *esv1.Elasticsearch) error {
					template := &es.Spec.NodeSets[0].PodTemplate
					expiration := int64(awsTokenExpirationSeconds)
					template.Spec.Volumes = append(template.Spec.Volumes, corev1.Volume{
						Name: awsTokenVolume,
						VolumeSource: corev1.VolumeSource{
							Projected: &corev1.ProjectedVolumeSource{
								Sources: []corev1.VolumeProjection{{
									ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
										Audience:          awsTokenAudience,
										ExpirationSeconds: &expiration,
										Path:              awsTokenFile,
									},
								}},
							},
						},
					})
					return nil
				})
				m.EditContainer(NodeSetName, func(c *editors.ContainerEditor) error {
					container := c.Raw()
					container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
						Name:      awsTokenVolume,
						MountPath: awsTokenDir,
						ReadOnly:  true,
					})
					return nil
				})
				return nil
			},
		},
		{
			// Only the settings that the keystore does not take land here, and
			// a client whose settings are all default needs none of them.
			Name:    "NodeConfig",
			Feature: feature.NewBooleanGate(len(repo.nodeConfig) > 0),
			Mutate: func(m *eckelasticsearch.Mutator) error {
				m.Edit(func(es *esv1.Elasticsearch) error {
					nodeSet := &es.Spec.NodeSets[0]
					if nodeSet.Config == nil {
						nodeSet.Config = &commonv1.Config{Data: map[string]any{}}
					}
					maps.Copy(nodeSet.Config.Data, repo.nodeConfig)
					return nil
				})
				return nil
			},
		},
	}
}

// IdentityAnnotations returns the ServiceAccount annotations that bind the
// identity of the bucket, or nil when there is no bucket or no identity.
func (s *SnapshotStorage) IdentityAnnotations() map[string]string {
	if s == nil {
		return nil
	}

	return s.Config.WorkloadIdentityAnnotations()
}

// WorkloadIdentity reports whether the nodes authenticate against the bucket
// as their ServiceAccount. It is true for every workload-identity bucket,
// annotation or not: EKS Pod Identity and Workload Identity Federation bind
// the ServiceAccount by name on the cloud side, so the account must exist and
// be referenced even when there is nothing to annotate onto it.
func (s *SnapshotStorage) WorkloadIdentity() bool {
	return s != nil && s.Config != nil && s.Credentials == nil
}

// HasRepository reports whether the server has a snapshot repository to
// register and to publish.
func (s *SnapshotStorage) HasRepository() bool {
	return s != nil && s.Config != nil
}

// PublishedRepositoryName returns the repository name that the contract of
// the server owner publishes, or the empty string when the repository that
// owner needs is not registered. The contract promises a registered
// repository: a name published earlier sends the first snapshot of a
// consumer into a repository that does not exist.
//
// registered is the repository that Elasticsearch last confirmed, as the
// status of owner records it. A name other than the one that owner needs
// publishes nothing, so a server that converged under an older naming rule
// waits for the repository under the new name.
//
// The record is the last observed convergence, so it also holds through a
// suspension: a suspended owner, with suspended true, keeps the name also when
// its bucket does not resolve, because the repository persists in the cluster
// state that the data volumes retain. A running owner with no bucket publishes
// nothing.
func (s *SnapshotStorage) PublishedRepositoryName(owner metav1.Object, registered string, suspended bool) string {
	name := snapshotrepository.RepositoryName(owner)
	if registered != name {
		return ""
	}
	if !s.HasRepository() && !suspended {
		return ""
	}

	return name
}

// resolve reduces the contract and its credentials to how the nodes reach the
// bucket, or reports why the bucket cannot back a repository.
//
// A bucket that snapshotrepository.Resolve accepts also resolves here.
func (s *SnapshotStorage) resolve() (*snapshotRepository, error) {
	if s == nil || s.Config == nil {
		return nil, errors.New("no bucket is referenced")
	}

	resolved, err := snapshotrepository.Resolve(s.Config)
	if err != nil {
		return nil, err
	}

	repo := &snapshotRepository{
		keystore: map[string][]byte{},
		identity: identityFromServiceAccountToken,
	}
	if s.Credentials != nil {
		repo.identity = identityFromKeystore
	}

	switch resolved.Type() {
	case esadmin.RepositoryTypeS3:
		if s.Credentials != nil {
			repo.keystore[accessKeyKeystorePath] = []byte(s.Credentials.AccessKeyID)
			repo.keystore[secretKeyKeystorePath] = []byte(s.Credentials.SecretAccessKey)
		} else {
			repo.webIdentityToken = true
		}

	case esadmin.RepositoryTypeGCS:
		if s.Credentials != nil {
			repo.keystore[credentialsFileKeystorePath] = s.Credentials.ServiceAccountJSON
		}

	case esadmin.RepositoryTypeAzure:
		// The account is the one mandatory setting of an azure client, and
		// the keystore is the only place that takes it, so it is there under
		// every authentication choice. The key is what workload identity
		// replaces: left out, the Azure SDK takes the identity of the pod.
		repo.keystore[accountKeystorePath] = []byte(s.Config.Spec.AzureBlob.AccountName)
		if s.Credentials != nil {
			repo.keystore[accountKeyKeystorePath] = []byte(s.Credentials.AccountKey)
		} else {
			repo.identity = identityFromFederatedToken
		}

		if suffix := resolved.AzureEndpointSuffix(); suffix != "" {
			repo.nodeConfig = map[string]any{azureEndpointSuffixSetting: suffix}
		}

	default:
		return nil, fmt.Errorf("the snapshot repository type %q has no client settings", resolved.Type())
	}

	return repo, nil
}

// repositoryOrNil resolves the bucket and drops the reason it could not. The
// renderers use it: a bucket that does not resolve renders nothing, and the
// pre-check has already reported why to the user.
func (s *SnapshotStorage) repositoryOrNil() *snapshotRepository {
	repo, err := s.resolve()
	if err != nil {
		return nil
	}

	return repo
}

// KeystoreEntries returns the keystore entries that the repository client of
// the bucket needs, keyed by the setting each one carries. The map is empty,
// never nil, when the bucket needs none or does not resolve.
func (s *SnapshotStorage) KeystoreEntries() map[string][]byte {
	repo := s.repositoryOrNil()
	if repo == nil {
		return map[string][]byte{}
	}

	return repo.keystore
}

// Keystore reports whether the nodes need a keystore Secret.
func (s *SnapshotStorage) Keystore() bool {
	return len(s.KeystoreEntries()) > 0
}

// KeystoreComponent builds the keystore component of server: the Secret whose
// entries ECK loads into the keystore of every node. It holds the client
// settings of the snapshot bucket that Elasticsearch takes from the keystore
// alone, never from the settings of the repository. The Secret is rendered
// only while storage needs keystore entries. Otherwise the component deletes
// it when it carries the owner reference of server. A nil storage needs none.
//
// The clusterTaken message is the ClusterTakenMessage while an ECK resource of
// the name of server exists that server does not control, and empty
// otherwise. While it is set, the component writes no Secret.
func KeystoreComponent(
	server *v1.SearchServer,
	storage *SnapshotStorage,
	clusterTaken string,
) (*component.Component, error) {
	keystoreSecret, err := secret.NewBuilder(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      KeystoreSecretName(server),
			Namespace: server.Namespace,
			Labels:    managedLabels(server),
		},
		Type: corev1.SecretTypeOpaque,
		Data: storage.KeystoreEntries(),
	}).WithGuard(ownedchild.TakenGuard[corev1.Secret](clusterTaken)).Build()
	if err != nil {
		return nil, err
	}

	return component.NewComponentBuilder().
		WithName("keystore").
		WithConditionType(v1.ConditionKeystoreReady).
		WithResource(
			keystoreSecret, component.GatedBy(feature.NewBooleanGate(storage.Keystore())), component.DeleteOnlyIfOwned(),
		).
		Build()
}
