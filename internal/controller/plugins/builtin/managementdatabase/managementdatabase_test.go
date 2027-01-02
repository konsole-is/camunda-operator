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

package managementdatabase

import (
	"fmt"
	"strings"
	"testing"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/plugins/builtin/adapter"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

func TestManagementDatabasesParseDeduplicatesAndOrders(t *testing.T) {
	request := planeRequest(`["webModeler","identity","identity"]`)

	assert.Equal(
		t, []adapter.ContractRef{
			{
				Output: "identityDatabaseConfig",
				Kind:   adapter.KindDatabaseConfig,
				Name:   "ops-identity",
			},
			{
				Output: "webModelerDatabaseConfig",
				Kind:   adapter.KindDatabaseConfig,
				Name:   "ops-web-modeler",
			},
		}, Handler{}.Contracts(request),
	)
}

func TestManagementDatabasesReadTheListedDatabaseConfigs(t *testing.T) {
	s := buildFor(t, planeRequest(`["keycloak","identity"]`))

	require.NotNil(t, s.Backing)
	for name, want := range map[string]bool{"ops-keycloak": true, "ops-identity": true, "ops-web-modeler": false} {
		_, ok := s.Outputs.Resource("core.camunda.io/v1/DatabaseConfig/my-cluster-ns/" + name)
		assert.Equal(t, want, ok, name)
	}
}

func TestManagementDatabasesPublishOnlyTheListedOutputs(t *testing.T) {
	request := planeRequest(`["keycloak","identity"]`)
	s := buildFor(t, request)

	reconcileOutputs(t, s, request, fakeReader(t, databaseConfig("ops-keycloak"), databaseConfig("ops-identity")))

	assert.Equal(t, metav1.ConditionTrue, s.Outputs.GetCondition(request).Status)
	assert.Equal(
		t, map[string]string{
			"keycloakDatabaseConfig": "ops-keycloak",
			"identityDatabaseConfig": "ops-identity",
		}, s.Report().Outputs,
	)
}

func TestManagementDatabasesWaitForAMissingDatabaseConfig(t *testing.T) {
	request := planeRequest(`["keycloak","identity"]`)
	s := buildFor(t, request)

	reconcileOutputs(t, s, request, fakeReader(t, databaseConfig("ops-keycloak")))

	cond := s.Outputs.GetCondition(request)
	assert.Equal(t, metav1.ConditionFalse, cond.Status)
	assert.Equal(t, string(component.GuardBlocked), cond.Reason)
}

func TestManagementDatabasesWithoutDatabasesWritesTheServerOnly(t *testing.T) {
	for name, parameters := range map[string]string{
		"empty list":   `{"class":"cloudnative-pg","releaseRef":"plane","storageSize":"20Gi","databases":[]}`,
		"no databases": `{"class":"cloudnative-pg","releaseRef":"plane","storageSize":"20Gi"}`,
	} {
		t.Run(name, func(t *testing.T) {
			request := planeRequest(`[]`)
			request.Spec.Parameters.Raw = []byte(parameters)
			s := buildFor(t, request)

			reconcileOutputs(t, s, request, fakeReader(t))

			assert.Empty(t, Handler{}.Contracts(request))
			assert.Equal(t, metav1.ConditionTrue, s.Outputs.GetCondition(request).Status)
			assert.Empty(t, s.Report().Outputs)
			assert.Equal(
				t, []pluginsv1alpha1.ResourceRef{
					{Kind: adapter.KindDatabaseServer, Name: "ops-db", OnOrphan: pluginsv1alpha1.OnOrphanKept},
				}, s.Report().Resources,
			)
		})
	}
}

func TestManagementDatabasesReportTheServerAndTheDatabases(t *testing.T) {
	s := buildFor(t, planeRequest(`["identity"]`))

	rep := s.Report()

	assert.Equal(
		t, []pluginsv1alpha1.ResourceRef{
			{Kind: adapter.KindDatabaseServer, Name: "ops-db", OnOrphan: pluginsv1alpha1.OnOrphanKept},
			{Kind: adapter.KindDatabase, Name: "ops-identity", OnOrphan: pluginsv1alpha1.OnOrphanKept},
		}, rep.Resources,
	)
	require.NotNil(t, rep.PodSelector)
	assert.Equal(t, map[string]string{"camunda.io/database-server": "ops-db"}, rep.PodSelector.MatchLabels)
	assert.Equal(
		t, []pluginsv1alpha1.SummaryItem{
			{Label: adapter.KindDatabaseServer, Value: "ops-db, waiting", Severity: pluginsv1alpha1.SeverityWarning},
			{Label: adapter.KindDatabase, Value: "ops-identity, waiting", Severity: pluginsv1alpha1.SeverityWarning},
		}, rep.Summary,
	)
}

func TestManagementDatabasesReportTheVersionOfAReadyServer(t *testing.T) {
	request := planeRequest(`[]`)
	request.UID = requestUID
	s := buildFor(t, request)
	server := &v1.DatabaseServer{ObjectMeta: metav1.ObjectMeta{Name: "ops-db", Namespace: "my-cluster-ns"}}
	server.Status.Version = "17"
	server.Status.Conditions = []metav1.Condition{
		{Type: v1.ConditionReady, Status: metav1.ConditionTrue, Reason: v1.ReasonHealthy},
	}
	c := fakeReader(t, request, server)

	require.NoError(t, s.Backing.Reconcile(t.Context(), component.ReconcileContext{
		Client: c, APIReader: c, Scheme: c.Scheme(), Owner: request, EventRecorder: events.NewFakeRecorder(100),
	}))

	assert.Equal(
		t, pluginsv1alpha1.SummaryItem{
			Label:    adapter.KindDatabaseServer,
			Value:    "ops-db, PostgreSQL 17, Ready",
			Severity: pluginsv1alpha1.SeverityInfo,
		}, s.Report().Summary[0],
	)
}

func TestManagementDatabasesReportTheServer(t *testing.T) {
	ready := func(generation int64) []metav1.Condition {
		return []metav1.Condition{{
			Type: v1.ConditionReady, Status: metav1.ConditionTrue, Reason: v1.ReasonHealthy,
			ObservedGeneration: generation,
		}}
	}
	tests := map[string]struct {
		status v1.DatabaseServerStatus
		want   pluginsv1alpha1.SummaryItem
	}{
		"Ready at the current generation": {
			v1.DatabaseServerStatus{ObservedGeneration: 2, Version: "17", Conditions: ready(2)},
			pluginsv1alpha1.SummaryItem{
				Label:    adapter.KindDatabaseServer,
				Value:    "ops-db, PostgreSQL 17, Ready",
				Severity: pluginsv1alpha1.SeverityInfo,
			},
		},
		"Ready from an older generation": {
			v1.DatabaseServerStatus{ObservedGeneration: 2, Version: "17", Conditions: ready(1)},
			pluginsv1alpha1.SummaryItem{
				Label: adapter.KindDatabaseServer, Value: "ops-db, updating", Severity: pluginsv1alpha1.SeverityWarning,
			},
		},
		"status from an older generation": {
			v1.DatabaseServerStatus{ObservedGeneration: 1, Version: "17", Conditions: ready(2)},
			pluginsv1alpha1.SummaryItem{
				Label: adapter.KindDatabaseServer, Value: "ops-db, updating", Severity: pluginsv1alpha1.SeverityWarning,
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cell := concepts.NewData[v1.DatabaseServer]("server")
			cell.Set(v1.DatabaseServer{
				ObjectMeta: metav1.ObjectMeta{Name: "ops-db", Generation: 2},
				Status:     tt.status,
			})

			assert.Equal(t, tt.want, adapter.DatabaseServerItem("ops-db", cell))
		})
	}
}

func TestManagementDatabasesWarnAboutTheOwnedDatabaseOfARemovedComponent(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.UID = requestUID
	owned := liveDatabases(liveDatabase("ops-web-modeler", request.UID))

	s, err := Handler{}.Build(request, owned)
	require.NoError(t, err)

	assert.Contains(t, s.Report().Summary, removedItem, "the status of the request does not matter")
}

func TestManagementDatabasesDoNotWarnWithoutAnOwnedDatabase(t *testing.T) {
	tests := map[string]struct {
		databases string
		live      adapter.LiveObjects
	}{
		"the Database is gone": {`["identity"]`, liveDatabases()},
		"the Database has another owner": {
			`["identity"]`, liveDatabases(liveDatabase("ops-web-modeler", "other-uid")),
		},
		"the component is listed": {
			`["identity","webModeler"]`, liveDatabases(liveDatabase("ops-web-modeler", requestUID)),
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			request := planeRequest(tt.databases)
			request.UID = requestUID
			request.Status.Summary = []pluginsv1alpha1.SummaryItem{removedItem}

			s, err := Handler{}.Build(request, tt.live)
			require.NoError(t, err)

			assert.NotContains(t, s.Report().Summary, removedItem)
		})
	}
}

