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

// Package logicalrestorerdbms renders the DatabaseRestore that writes the
// dump of a relational backup into the logical database of the target of one
// LogicalRestoreRDBMS. The package is pure: spec in, resources out, no API
// calls.
package logicalrestorerdbms

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

// ComponentName is the camunda.io/component of the DatabaseRestore of a
// LogicalRestoreRDBMS.
const ComponentName = "database-restore"

// DatabaseRestoreInput is everything the DatabaseRestore of one restore
// renders from. The controller resolves it. The builder only shapes it.
type DatabaseRestoreInput struct {
	// Restore is the LogicalRestoreRDBMS.
	Restore *v1.LogicalRestoreRDBMS
	// Cluster is the target CamundaCluster. Its spec.storage.database names
	// the database, and the restore runs under its
	// status.serviceAccountName.
	Cluster *v1.CamundaCluster
	// DatabaseBackup is the name of the DatabaseBackup that holds the dump of
	// the backup.
	DatabaseBackup string
	// ClusterDump is the spec.backup.dump block of the cluster, merged with
	// its preset. Nil means that the cluster sets none.
	ClusterDump *v1.BackupDumpSpec
	// AccountPodLabels are the labels that the identity of the account of
	// the cluster needs on a pod, from
	// camundacluster.ClusterAccountPodLabels. They win over the pod labels
	// of the dump block.
	AccountPodLabels map[string]string
}

// BuildDatabaseRestore renders the DatabaseRestore of one restore. It has the
// name and the namespace of the restore, and the labels of the restore and
// its cluster. It reads the dump through source.backupRef. The pod settings
// and the image are the ones of the dump block of the cluster. The caller
// sets the owner reference.
func BuildDatabaseRestore(in DatabaseRestoreInput) *v1.DatabaseRestore {
	var (
		pod   *v1.DumpPodSpec
		image string
	)
	if in.ClusterDump != nil {
		pod = in.ClusterDump.DumpPodSpec.DeepCopy()
		image = in.ClusterDump.PostgresImage
	}
	if len(in.AccountPodLabels) > 0 {
		if pod == nil {
			pod = &v1.DumpPodSpec{}
		}
		pod.PodLabels = labels.Merge(pod.PodLabels, in.AccountPodLabels)
	}

	managed := labels.Managed(labels.LogicalRestoreRDBMS(in.Restore.Name), ComponentName)
	managed[labels.ClusterKey] = labels.OwnerName(in.Cluster.Name)

	var database string
	if in.Cluster.Spec.Storage != nil {
		database = in.Cluster.Spec.Storage.Database
	}

	return &v1.DatabaseRestore{
		TypeMeta: metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "DatabaseRestore"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      in.Restore.Name,
			Namespace: in.Restore.Namespace,
			Labels:    managed,
		},
		Spec: v1.DatabaseRestoreSpec{
			DatabaseConfigRef: database,
			Source: v1.DatabaseRestoreSource{
				BackupRef: &v1.LogicalBackupRef{Name: in.DatabaseBackup},
			},
			ServiceAccountName: in.Cluster.Status.ServiceAccountName,
			PostgresImage:      image,
			Pod:                pod,
		},
	}
}
