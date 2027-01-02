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

// Package cloudnativepg renders the resources of a DatabaseServer of the
// CloudNativePG controller. It resolves the server, the settings of its class,
// and its release to one value, and assembles the ocf components: the
// CloudNativePG cluster and its ServiceAccount, the continuous archive, the
// published DatabaseServerConfig, and the optional PodMonitor. Apart from
// ResolveSettings, everything here is pure: spec in, resources out, no API
// calls. The controller in internal/controller drives it.
package cloudnativepg

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/serviceaccount"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
	"github.com/konsole-is/camunda-operator/pkg/scheduling"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/cnpgcluster"
)

const (
	// BarmanPluginName is the CNPG-I plugin that writes the archive. The
	// in-tree spec.backup.barmanObjectStore is deprecated and goes away in
	// CloudNativePG 1.31, so the operator never uses it.
	BarmanPluginName = "barman-cloud.cloudnative-pg.io"
	// CNPGClusterNameLabel is the label that CloudNativePG puts on every
	// object of a cluster, with the cluster name as its value. The PodMonitor
	// selects the instance pods by it, and the controller finds the data
	// volumes by it.
	CNPGClusterNameLabel = "cnpg.io/cluster"
	// PostgresPort is the port every PostgreSQL instance listens on.
	PostgresPort = 5432
	// MetricsPortName is the port of an instance pod that serves the
	// Prometheus metrics of CloudNativePG.
	MetricsPortName = "metrics"
	// SuperuserUsernameKey and SuperuserPasswordKey are the keys of the
	// superuser Secret that CloudNativePG writes.
	SuperuserUsernameKey = "username"
	SuperuserPasswordKey = "password"
	// InitialVersionAnnotation and InitialVersionExplicitAnnotation preserve the
	// original choice on the cluster if the server loses status during bootstrap.
	InitialVersionAnnotation         = "camunda.io/initial-postgres-version"
	InitialVersionExplicitAnnotation = "camunda.io/initial-postgres-version-explicit"
	// ConfirmedVersionAnnotation records the last observed major for comparison with the live data after status loss.
	ConfirmedVersionAnnotation = "camunda.io/confirmed-postgres-version"
	// RequestedStorageSizeAnnotation and RequestedWALStorageSizeAnnotation
	// are the annotations of the CloudNativePG cluster that carry the volume
	// sizes that the server asks for. The cluster keeps a larger volume
	// that is already there, so this is where the requested sizes are
	// visible. The empty value asks for no write-ahead log volume.
	RequestedStorageSizeAnnotation    = "camunda.io/requested-storage-size"
	RequestedWALStorageSizeAnnotation = "camunda.io/requested-wal-storage-size"
	// ClusterComponentName is the name of the component that ClusterComponent
	// builds. ocf names the field manager of its apply after it.
	ClusterComponentName = "cluster"
)

const (
	// componentLabel is the labels.ComponentKey value on everything that a
	// DatabaseServer manages.
	componentLabel = "postgres"
	// readWriteServiceSuffix appended to the cluster name yields the Service
	// that CloudNativePG points at the primary instance.
	readWriteServiceSuffix = "-rw"
	// superuserSecretSuffix appended to the cluster name yields the Secret
	// that CloudNativePG writes the superuser credentials to.
	superuserSecretSuffix = "-superuser"
	// serviceAccountSuffix appended to the server name yields the
	// ServiceAccount of the instance pods of a server that names none.
	serviceAccountSuffix = "-postgres"
)

// ClusterData holds the values that the cluster component reads off the
// cluster that it applied.
type ClusterData struct {
	SystemIdentifier *concepts.Data[string]
	Applied          *concepts.Data[map[string]string]
}

// RequestedStorage is the volume sizes that the server asks for, before
// the controller raises them to the volumes that are already there. A nil WAL
// asks for no write-ahead log volume.
type RequestedStorage struct {
	Data *resource.Quantity
	WAL  *resource.Quantity
}

// annotations returns the annotations that carry r on the cluster.
func (r RequestedStorage) annotations() map[string]string {
	annotations := map[string]string{RequestedWALStorageSizeAnnotation: ""}
	if r.Data != nil {
		annotations[RequestedStorageSizeAnnotation] = r.Data.String()
	}
	if r.WAL != nil {
		annotations[RequestedWALStorageSizeAnnotation] = r.WAL.String()
	}

	return annotations
}

