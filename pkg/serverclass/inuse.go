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
	"fmt"
	"slices"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Servers names the server kind of a class kind: the list to read, the
// cache index on the class name, and how to read the class name of a server.
type Servers struct {
	// List returns an empty list of the server kind.
	List func() client.ObjectList
	// Field is the cache index that keys each server by the name of its
	// class.
	Field string
	// ClassOf returns the name of the class of a server, or the empty string
	// when the object names no class or is not of the server kind.
	ClassOf func(client.Object) string
}

// InUse reports whether a server names the class called class. It reads the
// cache by the index first and then every server live, because the API server
// has no field selector for the class of a server.
func (s Servers) InUse(ctx context.Context, cached, live client.Reader, class string) (bool, error) {
	indexed := s.List()
	if err := cached.List(ctx, indexed, client.MatchingFields{s.Field: class}, client.Limit(1)); err != nil {
		return false, fmt.Errorf("listing the servers of class %q: %w", class, err)
	}
	if meta.LenList(indexed) > 0 {
		return true, nil
	}

	all := s.List()
	if err := live.List(ctx, all); err != nil {
		return false, fmt.Errorf("listing the servers of class %q live: %w", class, err)
	}

	items, err := meta.ExtractList(all)
	if err != nil {
		return false, fmt.Errorf("reading the servers of class %q: %w", class, err)
	}

	return slices.ContainsFunc(items, func(o runtime.Object) bool {
		server, ok := o.(client.Object)
		return ok && s.ClassOf(server) == class
	}), nil
}
