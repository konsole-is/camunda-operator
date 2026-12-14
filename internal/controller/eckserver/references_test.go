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
	"errors"
	"testing"
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

func TestCheckReferences(t *testing.T) {
	t.Parallel()

	server := &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: "ns"}}
	keystore := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "keystore", Namespace: "ns"},
		Data:       map[string][]byte{"token": []byte("value")},
	}
	logging := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: "logging", Namespace: "ns"},
		Data:       map[string]string{"level": "info"},
	}
	elsewhere := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "env", Namespace: "other"}}

	tests := []struct {
		name    string
		refs    []eck.Reference
		reason  string
		message string
	}{
		{
			name: "every object and key is there",
			refs: []eck.Reference{
				{Kind: eck.ReferenceKindSecret, Name: "keystore", Keys: []string{"token"}},
				{Kind: eck.ReferenceKindConfigMap, Name: "logging", Keys: []string{"level"}},
			},
		},
		{
			name:    "a Secret is missing",
			refs:    []eck.Reference{{Kind: eck.ReferenceKindSecret, Name: "env"}},
			reason:  v1.ReasonMissingSecret,
			message: `ECKSettings "search": Secret ns/env not found`,
		},
		{
			name: "a Secret lacks a key",
			refs: []eck.Reference{
				{Kind: eck.ReferenceKindSecret, Name: "keystore", Keys: []string{"token", "other"}},
			},
			reason:  v1.ReasonMissingSecret,
			message: `ECKSettings "search": Secret ns/keystore is missing key "other"`,
		},
		{
			name:    "a ConfigMap is missing",
			refs:    []eck.Reference{{Kind: eck.ReferenceKindConfigMap, Name: "tuning"}},
			reason:  v1.ReasonInvalidReference,
			message: `ECKSettings "search": ConfigMap ns/tuning not found`,
		},
		{
			name: "a ConfigMap lacks a key",
			refs: []eck.Reference{
				{Kind: eck.ReferenceKindConfigMap, Name: "logging", Keys: []string{"format"}},
			},
			reason:  v1.ReasonInvalidReference,
			message: `ECKSettings "search": ConfigMap ns/logging has no key "format"`,
		},
		{
			name: "two objects are missing",
			refs: []eck.Reference{
				{Kind: eck.ReferenceKindConfigMap, Name: "tuning"},
				{Kind: eck.ReferenceKindSecret, Name: "env"},
			},
			reason:  v1.ReasonInvalidReference,
			message: `ECKSettings "search": ConfigMap ns/tuning not found`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := runtime.NewScheme()
			require.NoError(t, scheme.AddToScheme(s))
			r := &Reconciler{
				APIReader: fake.NewClientBuilder().WithScheme(s).WithObjects(keystore, logging, elsewhere).Build(),
			}

			err := r.checkReferences(t.Context(), server, "search", tt.refs)

			if tt.reason == "" {
				assert.NoError(t, err)
				return
			}
			var failure *conditions.PreCheckFailure
			require.True(t, errors.As(err, &failure), "checkReferences returned %v", err)
			assert.Equal(t, tt.reason, failure.Reason)
			assert.Equal(t, tt.message, failure.Message)
		})
	}
}

// createSecret creates a Secret called name with data in namespace and
// returns it.
func createSecret(namespace, name string, data map[string][]byte) *corev1.Secret {
	GinkgoHelper()

	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace}, Data: data}
	Expect(k8sClient.Create(ctx, secret)).To(Succeed())

	return secret
}

// createConfigMap creates a ConfigMap called name with data in namespace and
// returns it.
func createConfigMap(namespace, name string, data map[string]string) *corev1.ConfigMap {
	GinkgoHelper()

	configMap := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace}, Data: data}
	Expect(k8sClient.Create(ctx, configMap)).To(Succeed())

	return configMap
}

// keystoreSettings returns settings that load the key token of the Secret
// called keystore into the keystore.
func keystoreSettings() providersv1.ECKSettingsSpec {
	entry := providersv1.SecureSettingEntry{Key: "token", Path: "xpack.notification.slack.account.ops.secure_url"}

	return providersv1.ECKSettingsSpec{SecureSettings: []providersv1.SecureSettingsSource{{
		SecretName: "keystore",
		Entries:    []providersv1.SecureSettingEntry{entry},
	}}}
}

// createKeystore creates the Secret that keystoreSettings name in namespace
// and returns it.
func createKeystore(namespace string) *corev1.Secret {
	GinkgoHelper()

	return createSecret(namespace, "keystore", map[string][]byte{"token": []byte("https://hooks.example")})
}

// expectNoElasticsearch asserts that server has no ECK resource now.
func expectNoElasticsearch(server *v1.SearchServer) {
	GinkgoHelper()

	err := k8sClient.Get(ctx, client.ObjectKeyFromObject(server), &esv1.Elasticsearch{})
	Expect(apierrors.IsNotFound(err)).To(BeTrue(), "the server has an ECK resource")
}

