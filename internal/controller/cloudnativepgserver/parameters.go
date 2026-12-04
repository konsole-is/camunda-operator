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

package cloudnativepgserver

import (
	"context"
	"fmt"
	"maps"
	"slices"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/pgbootstrap"
)

// PostgresSettings reads what PostgreSQL made of the parameters in its
// configuration files.
type PostgresSettings interface {
	// Read returns the last entry of each parameter of names in the
	// configuration files, and the errors of other lines that can stop a
	// whole file. The server must be reachable as a superuser.
	Read(ctx context.Context, conn pgbootstrap.Connection, names []string) (FileSettings, error)
}

// FileSettings is what the configuration files of PostgreSQL hold.
type FileSettings struct {
	// Parameters holds the last entry of each named parameter that the files
	// set.
	Parameters map[string]components.FileSetting
	// FileErrors are the errors of lines outside the named parameters, each
	// with its file and line. PostgreSQL applies nothing of a file with a line
	// that it cannot read or a name that it does not know.
	FileErrors []string
}

// parametersLook is what one reconcile learned from PostgreSQL about the
// parameters of the cluster.
type parametersLook struct {
	// files is what the configuration files hold. It is nil when the server
	// did not read them.
	files *FileSettings
	// unchecked is why the server did not read them, for ParametersReady.
	unchecked string
	// again says that the server must read them again later, because nothing
	// it watches reports the moment the read can succeed.
	again bool
}

// parametersStage tracks what one reconcile staged of ParametersReady and
// status.parameters, so that every exit of the reconcile stages a true value.
type parametersStage struct {
	// settled are the resolved values once settleParameters ran, and nil
	// before.
	settled *components.Resolved
	staged  bool
}

// settleParameters takes off the resolved values each parameter that the
// cluster must not carry: a value that PostgreSQL did not apply before and
// that the server still asks for, and a parameter that CloudNativePG refuses.
// It keeps the records of the provider state that still hold, and gives stage
// the values, so that an exit before the check still reports what is known.
func (r *Reconciler) settleParameters(
	ctx context.Context,
	server *components.Server,
	resolved *resolvedSpec,
	stage *parametersStage,
) {
	server.RejectedParameters = resolved.values.HoldRejectedParameters(server.RejectedParameters)
	r.refuseProviderParameters(ctx, server, resolved)
	stage.settled = &resolved.values
}

// refuseProviderParameters takes the parameters that CloudNativePG refuses
// off the resolved values, so that the cluster applies with the rest. It asks
// with a dry run of the apply that the cluster component makes, so the answer
// comes from the CloudNativePG that runs. The dry run changes nothing.
//
// Only a refusal of a parameter changes the values. Any other answer leaves
// them as they are, and the apply of the cluster component reports it. A
// cluster that does not render fails that apply the same way.
func (r *Reconciler) refuseProviderParameters(
	ctx context.Context,
	server *components.Server,
	resolved *resolvedSpec,
) {
	if len(resolved.values.Parameters) == 0 {
		return
	}

	err := r.dryRunCluster(ctx, server, *resolved)
	refused := components.RefusedParameters(err)
	if err != nil && len(refused) == 0 {
		logf.FromContext(ctx).V(1).Info("Could not check the parameters of the cluster", "error", err.Error())
	}

	resolved.values.RefuseParameters(refused)
}

// dryRunCluster applies the cluster of the resolved values as a dry run, with
// the owner and the field manager of the cluster component, and returns the
// answer.
func (r *Reconciler) dryRunCluster(ctx context.Context, server *components.Server, resolved resolvedSpec) error {
	cluster, err := components.ClusterPreview(
		server, resolved.values, resolved.requested, resolved.archive, resolved.archiveTaken,
	)
	if err != nil {
		return fmt.Errorf("rendering the cluster: %w", err)
	}
	if err := ctrl.SetControllerReference(server.DatabaseServer, cluster, r.Scheme); err != nil {
		return fmt.Errorf("setting the owner of the cluster: %w", err)
	}
	cluster.SetGroupVersionKind(cnpgv1.SchemeGroupVersion.WithKind("Cluster"))

	//nolint:staticcheck // the repository applies through the deprecated client.Apply patch
	return r.componentClient.Patch(
		ctx, cluster, client.Apply, client.ForceOwnership, client.DryRunAll,
		client.FieldOwner(clusterFieldManager(server)),
	)
}

