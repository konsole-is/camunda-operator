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

package camundacluster

import (
	"fmt"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// storageServer is a kind of storage server with a version floor for each
// Camunda minor.
type storageServer interface {
	AllowsVersion(facts camundaversion.Facts, version string) bool
	FloorText(facts camundaversion.Facts) string
}

// postgresServer is the PostgreSQL server of a database contract. Its
// version is a major, such as "14".
type postgresServer struct{}

func (postgresServer) AllowsVersion(facts camundaversion.Facts, version string) bool {
	return facts.PostgresMajor.AllowsVersion(version)
}

func (postgresServer) FloorText(facts camundaversion.Facts) string {
	return fmt.Sprintf("PostgreSQL %d or later", facts.PostgresMajor)
}

// storageFloor refuses a storage server that the cluster's minor does not
// support. A cluster version whose minor the operator does not support
// passes, because no floor exists for it. A server version that does not
// parse is refused.
func storageFloor(clusterVersion string, server storageServer, serverVersion string) *conditions.PreCheckFailure {
	minor, err := camundaversion.MinorOf(clusterVersion)
	if err != nil {
		return nil
	}
	facts, ok := camundaversion.FactsFor(minor)
	if !ok || server.AllowsVersion(facts, serverVersion) {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason: v1.ReasonUnsupportedVersion,
		Message: fmt.Sprintf(
			"Camunda %s needs %s: the server version is %s",
			minor,
			server.FloorText(facts),
			serverVersion,
		),
	}
}
