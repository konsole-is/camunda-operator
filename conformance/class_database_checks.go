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

// The IDs of the status checks, which check the status that the controller
// writes on classes and servers.
const (
	// ClassAccepted checks Accepted on the class and on a copy without its
	// settings.
	ClassAccepted CheckID = "CLASS-ACCEPTED"
	// ClassServerReady checks the status of the server of the template.
	ClassServerReady CheckID = "CLASS-SERVER-READY"
	// ClassSizeForm checks the refusal of a server without the size form of
	// the class. It is skippable.
	ClassSizeForm CheckID = "CLASS-SIZE-FORM"
	// ClassSettingsMissing checks the refusal of a server whose class
	// settings do not resolve. It is skippable.
	ClassSettingsMissing CheckID = "CLASS-SETTINGS-MISSING"
	// ClassOwnOnly checks that the controller leaves the objects of other
	// controllers alone.
	ClassOwnOnly CheckID = "CLASS-OWN-ONLY"
)

// classStatusChecks run first, in this order.
var classStatusChecks = []classCheck{
	{
		Check: Check{
			ID: ClassAccepted,
			Description: "The class gets Accepted=True for its generation. A copy of the class whose parametersRef " +
				"names a missing object gets Accepted=False with the reason InvalidParameters. A class without " +
				"parametersRef gets only the first half.",
		},
		run: checkClassAccepted[ClassConfig],
	},
	{
		Check: Check{
			ID: ClassServerReady,
			Description: "A server of the template gets Ready=True and status.observedGeneration for its " +
				"generation. It records the explicit spec.version in status.initialVersion with " +
				"status.initialVersionExplicit true and reports the same running major in status.version. " +
				"Each entry of status.ignoredFields is a field that the server sets.",
		},
		run: checkClassServerReady[ClassConfig],
	},
	{
		Check: Check{
			ID: ClassSizeForm,
			Description: "A server that sets only the other size form gets Ready=False with the reason " +
				"SizeFormMissing, and the message names the size form of the class.",
			Skippable: true,
		},
		run: checkClassSizeForm[ClassConfig],
	},
	{
		Check: Check{
			ID: ClassSettingsMissing,
			Description: "A server of the copy of the class, whose settings are missing, gets Ready=False with " +
				"the reason ClassNotAccepted.",
			Skippable: true,
		},
		run: checkClassSettingsMissing[ClassConfig],
	},
	{
		Check: Check{
			ID: ClassOwnOnly,
			Description: "A class of another controller, its server, and a server of a missing class " +
				"get no status, finalizer, contract, or event in the quiet window.",
		},
		run: checkClassOwnOnly[ClassConfig],
	},
}

// The IDs of the contract checks, which check the DatabaseServerConfig that
// the controller publishes for a server.
const (
	// ClassContract checks the published DatabaseServerConfig.
	ClassContract CheckID = "CLASS-CONTRACT"
	// ClassContractReachable checks that the operator reaches the server
	// through the contract. It is skippable.
	ClassContractReachable CheckID = "CLASS-CONTRACT-REACHABLE"
	// ClassContractRename checks that the contract moves with
	// spec.databaseServerConfig.
	ClassContractRename CheckID = "CLASS-CONTRACT-RENAME"
)

// The IDs of the lifecycle checks, which change and delete the objects of
// the run.
const (
	// ClassSuspend checks a suspend and a resume of the server.
	ClassSuspend CheckID = "CLASS-SUSPEND"
	// ClassFinalizer checks that a class stays while a server names it.
	ClassFinalizer CheckID = "CLASS-FINALIZER"
	// ClassDelete checks the deletion of the server.
	ClassDelete CheckID = "CLASS-DELETE"
)

// classContractChecks run after the status checks, in this order. The rename
// runs before the recovery checks, because a class keeps the contract that
// answered a recovery, and the recovery then runs on the renamed contract.
var classContractChecks = []classCheck{
	{
		Check: Check{
			ID: ClassContract,
			Description: "The server controls the contract named by spec.databaseServerConfig. " +
				"It names the engine, host, port, admin credentials and a separate Secret with only public CA certificates. " +
				"Its pitr matches spec.pitr.",
		},
		run: checkClassContract,
	},
	{
		Check: Check{
			ID: ClassContractReachable,
			Description: "The operator reaches the server through the contract: the contract gets Ready=True for " +
				"its generation, and a status.systemIdentifier.",
			Skippable: true,
		},
		run: checkClassContractReachable[ClassConfig],
	},
	{
		Check: Check{
			ID: ClassContractRename,
			Description: "After a change of spec.databaseServerConfig, the contract of the new name has the server " +
				"as controller owner. The contract of the old name is gone.",
		},
		run: checkClassContractRename[ClassConfig],
	},
}

// classLifecycleChecks run last, in this order.
var classLifecycleChecks = []classCheck{
	{
		Check: Check{
			ID: ClassSuspend,
			Description: "With spec.suspend true, the server gets Ready=True with the reason Suspended and keeps its " +
				"contract. With spec.suspend false again, it gets Ready=True with another reason.",
		},
		run: checkClassSuspend[ClassConfig],
	},
	{
		Check: Check{
			ID: ClassFinalizer,
			Description: "A deleted class that a server names stays for the quiet window. It is gone after the " +
				"server is gone.",
		},
		run: checkClassFinalizer[ClassConfig],
	},
	{
		Check: Check{
			ID: ClassDelete,
			Description: "After the server is deleted, the server and its contract are gone, and no Secret or " +
				"DatabaseServerConfig has an owner reference to it.",
		},
		run: checkClassDelete[ClassConfig],
	},
}

// classChecks is the class registry, in run order.
var classChecks = slices.Concat(classStatusChecks, classContractChecks, classRecoveryChecks, classLifecycleChecks)

// ClassChecks returns the checks of a class controller in run order. A
// change to the result does not change the registry.
func ClassChecks() []Check {
	out := make([]Check, 0, len(classChecks))
	for _, c := range classChecks {
		out = append(out, c.Check)
	}

	return out
}

// RunClass runs every class check against cfg, in registry order, each as a
// subtest of t named by its ID, on the cluster of cfg.RESTConfig. It reports
// a skipped or a failed check as Run does. When cfg is not valid, or when
// RunClass cannot connect to the cluster, it fails t and runs no check.
func RunClass(t *testing.T, cfg ClassConfig) {
	t.Helper()
	runClassChecks(t, cfg, classChecks, connect)
}

// ExecuteClass runs every class check against cfg, in registry order, on the
// cluster of cfg.RESTConfig, and returns one Result for each check. It
// reports the outcomes, a stopped run, and a failed cleanup as Execute does.
// The cleanup deletes every object that the run created. When an object is
// still there after the Deletion timeout, the error names it.
func ExecuteClass(ctx context.Context, cfg ClassConfig) ([]Result, error) {
	return executeClass(ctx, cfg, classChecks, connect)
}