// clusterFieldManager returns the field manager of the apply of the cluster
// component. ocf names it <kind>/<component>/<owner UID>. A dry run with the
// same manager answers for the object that the real apply leaves.
func clusterFieldManager(server *components.Server) string {
	return server.GetKind() + "/" + components.ClusterComponentName + "/" + string(server.UID)
}

// lookAtParameters reads the configuration files of the primary instance for
// the parameters of the cluster, once, while the cluster that the server holds
// is up. A cluster with no parameter needs no read.
func (r *Reconciler) lookAtParameters(
	ctx context.Context,
	server *components.Server,
	resolved resolvedSpec,
	cluster *component.Component,
) parametersLook {
	values := resolved.values
	switch {
	case len(values.Parameters) == 0:
		return parametersLook{files: &FileSettings{}}
	case values.Suspend:
		return parametersLook{
			unchecked: "The instances are suspended, so the server cannot ask PostgreSQL about its parameters.",
		}
	case resolved.clusterTaken != "":
		return parametersLook{unchecked: "Another owner holds the cluster of the server. ClusterReady names it."}
	case cluster.GetCondition(server.DatabaseServer).Status != metav1.ConditionTrue:
		return parametersLook{
			unchecked: "The server asks PostgreSQL about its parameters once ClusterReady is True.",
		}
	}

	ctx, cancel := context.WithTimeout(ctx, walTimeout)
	defer cancel()

	conn, err := r.primaryConnection(ctx, server)
	if err != nil {
		return notAnswered(ctx, err)
	}

	files, err := r.settings().Read(ctx, conn, slices.Sorted(maps.Keys(values.Parameters)))
	if err != nil {
		return notAnswered(ctx, err)
	}

	return parametersLook{files: &files}
}

// notAnswered logs a read of the primary instance that failed, and returns
// the look that asks for another read.
func notAnswered(ctx context.Context, err error) parametersLook {
	logf.FromContext(ctx).V(1).Info("Could not read the parameters of the primary instance", "error", err.Error())

	return parametersLook{
		unchecked: "The primary instance did not answer the question about the parameters. The server asks again.",
		again:     true,
	}
}

// stage stages status.parameters and ParametersReady from the resolved values,
// what the look at PostgreSQL found, and applied, the parameters that the
// cluster component applied in this pass. status.parameters changes only when
// applied is set. stage records each value that the files show as not
// applied in the provider state of the server. It reports whether the server
// must look again later, because PostgreSQL has not confirmed the current
// values yet.
func (p *parametersStage) stage(
	server *components.Server,
	values components.Resolved,
	applied *concepts.Data[map[string]string],
	look parametersLook,
) bool {
	p.staged = true

	if parameters, ok := applied.Get(); ok {
		server.Status.Parameters = parameters
	}

	unchecked, again := look.unchecked, look.again
	var fileErrors []string
	if look.files != nil {
		rejected, written := components.CheckFileSettings(values.Parameters, look.files.Parameters)
		fileErrors = look.files.FileErrors
		server.RejectedParameters = values.RejectParameters(server.RejectedParameters, rejected)
		values.RestartParameters = components.WaitingForRestart(values.Parameters, look.files.Parameters)
		// A rejected value comes off the cluster on the next pass. Nothing that
		// the server watches reports new files or a restart of PostgreSQL.
		again = again || len(rejected) > 0 || !written || len(values.RestartParameters) > 0
		if !written {
			unchecked = "CloudNativePG has not written the current parameters for PostgreSQL yet. " +
				"The server asks again."
		}
	}

	setParametersReady(server, components.ParametersCondition(values, fileErrors, unchecked))

	return again
}

