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

package databaseserver

import (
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
	components "github.com/konsole-is/camunda-operator/pkg/components/databaseserver"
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

	class, err := servedClass(t.Context(), classReader(t), serverOfClass("missing"))
	require.NoError(t, err)
	assert.Nil(t, class)
}

func TestServedClassIgnoresAnotherController(t *testing.T) {
	t.Parallel()

	other := &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: "other"},
		Spec:       v1.DatabaseServerClassSpec{Controller: "example.com/other"},
	}

	class, err := servedClass(t.Context(), classReader(t, other), serverOfClass("other"))
	require.NoError(t, err)
	assert.Nil(t, class)
}

func TestServedClassServesItsOwn(t *testing.T) {
	t.Parallel()

	own := &v1.DatabaseServerClass{
		ObjectMeta: metav1.ObjectMeta{Name: components.ShippedClass},
		Spec:       v1.DatabaseServerClassSpec{Controller: components.ControllerName},
	}

	class, err := servedClass(t.Context(), classReader(t, own), serverOfClass(components.ShippedClass))
	require.NoError(t, err)
	require.NotNil(t, class)
	assert.Equal(t, components.ShippedClass, class.Name)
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
			Storage:              v1.DatabaseServerStorage{Size: resource.MustParse("1Gi")},
			DatabaseServerConfig: "camunda",
		},
	}
	mutate(&server.Spec)
	createServer(server)

	return server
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

	It("reports SizeFormMissing for a server with only size.instanceClass", func() {
		server := serverInNewNamespace(components.ShippedClass, func(spec *v1.DatabaseServerSpec) {
			spec.Size = &v1.DatabaseServerSize{InstanceClass: "db.t4g.medium"}
		})

		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonSizeFormMissing)
		Expect(conditionOf(server, v1.ConditionReady).Message).To(ContainSubstring("size.resources"))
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
