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

package searchserver

import (
	"flag"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"github.com/sourcehawk/operator-component-framework/pkg/testing/golden"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/yaml"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/plugins/builtin/adapter"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// updateGolden refreshes the golden manifests with the rendered output:
// go test ./internal/controller/plugins/builtin/searchserver/ -run Golden -update-golden
var updateGolden = flag.Bool("update-golden", false, "update golden files")

// baseParameters are the parameters of a search-server request that the
// registration sets: a class, a release, and a storage size.
const baseParameters = `{"class":"eck","releaseRef":"camunda-8-10","storageSize":"20Gi"}`

// parametersWith returns baseParameters with the JSON members of extra added.
func parametersWith(extra string) string {
	return baseParameters[:len(baseParameters)-1] + "," + extra + "}"
}

func TestSearchServerGolden(t *testing.T) {
	tests := []struct {
		name, params string
		inputs       map[string]string
	}{
		{"class", parametersWith(`"size":{"resources":{"requests":{"cpu":"1","memory":"2Gi"}}}`), nil},
		{
			"inputs",
			baseParameters,
			map[string]string{
				"storageClassName":          "encrypted",
				"objectStorageConfig":       "orders-backup",
				"serviceAccountAnnotations": `{"eks.amazonaws.com/role-arn":"arn:aws:iam::1:role/x"}`,
			},
		},
		{
			"overrides",
			parametersWith(`"size":{"resources":{"requests":{"cpu":"1"}}},"instances":1,` +
				`"overrides":{"instances":3,"size":{"resources":{"limits":{"memory":"4Gi"}}},"storageSize":"50Gi"}`),
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Handler{}.Build(searchRequest(tt.params, tt.inputs), nil)
			require.NoError(t, err)

			golden.AssertComponentYAML(
				t, "testdata/golden/searchserver-"+tt.name+".yaml", s.Backing,
				golden.WithScheme(goldenScheme(t)), golden.Update(*updateGolden),
			)
		})
	}
}

func TestSearchServerWritesTheServerOfTheClaim(t *testing.T) {
	request := searchRequest(baseParameters, nil)

	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)

	server := renderedServer(t, s)
	assert.Equal(t, "orders-search", server.Name)
	assert.Equal(t, "team-a", server.Namespace)
	assert.Equal(t, "eck", server.Spec.Class)
	assert.Equal(t, "camunda-8-10", server.Spec.ReleaseRef)
	assert.Equal(t, "orders-search", server.Spec.SearchConfig)
	assert.False(t, server.Spec.Suspend)
	assert.Equal(
		t, map[string]string{
			pluginsv1alpha1.LabelRegistration: pluginstartup.RegistrationSearchServer,
			pluginsv1alpha1.LabelRequest:      request.Name,
			"app.kubernetes.io/managed-by":    "camunda-operator",
		}, server.Labels,
	)
}

func TestSearchServerSetsTheEngine(t *testing.T) {
	for name, params := range map[string]string{
		"without the parameter": baseParameters,
		"with the parameter":    parametersWith(`"engine":"elasticsearch"`),
	} {
		t.Run(name, func(t *testing.T) {
			s, err := Handler{}.Build(searchRequest(params, nil), nil)
			require.NoError(t, err)

			assert.Equal(t, v1.SearchEngineElasticsearch, renderedServer(t, s).Spec.Engine)
		})
	}
}

func TestSearchServerTakesOverridesOverTheTopLevelValues(t *testing.T) {
	params := parametersWith(`"size":{"resources":{"requests":{"cpu":"1"}}},"instances":1,` +
		`"overrides":{"size":{"resources":{"requests":{"cpu":"4"}}},"instances":3,"storageSize":"50Gi"}`)

	s, err := Handler{}.Build(searchRequest(params, nil), nil)
	require.NoError(t, err)

	server := renderedServer(t, s)
	assert.Equal(t, new(int32(3)), server.Spec.Instances)
	assert.Equal(t, "50Gi", server.Spec.Storage.Size.String())
	require.NotNil(t, server.Spec.Size)
	assert.Equal(t, "4", server.Spec.Size.Resources.Requests.CPU.String())
}

