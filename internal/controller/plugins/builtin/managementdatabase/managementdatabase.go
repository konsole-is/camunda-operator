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

// Package managementdatabase serves the built-in registration
// management-database-server.
package managementdatabase

import (
	"encoding/json"
	"errors"
	"slices"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/controller/plugins/builtin/adapter"
	"github.com/konsole-is/camunda-operator/internal/pluginstartup"
	mdb "github.com/konsole-is/camunda-operator/pkg/components/managementdatabases"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/planedatabases"
	"github.com/konsole-is/camunda-operator/pkg/pluginbacking"
)

// Handler serves management-database-server. It applies the
// DatabaseServer <plane>-db and one Database for each component that the
// parameters list.
type Handler struct{}

// Build configures continuous backups only when the request names a local
// ObjectStorageConfig and sets retentionDays. An incomplete pair fails with
// InvalidParameters before the server or its databases change.
func (Handler) Build(request *pluginsv1alpha1.PluginRequest, live adapter.LiveObjects) (adapter.Served, error) {
	v, err := managementValuesWithParameters(request)
	if err != nil {
		return adapter.Served{}, err
	}
	liveKept := keepLive(&v, live)

	refs := managementContracts(v)
	outputs, _, err := adapter.OutputsComponent(refs, request.Namespace)
	if err != nil {
		return adapter.Served{}, err
	}

	backing, err := mdb.NewBacking(v, pluginbacking.Lifecycle{}, v1.ConditionReady)
	if err != nil {
		return adapter.Served{}, err
	}

	kept := keptComponents(request, v, live)

	return adapter.Served{
		Outputs: outputs,
		Backing: backing.Component,
		Report: func() adapter.Report {
			rep := adapter.Report{
				Outputs: map[string]string{},
				Summary: []pluginsv1alpha1.SummaryItem{adapter.DatabaseServerItem(v.Server, backing.Server)},
				Resources: []pluginsv1alpha1.ResourceRef{{
					Kind: adapter.KindDatabaseServer, Name: v.Server, OnOrphan: pluginsv1alpha1.OnOrphanKept,
				}},
				PodSelector: &metav1.LabelSelector{
					MatchLabels: map[string]string{labels.DatabaseServerKey: labels.DatabaseServer(v.Server).Name},
				},
			}
			for i, ref := range refs {
				rep.Outputs[ref.Output] = ref.Name
				rep.Summary = append(
					rep.Summary,
					adapter.SummaryItem(adapter.KindDatabase, ref.Name, backing.Databases[v.Databases[i]]),
				)
				rep.Resources = append(rep.Resources, pluginsv1alpha1.ResourceRef{
					Kind: adapter.KindDatabase, Name: ref.Name, OnOrphan: pluginsv1alpha1.OnOrphanKept,
				})
			}
			rep.Summary = append(rep.Summary, liveKept...)
			rep.Summary = append(rep.Summary, kept...)
			return rep
		},
	}, nil
}

// Cleanup implements adapter.Handler.
func (Handler) Cleanup(
	request *pluginsv1alpha1.PluginRequest,
	policy pluginsv1alpha1.DeletionPolicy,
	_ adapter.LiveObjects,
) (adapter.Cleanup, error) {
	v := managementValues(request)
	backing, err := mdb.NewBacking(v, pluginbacking.Deleting(policy), v1.ConditionReady)
	if err != nil {
		return adapter.Cleanup{}, err
	}

	remaining := make([]client.Object, 0, 1+len(planedatabases.All))
	remaining = append(remaining, mdb.Server(v))
	for _, c := range planedatabases.Components() {
		remaining = append(remaining, mdb.Database(v, c))
	}

	return adapter.Cleanup{Backing: backing.Component, Remaining: remaining}, nil
}

// Contracts implements adapter.Handler.
func (Handler) Contracts(request *pluginsv1alpha1.PluginRequest) []adapter.ContractRef {
	v, err := managementValuesWithParameters(request)
	if err != nil {
		return nil
	}

	return managementContracts(v)
}

