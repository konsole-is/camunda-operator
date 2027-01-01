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

package eck

import (
	"flag"
	"path/filepath"
	"testing"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/testing/golden"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/credentials"
	"github.com/konsole-is/camunda-operator/pkg/objectstore"
	"github.com/konsole-is/camunda-operator/pkg/scheduling"
	"github.com/konsole-is/camunda-operator/pkg/snapshotrepository"
)

// updateGolden refreshes the golden manifests with the rendered output:
// go test ./pkg/components/eck/ -run Golden -update-golden
var updateGolden = flag.Bool("update-golden", false, "update golden files")

// goldenPassword replaces the generated password, so the golden manifests
// stay deterministic.
const goldenPassword = "golden-test-password"

// goldenCredentials is the password of the user Secret of the golden cases.
var goldenCredentials = credentials.Password{Value: goldenPassword}

// goldenBucketName is the bucket contract that the golden cases reference.
const goldenBucketName = "my-backup-config"

// goldenScheme registers every type for which the golden serializer must
// resolve TypeMeta.
func goldenScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, esv1.AddToScheme(scheme))
	require.NoError(t, monitoringv1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	require.NoError(t, providersv1.AddToScheme(scheme))

	return scheme
}

// goldenFixture is a server with the settings of its class and its release:
// everything that Resolve reduces.
type goldenFixture struct {
	server   *v1.SearchServer
	settings *providersv1.ECKSettingsSpec
	release  *v1.CamundaRelease
}

// resolve returns the values that the server of f renders from.
func (f goldenFixture) resolve(t *testing.T) Resolved {
	t.Helper()

	values, err := Resolve(f.server, f.settings, f.release)
	require.NoError(t, err)

	return values
}

// goldenRelease returns the CamundaRelease camunda-8-9 that gives
// Elasticsearch the version.
func goldenRelease(version string) *v1.CamundaRelease {
	return &v1.CamundaRelease{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda-8-9"},
		Spec: v1.CamundaReleaseSpec{
			Version: "8.9.18",
			SearchServer: &v1.ReleaseSearchServerSpec{
				Versions: []v1.ReleaseSearchServerVersion{{Engine: v1.SearchEngineElasticsearch, Version: version}},
			},
		},
	}
}

// goldenMinimal is a server of three instances of 64Gi that take the version
// of the release camunda-8-9, under the settings default with nothing set.
func goldenMinimal() goldenFixture {
	return goldenFixture{
		server: &v1.SearchServer{
			ObjectMeta: metav1.ObjectMeta{Name: "my-cluster-es", Namespace: "my-cluster-ns"},
			Spec: v1.SearchServerSpec{
				Class:      ShippedClass,
				Engine:     v1.SearchEngineElasticsearch,
				ReleaseRef: "camunda-8-9",
				Size: &v1.ServerSize{Resources: &v1.ServerResources{
					Requests: &v1.CPUAndMemory{
						CPU:    new(resource.MustParse("1")),
						Memory: new(resource.MustParse("2Gi")),
					},
				}},
				Instances:    new(int32(3)),
				Storage:      &v1.ServerStorage{Size: new(resource.MustParse("64Gi"))},
				SearchConfig: "my-storage-config",
			},
		},
		settings: &providersv1.ECKSettingsSpec{},
		release:  goldenRelease("9.2.4"),
	}
}

