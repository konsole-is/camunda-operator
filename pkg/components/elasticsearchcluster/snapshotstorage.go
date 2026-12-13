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

package elasticsearchcluster

import (
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/secret"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

// keystoreSecretSuffix appended to the CR name yields the name of the Secret
// that holds the bucket credentials of the node keystore.
const keystoreSecretSuffix = "-es-snapshot-keystore"

// KeystoreComponent builds the keystore component: the Secret whose entries
// ECK loads into the keystore of every node, holding the client settings of
// the snapshot bucket that Elasticsearch accepts nowhere else. Elasticsearch
// reads the credentials of a repository from the keystore alone, never from
// the settings of the repository. The component is gated on the bucket
// needing entries at all; when it needs none the Secret is deleted.
func KeystoreComponent(
	cluster *providersv1.ElasticsearchCluster,
	storage *eck.SnapshotStorage,
) (*component.Component, error) {
	keystoreSecret, err := secret.NewBuilder(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      KeystoreSecretName(cluster),
			Namespace: cluster.Namespace,
			Labels:    managedLabels(cluster),
		},
		Type: corev1.SecretTypeOpaque,
		Data: storage.KeystoreEntries(),
	}).Build()
	if err != nil {
		return nil, err
	}

	return component.NewComponentBuilder().
		WithName("keystore").
		WithConditionType(providersv1.ConditionKeystoreReady).
		WithResource(
			keystoreSecret, component.GatedBy(feature.NewBooleanGate(storage.Keystore())), component.DeleteOnlyIfOwned(),
		).
		Build()
}

// KeystoreSecretName returns the name of the Secret that carries the bucket
// credentials into the keystore of every node.
func KeystoreSecretName(cluster *providersv1.ElasticsearchCluster) string {
	return cluster.Name + keystoreSecretSuffix
}
