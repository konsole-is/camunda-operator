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

package cloudnativepg

import (
	"flag"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/component/concepts"
	"github.com/sourcehawk/operator-component-framework/pkg/testing/golden"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore"
)

// updateGolden refreshes the golden manifests with the rendered output:
// go test ./pkg/components/cloudnativepg/ -run Golden -update-golden
var updateGolden = flag.Bool("update-golden", false, "update golden files")

// goldenScheme registers every type for which the golden serializer must
// resolve TypeMeta.
func goldenScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, cnpgv1.AddToScheme(scheme))
	require.NoError(t, barmanobjectstore.AddToScheme(scheme))
	require.NoError(t, monitoringv1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	return scheme
}

// goldenServerUID is the UID of every golden fixture. The bucket directory of
// a server is derived from it, so the goldens need one that does not move.
const goldenServerUID = "b7e4d2a1-3c58-4f60-9a1d-2e5f8c0b4d71"

// goldenFixture is a server with the settings of its class and its release:
// everything that Resolve reduces.
type goldenFixture struct {
	server   *v1.DatabaseServer
	settings *providersv1.CloudNativePGSettingsSpec
	release  *v1.ReleaseDatabaseServerSpec
}

// resolve returns the server of f and the values that it renders from.
func (f goldenFixture) resolve(t *testing.T) (*Server, Resolved) {
	t.Helper()

	values, err := Resolve(f.server, f.settings, f.release)
	require.NoError(t, err)

	return &Server{DatabaseServer: f.server}, values
}

// goldenMinimalDatabaseServer is the minimal example of the CRD doc with a
// deterministic name, on the settings default of the shipped class and the
// "camunda-8-9" release of the doc.
func goldenMinimalDatabaseServer() goldenFixture {
	return goldenFixture{
		server: &v1.DatabaseServer{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "my-cluster-db",
				Namespace: "my-cluster-ns",
				UID:       goldenServerUID,
			},
			Spec: v1.DatabaseServerSpec{
				Class:      ShippedClass,
				ReleaseRef: "camunda-8-9",
				Size: &v1.ServerSize{Resources: &v1.ServerResources{
					Requests: &v1.CPUAndMemory{
						CPU:    new(resource.MustParse("1")),
						Memory: new(resource.MustParse("2Gi")),
					},
				}},
				Instances:            new(int32(2)),
				Storage:              &v1.ServerStorage{Size: new(resource.MustParse("64Gi"))},
				DatabaseServerConfig: "my-database-server",
			},
		},
		settings: &providersv1.CloudNativePGSettingsSpec{ImageRepository: DefaultImageRepository},
		release:  &v1.ReleaseDatabaseServerSpec{Version: "17"},
	}
}

// goldenRealisticDatabaseServer is the realistic example of the CRD doc with a
// deterministic name. It adds every optional rendering input of the server
// and of the settings, so the goldens pin all of them.
func goldenRealisticDatabaseServer() goldenFixture {
	return goldenFixture{
		server: &v1.DatabaseServer{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "my-cluster-db",
				Namespace: "my-cluster-ns",
				UID:       goldenServerUID,
			},
			Spec: v1.DatabaseServerSpec{
				Class:   ShippedClass,
				Version: "17",
				Size: &v1.ServerSize{Resources: &v1.ServerResources{
					Requests: &v1.CPUAndMemory{
						CPU:    new(resource.MustParse("2")),
						Memory: new(resource.MustParse("4Gi")),
					},
					Limits: &v1.CPUAndMemory{Memory: new(resource.MustParse("4Gi"))},
				}},
				Instances: new(int32(3)),
				Storage: &v1.ServerStorage{
					Size:      new(resource.MustParse("128Gi")),
					ClassName: new("ssd"),
				},
				Identity: &v1.ServerIdentity{
					ServiceAccountAnnotations: map[string]string{
						"eks.amazonaws.com/role-arn": "arn:aws:iam::123456789012:role/my-archive-role",
					},
				},
				DatabaseServerConfig: "my-database-server",
			},
		},
		settings: &providersv1.CloudNativePGSettingsSpec{
			ImageRepository: DefaultImageRepository,
			WALStorageSize:  new(resource.MustParse("16Gi")),
			Scheduling: &v1.SchedulingSpec{
				Tolerations: []corev1.Toleration{{
					Key:      "dedicated",
					Operator: corev1.TolerationOpEqual,
					Value:    "postgres",
					Effect:   corev1.TaintEffectNoSchedule,
				}},
			},
			PodLabels:      map[string]string{"team": "platform"},
			PodAnnotations: map[string]string{"prometheus.io/scrape": "true"},
			Monitoring: &providersv1.CloudNativePGMonitoring{
				PodMonitor: &v1.PodMonitorSpec{
					Enabled:  true,
					Labels:   map[string]string{"release": "prometheus"},
					Interval: "30s",
				},
			},
		},
	}
}

