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
	"context"
	"errors"
	"fmt"
	"time"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/snapshotrepository"
)

const (
	// elasticUsername is the superuser that ECK provisions. The operator
	// registers the snapshot repository as this user, because registering one
	// needs cluster:admin/repository, which the Camunda user does not hold.
	elasticUsername = "elastic"
	// elasticPasswordKey is the key of the password of that user in the
	// Secret that ECK publishes for it. ECK names the key after the user.
	elasticPasswordKey = "elastic"
	// registrationTimeout bounds one registration. Elasticsearch verifies a
	// repository on every registration, with every data node writing a test
	// blob, and an endpoint that does not answer holds the one worker for the
	// full HTTP timeout otherwise.
	registrationTimeout = 5 * time.Second
)

// registration is the record of a registration that converged. A replaced
// ECK resource is a new Elasticsearch that holds no repository, and the
// fingerprint does not see it.
type registration struct {
	fingerprint   string
	elasticsearch types.UID
}

// registerSnapshotRepository registers the snapshot repository of server in
// Elasticsearch and returns the SnapshotRepositoryReady condition of the
// result. A nil storage, a server with no bucket, returns a zero condition and
// clears status.snapshotRepository. A registration that converged records the
// repository name in status.snapshotRepository. A failed one leaves the
// record as it is: Elasticsearch still holds the repository of an earlier
// registration, and a consumer keeps a name it can use.
//
// A repository that converged is not registered again while the server, the
// bucket, and elasticsearch, the UID of the ECK resource, stay the same,
// because Elasticsearch makes every data node write a test blob per
// registration. The record is in memory, so a restart of the operator
// registers each repository once more.
func (r *Reconciler) registerSnapshotRepository(
	ctx context.Context,
	server *v1.SearchServer,
	storage *eck.SnapshotStorage,
	elasticsearch types.UID,
) metav1.Condition {
	if storage == nil || storage.Config == nil {
		r.forgetSnapshotRepository(server)
		server.Status.SnapshotRepository = ""

		return metav1.Condition{}
	}

	name := snapshotrepository.RepositoryName(server)
	config := snapshotrepository.RepositoryConfig(server, storage.Config)
	registered := repositoryCondition(
		server, metav1.ConditionTrue, v1.ReasonHealthy,
		fmt.Sprintf("snapshot repository %q is registered", name),
	)

	// The cache can hold the server from before the status write of the last
	// registration, so the conditions of this read do not tell whether it
	// converged.
	converged := registration{
		fingerprint:   snapshotrepository.Fingerprint(server, config),
		elasticsearch: elasticsearch,
	}
	key := client.ObjectKeyFromObject(server)
	if previous, ok := r.registeredRepositories.Load(key); ok && previous == converged {
		server.Status.SnapshotRepository = name
		return registered
	}

	admin, err := r.elasticsearchAdmin(ctx, server)
	var failure *conditions.PreCheckFailure
	if errors.As(err, &failure) {
		return repositoryCondition(server, metav1.ConditionFalse, failure.Reason, failure.Message)
	}
	if err != nil {
		return repositoryCondition(server, metav1.ConditionFalse, v1.ReasonConnectionFailed, err.Error())
	}

	registerCtx, cancel := context.WithTimeout(ctx, registrationTimeout)
	defer cancel()
	if err := admin.EnsureSnapshotRepository(registerCtx, name, config); err != nil {
		r.registeredRepositories.Delete(key)
		return repositoryCondition(
			server, metav1.ConditionFalse, v1.ReasonConnectionFailed,
			fmt.Sprintf("registering snapshot repository %q: %v", name, err),
		)
	}
	r.registeredRepositories.Store(key, converged)
	server.Status.SnapshotRepository = name

	return registered
}

// forgetSnapshotRepository drops the record of the last registration of
// server, so the next registerSnapshotRepository registers again.
func (r *Reconciler) forgetSnapshotRepository(server *v1.SearchServer) {
	r.registeredRepositories.Delete(client.ObjectKeyFromObject(server))
}

// repositoryCondition builds the SnapshotRepositoryReady condition of server.
func repositoryCondition(
	server *v1.SearchServer,
	status metav1.ConditionStatus,
	reason, message string,
) metav1.Condition {
	return metav1.Condition{
		Type:               v1.ConditionSnapshotRepositoryReady,
		Status:             status,
		Reason:             reason,
		Message:            message,
		ObservedGeneration: server.Generation,
	}
}

// elasticsearchAdmin builds a client for the Elasticsearch of server, as the
// elastic user that ECK provisions and verified against the CA that ECK
// publishes. Both Secrets appear only once ECK runs the server, so a missing
// one is a *conditions.PreCheckFailure.
func (r *Reconciler) elasticsearchAdmin(ctx context.Context, server *v1.SearchServer) (*esadmin.Client, error) {
	password, err := r.eckSecretValue(
		ctx,
		types.NamespacedName{Namespace: server.Namespace, Name: esv1.ElasticUserSecret(eck.ElasticsearchName(server))},
		elasticPasswordKey,
	)
	if err != nil {
		return nil, err
	}

	ca, err := r.eckSecretValue(
		ctx,
		types.NamespacedName{Namespace: server.Namespace, Name: eck.CACertSecretName(server)},
		eck.CACertKey,
	)
	if err != nil {
		return nil, err
	}

	endpoint := eck.HTTPEndpoint(server)
	if r.EndpointFor != nil {
		endpoint = r.EndpointFor(server)
	}

	admin, err := esadmin.New(endpoint, elasticUsername, string(password), ca)
	if err != nil {
		return nil, fmt.Errorf("building the Elasticsearch client of %q: %w", server.Name, err)
	}

	return admin, nil
}

// eckSecretValue reads the key dataKey of a Secret that ECK publishes, without
// the cache. A Secret or a key that is absent is a
// *conditions.PreCheckFailure.
func (r *Reconciler) eckSecretValue(
	ctx context.Context,
	key types.NamespacedName,
	dataKey string,
) ([]byte, error) {
	secret, msg, err := secretref.Get(ctx, r.APIReader, key, dataKey)
	if err != nil {
		return nil, fmt.Errorf("reading Secret %s: %w", key, err)
	}
	if msg != "" {
		return nil, &conditions.PreCheckFailure{Reason: v1.ReasonMissingSecret, Message: msg}
	}

	return secret.Data[dataKey], nil
}