func TestManagementDatabasesTakeTheStorageClassInput(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.Spec.Inputs = map[string]string{pluginstartup.OutputStorageClassName: "encrypted"}

	server := previewServer(t, buildFor(t, request))

	require.NotNil(t, server.Spec.Storage.ClassName)
	assert.Equal(t, "encrypted", *server.Spec.Storage.ClassName)
}

// TestManagementArchive preserves the existing server and volumes when a
// claim adds an archive to a running plane.
func TestManagementArchive(t *testing.T) {
	request := planeRequest(`["identity"]`)
	live := liveServer("cloudnative-pg", "encrypted", "50Gi")
	before, err := Handler{}.Build(request, live)
	require.NoError(t, err)
	want := previewServer(t, before)
	require.Nil(t, want.Spec.BackupStorage)
	require.Nil(t, want.Spec.PITR)

	request.Spec.Parameters.Raw = []byte(
		`{"class":"cloudnative-pg","releaseRef":"plane","storageSize":"20Gi","databases":["identity"],` +
			`"objectStorageRef":"plane-backups","retentionDays":7}`,
	)
	after, err := Handler{}.Build(request, live)
	require.NoError(t, err)
	want.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: "plane-backups"}
	want.Spec.PITR = &v1.DatabaseServerPITR{RetentionDays: 7}
	assert.Equal(t, want, previewServer(t, after))
	assert.Equal(t, before.Report().Resources, after.Report().Resources)
}

