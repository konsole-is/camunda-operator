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

// Package searchengine holds what differs between the search engines that a
// SearchConfig can name: the Camunda keys, the exporter of Optimize, the
// Optimize environment variables, and the version floor. It is the only
// package that names an engine. A caller resolves the engine once with For
// and reads the fields of the result.
package searchengine
