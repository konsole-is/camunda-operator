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

package searchconfig

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestSearchConfigValidate(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	credentialsSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-credentials", Namespace: "camunda"},
		Data:       map[string][]byte{"username": []byte("u"), "password": []byte("p")},
	}
	partialSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-credentials", Namespace: "camunda"},
		Data:       map[string][]byte{"username": []byte("u")},
	}
	caSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-ca", Namespace: "camunda"},
		Data:       map[string][]byte{"ca.crt": []byte("pem")},
	}
	caSecretNoKey := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-ca", Namespace: "camunda"},
		Data:       map[string][]byte{"tls.crt": []byte("pem")},
	}

	plain := v1.SearchConfigSpec{
		Engine:   v1.SearchEngineElasticsearch,
		Endpoint: "https://es:9200",
		CredentialsSecretRef: v1.LocalCredentialsSecretRef{
			Name:        "es-credentials",
			UsernameKey: "username", PasswordKey: "password",
		},
	}
	withCA := *plain.DeepCopy()
	withCA.CASecretRef = &v1.LocalSecretKeyRef{Name: "es-ca", Key: "ca.crt"}

	tests := []struct {
		name        string
		spec        v1.SearchConfigSpec
		objects     []client.Object
		wantStatus  metav1.ConditionStatus
		wantReason  string
		wantMessage string
	}{
		{
			name:        "a complete credentials Secret is healthy",
			spec:        plain,
			objects:     []client.Object{credentialsSecret},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  v1.ReasonHealthy,
			wantMessage: "All checks passed",
		},
		{
			name:        "a missing credentials Secret reports MissingSecret",
			spec:        plain,
			wantStatus:  metav1.ConditionFalse,
			wantReason:  v1.ReasonMissingSecret,
			wantMessage: `Secret camunda/es-credentials not found`,
		},
		{
			name:        "a credentials Secret without a key names the key",
			spec:        plain,
			objects:     []client.Object{partialSecret},
			wantStatus:  metav1.ConditionFalse,
			wantReason:  v1.ReasonMissingSecret,
			wantMessage: `Secret camunda/es-credentials is missing key "password"`,
		},
		{
			name:        "credentials and CA Secrets are healthy",
			spec:        withCA,
			objects:     []client.Object{credentialsSecret, caSecret},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  v1.ReasonHealthy,
			wantMessage: "All checks passed",
		},
		{
			name:        "a missing CA Secret reports MissingSecret",
			spec:        withCA,
			objects:     []client.Object{credentialsSecret},
			wantStatus:  metav1.ConditionFalse,
			wantReason:  v1.ReasonMissingSecret,
			wantMessage: `Secret camunda/es-ca not found`,
		},
		{
			name:        "a CA Secret without the key names the key",
			spec:        withCA,
			objects:     []client.Object{credentialsSecret, caSecretNoKey},
			wantStatus:  metav1.ConditionFalse,
			wantReason:  v1.ReasonMissingSecret,
			wantMessage: `Secret camunda/es-ca is missing key "ca.crt"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tt.objects...).Build()
			r := &SearchConfigReconciler{Client: c, APIReader: c, Scheme: scheme}
			search := &v1.SearchConfig{
				ObjectMeta: metav1.ObjectMeta{Name: "storage", Namespace: "camunda", Generation: 3},
				Spec:       tt.spec,
			}

			cond, err := r.validate(context.Background(), search)
			require.NoError(t, err)

			assert.Equal(t, v1.ConditionReady, cond.Type)
			assert.Equal(t, tt.wantStatus, cond.Status)
			assert.Equal(t, tt.wantReason, cond.Reason)
			assert.Equal(t, tt.wantMessage, cond.Message)
			assert.Equal(t, search.Generation, cond.ObservedGeneration)
		})
	}
}
