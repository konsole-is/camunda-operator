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

package v1

// The reasons that more than one kind of server reports.
const (
	// ReasonContractTaken is the reason of a server whose contract field names
	// a contract that already exists and that this server does not control:
	// spec.databaseServerConfig on ContractReady of a DatabaseServer, and
	// spec.searchConfig on StorageContractReady of a SearchServer. Ready
	// reports it too. The server does not write to it, so its consumers keep
	// the endpoint and the credentials that they read. The server also refuses
	// a contract with no owner. Such a contract is the bring-your-own-server
	// API: a person wrote it for a server that the operator does not run. The
	// message names the owner, or says that no owner controls it. Give this
	// server a name of its own, or remove that contract.
	ReasonContractTaken = "ContractTaken"
	// ReasonClusterTaken is the reason of a server that derives the name of an
	// existing cluster of the external operator that it does not control: a
	// CloudNativePG cluster on ClusterReady of a DatabaseServer, and an ECK
	// Elasticsearch on a SearchServer. A SearchServer reports it on
	// ElasticsearchReady, CredentialsReady, and StorageContractReady, on
	// KeystoreReady while the bucket needs a keystore, and on MetricsReady
	// while monitoring is on. StorageContractReady reports ContractTaken
	// instead while the SearchConfig is taken too. Ready reports it too. The
	// server does not write to that cluster and runs nothing itself, so the
	// data of the other owner stays unchanged. The server publishes no contract
	// for that cluster and sets up no backup of it. A DatabaseServer keeps the
	// archive that it wrote before and its history. The message names the
	// holder, or says that no owner controls it. Remove that cluster, or give
	// this server a name of its own.
	ReasonClusterTaken = "ClusterTaken"
)

// The reasons of a DatabaseServer and a SearchServer that each class
// controller reports.
const (
	// ReasonClassNotAccepted is the Ready reason of a server whose class the
	// controller of the class cannot use, for example because the settings of
	// the class are missing. The message gives the cause. The running
	// workloads of the server do not change. An invalid size offer on the
	// class does not stop the server.
	ReasonClassNotAccepted = "ClassNotAccepted"
	// ReasonSizeFormMissing is the Ready reason of a server that does not set
	// the form of size that its class reads. The message names the field.
	ReasonSizeFormMissing = "SizeFormMissing"
	// ReasonStorageSizeMissing is the Ready reason of a server that sets no
	// storage.size on a class that needs it. The message names the field.
	ReasonStorageSizeMissing = "StorageSizeMissing"
	// ReasonEngineNotServed is the Ready reason of a SearchServer whose class
	// does not serve the engine of the server.
	ReasonEngineNotServed = "EngineNotServed"
)
