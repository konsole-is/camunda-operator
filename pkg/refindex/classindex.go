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
	"reflect"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// classIndex identifies a registered class index: the manager, the server
// type, and the field.
type classIndex struct {
	mgr    ctrl.Manager
	server reflect.Type
	field  string
}

// ensuredClassIndexes records which class indexes are already registered.
var ensuredClassIndexes = map[classIndex]bool{}

// EnsureClassIndex registers on mgr, once for each type of server and field,
// an index called field that keys each object of the type of server by the
// class name that classOf returns. An object whose classOf is the empty
// string gets no key.
func EnsureClassIndex(
	mgr ctrl.Manager,
	server client.Object,
	field string,
	classOf func(client.Object) string,
) error {
	ensuredMu.Lock()
	defer ensuredMu.Unlock()
	key := classIndex{mgr: mgr, server: reflect.TypeOf(server), field: field}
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
