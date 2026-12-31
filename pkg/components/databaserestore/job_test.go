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

package databaserestore

import (
	"flag"
	"slices"
	"strings"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/testing/golden"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

// updateGolden refreshes the golden manifests with the rendered output:
// go test ./pkg/components/databaserestore/ -run Golden -update-golden
var updateGolden = flag.Bool("update-golden", false, "update golden files")

// testObjectKey is the dump key that the fixture backup recorded.
const testObjectKey = "clusters/my-cluster-ns/_databases/my-database/" +
	"2c8b0e6e-5f0a-4c25-9d5b-4d1d0f4b1a10/database.dump"

// jobPreview adapts the built Job to the golden previewer.
type jobPreview struct{ input JobInput }

func (p jobPreview) Preview() (client.Object, error) { return BuildJob(p.input) }

func goldenScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	return scheme
}

func restore() *v1.DatabaseRestore {
	return &v1.DatabaseRestore{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-cluster-restore",
			Namespace: "my-cluster-ns",
			UID:       "9d4c1f77-2b3e-4a58-8c0d-7e5f6a1b2c34",
		},
		Spec: v1.DatabaseRestoreSpec{
			DatabaseConfigRef: "my-database",
			Source: v1.DatabaseRestoreSource{
				BackupRef: &v1.LogicalBackupRef{Name: "my-cluster-1748937221000"},
			},
		},
	}
}

func s3Bucket(auth v1.S3StorageAuth) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "my-backup-config"},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3: &v1.S3Storage{
				BucketName: "camunda-backups",
				BasePath:   "clusters",
				Region:     "eu-west-1",
				Endpoint:   "http://minio.minio.svc:9000",
				Auth:       auth,
			},
		},
	}
}

func s3Credentials() v1.S3StorageAuth {
	return v1.S3StorageAuth{
		Type: v1.ObjectStorageAuthTypeCredentials,
		Credentials: &v1.S3Credentials{
			SecretRef: v1.S3CredentialsSecretRef{
				Name:               "minio-credentials",
				AccessKeyIDKey:     "accessKeyId",
				SecretAccessKeyKey: "secretAccessKey",
			},
		},
	}
}

func input() JobInput {
	return JobInput{
		Restore:            restore(),
		Bucket:             s3Bucket(s3Credentials()),
		BucketSecretName:   "my-cluster-camunda-backup-credentials",
		DBSecretName:       "my-cluster-camunda-db-credentials",
		DBUsernameKey:      "username",
		DBPasswordKey:      "password",
		ServiceAccountName: "my-cluster-camunda",
		ServerVersion:      "17",
		Host:               "postgres.databases.svc",
		Port:               5432,
		Database:           "camunda",
		ObjectKey:          testObjectKey,
		CLIImage:           "ghcr.io/konsole-is/camunda-operator-cli:0.1.0",
		StorageClaim:       "camunda-storage-0123456789abcdef0123456789abcdef01234567",
	}
}

func TestJobGoldenS3Credentials(t *testing.T) {
	t.Parallel()

	in := input()
	in.Pod = &v1.DumpPodSpec{
		Resources: &corev1.ResourceRequirements{
			Requests: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("512Mi")},
		},
		ExtraEnv:       []corev1.EnvVar{{Name: "PGSSLMODE", Value: "require"}},
		PodLabels:      map[string]string{"team": "data"},
		PodAnnotations: map[string]string{"sidecar.istio.io/inject": "false"},
		Scheduling: &v1.SchedulingSpec{
			Tolerations: []corev1.Toleration{{Key: "backups", Operator: corev1.TolerationOpExists}},
		},
		ScratchVolume: &v1.ScratchVolumeSpec{SizeLimit: new(resource.MustParse("50Gi"))},
	}

	golden.AssertYAML(
		t, "testdata/golden/s3-credentials/job.yaml", jobPreview{in},
		golden.WithScheme(goldenScheme(t)), golden.Update(*updateGolden),
	)
}

