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
	"testing"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/esadmin/esadmintest"
	"github.com/konsole-is/camunda-operator/pkg/snapshotrepository"
)

// The cache can hand a reconcile a copy of the server from before the status
// write of the registration. That copy shows no SnapshotRepositoryReady
// condition, and a registration of it verifies the repository a second time.
func TestRegisterSnapshotRepositoryKeepsARegistrationThatTheReadDoesNotShowYet(t *testing.T) {
	t.Parallel()

	r, search := repositoryRig(t)
	server := repositoryServer("server-uid")
	storage := repositoryStorage()

	first := r.registerSnapshotRepository(t.Context(), server.DeepCopy(), storage, repositoryElasticsearch)
	require.Equal(t, metav1.ConditionTrue, first.Status, first.Message)

	stale := server.DeepCopy()
	second := r.registerSnapshotRepository(t.Context(), stale, storage, repositoryElasticsearch)

	assert.Equal(t, metav1.ConditionTrue, second.Status, second.Message)
	assert.Equal(t, snapshotrepository.RepositoryName(server), stale.Status.SnapshotRepository)
	assert.Equal(t, 1, search.RepositoryPuts(snapshotrepository.RepositoryName(server)))
}

// A server that was deleted and created again under the same name can sit on
// a new Elasticsearch, which holds no repository.
func TestRegisterSnapshotRepositoryRegistersARecreatedServer(t *testing.T) {
	t.Parallel()

	r, search := repositoryRig(t)
	storage := repositoryStorage()

	first := r.registerSnapshotRepository(t.Context(), repositoryServer("first-uid"), storage, repositoryElasticsearch)
	require.Equal(t, metav1.ConditionTrue, first.Status, first.Message)

	recreated := repositoryServer("second-uid")
	second := r.registerSnapshotRepository(t.Context(), recreated, storage, repositoryElasticsearch)

	assert.Equal(t, metav1.ConditionTrue, second.Status, second.Message)
	assert.Equal(t, 2, search.RepositoryPuts(snapshotrepository.RepositoryName(recreated)))
}

// A replaced ECK resource is a new Elasticsearch, which holds no repository,
// under a server and a bucket that stay the same.
func TestRegisterSnapshotRepositoryRegistersAReplacedElasticsearch(t *testing.T) {
	t.Parallel()

	r, search := repositoryRig(t)
	server := repositoryServer("server-uid")
	storage := repositoryStorage()

	first := r.registerSnapshotRepository(t.Context(), server.DeepCopy(), storage, "first-es-uid")
	require.Equal(t, metav1.ConditionTrue, first.Status, first.Message)

	second := r.registerSnapshotRepository(t.Context(), server.DeepCopy(), storage, "second-es-uid")

	assert.Equal(t, metav1.ConditionTrue, second.Status, second.Message)
	assert.Equal(t, 2, search.RepositoryPuts(snapshotrepository.RepositoryName(server)))
}

// A server whose pre-check failed is registered again once the pre-check
// passes, because nothing said what Elasticsearch held in between.
func TestRegisterSnapshotRepositoryRegistersAgainAfterTheRecordIsForgotten(t *testing.T) {
	t.Parallel()

	r, search := repositoryRig(t)
	server := repositoryServer("server-uid")
	storage := repositoryStorage()

	first := r.registerSnapshotRepository(t.Context(), server.DeepCopy(), storage, repositoryElasticsearch)
	require.Equal(t, metav1.ConditionTrue, first.Status, first.Message)

	r.forgetSnapshotRepository(server)
	second := r.registerSnapshotRepository(t.Context(), server.DeepCopy(), storage, repositoryElasticsearch)

	assert.Equal(t, metav1.ConditionTrue, second.Status, second.Message)
	assert.Equal(t, 2, search.RepositoryPuts(snapshotrepository.RepositoryName(server)))
}