// TestManagementArchiveRejectsPartialSettings also covers attempts to
// select a bucket through the claim-editable overrides.
func TestManagementArchiveRejectsPartialSettings(t *testing.T) {
	for name, fields := range map[string]string{
		"no bucket":       `"retentionDays":7`,
		"no retention":    `"objectStorageRef":"archive"`,
		"empty bucket":    `"objectStorageRef":"","retentionDays":7`,
		"zero retention":  `"objectStorageRef":"archive","retentionDays":0`,
		"bucket override": `"overrides":{"objectStorageRef":"other","retentionDays":7}`,
	} {
		t.Run(name, func(t *testing.T) {
			request := planeRequest(`["identity"]`)
			request.Spec.Parameters.Raw = []byte(`{"class":"pg","releaseRef":"plane",` + fields + `}`)
			_, err := Handler{}.Build(request, nil)
			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
			assert.Nil(t, Handler{}.Contracts(request))
		})
	}
}

func TestManagementDatabasesRequireRelease(t *testing.T) {
	for _, raw := range []string{`{"class":"pg"}`, `{"class":"pg","version":"17","releaseRef":"plane"}`} {
		_, err := decodeManagementParameters(&apiextensionsv1.JSON{Raw: []byte(raw)})
		require.Error(t, err)
	}
}

func TestManagementDatabasesUseThePlaneRelease(t *testing.T) {
	request := planeRequest(`["identity"]`)
	server := previewServer(t, buildFor(t, request))
	assert.Equal(t, "plane", server.Spec.ManagementReleaseRef)
	assert.Empty(t, server.Spec.Version)
	assert.Empty(t, server.Spec.ReleaseRef)
}