// A Job runs one pod, so it gets no default rule and no filled-in selector.
func TestJobPassesTheSchedulingThrough(t *testing.T) {
	t.Parallel()

	in := input()
	job, err := BuildJob(in)
	require.NoError(t, err)
	assert.Nil(t, job.Spec.Template.Spec.Affinity)

	in.Pod = &v1.DumpPodSpec{Scheduling: &v1.SchedulingSpec{
		PodAntiAffinity: &corev1.PodAntiAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
				{TopologyKey: corev1.LabelHostname},
			},
		},
		TopologySpreadConstraints: []corev1.TopologySpreadConstraint{{
			MaxSkew: 1, TopologyKey: corev1.LabelTopologyZone, WhenUnsatisfiable: corev1.DoNotSchedule,
		}},
	}}
	job, err = BuildJob(in)
	require.NoError(t, err)

	pod := job.Spec.Template.Spec
	assert.Equal(t, &corev1.Affinity{PodAntiAffinity: in.Pod.Scheduling.PodAntiAffinity}, pod.Affinity)
	assert.Equal(t, in.Pod.Scheduling.TopologySpreadConstraints, pod.TopologySpreadConstraints)
}

func TestJobGoldenS3WorkloadIdentity(t *testing.T) {
	t.Parallel()

	in := input()
	in.Bucket = s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity})
	in.BucketSecretName = ""

	golden.AssertYAML(
		t, "testdata/golden/s3-workload-identity/job.yaml", jobPreview{in},
		golden.WithScheme(goldenScheme(t)), golden.Update(*updateGolden),
	)
}

func TestJobGoldenScratchPVC(t *testing.T) {
	t.Parallel()

	in := input()
	in.Pod = &v1.DumpPodSpec{
		ScratchVolume: &v1.ScratchVolumeSpec{
			SizeLimit:        new(resource.MustParse("200Gi")),
			StorageClassName: new("fast"),
		},
	}

	golden.AssertYAML(
		t, "testdata/golden/scratch-pvc/job.yaml", jobPreview{in},
		golden.WithScheme(goldenScheme(t)), golden.Update(*updateGolden),
	)
}

// TestBuildJobConnectsAsTheOwnerOfTheTargetDatabase pins the connection half
// of the restore container, and with it the one rule that decides whether a
// restore works at all.
//
// pg_restore --clean drops every object before it recreates it, and
// PostgreSQL lets only the owner of an object drop it. The objects of a
// database belong to its application role. The backup role that pg_dump runs
// as owns nothing (pkg/pgbootstrap EnsureBackupUser), so every DROP of the
// restore fails with "must be owner of table" and the data of the backup
// never lands. The Job therefore connects as the application role.
func TestBuildJobConnectsAsTheOwnerOfTheTargetDatabase(t *testing.T) {
	t.Parallel()

	job, err := BuildJob(input())
	require.NoError(t, err)

	pod := job.Spec.Template.Spec
	require.Len(t, pod.InitContainers, 3)
	require.Len(t, pod.Containers, 1)

	restoreContainer := pod.Containers[0]
	assert.Equal(
		t,
		[]string{
			"pg_restore", "--clean", "--if-exists", "--no-owner",
			"--dbname=camunda", "/scratch/database.dump",
		},
		restoreContainer.Command,
	)

	for _, container := range []corev1.Container{pod.InitContainers[2], restoreContainer} {
		assert.Equal(t, "postgres.databases.svc", envValue(container, "PGHOST"), container.Name)
		assert.Equal(t, "5432", envValue(container, "PGPORT"), container.Name)
		assert.Equal(t, "camunda", envValue(container, "PGDATABASE"), container.Name)
		assert.Equal(t, "postgres:17", container.Image, container.Name)

		user := secretRef(t, container, "PGUSER")
		assert.Equal(t, "my-cluster-camunda-db-credentials", user.Name, container.Name)
		assert.Equal(t, "username", user.Key, container.Name)

		password := secretRef(t, container, "PGPASSWORD")
		assert.Equal(t, "my-cluster-camunda-db-credentials", password.Name, container.Name)
		assert.Equal(t, "password", password.Key, container.Name)
	}

	download := pod.InitContainers[0]
	assert.Equal(t, []string{"download"}, download.Args)
	assert.Equal(t, "/scratch/database.dump", envValue(download, EnvDownloadFile))
	assert.Equal(t, testObjectKey, envValue(download, EnvDownloadKey))
}

