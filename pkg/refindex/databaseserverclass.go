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

package refindex

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// DatabaseServerClassField indexes DatabaseServers by spec.class. Every
// controller that finds the servers of a class lists with this field.
const DatabaseServerClassField = "databaseserver.spec.class"

// classIndex is a class index of one manager.
type classIndex struct {
	mgr   ctrl.Manager
	field string
}

// ensuredClassIndexes records which class indexes are already registered.
var ensuredClassIndexes = map[classIndex]bool{}

// EnsureDatabaseServerClassIndex registers the DatabaseServerClassField index
// on mgr, once. Each caller of the field calls it in its SetupWithManager.
func EnsureDatabaseServerClassIndex(mgr ctrl.Manager) error {
	return EnsureClassIndex(mgr, &v1.DatabaseServer{}, DatabaseServerClassField, DatabaseServerClass)
}

// EnsureClassIndex registers on mgr, once for each field, an index called
// field that keys each object of the kind of server by the class name that
// classOf returns. An object whose classOf is the empty string gets no key.
func EnsureClassIndex(
	mgr ctrl.Manager,
	server client.Object,
	field string,
	classOf func(client.Object) string,
) error {
	ensuredMu.Lock()
	defer ensuredMu.Unlock()
	key := classIndex{mgr: mgr, field: field}
	if ensuredClassIndexes[key] {
		return nil
	}

	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(), server,
		field, func(o client.Object) []string {
			if class := classOf(o); class != "" {
				return []string{class}
			}
			return nil
		},
	); err != nil {
		return err
	}
	ensuredClassIndexes[key] = true

	return nil
}

// DatabaseServerClass returns the spec.class of a DatabaseServer, or the
// empty string when o is not a DatabaseServer.
func DatabaseServerClass(o client.Object) string {
	server, ok := o.(*v1.DatabaseServer)
	if !ok {
		return ""
	}

	return server.Spec.Class
}