// assertDatabaseServerGoldens renders the components of f and pins each
// against its golden manifest under dir. The monitoring component is pinned
// only when the fixture enables scraping.
func assertDatabaseServerGoldens(
	t *testing.T,
	dir string,
	f goldenFixture,
	archive *ArchiveStorage,
) {
	t.Helper()

	server, values := f.resolve(t)
	scheme := goldenScheme(t)
	base := filepath.Join("testdata", "golden", dir)

	cluster, _, err := ClusterComponent(server, values, requestedOf(values), archive, "", "", 0)
	require.NoError(t, err)
	golden.AssertComponentYAML(
		t, filepath.Join(base, "cluster.yaml"), cluster,
		golden.WithScheme(scheme), golden.Update(*updateGolden),
	)

	// Preview renders the desired state of a resource whatever its gate says,
	// so a server without an archive would pin an ObjectStore that the
	// component only ever deletes.
	if values.Archive != nil {
		archiveComp, _, err := ArchiveComponent(server, values, archive, nil, nil, "", "")
		require.NoError(t, err)
		golden.AssertComponentYAML(
			t, filepath.Join(base, "archive.yaml"), archiveComp,
			golden.WithScheme(scheme), golden.Update(*updateGolden),
		)
	}

	contract, err := ContractComponent(
		server, values, ContractState{CA: &v1.LocalSecretKeyRef{Name: "public-ca", Key: "ca.crt"}},
	)
	require.NoError(t, err)
	golden.AssertComponentYAML(
		t, filepath.Join(base, "contract.yaml"), contract,
		golden.WithScheme(scheme), golden.Update(*updateGolden),
	)

	if MonitoringEnabled(values) {
		monitoring, err := MonitoringComponent(server, values, true, "")
		require.NoError(t, err)
		golden.AssertComponentYAML(
			t, filepath.Join(base, "monitoring.yaml"), monitoring,
			golden.WithScheme(scheme), golden.Update(*updateGolden),
		)
	}
}

func TestDatabaseServerGoldenMinimal(t *testing.T) {
	t.Parallel()

	assertDatabaseServerGoldens(t, "minimal", goldenMinimalDatabaseServer(), nil)
}

func TestDatabaseServerGoldenRealistic(t *testing.T) {
	t.Parallel()

	assertDatabaseServerGoldens(t, "realistic", goldenRealisticDatabaseServer(), nil)
}

// TestDatabaseServerGoldenReappliedVersion pins the saved majors and the image after a manifest replay.
func TestDatabaseServerGoldenReappliedVersion(t *testing.T) {
	t.Parallel()

	f := goldenMinimalDatabaseServer()
	f.server.Status.InitialVersion = "17"
	f.server.Status.InitialVersionExplicit = true
	f.server.Status.Version = "18"
	f.server.Spec.Version = "17"
	server, values := f.resolve(t)

	cluster, _, err := ClusterComponent(server, values, requestedOf(values), nil, "", "", 0)
	require.NoError(t, err)
	golden.AssertComponentYAML(
		t, filepath.Join("testdata", "golden", "reapplied-version", "cluster.yaml"), cluster,
		golden.WithScheme(goldenScheme(t)), golden.Update(*updateGolden),
	)
}

