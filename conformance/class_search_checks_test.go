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

package conformance

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestSearchClassChecksReturnsTheTwelveChecksInRunOrder(t *testing.T) {
	want := []CheckID{
		SearchClassAccepted,
		SearchClassServerReady,
		SearchClassSizeForm,
		SearchClassSettingsMissing,
		SearchClassOwnOnly,
		SearchClassContract,
		SearchClassContractReachable,
		SearchClassContractRename,
		SearchClassSnapshotRepository,
		SearchClassSuspend,
		SearchClassFinalizer,
		SearchClassDelete,
	}
	skippable := map[CheckID]bool{
		SearchClassSizeForm:           true,
		SearchClassSettingsMissing:    true,
		SearchClassContractReachable:  true,
		SearchClassSnapshotRepository: true,
	}
	descriptions := map[CheckID]string{
		SearchClassAccepted: "The class gets Accepted=True for its generation. A copy of the class whose parametersRef " +
			"names a missing object gets Accepted=False with the reason InvalidParameters. A class without " +
			"parametersRef gets only the first half.",
		SearchClassServerReady: "A server of the template gets Ready=True and status.observedGeneration for its " +
			"generation, and the status.version of spec.version. Each entry of status.ignoredFields is a field " +
			"that the server sets.",
		SearchClassSizeForm: "A server that sets only the other size form gets Ready=False with the reason " +
			"SizeFormMissing, and the message names the size form of the class.",
		SearchClassSettingsMissing: "A server of the copy of the class, whose settings are missing, gets " +
			"Ready=False with the reason ClassNotAccepted.",
		SearchClassOwnOnly: "A class of another controller, its server, and a server of a missing class " +
			"get no status, finalizer, contract, or event in the quiet window.",
		SearchClassContract: "The SearchConfig of spec.searchConfig has the server as controller owner, the " +
			"engine of the server, an endpoint, and a Secret with the credentials.",
		SearchClassContractReachable: "The operator reaches the server through the contract: the contract gets " +
			"Ready=True for its generation.",
		SearchClassContractRename: "After a change of spec.searchConfig, the contract of the new name has the " +
			"server as controller owner. The contract of the old name is gone.",
		SearchClassSnapshotRepository: "With spec.backupStorage, status.snapshotRepository of the server and " +
			"spec.snapshotRepository of its contract name the repository <namespace>.<name> of the server. The " +
			"contract gets SnapshotRepositoryReady=True for its generation.",
		SearchClassSuspend: "With spec.suspend true, the server gets Ready=True with the reason Suspended and " +
			"keeps its contract. With spec.suspend false again, it gets Ready=True with another reason.",
		SearchClassFinalizer: "A deleted class that a server names stays for the quiet window. It is gone after " +
			"the server is gone.",
		SearchClassDelete: "After the server is deleted, the server and its contract are gone, and no Secret or " +
			"SearchConfig has an owner reference to it.",
	}

	got := SearchClassChecks()

	ids := make([]CheckID, 0, len(got))
	for _, c := range got {
		ids = append(ids, c.ID)
		assert.Equal(t, skippable[c.ID], c.Skippable, "Skippable of %s", c.ID)
		assert.Equal(t, descriptions[c.ID], c.Description, "the description of %s", c.ID)
	}
	assert.Equal(t, want, ids)
}

func TestSearchClassChecksNameNoDatabaseKind(t *testing.T) {
	for _, c := range SearchClassChecks() {
		assert.NotContains(t, c.Description, "Database", "check %s", c.ID)
		assert.NotContains(t, c.Description, "databaseServerConfig", "check %s", c.ID)
	}
}

func TestSearchClassChecksReturnsACopyOfTheRegistry(t *testing.T) {
	got := SearchClassChecks()
	got[0].ID = "CHANGED"

	assert.Equal(t, SearchClassAccepted, SearchClassChecks()[0].ID)
}

func TestExecuteSearchClassRefusesAnInvalidConfigAndRunsNoCheck(t *testing.T) {
	cfg := validSearchClassConfig()
	cfg.Class = ""
	connected := false
	fakeConnect := func(context.Context, *rest.Config) (*rest.Config, client.Client, error) {
		connected = true
		return nil, nil, nil
	}

	results, err := executeClass(t.Context(), cfg, searchClassChecks, fakeConnect)

	require.Error(t, err)
	assert.True(t, strings.HasPrefix(err.Error(), "conformance: the config of the run is not valid: class is empty"))
	assert.Nil(t, results)
	assert.False(t, connected, "the run connects to no cluster")
}

func TestPlanSearchClassRefusesASkipOfAMandatoryCheck(t *testing.T) {
	cfg := validSearchClassConfig()
	cfg.Skip = []Skip{{ID: SearchClassContract, Reason: "no reason is enough"}}

	_, err := planClass(cfg, searchClassChecks)

	assert.ErrorContains(t, err, string(SearchClassContract))
}