// With Orphan, garbage collection follows an owner reference that stays, so
// the finalizer waits until no object references the request.
func TestManagementDatabasesCleanupWaitsForEveryObjectThatTheRequestCanOwn(t *testing.T) {
	for _, policy := range []pluginsv1alpha1.DeletionPolicy{
		pluginsv1alpha1.DeletionPolicyDelete,
		pluginsv1alpha1.DeletionPolicyOrphan,
	} {
		t.Run(string(policy), func(t *testing.T) {
			c, err := Handler{}.Cleanup(planeRequest(`["identity"]`), policy, nil)
			require.NoError(t, err)

			assert.NotNil(t, c.Backing)
			assert.ElementsMatch(
				t, []string{
					"DatabaseServer/ops-db",
					"Database/ops-keycloak",
					"Database/ops-identity",
					"Database/ops-web-modeler",
				}, objectNames(c.Remaining), "every Database, also one that is not listed now",
			)
		})
	}
}

func TestManagementDatabasesRefuseAnUnknownParameter(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.Spec.Parameters.Raw = []byte(
		`{"class":"cloudnative-pg","releaseRef":"plane","storageSize":"20Gi","databases":["identity"],"Databases":[]}`,
	)

	_, err := Handler{}.Build(request, nil)

	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
	assert.Contains(t, failure.Message, "spec.parameters.Databases")
	assert.Nil(t, Handler{}.Contracts(request))
}

// The API server refuses such a size at every apply, so the request is
// refused first, with a message that names the parameter.
// The schema takes 64 names in each map, and the DatabaseServer takes 64 in
// all. A merge over that limit fails at the claim, not at each apply.
func TestManagementDatabasesRefuseParametersThatMergeOverTheLimitOfTheServer(t *testing.T) {
	members := func(from, to int) string {
		out := make([]string, 0, to-from)
		for i := from; i < to; i++ {
			out = append(out, fmt.Sprintf(`"custom.p%d":"on"`, i))
		}
		return "{" + strings.Join(out, ",") + "}"
	}
	request := planeRequest(`["identity"]`)
	request.Spec.Parameters.Raw = []byte(`{"class":"cloudnative-pg","releaseRef":"plane","databases":["identity"],` +
		`"parameters":` + members(0, 40) + `,"overrides":{"parameters":` + members(40, 65) + `}}`)

	_, err := Handler{}.Build(request, nil)

	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
	assert.Contains(t, failure.Message, "hold 65 PostgreSQL parameters")
}

func TestManagementDatabasesRefuseASizeThatTheServerRefuses(t *testing.T) {
	tests := []struct{ name, size, field, message string }{
		{"no form", `"size":{}`, "spec.parameters.size", "resources, instanceClass, or both"},
		{
			"a limit below its request",
			`"size":{"resources":{"requests":{"memory":"2Gi"},"limits":{"memory":"1Gi"}}}`,
			"spec.parameters.size", "the memory limit 1Gi is less than the memory request 2Gi",
		},
		{
			"a valid size with an override that has a negative amount",
			`"size":{"instanceClass":"db.t4g.small"},"overrides":{"size":{"resources":{"requests":{"cpu":"-1"}}}}`,
			"spec.parameters.overrides.size", "the CPU request -1 is negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := planeRequest(`["identity"]`)
			request.Spec.Parameters.Raw = []byte(
				`{"class":"cloudnative-pg","releaseRef":"plane","databases":["identity"],` + tt.size + `}`,
			)

			_, err := Handler{}.Build(request, nil)

			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
			assert.Contains(t, failure.Message, tt.field+" ")
			assert.Contains(t, failure.Message, tt.message)
		})
	}
}

// An override replaces the size of the registration as a whole, so the
// server never gets that size.
func TestManagementDatabasesCheckOnlyTheSizeThatTheServerGets(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.Spec.Parameters.Raw = []byte(`{"class":"cloudnative-pg","releaseRef":"plane","databases":["identity"],` +
		`"size":{"resources":{"requests":{"memory":"2Gi"},"limits":{"memory":"1Gi"}}},` +
		`"overrides":{"size":{"instanceClass":"db.t4g.large"}}}`)

	server := previewServer(t, buildFor(t, request))
	assert.Equal(t, &v1.ServerSize{InstanceClass: "db.t4g.large"}, server.Spec.Size)
}