// TestClusterRejectsPlaintext checks that tuning and recovery preserve both TLS rules.
func TestClusterRejectsPlaintext(t *testing.T) {
	t.Parallel()

	want := []string{"hostnossl all all all reject", "hostnossl replication all all reject"}

	for _, parameters := range []map[string]string{nil, {"work_mem": "16MB"}} {
		f := goldenMinimalDatabaseServer()
		f.server.Spec.Parameters = parameters
		server, values := f.resolve(t)

		comp, _, err := ClusterComponent(server, values, requestedOf(values), nil, "", "", 0)
		require.NoError(t, err)

		config := previewCluster(t, comp).Spec.PostgresConfiguration
		assert.Equal(t, parameters, config.Parameters)
		assert.Equal(t, want, config.PgHBA)

		server, values, archive := recoveryServer(t)
		values.Parameters = parameters

		recovered, err := RecoveryCluster(
			server, values, requestedOf(values), archive, "", server.Archive.History[0], server.Recovery.TargetTime,
		)
		require.NoError(t, err)

		assert.Equal(t, parameters, recovered.Spec.PostgresConfiguration.Parameters)
		assert.Equal(t, want, recovered.Spec.PostgresConfiguration.PgHBA)
	}
}

// A server with parameters of its own and of its class runs a cluster that
// carries both, with the value of the server where the two name the same
// parameter.
func TestDatabaseServerGoldenParameters(t *testing.T) {
	t.Parallel()

	f := goldenMinimalDatabaseServer()
	f.server.Spec.Parameters = map[string]string{"max_connections": "300", "work_mem": "16MB"}
	f.settings.Parameters = map[string]string{"work_mem": "8MB", "log_min_duration_statement": "1s"}

	assertDatabaseServerGoldens(t, "parameters", f, nil)
}

// ClusterPreview is what the controller checks with the provider before the
// apply, so it must be the cluster that the component applies.
func TestClusterPreviewIsTheClusterOfTheComponent(t *testing.T) {
	t.Parallel()

	f := goldenRealisticDatabaseServer()
	f.server.Spec.Parameters = map[string]string{"work_mem": "16MB"}
	server, values := f.resolve(t)

	comp, _, err := ClusterComponent(server, values, requestedOf(values), nil, "", "", 0)
	require.NoError(t, err)
	preview, err := ClusterPreview(server, values, requestedOf(values), nil, "")
	require.NoError(t, err)

	assert.Equal(t, previewCluster(t, comp), preview)
}

// goldenBucketName is the bucket contract that the archive cases reference.
const goldenBucketName = "my-backup-config"

// archiveBucket returns an S3 bucket contract with the given auth, for the
// golden cases that archive to one.
func archiveBucket(auth v1.S3StorageAuth) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: goldenBucketName},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3: &v1.S3Storage{
				BucketName: "camunda-backups",
				BasePath:   "clusters",
				Region:     "eu-west-1",
				Auth:       auth,
			},
		},
	}
}

// withArchive asks f for point-in-time recovery into the bucket that every
// archive golden case uses, and returns f.
func withArchive(f goldenFixture) goldenFixture {
	f.server.Spec.PITR = &v1.DatabaseServerPITR{RetentionDays: 30}
	f.server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: goldenBucketName}

	return f
}

// A server whose bucket uses workload identity gets the identity annotation on
// the ServiceAccount that the operator creates, and an archive Secret that
// carries the region alone: the plugin reads the region of an S3 bucket from a
// Secret key whatever authenticates it.
func TestDatabaseServerGoldenArchiveWorkloadIdentity(t *testing.T) {
	t.Parallel()

	f := withArchive(goldenMinimalDatabaseServer())
	archive := &ArchiveStorage{
		Config: archiveBucket(v1.S3StorageAuth{
			Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
			WorkloadIdentity: &v1.S3WorkloadIdentity{RoleARN: "arn:aws:iam::123456789012:role/camunda"},
		}),
	}

	assertDatabaseServerGoldens(
		t, "archive-workload-identity", f, archive,
	)
}

