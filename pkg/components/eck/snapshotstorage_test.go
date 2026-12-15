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
	"testing"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/eckelasticsearch"
)

// keystoreData returns the keystore entries of storage, or nil when the
// nodes need no keystore Secret.
func keystoreData(t *testing.T, storage *SnapshotStorage) map[string][]byte {
	t.Helper()

	if !storage.Keystore() {
		return nil
	}

	return storage.KeystoreEntries()
}

func s3Bucket(auth v1.S3StorageAuth) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3:   &v1.S3Storage{BucketName: "camunda-backups", BasePath: "clusters", Region: "eu-west-1", Auth: auth},
		},
	}
}

func gcsBucket(auth v1.GCSStorageAuth) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeGCS,
			GCS:  &v1.GCSStorage{BucketName: "camunda-backups", BasePath: "clusters", Auth: auth},
		},
	}
}

func azureBucket(auth v1.AzureBlobStorageAuth, endpoint string) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeAzureBlob,
			AzureBlob: &v1.AzureBlobStorage{
				AccountName: "camundabackups",
				Container:   "backups",
				BasePath:    "clusters",
				Endpoint:    endpoint,
				Auth:        auth,
			},
		},
	}
}

func TestKeystoreHoldsTheAccessKeyPairOfAnS3Bucket(t *testing.T) {
	t.Parallel()

	data := keystoreData(t, &SnapshotStorage{
		Config:      s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}),
		Credentials: &objectstore.Credentials{AccessKeyID: "id", SecretAccessKey: "secret"},
	})

	assert.Equal(
		t, map[string][]byte{
			"s3.client.default.access_key": []byte("id"),
			"s3.client.default.secret_key": []byte("secret"),
		}, data,
	)
}

func TestKeystoreHoldsTheServiceAccountKeyOfAGCSBucket(t *testing.T) {
	t.Parallel()

	data := keystoreData(t, &SnapshotStorage{
		Config:      gcsBucket(v1.GCSStorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}),
		Credentials: &objectstore.Credentials{ServiceAccountJSON: []byte(`{"type":"service_account"}`)},
	})

	assert.Equal(
		t, map[string][]byte{
			"gcs.client.default.credentials_file": []byte(`{"type":"service_account"}`),
		}, data,
	)
}

func TestKeystoreHoldsTheAccountAndKeyOfAnAzureContainer(t *testing.T) {
	t.Parallel()

	data := keystoreData(t, &SnapshotStorage{
		Config:      azureBucket(v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}, ""),
		Credentials: &objectstore.Credentials{AccountKey: "account-key"},
	})

	assert.Equal(
		t, map[string][]byte{
			"azure.client.default.account": []byte("camundabackups"),
			"azure.client.default.key":     []byte("account-key"),
		}, data,
	)
}

// The account is the one mandatory setting of an azure client, so an azure
// container needs a keystore even under workload identity. Without it the
// repository plugin fails to find the client at all. The key is what workload
// identity replaces: left out, the Azure SDK takes the identity of the pod.
func TestKeystoreHoldsTheAccountOfAnAzureContainerUnderWorkloadIdentity(t *testing.T) {
	t.Parallel()

	data := keystoreData(t, &SnapshotStorage{
		Config: azureBucket(v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}, ""),
	})

	assert.Equal(
		t, map[string][]byte{
			"azure.client.default.account": []byte("camundabackups"),
		}, data,
	)
}

// S3 and GCS carry the identity of the pod itself, so a workload-identity
// bucket of either type needs no keystore at all.
func TestNoKeystoreForAnS3OrGCSBucketUnderWorkloadIdentity(t *testing.T) {
	t.Parallel()

	s3 := keystoreData(t, &SnapshotStorage{
		Config: s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}),
	})
	assert.Nil(t, s3)

	gcs := keystoreData(t, &SnapshotStorage{
		Config: gcsBucket(v1.GCSStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}),
	})
	assert.Nil(t, gcs)
}

// elasticsearchOf applies the mutations of storage to an Elasticsearch with
// one node set called NodeSetName and returns it.
func elasticsearchOf(t *testing.T, storage *SnapshotStorage) *esv1.Elasticsearch {
	t.Helper()

	resource, err := eckelasticsearch.NewBuilder(&esv1.Elasticsearch{
		ObjectMeta: metav1.ObjectMeta{Name: "my-server", Namespace: "my-ns"},
		Spec:       esv1.ElasticsearchSpec{NodeSets: []esv1.NodeSet{{Name: NodeSetName, Count: 1}}},
	}).WithMutation(storage.Mutations()...).Build()
	require.NoError(t, err)

	object, err := resource.Object()
	require.NoError(t, err)
	require.NoError(t, resource.Mutate(object))

	return object.(*esv1.Elasticsearch)
}