// The record of a deleted server goes with it, so the records of the
// reconciler do not grow with every server that was ever deleted.
func TestReconcileForgetsTheRepositoryOfADeletedServer(t *testing.T) {
	t.Parallel()

	r, _ := repositoryRig(t)
	server := repositoryServer("server-uid")
	first := r.registerSnapshotRepository(t.Context(), server.DeepCopy(), repositoryStorage(), repositoryElasticsearch)
	require.Equal(t, metav1.ConditionTrue, first.Status, first.Message)

	s := runtime.NewScheme()
	require.NoError(t, v1.AddToScheme(s))
	r.Client = fake.NewClientBuilder().WithScheme(s).Build()
	key := client.ObjectKeyFromObject(server)

	_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)

	_, kept := r.registeredRepositories.Load(key)
	assert.False(t, kept)
}

// A server with no bucket reports no repository and publishes no name, also
// when it published one before.
func TestRegisterSnapshotRepositoryClearsTheRecordWithoutABucket(t *testing.T) {
	t.Parallel()

	r, search := repositoryRig(t)
	server := repositoryServer("server-uid")
	server.Status.SnapshotRepository = snapshotrepository.RepositoryName(server)

	condition := r.registerSnapshotRepository(t.Context(), server, nil, repositoryElasticsearch)

	assert.Equal(t, metav1.Condition{}, condition)
	assert.Empty(t, server.Status.SnapshotRepository)
	assert.Zero(t, search.RepositoryPuts(snapshotrepository.RepositoryName(server)))
}

// Without the Secrets that ECK publishes, the registration cannot run. The
// condition names the missing Secret, and the record of an earlier
// convergence stays, so a consumer keeps a name it can use.
func TestRegisterSnapshotRepositoryReportsAMissingECKSecret(t *testing.T) {
	t.Parallel()

	server := repositoryServer("server-uid")
	server.Status.SnapshotRepository = snapshotrepository.RepositoryName(server)
	s := runtime.NewScheme()
	require.NoError(t, scheme.AddToScheme(s))
	r := &Reconciler{APIReader: fake.NewClientBuilder().WithScheme(s).Build()}

	condition := r.registerSnapshotRepository(t.Context(), server, repositoryStorage(), repositoryElasticsearch)

	assert.Equal(t, v1.ConditionSnapshotRepositoryReady, condition.Type)
	assert.Equal(t, metav1.ConditionFalse, condition.Status)
	assert.Equal(t, v1.ReasonMissingSecret, condition.Reason)
	assert.Contains(t, condition.Message, esv1.ElasticUserSecret(server.Name))
	assert.Equal(t, snapshotrepository.RepositoryName(server), server.Status.SnapshotRepository)
}

// repositoryRig returns a reconciler that reaches a fake Elasticsearch with
// the Secrets that ECK publishes for the server of repositoryServer.
func repositoryRig(t *testing.T) (*Reconciler, *esadmintest.Server) {
	t.Helper()

	search := esadmintest.NewTLS()
	t.Cleanup(search.Close)

	s := runtime.NewScheme()
	require.NoError(t, scheme.AddToScheme(s))

	server := repositoryServer("")
	password := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: esv1.ElasticUserSecret(server.Name), Namespace: server.Namespace},
		Data:       map[string][]byte{elasticPasswordKey: []byte("secret")},
	}
	ca := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: eck.CACertSecretName(server), Namespace: server.Namespace},
		Data:       map[string][]byte{eck.CACertKey: search.CertificatePEM()},
	}

	r := &Reconciler{
		APIReader:   fake.NewClientBuilder().WithScheme(s).WithObjects(password, ca).Build(),
		EndpointFor: func(*v1.SearchServer) string { return search.URL() },
	}

	return r, search
}

// repositoryElasticsearch is the UID of the ECK resource of the servers of
// repositoryServer.
const repositoryElasticsearch types.UID = "es-uid"

func repositoryServer(uid types.UID) *v1.SearchServer {
	return &v1.SearchServer{ObjectMeta: metav1.ObjectMeta{Name: "search", Namespace: "ns", UID: uid}}
}

func repositoryStorage() *eck.SnapshotStorage {
	return &eck.SnapshotStorage{Config: &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket", Namespace: "ns"},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3: &v1.S3Storage{
				BucketName: "camunda-backups",
				Region:     "eu-west-1",
				Auth:       v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity},
			},
		},
	}}
}
