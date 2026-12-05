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

// Package postgresql serves the built-in registration database-server.
package postgresql

import (
	"encoding/json"
	"fmt"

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
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/pluginbacking"
	dbwrapper "github.com/konsole-is/camunda-operator/pkg/wrappers/database"
	serverwrapper "github.com/konsole-is/camunda-operator/pkg/wrappers/databaseserver"
)

// postgresDatabaseName is the logical database on the server of a
// database-server request.
const postgresDatabaseName = "camunda"

// Handler serves the built-in registration database-server. It applies
// the DatabaseServer <claim>-pg and the Database <claim> on it, and publishes
// the DatabaseConfig <claim> that the Database writes. It never changes a
// value of the live server that cannot change, and never lowers the live
// storage size.
type Handler struct{}

// postgresParameters are the parameters of a database-server request.
type postgresParameters struct {
	Class      string
	ReleaseRef string
	postgresValues
	Overrides postgresValues
}

// postgresValues are the values that the registration sets and that a claim
// replaces through overrides.
type postgresValues struct {
	Size          *v1.DatabaseServerSize
	Instances     *int32
	StorageSize   *resource.Quantity
	RetentionDays *int32
	Parameters    map[string]string
}

// merged returns v with each value of overrides that is set over it. The
// parameters of overrides go over those of v one by one.
func (v postgresValues) merged(overrides postgresValues) postgresValues {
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
	if overrides.RetentionDays != nil {
		v.RetentionDays = overrides.RetentionDays
	}

	return v
}

// Build implements adapter.Handler.
func (Handler) Build(request *pluginsv1alpha1.PluginRequest, live adapter.LiveObjects) (adapter.Served, error) {
	p, err := decodePostgresParameters(request.Spec.Parameters)
	if err != nil {
		return adapter.Served{}, err
	}

	server, warnings, err := postgresServer(request, p, live)
	if err != nil {
		return adapter.Served{}, err
	}
	database := postgresDatabase(request)

	backing, serverCell, databaseCell, err := backingComponent(server, database, pluginbacking.Lifecycle{})
	if err != nil {
		return adapter.Served{}, err
	}

	contract, err := postgresContract(request)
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
			summary := []pluginsv1alpha1.SummaryItem{
				adapter.ServerItem(server.Name, serverCell),
				adapter.SummaryItem(adapter.KindDatabase, database.Name, databaseCell),
			}
			return adapter.Report{
				Outputs: map[string]string{contract.Output: contract.OutputValue()},
				Summary: append(summary, warnings...),
				Resources: []pluginsv1alpha1.ResourceRef{
					{Kind: adapter.KindDatabaseServer, Name: server.Name, OnOrphan: pluginsv1alpha1.OnOrphanKept},
					{Kind: adapter.KindDatabase, Name: database.Name, OnOrphan: pluginsv1alpha1.OnOrphanKept},
				},
				PodSelector: &metav1.LabelSelector{MatchLabels: map[string]string{
					labels.DatabaseServerKey: labels.DatabaseServer(server.Name).Name,
				}},
			}
		},
	}, nil
}

// decodePostgresParameters decodes parameters with no unknown field. A value
// that does not decode, a size that adapter.CheckServerSize refuses, and
// PostgreSQL parameters that adapter.CheckPostgresParameters refuses return a
// *conditions.PreCheckFailure with reason InvalidParameters, whose message
// names the field.
func decodePostgresParameters(parameters *apiextensionsv1.JSON) (postgresParameters, error) {
	var top map[string]json.RawMessage
	if err := adapter.DecodeStrict(parameters, &top); err != nil {
		return postgresParameters{}, adapter.InvalidParameter("spec.parameters", err)
	}

	var p postgresParameters
	var overrides map[string]json.RawMessage
	if err := adapter.DecodeFields(top, "spec.parameters.", map[string]any{
		"class":         &p.Class,
		"releaseRef":    &p.ReleaseRef,
		"size":          &p.Size,
		"instances":     &p.Instances,
		"storageSize":   &p.StorageSize,
		"retentionDays": &p.RetentionDays,
		"parameters":    &p.Parameters,
		"overrides":     &overrides,
	}); err != nil {
		return postgresParameters{}, err
	}

	if err := adapter.DecodeFields(overrides, "spec.parameters.overrides.", map[string]any{
		"size":          &p.Overrides.Size,
		"instances":     &p.Overrides.Instances,
		"storageSize":   &p.Overrides.StorageSize,
		"retentionDays": &p.Overrides.RetentionDays,
		"parameters":    &p.Overrides.Parameters,
	}); err != nil {
		return postgresParameters{}, err
	}

	if err := adapter.CheckServerSize(p.Size, p.Overrides.Size); err != nil {
		return postgresParameters{}, err
	}

	if err := adapter.CheckPostgresParameters(p.Parameters, p.Overrides.Parameters); err != nil {
		return postgresParameters{}, err
	}

	return p, nil
}