func TestManagementDatabasesLabelEveryBackingObject(t *testing.T) {
	request := planeRequest(`["keycloak","identity","webModeler"]`)
	objs, err := buildFor(t, request).Backing.Preview()
	require.NoError(t, err)

	require.Len(t, objs, 4)
	for _, obj := range objs {
		assert.Equal(
			t, map[string]string{
				pluginsv1alpha1.LabelRegistration: pluginstartup.RegistrationManagementDatabaseServer,
				pluginsv1alpha1.LabelRequest:      request.Name,
				"app.kubernetes.io/managed-by":    "camunda-operator",
			}, obj.GetLabels(), obj.GetName(),
		)
	}
}

func TestManagementDatabasesNameEveryBackingObject(t *testing.T) {
	refs := Handler{}.Backing(planeRequest(`[]`))
	names := make([]string, 0, len(refs))
	for _, ref := range refs {
		assert.Equal(t, "my-cluster-ns", ref.Object.GetNamespace())
		names = append(names, ref.Kind+"/"+ref.Object.GetName())
	}

	assert.Equal(
		t, []string{
			"DatabaseServer/ops-db", "Database/ops-keycloak", "Database/ops-identity", "Database/ops-web-modeler",
		}, names, "the names do not depend on the parameters",
	)
}

const requestUID = "request-uid"

var removedItem = pluginsv1alpha1.SummaryItem{
	Label:    adapter.KindDatabase,
	Value:    "ops-web-modeler removed, the logical database web_modeler stays on ops-db",
	Severity: pluginsv1alpha1.SeverityWarning,
}

// planeRequest returns a request of management-database-server for the
// plane ops with the given databases.
func planeRequest(databases string) *pluginsv1alpha1.PluginRequest {
	request := requestFor(
		pluginstartup.RegistrationManagementDatabaseServer,
		`{"class":"cloudnative-pg","releaseRef":"plane","storageSize":"20Gi","databases":`+databases+`}`,
	)
	request.Spec.ClaimRef = pluginsv1alpha1.ClaimRef{
		Kind: pluginsv1alpha1.ClaimKindCamundaManagementClusterClaim,
		Name: "ops",
	}

	return request
}

// buildFor builds the components of the management databases handler for
// request.
func buildFor(t *testing.T, request *pluginsv1alpha1.PluginRequest) adapter.Served {
	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)
	return s
}

// liveDatabase returns the Database name in the namespace of planeRequest,
// with an owner reference to uid.
func liveDatabase(name string, uid types.UID) *v1.Database {
	return &v1.Database{ObjectMeta: metav1.ObjectMeta{
		Name: name, Namespace: "my-cluster-ns",
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: pluginsv1alpha1.GroupVersion.String(), Kind: "PluginRequest", Name: "ops", UID: uid,
		}},
	}}
}

// liveDatabases returns databases as the live objects of a request.
func liveDatabases(databases ...*v1.Database) adapter.LiveObjects {
	live := adapter.LiveObjects{}
	for _, db := range databases {
		live[adapter.LiveKey{Kind: adapter.KindDatabase, Name: db.Name}] = db
	}
	return live
}

// previewServer returns the DatabaseServer ops-db that s applies.
func previewServer(t *testing.T, s adapter.Served) *v1.DatabaseServer {
	res, ok := s.Backing.Resource("core.camunda.io/v1/DatabaseServer/my-cluster-ns/ops-db")
	require.True(t, ok)
	previewer, ok := res.(interface{ Preview() (client.Object, error) })
	require.True(t, ok)
	obj, err := previewer.Preview()
	require.NoError(t, err)
	server, ok := obj.(*v1.DatabaseServer)
	require.True(t, ok)
	return server
}

func databaseConfig(name string) *v1.DatabaseConfig {
	return &v1.DatabaseConfig{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "my-cluster-ns"}}
}

func TestManagementDatabasesSetTheClassAndTheSize(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.Spec.Parameters.Raw = []byte(`{"class":"cloudnative-pg","releaseRef":"plane","databases":["identity"],` +
		`"size":{"resources":{"requests":{"cpu":"1"}}},"instances":2,"storageSize":"20Gi",` +
		`"overrides":{"storageSize":"30Gi"}}`)

	server := previewServer(t, buildFor(t, request))

	assert.Equal(t, "cloudnative-pg", server.Spec.Class)
	require.NotNil(t, server.Spec.Size)
	assert.Equal(t, "1", server.Spec.Size.Resources.Requests.CPU.String())
	assert.Equal(t, new(int32(2)), server.Spec.Instances)
	assert.Equal(t, "30Gi", server.Spec.Storage.Size.String(), "an override wins over the value of the registration")
}

