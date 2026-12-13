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

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
)

// SetFinalizer adds the finalizer called finalizer to class when keep is true,
// or removes it, and writes the change when there is one. class carries the
// written object afterwards. When the class changed since class was read, the
// write fails with a conflict and changes nothing.
func SetFinalizer(ctx context.Context, c client.Client, class client.Object, finalizer string, keep bool) error {
	original := class.DeepCopyObject().(client.Object)

	var changed bool
	if keep {
		changed = controllerutil.AddFinalizer(class, finalizer)
	} else {
		changed = controllerutil.RemoveFinalizer(class, finalizer)
	}
	if !changed {
		return nil
	}

	// A merge patch replaces the whole list of finalizers, so without the
	// lock a stale read drops a finalizer that another party added since.
	patch := client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{})
	if err := c.Patch(ctx, class, patch); err != nil {
		return fmt.Errorf("writing the finalizer of class %q: %w", class.GetName(), err)
	}

	return nil
}

// SettleFinalizer returns the result of a pass that ends on the error err of
// SetFinalizer. A conflict asks for a new pass after
// ownerstatus.ConflictRequeue with no error. Any other error comes back.
func SettleFinalizer(err error) (ctrl.Result, error) {
	if apierrors.IsConflict(err) {
		return ctrl.Result{RequeueAfter: ownerstatus.ConflictRequeue}, nil
	}

	return ctrl.Result{}, err
}