// postgresServer returns the DatabaseServer to apply for request, and the
// summary items that warn about an input or a value that it does not apply.
func postgresServer(
	request *pluginsv1alpha1.PluginRequest,
	p postgresParameters,
	live adapter.LiveObjects,
) (*v1.DatabaseServer, []pluginsv1alpha1.SummaryItem, error) {
	values := p.merged(p.Overrides)
	name := postgresServerName(request)
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: request.Namespace,
			Labels:    adapter.BackingLabels(request),
		},
		Spec: v1.DatabaseServerSpec{
			Class:      p.Class,
			ReleaseRef: p.ReleaseRef,
			Size:       values.Size,
			Instances:  values.Instances,
			Parameters: values.Parameters,
			Identity: &v1.DatabaseServerIdentity{
				ServiceAccountName: name + pluginstartup.SuffixDatabaseServerAccount,
			},
			DatabaseServerConfig: name,
		},
	}

	storage := &v1.DatabaseServerStorage{Size: values.StorageSize}
	if class := request.Spec.Inputs[pluginstartup.OutputStorageClassName]; class != "" {
		storage.ClassName = &class
	}
	if storage.Size != nil || storage.ClassName != nil {
		server.Spec.Storage = storage
	}

	annotations, err := adapter.DecodeAnnotations(request.Spec.Inputs)
	if err != nil {
		return nil, nil, err
	}
	server.Spec.Identity.ServiceAccountAnnotations = annotations

	var warnings []pluginsv1alpha1.SummaryItem
	if current, ok := adapter.LiveAs[*v1.DatabaseServer](live, adapter.KindDatabaseServer, name); ok {
		warnings = keepLive(server, current)
	}

	var skipped *pluginsv1alpha1.SummaryItem
	server.Spec.PITR, server.Spec.BackupStorage, skipped = postgresPITR(
		request.Spec.Inputs[pluginstartup.OutputObjectStorageConfig], values.RetentionDays,
	)
	if skipped != nil {
		warnings = append(warnings, *skipped)
	}

	return server, warnings, nil
}