// A server whose bucket holds static keys gets them in the archive Secret, and
// the ObjectStore points every credential at that Secret.
func TestDatabaseServerGoldenArchiveCredentials(t *testing.T) {
	t.Parallel()

	f := withArchive(goldenMinimalDatabaseServer())
	archive := &ArchiveStorage{
		Config: archiveBucket(v1.S3StorageAuth{
			Type: v1.ObjectStorageAuthTypeCredentials,
			Credentials: &v1.S3Credentials{
				SecretRef: v1.S3CredentialsSecretRef{
					Name:               "minio-credentials",
					AccessKeyIDKey:     "accessKeyId",
					SecretAccessKeyKey: "secretAccessKey",
				},
			},
		}),
		Credentials: &objectstore.Credentials{AccessKeyID: "minio-root", SecretAccessKey: "minio-secret"},
	}

	assertDatabaseServerGoldens(
		t, "archive-credentials", f, archive,
	)
}

// A GCS bucket with a static key carries the whole service-account JSON into
// one Secret key, which barman-cloud reads as a file.
func TestDatabaseServerGoldenArchiveGCSCredentials(t *testing.T) {
	t.Parallel()

	f := withArchive(goldenMinimalDatabaseServer())
	archive := &ArchiveStorage{
		Config: &v1.ObjectStorageConfig{
			ObjectMeta: metav1.ObjectMeta{Name: goldenBucketName},
			Spec: v1.ObjectStorageConfigSpec{
				Type: v1.ObjectStorageTypeGCS,
				GCS: &v1.GCSStorage{
					BucketName: "camunda-backups",
					BasePath:   "clusters",
					Auth: v1.GCSStorageAuth{
						Type: v1.ObjectStorageAuthTypeCredentials,
						Credentials: &v1.GCSCredentials{
							SecretRef: v1.LocalSecretKeyRef{Name: "gcs-key", Key: "key.json"},
						},
					},
				},
			},
		},
		Credentials: &objectstore.Credentials{
			ServiceAccountJSON: []byte(`{"type":"service_account","project_id":"camunda"}`),
		},
	}

	assertDatabaseServerGoldens(
		t, "archive-gcs-credentials", f, archive,
	)
}

// Azure workload identity is the widest rendering of an archive bucket: the
// plugin takes the identity of the pod, and the pods carry the label without
// which the Azure webhook injects nothing.
func TestDatabaseServerGoldenArchiveAzureWorkloadIdentity(t *testing.T) {
	t.Parallel()

	f := withArchive(goldenMinimalDatabaseServer())
	archive := &ArchiveStorage{
		Config: &v1.ObjectStorageConfig{
			ObjectMeta: metav1.ObjectMeta{Name: goldenBucketName},
			Spec: v1.ObjectStorageConfigSpec{
				Type: v1.ObjectStorageTypeAzureBlob,
				AzureBlob: &v1.AzureBlobStorage{
					AccountName: "camundabackups",
					Container:   "archive",
					BasePath:    "clusters",
					Auth: v1.AzureBlobStorageAuth{
						Type: v1.ObjectStorageAuthTypeWorkloadIdentity,
						WorkloadIdentity: &v1.AzureBlobWorkloadIdentity{
							ClientID: "00000000-0000-0000-0000-000000000000",
						},
					},
				},
			},
		},
	}

	assertDatabaseServerGoldens(
		t, "archive-azure-workload-identity", f, archive,
	)
}