// ClusterComponent builds the cluster component from the resolved values:
// the ServiceAccount of the instance pods and the CloudNativePG cluster that
// runs the PostgreSQL instances. spec.suspend suspends the component, which
// hibernates the cluster and keeps its volumes.
//
// The returned data cells are set only when the component applied the
// cluster. SystemIdentifier holds the PostgreSQL system identifier that
// CloudNativePG reports, empty until it has detected one. Check it against
// the saved identity. Applied holds the parameters that the applied cluster
// carries.
//
// blocked is why a cluster of that name is not this component's to apply, from
// ClusterTakenMessage or RecoveryHoldsClusterMessage, and it is empty when the
// name is the component's. A guard blocks the apply while it is set, and a
// taken name is reported by the caller as v1.ReasonClusterTaken.
//
// A blocked component is never suspended, whatever spec.suspend says. ocf
// decides suspension before it reaches any guard, and a suspended component
// applies the hibernation of every resource it holds, so a server suspended on
// a name it does not own would stop the database behind that name. Staying on
// the running path is what puts the guard in front of the apply, and
// ClusterReady then names the holder rather than reporting Suspended, which is
// the truth: the server suspended nothing, because the cluster is not its.
//
// BlockOnForeignController covers the same ground on the suspension path, but
// only for a cluster another owner controls. The guard is what covers a
// cluster that nothing controls, and a rollback whose cluster is gone.
//
// archiveTaken is why the ObjectStore that describes the archive is not this
// server's, from ArchiveTakenMessage, and it is empty when that name is the
// server's. The cluster then carries no archive plugin: the entry names that
// ObjectStore, and a cluster that keeps it writes its write-ahead log into the
// bucket of whoever holds the name.
//
// requested is what the server asked for before the controller kept the
// larger volumes. The cluster carries it in RequestedStorageSizeAnnotation and
// RequestedWALStorageSizeAnnotation.
//
// gracePeriod is how long the cluster may take to become ready before
// ClusterReady reports Degraded or Down. Zero keeps the progress reason.
func ClusterComponent(
	server *Server,
	values Resolved,
	requested RequestedStorage,
	archive *ArchiveStorage,
	archiveTaken string,
	blocked string,
	gracePeriod time.Duration,
) (*component.Component, ClusterData, error) {
	data := ClusterData{
		SystemIdentifier: concepts.NewData[string]("postgres-system-identifier"),
		Applied:          concepts.NewData[map[string]string]("postgres-applied-parameters"),
	}

	account, err := serviceaccount.NewBuilder(serviceAccount(server, values, archive)).Build()
	if err != nil {
		return nil, ClusterData{}, err
	}

	builder := clusterBuilder(server, values, requested, archive, archiveTaken).
		WithGuard(ownedchild.TakenGuard[cnpgv1.Cluster](blocked))
	cnpgcluster.ExtractInto(builder, data.SystemIdentifier, func(c cnpgv1.Cluster) (string, error) {
		return c.Status.SystemID, nil
	})
	// The values of this render, not the ones the API server returns: another
	// field manager can write parameters of its own on the cluster.
	cnpgcluster.ExtractInto(builder, data.Applied, func(cnpgv1.Cluster) (map[string]string, error) {
		return maps.Clone(values.Parameters), nil
	})

	postgres, err := builder.Build()
	if err != nil {
		return nil, ClusterData{}, err
	}

	comp, err := component.NewComponentBuilder().
		WithName(ClusterComponentName).
		WithConditionType(v1.ConditionClusterReady).
		// CloudNativePG does not start a cluster whose ServiceAccount is
		// missing, so the account goes first.
		WithResource(keptServiceAccount{account}, component.BlockOnForeignController()).
		WithResource(postgres, component.BlockOnForeignController()).
		WithGracePeriod(gracePeriod).
		Suspend(values.Suspend && blocked == "").
		Build()
	if err != nil {
		return nil, ClusterData{}, err
	}

	return comp, data, nil
}

// clusterBuilder returns the builder of the CloudNativePG cluster that
// ClusterComponent applies, with its mutations and without its guard.
func clusterBuilder(
	server *Server,
	values Resolved,
	requested RequestedStorage,
	archive *ArchiveStorage,
	archiveTaken string,
) *cnpgcluster.Builder {
	return cnpgcluster.NewBuilder(cluster(server, values, requested)).
		WithMutation(clusterMutations(server, values, archive, archiveTaken)...)
}