// goldenRealistic sets every optional rendering input on the server and the
// settings, so the goldens pin all of them.
func goldenRealistic() goldenFixture {
	return goldenFixture{
		server: &v1.SearchServer{
			ObjectMeta: metav1.ObjectMeta{Name: "my-cluster-es", Namespace: "my-cluster-ns"},
			Spec: v1.SearchServerSpec{
				Class:   ShippedClass,
				Engine:  v1.SearchEngineElasticsearch,
				Version: "9.2.4",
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
						"eks.amazonaws.com/role-arn": "arn:aws:iam::123456789012:role/my-es-snapshot-role",
					},
				},
				SearchConfig: "my-storage-config",
			},
		},
		settings: &providersv1.ECKSettingsSpec{
			ExtraEnv: []corev1.EnvVar{{Name: "ES_JAVA_OPTS", Value: "-Xms2g -Xmx2g"}},
			ExtraEnvFrom: []corev1.EnvFromSource{{
				Prefix: "EXTRA_",
				ConfigMapRef: &corev1.ConfigMapEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: "extra-env"},
				},
			}},
			PodLabels:      map[string]string{"team": "platform"},
			PodAnnotations: map[string]string{"prometheus.io/scrape": "true"},
			Scheduling: &v1.SchedulingSpec{
				Tolerations: []corev1.Toleration{{
					Key:      "dedicated",
					Operator: corev1.TolerationOpEqual,
					Value:    "elasticsearch",
					Effect:   corev1.TaintEffectNoSchedule,
				}},
			},
			Monitoring: &providersv1.ECKMonitoring{
				ServiceMonitor: &v1.ServiceMonitorSpec{
					Enabled: true,
					Labels:  map[string]string{"release": "prometheus"},
				},
			},
			PersistentVolumeClaimRetentionPolicy: &v1.PersistentVolumeClaimRetentionPolicy{
				WhenDeleted: v1.RetainPersistentVolumeClaimRetentionPolicyType,
			},
		},
	}
}

// withBucket returns f with a server that names the golden bucket.
func (f goldenFixture) withBucket() goldenFixture {
	f.server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: goldenBucketName}
	return f
}

// assertGoldens renders the components of f and pins each against its golden
// manifest under dir. The metrics component is pinned only when the fixture
// enables monitoring.
func assertGoldens(t *testing.T, dir string, f goldenFixture, storage *SnapshotStorage) {
	t.Helper()

	server := f.server
	values := f.resolve(t)

	// The goldens pin a server whose repository has converged, so a fixture
	// with a bucket publishes the name.
	var registered string
	if storage != nil {
		registered = snapshotrepository.RepositoryName(server)
	}

	scheme := goldenScheme(t)
	base := filepath.Join("testdata", "golden", dir)
	assertComponent := func(file string, comp *component.Component, err error) {
		t.Helper()

		require.NoError(t, err)
		golden.AssertComponentYAML(
			t, filepath.Join(base, file), comp, golden.WithScheme(scheme), golden.Update(*updateGolden),
		)
	}

	credentialsComp, err := CredentialsComponent(server, goldenCredentials, "")
	assertComponent("credentials.yaml", credentialsComp, err)

	keystore, err := KeystoreComponent(server, storage, "")
	assertComponent("keystore.yaml", keystore, err)

	requested := RequestedStorage{Size: &values.StorageSize, StorageClassName: values.StorageClassName}
	elasticsearch, err := ElasticsearchComponent(server, values, requested, storage, "", 0)
	assertComponent("elasticsearch.yaml", elasticsearch, err)

	contract, err := StorageContractComponent(server, values, storage, registered, "", "")
	assertComponent("storage-contract.yaml", contract, err)

	if MonitoringEnabled(values) {
		metrics, err := MetricsComponent(server, values, goldenCredentials, true, "", 0)
		assertComponent("metrics.yaml", metrics, err)
	}
}

func TestGoldenMinimal(t *testing.T) {
	t.Parallel()

	assertGoldens(t, "minimal", goldenMinimal(), nil)
}

// The 8.19 line is the other supported version family. Its rendering is
// pinned separately from the 9.2 fixtures.
func TestGoldenMinimalES8(t *testing.T) {
	t.Parallel()

	f := goldenMinimal()
	f.release = goldenRelease("8.19.0")

	assertGoldens(t, "minimal-es8", f, nil)
}

func TestGoldenRealistic(t *testing.T) {
	t.Parallel()

	assertGoldens(t, "realistic", goldenRealistic(), nil)
}

// Suspension is a runtime mutation: the wrapper switches the applied resource
// to the retaining volume policy, then deletes it. It never alters the
// declared state, in particular the data volume claims. A suspended server
// keeps its bucket, so the keystore Secret and its secure settings source
// stay.
func TestGoldenSuspended(t *testing.T) {
	t.Parallel()

	f := goldenMinimal().withBucket()
	f.server.Spec.Suspend = true

	assertGoldens(t, "suspended", f, staticS3Storage())
}

