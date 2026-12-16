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
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
	"github.com/konsole-is/camunda-operator/pkg/esadmin/esadmintest"
)

// probeAnswers is a Probe that reports version, or fails with err when err is
// set. It counts its calls.
type probeAnswers struct {
	version string
	err     error
	calls   int
}

func (p *probeAnswers) probe(context.Context, *v1.SearchConfig, *esadmin.Client) (string, error) {
	p.calls++
	return p.version, p.err
}

func TestSearchConfigValidate(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	tlsServer := esadmintest.NewTLS()
	t.Cleanup(tlsServer.Close)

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
		Data:       map[string][]byte{"ca.crt": tlsServer.CertificatePEM()},
	}
	caSecretNoKey := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-ca", Namespace: "camunda"},
		Data:       map[string][]byte{"tls.crt": tlsServer.CertificatePEM()},
	}
	caSecretNoCertificate := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-ca", Namespace: "camunda"},
		Data:       map[string][]byte{"ca.crt": []byte("pem")},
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
	// The API server refuses this engine, and a fake client does not.
	unknownEngine := *plain.DeepCopy()
	unknownEngine.Engine = "other"

	tests := []struct {
		name        string
		spec        v1.SearchConfigSpec
		objects     []client.Object
		probeErr    error
		wantStatus  metav1.ConditionStatus
		wantReason  string
		wantMessage string
		wantNext    time.Duration
		wantVersion string
	}{
		{
			name:        "a reachable server is healthy and reports its version",
			spec:        plain,
			objects:     []client.Object{credentialsSecret},
			wantStatus:  metav1.ConditionTrue,
			wantReason:  v1.ReasonHealthy,
			wantMessage: "Reached the server. It runs Elasticsearch 9.4.10",
			wantNext:    probeInterval,
			wantVersion: "9.4.10",
		},
		{
			name:        "a server that does not answer reports ConnectionFailed",
			spec:        plain,
			objects:     []client.Object{credentialsSecret},
			probeErr:    errors.New("connection refused"),
			wantStatus:  metav1.ConditionFalse,
			wantReason:  v1.ReasonConnectionFailed,
			wantMessage: "Connecting to https://es:9200: connection refused",
			wantNext:    connectionRetryInterval,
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
			wantMessage: "Reached the server. It runs Elasticsearch 9.4.10",
			wantNext:    probeInterval,
			wantVersion: "9.4.10",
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
		{
			name:        "an unknown engine reports InvalidReference",
			spec:        unknownEngine,
			objects:     []client.Object{credentialsSecret},
			wantStatus:  metav1.ConditionFalse,
			wantReason:  v1.ReasonInvalidReference,
			wantMessage: `SearchConfig camunda/storage names the unknown search engine "other"`,
		},
		{
			name:       "a CA Secret without a certificate reports InvalidReference",
			spec:       withCA,
			objects:    []client.Object{credentialsSecret, caSecretNoCertificate},
			wantStatus: metav1.ConditionFalse,
			wantReason: v1.ReasonInvalidReference,
			wantMessage: `Secret camunda/es-ca key "ca.crt" of SearchConfig camunda/storage is not a usable ` +
				`CA bundle: the CA bundle holds no PEM certificate`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tt.objects...).Build()
			answers := &probeAnswers{version: "9.4.10", err: tt.probeErr}
			r := &SearchConfigReconciler{Client: c, APIReader: c, Scheme: scheme, Probe: answers.probe}
			search := &v1.SearchConfig{
				ObjectMeta: metav1.ObjectMeta{Name: "storage", Namespace: "camunda", Generation: 3},
				Spec:       tt.spec,
			}

			cond, next, err := r.validate(context.Background(), search)
			require.NoError(t, err)

			assert.Equal(t, v1.ConditionReady, cond.Type)
			assert.Equal(t, tt.wantStatus, cond.Status)
			assert.Equal(t, tt.wantReason, cond.Reason)
			assert.Equal(t, tt.wantMessage, cond.Message)
			assert.Equal(t, search.Generation, cond.ObservedGeneration)
			assert.Equal(t, tt.wantNext, next)
			assert.Equal(t, tt.wantVersion, search.Status.ServerVersion)
			assert.Equal(t, tt.wantVersion != "", search.ProbedForCurrentSpec())
		})
	}
}

// probedSearchConfig returns a contract whose status records a probe of its
// endpoint that reported 9.2.8.
func probedSearchConfig() *v1.SearchConfig {
	at := metav1.NewTime(time.Now().Add(-time.Hour))

	return &v1.SearchConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "storage", Namespace: "camunda", Generation: 3},
		Spec: v1.SearchConfigSpec{
			Engine:   v1.SearchEngineElasticsearch,
			Endpoint: "https://es:9200",
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        "es-credentials",
				UsernameKey: "username", PasswordKey: "password",
			},
		},
		Status: v1.SearchConfigStatus{
			ServerVersion:  "9.2.8",
			ProbedAt:       &at,
			ProbedEndpoint: "https://es:9200",
		},
	}
}

