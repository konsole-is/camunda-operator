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

package camundaoptimize

import (
	"time"

	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/images"
	"github.com/konsole-is/camunda-operator/pkg/searchengine"
)

// Input is everything the pure package needs to render one Optimize instance.
// The controller fills it in its pre-checks.
type Input struct {
	// Optimize is the CamundaOptimize as it was read.
	Optimize *v1.CamundaOptimize
	// ClusterName is the name of the CamundaCluster that spec.clusterRef
	// names. It is the camunda.io/cluster label value of every rendered
	// resource, so an extension finds the Optimize workloads of a cluster the
	// same way it finds the cluster's own.
	ClusterName string
	// Partitions is the partition count of the referenced cluster. Optimize
	// reads every partition of the exported records.
	Partitions int32
	// Suspended reports whether the Optimize workloads go to zero with the
	// referenced cluster. Three states set it: spec.suspend of that cluster,
	// another cluster holding the storage claim of its backend, and a wait for
	// the pods of another cluster to leave that backend. The claim gate adds a
	// fourth from this side, because the cluster can report itself healthy
	// while it does not hold the claim yet.
	//
	// Optimize follows the cluster: it scales both workloads to zero, the way
	// the cluster scales its own. The importer reads Elasticsearch directly, so
	// it otherwise keeps importing while the cluster writes nothing, and a
	// restore of that backend writes analytics from half-restored indices.
	Suspended bool
	// Platform is the spec of the CamundaPlatformConfig that the referenced
	// cluster names. It gives the image repositories and the license. It is
	// the zero value when the cluster names none.
	Platform v1.CamundaPlatformConfigSpec
	// Storage is the spec of the SearchConfig that the referenced cluster
	// names, with every Secret reference already pointed at its copy in the
	// CamundaOptimize namespace.
	Storage v1.SearchConfigSpec
	// Engine is the search engine of Storage. It names the Optimize
	// environment variables of the connection.
	Engine searchengine.Engine
	// StorageClaim is the name of the storage claim Lease of the backend that
	// the referenced cluster writes. It is the camunda.io/storage-claim label
	// value of the pods, so a cluster that takes the backend over waits for
	// the importer of the previous holder as it waits for the pods of that
	// cluster. It is always set.
	StorageClaim string
	// ClusterUID is the UID of the referenced cluster. The pods carry it
	// beside the storage claim, so the cluster tells its own pods from those
	// of another cluster on the same backend.
	ClusterUID types.UID
	// Auth is the ManagementAuthConfig that spec.managementAuthRef names, with
	// its client secret reference already pointed at its copy in the
	// CamundaOptimize namespace.
	Auth *v1.ManagementAuthConfig
	// HashInputs are the data digests of the referenced Secrets and the
	// generations of the referenced custom resources, as
	// "kind/namespace/name=value" strings. ConfigHash sorts them, so the
	// order does not matter.
	HashInputs []string
	// ServiceMonitorSupported reports whether the Kubernetes cluster serves
	// the ServiceMonitor kind. When false, no ServiceMonitor is rendered.
	ServiceMonitorSupported bool
	// OtherBudgets are the PodDisruptionBudgets of the namespace that this
	// CamundaOptimize does not control. One that selects the pods of the webapp
	// takes the place of the budget of the webapp.
	OtherBudgets []policyv1.PodDisruptionBudget
	// GracePeriod is how long a Deployment may take to become ready before
	// its condition reports Degraded or Down. Zero keeps the progress reason.
	GracePeriod time.Duration
}

// Image returns the container image of both workloads. The tag is
// spec.version of the CamundaOptimize. The platform config governs the
// repository and the registry.
func Image(in Input) string {
	return images.Resolve(&in.Platform, images.Optimize, in.Optimize.Spec.Version)
}

// workload returns the WorkloadSpec of a component, or the zero value when the
// spec sets no block for it.
func (in Input) workload(component string) v1.WorkloadSpec {
	var spec *v1.WorkloadSpec
	if component == ComponentWebapp {
		spec = in.Optimize.Spec.Webapp
	} else {
		spec = in.Optimize.Spec.Importer
	}
	if spec == nil {
		return v1.WorkloadSpec{}
	}

	return *spec
}

// replicas returns the replica count of a component. Both default to 1. CEL
// holds the importer to 0 or 1, because Optimize supports one active importer.
// 0 is the suspend value. It stops the import while a restore or an index
// rewrite runs.
func (in Input) replicas(component string) int32 {
	if r := in.workload(component).Replicas; r != nil {
		return *r
	}

	return 1
}

// serviceMonitorSpec returns the ServiceMonitor settings of the spec, or nil
// when it sets none.
func (in Input) serviceMonitorSpec() *v1.ServiceMonitorSpec {
	if in.Optimize.Spec.Monitoring == nil {
		return nil
	}

	return in.Optimize.Spec.Monitoring.ServiceMonitor
}
