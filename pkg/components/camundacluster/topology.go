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
	"maps"
	"slices"
	"strconv"
	"sync"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
)

// ProcessKind is the workload kind of a process.
type ProcessKind string

const (
	// ProcessStatefulSet is the kind of the brokers.
	ProcessStatefulSet ProcessKind = "StatefulSet"
	// ProcessDeployment is the kind of every other process.
	ProcessDeployment ProcessKind = "Deployment"
)

// Process is one workload of the cluster and the role it plays.
type Process struct {
	// Component is the label value and the name suffix of the process.
	Component string
	// Kind is the workload kind.
	Kind ProcessKind
	// Enabled reports whether the process runs in this topology. A disabled
	// process (an embedded gateway or web application, disabled connectors)
	// keeps its names and kind, so its component can delete what an earlier
	// topology created.
	Enabled bool
	// Replicas is the number of pods.
	Replicas int32
	// Profiles is SPRING_PROFILES_ACTIVE, sorted. It always contains
	// consolidated-auth for a unified process and is empty for connectors.
	Profiles []string
	// EmbeddedGateway is true on the brokers when they run the gateway
	// (ZEEBE_BROKER_GATEWAY_ENABLE).
	EmbeddedGateway bool
	// ServesHTTP reports whether the Service exposes port 8080: the gateway,
	// the web applications, the brokers with an embedded gateway, and
	// connectors.
	ServesHTTP bool
	// ServesGRPC reports whether the Service exposes port 26500: the gateway
	// and the brokers with an embedded gateway.
	ServesGRPC bool
	// ConditionType is the condition that the process reports, one of the
	// v1.Condition<X>Ready constants.
	ConditionType string
}

// webApp is one of the three web applications with the profile that serves
// it.
type webApp struct {
	component string
	profile   string
	condition string
	mode      func(Effective) v1.ComponentMode
}

// webApps lists the web applications in their stable order.
var webApps = []webApp{
	{ComponentOperate, camundaconfig.ProfileOperate, v1.ConditionOperateReady, Effective.OperateMode},
	{ComponentTasklist, camundaconfig.ProfileTasklist, v1.ConditionTasklistReady, Effective.TasklistMode},
	{ComponentAdmin, camundaconfig.ProfileAdmin, v1.ConditionAdminReady, Effective.AdminMode},
}

// Resolve maps the effective spec to its six processes in a stable order:
// zeebe, gateway, operate, tasklist, admin, connectors. Every process is
// returned; Enabled says whether it runs. An embedded web application rides
// on the gateway when the gateway is standalone, otherwise on zeebe; the host
// carries the application's profile.
func Resolve(e Effective) []Process {
	gatewayEmbedded := e.GatewayMode() == v1.ComponentModeEmbedded

	hostProfiles := []string{}
	apps := make([]Process, 0, len(webApps))
	for _, app := range webApps {
		standalone := app.mode(e) == v1.ComponentModeStandalone
		apps = append(apps, Process{
			Component:     app.component,
			Kind:          ProcessDeployment,
			Enabled:       standalone,
			Replicas:      e.Replicas(app.component),
			Profiles:      profiles(camundaconfig.ProfileGateway, app.profile),
			ServesHTTP:    true,
			ConditionType: app.condition,
		})
		if !standalone {
			hostProfiles = append(hostProfiles, app.profile)
		}
	}

	zeebe := Process{
		Component:       ComponentZeebe,
		Kind:            ProcessStatefulSet,
		Enabled:         true,
		Replicas:        e.ZeebeReplicas(),
		Profiles:        profiles(camundaconfig.ProfileBroker),
		EmbeddedGateway: gatewayEmbedded,
		ServesHTTP:      gatewayEmbedded,
		ServesGRPC:      gatewayEmbedded,
		ConditionType:   v1.ConditionZeebeReady,
	}
	gateway := Process{
		Component:     ComponentGateway,
		Kind:          ProcessDeployment,
		Enabled:       !gatewayEmbedded,
		Replicas:      e.Replicas(ComponentGateway),
		Profiles:      profiles(camundaconfig.ProfileGateway),
		ServesHTTP:    true,
		ServesGRPC:    true,
		ConditionType: v1.ConditionGatewayReady,
	}
	if gatewayEmbedded {
		zeebe.Profiles = profiles(append(hostProfiles, camundaconfig.ProfileBroker)...)
	} else {
		gateway.Profiles = profiles(append(hostProfiles, camundaconfig.ProfileGateway)...)
	}

	connectors := Process{
		Component:     ComponentConnectors,
		Kind:          ProcessDeployment,
		Enabled:       e.ConnectorsEnabled(),
		Replicas:      e.Replicas(ComponentConnectors),
		ServesHTTP:    true,
		ConditionType: v1.ConditionConnectorsReady,
	}

	return append(append([]Process{zeebe, gateway}, apps...), connectors)
}

