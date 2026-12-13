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

package cloudnativepgserver

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
)

// servedClass returns the class of server when this controller serves it: the
// class exists and its spec.controller is components.ControllerName. It
// returns nil for any other server, which this controller must leave alone.
// It changes nothing. Any error is a failed read.
func servedClass(
	ctx context.Context,
	r client.Reader,
	server *v1.DatabaseServer,
) (*v1.DatabaseServerClass, error) {
	var class v1.DatabaseServerClass
	if err := r.Get(ctx, client.ObjectKey{Name: server.Spec.Class}, &class); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("reading DatabaseServerClass %q: %w", server.Spec.Class, err)
	}

	if !components.ClassOf(&class).Serves(components.ControllerName) {
		return nil, nil
	}

	return &class, nil
}
