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

// Package serverclass holds what a class controller of any server kind
// shares: whether it serves a class, which settings object the class names,
// whether it accepts the size offers of the class, the finalizer that keeps a
// class while a server names it, and the watches between classes and servers.
// A controller reduces its class object to one Class value and its server
// kind to one Servers value, and calls the methods of those values.
package serverclass