// The base backup schedule is the one part of the declared state that a
// suspension moves. The hibernation of the cluster is a runtime mutation the
// wrapper writes when the framework suspends the component, so the annotation
// this golden holds is the off value that every applied Cluster carries.
//
// TestSuspensionKeepsTheDeclaredState guards the rest of the rendering against
// a future field that moves with the suspension. This case is what a reader
// opens to see what a suspended server asks for.
func TestDatabaseServerGoldenSuspended(t *testing.T) {
	t.Parallel()

	f := withArchive(goldenRealisticDatabaseServer())
	f.server.Spec.Suspend = true
	archive := &ArchiveStorage{
		Config: archiveBucket(v1.S3StorageAuth{
			Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
			WorkloadIdentity: &v1.S3WorkloadIdentity{RoleARN: "arn:aws:iam::123456789012:role/camunda"},
		}),
	}

	assertDatabaseServerGoldens(t, "suspended", f, archive)
}

// renderComponent returns the YAML of comp, the same bytes a golden holds.
func renderComponent(t *testing.T, comp *component.Component) string {
	t.Helper()

	objects, err := comp.Preview()
	require.NoError(t, err)

	out, err := golden.SerializeComponent(objects, goldenScheme(t))
	require.NoError(t, err)

	return string(out)
}

// Suspension is a runtime mutation: the wrapper writes the hibernation
// annotation on the cluster, and the base backup schedule is suspended with
// it. Nothing else about the declared state may move, so the two renders are
// compared rather than pinned twice. The data volume of an instance and the
// archive the server writes are what this protects.
func TestSuspensionKeepsTheDeclaredState(t *testing.T) {
	t.Parallel()

	archive := &ArchiveStorage{
		Config: archiveBucket(v1.S3StorageAuth{
			Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
			WorkloadIdentity: &v1.S3WorkloadIdentity{RoleARN: "arn:aws:iam::123456789012:role/camunda"},
		}),
	}

	render := func(suspend bool) (cluster, contract, archived string) {
		f := withArchive(goldenMinimalDatabaseServer())
		f.server.Spec.Suspend = suspend
		server, values := f.resolve(t)

		clusterComp, _, err := ClusterComponent(server, values, requestedOf(values), archive, "", "", 0)
		require.NoError(t, err)
		contractComp, err := ContractComponent(
			server, values, ContractState{CA: &v1.LocalSecretKeyRef{Name: "public-ca", Key: "ca.crt"}},
		)
		require.NoError(t, err)
		archiveComp, _, err := ArchiveComponent(server, values, archive, nil, nil, "", "")
		require.NoError(t, err)

		return renderComponent(t, clusterComp),
			renderComponent(t, contractComp),
			renderComponent(t, archiveComp)
	}

	runningCluster, runningContract, runningArchive := render(false)
	suspendedCluster, suspendedContract, suspendedArchive := render(true)

	assert.Equal(t, runningCluster, suspendedCluster, "the declared cluster must not move")
	assert.Equal(t, runningContract, suspendedContract, "the published contract must not move")

	// The one field suspension declares is the suspension of the schedule. A
	// hibernated server has no instances, so every slot the schedule reached
	// would start a backup that cannot run.
	assert.Equal(
		t,
		strings.Replace(runningArchive, "suspend: false", "suspend: true", 1),
		suspendedArchive,
		"suspension must reach the base backup schedule and nothing else",
	)
}

// A server without the PodMonitor CRD must not render one, even when scraping
// is enabled on the spec. The controller leaves the resource out instead of
// failing every reconcile against a missing kind.
func TestMonitoringComponentOmitsUnsupportedPodMonitor(t *testing.T) {
	t.Parallel()

	server, values := goldenRealisticDatabaseServer().resolve(t)

	comp, err := MonitoringComponent(server, values, false, "")
	require.NoError(t, err)

	objects, err := comp.Preview()
	require.NoError(t, err)
	assert.Empty(t, objects)
}