// keepLive sets on server each value of the live server current that the API
// server does not let change: the class, the storage class once set, and a
// storage size that is larger or that the request does not set. It returns a
// summary item for each value that it kept over the one that the request asks
// for.
func keepLive(server, current *v1.DatabaseServer) []pluginsv1alpha1.SummaryItem {
	var warnings []pluginsv1alpha1.SummaryItem

	var kept *pluginsv1alpha1.SummaryItem
	server.Spec.Class, kept = adapter.KeepLiveClass(server.Spec.Class, current.Spec.Class)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	storage := &v1.DatabaseServerStorage{}
	if server.Spec.Storage != nil {
		storage = server.Spec.Storage
	}
	live := adapter.LiveStorage(current)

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

func postgresServerName(request *pluginsv1alpha1.PluginRequest) string {
	return request.Spec.ClaimRef.Name + pluginstartup.BackingSuffixDatabaseServer
}

// postgresPITR returns the point-in-time recovery and the backup storage of
// the server for the bucket input and the retention. Both are nil without a
// bucket or without a retention. With only one of the two it also returns
// the summary item that says why it set nothing.
func postgresPITR(
	bucket string,
	retentionDays *int32,
) (*v1.DatabaseServerPITR, *v1.DatabaseServerBackupStorage, *pluginsv1alpha1.SummaryItem) {
	skipped := &pluginsv1alpha1.SummaryItem{
		Label:    "Backup storage",
		Severity: pluginsv1alpha1.SeverityWarning,
	}
	switch {
	case bucket == "" && retentionDays == nil:
		return nil, nil, nil
	case bucket == "":
		skipped.Value = "retentionDays is not used: no bucket was given in the backup storage section"
		return nil, nil, skipped
	case retentionDays == nil:
		skipped.Value = bucket + " is not used: the registration sets no retentionDays"
		return nil, nil, skipped
	}

	return &v1.DatabaseServerPITR{RetentionDays: *retentionDays},
		&v1.DatabaseServerBackupStorage{ObjectStorageRef: bucket},
		nil
}

// postgresDatabase returns the Database of request. It publishes the
// DatabaseConfig <claim>.
func postgresDatabase(request *pluginsv1alpha1.PluginRequest) *v1.Database {
	return &v1.Database{
		ObjectMeta: metav1.ObjectMeta{
			Name:      request.Spec.ClaimRef.Name,
			Namespace: request.Namespace,
			Labels:    adapter.BackingLabels(request),
		},
		Spec: v1.DatabaseSpec{
			ServerRef:      postgresServerName(request),
			DatabaseName:   postgresDatabaseName,
			DatabaseConfig: request.Spec.ClaimRef.Name,
		},
	}
}

// backingComponent returns the component that writes server and database for
// a request in lifecycle, with the cells that hold the live server and the
// Ready condition of the live database once they are read.
func backingComponent(
	server *v1.DatabaseServer,
	database *v1.Database,
	lifecycle pluginbacking.Lifecycle,
) (*component.Component, *concepts.Data[v1.DatabaseServer], *concepts.Data[metav1.Condition], error) {
	serverCell := concepts.NewData[v1.DatabaseServer]("server")
	sb := serverwrapper.NewBuilder(server)
	serverwrapper.ExtractInto(sb, serverCell, func(s v1.DatabaseServer) (v1.DatabaseServer, error) {
		return s, nil
	})
	serverRes, err := sb.Build()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("building the DatabaseServer: %w", err)
	}

	databaseCell := concepts.NewData[metav1.Condition]("database")
	db := dbwrapper.NewBuilder(database)
	dbwrapper.ExtractInto(db, databaseCell, func(d v1.Database) (metav1.Condition, error) {
		return adapter.ReadyOf(d.Status.Conditions), nil
	})
	databaseRes, err := db.Build()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("building the Database: %w", err)
	}

	backing, err := component.NewComponentBuilder().
		WithName("backing").
		WithConditionType(component.ConditionType(v1.ConditionReady)).
		WithResource(serverRes, lifecycle.Options(false)...).
		WithResource(databaseRes, lifecycle.Options(false)...).
		Build()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("building the backing component: %w", err)
	}

	return backing, serverCell, databaseCell, nil
}

// postgresContract returns the DatabaseConfig that the Database of request
// publishes.
func postgresContract(request *pluginsv1alpha1.PluginRequest) (adapter.ContractRef, error) {
	return adapter.StorageContractRef(
		clusterstorage.KindDatabase, adapter.KindDatabaseConfig, request.Spec.ClaimRef.Name,
	)
}

// Cleanup deletes the DatabaseServer and the Database with the Delete
// policy, each only when the request owns it. With the Orphan policy it keeps
// both without the owner reference.
func (Handler) Cleanup(
	request *pluginsv1alpha1.PluginRequest,
	policy pluginsv1alpha1.DeletionPolicy,
	_ adapter.LiveObjects,
) (adapter.Cleanup, error) {
	server := &v1.DatabaseServer{ObjectMeta: metav1.ObjectMeta{
		Name: postgresServerName(request), Namespace: request.Namespace,
	}}
	database := &v1.Database{ObjectMeta: metav1.ObjectMeta{
		Name: request.Spec.ClaimRef.Name, Namespace: request.Namespace,
	}}
	backing, _, _, err := backingComponent(server.DeepCopy(), database.DeepCopy(), pluginbacking.Deleting(policy))
	if err != nil {
		return adapter.Cleanup{}, err
	}

	return adapter.Cleanup{Backing: backing, Remaining: []client.Object{server, database}}, nil
}

// Contracts returns the DatabaseConfig that the Database publishes.
func (Handler) Contracts(request *pluginsv1alpha1.PluginRequest) []adapter.ContractRef {
	if _, err := decodePostgresParameters(request.Spec.Parameters); err != nil {
		return nil
	}

	contract, err := postgresContract(request)
	if err != nil {
		return nil
	}

	return []adapter.ContractRef{contract}
}

// Backing returns the DatabaseServer and the Database.
func (Handler) Backing(request *pluginsv1alpha1.PluginRequest) []adapter.BackingRef {
	return []adapter.BackingRef{
		{Kind: adapter.KindDatabaseServer, Object: &v1.DatabaseServer{ObjectMeta: metav1.ObjectMeta{
			Name: postgresServerName(request), Namespace: request.Namespace,
		}}},
		{Kind: adapter.KindDatabase, Object: &v1.Database{ObjectMeta: metav1.ObjectMeta{
			Name: request.Spec.ClaimRef.Name, Namespace: request.Namespace,
		}}},
	}
}
