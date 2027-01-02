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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

type classObjects = serverClassObjects[*v1.DatabaseServer, *v1.DatabaseServerClass]

func newClassSuite(cfg ClassConfig, restConfig *rest.Config, c client.Client) *classSuite {
	return newServerClassSuite[ClassConfig, *v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig](
		cfg,
		restConfig,
		c,
	)
}

//nolint:unparam // every test passes the same run ID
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

func TestDescribeNamesTheKindOfEachObject(t *testing.T) {
	inNamespace := metav1.ObjectMeta{Namespace: "ns", Name: "a"}
	tests := []struct {
		obj  client.Object
		want string
	}{
		{&v1.DatabaseServer{ObjectMeta: inNamespace}, "the DatabaseServer ns/a"},
		{&v1.DatabaseServerClass{ObjectMeta: metav1.ObjectMeta{Name: "a"}}, "the DatabaseServerClass a"},
		{&v1.DatabaseServerConfig{ObjectMeta: inNamespace}, "the DatabaseServerConfig ns/a"},
		{&corev1.Secret{ObjectMeta: inNamespace}, "the Secret ns/a"},
		{&corev1.ConfigMap{ObjectMeta: inNamespace}, "the object ns/a"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, describe(tt.obj))
	}
}

func TestDatabaseKindNamesItsKindsAndTheContractField(t *testing.T) {
	kind := databaseKind{}

	assert.Equal(t, "DatabaseServer", kind.newServer().GetKind())
	assert.Equal(t, "DatabaseServerClass", kind.newClass().GetKind())
	assert.Equal(t, "DatabaseServerConfig", kind.newContract().GetKind())
	assert.Equal(t, "spec.databaseServerConfig", kind.contractField())
}

func TestDatabaseKindReadsTheFactsOfAServer(t *testing.T) {
	server := &v1.DatabaseServer{
		Spec: v1.DatabaseServerSpec{Version: "17", DatabaseServerConfig: "c"},
		Status: v1.DatabaseServerStatus{
			ObservedGeneration: 2,
			Version:            "17",
			IgnoredFields:      []string{"identity"},
		},
	}

	got := databaseKind{}.serverFacts(server)

	want := serverFacts{
		InitialVersion:     new(""),
		ObservedGeneration: 2,
		Version:            "17",
		IgnoredFields:      []string{"identity"},
		Spec:               server.Spec,
		Contract:           "c",
		StatusEmpty:        false,
	}
	assert.Equal(t, want, got)
	assert.True(t, databaseKind{}.serverFacts(&v1.DatabaseServer{}).StatusEmpty)
}

func TestDatabaseKindReadsTheFactsOfAClass(t *testing.T) {
	class := managedClass(true)
	class.Status.ObservedGeneration = 4

	got := databaseKind{}.classFacts(class)

	assert.Equal(t, int64(4), got.ObservedGeneration)
	assert.Same(t, class.Spec.ParametersRef, got.ParametersRef)
	assert.False(t, got.StatusEmpty)
	assert.True(t, databaseKind{}.classFacts(managedClass(false)).StatusEmpty)
	assert.Nil(t, databaseKind{}.classFacts(managedClass(false)).ParametersRef)
}

func TestDatabaseKindSetsTheContractNameAndSuspend(t *testing.T) {
	server := &v1.DatabaseServer{}

	databaseKind{}.setContractName(server, "x")
	databaseKind{}.setSuspend(server, true)

	assert.Equal(t, "x", server.Spec.DatabaseServerConfig)
	assert.True(t, server.Spec.Suspend)
}