// ECK mounts no ServiceAccount token unless the pod template asks for one, and
// both IRSA and Workload Identity Federation read the projected token of the
// pod. Without this the nodes hold the annotated ServiceAccount in name only.
func TestWorkloadIdentityMountsTheServiceAccountToken(t *testing.T) {
	t.Parallel()

	for name, storage := range map[string]*SnapshotStorage{
		"s3":  {Config: s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity})},
		"gcs": {Config: gcsBucket(v1.GCSStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity})},
	} {
		t.Run(name, func(t *testing.T) {
			pod := elasticsearchOf(t, storage).Spec.NodeSets[0].PodTemplate.Spec

			require.NotNil(t, pod.AutomountServiceAccountToken)
			assert.True(t, *pod.AutomountServiceAccountToken)
		})
	}
}

// A bucket with static credentials authenticates from the keystore, so the
// nodes need no token of their own.
func TestStaticCredentialsMountNoServiceAccountToken(t *testing.T) {
	t.Parallel()

	pod := elasticsearchOf(t, &SnapshotStorage{
		Config:      s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}),
		Credentials: &objectstore.Credentials{AccessKeyID: "id", SecretAccessKey: "secret"},
	}).Spec.NodeSets[0].PodTemplate.Spec

	assert.Nil(t, pod.AutomountServiceAccountToken)
}

// Azure workload identity is the one that needs more than a ServiceAccount.
// The webhook of Azure injects nothing without the pod label, and
// Elasticsearch reads the federated token only from under its own config
// directory, so the operator projects the token there itself and points the
// Azure SDK at it.
func TestAzureWorkloadIdentityProjectsTheFederatedToken(t *testing.T) {
	t.Parallel()

	es := elasticsearchOf(t, &SnapshotStorage{
		Config: azureBucket(v1.AzureBlobStorageAuth{
			Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
			WorkloadIdentity: &v1.AzureBlobWorkloadIdentity{ClientID: "00000000-0000-0000-0000-000000000000"},
		}, ""),
	})
	template := es.Spec.NodeSets[0].PodTemplate

	assert.Equal(t, "true", template.Labels["azure.workload.identity/use"])

	require.Len(t, template.Spec.Volumes, 1)
	volume := template.Spec.Volumes[0]
	assert.Equal(t, "azure-identity-token", volume.Name)
	require.NotNil(t, volume.Projected)
	require.Len(t, volume.Projected.Sources, 1)
	token := volume.Projected.Sources[0].ServiceAccountToken
	require.NotNil(t, token)
	assert.Equal(t, "api://AzureADTokenExchange", token.Audience)
	assert.Equal(t, "azure-identity-token", token.Path)

	require.Len(t, template.Spec.Containers, 1)
	container := template.Spec.Containers[0]
	require.Len(t, container.VolumeMounts, 1)
	assert.Equal(t, "azure-identity-token", container.VolumeMounts[0].Name)
	assert.Equal(
		t, "/usr/share/elasticsearch/config/azure/tokens", container.VolumeMounts[0].MountPath,
	)
	assert.Contains(t, container.Env, corev1.EnvVar{
		Name:  "AZURE_FEDERATED_TOKEN_FILE",
		Value: "/usr/share/elasticsearch/config/azure/tokens/azure-identity-token",
	})
}

// An azure container with static credentials reads the account key from the
// keystore, so none of the workload-identity plumbing applies.
func TestAzureCredentialsProjectNoFederatedToken(t *testing.T) {
	t.Parallel()

	template := elasticsearchOf(t, &SnapshotStorage{
		Config:      azureBucket(v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}, ""),
		Credentials: &objectstore.Credentials{AccountKey: "account-key"},
	}).Spec.NodeSets[0].PodTemplate

	assert.NotContains(t, template.Labels, "azure.workload.identity/use")
	assert.Empty(t, template.Spec.Volumes)
}

// Elasticsearch reads an AWS web identity token only at one fixed path under
// its config directory, so every S3 bucket under workload identity gets the
// token there, also when the role is set on the ServiceAccount alone. The
// container names no AWS variable: the EKS webhook adds neither AWS_ROLE_ARN
// nor AWS_WEB_IDENTITY_TOKEN_FILE to a container that names one of them, and
// Elasticsearch needs both.
func TestS3WorkloadIdentityProjectsTheWebIdentityToken(t *testing.T) {
	t.Parallel()

	for name, identity := range map[string]*v1.S3WorkloadIdentity{
		"a role":         {RoleARN: "arn:aws:iam::123456789012:role/camunda"},
		"an empty block": {},
		"no block":       nil,
	} {
		t.Run(name, func(t *testing.T) {
			template := elasticsearchOf(t, &SnapshotStorage{
				Config: s3Bucket(v1.S3StorageAuth{
					Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
					WorkloadIdentity: identity,
				}),
			}).Spec.NodeSets[0].PodTemplate

			require.Len(t, template.Spec.Volumes, 1)
			volume := template.Spec.Volumes[0]
			assert.Equal(t, "aws-web-identity-token", volume.Name)
			require.NotNil(t, volume.Projected)
			require.Len(t, volume.Projected.Sources, 1)
			token := volume.Projected.Sources[0].ServiceAccountToken
			require.NotNil(t, token)
			assert.Equal(t, "sts.amazonaws.com", token.Audience)
			assert.Equal(t, "aws-web-identity-token-file", token.Path)
			require.NotNil(t, token.ExpirationSeconds)
			assert.Equal(t, int64(86400), *token.ExpirationSeconds)

			require.Len(t, template.Spec.Containers, 1)
			container := template.Spec.Containers[0]
			assert.Equal(t, "elasticsearch", container.Name)
			assert.Equal(
				t,
				[]corev1.VolumeMount{{
					Name:      "aws-web-identity-token",
					MountPath: "/usr/share/elasticsearch/config/repository-s3",
					ReadOnly:  true,
				}},
				container.VolumeMounts,
			)
			for _, env := range container.Env {
				assert.NotContains(t, []string{"AWS_ROLE_ARN", "AWS_WEB_IDENTITY_TOKEN_FILE"}, env.Name)
			}
		})
	}
}