// Backing implements adapter.Handler.
func (Handler) Backing(request *pluginsv1alpha1.PluginRequest) []adapter.BackingRef {
	v := managementValues(request)
	refs := make([]adapter.BackingRef, 0, 1+len(planedatabases.All))
	refs = append(refs, adapter.BackingRef{Kind: adapter.KindDatabaseServer, Object: mdb.Server(v)})
	for _, c := range planedatabases.Components() {
		refs = append(refs, adapter.BackingRef{Kind: adapter.KindDatabase, Object: mdb.Database(v, c)})
	}

	return refs
}

// managementValuesWithParameters returns the values of request with its
// parameters. Parameters that do not decode return a
// *conditions.PreCheckFailure with reason InvalidParameters.
func managementValuesWithParameters(request *pluginsv1alpha1.PluginRequest) (mdb.Values, error) {
	p, err := decodeManagementParameters(request.Spec.Parameters)
	if err != nil {
		return mdb.Values{}, err
	}

	values := p.merged(p.Overrides)
	v := managementValues(request)
	v.Class, v.ReleaseRef, v.Databases = p.Class, p.ReleaseRef, p.Databases
	v.Archive = p.Archive
	v.Size, v.Instances, v.StorageSize = values.Size, values.Instances, values.StorageSize
	v.Parameters = values.Parameters
	return v, nil
}

// keepLive sets on v each value of the live server that the API server does
// not let change: the class, the storage class once set, and a storage size
// that is larger or that v does not set. It returns a summary item for each value that it kept over
// the one that the request asks for.
func keepLive(v *mdb.Values, live adapter.LiveObjects) []pluginsv1alpha1.SummaryItem {
	current, ok := adapter.LiveAs[*v1.DatabaseServer](live, adapter.KindDatabaseServer, v.Server)
	if !ok {
		return nil
	}

	var warnings []pluginsv1alpha1.SummaryItem

	var kept *pluginsv1alpha1.SummaryItem
	v.Class, kept = adapter.KeepLiveClass(v.Class, current.Spec.Class)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	storage := adapter.LiveStorage(current.Spec.Storage)
	v.StorageClassName, kept = adapter.KeepLiveStorageClass(v.StorageClassName, storage.ClassName)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	v.StorageSize, kept = adapter.KeepLiveServerStorageSize(v.StorageSize, storage.Size)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	return warnings
}

// managementValues returns the values of request that do not depend on its
// parameters.
func managementValues(request *pluginsv1alpha1.PluginRequest) mdb.Values {
	plane := request.Spec.ClaimRef.Name
	v := mdb.Values{
		Namespace: request.Namespace,
		Plane:     plane,
		Server:    plane + pluginstartup.BackingSuffixManagementDatabaseServer,
		Labels:    adapter.BackingLabels(request),
	}
	if class := request.Spec.Inputs[pluginstartup.OutputStorageClassName]; class != "" {
		v.StorageClassName = &class
	}

	return v
}

// managementParameters are the parameters of a management-database-server
// request.
type managementParameters struct {
	Class      string
	ReleaseRef string
	Databases  []planedatabases.Component
	Archive    *mdb.Archive
	sizeValues
	Overrides sizeValues
}

// sizeValues are the values that the registration sets and that a claim
// replaces through overrides.
type sizeValues struct {
	Size        *v1.ServerSize
	Instances   *int32
	StorageSize *resource.Quantity
	Parameters  map[string]string
}

