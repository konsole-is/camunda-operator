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

// Package databasebackup renders the Jobs of a DatabaseBackup: the Job that
// dumps one logical database and uploads the archive to a bucket, and the Job
// that removes the archive where the identity of a bucket lives. It owns the
// UPLOAD_* environment contract with camunda-operator-cli. The package is
// pure: spec in, resources out, no API calls.
package databasebackup

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/validation"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

const (
	// ComponentName is the camunda.io/component of the dump Job and its pods.
	ComponentName = "dump"
	// scratchVolumeName is the volume that holds the dump between the two
	// containers.
	scratchVolumeName = "scratch"
	// scratchMountPath is where both containers see the scratch volume.
	scratchMountPath = "/scratch"
	// DumpFileName is the file that pg_dump writes and that the upload reads.
	// It is also the last segment of the object key in the bucket.
	DumpFileName = "database.dump"
	// databasesSegment is the key segment under the namespace that holds the
	// dumps of every DatabaseConfig of that namespace. No Kubernetes name
	// starts with an underscore, so the prefix <basePath>/<namespace>/<cluster>
	// of a cluster never equals it.
	databasesSegment = "_databases"
	// defaultBackoffLimit bounds the pod retries of the Job. A dump that
	// fails three times needs a human, not a fourth pod.
	defaultBackoffLimit = int32(3)
	// DefaultActiveDeadlineSeconds is the deadline of a Job whose pod block
	// sets none: 24 hours. The value is large so that a very large dump
	// completes. It is not unbounded because a pod that cannot start uses no
	// backoff. Examples are an image that does not pull and a volume that
	// does not bind.
	DefaultActiveDeadlineSeconds = int64(24 * 60 * 60)
	// postgresUID is the uid of the postgres user in the upstream image. It
	// is also the fsGroup of the pod. A storage class commonly hands over a
	// PVC-backed scratch volume root-owned, and the fsGroup lets pg_dump
	// write to it.
	postgresUID = int64(999)
	// operatorUID is the uid of the distroless nonroot user that the
	// operator image runs as.
	operatorUID = int64(65532)
	// BackupUIDLabel carries the UID of the DatabaseBackup that a Job works
	// for. A reconcile checks it before it adopts a Job by name. A leftover
	// Job of a deleted and recreated backup with the same name is therefore
	// never tracked as the Job of this backup.
	BackupUIDLabel = "camunda.io/database-backup-uid"
	// jobNameSuffix ends every dump Job name.
	jobNameSuffix = "-dump"
)

// JobInput is everything the dump Job of one backup renders from. The
// controller resolves it. The builder only shapes it.
type JobInput struct {
	// Backup is the DatabaseBackup the Job works for. It gives the Job its
	// namespace and its name.
	Backup *v1.DatabaseBackup
	// Pod shapes the pod. Nil means defaults. Its extraEnv and extraEnvFrom
	// reach every container.
	Pod *v1.DumpPodSpec
	// DumpEnv reaches the dump container only. The upload container never
	// takes it, because cloud SDKs read endpoint, proxy, and configuration
	// variables from the environment.
	DumpEnv *v1.DumpEnvSpec
	// PostgresImage is the image of the dump container. Empty means
	// postgres:<ServerVersion>.
	PostgresImage string
	// Bucket is the bucket contract that receives the dump.
	Bucket *v1.ObjectStorageConfig
	// BucketSecretName is the credentials Secret of the bucket in the
	// namespace of the backup. Empty means workload identity.
	BucketSecretName string
	// DBSecretName is the Secret of the backup user of the database in the
	// namespace of the backup. DBUsernameKey and DBPasswordKey name its keys.
	DBSecretName  string
	DBUsernameKey string
	DBPasswordKey string
	// ServiceAccountName is the ServiceAccount of the pod. Empty means the
	// default account of the namespace.
	ServiceAccountName string
	// ServerVersion is the major version of the database server. The dump
	// container runs client tools of that major.
	ServerVersion string
	// Host, Port, and Database locate the logical database to dump.
	Host     string
	Port     int32
	Database string
	// ObjectKey is the full key of the dump in the bucket.
	ObjectKey string
	// CLIImage is the camunda-operator-cli image. Its upload subcommand
	// streams the dump to the bucket.
	CLIImage string
}