// snapshotBucket returns the golden S3 bucket contract with the given auth.
func snapshotBucket(auth v1.S3StorageAuth) *v1.ObjectStorageConfig {
	config := s3Bucket(auth)
	config.Name = goldenBucketName

	return config
}

// A bucket with workload identity puts its identity annotation on the
// ServiceAccount, and needs no keystore Secret: the nodes authenticate as
// their ServiceAccount, with its token projected where Elasticsearch reads
// it.
func TestGoldenSnapshotWorkloadIdentity(t *testing.T) {
	t.Parallel()

	storage := &SnapshotStorage{
		Config: snapshotBucket(v1.S3StorageAuth{
			Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
			WorkloadIdentity: &v1.S3WorkloadIdentity{RoleARN: "arn:aws:iam::123456789012:role/camunda"},
		}),
	}

	assertGoldens(t, "snapshot-workload-identity", goldenMinimal().withBucket(), storage)
}

// A bucket with static keys puts them in a keystore Secret, referenced from
// spec.secureSettings ahead of the sources of the settings. Elasticsearch
// reads repository credentials from the keystore alone.
func TestGoldenSnapshotCredentials(t *testing.T) {
	t.Parallel()

	f := goldenMinimal().withBucket()
	f.settings.SecureSettings = []providersv1.SecureSettingsSource{{
		SecretName: "extra-keystore-entries",
		Entries:    []providersv1.SecureSettingEntry{{Key: "someKey", Path: "some.secure.setting"}},
	}}
	f.server.Spec.Identity = &v1.ServerIdentity{ServiceAccountName: "es-prod"}

	assertGoldens(t, "snapshot-credentials", f, staticS3Storage())
}

