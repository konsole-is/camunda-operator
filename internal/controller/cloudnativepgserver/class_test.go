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
	"errors"
	"testing"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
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
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// classReader returns a reader that holds objects.
func classReader(t *testing.T, objects ...client.Object) client.Reader {
	t.Helper()

	s := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(s))

	return fake.NewClientBuilder().WithScheme(s).WithObjects(objects...).Build()
}

// serverOfClass returns a server that names class.
func serverOfClass(class string) *v1.DatabaseServer {
	return &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: "camunda-ns"},
		Spec:       v1.DatabaseServerSpec{Class: class},
	}
}

func TestServedClassIgnoresAMissingClass(t *testing.T) {
	t.Parallel()

	_, served, err := components.Controller.Served(t.Context(), classReader(t), serverOfClass("missing").Spec.Class)
	require.NoError(t, err)
	assert.False(t, served)
}

func TestServedClassIgnoresAnotherController(t *testing.T) {
	t.Parallel()

	other := &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "other"},
		Spec:       v1.DatabaseServerClassSpec{Controller: "example.com/other"},
	}

	server := serverOfClass("other")
	_, served, err := components.Controller.Served(t.Context(), classReader(t, other), server.Spec.Class)
	require.NoError(t, err)
	assert.False(t, served)
}

func TestServedClassServesItsOwn(t *testing.T) {
	t.Parallel()

	own := &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: components.ShippedClass},
		Spec:       v1.DatabaseServerClassSpec{Controller: components.ControllerName},
	}

	server := serverOfClass(components.ShippedClass)
	class, served, err := components.Controller.Served(t.Context(), classReader(t, own), server.Spec.Class)
	require.NoError(t, err)
	require.True(t, served)
	assert.Equal(t, components.ClassOf(own), class)
}

// serverInNewNamespace creates a namespace and a server of class in it, and
// returns the server. mutate changes the spec before the create.
func serverInNewNamespace(class string, mutate func(*v1.DatabaseServerSpec)) *v1.DatabaseServer {
	GinkgoHelper()

	namespace := "dbs-" + utilrand.String(8)
	Expect(k8sClient.Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	})).To(Succeed())

	server := &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "camunda", Namespace: namespace},
		Spec: v1.DatabaseServerSpec{
			Class:                class,
			Version:              "17",
			Size:                 serverSize(),
			Storage:              &v1.DatabaseServerStorage{Size: new(resource.MustParse("1Gi"))},
			DatabaseServerConfig: "camunda",
		},
	}
	mutate(&server.Spec)
	createServer(server)

	return server
}

// expectClusterInstances waits until the CloudNativePG cluster of server asks
// for the given number of instances.
func expectClusterInstances(server *v1.DatabaseServer, instances int) {
	GinkgoHelper()

	Eventually(func(g Gomega) {
		var cluster cnpgv1.Cluster
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &cluster)).To(Succeed())
		g.Expect(cluster.Spec.Instances).To(Equal(instances))
	}, timeout, interval).Should(Succeed())
}