func TestSearchServerSetsTheServiceAccountName(t *testing.T) {
	s, err := Handler{}.Build(searchRequest(baseParameters, nil), nil)
	require.NoError(t, err)

	server := renderedServer(t, s)
	require.NotNil(t, server.Spec.Identity)
	assert.Equal(t, "orders-search-es", server.Spec.Identity.ServiceAccountName)
	assert.Nil(t, server.Spec.Identity.ServiceAccountAnnotations)

	s, err = Handler{}.Build(searchRequest(baseParameters, map[string]string{
		"objectStorageConfig":       "orders-backup",
		"serviceAccountAnnotations": `{"iam.gke.io/gcp-service-account":"orders@p.iam"}`,
	}), nil)
	require.NoError(t, err)

	server = renderedServer(t, s)
	assert.Equal(t, "orders-search-es", server.Spec.Identity.ServiceAccountName)
	assert.Equal(
		t, map[string]string{"iam.gke.io/gcp-service-account": "orders@p.iam"},
		server.Spec.Identity.ServiceAccountAnnotations,
	)
}

func TestSearchServerSetsTheBackupStorageOnlyWithABucket(t *testing.T) {
	request := searchRequest(baseParameters, map[string]string{"objectStorageConfig": "orders-backup"})
	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)
	assert.Equal(t, &v1.ServerBackupStorage{ObjectStorageRef: "orders-backup"}, renderedServer(t, s).Spec.BackupStorage)

	s, err = Handler{}.Build(searchRequest(baseParameters, nil), nil)
	require.NoError(t, err)
	assert.Nil(t, renderedServer(t, s).Spec.BackupStorage)
}

func TestSearchServerTreatsAnEmptyInputAsAbsent(t *testing.T) {
	request := searchRequest(baseParameters, map[string]string{
		"storageClassName": "", "objectStorageConfig": "", "serviceAccountAnnotations": "",
	})

	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)

	server := renderedServer(t, s)
	require.NotNil(t, server.Spec.Storage)
	assert.Nil(t, server.Spec.Storage.ClassName)
	assert.Nil(t, server.Spec.BackupStorage)
	assert.Nil(t, server.Spec.Identity.ServiceAccountAnnotations)
}