func TestSearchConfigValidateKeepsTheRecordWhenAProbeFails(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-credentials", Namespace: "camunda"},
		Data:       map[string][]byte{"username": []byte("u"), "password": []byte("p")},
	}).Build()
	answers := &probeAnswers{err: errors.New("connection refused")}
	r := &SearchConfigReconciler{Client: c, APIReader: c, Scheme: scheme, Probe: answers.probe}
	search := probedSearchConfig()
	probedAt := search.Status.ProbedAt.DeepCopy()

	cond, _, err := r.validate(context.Background(), search)
	require.NoError(t, err)

	assert.Equal(t, v1.ReasonConnectionFailed, cond.Reason)
	assert.Equal(t, "9.2.8", search.Status.ServerVersion)
	assert.True(t, search.Status.ProbedAt.Equal(probedAt))
	assert.True(t, search.ProbedForCurrentSpec(), "the record still describes the server of the spec")
}

func TestSearchConfigValidateClearsTheRecordOfAnotherEndpoint(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-credentials", Namespace: "camunda"},
		Data:       map[string][]byte{"username": []byte("u"), "password": []byte("p")},
	}).Build()

	t.Run("and records the new server when it answers", func(t *testing.T) {
		answers := &probeAnswers{version: "9.4.10"}
		r := &SearchConfigReconciler{Client: c, APIReader: c, Scheme: scheme, Probe: answers.probe}
		search := probedSearchConfig()
		search.Spec.Endpoint = "https://es-new:9200"

		_, _, err := r.validate(context.Background(), search)
		require.NoError(t, err)

		assert.Equal(t, 1, answers.calls)
		assert.Equal(t, "9.4.10", search.Status.ServerVersion)
		assert.Equal(t, "https://es-new:9200", search.Status.ProbedEndpoint)
		assert.True(t, search.ProbedForCurrentSpec())
	})

	t.Run("and keeps no record when the new server does not answer", func(t *testing.T) {
		answers := &probeAnswers{err: errors.New("connection refused")}
		r := &SearchConfigReconciler{Client: c, APIReader: c, Scheme: scheme, Probe: answers.probe}
		search := probedSearchConfig()
		search.Spec.Endpoint = "https://es-new:9200"

		_, _, err := r.validate(context.Background(), search)
		require.NoError(t, err)

		assert.Empty(t, search.Status.ServerVersion)
		assert.Nil(t, search.Status.ProbedAt)
		assert.Empty(t, search.Status.ProbedEndpoint)
		assert.False(t, search.ProbedForCurrentSpec())
	})
}

// repositoryAnswers is a RepositoryProbe that reports registered, or fails
// with err when err is set. It counts its calls.
type repositoryAnswers struct {
	registered bool
	err        error
	calls      int
}

func (a *repositoryAnswers) probe(context.Context, *v1.SearchConfig, *esadmin.Client) (bool, error) {
	a.calls++
	return a.registered, a.err
}

