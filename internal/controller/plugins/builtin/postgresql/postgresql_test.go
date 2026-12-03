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

package postgresql

import (
	"flag"
	"fmt"
	"strings"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/testing/golden"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/plugins/builtin/adapter"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// updateGolden refreshes the golden manifests with the rendered output:
// go test ./internal/controller/plugins/builtin/postgresql/ -run Golden -update-golden
var updateGolden = flag.Bool("update-golden", false, "update golden files")

// baseParameters are the parameters of a database-server request that the
// registration sets: a class, a release, and a storage size.
const baseParameters = `{"class":"cloudnative-pg","releaseRef":"camunda-8-9","storageSize":"20Gi"}`

// parametersWith returns baseParameters with the JSON members of extra added.
func parametersWith(extra string) string {
	return baseParameters[:len(baseParameters)-1] + "," + extra + "}"
}

func TestPostgreSQLGolden(t *testing.T) {
	tests := []struct {
		name, params string
		inputs       map[string]string
	}{
		{"class", parametersWith(`"size":{"resources":{"requests":{"cpu":"1","memory":"2Gi"}}}`), nil},
		{
			"overrides",
			parametersWith(`"size":{"resources":{"requests":{"cpu":"1"}}},"instances":1,"retentionDays":7,` +
				`"overrides":{"instances":3,"size":{"resources":{"limits":{"memory":"2Gi"}}},"storageSize":"30Gi",` +
				`"retentionDays":14}`),
			nil,
		},
		{
			"inputs",
			parametersWith(`"retentionDays":7`),
			map[string]string{
				"storageClassName":          "encrypted",
				"objectStorageConfig":       "orders-backup",
				"serviceAccountAnnotations": `{"eks.amazonaws.com/role-arn":"arn:aws:iam::1:role/orders"}`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Handler{}.Build(postgresRequest(tt.params, tt.inputs), nil)
			require.NoError(t, err)

			golden.AssertComponentYAML(
				t, "testdata/golden/postgresql-"+tt.name+".yaml", s.Backing,
				golden.WithScheme(goldenScheme(t)), golden.Update(*updateGolden),
			)
		})
	}
}

func TestPostgreSQLWritesTheServerAndTheDatabaseOfTheClaim(t *testing.T) {
	request := postgresRequest(baseParameters, nil)

	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)

	server, db := renderedPostgres(t, s)
	assert.Equal(t, "orders-pg", server.Name)
	assert.Equal(t, request.Namespace, server.Namespace)
	assert.Equal(t, "camunda-8-9", server.Spec.ReleaseRef)
	assert.Equal(t, "orders-pg", server.Spec.DatabaseServerConfig)
	assert.Equal(t, "orders", db.Name)
	assert.Equal(t, request.Namespace, db.Namespace)
	assert.Equal(
		t, v1.DatabaseSpec{
			ServerRef:      "orders-pg",
			DatabaseName:   "camunda",
			DatabaseConfig: "orders",
		}, db.Spec,
	)
	for _, obj := range []client.Object{server, db} {
		assert.Equal(
			t, map[string]string{
				pluginsv1alpha1.LabelRegistration: pluginstartup.RegistrationDatabaseServer,
				pluginsv1alpha1.LabelRequest:      request.Name,
				"app.kubernetes.io/managed-by":    "camunda-operator",
			}, obj.GetLabels(), obj.GetName(),
		)
	}
}

func TestPostgresServerSetsTheClassAndTheSize(t *testing.T) {
	params := parametersWith(`"size":{"resources":{"requests":{"cpu":"1"},"limits":{"memory":"2Gi"}}},"instances":2`)

	s, err := Handler{}.Build(postgresRequest(params, nil), nil)
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Equal(t, "cloudnative-pg", server.Spec.Class)
	require.NotNil(t, server.Spec.Size)
	assert.Equal(t, "1", server.Spec.Size.Resources.Requests.CPU.String())
	assert.Equal(t, "2Gi", server.Spec.Size.Resources.Limits.Memory.String())
	assert.Equal(t, new(int32(2)), server.Spec.Instances)
	assert.Equal(t, "20Gi", server.Spec.Storage.Size.String())
}

func TestPostgresServerTakesOverridesOverTheTopLevelValues(t *testing.T) {
	params := parametersWith(`"size":{"instanceClass":"db.t4g.small"},"instances":1,"retentionDays":7,` +
		`"overrides":{"size":{"instanceClass":"db.t4g.large"},"instances":3,"storageSize":"40Gi","retentionDays":14}`)
	request := postgresRequest(params, map[string]string{"objectStorageConfig": "orders-backup"})

	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Equal(t, "db.t4g.large", server.Spec.Size.InstanceClass)
	assert.Equal(t, new(int32(3)), server.Spec.Instances)
	assert.Equal(t, "40Gi", server.Spec.Storage.Size.String())
	assert.Equal(t, &v1.DatabaseServerPITR{RetentionDays: 14}, server.Spec.PITR)
}

