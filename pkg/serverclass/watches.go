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

	"k8s.io/apimachinery/pkg/api/meta"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/konsole-is/camunda-operator/pkg/refindex"
)

// ServedClasses returns a predicate that passes only the classes that k
// serves.
func (k Controller) ServedClasses() predicate.Predicate {
	return predicate.NewPredicateFuncs(func(o client.Object) bool {
		class, ok := k.Classes.Of(o)
		return ok && k.Serves(class)
	})
}

// EnqueueClass returns an event handler that enqueues the class that a
// server names. A server that names no class enqueues nothing. The request
// carries only the name, because a class is cluster-scoped.
func (k Controller) EnqueueClass() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
		class := k.Servers.ClassOf(o)
		if class == "" {
			return nil
		}

		return []reconcile.Request{{NamespacedName: client.ObjectKey{Name: class}}}
	})
}

// EnqueueServers returns an event handler that enqueues every server that
// names a class, read from the cache of c by the index k.Servers.Field.
func (k Controller) EnqueueServers(c client.Reader) handler.EventHandler {
	return refindex.Enqueue(c, k.Servers.List(), k.Servers.Field, refindex.ObjectName)
}

// EnqueueClassesOfSettings returns an event handler that enqueues each class
// that k serves whose parametersRef names the settings object of the event.
// A failed list drops the event.
func (k Controller) EnqueueClassesOfSettings(c client.Reader) handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		classes, err := k.classesOf(ctx, c, o.GetName())
		if err != nil {
			logf.FromContext(ctx).Error(err, "Could not list classes for a settings event", "settings", o.GetName())
			return nil
		}

		requests := make([]reconcile.Request, 0, len(classes))
		for _, class := range classes {
			requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKey{Name: class}})
		}

		return requests
	})
}

// EnqueueServersOfSettings returns an event handler that enqueues each server
// of each class that EnqueueClassesOfSettings enqueues. A failed list drops
// the event.
func (k Controller) EnqueueServersOfSettings(c client.Reader) handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		log := logf.FromContext(ctx)

		classes, err := k.classesOf(ctx, c, o.GetName())
		if err != nil {
			log.Error(err, "Could not list classes for a settings event", "settings", o.GetName())
			return nil
		}

		var requests []reconcile.Request
		for _, class := range classes {
			servers := k.Servers.List()
			if err := c.List(ctx, servers, client.MatchingFields{k.Servers.Field: class}); err != nil {
				log.Error(err, "Could not list servers for a settings event", "class", class)
				return nil
			}

			items, err := meta.ExtractList(servers)
			if err != nil {
				log.Error(err, "Could not read servers for a settings event", "class", class)
				return nil
			}
			for _, item := range items {
				if server, ok := item.(client.Object); ok {
					requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(server)})
				}
			}
		}

		return requests
	})
}

// classesOf returns the names of the classes that k serves whose
// parametersRef names the settings object called settings. A cluster holds
// few classes, so it lists all of them.
func (k Controller) classesOf(ctx context.Context, c client.Reader, settings string) ([]string, error) {
	list := k.Classes.List()
	if err := c.List(ctx, list); err != nil {
		return nil, err
	}

	items, err := meta.ExtractList(list)
	if err != nil {
		return nil, err
	}

	var names []string
	for _, item := range items {
		obj, ok := item.(client.Object)
		if !ok {
			continue
		}
		if class, ok := k.Classes.Of(obj); ok && k.PointsTo(class, settings) {
			names = append(names, obj.GetName())
		}
	}

	return names, nil
}
