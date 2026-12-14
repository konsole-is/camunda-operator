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

package eckserver

import (
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

// expectKept checks that the object at key stays the object with uid, and
// that it carries no owner reference.
func expectKept(key client.ObjectKey, obj client.Object, uid types.UID) {
	GinkgoHelper()

	Consistently(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, key, obj)).To(Succeed())
		g.Expect(obj.GetUID()).To(Equal(uid))
		g.Expect(obj.GetOwnerReferences()).To(BeEmpty())
	}, 2*time.Second, interval).Should(Succeed())
}

// The operator derives these names from the server, and a user can create an
// object of the same name. An object that the server does not own is not the
// operator's to delete.
var _ = Describe("SearchServer objects of the user", func() {
	// Without monitoring the metrics component is off and deletes what it
	// owns.
	It("keeps a Service of the user with the derived metrics name while monitoring is off", func() {
		server := newServer(newNamespace(), "search", eck.ShippedClass)
		key := client.ObjectKey{Namespace: server.Namespace, Name: server.Name + "-es-metrics"}
		svc := &corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, Name: key.Name},
			Spec:       corev1.ServiceSpec{Ports: []corev1.ServicePort{{Name: "http", Port: 80}}},
		}
		Expect(k8sClient.Create(ctx, svc)).To(Succeed())
		createServer(server)

		expectConditionReason(server, v1.ConditionMetricsReady, metav1.ConditionTrue, string(component.Disabled))
		expectKept(key, &corev1.Service{}, svc.UID)
	})

	// A suspension deletes the ECK resource that the server owns. One that
	// the server never applied is not suspended and not deleted.
	It("keeps an ECK resource of the user with the name of a suspended server", func() {
		server := newServer(newNamespace(), "search", eck.ShippedClass)
		server.Spec.Suspend = true
		es := &esv1.Elasticsearch{
			ObjectMeta: metav1.ObjectMeta{Namespace: server.Namespace, Name: server.Name},
			Spec: esv1.ElasticsearchSpec{
				Version:  serverVersion,
				NodeSets: []esv1.NodeSet{{Name: "default", Count: 1}},
			},
		}
		Expect(k8sClient.Create(ctx, es)).To(Succeed())
		createServer(server)

		expectConditionReason(server, v1.ConditionElasticsearchReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonClusterTaken)
		expectKept(client.ObjectKeyFromObject(es), &esv1.Elasticsearch{}, es.UID)
	})
})
