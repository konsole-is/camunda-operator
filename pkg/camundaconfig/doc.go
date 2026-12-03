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

// Package camundaconfig declares every unified-configuration key, Spring
// profile, and plain environment variable that the operator sets on a
// Camunda container. Each key carries the range of Camunda minors that read
// it, and DeclaredFor gives the keys of one minor. Each declaration names the
// configuration class or file of the camunda/camunda repository that declares
// it. keys_source_test.go proves the keys of each minor against the newest
// tag of that minor in a local clone of that repository (set
// CAMUNDA_SOURCE_DIR to run it). From 8.10, it reads the evidence of the
// camunda.security keys in the Camunda security library that the tag pins,
// and skips that evidence when CAMUNDA_SECURITY_LIBRARY_DIR is not set. The renderer in pkg/components/camundacluster
// emits only keys from this package. Spring ignores an environment variable
// that it does not recognize, so a wrong key fails silently at runtime. This
// package is the place where a key is checked once, against its source.
//
// The package also converts a dotted key to its environment variable name
// under Spring relaxed binding: upper case, a dot becomes an underscore, a
// dash is removed, and a list index "[N]" becomes "_N".
package camundaconfig
