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

// The condition that reports whether a snapshot repository is registered in
// the search engine. On a SearchConfig, the reasons below are the only ones.
// +tsconditions:kinds=SearchConfig,SearchServer
const (
	// ConditionSnapshotRepositoryReady reports whether the snapshot
	// repository is registered in Elasticsearch. A SearchServer of the class
	// eck reports it for the repository that it registers. A SearchConfig
	// reports it for the repository of spec.snapshotRepository, and has no
	// such condition when the field is empty. On a SearchConfig it never
	// changes Ready.
	ConditionSnapshotRepositoryReady = "SnapshotRepositoryReady"
	// ReasonSnapshotRepositoryRegistered is the SnapshotRepositoryReady
	// reason of a SearchConfig, with status True, when the server has the
	// repository.
	ReasonSnapshotRepositoryRegistered = "Registered"
	// ReasonSnapshotRepositoryMissing is the SnapshotRepositoryReady reason
	// of a SearchConfig, with status False, when the server answered that it
	// has no repository of that name.
	ReasonSnapshotRepositoryMissing = "Missing"
	// ReasonSnapshotRepositoryNotProbed is the SnapshotRepositoryReady reason
	// of a SearchConfig, with status Unknown, when the operator did not get
	// an answer: it did not reach the server, or the server refused or
	// failed the question.
	ReasonSnapshotRepositoryNotProbed = "NotProbed"
)
