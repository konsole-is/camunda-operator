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

package conformance

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// newClassTestSuite returns the class suite of cfg on a fake cluster that
// holds objs, with funcs around the fake client.
func newClassTestSuite(t *testing.T, cfg ClassConfig, funcs interceptor.Funcs, objs ...client.Object) *classSuite {
	t.Helper()

	scheme, err := newScheme()
	require.NoError(t, err)

	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()

	return newClassSuite(cfg, nil, interceptor.NewClient(c, funcs))
}

// runObjects returns a class and a server of a run, and a contract that the
// server owns.
func runObjects(namespace string) (*v1.DatabaseServerClass, *v1.DatabaseServer, *v1.DatabaseServerConfig) {
	class := &v1.DatabaseServerClass{ObjectMeta: metav1.ObjectMeta{Name: "conformance-x7k2p-copy", UID: "class-uid"}}
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "conformance-x7k2p", UID: "server-uid"},
		Spec:       v1.DatabaseServerSpec{DatabaseServerConfig: "conformance-x7k2p"},
	}
	contract := &v1.DatabaseServerConfig{ObjectMeta: metav1.ObjectMeta{
		Namespace: namespace,
		Name:      "conformance-x7k2p",
		UID:       "contract-uid",
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: v1.GroupVersion.String(),
			Kind:       "DatabaseServer",
			Name:       server.Name,
			UID:        server.UID,
		}},
	}}

	return class, server, contract
}

func TestDeleteRunDeletesTheServersThenWhatTheyOwnThenTheClasses(t *testing.T) {
	cfg := validClassConfig()
	cfg.Timeouts.Deletion = time.Second
	class, server, contract := runObjects(cfg.Namespace)
	var deleted []string
	funcs := interceptor.Funcs{Delete: func(
		ctx context.Context,
		c client.WithWatch,
		obj client.Object,
		opts ...client.DeleteOption,
	) error {
		deleted = append(deleted, describe(obj))
		return c.Delete(ctx, obj, opts...)
	}}
	s := newClassTestSuite(t, cfg, funcs, class, server, contract)

	err := s.deleteRun(t.Context(), []client.Object{class.DeepCopy(), server.DeepCopy()}, nil)
	require.NoError(t, err)

	assert.Equal(t, []string{describe(server), describe(contract), describe(class)}, deleted)
	for _, obj := range []client.Object{class, server, contract} {
		err := s.client.Get(t.Context(), client.ObjectKeyFromObject(obj), obj.DeepCopyObject().(client.Object))
		assert.True(t, apierrors.IsNotFound(err), "%s: got %v", describe(obj), err)
	}
}

func TestDeleteRunNamesTheObjectsThatRemainAfterTheDeletionTimeout(t *testing.T) {
	cfg := validClassConfig()
	cfg.Timeouts.Deletion = time.Second
	class, server, _ := runObjects(cfg.Namespace)
	server.Finalizers = []string{"example.com/managed-postgres"}
	class.Finalizers = []string{"example.com/managed-postgres"}
	s := newClassTestSuite(t, cfg, interceptor.Funcs{}, class, server)

	err := s.deleteRun(t.Context(), []client.Object{class.DeepCopy(), server.DeepCopy()}, nil)

	assert.ErrorContains(t, err, "the servers of the run to be gone within 1s: "+describe(server)+" still exists")
	assert.ErrorContains(t, err, "the classes of the run to be gone within 1s: "+describe(class)+" still exists")
}

func TestDeleteRunDeletesAContractOfANameOfTheRunWithoutAnOwner(t *testing.T) {
	cfg := validClassConfig()
	cfg.Timeouts.Deletion = time.Second
	_, server, _ := runObjects(cfg.Namespace)
	unowned := &v1.DatabaseServerConfig{ObjectMeta: metav1.ObjectMeta{
		Namespace: cfg.Namespace,
		Name:      server.Spec.DatabaseServerConfig + renamedSuffix,
		UID:       "unowned-uid",
	}}
	s := newClassTestSuite(t, cfg, interceptor.Funcs{}, server, unowned)

	require.NoError(t, s.deleteRun(t.Context(), []client.Object{server.DeepCopy()}, nil))

	err := s.client.Get(t.Context(), client.ObjectKeyFromObject(unowned), &v1.DatabaseServerConfig{})
	assert.True(t, apierrors.IsNotFound(err), "got %v", err)
}

func TestDeleteRunKeepsTheContractsOfTheNamesOfTheRunThatExistedBefore(t *testing.T) {
	cfg := validClassConfig()
	cfg.Timeouts.Deletion = time.Second
	_, server, _ := runObjects(cfg.Namespace)
	var before []client.Object
	for _, name := range []string{server.Spec.DatabaseServerConfig, server.Spec.DatabaseServerConfig + renamedSuffix} {
		before = append(before, &v1.DatabaseServerConfig{ObjectMeta: metav1.ObjectMeta{
			Namespace: cfg.Namespace,
			Name:      name,
			UID:       types.UID(name + "-uid"),
		}})
	}
	s := newClassTestSuite(t, cfg, interceptor.Funcs{}, append(before, server)...)
	kept, err := s.existingContracts(t.Context(), contractNamesOf([]client.Object{server}))
	require.NoError(t, err)

	require.NoError(t, s.deleteRun(t.Context(), []client.Object{server.DeepCopy()}, kept))

	for _, contract := range before {
		assert.NoError(t, s.client.Get(t.Context(), client.ObjectKeyFromObject(contract), &v1.DatabaseServerConfig{}))
	}
}

func TestDeleteRunKeepsAContractOfANameOfTheRunThatAnotherOwnerHolds(t *testing.T) {
	cfg := validClassConfig()
	cfg.Timeouts.Deletion = time.Second
	_, server, _ := runObjects(cfg.Namespace)
	foreign := &v1.DatabaseServerConfig{ObjectMeta: metav1.ObjectMeta{
		Namespace: cfg.Namespace,
		Name:      server.Spec.DatabaseServerConfig,
		UID:       "foreign-uid",
		OwnerReferences: []metav1.OwnerReference{
			{APIVersion: "v1", Kind: "ConfigMap", Name: "other", UID: "other-uid"},
		},
	}}
	s := newClassTestSuite(t, cfg, interceptor.Funcs{}, server, foreign)

	require.NoError(t, s.deleteRun(t.Context(), []client.Object{server.DeepCopy()}, nil))

	assert.NoError(t, s.client.Get(t.Context(), client.ObjectKeyFromObject(foreign), &v1.DatabaseServerConfig{}))
}