// conditionTypes is the condition that the process of each component reports,
// built once. Resolve keeps the names and the condition of every process,
// enabled or not, so the pairing holds for any effective spec and an empty one
// serves to read it.
var conditionTypes = sync.OnceValue(func() map[string]string {
	processes := Resolve(Effective{})
	types := make(map[string]string, len(processes))
	for _, process := range processes {
		types[process.Component] = process.ConditionType
	}

	return types
})

// ConditionTypeFor returns the condition that the process of the given component
// reports on the cluster, and whether the component has a known condition type.
// A component the topology disables still has one: a disabled process keeps its
// condition so that it can report Disabled.
//
// A caller that acts on a workload outside the render reads the component from
// the label of that workload.
func ConditionTypeFor(comp string) (string, bool) {
	conditionType, ok := conditionTypes()[comp]

	return conditionType, ok
}

// ConditionTypes returns the condition that every process of a cluster reports,
// sorted. A caller that walks the conditions outside the render reads them here
// rather than resolving a topology it has no effective spec for.
func ConditionTypes() []string {
	return slices.Sorted(maps.Values(conditionTypes()))
}

// profiles returns the given profiles plus consolidated-auth, sorted.
func profiles(names ...string) []string {
	all := append(slices.Clone(names), camundaconfig.ProfileConsolidatedAuth)
	slices.Sort(all)
	return all
}

// ManagementEndpoint returns the base URL of the management API of a
// cluster: the Service of the process that serves it, on the management
// port. It is the endpoint that the cluster publishes in status.management,
// so an extension calls the actuator endpoints without knowing which process
// hosts them.
func ManagementEndpoint(cluster *v1.CamundaCluster, e Effective) string {
	return "http://" + gatewayServiceHost(cluster, e) + ":" + strconv.Itoa(int(PortManagement))
}

// RESTEndpoint returns the base URL of the orchestration cluster REST API
// (/v2) of a cluster: the Service of the process that runs the gateway, on
// the HTTP port. Connectors call it, and the controller sets a rotated
// admin password through its user API.
func RESTEndpoint(cluster *v1.CamundaCluster, e Effective) string {
	return "http://" + gatewayServiceHost(cluster, e) + ":" + strconv.Itoa(int(PortHTTP))
}

// GRPCEndpoint returns the host and the port of the gRPC API of a cluster: the
// Service of the process that runs the gateway, on the gRPC port. It carries
// no scheme, because a Zeebe client takes the address in that form.
func GRPCEndpoint(cluster *v1.CamundaCluster, e Effective) string {
	return gatewayServiceHost(cluster, e) + ":" + strconv.Itoa(int(PortGRPC))
}

// gatewayServiceHost returns the cluster-internal DNS name of the Service
// that hosts the gateway ports.
func gatewayServiceHost(cluster *v1.CamundaCluster, e Effective) string {
	return GatewayHost(cluster, e) + "." + cluster.Namespace + ".svc"
}

// GatewayHost returns the Service name that clients (connectors) call: the
// gateway Service, or the zeebe Service when the gateway is embedded.
func GatewayHost(cluster *v1.CamundaCluster, e Effective) string {
	return WorkloadName(cluster, GatewayComponent(e))
}

// ManagementComponents returns the components that status.management
// describes: the brokers, and the process that serves the management API.
func ManagementComponents(e Effective) []string {
	if gateway := GatewayComponent(e); gateway != ComponentZeebe {
		return []string{ComponentZeebe, gateway}
	}

	return []string{ComponentZeebe}
}

// GatewayComponent returns the component of the process that runs the
// gateway: the gateway itself, or the brokers when the gateway is embedded.
// That process serves the client API and the management API, so a caller that
// needs either one asks this function instead of naming a component.
func GatewayComponent(e Effective) string {
	if e.GatewayMode() == v1.ComponentModeEmbedded {
		return ComponentZeebe
	}

	return ComponentGateway
}
