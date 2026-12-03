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

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/pgbootstrap"
)

// PostgresSettings reads what PostgreSQL made of the parameters in its
// configuration files.
type PostgresSettings interface {
	// Rejected returns each parameter of names whose value in the
	// configuration files PostgreSQL did not apply, with the cause. It leaves
	// out a parameter whose new value waits for a restart. The server must be
	// reachable as a superuser.
	Rejected(ctx context.Context, conn pgbootstrap.Connection, names []string) (map[string]string, error)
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
// PostgreSQL did not apply, and whether it could look. It looks once, on the
// primary instance, only while the cluster that the server holds is up.
func (r *Reconciler) rejectedParameters(
	ctx context.Context,
	server *components.Server,
	resolved resolvedSpec,
	cluster *component.Component,
) (map[string]string, bool) {
	values := resolved.values
	if len(values.Parameters) == 0 {
		return nil, true
	}
	if values.Suspend || resolved.clusterTaken != "" ||
		cluster.GetCondition(server.DatabaseServer).Status != metav1.ConditionTrue {
		return nil, false
	}

	ctx, cancel := context.WithTimeout(ctx, walTimeout)
	defer cancel()

	log := logf.FromContext(ctx)

	conn, err := r.primaryConnection(ctx, server)
	if err != nil {
		log.V(1).Info("Could not read the parameters of the primary instance", "error", err.Error())
		return nil, false
	}

	rejected, err := r.settings().Rejected(ctx, conn, slices.Sorted(maps.Keys(values.Parameters)))
	if err != nil {
		log.V(1).Info("Could not read the parameters of the primary instance", "error", err.Error())
		return nil, false
	}

	return rejected, true
}

// stageParameters stages ParametersReady and status.parameters. A server
// whose look at PostgreSQL did not happen keeps a ParameterNotApplied that
// stands, because nothing showed that PostgreSQL took the value since.
func stageParameters(
	server *components.Server,
	values components.Resolved,
	notApplied map[string]string,
	looked bool,
) {
	server.Status.Parameters = maps.Clone(values.Parameters)

	standing := meta.FindStatusCondition(server.Status.Conditions, v1.ConditionParametersReady)
	if !looked && len(values.RefusedParameters) == 0 &&
		standing != nil && standing.Reason == v1.ReasonParameterNotApplied {
		return
	}

	condition := components.ParametersCondition(values.RefusedParameters, notApplied)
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
) (map[string]string, error) {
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

	var rejected map[string]string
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
			rejected = map[string]string{}
		}
		rejected[name] = fmt.Sprintf(
			"value %q: %s, and the log of the instance gives the cause", ptr.Deref(setting, ""), *cause,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading the configuration files of %s: %w", conn.Host, err)
	}

	return rejected, nil
}