// staticS3Storage returns the golden S3 bucket with static keys, resolved.
func staticS3Storage() *SnapshotStorage {
	return &SnapshotStorage{
		Config: snapshotBucket(v1.S3StorageAuth{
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
}

// A GCS bucket with a static key carries the whole service-account JSON in
// one keystore entry. Elasticsearch reads it as a file.
func TestGoldenSnapshotGCSCredentials(t *testing.T) {
	t.Parallel()

	config := gcsBucket(v1.GCSStorageAuth{
		Type: v1.ObjectStorageAuthTypeCredentials,
		Credentials: &v1.GCSCredentials{
			SecretRef: v1.LocalSecretKeyRef{Name: "gcs-key", Key: "key.json"},
		},
	})
	config.Name = goldenBucketName
	storage := &SnapshotStorage{
		Config: config,
		Credentials: &objectstore.Credentials{
			ServiceAccountJSON: []byte(`{"type":"service_account","project_id":"camunda"}`),
		},
	}

	assertGoldens(t, "snapshot-gcs-credentials", goldenMinimal().withBucket(), storage)
}

// An Azure container with a static key carries the storage account next to
// it. The account is the one mandatory setting of an azure client, and only
// the keystore takes it.
func TestGoldenSnapshotAzureCredentials(t *testing.T) {
	t.Parallel()

	config := azureBucket(v1.AzureBlobStorageAuth{
		Type: v1.ObjectStorageAuthTypeCredentials,
		Credentials: &v1.AzureBlobCredentials{
			SecretRef: v1.LocalSecretKeyRef{Name: "azure-key", Key: "accountKey"},
		},
	}, "")
	config.Name = goldenBucketName
	storage := &SnapshotStorage{
		Config:      config,
		Credentials: &objectstore.Credentials{AccountKey: "azure-account-key"},
	}

	assertGoldens(t, "snapshot-azure-credentials", goldenMinimal().withBucket(), storage)
}

// Azure workload identity is the widest rendering of a bucket: the keystore
// still holds the account, the pods carry the label that the Azure webhook
// needs, and the federated token is projected under the configuration
// directory of Elasticsearch.
func TestGoldenSnapshotAzureWorkloadIdentity(t *testing.T) {
	t.Parallel()

	config := azureBucket(v1.AzureBlobStorageAuth{
		Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
		WorkloadIdentity: &v1.AzureBlobWorkloadIdentity{ClientID: "00000000-0000-0000-0000-000000000000"},
	}, "")
	config.Name = goldenBucketName

	assertGoldens(
		t, "snapshot-azure-workload-identity", goldenMinimal().withBucket(), &SnapshotStorage{Config: config},
	)
}

// previewObjects returns the objects that comp renders.
func previewObjects(t *testing.T, comp *component.Component, err error) []client.Object {
	t.Helper()

	require.NoError(t, err)
	objects, err := comp.Preview()
	require.NoError(t, err)

	return objects
}

// findObject returns the first object of type T among objects.
func findObject[T client.Object](t *testing.T, objects []client.Object) T {
	t.Helper()

	for _, obj := range objects {
		if typed, ok := obj.(T); ok {
			return typed
		}
	}
	var zero T
	require.FailNow(t, "no object of the wanted type", "%T", zero)
	return zero
}

// renderElasticsearch renders the elasticsearch component of f for storage
// and requested, with no grace period.
func renderElasticsearch(
	t *testing.T,
	f goldenFixture,
	requested RequestedStorage,
	storage *SnapshotStorage,
) (*corev1.ServiceAccount, *esv1.Elasticsearch) {
	t.Helper()

	comp, err := ElasticsearchComponent(f.server, f.resolve(t), requested, storage, "", 0)
	objects := previewObjects(t, comp, err)

	return findObject[*corev1.ServiceAccount](t, objects), findObject[*esv1.Elasticsearch](t, objects)
}

// A server with no identity and no bucket still gets its ServiceAccount, and
// its pods run under it.
func TestServiceAccountIsAlwaysRendered(t *testing.T) {
	t.Parallel()

	account, es := renderElasticsearch(t, goldenMinimal(), RequestedStorage{}, nil)

	assert.Equal(t, "my-cluster-es-es", account.Name)
	assert.Equal(t, "my-cluster-ns", account.Namespace)
	assert.Empty(t, account.Annotations)
	assert.Equal(t, account.Name, es.Spec.NodeSets[0].PodTemplate.Spec.ServiceAccountName)
}

func TestServiceAccountTakesTheNameOfTheIdentity(t *testing.T) {
	t.Parallel()

	f := goldenMinimal()
	f.server.Spec.Identity = &v1.ServerIdentity{ServiceAccountName: "es-prod"}
	account, es := renderElasticsearch(t, f, RequestedStorage{}, nil)

	assert.Equal(t, "es-prod", account.Name)
	assert.Equal(t, "es-prod", es.Spec.NodeSets[0].PodTemplate.Spec.ServiceAccountName)
}

// The annotations of the identity win over the bucket identity on the same
// key, and the other keys of the bucket stay.
func TestServiceAccountAnnotationsLayerTheIdentityOverTheBucket(t *testing.T) {
	t.Parallel()

	f := goldenMinimal().withBucket()
	f.server.Spec.Identity = &v1.ServerIdentity{ServiceAccountAnnotations: map[string]string{
		v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/server",
		"example.com/team":       "platform",
	}}
	account, _ := renderElasticsearch(t, f, RequestedStorage{}, identityBucket("arn:aws:iam::123456789012:role/bucket"))

	want := map[string]string{
		v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/server",
		"example.com/team":       "platform",
	}
	assert.Equal(t, want, account.Annotations)

	account, _ = renderElasticsearch(
		t, goldenMinimal().withBucket(), RequestedStorage{}, identityBucket("arn:aws:iam::123456789012:role/bucket"),
	)
	assert.Equal(
		t,
		map[string]string{v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/bucket"},
		account.Annotations,
	)
}

// The ECK resource carries the size and the class that the server asks for,
// also when the rendered claim keeps another size or class, and no annotation
// for what it does not ask for. A zero RequestedStorage, for a server with no
// volume yet, carries none.
func TestElasticsearchCarriesTheRequestedStorage(t *testing.T) {
	t.Parallel()

	f := goldenMinimal()
	f.server.Spec.Storage = &v1.ServerStorage{Size: new(resource.MustParse("8Gi")), ClassName: new("class-a")}

	for _, tt := range []struct {
		name      string
		requested RequestedStorage
		want      map[string]string
	}{
		{
			name:      "size",
			requested: RequestedStorage{Size: new(resource.MustParse("512Mi"))},
			want:      map[string]string{RequestedStorageSizeAnnotation: "512Mi"},
		},
		{
			name:      "class",
			requested: RequestedStorage{StorageClassName: new("class-b")},
			want:      map[string]string{RequestedStorageClassAnnotation: "class-b"},
		},
		{
			name:      "size and class",
			requested: RequestedStorage{Size: new(resource.MustParse("512Mi")), StorageClassName: new("class-b")},
			want: map[string]string{
				RequestedStorageSizeAnnotation:  "512Mi",
				RequestedStorageClassAnnotation: "class-b",
			},
		},
		{name: "zero", requested: RequestedStorage{}, want: nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, es := renderElasticsearch(t, f, tt.requested, nil)

			assert.Equal(t, tt.want, es.Annotations)
			claim := es.Spec.NodeSets[0].VolumeClaimTemplates[0]
			assert.Equal(t, new("class-a"), claim.Spec.StorageClassName)
			assert.Equal(t, resource.MustParse("8Gi"), claim.Spec.Resources.Requests[corev1.ResourceStorage])
		})
	}
}

// A server without a bucket gets no secure settings, no keystore Secret, and
// none of the bucket mutations.
func TestNoBucketRendersNoSnapshotStorage(t *testing.T) {
	t.Parallel()

	f := goldenMinimal()
	_, es := renderElasticsearch(t, f, RequestedStorage{}, nil)

	assert.Empty(t, es.Spec.SecureSettings)
	assert.Nil(t, es.Spec.NodeSets[0].Config)
	assert.Nil(t, es.Spec.NodeSets[0].PodTemplate.Spec.AutomountServiceAccountToken)
	assert.Empty(t, es.Spec.NodeSets[0].PodTemplate.Spec.Volumes)

	keystore, err := KeystoreComponent(f.server, nil, "")
	assert.Empty(t, previewObjects(t, keystore, err), "the keystore Secret is gated off")
}

// whenDeleted Retain keeps the data volumes when the server is deleted.
// Without it the volumes go with the server, as ECK does by default.
func TestRetentionPolicyPicksTheVolumePolicy(t *testing.T) {
	t.Parallel()

	_, es := renderElasticsearch(t, goldenRealistic(), RequestedStorage{}, nil)
	assert.Equal(t, esv1.DeleteOnScaledownOnlyPolicy, es.Spec.VolumeClaimDeletePolicy)

	_, es = renderElasticsearch(t, goldenMinimal(), RequestedStorage{}, nil)
	assert.Equal(t, esv1.DeleteOnScaledownAndClusterDeletionPolicy, es.Spec.VolumeClaimDeletePolicy)
}

// Labels of the settings must not override the discovery labels that
// extensions find the pods by.
func TestPodLabelsDoNotOverrideDiscoveryLabels(t *testing.T) {
	t.Parallel()

	f := goldenRealistic()
	f.settings.PodLabels = map[string]string{
		"camunda.io/search-server": "someone-else",
		"camunda.io/component":     "not-elasticsearch",
		"team":                     "platform",
	}
	_, es := renderElasticsearch(t, f, RequestedStorage{}, nil)

	labels := es.Spec.NodeSets[0].PodTemplate.Labels
	assert.Equal(t, "my-cluster-es", labels["camunda.io/search-server"])
	assert.Equal(t, "elasticsearch", labels["camunda.io/component"])
	assert.Equal(t, "platform", labels["team"])
}

// ECK adds its rule for separate nodes only to a pod without an affinity, so a
// block that sets another affinity needs an equal rule from the operator.
func TestElasticsearchPodsPreferSeparateNodes(t *testing.T) {
	t.Parallel()

	own := map[string]string{"camunda.io/search-server": "my-cluster-es", "camunda.io/component": "elasticsearch"}
	nodeAffinity := &corev1.NodeAffinity{}
	podAffinity := &corev1.PodAffinity{}
	tolerations := []corev1.Toleration{{Key: "dedicated", Operator: corev1.TolerationOpExists}}

	for name, tc := range map[string]struct {
		scheduling *v1.SchedulingSpec
		want       *corev1.Affinity
	}{
		"no block":         {nil, nil},
		"only tolerations": {&v1.SchedulingSpec{Tolerations: tolerations}, nil},
		"a node affinity": {
			&v1.SchedulingSpec{NodeAffinity: nodeAffinity},
			&corev1.Affinity{NodeAffinity: nodeAffinity, PodAntiAffinity: scheduling.PreferSeparateNodes(own)},
		},
		"a pod affinity": {
			&v1.SchedulingSpec{PodAffinity: podAffinity},
			&corev1.Affinity{PodAffinity: podAffinity, PodAntiAffinity: scheduling.PreferSeparateNodes(own)},
		},
		"turned off": {
			&v1.SchedulingSpec{PodAntiAffinity: &corev1.PodAntiAffinity{}},
			&corev1.Affinity{PodAntiAffinity: &corev1.PodAntiAffinity{}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := goldenMinimal()
			f.settings.Scheduling = tc.scheduling
			_, es := renderElasticsearch(t, f, RequestedStorage{}, nil)

			assert.Equal(t, tc.want, es.Spec.NodeSets[0].PodTemplate.Spec.Affinity)
		})
	}
}

// One ECKSettings serves many servers, so its rules cannot name the pods of
// one.
func TestElasticsearchRulesSelectThePodsOfTheServer(t *testing.T) {
	t.Parallel()

	f := goldenMinimal()
	f.settings.Scheduling = &v1.SchedulingSpec{
		PodAntiAffinity: &corev1.PodAntiAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
				{TopologyKey: corev1.LabelHostname},
			},
		},
		TopologySpreadConstraints: []corev1.TopologySpreadConstraint{{
			MaxSkew: 1, TopologyKey: corev1.LabelTopologyZone, WhenUnsatisfiable: corev1.DoNotSchedule,
		}},
	}
	_, es := renderElasticsearch(t, f, RequestedStorage{}, nil)

	template := es.Spec.NodeSets[0].PodTemplate
	terms := template.Spec.Affinity.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution
	require.Len(t, terms, 1)
	assert.Equal(t, template.Labels, terms[0].LabelSelector.MatchLabels)
	require.Len(t, template.Spec.TopologySpreadConstraints, 1)
	assert.Equal(t, template.Labels, template.Spec.TopologySpreadConstraints[0].LabelSelector.MatchLabels)
}

// renderContract renders the SearchConfig of f for storage and registered.
func renderContract(
	t *testing.T,
	f goldenFixture,
	storage *SnapshotStorage,
	registered string,
) *v1.SearchConfig {
	t.Helper()

	comp, err := StorageContractComponent(f.server, f.resolve(t), storage, registered, "", "")

	return findObject[*v1.SearchConfig](t, previewObjects(t, comp, err))
}

func TestStorageContractComponentWritesASearchConfig(t *testing.T) {
	t.Parallel()

	f := goldenMinimal().withBucket()
	storage := identityBucket("")
	search := renderContract(t, f, storage, snapshotrepository.RepositoryName(f.server))

	assert.Equal(t, "my-storage-config", search.Name)
	assert.Equal(t, "my-cluster-ns", search.Namespace)
	assert.Equal(t, v1.SearchEngineElasticsearch, search.Spec.Engine)
	assert.Equal(t, "https://my-cluster-es-es-http.my-cluster-ns.svc:9200", search.Spec.Endpoint)
	assert.Equal(
		t, v1.LocalCredentialsSecretRef{
			Name: "my-cluster-es-es-user", UsernameKey: "username", PasswordKey: "password",
		}, search.Spec.CredentialsSecretRef,
	)
	assert.Equal(
		t, &v1.LocalSecretKeyRef{Name: "my-cluster-es-es-http-certs-public", Key: "ca.crt"}, search.Spec.CASecretRef,
	)
	assert.Equal(t, "my-cluster-ns.my-cluster-es", search.Spec.SnapshotRepository)
	assert.Equal(t, new(int32(3)), search.Spec.NodeCount)
}

// The contract carries the engine of the resolved values as it is.
func TestStorageContractCarriesTheResolvedEngine(t *testing.T) {
	t.Parallel()

	f := goldenMinimal()
	values := f.resolve(t)
	values.Engine = "some-engine"

	comp, err := StorageContractComponent(f.server, values, nil, "", "", "")
	search := findObject[*v1.SearchConfig](t, previewObjects(t, comp, err))

	assert.Equal(t, v1.SearchEngine("some-engine"), search.Spec.Engine)
}

// A server without instances runs one, and the contract says so.
func TestStorageContractCountsOneInstanceByDefault(t *testing.T) {
	t.Parallel()

	f := goldenMinimal()
	f.server.Spec.Instances = nil

	assert.Equal(t, new(int32(1)), renderContract(t, f, nil, "").Spec.NodeCount)
}

// The contract names a repository only once its registration converged. A
// suspended server keeps the last converged name, because the registration
// persists in the cluster state that the data volumes retain.
func TestStorageContractPublishesTheRepositoryOnlyOnceRegistered(t *testing.T) {
	t.Parallel()

	f := goldenMinimal().withBucket()
	name := snapshotrepository.RepositoryName(f.server)

	assert.Empty(t, renderContract(t, f, identityBucket(""), "").Spec.SnapshotRepository, "not yet registered")
	assert.Equal(t, name, renderContract(t, f, identityBucket(""), name).Spec.SnapshotRepository)
	assert.Empty(t, renderContract(t, f, nil, name).Spec.SnapshotRepository, "a dropped bucket clears the name")

	f.server.Spec.Suspend = true
	assert.Equal(t, name, renderContract(t, f, nil, name).Spec.SnapshotRepository, "suspension keeps the name")
}

// The message names the SearchConfig, the holder or that no owner controls
// it, and the field to change.
func TestContractTakenMessageNamesTheHolderAndTheRemedy(t *testing.T) {
	t.Parallel()

	message := ContractTakenMessage("my-storage-config", &metav1.OwnerReference{
		Kind: "SearchServer", Name: "other",
	})
	assert.Contains(t, message, `SearchConfig "my-storage-config"`)
	assert.Contains(t, message, `SearchServer "other"`)
	assert.Contains(t, message, "spec.searchConfig")

	unowned := ContractTakenMessage("my-storage-config", nil)
	assert.Contains(t, unowned, `SearchConfig "my-storage-config"`)
	assert.Contains(t, unowned, "no owner controls it")
	assert.Contains(t, unowned, "spec.searchConfig")
}

// The generated password lands in the user Secret verbatim, under the
// file-realm keys.
func TestCredentialsComponentCarriesThePassword(t *testing.T) {
	t.Parallel()

	comp, err := CredentialsComponent(goldenMinimal().server, credentials.Password{Value: "s3cret"}, "")
	objects := previewObjects(t, comp, err)

	secrets := map[string]*corev1.Secret{}
	for _, obj := range objects {
		secret, ok := obj.(*corev1.Secret)
		require.True(t, ok)
		secrets[secret.Name] = secret
	}

	user := secrets["my-cluster-es-es-user"]
	require.NotNil(t, user)
	assert.Equal(t, []byte("camunda"), user.Data["username"])
	assert.Equal(t, []byte("s3cret"), user.Data["password"])
	assert.Equal(t, []byte("camunda"), user.Data["roles"])

	roles := secrets["my-cluster-es-es-roles"]
	require.NotNil(t, roles)
	assert.Equal(t, CamundaRole, string(roles.Data["roles.yml"]))
}

// A password that came from an existing Secret binds its apply to that
// Secret, or a delete between the read and the apply recreates the Secret with
// the old password. The role Secret holds no credential and takes no
// precondition.
func TestCredentialsComponentCarriesTheApplyPrecondition(t *testing.T) {
	t.Parallel()

	server := goldenMinimal().server

	comp, err := CredentialsComponent(server, credentials.Password{Value: "s3cret", SourceUID: "uid-1"}, "")
	annotations := map[string]map[string]string{}
	for _, obj := range previewObjects(t, comp, err) {
		annotations[obj.GetName()] = obj.GetAnnotations()
	}
	assert.Equal(
		t,
		map[string]string{credentials.PreconditionAnnotation: "uid-1"},
		annotations["my-cluster-es-es-user"],
	)
	assert.Empty(t, annotations["my-cluster-es-es-roles"])

	fresh, err := CredentialsComponent(server, credentials.Password{Value: "s3cret"}, "")
	for _, obj := range previewObjects(t, fresh, err) {
		assert.Empty(t, obj.GetAnnotations(), obj.GetName())
	}
}