// liveOrders returns the live SearchServer orders-search of the class eck
// with storageClass and size. An empty size sets no storage size.
func liveOrders(storageClass *string, size string) adapter.LiveObjects {
	storage := &v1.ServerStorage{ClassName: storageClass}
	if size != "" {
		storage.Size = new(resource.MustParse(size))
	}

	return adapter.LiveObjects{{Kind: adapter.KindSearchServer, Name: "orders-search"}: &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "orders-search"},
		Spec:       v1.SearchServerSpec{Class: "eck", Storage: storage},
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

func TestSearchServerKeepsTheLiveClass(t *testing.T) {
	params := `{"class":"large","releaseRef":"camunda-8-10","storageSize":"20Gi"}`

	s, err := Handler{}.Build(searchRequest(params, nil), liveOrders(nil, "20Gi"))
	require.NoError(t, err)

	assert.Equal(t, "eck", renderedServer(t, s).Spec.Class)
	assert.Equal(
		t, "class large is not used: the server keeps the class eck, which cannot change", warningOf(s, "Class"),
	)
}

func TestSearchServerKeepsTheLiveEngine(t *testing.T) {
	live := liveOrders(nil, "20Gi")
	server := live[adapter.LiveKey{Kind: adapter.KindSearchServer, Name: "orders-search"}].(*v1.SearchServer)
	server.Spec.Engine = "opensearch"

	s, err := Handler{}.Build(searchRequest(baseParameters, nil), live)
	require.NoError(t, err)

	assert.Equal(t, v1.SearchEngine("opensearch"), renderedServer(t, s).Spec.Engine)
	assert.Equal(
		t,
		"engine elasticsearch is not used: the server keeps the engine opensearch, which cannot change",
		warningOf(s, "Engine"),
	)
}

func TestSearchServerKeepsTheLiveStorageClass(t *testing.T) {
	request := searchRequest(baseParameters, map[string]string{"storageClassName": "standard"})

	s, err := Handler{}.Build(request, liveOrders(new("encrypted"), "20Gi"))
	require.NoError(t, err)

	assert.Equal(t, new("encrypted"), renderedServer(t, s).Spec.Storage.ClassName)
	assert.Equal(
		t,
		"storage class standard is not used: the server keeps the storage class encrypted, "+
			"which cannot change once set",
		warningOf(s, "Storage class"),
	)

	// A live server with no storage class takes the one that the request asks for.
	s, err = Handler{}.Build(request, liveOrders(nil, "20Gi"))
	require.NoError(t, err)
	assert.Equal(t, new("standard"), renderedServer(t, s).Spec.Storage.ClassName)
	assert.Empty(t, warningOf(s, "Storage class"))
}

// An empty asked or live size stands for no storage size.
func TestSearchServerKeepsTheLiveStorageSize(t *testing.T) {
	tests := []struct {
		name, asked, live, want, warning string
	}{
		{"smaller", "10Gi", "20Gi", "20Gi", "Storage size 10Gi is smaller than 20Gi, kept 20Gi"},
		{"larger", "40Gi", "20Gi", "40Gi", ""},
		{
			"removed", "", "20Gi", "20Gi",
			"the storage size is not removed: the server keeps the storage size 20Gi, which cannot be removed once set",
		},
		{"never set", "", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := `{"class":"eck","releaseRef":"camunda-8-10"}`
			if tt.asked != "" {
				params = `{"class":"eck","releaseRef":"camunda-8-10","storageSize":"` + tt.asked + `"}`
			}

			s, err := Handler{}.Build(searchRequest(params, nil), liveOrders(nil, tt.live))
			require.NoError(t, err)

			server := renderedServer(t, s)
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

// The SearchServer takes a name of at most 36 characters, so the claim name
// takes at most 36 minus the length of -search.
func TestSearchServerRefusesALongClaimName(t *testing.T) {
	long := strings.Repeat("a", 30)
	request := searchRequest(baseParameters, nil)
	request.Spec.ClaimRef.Name = long

	_, err := Handler{}.Build(request, nil)

	var failure *conditions.PreCheckFailure
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
	assert.Equal(
		t,
		`the claim name "`+long+`" has 30 characters, and search-server allows at most 29, `+
			`because the SearchServer "`+long+`-search" has a limit of 36 characters`,
		failure.Message,
	)
	assert.Nil(t, Handler{}.Contracts(request))

	request.Spec.ClaimRef.Name = strings.Repeat("a", 29)
	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)
	server := renderedServer(t, s)
	assert.Equal(t, request.Spec.ClaimRef.Name+"-search", server.Name)
	assert.Len(t, server.Name, 36)
	assert.Len(t, Handler{}.Contracts(request), 1)
}

func TestSearchServerNameLimitMatchesTheRuleOfTheServer(t *testing.T) {
	raw, err := os.ReadFile("../../../../../config/crd/bases/core.camunda.io_searchservers.yaml")
	require.NoError(t, err)
	var crd apiextensionsv1.CustomResourceDefinition
	require.NoError(t, yaml.Unmarshal(raw, &crd))

	var rules []string
	for _, rule := range crd.Spec.Versions[0].Schema.OpenAPIV3Schema.XValidations {
		rules = append(rules, rule.Rule)
	}

	assert.True(
		t,
		slices.ContainsFunc(rules, func(rule string) bool {
			return strings.Contains(rule, "self.metadata.name.size() <= "+strconv.Itoa(serverNameLimit))
		}),
		"no rule limits metadata.name to %d characters: %v", serverNameLimit, rules,
	)
}

func TestSearchServerRefusesParametersThatDoNotDecode(t *testing.T) {
	tests := []struct{ params, field string }{
		{parametersWith(`"preset":"small"`), "preset"},
		{parametersWith(`"overrides":{"replicas":3}`), "replicas"},
		{parametersWith(`"overrides":{"storageSize":"ten gigs"}`), "storageSize"},
		{parametersWith(`"overrides":{"size":{"cpu":"1"}}`), "cpu"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			_, err := Handler{}.Build(searchRequest(tt.params, nil), nil)

			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
			assert.Contains(t, failure.Message, tt.field)
		})
	}
}

// The API server refuses such a size at every apply, so the request is
// refused first, with a message that names the parameter.
func TestSearchServerRefusesASizeThatTheServerRefuses(t *testing.T) {
	tests := []struct{ name, params, field, message string }{
		{"no form", parametersWith(`"size":{}`), "spec.parameters.size", "resources, instanceClass, or both"},
		{
			"a limit below its request",
			parametersWith(`"size":{"resources":{"requests":{"cpu":"2"},"limits":{"cpu":"1"}}}`),
			"spec.parameters.size", "the CPU limit 1 is less than the CPU request 2",
		},
		{
			"an override with no form",
			parametersWith(`"overrides":{"size":{}}`),
			"spec.parameters.overrides.size", "resources, instanceClass, or both",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Handler{}.Build(searchRequest(tt.params, nil), nil)

			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
			assert.Contains(t, failure.Message, tt.field+" ")
			assert.Contains(t, failure.Message, tt.message)
		})
	}
}

func TestSearchServerChecksOnlyTheSizeThatTheServerGets(t *testing.T) {
	params := parametersWith(`"size":{"resources":{"requests":{"cpu":"2"},"limits":{"cpu":"1"}}},` +
		`"overrides":{"size":{"instanceClass":"m6g.large.search"}}`)

	s, err := Handler{}.Build(searchRequest(params, nil), nil)
	require.NoError(t, err)

	server := renderedServer(t, s)
	assert.Equal(t, &v1.ServerSize{InstanceClass: "m6g.large.search"}, server.Spec.Size)
}

func TestSearchServerAcceptsASizeOfZero(t *testing.T) {
	params := parametersWith(`"size":{"resources":{"requests":{"cpu":"0"}}}`)

	_, err := Handler{}.Build(searchRequest(params, nil), nil)
	require.NoError(t, err)
}

func TestSearchServerRefusesAnnotationsThatAreNotAnObject(t *testing.T) {
	for _, value := range []string{`["a"]`, `{"a":1}`, `role`, `null`, `{"a":null}`} {
		t.Run(value, func(t *testing.T) {
			request := searchRequest(baseParameters, map[string]string{"serviceAccountAnnotations": value})

			_, err := Handler{}.Build(request, nil)

			var failure *conditions.PreCheckFailure
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, pluginsv1alpha1.ReasonInvalidParameters, failure.Reason)
			assert.Contains(t, failure.Message, "spec.inputs.serviceAccountAnnotations")
		})
	}
}