// The drop empties the database, so the archive must prove that pg_restore
// can read it before the drop runs.
func TestBuildJobListsTheArchiveBeforeTheDrop(t *testing.T) {
	t.Parallel()

	job, err := BuildJob(input())
	require.NoError(t, err)

	pod := job.Spec.Template.Spec
	names := make([]string, 0, len(pod.InitContainers))
	for _, container := range pod.InitContainers {
		names = append(names, container.Name)
	}
	assert.Equal(t, []string{"download", "verify", "drop"}, names)

	verify := pod.InitContainers[1]
	assert.Equal(
		t,
		[]string{"pg_restore", "--list", "--file=/dev/null", "/scratch/database.dump"},
		verify.Command,
	)
	assert.Equal(t, "postgres:17", verify.Image)
	assert.Equal(t, []corev1.VolumeMount{{Name: "scratch", MountPath: "/scratch"}}, verify.VolumeMounts)
}

func TestBuildJobCarriesTheOwnerLabelsAndTheUID(t *testing.T) {
	t.Parallel()

	job, err := BuildJob(input())
	require.NoError(t, err)

	want := map[string]string{
		labels.DatabaseRestoreKey: "my-cluster-restore",
		labels.ComponentKey:       ComponentName,
		labels.ManagedByKey:       labels.ManagedBy,
		RestoreUIDLabel:           "9d4c1f77-2b3e-4a58-8c0d-7e5f6a1b2c34",
	}
	assert.Equal(t, want, job.Labels)
	for key, value := range want {
		assert.Equal(t, value, job.Spec.Template.Labels[key], key)
	}
	assert.NotContains(t, job.Spec.Template.Labels, labels.ClusterKey)

	assert.Equal(t, "my-cluster-ns", job.Namespace)
	assert.Equal(t, "my-cluster-restore-pg-restore", job.Name)
	assert.Empty(t, job.OwnerReferences, "the caller sets the controller reference")
}

func TestBuildJobPodCarriesTheStorageClaimAndNoClusterUID(t *testing.T) {
	t.Parallel()

	in := input()
	in.Pod = &v1.DumpPodSpec{PodLabels: map[string]string{
		labels.StorageClaimKey: "user-value",
		labels.ClusterUIDKey:   "uid-of-a-cluster",
	}}
	job, err := BuildJob(in)
	require.NoError(t, err)

	// The pod carries the claim, and a user label cannot hide it. It carries
	// no cluster UID, not even from a user label, or a cluster counts it as
	// its own.
	assert.Equal(t, labels.OwnerName(in.StorageClaim), job.Spec.Template.Labels[labels.StorageClaimKey])
	assert.NotContains(t, job.Spec.Template.Labels, labels.ClusterUIDKey)
	assert.NotContains(t, job.Labels, labels.StorageClaimKey, "the gate reads the template of a Job")
}

func TestBuildJobRunsUnderTheServiceAccountOfTheRestore(t *testing.T) {
	t.Parallel()

	job, err := BuildJob(input())
	require.NoError(t, err)

	pod := job.Spec.Template.Spec
	assert.Equal(t, "my-cluster-camunda", pod.ServiceAccountName)
	assert.Equal(t, corev1.RestartPolicyNever, pod.RestartPolicy)

	// A PVC-backed scratch volume is commonly root-owned. The fsGroup makes
	// the kubelet hand it to the postgres group, so both containers can write
	// it.
	require.NotNil(t, pod.SecurityContext.FSGroup)
	assert.Equal(t, int64(999), *pod.SecurityContext.FSGroup)

	require.NotNil(t, job.Spec.ActiveDeadlineSeconds)
	assert.Equal(t, DefaultActiveDeadlineSeconds, *job.Spec.ActiveDeadlineSeconds)
	require.NotNil(t, job.Spec.BackoffLimit)
	assert.Equal(t, int32(3), *job.Spec.BackoffLimit)
}

func TestBuildJobRejectsAnEmptyCLIImage(t *testing.T) {
	t.Parallel()

	in := input()
	in.CLIImage = ""

	_, err := BuildJob(in)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "camunda-operator-cli image is empty")
}

