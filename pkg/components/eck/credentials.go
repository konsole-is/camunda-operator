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

// The file-realm user and the role that Camunda holds, and the keys of the
// Secrets that carry them to ECK.
const (
	// Username is the file-realm user that the operator provisions for
	// Camunda.
	Username = "camunda"
	// UserRole is the role that the Camunda user holds. It is the custom role
	// that CamundaRole defines, not a built-in one: no built-in role covers
	// the Camunda privileges and the snapshot privileges together, and
	// superuser grants far more than either.
	UserRole = "camunda"
	// UsernameKey is the key of the username in the user Secret.
	UsernameKey = "username"
	// PasswordKey is the key of the password in the user Secret.
	PasswordKey = "password"
	// RolesKey is the key of the roles in the user Secret.
	RolesKey = "roles"
	// RolesFileKey is the key that ECK reads role definitions from.
	RolesFileKey = "roles.yml"
)

// CamundaRole is the definition of the role that the Camunda user holds, in
// the file-based format that ECK loads through spec.auth.roles.
//
// Every privilege is one that Camunda documents as required, except manage:
// see below. The cluster privileges: monitor for the cluster health check, the
// node statistics that size a restore, and the version that the SearchConfig
// reports. manage_index_templates and manage_ilm create the index templates
// and lifecycle policies on first start and on an upgrade. manage_pipeline
// runs the data migration of an upgrade. create_snapshot and monitor_snapshot
// take a backup and read its status.
//
// manage is here for one reason only: deleting a snapshot, which the backup
// finalizer does. create_snapshot's own definition is "create snapshots for
// existing repositories. Can also list and view details on existing
// repositories and snapshots": creation and viewing, not deletion. The
// Delete Snapshot API documents its requirement as the manage cluster
// privilege, and no narrower named privilege for delete exists. manage grants
// more than deletion alone (it "builds on monitor and adds cluster operations
// that change values in the cluster"), but it is the documented way to get
// this one operation, so it stands as a deliberate, wider-than-ideal grant
// rather than an unverified raw action name.
//
// Registering the repository is deliberately absent: it needs
// cluster:admin/repository, and the operator does it with the elastic user of
// ECK instead.
const CamundaRole = `camunda:
  cluster:
    - monitor
    - manage_index_templates
    - manage_ilm
    - manage_pipeline
    - create_snapshot
    - monitor_snapshot
    - manage
  indices:
    - names: [ "*" ]
      privileges:
        - create_index
        - delete_index
        - read
        - write
        - manage
        - manage_ilm
`
