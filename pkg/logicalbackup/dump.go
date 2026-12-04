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

package logicalbackup

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// HeldDump reads the DatabaseBackup that holds the dump of backup: the one
// that status.databaseBackup names. It returns that DatabaseBackup when the
// backup controls it, it is Completed, and it is not in deletion. Otherwise
// it returns why the backup holds no dump, a message for the Ready condition
// of the caller. An error is a failed read. reader must read the API server
// directly.
func HeldDump(
	ctx context.Context,
	reader client.Reader,
	backup *v1.LogicalBackupRDBMS,
) (*v1.DatabaseBackup, string, error) {
	name := backup.Status.DatabaseBackup
	if name == "" {
		return nil, fmt.Sprintf(
			"LogicalBackupRDBMS %s/%s names no DatabaseBackup in status.databaseBackup, so it holds no dump",
			backup.Namespace, backup.Name,
		), nil
	}

	key := types.NamespacedName{Namespace: backup.Namespace, Name: name}
	var dump v1.DatabaseBackup
	err := reader.Get(ctx, key, &dump)
	switch {
	case apierrors.IsNotFound(err) || err == nil && !metav1.IsControlledBy(&dump, backup):
		return nil, fmt.Sprintf(
			"the DatabaseBackup %s that holds the dump of LogicalBackupRDBMS %s/%s is gone",
			key, backup.Namespace, backup.Name,
		), nil
	case err != nil:
		return nil, "", fmt.Errorf("reading DatabaseBackup %s: %w", key, err)
	case !dump.DeletionTimestamp.IsZero():
		return nil, fmt.Sprintf("the DatabaseBackup %s that holds the dump is in deletion", key), nil
	case dump.Status.Phase != v1.DatabaseBackupCompleted:
		return nil, fmt.Sprintf(
			"the DatabaseBackup %s that holds the dump is %q, not Completed", key, dump.Status.Phase,
		), nil
	}

	return &dump, "", nil
}
