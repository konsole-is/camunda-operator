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

// Package managementdatabases builds the DatabaseServer and the Database
// objects that the built-in registration management-database-server applies
// for a management plane.
package managementdatabases

import (
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/planedatabases"
)

// Values are the inputs of the backing resources of one request.
type Values struct {
	Namespace string
	// Plane is the name of the plane claim.
	Plane string
	// Server is the name of the DatabaseServer and of its DatabaseServerConfig.
	Server string
	// Class is the name of the DatabaseServerClass of the server.
	Class string
	// ReleaseRef names the management release that supplies the PostgreSQL major.
	ReleaseRef string
	// Size is the size of each instance of the server.
	Size *v1.ServerSize
	// Instances is the number of instances. Nil leaves the choice to the
	// class.
	Instances *int32
	// StorageSize is the volume size of each instance. Nil sets none.
	StorageSize *resource.Quantity
	// StorageClassName is the StorageClass of the server volumes. Nil leaves
	// the choice to the class.
	StorageClassName *string
	// Archive configures continuous backups of the whole server. Nil disables them.
	Archive *Archive
	// Parameters are the PostgreSQL parameters of the server. Nil sets none,
	// so the server runs the defaults of its class.
	Parameters map[string]string
	// Databases are the listed components, without duplicates, in the order
	// of planedatabases.All.
	Databases []planedatabases.Component
	// Labels are the labels of every object.
	Labels map[string]string
}

// Archive pairs a local backup destination with a recovery window.
type Archive struct {
	// ObjectStorageRef names an ObjectStorageConfig in the namespace of the plane.
	ObjectStorageRef string
	// RetentionDays is the recovery window in days, from 1 to 36500.
	RetentionDays int32
}

// Server returns the DatabaseServer of the plane. It sets volume storage
// only for a size or class and point-in-time recovery only for an archive.
func Server(v Values) *v1.DatabaseServer {
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: v.Server, Namespace: v.Namespace, Labels: v.Labels},
		Spec: v1.DatabaseServerSpec{
			Class:                v.Class,
			ManagementReleaseRef: v.ReleaseRef,
			Size:                 v.Size,
			Instances:            v.Instances,
			Parameters:           v.Parameters,
			DatabaseServerConfig: v.Server,
		},
	}
	if v.StorageSize != nil || v.StorageClassName != nil {
		server.Spec.Storage = &v1.ServerStorage{Size: v.StorageSize, ClassName: v.StorageClassName}
	}

	if v.Archive != nil {
		server.Spec.BackupStorage = &v1.ServerBackupStorage{ObjectStorageRef: v.Archive.ObjectStorageRef}
		server.Spec.PITR = &v1.DatabaseServerPITR{RetentionDays: v.Archive.RetentionDays}
	}

	return server
}

// Database returns the Database of c on the server of v. It publishes its
// DatabaseConfig under its own name.
func Database(v Values, c planedatabases.Component) *v1.Database {
	name := DatabaseName(v.Plane, c)
	return &v1.Database{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: v.Namespace, Labels: v.Labels},
		Spec: v1.DatabaseSpec{
			ServerRef:      v.Server,
			DatabaseName:   LogicalName(c),
			DatabaseConfig: name,
		},
	}
}

// DatabaseName returns the name of the Database of c for the plane, for
// example <plane>-web-modeler.
func DatabaseName(plane string, c planedatabases.Component) string {
	return plane + "-" + planedatabases.Of(c).NameSuffix
}

// LogicalName returns the logical database of c on the server, for example
// web_modeler.
func LogicalName(c planedatabases.Component) string {
	return planedatabases.Of(c).LogicalName
}
