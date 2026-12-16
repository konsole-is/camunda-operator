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

package conformance

import (
	"context"

	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The class check types of the database kind.
type (
	classSuite   = serverClassSuite[ClassConfig, *v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig]
	classCheck   = serverClassCheck[ClassConfig, *v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig]
	classObjects = serverClassObjects[*v1.DatabaseServer, *v1.DatabaseServerClass]
)

// databaseKind is the kind adapter of a DatabaseServerClass, its
// DatabaseServers, and their DatabaseServerConfigs.
type databaseKind struct{}

var _ serverClassKind[*v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig] = databaseKind{}

func (databaseKind) newServer() *v1.DatabaseServer { return &v1.DatabaseServer{} }

func (databaseKind) newClass() *v1.DatabaseServerClass { return &v1.DatabaseServerClass{} }

func (databaseKind) newContract() *v1.DatabaseServerConfig { return &v1.DatabaseServerConfig{} }

func (databaseKind) listContracts(
	ctx context.Context,
	c client.Client,
	namespace string,
) ([]*v1.DatabaseServerConfig, error) {
	var list v1.DatabaseServerConfigList
	if err := c.List(ctx, &list, client.InNamespace(namespace)); err != nil {
		return nil, err
	}

	contracts := make([]*v1.DatabaseServerConfig, 0, len(list.Items))
	for i := range list.Items {
		contracts = append(contracts, &list.Items[i])
	}

	return contracts, nil
}

func (databaseKind) serverFacts(server *v1.DatabaseServer) serverFacts {
	return serverFacts{
		ObservedGeneration: server.Status.ObservedGeneration,
		Version:            server.Status.Version,
		IgnoredFields:      server.Status.IgnoredFields,
		Spec:               server.Spec,
		Contract:           server.Spec.DatabaseServerConfig,
		StatusEmpty:        equality.Semantic.DeepEqual(server.Status, v1.DatabaseServerStatus{}),
	}
}

func (databaseKind) classFacts(class *v1.DatabaseServerClass) classFacts {
	return classFacts{
		ObservedGeneration: class.Status.ObservedGeneration,
		ParametersRef:      class.Spec.ParametersRef,
		StatusEmpty:        equality.Semantic.DeepEqual(class.Status, v1.DatabaseServerClassStatus{}),
	}
}

func (databaseKind) setContractName(server *v1.DatabaseServer, name string) {
	server.Spec.DatabaseServerConfig = name
}

func (databaseKind) setSuspend(server *v1.DatabaseServer, suspend bool) {
	server.Spec.Suspend = suspend
}

func (databaseKind) copyClass(class *v1.DatabaseServerClass, meta metav1.ObjectMeta) *v1.DatabaseServerClass {
	return &v1.DatabaseServerClass{ObjectMeta: meta, Spec: *class.Spec.DeepCopy()}
}

func (databaseKind) unservedClass(meta metav1.ObjectMeta) *v1.DatabaseServerClass {
	return &v1.DatabaseServerClass{ObjectMeta: meta, Spec: v1.DatabaseServerClassSpec{Controller: unservedController}}
}

func (databaseKind) contractReachable(contract *v1.DatabaseServerConfig) error {
	return reachable(contract, "")
}

func (databaseKind) contractField() string { return "spec.databaseServerConfig" }

func newClassSuite(cfg ClassConfig, restConfig *rest.Config, c client.Client) *classSuite {
	return newServerClassSuite[ClassConfig, *v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig](
		cfg,
		restConfig,
		c,
	)
}

//nolint:unparam // only the tests call it, each with the same run ID
func newClassObjects(class *v1.DatabaseServerClass, cfg ClassConfig, run string) *classObjects {
	return newServerClassObjects(cfg.kind(), class, cfg, run)
}

// contractNamesOf returns each contract name of the DatabaseServers of
// servers, before and after CLASS-CONTRACT-RENAME.
func contractNamesOf(servers []client.Object) []string {
	return contractNames(servers, func(server *v1.DatabaseServer) string {
		return databaseKind{}.serverFacts(server).Contract
	})
}

// serverStatusProblems lists what the status of server lacks for version, as
// statusProblems does.
func serverStatusProblems(server *v1.DatabaseServer, version string) []string {
	return statusProblems(server, databaseKind{}.serverFacts(server), version)
}