// A claim tunes one server: overrides.parameters merges over the parameters
// of the registration one name at a time, unlike overrides.size.
func TestPostgresServerMergesTheOverrideParametersOverTheRegistrationOnes(t *testing.T) {
	params := parametersWith(`"parameters":{"work_mem":"8MB","max_connections":"200"},` +
		`"overrides":{"parameters":{"work_mem":"32MB","log_min_duration_statement":"1s"}}`)

	s, err := Handler{}.Build(postgresRequest(params, nil), nil)
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Equal(
		t, map[string]string{
			"work_mem":                   "32MB",
			"max_connections":            "200",
			"log_min_duration_statement": "1s",
		}, server.Spec.Parameters,
	)
}

// The schema takes 64 names in each map, and the DatabaseServer takes 64 in
// all. A merge over that limit fails at the claim, not at each apply.
func TestPostgreSQLRefusesParametersThatMergeOverTheLimitOfTheServer(t *testing.T) {
	members := func(from, to int) string {
		out := make([]string, 0, to-from)
		for i := from; i < to; i++ {
			out = append(out, fmt.Sprintf(`"custom.p%d":"on"`, i))
		}
		return "{" + strings.Join(out, ",") + "}"
	}
	params := parametersWith(`"parameters":` + members(0, 40) + `,"overrides":{"parameters":` + members(40, 65) + `}`)

	_, err := Handler{}.Build(postgresRequest(params, nil), nil)

	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
	assert.Contains(t, failure.Message, "hold 65 PostgreSQL parameters")
}

func TestPostgresServerSetsNoParametersWithoutOne(t *testing.T) {
	s, err := Handler{}.Build(postgresRequest(parametersWith(`"overrides":{}`), nil), nil)
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Nil(t, server.Spec.Parameters)
}

func TestPostgresServerSetsPITROnlyWithABucket(t *testing.T) {
	tests := []struct {
		name, params, bucket string
		wantPITR             *v1.DatabaseServerPITR
		wantStorage          *v1.DatabaseServerBackupStorage
		warning              string
	}{
		{
			name: "retention and bucket", params: parametersWith(`"retentionDays":7`), bucket: "orders-backup",
			wantPITR:    &v1.DatabaseServerPITR{RetentionDays: 7},
			wantStorage: &v1.DatabaseServerBackupStorage{ObjectStorageRef: "orders-backup"},
		},
		{
			name: "retention without a bucket", params: parametersWith(`"retentionDays":7`),
			warning: "retentionDays is not used: no bucket was given in the backup storage section",
		},
		{
			name: "a bucket without retention", params: baseParameters, bucket: "orders-backup",
			warning: "orders-backup is not used: the registration sets no retentionDays",
		},
		{name: "neither", params: baseParameters},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Handler{}.Build(
				postgresRequest(tt.params, map[string]string{"objectStorageConfig": tt.bucket}), nil,
			)
			require.NoError(t, err)

			server, _ := renderedPostgres(t, s)
			assert.Equal(t, tt.wantPITR, server.Spec.PITR)
			assert.Equal(t, tt.wantStorage, server.Spec.BackupStorage)
			for _, item := range s.Report().Summary {
				if item.Label == "Backup storage" {
					assert.Equal(t, tt.warning, item.Value)
					return
				}
			}
			assert.Empty(t, tt.warning, "no warning in the summary")
		})
	}
}

func TestPostgresServerSetsTheServiceAccountName(t *testing.T) {
	s, err := Handler{}.Build(postgresRequest(baseParameters, nil), nil)
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	require.NotNil(t, server.Spec.Identity)
	assert.Equal(t, "orders-pg-postgres", server.Spec.Identity.ServiceAccountName)
}

// liveOrders returns the live DatabaseServer orders-pg with class, storage
// class, and storage size. An empty size sets no storage size.
func liveOrders(class string, storageClass *string, size string) adapter.LiveObjects {
	storage := &v1.DatabaseServerStorage{ClassName: storageClass}
	if size != "" {
		storage.Size = new(resource.MustParse(size))
	}

	return adapter.LiveObjects{{Kind: adapter.KindDatabaseServer, Name: "orders-pg"}: &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "orders-pg"},
		Spec:       v1.DatabaseServerSpec{Class: class, Storage: storage},
	}}
}