// ClusterPreview returns the CloudNativePG cluster that ClusterComponent
// applies for the same arguments, without the owner reference and without
// the changes of a suspension.
func ClusterPreview(
	server *Server,
	values Resolved,
	requested RequestedStorage,
	archive *ArchiveStorage,
	archiveTaken string,
) (*cnpgv1.Cluster, error) {
	built, err := clusterBuilder(server, values, requested, archive, archiveTaken).Build()
	if err != nil {
		return nil, err
	}

	preview, err := built.Preview()
	if err != nil {
		return nil, err
	}

	cluster, ok := preview.(*cnpgv1.Cluster)
	if !ok {
		return nil, fmt.Errorf("the preview of the cluster is a %T", preview)
	}

	return cluster, nil
}

// keptServiceAccount is the ServiceAccount resource, applied while the
// component is suspended too. ocf applies only a Suspendable resource then,
// and CloudNativePG reads the account before it hibernates a cluster, so a
// server created suspended would never reach Suspended without it.
type keptServiceAccount struct {
	*serviceaccount.Resource
}

// DeleteOnSuspend keeps the account.
func (keptServiceAccount) DeleteOnSuspend() bool { return false }

// Suspend changes nothing on the account.
func (keptServiceAccount) Suspend() error { return nil }

// SuspensionStatus reports the account suspended once it is applied.
func (keptServiceAccount) SuspensionStatus() (concepts.SuspensionStatusWithReason, error) {
	return concepts.SuspensionStatusWithReason{
		Status: concepts.SuspensionStatusSuspended,
		Reason: "The ServiceAccount stays applied.",
	}, nil
}

// serviceAccount renders the ServiceAccount of the instance pods. Its
// annotations are the identity of the archive bucket with the annotations of
// identity.serviceAccountAnnotations layered over it, so a value the user states wins over
// the derived one on the same key.
func serviceAccount(
	server *Server,
	values Resolved,
	archive *ArchiveStorage,
) *corev1.ServiceAccount {
	user := values.ServiceAccountAnnotations

	// Not labels.Merge: that helper lets the operator win, because selectors
	// depend on operator labels. Here the user wins, so an identity stated on
	// the server overrides the one derived from the bucket.
	var annotations map[string]string
	if derived := archive.identityAnnotations(); len(derived) > 0 || len(user) > 0 {
		annotations = make(map[string]string, len(derived)+len(user))
		maps.Copy(annotations, derived)
		maps.Copy(annotations, user)
	}

	return &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:        values.ServiceAccountName,
			Namespace:   server.Namespace,
			Labels:      managedLabels(server),
			Annotations: annotations,
		},
	}
}

// ServiceAccountCarries reports whether account carries every annotation that
// the cluster component renders on it for server.
func ServiceAccountCarries(
	account *corev1.ServiceAccount,
	server *Server,
	values Resolved,
	archive *ArchiveStorage,
) bool {
	for key, value := range serviceAccount(server, values, archive).Annotations {
		if account.Annotations[key] != value {
			return false
		}
	}

	return true
}

// ServiceAccountName returns the ServiceAccount of the instance pods of
// server: identity.serviceAccountName, else <server name>-postgres. Every
// CloudNativePG cluster of the server runs under it, the one a rollback
// builds too, so a workload identity that names it keeps working through a
// rollback.
func ServiceAccountName(server *v1.DatabaseServer) string {
	if identity := server.Spec.Identity; identity != nil && identity.ServiceAccountName != "" {
		return identity.ServiceAccountName
	}

	return server.Name + serviceAccountSuffix
}

// cluster renders the baseline for both new and recovered clusters.
// clusterMutations adds the optional settings.
func cluster(
	server *Server,
	values Resolved,
	requested RequestedStorage,
) *cnpgv1.Cluster {
	annotations := requested.annotations()
	if server.Status.InitialVersion != "" {
		annotations[InitialVersionAnnotation] = server.Status.InitialVersion
		annotations[InitialVersionExplicitAnnotation] = strconv.FormatBool(server.Status.InitialVersionExplicit)
	}
	if server.Status.Version != "" {
		annotations[ConfirmedVersionAnnotation] = server.Status.Version
	}

	return &cnpgv1.Cluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:        ClusterName(server),
			Namespace:   server.Namespace,
			Labels:      managedLabels(server),
			Annotations: annotations,
		},
		Spec: cnpgv1.ClusterSpec{
			Instances:          int(values.Instances),
			ImageName:          values.ImageRepository + ":" + values.Version,
			ServiceAccountName: values.ServiceAccountName,
			// CloudNativePG writes <cluster>-superuser and keeps the password
			// of the postgres user in step with it. Without this it blanks
			// that password, and the contract would name a Secret that grants
			// nothing.
			EnableSuperuserAccess: new(true),
			// CloudNativePG appends a catch-all host rule after these rules.
			// Physical replication has no database, so it needs its own rule.
			PostgresConfiguration: cnpgv1.PostgresConfiguration{
				PgHBA: []string{
					"hostnossl all all all reject",
					"hostnossl replication all all reject",
				},
			},
			StorageConfiguration: cnpgv1.StorageConfiguration{
				Size:         values.StorageSize.String(),
				StorageClass: values.StorageClassName,
			},
			// CloudNativePG copies this onto every object it creates for the
			// cluster: the instance pods, the volume claims, and the
			// services. It is what lets an extension discover them.
			InheritedMetadata: &cnpgv1.EmbeddedObjectMetadata{
				Labels:      labels.Merge(values.PodLabels, discoveryLabels(server)),
				Annotations: values.PodAnnotations,
			},
		},
	}
}

