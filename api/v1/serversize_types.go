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

// ServerSize is the size of a server. It has two forms. A class that runs the
// server in pods reads resources. A class that orders a managed service from a
// cloud provider reads instanceClass. A size can set both forms, so that one
// value suits each kind of class.
// +kubebuilder:validation:XValidation:rule="has(self.resources) || has(self.instanceClass)",message="size needs resources, instanceClass, or both"
type ServerSize struct {
	// Resources are the CPU and memory of each instance of the server.
	// +optional
	Resources *ServerResources `json:"resources,omitempty"`
	// InstanceClass is the instance type of a managed service, as the cloud
	// provider names it, for example db.t4g.medium.
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$`
	// +optional
	InstanceClass string `json:"instanceClass,omitempty"`
}

// ServerResources are the CPU and memory of each instance of a server. An
// amount must not be negative, and a limit must not be less than its request.
type ServerResources struct {
	// Requests are the CPU and memory that the scheduler keeps free for each
	// instance.
	// +optional
	Requests *CPUAndMemory `json:"requests,omitempty"`
	// Limits are the most CPU and memory that each instance can use.
	// +optional
	Limits *CPUAndMemory `json:"limits,omitempty"`
}

// CPUAndMemory is an amount of CPU and of memory, as Kubernetes quantities.
type CPUAndMemory struct {
	// CPU is an amount of CPU, for example 500m or 2.
	// +optional
	CPU *resource.Quantity `json:"cpu,omitempty"`
	// Memory is an amount of memory, for example 2Gi.
	// +optional
	Memory *resource.Quantity `json:"memory,omitempty"`
}

// ServerSizeOffer is one size that a class offers.
type ServerSizeOffer struct {
	// Name identifies the offer in the class, for example small.
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +required
	Name string `json:"name"`
	// Description tells a person what the offer is for, for example "For
	// development".
	// +kubebuilder:validation:MaxLength=256
	// +optional
	Description string `json:"description,omitempty"`
	// Size is the size that the offer gives a server.
	// +required
	Size ServerSize `json:"size"`
}
