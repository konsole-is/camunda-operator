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

package databasebackup

import (
	"encoding/json"
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

const (
	// cleanupComponentName is the camunda.io/component of the cleanup Job.
	cleanupComponentName = "cleanup"
	// cleanupNameSuffix ends every cleanup Job name.
	cleanupNameSuffix = "-cleanup"
)

// CleanupJobInput is everything the cleanup Job of one deleted backup renders
// from. The finalizer resolves it. The builder only shapes it.
type CleanupJobInput struct {
	// Backup is the DatabaseBackup whose dump object is removed.
	Backup *v1.DatabaseBackup
	// Pod shapes the pod the way it shaped the pod of the dump Job, so the
	// cleanup runs on the same pod identity surface. Nil means defaults. Its
	// environment and its resources reach the delete container.
	Pod *v1.DumpPodSpec
	// Bucket is the bucket contract. It uses workload identity. The manager
	// cleans a bucket with static credentials directly.
	Bucket *v1.ObjectStorageConfig
	// ServiceAccountName is the ServiceAccount that the identity of the
	// bucket is bound to. The delete runs as it, like the upload did. Empty
	// means the default account of the namespace.
	ServiceAccountName string
	// ObjectKey is the exact key of the dump to remove.
	ObjectKey string
	// CLIImage is the camunda-operator-cli image. Its delete subcommand
	// runs.
	CLIImage string
}

// BuildCleanupJob renders the Job that removes the dump object of a deleted
// backup where the identity of the bucket lives. The Job is one
// camunda-operator-cli delete container with the pod identity surface of the
// dump Job: the account, the workload-identity pod labels of the bucket, and
// the pod block. The delete is idempotent, so the Job can retry.
func BuildCleanupJob(in CleanupJobInput) (*batchv1.Job, error) {
	if in.CLIImage == "" {
		return nil, fmt.Errorf(
			"building the cleanup Job of %q: the camunda-operator-cli image is empty", in.Backup.Name,
		)
	}

	spec, err := json.Marshal(in.Bucket.Spec)
	if err != nil {
		return nil, fmt.Errorf("encoding the bucket spec of %q: %w", in.Bucket.Name, err)
	}

	pod := podOrDefault(in.Pod)
	managed := jobLabels(in.Backup, cleanupComponentName)

	security := containerSecurity(operatorUID)
	security.ReadOnlyRootFilesystem = new(true)

	env := []corev1.EnvVar{
		{Name: EnvUploadKey, Value: in.ObjectKey},
		{Name: EnvUploadStorageName, Value: in.Bucket.Name},
		{Name: EnvUploadStorageSpec, Value: string(spec)},
	}
	container := corev1.Container{
		Name:            "delete",
		Image:           in.CLIImage,
		Args:            []string{"delete"},
		Env:             mergeEnv(env, pod.ExtraEnv),
		EnvFrom:         pod.ExtraEnvFrom,
		SecurityContext: security,
	}
	if pod.Resources != nil {
		container.Resources = *pod.Resources
	}
	template := podTemplate(pod, in.Bucket, managed, in.ServiceAccountName)
	template.Spec.Containers = []corev1.Container{container}

	return &batchv1.Job{
		TypeMeta: metav1.TypeMeta{APIVersion: "batch/v1", Kind: "Job"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      CleanupJobName(in.Backup),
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

// CleanupJobName returns the name of the cleanup Job of one backup. It
// derives from the backup name alone, bounded like the name of the dump Job,
// so a finalizer that re-enters finds the Job that it already created.
func CleanupJobName(backup *v1.DatabaseBackup) string {
	return labels.BoundedName(backup.Name, validation.DNS1123LabelMaxLength-len(cleanupNameSuffix)) +
		cleanupNameSuffix
}