// ClusterName returns the name of the CloudNativePG cluster that backs the
// server: the one status records, or the name of the server before the first
// reconcile. A recovery replaces the cluster with one under a new name, so
// every caller derives names from this rather than from server.Name.
func ClusterName(server *Server) string {
	if server.Cluster != "" {
		return server.Cluster
	}

	return server.Name
}

// managedLabels returns the labels of a resource that the operator applies for
// server.
func managedLabels(server *Server) map[string]string {
	return labels.Managed(labels.DatabaseServer(server.Name), componentLabel)
}

// discoveryLabels returns the labels of the pods, volumes, and services that
// CloudNativePG creates for the cluster. They carry the owner and component,
// so an extension can discover them, but not the manager label: CloudNativePG
// manages those objects.
func discoveryLabels(server *Server) map[string]string {
	return labels.Discovery(labels.DatabaseServer(server.Name), componentLabel)
}

// clusterMutations layers the optional concerns of the values onto the
// baseline cluster. Each mutation is gated on its field.
func clusterMutations(
	server *Server,
	values Resolved,
	archive *ArchiveStorage,
	archiveTaken string,
) []cnpgcluster.Mutation {
	return []cnpgcluster.Mutation{
		{
			Name:    "InstanceResources",
			Feature: feature.NewBooleanGate(values.Resources != nil),
			Mutate: func(m *cnpgcluster.Mutator) error {
				m.Edit(func(c *cnpgv1.Cluster) error {
					c.Spec.Resources = *values.Resources
					return nil
				})
				return nil
			},
		},
		{
			Name:    "WriteAheadLogVolume",
			Feature: feature.NewBooleanGate(values.WALStorageSize != nil),
			Mutate: func(m *cnpgcluster.Mutator) error {
				m.Edit(func(c *cnpgv1.Cluster) error {
					c.Spec.WalStorage = &cnpgv1.StorageConfiguration{
						Size:         values.WALStorageSize.String(),
						StorageClass: values.StorageClassName,
					}
					return nil
				})
				return nil
			},
		},
		{
			Name:    "SchedulingConstraints",
			Feature: feature.NewBooleanGate(values.Scheduling != nil),
			Mutate: func(m *cnpgcluster.Mutator) error {
				m.Edit(func(c *cnpgv1.Cluster) error {
					// The discovery labels do not fit here. The cluster of a
					// recovery shares them with the one that it replaces, and
					// the Jobs that create the volumes do not carry them.
					constraints := scheduling.ForPods(
						values.Scheduling, map[string]string{CNPGClusterNameLabel: c.Name},
					)
					c.Spec.Affinity.Tolerations = constraints.Tolerations
					c.Spec.TopologySpreadConstraints = constraints.TopologySpreadConstraints
					if constraints.Affinity == nil {
						return nil
					}

					c.Spec.Affinity.NodeAffinity = constraints.Affinity.NodeAffinity
					c.Spec.Affinity.AdditionalPodAffinity = constraints.Affinity.PodAffinity
					if constraints.Affinity.PodAntiAffinity != nil {
						// CloudNativePG adds a rule for separate nodes, and it
						// keeps that rule beside the additional ones.
						c.Spec.Affinity.EnablePodAntiAffinity = new(false)
						c.Spec.Affinity.AdditionalPodAntiAffinity = constraints.Affinity.PodAntiAffinity
					}
					return nil
				})
				return nil
			},
		},
		{
			// The gate reads the spec, not the resolved bucket. The entry
			// needs neither, and a bucket that stops resolving under a
			// suspended server must not take the archive off the cluster.
			//
			// An ObjectStore of that name that another owner controls does
			// take it off. The entry carries that name, so a cluster that
			// keeps it archives into the bucket, and under the credentials,
			// of whoever holds the name.
			Name:    "ContinuousArchive",
			Feature: feature.NewBooleanGate(values.Archive != nil && archiveTaken == ""),
			Mutate: func(m *cnpgcluster.Mutator) error {
				m.Edit(func(c *cnpgv1.Cluster) error {
					c.Spec.Plugins = []cnpgv1.PluginConfiguration{archivePlugin(server)}
					return nil
				})
				return nil
			},
		},
		{
			Name:    "PostgresParameters",
			Feature: feature.NewBooleanGate(len(values.Parameters) > 0),
			Mutate: func(m *cnpgcluster.Mutator) error {
				m.Edit(func(c *cnpgv1.Cluster) error {
					c.Spec.PostgresConfiguration.Parameters = maps.Clone(values.Parameters)
					return nil
				})
				return nil
			},
		},
		{
			Name:    "AzureWorkloadIdentity",
			Feature: feature.NewBooleanGate(len(archive.podLabels()) > 0),
			Mutate: func(m *cnpgcluster.Mutator) error {
				m.Edit(func(c *cnpgv1.Cluster) error {
					c.Spec.InheritedMetadata.Labels = labels.Merge(
						c.Spec.InheritedMetadata.Labels, archive.podLabels(),
					)
					return nil
				})
				return nil
			},
		},
	}
}

