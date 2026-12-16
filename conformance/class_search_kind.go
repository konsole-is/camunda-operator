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
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The class check types of the search kind.
type (
	searchClassSuite = serverClassSuite[SearchClassConfig, *v1.SearchServer, *v1.SearchServerClass, *v1.SearchConfig]
	searchClassCheck = serverClassCheck[SearchClassConfig, *v1.SearchServer, *v1.SearchServerClass, *v1.SearchConfig]
)

// searchKind is the kind adapter of a SearchServerClass, its SearchServers,
// and their SearchConfigs.
type searchKind struct{}

var _ serverClassKind[*v1.SearchServer, *v1.SearchServerClass, *v1.SearchConfig] = searchKind{}

func (searchKind) newServer() *v1.SearchServer { return &v1.SearchServer{} }

func (searchKind) newClass() *v1.SearchServerClass { return &v1.SearchServerClass{} }

func (searchKind) newContract() *v1.SearchConfig { return &v1.SearchConfig{} }

func (searchKind) listContracts(ctx context.Context, c client.Client, namespace string) ([]*v1.SearchConfig, error) {
	var list v1.SearchConfigList
	if err := c.List(ctx, &list, client.InNamespace(namespace)); err != nil {
		return nil, err
	}

	contracts := make([]*v1.SearchConfig, 0, len(list.Items))
	for i := range list.Items {
		contracts = append(contracts, &list.Items[i])
	}

	return contracts, nil
}

func (searchKind) serverFacts(server *v1.SearchServer) serverFacts {
	return serverFacts{
		ObservedGeneration: server.Status.ObservedGeneration,
		Version:            server.Status.Version,
		IgnoredFields:      server.Status.IgnoredFields,
		Spec:               server.Spec,
		Contract:           server.Spec.SearchConfig,
		StatusEmpty:        equality.Semantic.DeepEqual(server.Status, v1.SearchServerStatus{}),
	}
}

func (searchKind) classFacts(class *v1.SearchServerClass) classFacts {
	return classFacts{
		ObservedGeneration: class.Status.ObservedGeneration,
		ParametersRef:      class.Spec.ParametersRef,
		StatusEmpty:        equality.Semantic.DeepEqual(class.Status, v1.SearchServerClassStatus{}),
	}
}

func (searchKind) setContractName(server *v1.SearchServer, name string) {
	server.Spec.SearchConfig = name
}

func (searchKind) setSuspend(server *v1.SearchServer, suspend bool) {
	server.Spec.Suspend = suspend
}

func (searchKind) copyClass(class *v1.SearchServerClass, meta metav1.ObjectMeta) *v1.SearchServerClass {
	return &v1.SearchServerClass{ObjectMeta: meta, Spec: *class.Spec.DeepCopy()}
}

func (searchKind) unservedClass(meta metav1.ObjectMeta) *v1.SearchServerClass {
	return &v1.SearchServerClass{ObjectMeta: meta, Spec: v1.SearchServerClassSpec{Controller: unservedController}}
}

func (searchKind) contractReachable(contract *v1.SearchConfig) error {
	return searchReachable(contract)
}

func (searchKind) contractField() string { return "spec.searchConfig" }