// merged returns v with each value of overrides that is set over it. The
// parameters of overrides go over those of v one by one.
func (v sizeValues) merged(overrides sizeValues) sizeValues {
	v.Parameters = adapter.MergePostgresParameters(v.Parameters, overrides.Parameters)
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

// decodeManagementParameters rejects unknown fields, invalid sizes or
// PostgreSQL parameters, and incomplete archives with InvalidParameters.
// The databases have no duplicates and follow the order of planedatabases.All.
func decodeManagementParameters(parameters *apiextensionsv1.JSON) (managementParameters, error) {
	var top map[string]json.RawMessage
	if err := adapter.DecodeStrict(parameters, &top); err != nil {
		return managementParameters{}, adapter.InvalidParameter("spec.parameters", err)
	}

	var p managementParameters
	var archive mdb.Archive
	var listed []planedatabases.Component
	var overrides map[string]json.RawMessage
	if err := adapter.DecodeFields(top, "spec.parameters.", map[string]any{
		"class":            &p.Class,
		"releaseRef":       &p.ReleaseRef,
		"databases":        &listed,
		"objectStorageRef": &archive.ObjectStorageRef,
		"retentionDays":    &archive.RetentionDays,
		"size":             &p.Size,
		"instances":        &p.Instances,
		"storageSize":      &p.StorageSize,
		"parameters":       &p.Parameters,
		"overrides":        &overrides,
	}); err != nil {
		return managementParameters{}, err
	}

	if err := adapter.DecodeFields(overrides, "spec.parameters.overrides.", map[string]any{
		"size":        &p.Overrides.Size,
		"instances":   &p.Overrides.Instances,
		"storageSize": &p.Overrides.StorageSize,
		"parameters":  &p.Overrides.Parameters,
	}); err != nil {
		return managementParameters{}, err
	}

	if err := adapter.CheckServerSize(p.Size, p.Overrides.Size); err != nil {
		return managementParameters{}, err
	}

	if err := adapter.CheckPostgresParameters(p.Parameters, p.Overrides.Parameters); err != nil {
		return managementParameters{}, err
	}

	if top["objectStorageRef"] != nil || top["retentionDays"] != nil {
		if archive.ObjectStorageRef == "" || archive.RetentionDays < 1 {
			return managementParameters{}, adapter.InvalidParameter(
				"spec.parameters",
				errors.New("set objectStorageRef and a positive retentionDays together"),
			)
		}
		p.Archive = &archive
	}

	if p.ReleaseRef == "" {
		return managementParameters{}, adapter.InvalidParameter(
			"spec.parameters.releaseRef",
			errors.New("a management release is required"),
		)
	}

	for _, c := range planedatabases.Components() {
		if slices.Contains(listed, c) {
			p.Databases = append(p.Databases, c)
		}
	}

	return p, nil
}

// managementContracts returns the DatabaseConfig of each listed component of
// v, in the order of v.Databases.
func managementContracts(v mdb.Values) []adapter.ContractRef {
	refs := make([]adapter.ContractRef, 0, len(v.Databases))
	for _, c := range v.Databases {
		refs = append(refs, adapter.ContractRef{
			Output: planedatabases.Of(c).Output,
			Kind:   adapter.KindDatabaseConfig,
			Name:   mdb.DatabaseName(v.Plane, c),
		})
	}

	return refs
}

func keptComponents(
	request *pluginsv1alpha1.PluginRequest,
	v mdb.Values,
	live adapter.LiveObjects,
) []pluginsv1alpha1.SummaryItem {
	var items []pluginsv1alpha1.SummaryItem
	for _, c := range planedatabases.Components() {
		name := mdb.DatabaseName(v.Plane, c)
		current, ok := adapter.LiveAs[*v1.Database](live, adapter.KindDatabase, name)
		if slices.Contains(v.Databases, c) || !ok || !adapter.OwnedBy(current, request.UID) {
			continue
		}

		items = append(items, pluginsv1alpha1.SummaryItem{
			Label:    adapter.KindDatabase,
			Value:    name + " removed, the logical database " + mdb.LogicalName(c) + " stays on " + v.Server,
			Severity: pluginsv1alpha1.SeverityWarning,
		})
	}

	return items
}