// BuildJob renders the Job that dumps the logical database and uploads the
// archive. An initContainer runs pg_dump into the scratch volume. The main
// container streams the file to the bucket, so the Job succeeds only when
// the upload succeeded. The two containers run in turn, and one resource
// block sizes both. The effective request of the pod is the maximum, not
// the sum.
//
// The Job carries no owner reference. The caller sets the controller
// reference before it creates the Job.
func BuildJob(in JobInput) (*batchv1.Job, error) {
	if in.CLIImage == "" {
		return nil, fmt.Errorf("building the dump Job of %q: the camunda-operator-cli image is empty", in.Backup.Name)
	}

	pod := podOrDefault(in.Pod)
	if err := requireSizedClaim(pod); err != nil {
		return nil, fmt.Errorf("building the dump Job of %q: %w", in.Backup.Name, err)
	}

	spec, err := json.Marshal(in.Bucket.Spec)
	if err != nil {
		return nil, fmt.Errorf("encoding the bucket spec of %q: %w", in.Bucket.Name, err)
	}

	managed := jobLabels(in.Backup, ComponentName)
	template := podTemplate(pod, in.Bucket, managed, in.ServiceAccountName)
	template.Spec.SecurityContext.FSGroup = new(postgresUID)
	template.Spec.InitContainers = []corev1.Container{dumpContainer(in, pod)}
	template.Spec.Containers = []corev1.Container{uploadContainer(in, pod, string(spec))}
	template.Spec.Volumes = []corev1.Volume{scratchVolume(pod)}

	return &batchv1.Job{
		TypeMeta: metav1.TypeMeta{APIVersion: "batch/v1", Kind: "Job"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      JobName(in.Backup),
			Namespace: in.Backup.Namespace,
			Labels:    managed,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:          new(defaultBackoffLimit),
			ActiveDeadlineSeconds: activeDeadline(pod),
			Template:              template,
		},
	}, nil
}

func podOrDefault(pod *v1.DumpPodSpec) *v1.DumpPodSpec {
	if pod == nil {
		return &v1.DumpPodSpec{}
	}

	return pod
}

func requireSizedClaim(pod *v1.DumpPodSpec) error {
	if pod.ScratchVolume != nil && pod.ScratchVolume.StorageClassName != nil && pod.ScratchVolume.SizeLimit == nil {
		return errors.New("a scratch volume with a storage class needs a sizeLimit")
	}

	return nil
}

// jobLabels returns the labels of a Job of backup. The owner label carries
// the bounded name, and the UID label carries the identity that never
// truncates.
func jobLabels(backup *v1.DatabaseBackup, component string) map[string]string {
	managed := labels.Managed(labels.DatabaseBackup(backup.Name), component)
	managed[BackupUIDLabel] = string(backup.UID)

	return managed
}

// podTemplate returns the pod template that both Jobs share: the labels, the
// annotations, the account, the security context, and the scheduling of the
// pod block. The caller adds the containers and the volumes.
func podTemplate(
	pod *v1.DumpPodSpec,
	bucket *v1.ObjectStorageConfig,
	managed map[string]string,
	account string,
) corev1.PodTemplateSpec {
	// The workload-identity pod label is operator-required. Without it, the
	// Azure webhook injects no token, whatever the ServiceAccount carries.
	podLabels := labels.Merge(pod.PodLabels, labels.Merge(bucket.WorkloadIdentityPodLabels(), managed))

	template := corev1.PodTemplateSpec{
		ObjectMeta: metav1.ObjectMeta{
			Labels:      podLabels,
			Annotations: pod.PodAnnotations,
		},
		Spec: corev1.PodSpec{
			RestartPolicy:      corev1.RestartPolicyNever,
			ServiceAccountName: account,
			SecurityContext: &corev1.PodSecurityContext{
				RunAsNonRoot:   new(true),
				SeccompProfile: &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
			},
		},
	}

	if pod.Scheduling != nil {
		template.Spec.Tolerations = pod.Scheduling.Tolerations
		if pod.Scheduling.NodeAffinity != nil || pod.Scheduling.PodAffinity != nil {
			template.Spec.Affinity = &corev1.Affinity{
				NodeAffinity: pod.Scheduling.NodeAffinity,
				PodAffinity:  pod.Scheduling.PodAffinity,
			}
		}
	}

	return template
}

