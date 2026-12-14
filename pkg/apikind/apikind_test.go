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

package apikind

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var serviceMonitor = schema.GroupVersionKind{Group: "monitoring.coreos.com", Version: "v1", Kind: "ServiceMonitor"}

// failingMapper fails every mapping with err.
type failingMapper struct {
	meta.RESTMapper
	err error
}

func (m failingMapper) RESTMapping(schema.GroupKind, ...string) (*meta.RESTMapping, error) {
	return nil, m.err
}

// mapperOf returns a mapper that serves each of kinds.
func mapperOf(kinds ...schema.GroupVersionKind) meta.RESTMapper {
	mapper := meta.NewDefaultRESTMapper(nil)
	for _, gvk := range kinds {
		mapper.Add(gvk, meta.RESTScopeNamespace)
	}

	return mapper
}

func TestServedAtItsVersion(t *testing.T) {
	served, err := Served(mapperOf(serviceMonitor), serviceMonitor)

	require.NoError(t, err)
	assert.True(t, served)
}

func TestNotServedOnNoMatch(t *testing.T) {
	served, err := Served(mapperOf(), serviceMonitor)

	require.NoError(t, err)
	assert.False(t, served)
}

func TestNotServedAtAnotherVersion(t *testing.T) {
	other := serviceMonitor
	other.Version = "v1beta1"

	served, err := Served(mapperOf(other), serviceMonitor)

	require.NoError(t, err)
	assert.False(t, served)
}

func TestServedReturnsAnErrorThatIsNotANoMatch(t *testing.T) {
	discovery := errors.New("discovery failed")

	_, err := Served(failingMapper{err: discovery}, serviceMonitor)

	assert.ErrorIs(t, err, discovery)
}

func TestNilMapperServesNothing(t *testing.T) {
	served, err := Served(nil, serviceMonitor)

	require.NoError(t, err)
	assert.False(t, served)
}