// User pod labels must not override the discovery labels that extensions find
// the instance pods by.
func TestPodLabelsDoNotOverrideDiscoveryLabels(t *testing.T) {
	t.Parallel()

	f := goldenRealisticDatabaseServer()
	f.settings.PodLabels = map[string]string{
		"camunda.io/database-server": "someone-else",
		"camunda.io/component":       "not-postgres",
		"team":                       "platform",
	}
	server, values := f.resolve(t)

	comp, _, err := ClusterComponent(server, values, RequestedStorage{}, nil, "", "", 0)
	require.NoError(t, err)

	cluster := previewCluster(t, comp)
	inherited := cluster.Spec.InheritedMetadata.Labels
	assert.Equal(t, server.Name, inherited["camunda.io/database-server"])
	assert.Equal(t, componentLabel, inherited["camunda.io/component"])
	assert.Equal(t, "platform", inherited["team"])
}

// CloudNativePG adds a rule for separate nodes itself. A podAntiAffinity of the
// settings replaces it, and one that is empty turns it off.
func TestAPodAntiAffinityReplacesTheRuleOfCloudNativePG(t *testing.T) {
	t.Parallel()

	own := &metav1.LabelSelector{MatchLabels: map[string]string{"cnpg.io/cluster": "my-cluster-db"}}

	for name, tc := range map[string]struct {
		rules   *corev1.PodAntiAffinity
		enabled *bool
		want    *corev1.PodAntiAffinity
	}{
		"absent": {},
		"empty":  {&corev1.PodAntiAffinity{}, new(false), &corev1.PodAntiAffinity{}},
		"with a rule": {
			&corev1.PodAntiAffinity{RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
				{TopologyKey: corev1.LabelHostname},
			}},
			new(false),
			&corev1.PodAntiAffinity{RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
				{TopologyKey: corev1.LabelHostname, LabelSelector: own},
			}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			spread := corev1.TopologySpreadConstraint{
				MaxSkew: 1, TopologyKey: corev1.LabelTopologyZone, WhenUnsatisfiable: corev1.DoNotSchedule,
			}
			f := goldenRealisticDatabaseServer()
			f.settings.Scheduling = &v1.SchedulingSpec{
				PodAntiAffinity:           tc.rules,
				TopologySpreadConstraints: []corev1.TopologySpreadConstraint{spread},
			}
			server, values := f.resolve(t)
			comp, _, err := ClusterComponent(server, values, RequestedStorage{}, nil, "", "", 0)
			require.NoError(t, err)

			cluster := previewCluster(t, comp)
			assert.Equal(t, tc.enabled, cluster.Spec.Affinity.EnablePodAntiAffinity)
			assert.Equal(t, tc.want, cluster.Spec.Affinity.AdditionalPodAntiAffinity)
			spread.LabelSelector = own
			assert.Equal(t, []corev1.TopologySpreadConstraint{spread}, cluster.Spec.TopologySpreadConstraints)
		})
	}
}

// The image of a server is the image repository of the settings, tagged with
// the major version, so a mirror publishes the same tags.
func TestClusterImageComesFromTheSettings(t *testing.T) {
	t.Parallel()

	f := goldenMinimalDatabaseServer()
	server, values := f.resolve(t)

	comp, _, err := ClusterComponent(server, values, RequestedStorage{}, nil, "", "", 0)
	require.NoError(t, err)
	assert.Equal(t, "ghcr.io/cloudnative-pg/postgresql:17", previewCluster(t, comp).Spec.ImageName)

	f.settings.ImageRepository = "mirror.example.com/postgresql/"
	server, values = f.resolve(t)
	comp, _, err = ClusterComponent(server, values, RequestedStorage{}, nil, "", "", 0)
	require.NoError(t, err)
	assert.Equal(t, "mirror.example.com/postgresql:17", previewCluster(t, comp).Spec.ImageName)
}