func TestBuildJobRejectsAStorageClassWithoutASizeLimit(t *testing.T) {
	t.Parallel()

	in := input()
	in.Pod = &v1.DumpPodSpec{
		ScratchVolume: &v1.ScratchVolumeSpec{StorageClassName: new("fast")},
	}

	_, err := BuildJob(in)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "storage class needs a sizeLimit")
}

func TestJobNameDerivesFromTheRestoreAlone(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "my-cluster-restore-pg-restore", JobName(restore()))
}

// TestLongRestoreNamesRenderAValidJob pins the bounds. A restore name can be a
// full DNS subdomain (253 characters), but the Job name and every label value
// are DNS labels (63). The builder truncates both deterministically and keeps
// them unique with a hash of the full name.
func TestLongRestoreNamesRenderAValidJob(t *testing.T) {
	t.Parallel()

	for _, length := range []int{63, 100, 253} {
		in := input()
		in.Restore.Name = strings.Repeat("r", length)
		job, err := BuildJob(in)
		require.NoError(t, err, length)

		assert.Empty(t, validation.IsDNS1123Label(job.Name), "%d: %s", length, job.Name)
		assert.True(t, strings.HasSuffix(job.Name, jobNameSuffix), job.Name)
		for key, value := range job.Labels {
			assert.Empty(t, validation.IsValidLabelValue(value), "%d: %s=%s", length, key, value)
		}
		for key, value := range job.Spec.Template.Labels {
			assert.Empty(t, validation.IsValidLabelValue(value), "%d: %s=%s", length, key, value)
		}

		sibling := input()
		sibling.Restore.Name = strings.Repeat("r", length-1) + "s"
		siblingJob, err := BuildJob(sibling)
		require.NoError(t, err)
		if length > validation.DNS1123LabelMaxLength-len(jobNameSuffix) {
			assert.NotEqual(t, job.Name, siblingJob.Name, length)
		}
		assert.Equal(t, JobName(in.Restore), job.Name, length)
	}
}

func TestJobBelongsToChecksTheUIDLabel(t *testing.T) {
	t.Parallel()

	in := input()
	in.Restore.UID = "uid-1"
	job, err := BuildJob(in)
	require.NoError(t, err)
	assert.True(t, JobBelongsTo(job, in.Restore))

	stranger := in.Restore.DeepCopy()
	stranger.UID = "uid-2"
	assert.False(t, JobBelongsTo(job, stranger))
	assert.False(t, JobBelongsTo(&batchv1.Job{}, in.Restore), "no label means not ours")
}

// TestBuildJobEnvOfTheJobWins pins the precedence. The extras of the pod block
// reach every container. An extra that names a connection variable or a
// contract variable does not replace the Job's own, and no name appears twice.
func TestBuildJobEnvOfTheJobWins(t *testing.T) {
	t.Parallel()

	in := input()
	in.Pod = &v1.DumpPodSpec{
		ExtraEnv: []corev1.EnvVar{
			{Name: "PGHOST", Value: "evil.example"},
			{Name: "PGSSLMODE", Value: "require"},
			{Name: EnvDownloadKey, Value: "somewhere/else"},
		},
		ExtraEnvFrom: []corev1.EnvFromSource{{
			Prefix: "X_",
			ConfigMapRef: &corev1.ConfigMapEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{Name: "extras"},
			},
		}},
	}
	job, err := BuildJob(in)
	require.NoError(t, err)

	download := job.Spec.Template.Spec.InitContainers[0]
	assert.Equal(t, in.ObjectKey, envValue(download, EnvDownloadKey))
	assert.Equal(t, 1, countEnv(download, EnvDownloadKey))
	assert.Equal(t, "require", envValue(download, "PGSSLMODE"))

	drop := job.Spec.Template.Spec.InitContainers[2]
	restoreContainer := job.Spec.Template.Spec.Containers[0]
	for _, container := range []corev1.Container{drop, restoreContainer} {
		assert.Equal(t, "postgres.databases.svc", envValue(container, "PGHOST"), container.Name)
		assert.Equal(t, 1, countEnv(container, "PGHOST"), container.Name)
		assert.Equal(t, "require", envValue(container, "PGSSLMODE"), container.Name)
	}

	for _, container := range []corev1.Container{download, drop, restoreContainer} {
		require.Len(t, container.EnvFrom, 1, container.Name)
		assert.Equal(t, "X_", container.EnvFrom[0].Prefix, container.Name)
	}
}

