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
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/pgbootstrap"
)

// PostgresSettings reads what PostgreSQL made of the parameters in its
// configuration files.
type PostgresSettings interface {
	// Rejected returns each parameter of names whose value in the
	// configuration files PostgreSQL did not apply, with that value and the
	// cause. It leaves out a parameter whose new value waits for a restart.
	// The server must be reachable as a superuser.
	Rejected(
		ctx context.Context,
		conn pgbootstrap.Connection,
		names []string,
	) (map[string]components.RejectedParameter, error)
}

// parametersStage tracks whether one reconcile staged ParametersReady and
// status.parameters, so that every exit of the reconcile stages a true value.
type parametersStage struct {
	staged bool
}

// settleParameters takes off the resolved values each parameter that the
// cluster must not carry: a value that PostgreSQL did not apply before and
// that the server still asks for, and a parameter that CloudNativePG refuses.
// It keeps the records of the provider state that still hold.
func (r *Reconciler) settleParameters(
	ctx context.Context,
	server *components.Server,
	resolved *resolvedSpec,
) {
	server.RejectedParameters = resolved.values.HoldRejectedParameters(server.RejectedParameters)
	r.refuseProviderParameters(ctx, server, resolved)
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

// rejectedParameters returns each parameter of the cluster whose value
// PostgreSQL did not apply, with that value, and why it could not look. The
// reason is empty when it looked, and when the cluster carries no parameter.
// It looks once, on the primary instance, only while the cluster that the
// server holds is up.
func (r *Reconciler) rejectedParameters(
	ctx context.Context,
	server *components.Server,
	resolved resolvedSpec,
	cluster *component.Component,
) (map[string]components.RejectedParameter, string) {
	values := resolved.values
	switch {
	case len(values.Parameters) == 0:
		return nil, ""
	case values.Suspend:
		return nil, "The instances are suspended, so the server cannot ask PostgreSQL about its parameters."
	case resolved.clusterTaken != "":
		return nil, "Another owner holds the cluster of the server. ClusterReady names it."
	case cluster.GetCondition(server.DatabaseServer).Status != metav1.ConditionTrue:
		return nil, "The server asks PostgreSQL about its parameters once ClusterReady is True."
	}

	ctx, cancel := context.WithTimeout(ctx, walTimeout)
	defer cancel()

	conn, err := r.primaryConnection(ctx, server)
	if err != nil {
		return nil, notAnswered(ctx, err)
	}

	rejected, err := r.settings().Rejected(ctx, conn, slices.Sorted(maps.Keys(values.Parameters)))
	if err != nil {
		return nil, notAnswered(ctx, err)
	}

	return rejected, ""
}

// notAnswered logs a look at the primary instance that failed, and returns the
// message of ParametersReady for it.
func notAnswered(ctx context.Context, err error) string {
	logf.FromContext(ctx).V(1).Info("Could not read the parameters of the primary instance", "error", err.Error())

	return "The primary instance did not answer the question about the parameters. The server asks again."
}

// stage stages status.parameters and ParametersReady from the resolved values,
// what the look at PostgreSQL found, and why it could not look. It records
// each value that the look found as not applied in the provider state of the
// server. It reports whether the parameters changed in this pass, so a later
// look can read what CloudNativePG writes after the apply.
func (p *parametersStage) stage(
	server *components.Server,
	values components.Resolved,
	found map[string]components.RejectedParameter,
	unchecked string,
) bool {
	p.staged = true

	// A value in the files that is not the one the cluster carries now is
	// from before this apply. The next look reads the new one.
	current := map[string]string{}
	for name, record := range found {
		if values.Parameters[name] == record.Value {
			current[name] = record.Cause
		}
	}
	server.RejectedParameters = values.RejectParameters(server.RejectedParameters, current)

	changed := !maps.Equal(server.Status.Parameters, values.Parameters) || len(current) > 0
	server.Status.Parameters = maps.Clone(values.Parameters)

	condition := components.ParametersCondition(values, unchecked)
	condition.ObservedGeneration = server.Generation
	meta.SetStatusCondition(&server.Status.Conditions, condition)

	return changed
}

// finish stages ParametersReady as not checked when the reconcile stopped
// before stage. status.parameters keeps what the last pass gave the provider,
// because this pass applied nothing.
func (p *parametersStage) finish(server *components.Server) {
	if p.staged {
		return
	}

	condition := components.ParametersNotCheckedCondition()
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

// rejectedSettingsQuery reads the last entry of each named parameter in the
// configuration files. PostgreSQL applies the last entry of a name.
// pg_file_settings marks an entry that it did not apply with an error, also
// when the new value of a parameter only waits for a restart, so
// pending_restart tells the two apart.
const rejectedSettingsQuery = `SELECT DISTINCT ON (f.name) f.name, f.setting, f.error,
       COALESCE(s.pending_restart, false)
  FROM pg_catalog.pg_file_settings f
  LEFT JOIN pg_catalog.pg_settings s ON s.name = f.name
 WHERE f.name = ANY($1)
 ORDER BY f.name, f.seqno DESC`

// Rejected implements PostgresSettings.
func (primarySettings) Rejected(
	ctx context.Context,
	conn pgbootstrap.Connection,
	names []string,
) (map[string]components.RejectedParameter, error) {
	db, err := pgbootstrap.Open(ctx, conn, maintenanceDatabase)
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close(context.Background()) }()

	rows, err := db.Query(ctx, rejectedSettingsQuery, names)
	if err != nil {
		return nil, fmt.Errorf("reading the configuration files of %s: %w", conn.Host, err)
	}
	defer rows.Close()

	var rejected map[string]components.RejectedParameter
	for rows.Next() {
		var name string
		var setting, cause *string
		var pendingRestart bool
		if err := rows.Scan(&name, &setting, &cause, &pendingRestart); err != nil {
			return nil, fmt.Errorf("reading the configuration files of %s: %w", conn.Host, err)
		}
		if cause == nil || pendingRestart {
			continue
		}
		if rejected == nil {
			rejected = map[string]components.RejectedParameter{}
		}
		rejected[name] = components.RejectedParameter{
			Value: ptr.Deref(setting, ""),
			Cause: *cause + ", and the log of the instance gives the cause",
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading the configuration files of %s: %w", conn.Host, err)
	}

	return rejected, nil
}