// dumpContainer runs pg_dump of the entire logical database into the scratch
// volume. The archive format (-Fc) restores with pg_restore and compresses
// by default. The variables of the Job win over the dump block, and the dump
// block wins over the pod block.
func dumpContainer(in JobInput, pod *v1.DumpPodSpec) corev1.Container {
	env := []corev1.EnvVar{
		{Name: "PGHOST", Value: in.Host},
		{Name: "PGPORT", Value: strconv.FormatInt(int64(in.Port), 10)},
		{Name: "PGDATABASE", Value: in.Database},
		secretEnv("PGUSER", in.DBSecretName, in.DBUsernameKey),
		secretEnv("PGPASSWORD", in.DBSecretName, in.DBPasswordKey),
	}

	envFrom := slices.Clone(pod.ExtraEnvFrom)
	if in.DumpEnv != nil {
		env = mergeEnv(env, in.DumpEnv.ExtraEnv)
		envFrom = append(envFrom, in.DumpEnv.ExtraEnvFrom...)
	}

	image := in.PostgresImage
	if image == "" {
		image = "postgres:" + in.ServerVersion
	}

	container := corev1.Container{
		Name:  "dump",
		Image: image,
		Command: []string{
			"pg_dump",
			"--format=custom",
			"--no-password",
			"--file=" + scratchMountPath + "/" + DumpFileName,
		},
		Env:             mergeEnv(env, pod.ExtraEnv),
		EnvFrom:         envFrom,
		SecurityContext: containerSecurity(postgresUID),
		VolumeMounts:    []corev1.VolumeMount{{Name: scratchVolumeName, MountPath: scratchMountPath}},
	}
	if pod.Resources != nil {
		container.Resources = *pod.Resources
	}

	return container
}

func secretEnv(name, secret, key string) corev1.EnvVar {
	return corev1.EnvVar{
		Name: name,
		ValueFrom: &corev1.EnvVarSource{
			SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: secret},
				Key:                  key,
			},
		},
	}
}

// mergeEnv combines the variables of own with the extras, by name. A name of
// own always wins, and a name of own appears once. A duplicate can therefore
// neither redirect the dump nor make the create fail on a duplicate key.
func mergeEnv(own, extra []corev1.EnvVar) []corev1.EnvVar {
	merged := make([]corev1.EnvVar, 0, len(own)+len(extra))
	merged = append(merged, own...)
	for _, env := range extra {
		if slices.ContainsFunc(own, func(o corev1.EnvVar) bool { return o.Name == env.Name }) {
			continue
		}
		merged = append(merged, env)
	}

	return merged
}

// containerSecurity is the restricted-profile security context of one
// container that runs as the given non-root uid.
func containerSecurity(uid int64) *corev1.SecurityContext {
	return &corev1.SecurityContext{
		RunAsUser:                new(uid),
		RunAsGroup:               new(uid),
		RunAsNonRoot:             new(true),
		AllowPrivilegeEscalation: new(false),
		Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
	}
}

// uploadContainer streams the archive to the bucket through the upload
// subcommand of camunda-operator-cli. It takes the environment of the pod
// block, never the dump block.
func uploadContainer(in JobInput, pod *v1.DumpPodSpec, spec string) corev1.Container {
	env := make([]corev1.EnvVar, 0, 6)
	env = append(
		env,
		corev1.EnvVar{Name: EnvUploadFile, Value: scratchMountPath + "/" + DumpFileName},
		corev1.EnvVar{Name: EnvUploadKey, Value: in.ObjectKey},
		corev1.EnvVar{Name: EnvUploadStorageName, Value: in.Bucket.Name},
		corev1.EnvVar{Name: EnvUploadStorageSpec, Value: spec},
	)
	env = append(env, credentialEnv(in)...)

	security := containerSecurity(operatorUID)
	security.ReadOnlyRootFilesystem = new(true)

	container := corev1.Container{
		Name:            "upload",
		Image:           in.CLIImage,
		Args:            []string{"upload"},
		Env:             mergeEnv(env, pod.ExtraEnv),
		EnvFrom:         pod.ExtraEnvFrom,
		SecurityContext: security,
		VolumeMounts:    []corev1.VolumeMount{{Name: scratchVolumeName, MountPath: scratchMountPath}},
	}
	if pod.Resources != nil {
		container.Resources = *pod.Resources
	}

	return container
}

