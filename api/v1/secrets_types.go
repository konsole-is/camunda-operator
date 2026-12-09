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

package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// SecretsSpec configures the secret store that a cluster resolves process
// secrets from. It is the Camunda configuration camunda.secrets, with the
// store ID default. It needs Camunda 8.10 or later.
type SecretsSpec struct {
	// Store is the one store that the cluster reads secrets from.
	Store SecretStoreSpec `json:"store"`
	// Cache configures the cache of resolved secrets. When it is not set,
	// Camunda keeps its defaults: a ttl of 20m and a maxSize of 1000.
	// +optional
	Cache *SecretCacheSpec `json:"cache,omitempty"`
}

// SecretStoreSpec selects the store of a cluster. Exactly one of file, aws,
// and gcp is set.
// +kubebuilder:validation:XValidation:rule="[has(self.file), has(self.aws), has(self.gcp)].filter(x, x).size() == 1",message="set exactly one of file, aws, gcp"
type SecretStoreSpec struct {
	// File reads secrets from Kubernetes Secrets in the namespace of the
	// cluster.
	// +optional
	File *FileSecretStoreSpec `json:"file,omitempty"`
	// AWS reads secrets from AWS Secrets Manager.
	// +optional
	AWS *AWSSecretStoreSpec `json:"aws,omitempty"`
	// GCP reads secrets from GCP Secret Manager.
	// +optional
	GCP *GCPSecretStoreSpec `json:"gcp,omitempty"`
}

// FileSecretStoreSpec is a store of secrets in Kubernetes Secrets.
type FileSecretStoreSpec struct {
	// SecretRefs names the Secrets, in the namespace of the cluster, that
	// hold the secrets. Each key of a Secret is one secret: the key is the
	// name of the secret, and the value is its value. Camunda resolves only
	// a name of letters, digits, _ and -, so a key such as api.key does not
	// resolve. A missing Secret sets Ready to False with reason
	// MissingSecret. A key that two listed Secrets hold sets Ready to False
	// with reason InvalidReference. A changed value takes effect without a
	// restart of the pods. It arrives after the kubelet updates the files of
	// the pod and after the cache ttl.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=16
	// +listType=map
	// +listMapKey=name
	SecretRefs []LocalSecretRef `json:"secretRefs"`
}

// AWSSecretStoreSpec is a store in AWS Secrets Manager.
// +kubebuilder:validation:XValidation:rule="!(has(self.batch) && has(self.batch.enabled) && self.batch.enabled && has(self.containerSecretId))",message="batch.enabled and containerSecretId cannot be set together"
type AWSSecretStoreSpec struct {
	// Region is the AWS region of the secrets. When it is not set, Camunda
	// takes the region from the AWS_REGION variable of the pod or from the
	// instance metadata of the node.
	// +kubebuilder:validation:MinLength=1
	// +optional
	Region string `json:"region,omitempty"`
	// PathPrefix is put in front of each secret name to form the AWS secret
	// ID, with no separator added. For example, the prefix camunda/ and the
	// secret db-password read the AWS secret camunda/db-password.
	// +optional
	PathPrefix string `json:"pathPrefix,omitempty"`
	// ContainerSecretID names one AWS secret whose value is a flat JSON
	// object. Each key of the object is one secret. PathPrefix applies to
	// this ID too. It cannot be set together with batch.enabled.
	// +kubebuilder:validation:Pattern=`\S`
	// +optional
	ContainerSecretID string `json:"containerSecretId,omitempty"`
	// Batch reads several secrets in one call to AWS. The IAM role then
	// also needs the action secretsmanager:BatchGetSecretValue.
	// +optional
	Batch *SecretStoreBatchSpec `json:"batch,omitempty"`
}

// SecretStoreBatchSpec configures the batch reads of an AWS store.
type SecretStoreBatchSpec struct {
	// Enabled turns the batch reads on. Camunda defaults to false.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
	// Size is the largest number of secrets in one batch read. Camunda
	// defaults to 20.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=20
	// +optional
	Size *int32 `json:"size,omitempty"`
}

// GCPSecretStoreSpec is a store in GCP Secret Manager.
// +kubebuilder:validation:XValidation:rule="!has(self.containerSecretId) || (has(self.pathPrefix) ? size(self.pathPrefix) : 0) + size(self.containerSecretId) <= 255",message="pathPrefix and containerSecretId together must be at most 255 characters"
type GCPSecretStoreSpec struct {
	// ProjectID is the GCP project that holds the secrets. When it is not
	// set, Camunda takes the default project of the application default
	// credentials, for example from the GKE metadata server. Without one,
	// the pods fail to start.
	// +kubebuilder:validation:Pattern=`\S`
	// +optional
	ProjectID string `json:"projectId,omitempty"`
	// PathPrefix is put in front of each secret name to form the GCP secret
	// ID, with no separator added. GCP secret IDs allow letters, digits, _
	// and - only, so use a prefix such as camunda-.
	// +kubebuilder:validation:Pattern=`^[a-zA-Z0-9_-]*$`
	// +kubebuilder:validation:MaxLength=255
	// +optional
	PathPrefix string `json:"pathPrefix,omitempty"`
	// Endpoint replaces the global Secret Manager endpoint, for example
	// with a regional endpoint such as
	// secretmanager.europe-west1.rep.googleapis.com:443.
	// +kubebuilder:validation:Pattern=`\S`
	// +optional
	Endpoint string `json:"endpoint,omitempty"`
	// ContainerSecretID names one GCP secret whose value is a flat JSON
	// object. Each key of the object is one secret. PathPrefix applies to
	// this ID too, and the two together are at most 255 characters.
	// +kubebuilder:validation:Pattern=`^[a-zA-Z0-9_-]*$`
	// +kubebuilder:validation:MaxLength=255
	// +optional
	ContainerSecretID string `json:"containerSecretId,omitempty"`
}

// SecretCacheSpec configures the cache of resolved secrets.
type SecretCacheSpec struct {
	// TTL is how long the cluster serves a resolved secret from the cache
	// before it reads the store again. It is a whole number of minutes, at
	// least 1m. Camunda defaults to 20m.
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MaxLength=32
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('1m') && timestamp(0) + duration(self) == timestamp(duration(self).getMinutes() * 60)",message="ttl must be whole minutes, at least 1m"
	// +optional
	TTL *metav1.Duration `json:"ttl,omitempty"`
	// MaxSize is the largest number of secrets in the cache. Camunda
	// defaults to 1000.
	// +kubebuilder:validation:Minimum=1
	// +optional
	MaxSize *int32 `json:"maxSize,omitempty"`
}
