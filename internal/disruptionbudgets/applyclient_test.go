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

package disruptionbudgets

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

func TestOnlyBudgetsFailed(t *testing.T) {
	denied := errors.New("admission webhook denied the request")
	c := NewApplyClient(fake.NewClientBuilder().WithInterceptorFuncs(interceptor.Funcs{
		Delete: func(context.Context, client.WithWatch, client.Object, ...client.DeleteOption) error {
			return denied
		},
	}).Build())
	budget := c.Delete(t.Context(), &policyv1.PodDisruptionBudget{})
	service := c.Delete(t.Context(), &corev1.Service{})
	require.ErrorIs(t, budget, denied)
	require.ErrorIs(t, service, denied)

	assert.True(t, OnlyBudgetsFailed(budget))
	assert.True(t, OnlyBudgetsFailed(fmt.Errorf("deleting: %w", errors.Join(budget, budget))))
	assert.False(t, OnlyBudgetsFailed(service))
	assert.False(t, OnlyBudgetsFailed(errors.Join(budget, service)), "the Service failed too")
}