// credentialEnv projects the static credentials of the bucket, key by key in
// the contract's own order. The subcommand rebuilds the Secret data from them
// and hands it to the one mapping in objectstore.CredentialsFrom. Workload
// identity projects nothing. The provider chain then authenticates as the
// ServiceAccount of the pod.
func credentialEnv(in JobInput) []corev1.EnvVar {
	credentials := in.Bucket.CredentialsSecret()
	if in.BucketSecretName == "" || credentials == nil {
		return nil
	}

	env := make([]corev1.EnvVar, 0, len(credentials.Keys)+1)
	env = append(env, corev1.EnvVar{
		Name:  EnvUploadCredentialKeys,
		Value: strings.Join(credentials.Keys, ","),
	})
	for i, key := range credentials.Keys {
		env = append(env, secretEnv(
			EnvUploadCredentialPrefix+strconv.Itoa(i), in.BucketSecretName, key,
		))
	}

	return env
}

// scratchVolume returns the volume that holds the dump. It is an emptyDir
// bounded by sizeLimit, or a generic ephemeral PersistentVolumeClaim when a
// storage class is set. The claim lets a dump larger than the node's
// ephemeral storage fit.
func scratchVolume(pod *v1.DumpPodSpec) corev1.Volume {
	scratch := corev1.Volume{Name: scratchVolumeName}

	switch {
	case pod.ScratchVolume != nil && pod.ScratchVolume.StorageClassName != nil:
		scratch.Ephemeral = &corev1.EphemeralVolumeSource{
			VolumeClaimTemplate: &corev1.PersistentVolumeClaimTemplate{
				Spec: corev1.PersistentVolumeClaimSpec{
					AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
					StorageClassName: pod.ScratchVolume.StorageClassName,
					Resources: corev1.VolumeResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceStorage: *pod.ScratchVolume.SizeLimit,
						},
					},
				},
			},
		}
	case pod.ScratchVolume != nil && pod.ScratchVolume.SizeLimit != nil:
		scratch.EmptyDir = &corev1.EmptyDirVolumeSource{SizeLimit: pod.ScratchVolume.SizeLimit}
	default:
		scratch.EmptyDir = &corev1.EmptyDirVolumeSource{}
	}

	return scratch
}

// JobName returns the name of the dump Job of one backup. It derives from
// the backup name alone, so a reconcile that re-enters after a crash finds
// the Job that it already created. A backup name can be a full DNS
// subdomain, but a Job name is a DNS label, so BoundedName truncates a long
// name and keeps it unique with a hash of the whole name.
func JobName(backup *v1.DatabaseBackup) string {
	return labels.BoundedName(backup.Name, validation.DNS1123LabelMaxLength-len(jobNameSuffix)) + jobNameSuffix
}

// activeDeadline returns the deadline of the pod block, or the production
// default when it sets none.
func activeDeadline(pod *v1.DumpPodSpec) *int64 {
	if pod.ActiveDeadlineSeconds != nil {
		return pod.ActiveDeadlineSeconds
	}

	return new(DefaultActiveDeadlineSeconds)
}

// ObjectKey returns the key of the dump of one backup in the bucket:
// <basePath>/<namespace>/_databases/<databaseConfig>/<uid>/database.dump.
// An empty basePath means the bucket root, and the slashes around basePath
// drop, so a key never carries an empty segment. The UID of the backup makes
// the key unique to the backup, so a backup writes and deletes only its own
// object.
func ObjectKey(basePath, namespace, databaseConfig string, uid types.UID) string {
	segments := make([]string, 0, 6)
	if trimmed := strings.Trim(basePath, "/"); trimmed != "" {
		segments = append(segments, trimmed)
	}
	segments = append(segments, namespace, databasesSegment, databaseConfig, string(uid), DumpFileName)

	return strings.Join(segments, "/")
}

// JobBelongsTo reports whether job carries the identity of backup, that is
// the UID label that BuildJob and BuildCleanupJob stamp. A Job found by name
// with another UID is a leftover of a deleted and recreated backup of the
// same name, or a foreign Job. The reconcile must not adopt or delete it for
// this backup.
func JobBelongsTo(job *batchv1.Job, backup *v1.DatabaseBackup) bool {
	return job.Labels[BackupUIDLabel] == string(backup.UID)
}