// warningOf returns the value of the summary item of s with label.
func warningOf(s adapter.Served, label string) string {
	for _, item := range s.Report().Summary {
		if item.Label == label {
			return item.Value
		}
	}

	return ""
}

func TestPostgresServerKeepsTheLiveClass(t *testing.T) {
	params := `{"class":"b","releaseRef":"camunda-8-9","storageSize":"20Gi"}`

	s, err := Handler{}.Build(postgresRequest(params, nil), liveOrders("a", nil, "20Gi"))
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Equal(t, "a", server.Spec.Class)
	assert.Equal(t, "class b is not used: the server keeps the class a, which cannot change", warningOf(s, "Class"))
}

func TestPostgresServerKeepsTheLiveStorageClass(t *testing.T) {
	request := postgresRequest(baseParameters, map[string]string{"storageClassName": "standard"})

	s, err := Handler{}.Build(request, liveOrders("cloudnative-pg", new("encrypted"), "20Gi"))
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Equal(t, new("encrypted"), server.Spec.Storage.ClassName)
	assert.Equal(
		t,
		"storage class standard is not used: the server keeps the storage class encrypted, "+
			"which cannot change once set",
		warningOf(s, "Storage class"),
	)

	// A live server with no storage class takes the one that the request asks for.
	s, err = Handler{}.Build(request, liveOrders("cloudnative-pg", nil, "20Gi"))
	require.NoError(t, err)
	server, _ = renderedPostgres(t, s)
	assert.Equal(t, new("standard"), server.Spec.Storage.ClassName)
	assert.Empty(t, warningOf(s, "Storage class"))
}

// An empty asked or live size stands for no storage size.
func TestPostgresServerKeepsTheLiveStorageSize(t *testing.T) {
	tests := []struct {
		name, asked, live, want, warning string
	}{
		{"smaller", "10Gi", "20Gi", "20Gi", "Storage size 10Gi is smaller than 20Gi, kept 20Gi"},
		{"larger", "40Gi", "20Gi", "40Gi", ""},
		{"equal", "20Gi", "20Gi", "20Gi", ""},
		{
			"removed", "", "20Gi", "20Gi",
			"the storage size is not removed: the server keeps the storage size 20Gi, which cannot be removed once set",
		},
		{"added", "20Gi", "", "20Gi", ""},
		{"never set", "", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := `{"class":"cloudnative-pg","releaseRef":"camunda-8-9"}`
			if tt.asked != "" {
				params = `{"class":"cloudnative-pg","releaseRef":"camunda-8-9","storageSize":"` + tt.asked + `"}`
			}

			s, err := Handler{}.Build(postgresRequest(params, nil), liveOrders("cloudnative-pg", nil, tt.live))
			require.NoError(t, err)

			server, _ := renderedPostgres(t, s)
			if tt.want == "" {
				assert.Nil(t, server.Spec.Storage)
			} else {
				require.NotNil(t, server.Spec.Storage)
				require.NotNil(t, server.Spec.Storage.Size)
				assert.Equal(t, tt.want, server.Spec.Storage.Size.String())
			}
			assert.Equal(t, tt.warning, warningOf(s, "Storage size"))
		})
	}
}

func TestPostgreSQLSetsTheInputs(t *testing.T) {
	request := postgresRequest(parametersWith(`"retentionDays":7`), map[string]string{
		"storageClassName":          "encrypted",
		"objectStorageConfig":       "orders-backup",
		"serviceAccountAnnotations": `{"iam.gke.io/gcp-service-account":"orders@p.iam"}`,
	})

	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Equal(t, new("encrypted"), server.Spec.Storage.ClassName)
	assert.Equal(t, &v1.DatabaseServerBackupStorage{ObjectStorageRef: "orders-backup"}, server.Spec.BackupStorage)
	assert.Equal(
		t, map[string]string{"iam.gke.io/gcp-service-account": "orders@p.iam"},
		server.Spec.Identity.ServiceAccountAnnotations,
	)
	assert.Empty(t, warningOf(s, "Backup storage"))
}

// A managed database can run without a storage size, so the request passes
// none on.
func TestPostgreSQLSetsNoStorageSizeWithoutOne(t *testing.T) {
	params := `{"class":"cloudnative-pg","releaseRef":"camunda-8-9"}`

	s, err := Handler{}.Build(postgresRequest(params, nil), nil)
	require.NoError(t, err)
	server, _ := renderedPostgres(t, s)
	assert.Nil(t, server.Spec.Storage)

	s, err = Handler{}.Build(postgresRequest(params, map[string]string{"storageClassName": "encrypted"}), nil)
	require.NoError(t, err)
	server, _ = renderedPostgres(t, s)
	assert.Equal(t, &v1.DatabaseServerStorage{ClassName: new("encrypted")}, server.Spec.Storage)
}

