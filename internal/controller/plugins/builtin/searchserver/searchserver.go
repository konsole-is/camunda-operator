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

// Package searchserver serves the built-in registration search-server.
package searchserver

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/plugins/builtin/adapter"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/pluginbacking"
	serverwrapper "github.com/konsole-is/camunda-operator/pkg/wrappers/searchserver"
)

// serverNameLimit is the longest name that the API server accepts for a new
// SearchServer.
const serverNameLimit = 36

// Handler serves the built-in registration search-server. It applies the
// SearchServer <claim>-search and publishes the SearchConfig of the same
// name. It never changes a value of the live server that cannot change, and
// never lowers the live storage size.
type Handler struct{}

// searchParameters are the parameters of a search-server request.
type searchParameters struct {
	Class      string
	ReleaseRef string
	Engine     v1.SearchEngine
	searchValues
	Overrides searchValues
}

// searchValues are the values that the registration sets and that a claim
// replaces through overrides.
type searchValues struct {
	Size        *v1.ServerSize
	Instances   *int32
	StorageSize *resource.Quantity
}

// merged returns v with each value of overrides that is set over it.
func (v searchValues) merged(overrides searchValues) searchValues {
	if overrides.Size != nil {
		v.Size = overrides.Size
	}
	if overrides.Instances != nil {
		v.Instances = overrides.Instances
	}
	if overrides.StorageSize != nil {
		v.StorageSize = overrides.StorageSize
	}

	return v
}

// Build implements adapter.Handler.
func (Handler) Build(request *pluginsv1alpha1.PluginRequest, live adapter.LiveObjects) (adapter.Served, error) {
	if err := checkClaimName(request); err != nil {
		return adapter.Served{}, err
	}

	p, err := decodeSearchParameters(request.Spec.Parameters)
	if err != nil {
		return adapter.Served{}, err
	}

	server, warnings, err := searchServer(request, p, live)
	if err != nil {
		return adapter.Served{}, err
	}

	backing, cell, err := backingComponent(server, pluginbacking.Lifecycle{})
	if err != nil {
		return adapter.Served{}, err
	}

	contract, err := searchContract(request)
	if err != nil {
		return adapter.Served{}, err
	}
	outputs, _, err := adapter.OutputsComponent([]adapter.ContractRef{contract}, request.Namespace)
	if err != nil {
		return adapter.Served{}, err
	}

	return adapter.Served{
		Outputs: outputs,
		Backing: backing,
		Report: func() adapter.Report {
			return adapter.Report{
				Outputs: map[string]string{contract.Output: contract.OutputValue()},
				Summary: append(searchSummary(server.Name, cell), warnings...),
				Resources: []pluginsv1alpha1.ResourceRef{
					{Kind: adapter.KindSearchServer, Name: server.Name, OnOrphan: pluginsv1alpha1.OnOrphanKept},
				},
				PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{
					labels.SearchServerKey: labels.SearchServer(server.Name).Name,
				}},
			}
		},
	}, nil
}

// checkClaimName returns a *conditions.PreCheckFailure with reason
// InvalidParameters when the claim name of request makes a SearchServer name
// that the API server refuses.
func checkClaimName(request *pluginsv1alpha1.PluginRequest) error {
	claim := request.Spec.ClaimRef.Name
	limit := serverNameLimit - len(pluginstartup.BackingSuffixSearchServer)
	if len(claim) <= limit {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason: pluginsv1alpha1.ReasonInvalidParameters,
		Message: fmt.Sprintf(
			"the claim name %q has %d characters, and %s allows at most %d, "+
				"because the SearchServer %q has a limit of %d characters",
			claim,
			len(claim),
			pluginstartup.RegistrationSearchServer,
			limit,
			searchServerName(request),
			serverNameLimit,
		),
	}
}

