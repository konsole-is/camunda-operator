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

// Package serverclass holds what the class controllers of every server kind
// share. A controller describes itself with one Controller value and calls
// its methods to accept, finalize, and watch its classes and their servers.
// Shipped creates the class and the settings that the operator ships.
package serverclass