var _ = Describe("SearchServer settings references", func() {
	It(
		"is not Ready while a keystore Secret of the settings is missing in its namespace, and only that server",
		func() {
			settings := newSettings(keystoreSettings())
			class := classOf(settings.Name)

			complete := newServer(newNamespace(), "search", class.Name)
			createKeystore(complete.Namespace)
			createServer(complete)
			missing := serverInNewNamespace(class.Name, func(*v1.SearchServerSpec) {})

			ready := expectConditionReason(missing, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonMissingSecret)
			Expect(ready.Message).To(Equal(
				`ECKSettings "` + settings.Name + `": Secret ` + missing.Namespace + `/keystore not found`,
			))
			// Each reconcile of the server fails the check, so none applied it.
			expectNoElasticsearch(missing)

			fetchElasticsearch(complete, func(g Gomega, es *esv1.Elasticsearch) {
				g.Expect(es.Spec.SecureSettings).To(ContainElement(HaveField("SecretName", "keystore")))
			})
		},
	)

	It("turns Ready once the Secret appears, without a timer", func() {
		server, settings := serverOnSettings(keystoreSettings())
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonMissingSecret)

		By("reconciling once with an hour between retries, and asking for no retry")
		hourly := &Reconciler{
			Client:          cachedClient,
			APIReader:       reconciler.APIReader,
			Scheme:          reconciler.Scheme,
			EventRecorder:   reconciler.EventRecorder,
			Metrics:         reconciler.Metrics,
			GracePeriods:    suiteGracePeriods,
			EndpointFor:     reconciler.EndpointFor,
			RetryInterval:   time.Hour,
			componentClient: reconciler.componentClient,
			restMapper:      reconciler.restMapper,
			eckInstalled:    reconciler.eckInstalled,
		}
		// A status conflict with the running reconciler asks for a retry
		// after a second, so the reconcile runs until it settles.
		Eventually(func(g Gomega) {
			result, err := hourly.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(server)})
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(result.RequeueAfter).To(BeZero())
		}, timeout, interval).Should(Succeed())
		ready := conditionOf(server, v1.ConditionReady)
		Expect(ready.Reason).To(Equal(v1.ReasonMissingSecret), ready.Message)
		Expect(ready.Message).To(ContainSubstring(`ECKSettings "` + settings.Name + `"`))

		By("creating the Secret")
		createKeystore(server.Namespace)

		fetchElasticsearch(server, anyElasticsearch)
		makeHealthy(server)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, v1.ReasonHealthy)
	})

	It("starts with an optional extraEnvFrom Secret that is missing", func() {
		optional := corev1.EnvFromSource{SecretRef: &corev1.SecretEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{Name: "maybe"},
			Optional:             new(true),
		}}
		server, _ := serverOnSettings(providersv1.ECKSettingsSpec{ExtraEnvFrom: []corev1.EnvFromSource{optional}})

		nodeTemplate(server, func(g Gomega, template *corev1.PodTemplateSpec) {
			g.Expect(template.Spec.Containers).NotTo(BeEmpty())
			g.Expect(template.Spec.Containers[0].EnvFrom).To(ContainElement(optional))
		})
	})

	It("is not Ready while a ConfigMap of extraEnv is missing", func() {
		server, settings := serverOnSettings(providersv1.ECKSettingsSpec{ExtraEnv: []corev1.EnvVar{{
			Name: "LOG_LEVEL",
			ValueFrom: &corev1.EnvVarSource{ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: "logging"},
				Key:                  "level",
			}},
		}}})
		prefix := `ECKSettings "` + settings.Name + `": ConfigMap ` + server.Namespace + "/logging"

		missing := expectConditionReason(server, v1.ConditionReady, metav1.ConditionFalse, v1.ReasonInvalidReference)
		Expect(missing.Message).To(Equal(prefix + " not found"))
		expectNoElasticsearch(server)

		By("creating the ConfigMap without the key")
		logging := createConfigMap(server.Namespace, "logging", map[string]string{"format": "json"})
		Eventually(func(g Gomega) {
			ready := meta.FindStatusCondition(latestServer(g, server).Status.Conditions, v1.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Reason).To(Equal(v1.ReasonInvalidReference))
			g.Expect(ready.Message).To(Equal(prefix + ` has no key "level"`))
		}, timeout, interval).Should(Succeed())
		expectNoElasticsearch(server)

		By("adding the key")
		logging.Data["level"] = "info"
		Expect(k8sClient.Update(ctx, logging)).To(Succeed())

		nodeTemplate(server, func(g Gomega, template *corev1.PodTemplateSpec) {
			g.Expect(template.Spec.Containers).NotTo(BeEmpty())
			g.Expect(template.Spec.Containers[0].Env).To(ContainElement(HaveField("Name", "LOG_LEVEL")))
		})
	})

	// A suspended server is deleted and its pods do not run, so a Secret of
	// the settings that goes away during the suspension does not flap Ready.
	It("stays Suspended when a settings Secret disappears during suspension", func() {
		settings := newSettings(keystoreSettings())
		server := newServer(newNamespace(), "search", classOf(settings.Name).Name)
		server.Spec.Suspend = true
		keystore := createKeystore(server.Namespace)
		createServer(server)
		expectConditionReason(server, v1.ConditionReady, metav1.ConditionTrue, string(component.Suspended))

		Expect(k8sClient.Delete(ctx, keystore)).To(Succeed())

		By("waiting for a reconcile that reads the deleted Secret")
		// The Secret is read live, so each reconcile after the delete reads
		// it as gone.
		updateServer(server, func(s *v1.SearchServer) { s.Spec.Instances = new(int32(1)) })
		expectObservedGeneration(server)

		ready := conditionOf(server, v1.ConditionReady)
		Expect(ready).NotTo(BeNil())
		Expect(ready.Status).To(Equal(metav1.ConditionTrue))
		Expect(ready.Reason).To(Equal(string(component.Suspended)))
	})
})
