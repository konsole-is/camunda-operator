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
	"slices"
	"testing"
)

// The IDs of the search status checks, which check the status that the
// controller writes on SearchServerClasses and SearchServers.
const (
	// SearchClassAccepted checks Accepted on the class and on a copy without
	// its settings.
	SearchClassAccepted CheckID = "SEARCH-CLASS-ACCEPTED"
	// SearchClassServerReady checks the status of the server of the
	// template.
	SearchClassServerReady CheckID = "SEARCH-CLASS-SERVER-READY"
	// SearchClassSizeForm checks the refusal of a server without the size
	// form of the class. It is skippable.
	SearchClassSizeForm CheckID = "SEARCH-CLASS-SIZE-FORM"
	// SearchClassSettingsMissing checks the refusal of a server whose class
	// settings do not resolve. It is skippable.
	SearchClassSettingsMissing CheckID = "SEARCH-CLASS-SETTINGS-MISSING"
	// SearchClassOwnOnly checks that the controller leaves the objects of
	// other controllers alone.
	SearchClassOwnOnly CheckID = "SEARCH-CLASS-OWN-ONLY"
)

// searchClassStatusChecks run first, in this order.
var searchClassStatusChecks = []searchClassCheck{
	{
		Check: Check{
			ID: SearchClassAccepted,
			Description: "The class gets Accepted=True for its generation. A copy of the class whose parametersRef " +
				"names a missing object gets Accepted=False with the reason InvalidParameters. A class without " +
				"parametersRef gets only the first half.",
		},
		run: checkClassAccepted[SearchClassConfig],
	},
	{
		Check: Check{
			ID: SearchClassServerReady,
			Description: "A server of the template gets Ready=True and status.observedGeneration for its " +
				"generation, and the status.version of spec.version. Each entry of status.ignoredFields is a field " +
				"that the server sets.",
		},
		run: checkClassServerReady[SearchClassConfig],
	},
	{
		Check: Check{
			ID: SearchClassSizeForm,
			Description: "A server that sets only the other size form gets Ready=False with the reason " +
				"SizeFormMissing, and the message names the size form of the class.",
			Skippable: true,
		},
		run: checkClassSizeForm[SearchClassConfig],
	},
	{
		Check: Check{
			ID: SearchClassSettingsMissing,
			Description: "A server of the copy of the class, whose settings are missing, gets Ready=False with " +
				"the reason ClassNotAccepted.",
			Skippable: true,
		},
		run: checkClassSettingsMissing[SearchClassConfig],
	},
	{
		Check: Check{
			ID: SearchClassOwnOnly,
			Description: "A class of another controller, its server, and a server of a missing class " +
				"get no status, finalizer, contract, or event in the quiet window.",
		},
		run: checkClassOwnOnly[SearchClassConfig],
	},
}

// The IDs of the search contract checks, which check the SearchConfig that
// the controller publishes for a server.
const (
	// SearchClassContract checks the published SearchConfig.
	SearchClassContract CheckID = "SEARCH-CLASS-CONTRACT"
	// SearchClassContractReachable checks that the operator reaches the
	// server through the contract. It is skippable.
	SearchClassContractReachable CheckID = "SEARCH-CLASS-CONTRACT-REACHABLE"
	// SearchClassContractRename checks that the contract moves with
	// spec.searchConfig.
	SearchClassContractRename CheckID = "SEARCH-CLASS-CONTRACT-RENAME"
	// SearchClassSnapshotRepository checks that the class registers the
	// snapshot repository of the server and publishes its name. It is
	// skippable.
	SearchClassSnapshotRepository CheckID = "SEARCH-CLASS-SNAPSHOT-REPOSITORY"
)

// The IDs of the search lifecycle checks, which change and delete the
// objects of the run.
const (
	// SearchClassSuspend checks a suspend and a resume of the server.
	SearchClassSuspend CheckID = "SEARCH-CLASS-SUSPEND"
	// SearchClassFinalizer checks that a class stays while a server names it.
	SearchClassFinalizer CheckID = "SEARCH-CLASS-FINALIZER"
	// SearchClassDelete checks the deletion of the server.
	SearchClassDelete CheckID = "SEARCH-CLASS-DELETE"
)

