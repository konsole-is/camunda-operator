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

import (
	"k8s.io/apimachinery/pkg/api/resource"
)

// ServerStorage is the storage of each instance of a server.
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.size) || (has(self.size) && !quantity(string(self.size)).isLessThan(quantity(string(oldSelf.size))))",message="storage.size cannot decrease or be removed"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.className) || (has(self.className) && self.className == oldSelf.className)",message="storage.className cannot change once set"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.encryption) || (has(self.encryption) && self.encryption == oldSelf.encryption)",message="storage.encryption cannot change once set"
type ServerStorage struct {
	// Size is the size of the data volume of each instance. A class that runs
	// the server in pods needs it. A server of such a class without it is not
	// Ready, with the reason StorageSizeMissing.
	//
	// Size can be added later. Once set, it cannot decrease and cannot be
	// removed, because a data volume cannot become smaller in place.
	// +optional
	Size *resource.Quantity `json:"size,omitempty"`
	// ClassName is the StorageClass of the data volumes. When unset, the class
	// of the server chooses the StorageClass. ClassName cannot change once
	// set.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +optional
	ClassName *string `json:"className,omitempty"`
	// Encryption is the key that encrypts the data at rest, for a class that
	// can use a key of its own. Encryption cannot change once set.
	// +optional
	Encryption *ServerStorageEncryption `json:"encryption,omitempty"`
}

// ServerStorageEncryption names the key that encrypts the data of a server
// at rest.
type ServerStorageEncryption struct {
	// KeyRef names the key, as the class of the server reads it, for example
	// the ARN of a key in AWS KMS.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=2048
	// +required
	KeyRef string `json:"keyRef"`
}

// ServerBackupStorage names the bucket for the backups of a server.
type ServerBackupStorage struct {
	// ObjectStorageRef names an ObjectStorageConfig in the namespace of the
	// server. The server writes under a prefix of that bucket that only this
	// server uses.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=253
	// +required
	ObjectStorageRef string `json:"objectStorageRef"`
}

// ServerIdentity is the identity of the workloads of a server.
type ServerIdentity struct {
	// ServiceAccountName is the ServiceAccount of the workloads of the server.
	// A class that runs pods creates it and runs each pod under it. The
	// server takes over an existing ServiceAccount of that name that no other
	// owner controls, and Kubernetes deletes the account with the server. A
	// server of the class eck whose Elasticsearch name is taken creates no
	// account and takes none over. When unset, the class chooses the name. It
	// cannot be added, changed, or removed after the server is created.
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`
	// +optional
	ServiceAccountName string `json:"serviceAccountName,omitempty"`
	// ServiceAccountAnnotations are set on that ServiceAccount. Usually these
	// are workload-identity annotations (IRSA, GCP Workload Identity, and
	// more) that give the workloads access to cloud resources. An annotation
	// set here wins over an annotation that the server adds with the same key.
	// +optional
	ServiceAccountAnnotations map[string]string `json:"serviceAccountAnnotations,omitempty"`
}
