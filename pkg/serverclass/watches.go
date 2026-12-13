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

package serverclass

import (
	"context"

	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/konsole-is/camunda-operator/pkg/refindex"
)

// EnqueueClass returns an event handler that enqueues the class that a
// server names. A server that names no class enqueues nothing. The request
// carries only the name, because a class is cluster-scoped.
func (s Servers) EnqueueClass() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
		class := s.ClassOf(o)
		if class == "" {
			return nil
		}

		return []reconcile.Request{{NamespacedName: client.ObjectKey{Name: class}}}
	})
}

// EnqueueServers returns an event handler that enqueues every server that
// names a class, read from the cache of c by the index Field.
func (s Servers) EnqueueServers(c client.Client) handler.EventHandler {
	return refindex.Enqueue(c, s.List(), s.Field, refindex.ObjectName)
}