// ReadWriteHost returns the in-cluster address of the primary instance, the
// host that the published contract carries.
func ReadWriteHost(server *Server) string {
	return ClusterName(server) + readWriteServiceSuffix + "." + server.Namespace + ".svc"
}

// ClusterFromReadWriteHost returns the CloudNativePG cluster that host names,
// or the empty string when host is not an address of this server. It is the
// inverse of ReadWriteHost: the published contract is the record of which
// cluster the server runs from, so a server whose status was lost reads it
// back from the contract it published.
func ClusterFromReadWriteHost(server *Server, host string) string {
	suffix := readWriteServiceSuffix + "." + server.Namespace + ".svc"
	name, found := strings.CutSuffix(host, suffix)
	if !found {
		return ""
	}

	return name
}

// ClusterTakenMessage says that a CloudNativePG cluster of the name the server
// derives is not the server's to write, and what to do about it. holder is the
// owner that controls that cluster, and it is nil when nothing controls it.
// The guard of the cluster and the ClusterReady condition of the server both
// read it, so the reason a user acts on is written once.
//
// A cluster with no controller is refused, the way a contract of the same
// shape is. The cluster holds a database, the apply rewrites its spec and
// makes it a child of this server, and deleting the server then deletes data
// the server never built.
func ClusterTakenMessage(name string, holder *metav1.OwnerReference) string {
	controller := "no owner controls it"
	if holder != nil {
		controller = fmt.Sprintf("%s %q controls it", holder.Kind, holder.Name)
	}

	return fmt.Sprintf(
		"CloudNativePG cluster %q already exists and %s. It holds a database this server did "+
			"not build, so the server writes nothing on it, publishes no contract, and takes "+
			"no base backup of it. The archive the server wrote before and its history stay. "+
			"Remove that cluster, or give this server a name of its own.",
		name, controller,
	)
}

// RecoveryHoldsClusterMessage says that the cluster the server cut over to is
// gone and that the rollback, not this component, decides what happens next.
//
// The component renders the same name once the server records it as its
// cluster. An apply
// that creates the object again makes the removal invisible: the next look
// reads the cluster the component just built, waits for a probe of a database
// nothing recovered, and the rollback never ends. The object it builds carries
// no bootstrap either, so it is an empty database under the recovered name.
func RecoveryHoldsClusterMessage(name string) string {
	return fmt.Sprintf(
		"CloudNativePG cluster %q is gone and a rollback of this server was running on it. "+
			"The rollback is abandoned on the next look, and the server goes back to the "+
			"cluster it came from.",
		name,
	)
}

// superuserSecretRef returns a read-only reference to the Secret that
// CloudNativePG writes the superuser credentials to, for a component that must
// wait until that Secret exists.
func superuserSecretRef(server *Server) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      SuperuserSecretName(server),
			Namespace: server.Namespace,
		},
	}
}

// SuperuserSecretName returns the Secret that CloudNativePG writes the
// superuser credentials to. The published contract points at it, so no
// password passes through the operator.
func SuperuserSecretName(server *Server) string {
	return ClusterName(server) + superuserSecretSuffix
}
