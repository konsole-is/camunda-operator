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

package cloudnativepgserver

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
)

const (
	// schemaTestNamespace hosts the throwaway objects that the admission
	// specs create.
	schemaTestNamespace = "default"
	// notAResourceName is a value that the resource-name rules of the
	// schemas must reject.
	notAResourceName = "Not_A_Name"
)

// serverSize is the size of the servers of the specs: the smallest one that
// the class cloudnative-pg serves.
func serverSize() *v1.DatabaseServerSize {
	return &v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
		Requests: &v1.CPUAndMemory{CPU: new(resource.MustParse("100m"))},
	}}
}

// applyArchive asks spec for the archive: pitr with its retention, and the
// bucket as backupStorage. A nil archive asks for none. The base backup
// schedule of archive is not read: it belongs to the settings of the class.
func applyArchive(spec *v1.DatabaseServerSpec, archive *components.Archive) {
	spec.PITR, spec.BackupStorage = nil, nil
	if archive == nil {
		return
	}

	spec.PITR = &v1.DatabaseServerPITR{RetentionDays: archive.RetentionPeriodDays}
	spec.BackupStorage = &v1.DatabaseServerBackupStorage{ObjectStorageRef: archive.ObjectStorageRef}
}

// providerState returns server with the state that the controller keeps in
// its status decoded.
func providerState(server *v1.DatabaseServer) *components.Server {
	GinkgoHelper()

	decoded, err := components.ReadServer(server)
	Expect(err).NotTo(HaveOccurred())

	return decoded
}

// sameStatus reports whether a and b hold the same status. status.provider is
// compared decoded, because the API server keeps its keys in another order.
func sameStatus(a, b *components.Server) bool {
	a, b = a.DeepCopy(), b.DeepCopy()
	a.Status.Provider, b.Status.Provider = nil, nil

	return equality.Semantic.DeepEqual(a, b)
}