func TestPostgreSQLTreatsAnEmptyInputAsAbsent(t *testing.T) {
	request := postgresRequest(parametersWith(`"retentionDays":7`), map[string]string{
		"storageClassName": "", "objectStorageConfig": "", "serviceAccountAnnotations": "",
	})

	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Nil(t, server.Spec.Storage.ClassName)
	assert.Nil(t, server.Spec.BackupStorage)
	assert.Nil(t, server.Spec.Identity.ServiceAccountAnnotations)
}

func TestPostgreSQLRefusesParametersThatDoNotDecode(t *testing.T) {
	tests := []struct{ params, field string }{
		{parametersWith(`"overrides":{"storageSize":"ten gigs"}`), "storageSize"},
		{parametersWith(`"overrides":{"size":{"cpu":"1"}}`), "cpu"},
		{parametersWith(`"overrides":{"replicas":3}`), "replicas"},
		{parametersWith(`"version":"17"`), "version"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			_, err := Handler{}.Build(postgresRequest(tt.params, nil), nil)

			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
			assert.Contains(t, failure.Message, tt.field)
		})
	}
}

// The API server refuses such a size at every apply, so the request is
// refused first, with a message that names the parameter.
func TestPostgreSQLRefusesASizeThatTheServerRefuses(t *testing.T) {
	tests := []struct{ name, params, field, message string }{
		{"no form", parametersWith(`"size":{}`), "spec.parameters.size", "resources, instanceClass, or both"},
		{
			"a limit below its request",
			parametersWith(`"size":{"resources":{"requests":{"cpu":"2"},"limits":{"cpu":"1"}}}`),
			"spec.parameters.size", "the CPU limit 1 is less than the CPU request 2",
		},
		{
			"a negative amount",
			parametersWith(`"size":{"resources":{"requests":{"memory":"-1Gi"}}}`),
			"spec.parameters.size", "the memory request -1Gi is negative",
		},
		{
			"an override with no form",
			parametersWith(`"overrides":{"size":{}}`),
			"spec.parameters.overrides.size", "resources, instanceClass, or both",
		},
		{
			"an override with a negative amount",
			parametersWith(
				`"size":{"instanceClass":"db.t4g.small"},"overrides":{"size":{"resources":{"limits":{"cpu":"-1"}}}}`,
			),
			"spec.parameters.overrides.size",
			"the CPU limit -1 is negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Handler{}.Build(postgresRequest(tt.params, nil), nil)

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
func TestPostgreSQLChecksOnlyTheSizeThatTheServerGets(t *testing.T) {
	params := parametersWith(`"size":{"resources":{"requests":{"cpu":"2"},"limits":{"cpu":"1"}}},` +
		`"overrides":{"size":{"instanceClass":"db.t4g.large"}}`)

	s, err := Handler{}.Build(postgresRequest(params, nil), nil)
	require.NoError(t, err)

	server, _ := renderedPostgres(t, s)
	assert.Equal(t, &v1.DatabaseServerSize{InstanceClass: "db.t4g.large"}, server.Spec.Size)
}

func TestPostgreSQLAcceptsASizeOfZero(t *testing.T) {
	params := parametersWith(`"size":{"resources":{"requests":{"cpu":"0"}}}`)

	_, err := Handler{}.Build(postgresRequest(params, nil), nil)
	require.NoError(t, err)
}

func TestPostgreSQLRefusesAnnotationsThatAreNotAnObject(t *testing.T) {
	for _, value := range []string{`["a"]`, `{"a":1}`, `role`, `null`, `{"a":null}`} {
		t.Run(value, func(t *testing.T) {
			request := postgresRequest(baseParameters, map[string]string{"serviceAccountAnnotations": value})

			_, err := Handler{}.Build(request, nil)

			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
			assert.Contains(t, failure.Message, "spec.inputs.serviceAccountAnnotations")
		})
	}
}

func TestPostgreSQLReadsTheServerAndTheDatabase(t *testing.T) {
	refs := Handler{}.Backing(postgresRequest(baseParameters, nil))
	got := make([]string, 0, len(refs))
	for _, ref := range refs {
		got = append(got, ref.Kind+" "+ref.Object.GetNamespace()+"/"+ref.Object.GetName())
	}

	assert.Equal(t, []string{"DatabaseServer my-cluster-ns/orders-pg", "Database my-cluster-ns/orders"}, got)
}

func TestPostgreSQLPublishesTheDatabaseConfigOfTheDatabase(t *testing.T) {
	request := postgresRequest(baseParameters, nil)
	want := adapter.ContractRef{
		Output: pluginstartup.OutputStorage,
		Kind:   adapter.KindDatabaseConfig,
		Name:   "orders",
		Value:  `{"database":"orders"}`,
	}

	assert.Equal(t, []adapter.ContractRef{want}, Handler{}.Contracts(request))
	assert.Empty(t, Handler{}.Contracts(postgresRequest(parametersWith(`"size":1`), nil)))

	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)
	reconcileOutputs(t, s, request, fakeReader(t))
	assert.NotEqual(t, metav1.ConditionTrue, s.Outputs.GetCondition(request).Status)

	config := &v1.DatabaseConfig{ObjectMeta: metav1.ObjectMeta{Name: "orders", Namespace: request.Namespace}}
	reconcileOutputs(t, s, request, fakeReader(t, config))
	assert.Equal(t, metav1.ConditionTrue, s.Outputs.GetCondition(request).Status)
	assert.Equal(t, map[string]string{"storage": `{"database":"orders"}`}, s.Report().Outputs)
}

func TestPostgreSQLReportsTheResourcesAndThePods(t *testing.T) {
	s, err := Handler{}.Build(postgresRequest(baseParameters, nil), nil)
	require.NoError(t, err)

	rep := s.Report()
	assert.Equal(
		t, []pluginsv1alpha1.ResourceRef{
			{Kind: "DatabaseServer", Name: "orders-pg", OnOrphan: pluginsv1alpha1.OnOrphanKept},
			{Kind: "Database", Name: "orders", OnOrphan: pluginsv1alpha1.OnOrphanKept},
		}, rep.Resources,
	)
	assert.Equal(t, map[string]string{"camunda.io/database-server": "orders-pg"}, rep.PodSelector.MatchLabels)
	assert.Equal(
		t, []pluginsv1alpha1.SummaryItem{
			{Label: "DatabaseServer", Value: "orders-pg, waiting", Severity: pluginsv1alpha1.SeverityWarning},
			{Label: "Database", Value: "orders, waiting", Severity: pluginsv1alpha1.SeverityWarning},
		}, rep.Summary,
	)
}

// With Orphan, garbage collection follows an owner reference that stays, so
// the finalizer waits until neither object references the request.
func TestPostgreSQLCleanupWaitsForTheServerAndTheDatabase(t *testing.T) {
	for _, policy := range []pluginsv1alpha1.DeletionPolicy{
		pluginsv1alpha1.DeletionPolicyDelete,
		pluginsv1alpha1.DeletionPolicyOrphan,
	} {
		t.Run(string(policy), func(t *testing.T) {
			c, err := Handler{}.Cleanup(postgresRequest(baseParameters, nil), policy, nil)
			require.NoError(t, err)

			assert.NotNil(t, c.Backing)
			assert.ElementsMatch(
				t, []string{"Database my-cluster-ns/orders", "DatabaseServer my-cluster-ns/orders-pg"},
				remainingOf(c.Remaining),
			)
		})
	}
}

// postgresRequest returns a database-server request of the claim orders with
// params and inputs.
func postgresRequest(params string, inputs map[string]string) *pluginsv1alpha1.PluginRequest {
	request := requestFor(pluginstartup.RegistrationDatabaseServer, params)
	request.Spec.ClaimRef.Name = "orders"
	request.Spec.Inputs = inputs

	return request
}

// renderedPostgres returns the DatabaseServer and the Database that the
// backing component of s applies.
func renderedPostgres(t *testing.T, s adapter.Served) (*v1.DatabaseServer, *v1.Database) {
	objs, err := s.Backing.Preview()
	require.NoError(t, err)
	require.Len(t, objs, 2)
	server, ok := objs[0].(*v1.DatabaseServer)
	require.True(t, ok)
	db, ok := objs[1].(*v1.Database)
	require.True(t, ok)

	return server, db
}

func remainingOf(remaining []client.Object) []string {
	names := make([]string, 0, len(remaining))
	for _, obj := range remaining {
		kind := "Database"
		if _, ok := obj.(*v1.DatabaseServer); ok {
			kind = "DatabaseServer"
		}
		names = append(names, kind+" "+obj.GetNamespace()+"/"+obj.GetName())
	}

	return names
}

func goldenScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))

	return scheme
}