// The instance pods run under the ServiceAccount that the server names, and
// the cluster that the contract points at is the one of status.provider.
func TestClusterRunsUnderTheResolvedAccountAndName(t *testing.T) {
	t.Parallel()

	f := goldenMinimalDatabaseServer()
	f.server.Spec.Identity = &v1.ServerIdentity{ServiceAccountName: "orders-pg"}
	server, values := f.resolve(t)
	server.Cluster = "my-cluster-db-r1"

	comp, _, err := ClusterComponent(server, values, RequestedStorage{}, nil, "", "", 0)
	require.NoError(t, err)
	cluster := previewCluster(t, comp)
	assert.Equal(t, "orders-pg", cluster.Spec.ServiceAccountName)
	assert.Equal(t, "my-cluster-db-r1", cluster.Name)
	assert.Equal(t, "my-cluster-db-r1", ClusterName(server))
}

// A CloudNativePG cluster of the name a server derives holds a database when
// somebody else built it. ocf blocks the apply while another owner controls
// it, and this guard covers the case it does not: a cluster that nothing
// controls at all.
func TestClusterGuardBlocksAHeldName(t *testing.T) {
	t.Parallel()

	free, err := ownedchild.TakenGuard[cnpgv1.Cluster]("")(cnpgv1.Cluster{})
	require.NoError(t, err)
	assert.Equal(t, concepts.GuardStatusUnblocked, free.Status)

	held := ClusterTakenMessage("camunda", &metav1.OwnerReference{
		Kind: "DatabaseServer", Name: "other",
	})
	taken, err := ownedchild.TakenGuard[cnpgv1.Cluster](held)(cnpgv1.Cluster{})
	require.NoError(t, err)
	assert.Equal(t, concepts.GuardStatusBlocked, taken.Status)
	assert.Contains(t, taken.Reason, `CloudNativePG cluster "camunda"`)
	assert.Contains(t, taken.Reason, `DatabaseServer "other"`)

	// A cluster that nothing controls is refused too. It holds a database
	// that no operator is minding, and the apply would make it a child of
	// this server.
	assert.Contains(t, ClusterTakenMessage("camunda", nil), "no owner controls it")
}

// previewCluster renders comp and returns the single CloudNativePG cluster in
// it.
func previewCluster(t *testing.T, comp *component.Component) *cnpgv1.Cluster {
	t.Helper()

	objects, err := comp.Preview()
	require.NoError(t, err)

	for _, obj := range objects {
		if cluster, ok := obj.(*cnpgv1.Cluster); ok {
			return cluster
		}
	}

	require.Fail(t, fmt.Sprintf("no CloudNativePG cluster in %d rendered objects", len(objects)))

	return nil
}

// requestedOf returns the sizes that values asks for, as the controller passes
// them for a server whose volumes are no larger.
func requestedOf(values Resolved) RequestedStorage {
	return RequestedStorage{Data: &values.StorageSize, WAL: values.WALStorageSize}
}

// The cluster carries the sizes that the server asks for, also when the
// rendered volumes are larger, and the empty value when it asks for no
// write-ahead log volume.
func TestClusterCarriesTheRequestedSizes(t *testing.T) {
	t.Parallel()

	server, values := goldenMinimalDatabaseServer().resolve(t)
	values.StorageSize = resource.MustParse("8Gi")

	comp, _, err := ClusterComponent(
		server, values, RequestedStorage{Data: new(resource.MustParse("1Gi"))}, nil, "", "", 0,
	)
	require.NoError(t, err)
	annotations := previewCluster(t, comp).Annotations
	assert.Equal(t, "1Gi", annotations[RequestedStorageSizeAnnotation])
	assert.Contains(t, annotations, RequestedWALStorageSizeAnnotation)
	assert.Empty(t, annotations[RequestedWALStorageSizeAnnotation])

	requested := RequestedStorage{Data: new(resource.MustParse("1Gi")), WAL: new(resource.MustParse("512Mi"))}
	comp, _, err = ClusterComponent(server, values, requested, nil, "", "", 0)
	require.NoError(t, err)
	assert.Equal(t, "512Mi", previewCluster(t, comp).Annotations[RequestedWALStorageSizeAnnotation])
}
