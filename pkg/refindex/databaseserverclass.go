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

// ensuredClassIndex records which managers already carry the class index.
var ensuredClassIndex = map[ctrl.Manager]bool{}

// EnsureDatabaseServerClassIndex registers the DatabaseServerClassField index
// on mgr, once. Each caller of the field calls it in its SetupWithManager.
func EnsureDatabaseServerClassIndex(mgr ctrl.Manager) error {
	ensuredMu.Lock()
	defer ensuredMu.Unlock()
	if ensuredClassIndex[mgr] {
		return nil
	}

	if err := mgr.GetFieldIndexer().IndexField(
		context.Background(), &v1.DatabaseServer{},
		DatabaseServerClassField, func(o client.Object) []string {
			if class := o.(*v1.DatabaseServer).Spec.Class; class != "" {
				return []string{class}
			}
			return nil
		},
	); err != nil {
		return err
	}
	ensuredClassIndex[mgr] = true

	return nil
}