// finish stages ParametersReady when the reconcile stopped before stage.
// Once settleParameters ran, the refusals that it found still stand, and only
// the look at PostgreSQL is missing. status.parameters keeps what the last
// pass gave the provider, because this pass applied nothing.
func (p *parametersStage) finish(server *components.Server) {
	if p.staged {
		return
	}

	condition := components.ParametersNotCheckedCondition()
	if p.settled != nil {
		condition = components.ParametersCondition(*p.settled, nil, condition.Message)
	}
	setParametersReady(server, condition)
}

// setParametersReady stages condition on server, with a message that the CRD
// can store.
func setParametersReady(server *components.Server, condition metav1.Condition) {
	condition.Message = conditions.BoundMessage(condition.Message)
	condition.ObservedGeneration = server.Generation
	meta.SetStatusCondition(&server.Status.Conditions, condition)
}

// settings returns the reader of the PostgreSQL settings of the reconciler.
func (r *Reconciler) settings() PostgresSettings {
	if r.Settings != nil {
		return r.Settings
	}

	return primarySettings{}
}

// primarySettings is the production PostgresSettings over pgx.
type primarySettings struct{}

// fileSettingsQuery reads the last entry of each named parameter in the
// configuration files, and of each other line with an error. PostgreSQL
// applies the last entry of a name, and nothing of a file with a line that it
// cannot read or a name that it does not know. pending_restart is still false
// before a reload, so the query reads the context.
const fileSettingsQuery = `SELECT DISTINCT ON (f.name) f.name, f.setting, f.error,
       COALESCE(s.context = 'postmaster', false), f.sourcefile, f.sourceline
  FROM pg_catalog.pg_file_settings f
  LEFT JOIN pg_catalog.pg_settings s ON s.name = f.name
 WHERE f.name = ANY($1) OR f.error IS NOT NULL
 ORDER BY f.name, f.seqno DESC`

// Read implements PostgresSettings.
func (primarySettings) Read(
	ctx context.Context,
	conn pgbootstrap.Connection,
	names []string,
) (FileSettings, error) {
	db, err := pgbootstrap.Open(ctx, conn, maintenanceDatabase)
	if err != nil {
		return FileSettings{}, err
	}
	defer func() { _ = db.Close(context.Background()) }()

	rows, err := db.Query(ctx, fileSettingsQuery, names)
	if err != nil {
		return FileSettings{}, fmt.Errorf("reading the configuration files of %s: %w", conn.Host, err)
	}
	defer rows.Close()

	files := FileSettings{Parameters: map[string]components.FileSetting{}}
	for rows.Next() {
		var name, setting, cause, file *string
		var line *int32
		var restartOnly bool
		if err := rows.Scan(&name, &setting, &cause, &restartOnly, &file, &line); err != nil {
			return FileSettings{}, fmt.Errorf("reading the configuration files of %s: %w", conn.Host, err)
		}

		requested := name != nil && slices.Contains(names, *name)
		switch {
		case !requested && (cause == nil || restartOnly):
			continue
		case !requested:
			files.FileErrors = append(files.FileErrors, fileError(name, cause, file, line))
			continue
		}

		entry := components.FileSetting{Value: ptr.Deref(setting, ""), RestartOnly: restartOnly}
		if cause != nil {
			entry.Error = *cause + ", and the log of the instance gives the cause"
		}
		files.Parameters[*name] = entry
	}

	if err := rows.Err(); err != nil {
		return FileSettings{}, fmt.Errorf("reading the configuration files of %s: %w", conn.Host, err)
	}

	return files, nil
}

// fileError returns an entry of FileErrors: the file and the line, the name
// when the line has one, and the error.
func fileError(name, cause, file *string, line *int32) string {
	where := fmt.Sprintf("%s line %d", ptr.Deref(file, "a configuration file"), ptr.Deref(line, 0))
	if name != nil {
		where += " (" + *name + ")"
	}

	return where + ": " + ptr.Deref(cause, "")
}