// Static S3 keys, GCS, and Azure read no AWS web identity token, so their pod
// templates stay as they are.
func TestOnlyS3WorkloadIdentityProjectsTheWebIdentityToken(t *testing.T) {
	t.Parallel()

	for name, storage := range map[string]*SnapshotStorage{
		"s3 credentials": {
			Config:      s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}),
			Credentials: &objectstore.Credentials{AccessKeyID: "id", SecretAccessKey: "secret"},
		},
		"gcs workload identity": {
			Config: gcsBucket(v1.GCSStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}),
		},
		"gcs credentials": {
			Config:      gcsBucket(v1.GCSStorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}),
			Credentials: &objectstore.Credentials{ServiceAccountJSON: []byte(`{}`)},
		},
		"azure workload identity": {
			Config: azureBucket(v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}, ""),
		},
		"azure credentials": {
			Config:      azureBucket(v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeCredentials}, ""),
			Credentials: &objectstore.Credentials{AccountKey: "account-key"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			pod := elasticsearchOf(t, storage).Spec.NodeSets[0].PodTemplate.Spec

			for _, volume := range pod.Volumes {
				assert.NotEqual(t, "aws-web-identity-token", volume.Name)
			}
			for _, container := range pod.Containers {
				for _, mount := range container.VolumeMounts {
					assert.NotEqual(t, "/usr/share/elasticsearch/config/repository-s3", mount.MountPath)
				}
			}
		})
	}
}

// The endpoint suffix of an azure client is node configuration: the keystore
// does not take it, and neither do the repository settings.
func TestAzureSovereignEndpointConfiguresTheNodes(t *testing.T) {
	t.Parallel()

	es := elasticsearchOf(t, &SnapshotStorage{
		Config: azureBucket(
			v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity},
			"https://camundabackups.blob.core.chinacloudapi.cn",
		),
	})

	config := es.Spec.NodeSets[0].Config
	require.NotNil(t, config)
	assert.Equal(t, "core.chinacloudapi.cn", config.Data["azure.client.default.endpoint_suffix"])
}

// The public endpoint of the account is what an azure client assumes, so it
// leaves the node configuration alone.
func TestAzurePublicEndpointConfiguresNothing(t *testing.T) {
	t.Parallel()

	es := elasticsearchOf(t, &SnapshotStorage{
		Config: azureBucket(v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}, ""),
	})

	assert.Nil(t, es.Spec.NodeSets[0].Config)
}

// A contract whose declared type and block disagree names no bucket, so every
// renderer must treat it as one with nothing to render. The pre-check rejects
// such a contract before the components are built, but a panic here would
// take the whole manager down if it ever did reach them.
func TestAMismatchedContractRendersNothing(t *testing.T) {
	t.Parallel()

	storage := &SnapshotStorage{Config: &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
		Spec:       v1.ObjectStorageConfigSpec{Type: v1.ObjectStorageTypeAzureBlob},
	}}

	assert.Nil(t, keystoreData(t, storage))
	assert.NotNil(t, elasticsearchOf(t, storage))
}

// The contract names a repository only once its registration converged: a
// name published earlier sends the first snapshot of a consumer into a
// repository that does not exist. Suspension keeps the last converged name,
// because the registration persists in the cluster state that the data
// volumes retain.
func TestPublishedRepositoryName(t *testing.T) {
	t.Parallel()

	owner := &metav1.ObjectMeta{Name: "my-es", Namespace: "my-ns"}
	storage := &SnapshotStorage{Config: s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity})}
	var none *SnapshotStorage

	assert.Empty(t, storage.PublishedRepositoryName(owner, "", false), "not yet registered")
	assert.Equal(t, "my-ns.my-es", storage.PublishedRepositoryName(owner, "my-ns.my-es", false))
	assert.Equal(
		t, "my-ns.my-es", none.PublishedRepositoryName(owner, "my-ns.my-es", true),
		"suspension resolves no bucket but keeps the registered name",
	)
	assert.Empty(t, none.PublishedRepositoryName(owner, "my-ns.my-es", false), "a dropped bucket clears the name")
	// The record names the repository rather than counting it, so an owner
	// that converged under an older naming rule publishes nothing until the
	// repository it needs now exists.
	assert.Empty(
		t, storage.PublishedRepositoryName(owner, "my-es", false),
		"another name converged, so the repository this owner needs is not registered",
	)
}