// searchClassContractChecks run after the status checks, in this order. The
// repository check runs after the rename, so it reads the renamed contract.
var searchClassContractChecks = []searchClassCheck{
	{
		Check: Check{
			ID: SearchClassContract,
			Description: "The SearchConfig of spec.searchConfig has the server as controller owner, the engine of " +
				"the server, an endpoint, and a Secret with the credentials.",
		},
		run: checkSearchClassContract,
	},
	{
		Check: Check{
			ID: SearchClassContractReachable,
			Description: "The operator reaches the server through the contract: the contract gets Ready=True for " +
				"its generation.",
			Skippable: true,
		},
		run: checkClassContractReachable[SearchClassConfig],
	},
	{
		Check: Check{
			ID: SearchClassContractRename,
			Description: "After a change of spec.searchConfig, the contract of the new name has the server as " +
				"controller owner. The contract of the old name is gone.",
		},
		run: checkClassContractRename[SearchClassConfig],
	},
	{
		Check: Check{
			ID: SearchClassSnapshotRepository,
			Description: "With spec.backupStorage, status.snapshotRepository of the server and " +
				"spec.snapshotRepository of its contract name the repository <namespace>.<name> of the server. " +
				"The contract gets SnapshotRepositoryReady=True for its generation.",
			Skippable: true,
		},
		run: checkSearchClassSnapshotRepository,
	},
}

// searchClassLifecycleChecks run last, in this order.
var searchClassLifecycleChecks = []searchClassCheck{
	{
		Check: Check{
			ID: SearchClassSuspend,
			Description: "With spec.suspend true, the server gets Ready=True with the reason Suspended and keeps its " +
				"contract. With spec.suspend false again, it gets Ready=True with another reason.",
		},
		run: checkClassSuspend[SearchClassConfig],
	},
	{
		Check: Check{
			ID: SearchClassFinalizer,
			Description: "A deleted class that a server names stays for the quiet window. It is gone after the " +
				"server is gone.",
		},
		run: checkClassFinalizer[SearchClassConfig],
	},
	{
		Check: Check{
			ID: SearchClassDelete,
			Description: "After the server is deleted, the server and its contract are gone, and no Secret or " +
				"SearchConfig has an owner reference to it.",
		},
		run: checkClassDelete[SearchClassConfig],
	},
}

// searchClassChecks is the search class registry, in run order.
var searchClassChecks = slices.Concat(searchClassStatusChecks, searchClassContractChecks, searchClassLifecycleChecks)

// SearchClassChecks returns the checks of a search class controller in run
// order. A change to the result does not change the registry.
func SearchClassChecks() []Check {
	out := make([]Check, 0, len(searchClassChecks))
	for _, c := range searchClassChecks {
		out = append(out, c.Check)
	}

	return out
}

// RunSearchClass runs every search class check against cfg, in registry
// order, each as a subtest of t named by its ID, on the cluster of
// cfg.RESTConfig. It reports a skipped or a failed check as Run does. When
// cfg is not valid, or when RunSearchClass cannot connect to the cluster, it
// fails t and runs no check.
func RunSearchClass(t *testing.T, cfg SearchClassConfig) {
	t.Helper()
	runClassChecks(t, cfg, searchClassChecks, connect)
}

// ExecuteSearchClass runs every search class check against cfg, in registry
// order, on the cluster of cfg.RESTConfig, and returns one Result for each
// check. It reports the outcomes, a stopped run, and a failed cleanup as
// Execute does. The cleanup deletes every object that the run created. When
// an object is still there after the Deletion timeout, the error names it.
func ExecuteSearchClass(ctx context.Context, cfg SearchClassConfig) ([]Result, error) {
	return executeClass(ctx, cfg, searchClassChecks, connect)
}
