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
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/internal/ownerstatus"
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
)

// deletedClass returns a deleted class of the CloudNativePG controller that
// holds the finalizer of the controller and the given other finalizers.
func deletedClass(others ...string) *v1.DatabaseServerClass {
	return &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "orders",
			DeletionTimestamp: new(metav1.Now()),
			Finalizers:        append([]string{components.ControllerName}, others...),
		},
		Spec: v1.DatabaseServerClassSpec{Controller: components.ControllerName},
	}
}

// finalizerClients returns the client of the cache and the live reader of a
// reconciler. The cache holds cached, and the live reader holds live.
func finalizerClients(
	t *testing.T,
	cached []client.Object,
	live []client.Object,
) (client.WithWatch, client.Reader) {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(scheme))
	cache := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(cached...).
		WithStatusSubresource(&v1.DatabaseServerClass{}).
		WithIndex(&v1.DatabaseServer{}, refindex.DatabaseServerClassField, func(o client.Object) []string {
			return []string{o.(*v1.DatabaseServer).Spec.Class}
		}).
		Build()

	return cache, fake.NewClientBuilder().WithScheme(scheme).WithObjects(live...).Build()
}

// The cache can miss a server that was just created.
func TestReconcileKeepsTheFinalizerWhileALiveReadFindsAServer(t *testing.T) {
	t.Parallel()

	class := deletedClass()
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: "team-a"},
		Spec:       v1.DatabaseServerSpec{Class: class.Name},
	}
	cache, live := finalizerClients(t, []client.Object{class}, []client.Object{server})
	r := &Reconciler{Client: cache, APIReader: live, Scheme: cache.Scheme()}

	_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(class)})
	require.NoError(t, err)

	var current v1.DatabaseServerClass
	require.NoError(t, cache.Get(t.Context(), client.ObjectKeyFromObject(class), &current))
	assert.Contains(t, current.Finalizers, components.ControllerName)
}

// A write from a stale read must not drop a finalizer that another party
// added after the read.
func TestReconcileRequeuesWhenTheClassChangedSinceTheRead(t *testing.T) {
	t.Parallel()

	const other = "example.com/other"
	class := deletedClass(other)
	cache, live := finalizerClients(t, []client.Object{class}, nil)
	stale := interceptor.NewClient(cache, interceptor.Funcs{
		Get: func(
			ctx context.Context,
			c client.WithWatch,
			key client.ObjectKey,
			obj client.Object,
			opts ...client.GetOption,
		) error {
			if err := c.Get(ctx, key, obj, opts...); err != nil {
				return err
			}
			if read, ok := obj.(*v1.DatabaseServerClass); ok {
				read.Finalizers = []string{components.ControllerName}
				read.ResourceVersion = "1"
			}
			return nil
		},
	})
	r := &Reconciler{Client: stale, APIReader: live, Scheme: cache.Scheme()}

	res, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(class)})
	require.NoError(t, err)
	assert.Equal(t, ownerstatus.ConflictRequeue, res.RequeueAfter)

	var current v1.DatabaseServerClass
	require.NoError(t, cache.Get(t.Context(), client.ObjectKeyFromObject(class), &current))
	assert.ElementsMatch(t, []string{components.ControllerName, other}, current.Finalizers)
}

// acceptedClass creates settings and a class that points to them, and
// returns the class once it is accepted and holds the finalizer.
func acceptedClass() *v1.DatabaseServerClass {
	GinkgoHelper()

	settings := newSettings()
	create(settings)
	class := newClass(settings.Name)
	create(class)

	expectAccepted(class, metav1.ConditionTrue, v1.ReasonAccepted, "")
	expectFinalizer(class)

	return class
}

// expectFinalizer waits until class holds the finalizer of the controller.
func expectFinalizer(class *v1.DatabaseServerClass) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var latest v1.DatabaseServerClass
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(class), &latest)).To(Succeed())
		g.Expect(latest.Finalizers).To(ContainElement(components.ControllerName))
	}, timeout, interval).Should(Succeed())
}

// expectKeptWhileAServerNamesIt creates a server of class, deletes class, and
// expects class to stay while the server exists and to go once it is gone.
func expectKeptWhileAServerNamesIt(class *v1.DatabaseServerClass) {
	GinkgoHelper()

	namespace := "dbsc-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	})).To(Succeed())
	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
		Spec: v1.DatabaseServerSpec{
			Class:                class.Name,
			Storage:              &v1.DatabaseServerStorage{Size: new(resource.MustParse("1Gi"))},
			DatabaseServerConfig: "camunda",
		},
	}
	Expect(k8sClient.Create(ctx, server)).To(Succeed())

	Expect(k8sClient.Delete(ctx, class)).To(Succeed())

	Consistently(func(g Gomega) {
		var latest v1.DatabaseServerClass
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(class), &latest)).To(Succeed())
		g.Expect(latest.DeletionTimestamp).NotTo(BeNil())
		g.Expect(latest.Finalizers).To(ContainElement(components.ControllerName))
	}, 3*time.Second, interval).Should(Succeed())

	By("deleting the server")
	Expect(k8sClient.Delete(ctx, server)).To(Succeed())

	Eventually(func() bool {
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(class), &v1.DatabaseServerClass{})
		return apierrors.IsNotFound(err)
	}, timeout, interval).Should(BeTrue(), "the class stayed after its last server went")
}

var _ = Describe("DatabaseServerClass finalizer", func() {
	It("keeps a class while a server names it", func() {
		expectKeptWhileAServerNamesIt(acceptedClass())
	})

	// The servers of the class read no offer, so they keep running on it.
	It("keeps a class with an invalid size offer while a server names it", func() {
		settings := newSettings()
		create(settings)
		class := newClass(settings.Name)
		class.Spec.Sizes = []v1.DatabaseServerSizeOffer{{
			Name: "small",
			Size: v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
				Requests: &v1.CPUAndMemory{CPU: quantity("-1")},
			}},
		}}
		create(class)

		expectAccepted(class, metav1.ConditionFalse, v1.ReasonInvalidSizes, `Size offer "small"`)
		expectFinalizer(class)
		expectKeptWhileAServerNamesIt(class)
	})

	It("lets a class that no server names go", func() {
		class := acceptedClass()

		Expect(k8sClient.Delete(ctx, class)).To(Succeed())

		Eventually(func() bool {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(class), &v1.DatabaseServerClass{})
			return apierrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue())
	})

	It("holds the finalizer of a class that it does not accept", func() {
		class := newClass(newSettings().Name)
		create(class)

		expectAccepted(class, metav1.ConditionFalse, v1.ReasonInvalidParameters, "not found")
		expectFinalizer(class)
	})
})