// TestBuildJobCommandsSurviveKubernetesExpansion pins that the containers start
// with the commands as rendered. Kubernetes turns $$ into $ and expands
// $(NAME) in a command and its arguments.
func TestBuildJobCommandsSurviveKubernetesExpansion(t *testing.T) {
	t.Parallel()

	job, err := BuildJob(input())
	require.NoError(t, err)

	pod := job.Spec.Template.Spec
	for _, container := range append(slices.Clone(pod.InitContainers), pod.Containers...) {
		for _, arg := range append(slices.Clone(container.Command), container.Args...) {
			assert.NotContains(t, arg, "$$", container.Name)
			assert.NotContains(t, arg, "$(", container.Name)
		}
	}
}

func TestBuildJobHonorsAnExplicitDeadlineAndImage(t *testing.T) {
	t.Parallel()

	in := input()
	in.PostgresImage = "mirror.example/postgres:17.4"
	in.Pod = &v1.DumpPodSpec{ActiveDeadlineSeconds: new(int64(7200))}

	job, err := BuildJob(in)
	require.NoError(t, err)
	assert.Equal(t, int64(7200), *job.Spec.ActiveDeadlineSeconds)
	assert.Equal(t, "mirror.example/postgres:17.4", job.Spec.Template.Spec.InitContainers[2].Image)
	assert.Equal(t, "mirror.example/postgres:17.4", job.Spec.Template.Spec.Containers[0].Image)
}

// The manager caches pods through an informer that labels.ManagedSelector
// scopes. A pod that the selector does not match is a pod that podstate.Stuck
// cannot see, and a container that cannot start then reads as progress.
func TestBuildJobPodsMatchTheManagedSelector(t *testing.T) {
	t.Parallel()

	in := input()
	in.Pod = &v1.DumpPodSpec{PodLabels: map[string]string{labels.ManagedByKey: "helm"}}

	job, err := BuildJob(in)
	require.NoError(t, err)

	assert.True(t, labels.ManagedSelector().Matches(k8slabels.Set(job.Spec.Template.Labels)))
}

func TestPodOfRestoreReadsTheUIDLabel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		podLabels map[string]string
		own       bool
	}{
		"the pg_restore pod": {
			podLabels: map[string]string{RestoreUIDLabel: "uid-restore"},
			own:       true,
		},
		"a pod of another restore": {
			podLabels: map[string]string{RestoreUIDLabel: "uid-other"},
		},
		// A user pod label can copy the restore UID onto a cluster pod. The
		// cluster UID that the operator sets still marks it as a cluster pod.
		"a cluster pod that carries the restore UID": {
			podLabels: map[string]string{RestoreUIDLabel: "uid-restore", labels.ClusterUIDKey: "uid-cluster"},
		},
		"a pod without labels": {},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.own, PodOfRestore(tc.podLabels, "uid-restore"))
		})
	}

	assert.False(t, PodOfRestore(map[string]string{}, ""), "an empty UID matches no pod")
}

func envValue(container corev1.Container, name string) string {
	for _, env := range container.Env {
		if env.Name == name {
			return env.Value
		}
	}

	return ""
}

func countEnv(container corev1.Container, name string) int {
	n := 0
	for _, env := range container.Env {
		if env.Name == name {
			n++
		}
	}

	return n
}

func secretRef(t *testing.T, container corev1.Container, name string) *corev1.SecretKeySelector {
	t.Helper()

	for _, env := range container.Env {
		if env.Name == name {
			require.NotNil(t, env.ValueFrom)
			require.NotNil(t, env.ValueFrom.SecretKeyRef)

			return env.ValueFrom.SecretKeyRef
		}
	}
	require.Fail(t, "the container sets no "+name)

	return nil
}