var _ = Describe("DatabaseServer class", func() {
	It("leaves a server of another class alone", func() {
		other := &v1.DatabaseServerClass{
			ObjectMeta: metav1.ObjectMeta{Name: "other-" + utilrand.String(8)},
			Spec:       v1.DatabaseServerClassSpec{Controller: "example.com/other"},
		}
		Expect(k8sClient.Create(ctx, other)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, other) })

		server := serverInNewNamespace(other.Name, func(*v1.DatabaseServerSpec) {})

		Consistently(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(latest.Status).To(Equal(v1.DatabaseServerStatus{}), "the server got a status")

			var recorded corev1.EventList
			g.Expect(k8sClient.List(ctx, &recorded, client.InNamespace(server.Namespace))).To(Succeed())
			g.Expect(recorded.Items).To(BeEmpty(), "an event names the server")

			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &cnpgv1.Cluster{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "a CloudNativePG cluster was built")

			err = k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &v1.DatabaseServerConfig{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "a contract was published")
		}, 5*time.Second, interval).Should(Succeed())
	})

	It("reports ClassNotAccepted while the settings of the class are missing", func() {
		settings := &providersv1.CloudNativePGSettings{
			ObjectMeta: metav1.ObjectMeta{Name: "dbss-" + utilrand.String(8)},
		}
		class := classOf(settings)
		server := serverInNewNamespace(class.Name, func(*v1.DatabaseServerSpec) {})

		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonClassNotAccepted)
		Expect(conditionOf(server, v1.ConditionReady).Message).To(ContainSubstring(settings.Name))

		By("creating the settings")
		Expect(k8sClient.Create(ctx, settings)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })

		Eventually(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).NotTo(Equal(v1.ReasonClassNotAccepted))
		}, timeout, interval).Should(Succeed())
	})

	It("serves a server once its class exists", func() {
		settings := &providersv1.CloudNativePGSettings{
			ObjectMeta: metav1.ObjectMeta{Name: "dbss-" + utilrand.String(8)},
		}
		Expect(k8sClient.Create(ctx, settings)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, settings) })
		className := "dbsc-" + utilrand.String(8)
		server := serverInNewNamespace(className, func(*v1.DatabaseServerSpec) {})

		Consistently(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(latest.Status).To(Equal(v1.DatabaseServerStatus{}), "a server without a class got a status")
		}, 2*time.Second, interval).Should(Succeed())

		By("creating the class")
		class := &v1.DatabaseServerClass{
			ObjectMeta: metav1.ObjectMeta{Name: className},
			Spec: v1.DatabaseServerClassSpec{
				Controller: components.ControllerName,
				ParametersRef: &v1.ClassParametersRef{
					Group: providersv1.GroupVersion.Group,
					Kind:  components.SettingsKind,
					Name:  settings.Name,
				},
			},
		}
		Expect(k8sClient.Create(ctx, class)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, class) })

		expectClusterInstances(server, 1)
	})

	It("keeps serving the servers of a class that is being deleted", func() {
		const holder = "example.com/hold"
		server, _, _ := serverOnSettings("")
		expectClusterInstances(server, 1)

		By("deleting the class while a finalizer holds it")
		var class v1.DatabaseServerClass
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: server.Spec.Class}, &class)).To(Succeed())
		original := class.DeepCopy()
		class.Finalizers = append(class.Finalizers, holder)
		Expect(k8sClient.Patch(ctx, &class, client.MergeFrom(original))).To(Succeed())
		DeferCleanup(func() {
			var latest v1.DatabaseServerClass
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(&class), &latest); err != nil {
				return
			}
			held := latest.DeepCopy()
			latest.Finalizers = nil
			_ = k8sClient.Patch(ctx, &latest, client.MergeFrom(held))
		})
		Expect(k8sClient.Delete(ctx, &class)).To(Succeed())

		By("asking for a second instance")
		Expect(update(server, func(s *v1.DatabaseServer) { s.Spec.Instances = new(int32(2)) })).To(Succeed())

		expectClusterInstances(server, 2)
	})

	// A server never reads the size offers of its class.
	It("keeps serving a server whose class holds an invalid size offer", func() {
		server, _, _ := serverOnSettings("")
		expectClusterInstances(server, 1)

		By("giving the class an offer whose limit is less than its request")
		var class v1.DatabaseServerClass
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: server.Spec.Class}, &class)).To(Succeed())
		original := class.DeepCopy()
		class.Spec.Sizes = []v1.ServerSizeOffer{{
			Name: "small",
			Size: v1.ServerSize{Resources: &v1.ServerResources{
				Requests: &v1.CPUAndMemory{Memory: new(resource.MustParse("2Gi"))},
				Limits:   &v1.CPUAndMemory{Memory: new(resource.MustParse("1Gi"))},
			}},
		}}
		Expect(k8sClient.Patch(ctx, &class, client.MergeFrom(original))).To(Succeed())

		_, err := components.AcceptClass(ctx, k8sClient, components.ClassOf(&class))
		var refused *conditions.PreCheckFailure
		Expect(errors.As(err, &refused)).To(BeTrue(), "the class accepts the invalid offer")
		Expect(refused.Reason).To(Equal(v1.ReasonInvalidSizes))

		By("asking for a second instance")
		Expect(update(server, func(s *v1.DatabaseServer) { s.Spec.Instances = new(int32(2)) })).To(Succeed())

		expectClusterInstances(server, 2)
		Consistently(func(g Gomega) {
			ready := conditionOf(server, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).NotTo(Equal(v1.ReasonClassNotAccepted))
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("reports SizeFormMissing for a server with only size.instanceClass", func() {
		server := serverInNewNamespace(components.ShippedClass, func(spec *v1.DatabaseServerSpec) {
			spec.Size = &v1.ServerSize{InstanceClass: "db.t4g.medium"}
		})

		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonSizeFormMissing)
		Expect(conditionOf(server, v1.ConditionReady).Message).To(ContainSubstring("size.resources"))
	})

	It("reports StorageSizeMissing and builds nothing for a server without a storage size", func() {
		server := serverInNewNamespace(components.ShippedClass, func(spec *v1.DatabaseServerSpec) {
			spec.Storage = nil
		})

		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonStorageSizeMissing)
		Expect(conditionOf(server, v1.ConditionReady).Message).To(ContainSubstring("spec.storage.size"))
		Consistently(func(g Gomega) {
			err := k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &cnpgv1.Cluster{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "a CloudNativePG cluster was built")

			err = k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &v1.DatabaseServerConfig{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue(), "a contract was published")
		}, 2*time.Second, interval).Should(Succeed())
	})

	It("reports BackupStorageMissing for a server with pitr and no bucket", func() {
		server := serverInNewNamespace(components.ShippedClass, func(spec *v1.DatabaseServerSpec) {
			spec.PITR = &v1.DatabaseServerPITR{RetentionDays: 7}
		})

		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonBackupStorageMissing)
	})

	It("lists the fields it ignores", func() {
		server := serverInNewNamespace(components.ShippedClass, func(spec *v1.DatabaseServerSpec) {
			spec.Size.InstanceClass = "db.t4g.medium"
			spec.Storage.Encryption = &v1.DatabaseServerEncryption{KeyRef: "arn:aws:kms:eu-west-1:1:key/orders"}
		})

		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(latest.Status.IgnoredFields).To(Equal([]string{"size.instanceClass", "storage.encryption"}))
		}, timeout, interval).Should(Succeed())
	})

	// A status that moved on each pass would write on each pass, and each
	// write enqueues the server again.
	It("writes the status once when nothing changed", func() {
		server, settings, _ := serverOnSettings("")
		writeSuperuserSecret(server)
		makeClusterHealthy(server, "7000000000000000031")
		expectCondition(server, v1.ConditionReady, metav1.ConditionTrue)

		// Settled is a revision that stood for a whole second.
		var settled v1.DatabaseServer
		Eventually(func(g Gomega) {
			previous := settled.ResourceVersion
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &settled)).To(Succeed())
			g.Expect(settled.ResourceVersion).To(Equal(previous))
		}, timeout, time.Second).Should(Succeed())

		By("enqueueing the server through its settings")
		updateSettings(settings, func(s *providersv1.CloudNativePGSettings) {
			s.Annotations = map[string]string{"touched": "true"}
		})

		Consistently(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &latest)).To(Succeed())
			g.Expect(latest.ResourceVersion).To(Equal(settled.ResourceVersion))
		}, 3*time.Second, interval).Should(Succeed())
	})
})
