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

// Package logicalbackuprdbms renders the DatabaseBackup that dumps the
// logical database of a relational orchestration cluster for one
// LogicalBackupRDBMS. The package is pure: spec in, resources out, no API
// calls.
package logicalbackuprdbms

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

// ComponentName is the camunda.io/component of the DatabaseBackup of a
// LogicalBackupRDBMS.
const ComponentName = "database-backup"

// DatabaseBackupInput is everything the DatabaseBackup of one backup renders
// from. The controller resolves it. The builder only shapes it.
type DatabaseBackupInput struct {
	// Backup is the LogicalBackupRDBMS. Its status.bucketRef names the
	// bucket of the dump.
	Backup *v1.LogicalBackupRDBMS
	// Cluster is the CamundaCluster of the backup. Its spec.storage.database
	// names the database, and the dump runs under its
	// status.serviceAccountName.
	Cluster *v1.CamundaCluster
	// ClusterDump is the spec.backup.dump block of the cluster, merged with
	// its preset. Nil means that the cluster sets none.
	ClusterDump *v1.BackupDumpSpec
	// AccountPodLabels are the labels that the identity of the account of
	// the cluster needs on a pod, from
	// camundacluster.ClusterAccountPodLabels. They win over the pod labels
	// of the dump block.
	AccountPodLabels map[string]string
}

// BuildDatabaseBackup renders the DatabaseBackup of one backup. It has the
// name and the namespace of the backup, and the labels of the backup and its
// cluster, never the label of a BackupSchedule. The pod settings are the
// spec.dump of the backup, which replaces the block of the cluster as a
// whole, or else the block of the cluster. The environment of spec.dump goes
// to dumpEnv, so it reaches only the pg_dump container. The image is always
// the one of the cluster block. The caller sets the owner reference.
func BuildDatabaseBackup(in DatabaseBackupInput) *v1.DatabaseBackup {
	var image string
	if in.ClusterDump != nil {
		image = in.ClusterDump.PostgresImage
	}

	pod, env := podAndEnv(in.Backup.Spec.Dump, in.ClusterDump)
	if len(in.AccountPodLabels) > 0 {
		if pod == nil {
			pod = &v1.DumpPodSpec{}
		}
		pod.PodLabels = labels.Merge(pod.PodLabels, in.AccountPodLabels)
	}

	managed := labels.Managed(labels.LogicalBackupRDBMS(in.Backup.Name), ComponentName)
	managed[labels.ClusterKey] = labels.OwnerName(in.Cluster.Name)

	var database string
	if in.Cluster.Spec.Storage != nil {
		database = in.Cluster.Spec.Storage.Database
	}

	return &v1.DatabaseBackup{
		TypeMeta: metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "DatabaseBackup"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      in.Backup.Name,
			Namespace: in.Backup.Namespace,
			Labels:    managed,
		},
		Spec: v1.DatabaseBackupSpec{
			DatabaseConfigRef:  database,
			StorageRef:         in.Backup.Status.BucketRef,
			ServiceAccountName: in.Cluster.Status.ServiceAccountName,
			PostgresImage:      image,
			Pod:                pod,
			DumpEnv:            env,
		},
	}
}

// podAndEnv returns copies of the pod settings and the pg_dump environment.
// The block of the backup gives both, its environment split off. The block
// of the cluster gives the pod settings with its environment, which reaches
// every container.
func podAndEnv(backup *v1.DumpPodSpec, cluster *v1.BackupDumpSpec) (*v1.DumpPodSpec, *v1.DumpEnvSpec) {
	if backup == nil {
		if cluster == nil {
			return nil, nil
		}

		return cluster.DumpPodSpec.DeepCopy(), nil
	}

	pod := backup.DeepCopy()
	var env *v1.DumpEnvSpec
	if len(pod.ExtraEnv) > 0 || len(pod.ExtraEnvFrom) > 0 {
		env = &v1.DumpEnvSpec{ExtraEnv: pod.ExtraEnv, ExtraEnvFrom: pod.ExtraEnvFrom}
	}
	pod.ExtraEnv, pod.ExtraEnvFrom = nil, nil

	return pod, env
}
