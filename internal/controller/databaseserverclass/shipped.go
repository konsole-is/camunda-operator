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

package databaseserverclass

import (
	"context"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
)

// +kubebuilder:rbac:groups=core.camunda.io,resources=databaseserverclasses,verbs=get;create
// +kubebuilder:rbac:groups=providers.camunda.io,resources=cloudnativepgsettings,verbs=get;create

// maxRetryDelay bounds the wait between two tries of Start.
const maxRetryDelay = time.Minute

// Shipped creates the shipped class components.ShippedClass and its settings
// components.ShippedSettings, each time the manager starts. It is a manager
// Runnable.
type Shipped struct {
	client     client.Client
	retryDelay time.Duration
}

// NewShipped returns a Shipped that reads and creates through c.
func NewShipped(c client.Client) *Shipped {
	return &Shipped{client: c, retryDelay: time.Second}
}

// Start calls Apply. When Apply fails, Start logs the error and tries again,
// after a delay of at most maxRetryDelay. It returns nil once Apply succeeds
// or when ctx ends, so a failed write never stops the manager.
func (s *Shipped) Start(ctx context.Context) error {
	log := logf.FromContext(ctx).WithName("databaseserverclass-shipped")
	delay := s.retryDelay

	for {
		err := s.Apply(ctx)
		if err == nil {
			log.Info("Created the shipped DatabaseServerClass and CloudNativePGSettings where absent")
			return nil
		}
		log.Error(
			err,
			"Failed to create the shipped DatabaseServerClass and CloudNativePGSettings",
			"retryAfter",
			delay,
		)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		delay = min(2*delay, maxRetryDelay)
	}
}

// NeedLeaderElection reports true, so that only the leader replica creates
// the objects.
func (s *Shipped) NeedLeaderElection() bool {
	return true
}

// Apply creates the shipped settings and the shipped class, each only when no
// object of its name exists. It never changes an existing object, so an edit
// by a person stays. It stops at the first error.
func (s *Shipped) Apply(ctx context.Context) error {
	shipped := []struct {
		kind string
		obj  client.Object
	}{
		{
			kind: components.SettingsKind,
			obj: &providersv1.CloudNativePGSettings{
				ObjectMeta: metav1.ObjectMeta{Name: components.ShippedSettings},
			},
		},
		{
			kind: new(v1.DatabaseServerClass).GetKind(),
			obj: &v1.DatabaseServerClass{
				ObjectMeta: metav1.ObjectMeta{Name: components.ShippedClass},
				Spec: v1.DatabaseServerClassSpec{
					Controller: components.ControllerName,
					ParametersRef: &v1.DatabaseServerClassParametersRef{
						Group: providersv1.GroupVersion.Group,
						Kind:  components.SettingsKind,
						Name:  components.ShippedSettings,
					},
				},
			},
		},
	}

	for _, o := range shipped {
		if err := s.createIfAbsent(ctx, o.obj); err != nil {
			return fmt.Errorf("creating %s %q: %w", o.kind, o.obj.GetName(), err)
		}
	}

	return nil
}

func (s *Shipped) createIfAbsent(ctx context.Context, obj client.Object) error {
	live := obj.DeepCopyObject().(client.Object)
	err := s.client.Get(ctx, client.ObjectKeyFromObject(obj), live)
	if !apierrors.IsNotFound(err) {
		return err
	}

	// Another replica, or a person, can create the object between the read
	// and the create.
	if err := s.client.Create(ctx, obj); err != nil && !apierrors.IsAlreadyExists(err) {
		return err
	}

	return nil
}