// decodeSearchParameters decodes parameters with no unknown field. A value
// that does not decode and a size that adapter.CheckServerSize refuses
// return a *conditions.PreCheckFailure with reason InvalidParameters, whose
// message names the field.
func decodeSearchParameters(parameters *apiextensionsv1.JSON) (searchParameters, error) {
	var top map[string]json.RawMessage
	if err := adapter.DecodeStrict(parameters, &top); err != nil {
		return searchParameters{}, adapter.InvalidParameter("spec.parameters", err)
	}

	var p searchParameters
	var overrides map[string]json.RawMessage
	if err := adapter.DecodeFields(top, "spec.parameters.", map[string]any{
		"class":       &p.Class,
		"releaseRef":  &p.ReleaseRef,
		"engine":      &p.Engine,
		"size":        &p.Size,
		"instances":   &p.Instances,
		"storageSize": &p.StorageSize,
		"overrides":   &overrides,
	}); err != nil {
		return searchParameters{}, err
	}

	if err := adapter.DecodeFields(overrides, "spec.parameters.overrides.", map[string]any{
		"size":        &p.Overrides.Size,
		"instances":   &p.Overrides.Instances,
		"storageSize": &p.Overrides.StorageSize,
	}); err != nil {
		return searchParameters{}, err
	}

	if err := adapter.CheckServerSize(p.Size, p.Overrides.Size); err != nil {
		return searchParameters{}, err
	}

	return p, nil
}

// searchServer returns the SearchServer to apply for request, and the
// summary items that warn about a value that it does not apply.
func searchServer(
	request *pluginsv1alpha1.PluginRequest,
	p searchParameters,
	live adapter.LiveObjects,
) (*v1.SearchServer, []pluginsv1alpha1.SummaryItem, error) {
	values := p.merged(p.Overrides)
	name := searchServerName(request)
	server := &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: request.Namespace,
			Labels:    adapter.BackingLabels(request),
		},
		Spec: v1.SearchServerSpec{
			Class:      p.Class,
			Engine:     p.Engine,
			ReleaseRef: p.ReleaseRef,
			Size:       values.Size,
			Instances:  values.Instances,
			Identity: &v1.ServerIdentity{
				ServiceAccountName: name + pluginstartup.SuffixSearchServerAccount,
			},
			SearchConfig: name,
		},
	}

	if server.Spec.Engine == "" {
		server.Spec.Engine = v1.SearchEngineElasticsearch
	}

	storage := &v1.ServerStorage{Size: values.StorageSize}
	if class := request.Spec.Inputs[pluginstartup.OutputStorageClassName]; class != "" {
		storage.ClassName = &class
	}
	if storage.Size != nil || storage.ClassName != nil {
		server.Spec.Storage = storage
	}

	if bucket := request.Spec.Inputs[pluginstartup.OutputObjectStorageConfig]; bucket != "" {
		server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: bucket}
	}

	annotations, err := adapter.DecodeAnnotations(request.Spec.Inputs)
	if err != nil {
		return nil, nil, err
	}
	server.Spec.Identity.ServiceAccountAnnotations = annotations

	var warnings []pluginsv1alpha1.SummaryItem
	if current, ok := adapter.LiveAs[*v1.SearchServer](live, adapter.KindSearchServer, name); ok {
		warnings = keepLive(server, current)
	}

	return server, warnings, nil
}

// keepLive sets on server each value of the live server current that the API
// server does not let change: the class, the storage class once set, and a
// storage size that is larger or that the request does not set. It returns a
// summary item for each value that it kept over the one that the request asks
// for.
func keepLive(server, current *v1.SearchServer) []pluginsv1alpha1.SummaryItem {
	var warnings []pluginsv1alpha1.SummaryItem

	var kept *pluginsv1alpha1.SummaryItem
	server.Spec.Class, kept = adapter.KeepLiveClass(server.Spec.Class, current.Spec.Class)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	storage := &v1.ServerStorage{}
	if server.Spec.Storage != nil {
		storage = server.Spec.Storage
	}
	live := adapter.LiveStorage(current.Spec.Storage)

	storage.ClassName, kept = adapter.KeepLiveStorageClass(storage.ClassName, live.ClassName)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	storage.Size, kept = adapter.KeepLiveServerStorageSize(storage.Size, live.Size)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	if storage.ClassName != nil || storage.Size != nil {
		server.Spec.Storage = storage
	}

	return warnings
}

