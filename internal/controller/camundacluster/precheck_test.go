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

package camundacluster

import (
	"context"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
)

// The hash inputs of a cluster roll its pods when they change. The storage
// adds the generation of each contract of its chain and a digest of the
// Secrets that the pods read, and nothing else: one entry more or one fewer
// rolls every cluster on that storage.
func TestPreCheckHashInputsOfTheStorage(t *testing.T) {
	const namespace = "apps"

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	secret := func(name string, data map[string][]byte) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}, Data: data}
	}
	credentials := func(name string) v1.LocalCredentialsSecretRef {
		return v1.LocalCredentialsSecretRef{Name: name, UsernameKey: "username", PasswordKey: "password"}
	}
	user := map[string][]byte{"username": []byte("camunda"), "password": []byte("s3cret")}

	// hashed names the objects whose generation the hash takes, and the
	// Secrets whose keys it digests.
	type hashed struct {
		objects []client.Object
		secrets []*corev1.Secret
	}

	cases := map[string]struct {
		storageRef string
		objects    []client.Object
		want       func(objects []client.Object) hashed
	}{
		"elasticsearch": {
			storageRef: "orders-search",
			objects: []client.Object{
				&v1.SecondaryStorageConfig{
					ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-search", Generation: 3},
					Spec: v1.SecondaryStorageConfigSpec{
						Type: v1.SecondaryStorageTypeElasticsearch,
						Elasticsearch: &v1.ElasticsearchStorage{
							Endpoint:             "https://orders-es-http.apps.svc:9200",
							CredentialsSecretRef: credentials("orders-es-user"),
						},
					},
				},
				secret("orders-es-user", user),
			},
			want: func(objects []client.Object) hashed {
				return hashed{
					objects: []client.Object{objects[0]},
					secrets: []*corev1.Secret{objects[1].(*corev1.Secret)},
				}
			},
		},
		"relational database": {
			storageRef: "orders-storage",
			objects: []client.Object{
				&v1.SecondaryStorageConfig{
					ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-storage", Generation: 2},
					Spec: v1.SecondaryStorageConfigSpec{
						Type:  v1.SecondaryStorageTypeRDBMS,
						RDBMS: &v1.RDBMSStorage{DatabaseConfigRef: "orders-db"},
					},
				},
				&v1.DatabaseConfig{
					ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-db", Generation: 4},
					Spec: v1.DatabaseConfigSpec{
						ServerRef:                  "orders-pg",
						DatabaseName:               "camunda",
						CredentialsSecretRef:       credentials("orders-db-user"),
						BackupCredentialsSecretRef: new(credentials("orders-db-backup")),
					},
				},
				&v1.DatabaseServerConfig{
					ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders-pg", Generation: 5},
					Spec: v1.DatabaseServerConfigSpec{
						Engine:                    v1.DatabaseEnginePostgres,
						Host:                      "orders-pg-rw.apps.svc",
						Port:                      5432,
						AdminCredentialsSecretRef: credentials("orders-pg-admin"),
					},
				},
				secret("orders-db-user", user),
				secret("orders-db-backup", user),
			},
			want: func(objects []client.Object) hashed {
				return hashed{
					objects: objects[:3],
					secrets: []*corev1.Secret{objects[3].(*corev1.Secret)},
				}
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			platform := &v1.CamundaPlatformConfig{ObjectMeta: metav1.ObjectMeta{Name: "platform", Generation: 7}}
			cluster := &v1.CamundaCluster{
				ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "orders", UID: "orders-uid"},
				Spec: v1.CamundaClusterSpec{
					Version:           "8.9.4",
					PlatformConfigRef: platform.Name,
					StorageRef:        tc.storageRef,
				},
			}
			objects := append([]client.Object{platform, cluster}, tc.objects...)
			c := storageClaimPodClient(t, scheme, objects...)
			r := &CamundaClusterReconciler{
				Client:         c,
				APIReader:      c,
				Scheme:         scheme,
				EventRecorder:  events.NewFakeRecorder(10),
				ClaimNamespace: "camunda-system",
			}

			in, _, err := r.preCheck(context.Background(), cluster)

			require.NoError(t, err)
			expected := tc.want(tc.objects)
			want := []string{hashInput(t, c, platform)}
			for _, obj := range expected.objects {
				want = append(want, hashInput(t, c, obj))
			}
			for _, s := range expected.secrets {
				want = append(want, "Secret/"+namespace+"/"+s.Name+"="+secretref.DataDigest(s, "username", "password"))
			}
			slices.Sort(want)
			assert.Equal(t, want, in.HashInputs)
		})
	}
}

// hashInput returns the hash input of obj, "<Kind>/<namespace>/<name>=<generation>"
// or "<Kind>/<name>=<generation>" for a cluster-scoped object, with the
// generation that the client holds for it.
func hashInput(t *testing.T, c client.Client, obj client.Object) string {
	t.Helper()

	read := obj.DeepCopyObject().(client.Object)
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(obj), read))
	gvks, _, err := c.Scheme().ObjectKinds(read)
	require.NoError(t, err)

	path := obj.GetName()
	if obj.GetNamespace() != "" {
		path = obj.GetNamespace() + "/" + path
	}

	return gvks[0].Kind + "/" + path + "=" + strconv.FormatInt(read.GetGeneration(), 10)
}
