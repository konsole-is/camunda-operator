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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestSetPathsNamesEachSetFieldAndTheObjectsThatHoldIt(t *testing.T) {
	spec := v1.DatabaseServerSpec{
		Size: &v1.ServerSize{Resources: &v1.ServerResources{
			Requests: &v1.CPUAndMemory{CPU: new(resource.MustParse("1"))},
		}},
		Storage: &v1.ServerStorage{Size: new(resource.MustParse("1Gi"))},
		PITR:    &v1.DatabaseServerPITR{RetentionDays: 1},
	}

	got := setPaths(spec)

	assert.Subset(t, got, []string{"size.resources", "storage", "storage.size", "pitr", "pitr.retentionDays"})
	assert.NotContains(t, got, "identity")
	assert.NotContains(t, got, "size.instanceClass")
}

// managedClass returns a class of the controller example.com/managed-postgres
// with one size offer, and with settings when withSettings is true.
func managedClass(withSettings bool) *v1.DatabaseServerClass {
	class := &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "managed-postgres"},
		Spec: v1.DatabaseServerClassSpec{
			Controller: "example.com/managed-postgres",
			Sizes: []v1.ServerSizeOffer{{
				Name: "small",
				Size: v1.ServerSize{InstanceClass: "db.t4g.medium"},
			}},
		},
	}
	if withSettings {
		class.Spec.ParametersRef = &v1.ClassParametersRef{
			Group: "example.com",
			Kind:  "ManagedPostgresSettings",
			Name:  "production",
		}
	}

	return class
}

func TestNewClassObjectsGivesTheCopyClassTheControllerAndSizesAndMissingSettings(t *testing.T) {
	class := managedClass(true)

	o := newClassObjects(class, validClassConfig(), "x7k2p")

	assert.Equal(t, "conformance-x7k2p-copy", o.copy.Name)
	assert.Equal(t, class.Spec.Controller, o.copy.Spec.Controller)
	assert.Equal(t, class.Spec.Sizes, o.copy.Spec.Sizes)
	require.NotNil(t, o.copy.Spec.ParametersRef)
	assert.Equal(t, "production-missing-x7k2p", o.copy.Spec.ParametersRef.Name)
	assert.Equal(t, "production", class.Spec.ParametersRef.Name, "the class under test keeps its settings")
}

func TestNewClassObjectsLabelsEachObjectWithTheRun(t *testing.T) {
	o := newClassObjects(managedClass(true), validClassConfig(), "x7k2p")

	for _, obj := range o.all() {
		assert.Equal(t, "x7k2p", obj.GetLabels()[labelClassRun], "object %s", obj.GetName())
	}
}

func TestNewClassObjectsGivesTheServersTheirClassesAndContracts(t *testing.T) {
	cfg := validClassConfig()

	o := newClassObjects(managedClass(true), cfg, "x7k2p")

	for _, tt := range []struct {
		server *v1.DatabaseServer
		name   string
		class  string
	}{
		{o.server, "conformance-x7k2p", "managed-postgres"},
		{o.settingsServer, "conformance-x7k2p-settings", "conformance-x7k2p-copy"},
		{o.sizeServer, "conformance-x7k2p-size", "managed-postgres"},
		{o.unservedServer, "conformance-x7k2p-unserved", "conformance-x7k2p-unserved"},
		{o.orphanServer, "conformance-x7k2p-orphan", "conformance-x7k2p-missing"},
	} {
		assert.Equal(t, tt.name, tt.server.Name)
		assert.Equal(t, cfg.Namespace, tt.server.Namespace, "server %s", tt.name)
		assert.Equal(t, tt.class, tt.server.Spec.Class, "server %s", tt.name)
		assert.Equal(t, tt.name, tt.server.Spec.DatabaseServerConfig, "server %s", tt.name)
	}
	assert.Equal(t, unservedController, o.unserved.Spec.Controller)
	assert.Empty(t, cfg.Server.Class, "the template stays as it was")
}

func TestNewClassObjectsGivesTheSizeServerOnlyTheOtherSizeForm(t *testing.T) {
	o := newClassObjects(managedClass(true), validClassConfig(), "x7k2p")

	require.NotNil(t, o.sizeServer.Spec.Size)
	assert.Nil(t, o.sizeServer.Spec.Size.Resources)
	assert.NotEmpty(t, o.sizeServer.Spec.Size.InstanceClass)
	assert.Equal(t, o.server.Spec.Size, validClassConfig().Server.Size, "the template server keeps its size")
}