func searchServerName(request *pluginsv1alpha1.PluginRequest) string {
	return request.Spec.ClaimRef.Name + pluginstartup.BackingSuffixSearchServer
}

// backingComponent returns the component that writes server for a request in
// lifecycle, and the cell that holds the live server once it is read.
func backingComponent(
	server *v1.SearchServer,
	lifecycle pluginbacking.Lifecycle,
) (*component.Component, *concepts.Data[v1.SearchServer], error) {
	cell := concepts.NewData[v1.SearchServer]("server")
	b := serverwrapper.NewBuilder(server)
	serverwrapper.ExtractInto(b, cell, func(s v1.SearchServer) (v1.SearchServer, error) {
		return s, nil
	})
	res, err := b.Build()
	if err != nil {
		return nil, nil, fmt.Errorf("building the SearchServer: %w", err)
	}

	backing, err := component.NewComponentBuilder().
		WithName("backing").
		WithConditionType(component.ConditionType(v1.ConditionReady)).
		WithResource(res, lifecycle.Options(false)...).
		Build()
	if err != nil {
		return nil, nil, fmt.Errorf("building the backing component: %w", err)
	}

	return backing, cell, nil
}

// searchSummary returns the summary item of the SearchServer server as the
// backing component last read it into cell, and the size of its largest
// volume once a volume is bound.
func searchSummary(server string, cell *concepts.Data[v1.SearchServer]) []pluginsv1alpha1.SummaryItem {
	summary := []pluginsv1alpha1.SummaryItem{adapter.SearchServerItem(server, cell)}

	live, ok := cell.Get()
	if !ok || len(live.Status.Volumes) == 0 {
		return summary
	}

	// Each node has one data volume.
	largest := slices.MaxFunc(live.Status.Volumes, func(a, b v1.VolumeStatus) int {
		return a.Capacity.Cmp(b.Capacity)
	})

	return append(summary, pluginsv1alpha1.SummaryItem{
		Label:    "Disk",
		Value:    largest.Capacity.String() + " per node",
		Severity: pluginsv1alpha1.SeverityInfo,
	})
}

// searchContract returns the SearchConfig that the server of request
// publishes.
func searchContract(request *pluginsv1alpha1.PluginRequest) (adapter.ContractRef, error) {
	return adapter.StorageContractRef(clusterstorage.KindSearch, adapter.KindSearchConfig, searchServerName(request))
}

// Cleanup deletes the SearchServer with the Delete policy, only when the
// request owns it, and keeps it without the owner reference with the Orphan
// policy.
func (Handler) Cleanup(
	request *pluginsv1alpha1.PluginRequest,
	policy pluginsv1alpha1.DeletionPolicy,
	_ adapter.LiveObjects,
) (adapter.Cleanup, error) {
	server := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{
		Name: searchServerName(request), Namespace: request.Namespace,
	}}
	backing, _, err := backingComponent(server.DeepCopy(), pluginbacking.Deleting(policy))
	if err != nil {
		return adapter.Cleanup{}, err
	}

	return adapter.Cleanup{Backing: backing, Remaining: []client.Object{server}}, nil
}

// Contracts returns the SearchConfig that the server publishes, or nil when
// the claim name or the parameters are refused.
func (Handler) Contracts(request *pluginsv1alpha1.PluginRequest) []adapter.ContractRef {
	if checkClaimName(request) != nil {
		return nil
	}

	if _, err := decodeSearchParameters(request.Spec.Parameters); err != nil {
		return nil
	}

	contract, err := searchContract(request)
	if err != nil {
		return nil
	}

	return []adapter.ContractRef{contract}
}

// Backing returns the SearchServer.
func (Handler) Backing(request *pluginsv1alpha1.PluginRequest) []adapter.BackingRef {
	return []adapter.BackingRef{{
		Kind: adapter.KindSearchServer,
		Object: &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{
			Name: searchServerName(request), Namespace: request.Namespace,
		}},
	}}
}
