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

// Package camundaversion holds the facts that differ per Camunda minor: the
// storage floors, the Keycloak range, and the management components. It is
// the one place in the operator that names a Camunda minor. A minor that is
// not in its table is not supported.
//
// A setting that differs per minor is an ocf mutation behind Gate, so the
// baseline stays the same for every minor.
package camundaversion
