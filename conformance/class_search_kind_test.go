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
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// validSearchClassConfig returns a config of a search class run that
// validate accepts.
func validSearchClassConfig() SearchClassConfig {
	return SearchClassConfig{
		Class:     "managed-search",
		Namespace: "conformance-managed-search",
		Server: v1.SearchServerSpec{
			Engine:  v1.SearchEngineElasticsearch,
			Version: "9.2.4",
			Size: &v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{CPU: new(resource.MustParse("100m"))},
			}},
			Storage:       &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
			BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: "conformance-bucket"},
		},
		SizeForm: SizeFormResources,
	}
}

// managedSearchClass returns the SearchServerClass of validSearchClassConfig,
// with settings when withSettings is true.
func managedSearchClass(withSettings bool) *v1.SearchServerClass {
	class := &v1.SearchServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "managed-search"},
		Spec:       v1.SearchServerClassSpec{Controller: "example.com/managed-search"},
	}
	if withSettings {
		class.Spec.ParametersRef = &v1.ClassParametersRef{
			Group: "example.com",
			Kind:  "ManagedSearchSettings",
			Name:  "production",
		}
	}

	return class
}

func TestSearchKindNamesItsKindsAndTheContractField(t *testing.T) {
	kind := searchKind{}

	assert.Equal(t, "SearchServer", kind.newServer().GetKind())
	assert.Equal(t, "SearchServerClass", kind.newClass().GetKind())
	assert.Equal(t, "SearchConfig", kind.newContract().GetKind())
	assert.Equal(t, "spec.searchConfig", kind.contractField())
}

func TestSearchKindReadsTheFactsOfAServer(t *testing.T) {
	server := &v1.SearchServer{
		Spec: v1.SearchServerSpec{Version: "9.2.4", SearchConfig: "c"},
		Status: v1.SearchServerStatus{
			ObservedGeneration: 2,
			Version:            "9.2.4",
			IgnoredFields:      []string{"size.instanceClass"},
		},
	}

	got := searchKind{}.serverFacts(server)

	want := serverFacts{
		ObservedGeneration: 2,
		Version:            "9.2.4",
		IgnoredFields:      []string{"size.instanceClass"},
		Spec:               server.Spec,
		Contract:           "c",
		StatusEmpty:        false,
	}
	assert.Equal(t, want, got)
	assert.True(t, searchKind{}.serverFacts(&v1.SearchServer{}).StatusEmpty)
}

func TestSearchKindReadsTheFactsOfAClass(t *testing.T) {
	class := managedSearchClass(true)
	class.Status.ObservedGeneration = 4

	got := searchKind{}.classFacts(class)

	assert.Equal(t, int64(4), got.ObservedGeneration)
	assert.Same(t, class.Spec.ParametersRef, got.ParametersRef)
	assert.False(t, got.StatusEmpty)
	assert.True(t, searchKind{}.classFacts(managedSearchClass(false)).StatusEmpty)
	assert.Nil(t, searchKind{}.classFacts(managedSearchClass(false)).ParametersRef)
}

func TestSearchKindSetsTheContractNameAndSuspend(t *testing.T) {
	server := &v1.SearchServer{}

	searchKind{}.setContractName(server, "x")
	searchKind{}.setSuspend(server, true)

	assert.Equal(t, "x", server.Spec.SearchConfig)
	assert.True(t, server.Spec.Suspend)
}

func TestSearchKindCopiesAClassAndBuildsTheUnservedClass(t *testing.T) {
	class := managedSearchClass(true)
	meta := metav1.ObjectMeta{Name: "conformance-x7k2p-copy", Labels: map[string]string{labelClassRun: "x7k2p"}}

	copied := searchKind{}.copyClass(class, meta)
	copied.Spec.ParametersRef.Name = "changed"

	assert.Equal(t, meta, copied.ObjectMeta)
	assert.Equal(t, class.Spec.Controller, copied.Spec.Controller)
	assert.Equal(t, "production", class.Spec.ParametersRef.Name, "the class keeps its settings")

	unserved := searchKind{}.unservedClass(meta)
	assert.Equal(t, meta, unserved.ObjectMeta)
	assert.Equal(t, unservedController, unserved.Spec.Controller)
}

func TestNewSearchClassObjectsGivesTheServersTheirClassesAndContracts(t *testing.T) {
	o := newServerClassObjects(searchKind{}, managedSearchClass(true), validSearchClassConfig(), "x7k2p")

	assert.Equal(t, "conformance-x7k2p", o.server.Spec.SearchConfig)
	assert.Equal(t, "managed-search", o.server.Spec.Class)
	assert.Equal(t, "conformance-x7k2p-copy", o.settingsServer.Spec.Class)
	for _, obj := range o.all() {
		assert.Equal(t, "x7k2p", obj.GetLabels()[labelClassRun], "%s", describe(obj))
	}
}
