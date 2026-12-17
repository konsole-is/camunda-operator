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

// Package echoclass is a small class controller that serves the classes of
// one controller name. The conformance suite runs it to prove the class
// checks, and to show that a controller outside the operator can serve a
// class.
//
// The controller reads the settings of a class from an EchoClassSettings
// object, whose CRD is in testdata. It publishes a contract that points at a
// host that does not exist, with a Secret of its own. The Kind of the
// Options picks the server kind. For a database class, it answers a recovery
// request at once, and it starts the restore span at the creation of the
// server. For a search class, it registers the snapshot repository of a
// server with spec.backupStorage through the RegisterRepository hook of the
// Options. A Defect in the Options makes it break one duty of the guide for
// its kind: the guide for class controllers or the guide for search class
// controllers.
package echoclass