func TestDatabaseKindCopiesAClassAndBuildsTheUnservedClass(t *testing.T) {
	class := managedClass(true)
	meta := metav1.ObjectMeta{Name: "conformance-x7k2p-copy", Labels: map[string]string{labelClassRun: "x7k2p"}}

	copied := databaseKind{}.copyClass(class, meta)
	copied.Spec.ParametersRef.Name = "changed"

	assert.Equal(t, meta, copied.ObjectMeta)
	assert.Equal(t, class.Spec.Controller, copied.Spec.Controller)
	assert.Equal(t, class.Spec.Sizes, copied.Spec.Sizes)
	assert.Equal(t, "production", class.Spec.ParametersRef.Name, "the class keeps its settings")

	unserved := databaseKind{}.unservedClass(meta)
	assert.Equal(t, meta, unserved.ObjectMeta)
	assert.Equal(t, unservedController, unserved.Spec.Controller)
}

func TestClassConfigTemplateServerSetsTheClassTheContractAndTheSize(t *testing.T) {
	cfg := validClassConfig()
	meta := metav1.ObjectMeta{Namespace: cfg.Namespace, Name: "conformance-x7k2p"}
	size := &v1.ServerSize{InstanceClass: "db.t4g.medium"}

	got := cfg.templateServer(meta, "k", "c", size)

	assert.Equal(t, meta, got.ObjectMeta)
	assert.Equal(t, "k", got.Spec.Class)
	assert.Equal(t, "c", got.Spec.DatabaseServerConfig)
	assert.Equal(t, size, got.Spec.Size)
	assert.Equal(t, cfg.Server.Version, got.Spec.Version)
	assert.Equal(t, cfg.Server.PITR, got.Spec.PITR)
	assert.Equal(t, cfg.Server.BackupStorage, got.Spec.BackupStorage)
	assert.Equal(t, validClassConfig(), cfg, "the template stays as it was")
}

func TestNewClassObjectsGivesEachServerASizeOfItsOwn(t *testing.T) {
	cfg := validClassConfig()
	cfg.SizeForm = SizeFormInstanceClass
	cfg.Server.Size.InstanceClass = "db.t4g.medium"

	o := newClassObjects(managedClass(false), cfg, "x7k2p")

	servers := []*v1.DatabaseServer{o.server, o.settingsServer, o.sizeServer, o.unservedServer, o.orphanServer}
	for i, server := range servers {
		size := server.Spec.Size
		require.NotNil(t, size, "server %s", server.Name)
		require.NotNil(t, size.Resources, "server %s", server.Name)
		assert.NotSame(t, cfg.Server.Size, size, "server %s", server.Name)
		assert.NotSame(t, cfg.Server.Size.Resources, size.Resources, "server %s", server.Name)
		for _, other := range servers[i+1:] {
			assert.NotSame(t, size, other.Spec.Size, "servers %s and %s", server.Name, other.Name)
			assert.NotSame(t, size.Resources, other.Spec.Size.Resources, "servers %s and %s", server.Name, other.Name)
		}
	}
}

func TestClassConfigSettingsHoldTheSharedFields(t *testing.T) {
	cfg := validClassConfig()
	cfg.Skip = []Skip{{ID: ClassRecovery, Reason: "the class keeps no backups"}}
	cfg.Timeouts.Quiet = time.Second
	cfg.RESTConfig = &rest.Config{Host: "https://cluster.example"}

	want := runSettings{
		Class:         cfg.Class,
		Namespace:     cfg.Namespace,
		Version:       cfg.Server.Version,
		SizeForm:      cfg.SizeForm,
		Size:          cfg.Server.Size,
		BackupStorage: cfg.Server.BackupStorage,
		Timeouts:      cfg.Timeouts,
		Skip:          cfg.Skip,
		RESTConfig:    cfg.RESTConfig,
	}
	assert.Equal(t, want, cfg.settings())
}

func TestClassConfigWithTimeoutDefaultsFillsTheTimeouts(t *testing.T) {
	cfg := validClassConfig()
	cfg.Timeouts.Ready = time.Minute

	got := cfg.withTimeoutDefaults()

	assert.Equal(t, cfg.Timeouts.withDefaults(), got.Timeouts)
	assert.Equal(t, time.Duration(0), cfg.Timeouts.Status, "the config stays as it was")
}

func TestClassConfigKindIsTheDatabaseKind(t *testing.T) {
	assert.Equal(t, databaseKind{}, validClassConfig().kind())
}