func TestSearchConfigValidateSnapshotRepository(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	credentialsSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "es-credentials", Namespace: "camunda"},
		Data:       map[string][]byte{"username": []byte("u"), "password": []byte("p")},
	}
	withRepository := v1.SearchConfigSpec{
		Engine:   v1.SearchEngineElasticsearch,
		Endpoint: "https://es:9200",
		CredentialsSecretRef: v1.LocalCredentialsSecretRef{
			Name:        "es-credentials",
			UsernameKey: "username", PasswordKey: "password",
		},
		SnapshotRepository: "camunda-backups",
	}
	withoutRepository := *withRepository.DeepCopy()
	withoutRepository.SnapshotRepository = ""
	unknownEngine := *withRepository.DeepCopy()
	unknownEngine.Engine = "other"

	tests := []struct {
		name          string
		spec          v1.SearchConfigSpec
		objects       []client.Object
		stale         *metav1.Condition
		probeErr      error
		registered    bool
		repositoryErr error
		wantCalls     int
		wantAbsent    bool
		wantStatus    metav1.ConditionStatus
		wantReason    string
		wantMessage   string
		wantNext      time.Duration
		wantReady     string
	}{
		{
			name:        "a registered repository is Registered",
			spec:        withRepository,
			objects:     []client.Object{credentialsSecret},
			registered:  true,
			wantCalls:   1,
			wantStatus:  metav1.ConditionTrue,
			wantReason:  v1.ReasonSnapshotRepositoryRegistered,
			wantMessage: "Snapshot repository camunda-backups is registered in Elasticsearch",
			wantNext:    probeInterval,
			wantReady:   v1.ReasonHealthy,
		},
		{
			name:       "a repository that is not registered is Missing and asked again soon",
			spec:       withRepository,
			objects:    []client.Object{credentialsSecret},
			wantCalls:  1,
			wantStatus: metav1.ConditionFalse,
			wantReason: v1.ReasonSnapshotRepositoryMissing,
			wantMessage: "Elasticsearch has no snapshot repository camunda-backups. " +
				"Register it, or correct spec.snapshotRepository",
			wantNext:  connectionRetryInterval,
			wantReady: v1.ReasonHealthy,
		},
		{
			name:       "a server that does not answer is NotProbed, never Missing",
			spec:       withRepository,
			objects:    []client.Object{credentialsSecret},
			probeErr:   errors.New("connection refused"),
			wantStatus: metav1.ConditionUnknown,
			wantReason: v1.ReasonSnapshotRepositoryNotProbed,
			wantMessage: "The operator did not reach the server, " +
				"so it did not check snapshot repository camunda-backups",
			wantNext:  connectionRetryInterval,
			wantReady: v1.ReasonConnectionFailed,
		},
		{
			name:          "a failed repository read is NotProbed and asked again soon",
			spec:          withRepository,
			objects:       []client.Object{credentialsSecret},
			repositoryErr: errors.New("403 Forbidden"),
			wantCalls:     1,
			wantStatus:    metav1.ConditionUnknown,
			wantReason:    v1.ReasonSnapshotRepositoryNotProbed,
			wantMessage:   "Checking snapshot repository camunda-backups: 403 Forbidden",
			wantNext:      connectionRetryInterval,
			wantReady:     v1.ReasonHealthy,
		},
		{
			name:       "a missing credentials Secret is NotProbed",
			spec:       withRepository,
			wantStatus: metav1.ConditionUnknown,
			wantReason: v1.ReasonSnapshotRepositoryNotProbed,
			wantMessage: "The operator did not reach the server, " +
				"so it did not check snapshot repository camunda-backups",
			wantReady: v1.ReasonMissingSecret,
		},
		{
			name:       "an unknown engine is NotProbed",
			spec:       unknownEngine,
			objects:    []client.Object{credentialsSecret},
			wantStatus: metav1.ConditionUnknown,
			wantReason: v1.ReasonSnapshotRepositoryNotProbed,
			wantMessage: "The operator did not reach the server, " +
				"so it did not check snapshot repository camunda-backups",
			wantReady: v1.ReasonInvalidReference,
		},
		{
			name:    "no repository in the spec removes a stale condition",
			spec:    withoutRepository,
			objects: []client.Object{credentialsSecret},
			stale: &metav1.Condition{
				Type:               v1.ConditionSnapshotRepositoryReady,
				Status:             metav1.ConditionTrue,
				Reason:             v1.ReasonSnapshotRepositoryRegistered,
				Message:            "Snapshot repository old is registered in Elasticsearch",
				ObservedGeneration: 2,
			},
			registered: true,
			wantAbsent: true,
			wantNext:   probeInterval,
			wantReady:  v1.ReasonHealthy,
		},
		{
			name:     "no repository in the spec removes a stale condition when the server does not answer",
			spec:     withoutRepository,
			objects:  []client.Object{credentialsSecret},
			probeErr: errors.New("connection refused"),
			stale: &metav1.Condition{
				Type:   v1.ConditionSnapshotRepositoryReady,
				Status: metav1.ConditionTrue,
				Reason: v1.ReasonSnapshotRepositoryRegistered,
			},
			wantAbsent: true,
			wantNext:   connectionRetryInterval,
			wantReady:  v1.ReasonConnectionFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tt.objects...).Build()
			versions := &probeAnswers{version: "9.4.10", err: tt.probeErr}
			repositories := &repositoryAnswers{registered: tt.registered, err: tt.repositoryErr}
			r := &SearchConfigReconciler{
				Client:          c,
				APIReader:       c,
				Scheme:          scheme,
				Probe:           versions.probe,
				RepositoryProbe: repositories.probe,
			}
			search := &v1.SearchConfig{
				ObjectMeta: metav1.ObjectMeta{Name: "storage", Namespace: "camunda", Generation: 3},
				Spec:       tt.spec,
			}
			if tt.stale != nil {
				search.Status.Conditions = []metav1.Condition{*tt.stale}
			}

			ready, next, err := r.validate(context.Background(), search)
			require.NoError(t, err)

			assert.Equal(t, tt.wantReady, ready.Reason)
			assert.Equal(t, tt.wantNext, next)
			assert.Equal(t, tt.wantCalls, repositories.calls)
			repo := meta.FindStatusCondition(search.Status.Conditions, v1.ConditionSnapshotRepositoryReady)
			if tt.wantAbsent {
				assert.Nil(t, repo)
				return
			}
			require.NotNil(t, repo)
			assert.Equal(t, tt.wantStatus, repo.Status)
			assert.Equal(t, tt.wantReason, repo.Reason)
			assert.Equal(t, tt.wantMessage, repo.Message)
			assert.Equal(t, int64(3), repo.ObservedGeneration)
		})
	}
}