// A claim tunes one server: overrides.parameters merges over the parameters
// of the registration one name at a time, unlike overrides.size.
func TestManagementDatabasesMergeTheOverrideParametersOverTheRegistrationOnes(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.Spec.Parameters.Raw = []byte(`{"class":"cloudnative-pg","releaseRef":"plane","databases":["identity"],` +
		`"parameters":{"work_mem":"8MB","max_connections":"200"},` +
		`"overrides":{"parameters":{"work_mem":"32MB","log_min_duration_statement":"1s"}}}`)

	server := previewServer(t, buildFor(t, request))

	assert.Equal(
		t, map[string]string{
			"work_mem":                   "32MB",
			"max_connections":            "200",
			"log_min_duration_statement": "1s",
		}, server.Spec.Parameters,
	)
}

func TestManagementDatabasesSetNoParametersWithoutOne(t *testing.T) {
	server := previewServer(t, buildFor(t, planeRequest(`["identity"]`)))

	assert.Nil(t, server.Spec.Parameters)
}

// A managed database can run without a storage size, so the request passes
// none on.
func TestManagementDatabasesSetNoStorageSizeWithoutOne(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.Spec.Parameters.Raw = []byte(`{"class":"cloudnative-pg","releaseRef":"plane"}`)

	server := previewServer(t, buildFor(t, request))
	assert.Nil(t, server.Spec.Storage)
}

// The API server refuses a server that loses its storage size, so a request
// without one keeps the live size.
func TestManagementDatabasesKeepTheLiveStorageSizeOfARequestWithoutOne(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.Spec.Parameters.Raw = []byte(`{"class":"cloudnative-pg","releaseRef":"plane","databases":["identity"]}`)

	s, err := Handler{}.Build(request, liveServer("cloudnative-pg", "encrypted", "50Gi"))
	require.NoError(t, err)
	server := previewServer(t, s)

	require.NotNil(t, server.Spec.Storage)
	require.NotNil(t, server.Spec.Storage.Size)
	assert.Equal(t, "50Gi", server.Spec.Storage.Size.String())
}

// liveServer returns the live DatabaseServer ops-db with class, a storage
// class, and a storage size.
func liveServer(class, storageClass, size string) adapter.LiveObjects {
	return adapter.LiveObjects{{Kind: adapter.KindDatabaseServer, Name: "ops-db"}: &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "ops-db", Namespace: "my-cluster-ns"},
		Spec: v1.DatabaseServerSpec{
			Class:   class,
			Storage: &v1.ServerStorage{Size: new(resource.MustParse(size)), ClassName: &storageClass},
		},
	}}
}

// The API server refuses a change of these values, so the server keeps the
// live one and the summary says that the asked one is not used.
func TestManagementDatabasesKeepTheValuesThatCannotChange(t *testing.T) {
	request := planeRequest(`["identity"]`)
	request.Spec.Inputs = map[string]string{pluginstartup.OutputStorageClassName: "standard"}

	s, err := Handler{}.Build(request, liveServer("other", "encrypted", "50Gi"))
	require.NoError(t, err)
	server := previewServer(t, s)

	assert.Equal(t, "other", server.Spec.Class, "the live class")
	assert.Equal(t, "encrypted", *server.Spec.Storage.ClassName, "the live storage class")
	assert.Equal(t, "50Gi", server.Spec.Storage.Size.String(), "the live storage size")

	labels := make([]string, 0, 3)
	for _, item := range s.Report().Summary {
		if item.Severity == pluginsv1alpha1.SeverityWarning && item.Label != adapter.KindDatabaseServer &&
			item.Label != adapter.KindDatabase {
			labels = append(labels, item.Label)
		}
	}
	assert.Equal(t, []string{"Class", "Storage class", "Storage size"}, labels)
}