func TestNewClassObjectsGivesTheSettingsServerTheTemplateWhenTheClassHasSettings(t *testing.T) {
	o := newClassObjects(managedClass(true), validClassConfig(), "x7k2p")

	assert.Equal(t, validClassConfig().Server.Size, o.settingsServer.Spec.Size)
}

func TestNewClassObjectsGivesTheSettingsServerTheSizeServerShapeWhenTheClassHasNoSettings(t *testing.T) {
	o := newClassObjects(managedClass(false), validClassConfig(), "x7k2p")

	assert.Nil(t, o.copy.Spec.ParametersRef)
	assert.Equal(t, o.sizeServer.Spec.Size, o.settingsServer.Spec.Size)
}

func TestNewClassObjectsCreatesNoSizeServerForAClassThatReadsEitherForm(t *testing.T) {
	cfg := validClassConfig()
	cfg.SizeForm = ""

	o := newClassObjects(managedClass(false), cfg, "x7k2p")

	assert.Nil(t, o.sizeServer)
	assert.Len(t, o.all(), 6, "two classes and four servers")
	assert.Equal(t, cfg.Server.Size, o.settingsServer.Spec.Size, "the copy server is a full server")
}

func TestServerStatusProblemsReportsEachMissingField(t *testing.T) {
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Generation: 2},
		Spec:       v1.DatabaseServerSpec{Version: "17", Size: &v1.ServerSize{InstanceClass: "db.t4g.medium"}},
		Status: v1.DatabaseServerStatus{
			ObservedGeneration: 1,
			Version:            "16",
			IgnoredFields:      []string{"identity"},
			Conditions: []metav1.Condition{{
				Type:               v1.ConditionReady,
				Status:             metav1.ConditionTrue,
				Reason:             v1.ReasonHealthy,
				ObservedGeneration: 1,
			}},
		},
	}

	got := serverStatusProblems(server, "17")

	want := []string{
		"the Ready condition has observedGeneration 1, and the server has generation 2",
		"status.observedGeneration is 1, and the server has generation 2",
		`status.version is "16", and spec.version is "17"`,
		`status.initialVersion is "", and the server started with spec.version "17"`,
		`status.ignoredFields holds "identity", which the spec does not set`,
	}
	assert.Equal(t, want, got)
}

func TestServerStatusProblemsAcceptsAServedServer(t *testing.T) {
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Generation: 2},
		Spec:       v1.DatabaseServerSpec{Version: "17", Size: &v1.ServerSize{InstanceClass: "db.t4g.medium"}},
		Status: v1.DatabaseServerStatus{
			ObservedGeneration:     2,
			InitialVersion:         "17",
			InitialVersionExplicit: true,
			Version:                "17",
			IgnoredFields:          []string{"size.instanceClass"},
			Conditions: []metav1.Condition{{
				Type:               v1.ConditionReady,
				Status:             metav1.ConditionTrue,
				Reason:             v1.ReasonHealthy,
				ObservedGeneration: 2,
			}},
		},
	}

	assert.Empty(t, serverStatusProblems(server, "17"))
	server.Spec.Version = "017"
	assert.Empty(t, serverStatusProblems(server, server.Spec.Version))

	server.Spec.Version = "17"
	server.Status.InitialVersionExplicit = false
	assert.Equal(
		t, []string{
			"status.initialVersionExplicit is false for an explicit spec.version",
		}, serverStatusProblems(server, "17"),
	)
}

func TestMissingNameStaysAValidSettingsNameForAReferenceOfTheLongestName(t *testing.T) {
	name := strings.Repeat("a", 120) + "." + strings.Repeat("b", 132)
	require.Len(t, name, maxSettingsName)

	got := missingName(name, "x7k2p")

	assert.LessOrEqual(t, len(got), maxSettingsName)
	assert.True(t, strings.HasSuffix(got, "-missing-x7k2p"), got)
	assert.NotEqual(t, name, got)
	assert.Empty(t, validation.IsDNS1123Subdomain(got))
}

func TestMissingNameDropsADotOrADashBeforeTheSuffix(t *testing.T) {
	name := strings.Repeat("a", 238) + "." + strings.Repeat("b", 14)

	got := missingName(name, "x7k2p")

	assert.Equal(t, strings.Repeat("a", 238)+"-missing-x7k2p", got)
	assert.Empty(t, validation.IsDNS1123Subdomain(got))
}

func TestMissingNameKeepsAShortName(t *testing.T) {
	assert.Equal(t, "production-missing-x7k2p", missingName("production", "x7k2p"))
}