func TestSearchServerReadsTheServer(t *testing.T) {
	refs := Handler{}.Backing(searchRequest(baseParameters, nil))
	got := make([]string, 0, len(refs))
	for _, ref := range refs {
		got = append(got, ref.Kind+" "+ref.Object.GetNamespace()+"/"+ref.Object.GetName())
	}

	assert.Equal(t, []string{"SearchServer team-a/orders-search"}, got)
}

func TestSearchServerPublishesTheSearchConfigOfTheServer(t *testing.T) {
	request := searchRequest(baseParameters, nil)
	want := adapter.ContractRef{
		Output: pluginstartup.OutputStorage,
		Kind:   adapter.KindSearchConfig,
		Name:   "orders-search",
		Value:  `{"search":"orders-search"}`,
	}

	assert.Equal(t, []adapter.ContractRef{want}, Handler{}.Contracts(request))
	assert.Empty(t, Handler{}.Contracts(searchRequest(parametersWith(`"size":1`), nil)))

	s, err := Handler{}.Build(request, nil)
	require.NoError(t, err)
	reconcileOutputs(t, s, request, fakeReader(t))
	assert.NotEqual(t, metav1.ConditionTrue, s.Outputs.GetCondition(request).Status)

	config := &v1.SearchConfig{ObjectMeta: metav1.ObjectMeta{Name: "orders-search", Namespace: request.Namespace}}
	reconcileOutputs(t, s, request, fakeReader(t, config))
	assert.Equal(t, metav1.ConditionTrue, s.Outputs.GetCondition(request).Status)
	assert.Equal(t, map[string]string{"storage": `{"search":"orders-search"}`}, s.Report().Outputs)
}

func TestSearchServerReportsTheResourcesAndThePods(t *testing.T) {
	s, err := Handler{}.Build(searchRequest(baseParameters, nil), nil)
	require.NoError(t, err)

	rep := s.Report()
	assert.Equal(
		t, []pluginsv1alpha1.ResourceRef{
			{Kind: "SearchServer", Name: "orders-search", OnOrphan: pluginsv1alpha1.OnOrphanKept},
		}, rep.Resources,
	)
	assert.Equal(t, map[string]string{"camunda.io/search-server": "orders-search"}, rep.PodSelector.MatchLabels)
	assert.Equal(
		t, []pluginsv1alpha1.SummaryItem{
			{Label: "SearchServer", Value: "orders-search, waiting", Severity: pluginsv1alpha1.SeverityWarning},
		}, rep.Summary,
	)
}

