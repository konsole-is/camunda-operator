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

// floorFacts returns the minor of clusterVersion and its facts, which hold the
// floor of each storage server. It reports false when no floor exists: for a
// version that does not parse, and for a minor that the operator does not
// support.
func floorFacts(clusterVersion string) (camundaversion.Minor, camundaversion.Facts, bool) {
	minor, err := camundaversion.MinorOf(clusterVersion)
	if err != nil {
		return "", camundaversion.Facts{}, false
	}

	facts, ok := camundaversion.FactsFor(minor)

	return minor, facts, ok
}

// belowFloor refuses a server of version serverVersion, which is below the
// floor floorText of the Camunda minor minor.
func belowFloor(minor camundaversion.Minor, floorText, serverVersion string) *conditions.PreCheckFailure {
	return &conditions.PreCheckFailure{
		Reason: v1.ReasonUnsupportedVersion,
		Message: fmt.Sprintf(
			"Camunda %s needs %s: the server version is %s",
			minor,
			floorText,
			serverVersion,
		),
	}
}
