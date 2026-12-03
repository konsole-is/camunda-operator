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
	"strconv"
	"strings"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// The kinds of storage server that storageFloor checks.
const (
	storageKindPostgres      = "PostgreSQL"
	storageKindElasticsearch = "Elasticsearch"
)

// storageFloor refuses a storage server that the cluster's minor does not support.
// An empty serverVersion passes: the caller decides what an unknown version means.
// kind is storageKindPostgres, with a major such as "14" as serverVersion, or
// storageKindElasticsearch, with a version such as "9.2.8". A cluster version
// whose minor the operator does not support passes, because no floor exists
// for it. A server version that does not parse is refused.
func storageFloor(clusterVersion, kind, serverVersion string) *conditions.PreCheckFailure {
	if serverVersion == "" {
		return nil
	}
	minor, err := camundaversion.MinorOf(clusterVersion)
	if err != nil {
		return nil
	}
	facts, ok := camundaversion.FactsFor(minor)
	if !ok {
		return nil
	}

	var floor string
	switch kind {
	case storageKindPostgres:
		major, err := strconv.Atoi(strings.SplitN(serverVersion, ".", 2)[0])
		if err == nil && major >= facts.PostgresMajor {
			return nil
		}
		floor = fmt.Sprintf("PostgreSQL %d or later", facts.PostgresMajor)
	case storageKindElasticsearch:
		if esAllows(facts.Elasticsearch, serverVersion) {
			return nil
		}
		floor = fmt.Sprintf(
			"Elasticsearch 8.%d or later, or 9.%d or later",
			facts.Elasticsearch.Major8Minor,
			facts.Elasticsearch.Major9Minor,
		)
	default:
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason:  v1.ReasonUnsupportedVersion,
		Message: fmt.Sprintf("Camunda %s needs %s: the server runs %s", minor, floor, serverVersion),
	}
}

func esAllows(floor camundaversion.ESFloor, version string) bool {
	segments := strings.Split(version, ".")
	if len(segments) < 2 {
		return false
	}
	major, majorErr := strconv.Atoi(segments[0])
	minor, minorErr := strconv.Atoi(segments[1])

	return majorErr == nil && minorErr == nil && floor.Allows(major, minor)
}
