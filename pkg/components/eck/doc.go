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

// Package eck holds the code that resolves and renders a search server of
// the class eck: the class controller value and its settings, the values a
// server renders from, the derived names and labels, the snapshot bucket of
// the nodes, the file-realm user and role that Camunda holds, and the ocf
// components of a server. The components are the credentials, the keystore,
// the ECK Elasticsearch with its ServiceAccount, the SearchConfig, and the
// metrics exporter. Everything here is pure except the settings read: input
// in, resources out, no other API calls.
package eck