func TestSearchServerSummary(t *testing.T) {
	ready := []metav1.Condition{{
		Type: v1.ConditionReady, Status: metav1.ConditionTrue, Reason: v1.ReasonHealthy, ObservedGeneration: 2,
	}}
	tests := map[string]struct {
		status v1.SearchServerStatus
		want   []pluginsv1alpha1.SummaryItem
	}{
		"generation behind": {
			v1.SearchServerStatus{ObservedGeneration: 1, Version: "9.4.1", Conditions: ready},
			[]pluginsv1alpha1.SummaryItem{
				{Label: "SearchServer", Value: "orders-search, updating", Severity: pluginsv1alpha1.SeverityWarning},
			},
		},
		"Ready with a version and volumes": {
			v1.SearchServerStatus{
				ObservedGeneration: 2,
				Version:            "9.4.1",
				Conditions:         ready,
				Volumes: []v1.VolumeStatus{
					{Name: "data-0", Capacity: resource.MustParse("50Gi")},
					{Name: "data-1", Capacity: resource.MustParse("40Gi")},
				},
			},
			[]pluginsv1alpha1.SummaryItem{
				{
					Label:    "SearchServer",
					Value:    "orders-search, Elasticsearch 9.4.1, Ready",
					Severity: pluginsv1alpha1.SeverityInfo,
				},
				{Label: "Disk", Value: "50Gi per node", Severity: pluginsv1alpha1.SeverityInfo},
			},
		},
		"Ready without a version": {
			v1.SearchServerStatus{ObservedGeneration: 2, Conditions: ready},
			[]pluginsv1alpha1.SummaryItem{
				{Label: "SearchServer", Value: "orders-search, Ready", Severity: pluginsv1alpha1.SeverityInfo},
			},
		},
		"not Ready with a reason": {
			v1.SearchServerStatus{
				ObservedGeneration: 2,
				Conditions: []metav1.Condition{{
					Type:               v1.ConditionReady,
					Status:             metav1.ConditionFalse,
					Reason:             "ClassNotAccepted",
					ObservedGeneration: 2,
				}},
			},
			[]pluginsv1alpha1.SummaryItem{{
				Label:    "SearchServer",
				Value:    "orders-search, not Ready (ClassNotAccepted)",
				Severity: pluginsv1alpha1.SeverityWarning,
			}},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cell := concepts.NewData[v1.SearchServer]("server")
			cell.Set(v1.SearchServer{
				ObjectMeta: metav1.ObjectMeta{Name: "orders-search", Generation: 2},
				Spec:       v1.SearchServerSpec{Engine: v1.SearchEngineElasticsearch},
				Status:     tt.status,
			})

			assert.Equal(t, tt.want, searchSummary("orders-search", cell))
		})
	}

	t.Run("before the read", func(t *testing.T) {
		assert.Equal(
			t, []pluginsv1alpha1.SummaryItem{
				{Label: "SearchServer", Value: "orders-search, waiting", Severity: pluginsv1alpha1.SeverityWarning},
			}, searchSummary("orders-search", concepts.NewData[v1.SearchServer]("server")),
		)
	})
}

// With Orphan, garbage collection follows an owner reference that stays, so
// the finalizer waits until the server does not reference the request.
func TestSearchServerCleanupWaitsForTheServer(t *testing.T) {
	for _, policy := range []pluginsv1alpha1.DeletionPolicy{
		pluginsv1alpha1.DeletionPolicyDelete,
		pluginsv1alpha1.DeletionPolicyOrphan,
	} {
		t.Run(string(policy), func(t *testing.T) {
			c, err := Handler{}.Cleanup(searchRequest(baseParameters, nil), policy, nil)
			require.NoError(t, err)

			assert.NotNil(t, c.Backing)
			require.Len(t, c.Remaining, 1)
			server, ok := c.Remaining[0].(*v1.SearchServer)
			require.True(t, ok)
			assert.Equal(t, "team-a/orders-search", server.Namespace+"/"+server.Name)
		})
	}
}

// searchRequest returns a search-server request of the claim orders with
// params and inputs.
func searchRequest(params string, inputs map[string]string) *pluginsv1alpha1.PluginRequest {
	request := requestFor(pluginstartup.RegistrationSearchServer, params)
	request.Spec.ClaimRef.Name = "orders"
	request.Spec.Inputs = inputs

	return request
}

// renderedServer returns the SearchServer that the backing component of s
// applies.
func renderedServer(t *testing.T, s adapter.Served) *v1.SearchServer {
	objs, err := s.Backing.Preview()
	require.NoError(t, err)
	require.Len(t, objs, 1)
	server, ok := objs[0].(*v1.SearchServer)
	require.True(t, ok)

	return server
}

func goldenScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))

	return scheme
}
