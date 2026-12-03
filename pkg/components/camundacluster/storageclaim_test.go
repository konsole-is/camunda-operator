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
	"path/filepath"
	"strings"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/testing/golden"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/clusterstorage"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

func TestStorageClaimSchemaIsValid(t *testing.T) {
	require.NoError(t, StorageClaimSchema().Validate())
	assert.Equal(t, "camunda-storage-", StorageClaimSchema().Prefix)
}

// A restore of the database layer names the claim Lease without cluster code.
// Its pod carries that name, and a cluster finds the pod by it.
func TestStorageClaimSchemaNamesTheLeaseOfClusterStorage(t *testing.T) {
	assert.Equal(t, clusterstorage.ClaimLeasePrefix, StorageClaimSchema().Prefix)

	for _, key := range []string{
		"rdbms|pg.ns.svc:5432/camunda",
		"elasticsearch|https://es.ns.svc:9200",
		"",
	} {
		assert.Equal(t, clusterstorage.ClaimLeaseName(key), StorageClaimSchema().LeaseName(key), key)
	}
}

func TestStorageClaimLeaseLabelsSelectOneCluster(t *testing.T) {
	set := StorageClaimLeaseLabels("orders")

	assert.Equal(t, labels.OwnerName("orders"), set[labels.ClusterKey])
	assert.Equal(t, StorageClaimComponent, set[labels.ComponentKey])
	assert.Equal(t, labels.ManagedBy, set[labels.ManagedByKey])
}

// TestOtherPodsOnClaim covers OtherPodsOnClaim against a fake client: every
// pod that carries the storage claim and another cluster UID counts, whatever
// its namespace, the importer of an Optimize attached to such a cluster among
// them.
func TestOtherPodsOnClaim(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))

	const claim = "camunda-storage-0123456789abcdef0123456789abcdef01234567"
	self := &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "team-a", Name: "holder", UID: "uid-1"},
	}
	pod := func(namespace, name string, podLabels map[string]string) *corev1.Pod {
		return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, Labels: podLabels}}
	}
	replicaSet := func(namespace, name string, podLabels map[string]string, replicas int32) *appsv1.ReplicaSet {
		return &appsv1.ReplicaSet{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, Labels: podLabels},
			Spec:       appsv1.ReplicaSetSpec{Replicas: &replicas},
		}
	}
	deployment := func(namespace, name string, podLabels map[string]string, replicas int32) *appsv1.Deployment {
		return &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      name,
				Namespace: namespace,
				Labels:    labels.Managed(labels.Cluster(podLabels[labels.ClusterKey]), ComponentGateway),
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: &replicas,
				Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Labels: podLabels}},
			},
		}
	}
	statefulSet := func(namespace, name string, podLabels map[string]string, replicas int32) *appsv1.StatefulSet {
		return &appsv1.StatefulSet{
			ObjectMeta: metav1.ObjectMeta{
				Name:      name,
				Namespace: namespace,
				Labels:    labels.Managed(labels.Cluster(podLabels[labels.ClusterKey]), ComponentZeebe),
			},
			Spec: appsv1.StatefulSetSpec{
				Replicas: &replicas,
				Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Labels: podLabels}},
			},
		}
	}

	// A pg_restore Job carries the claim on its template and no cluster UID.
	restorePod := map[string]string{labels.StorageClaimKey: labels.OwnerName(claim)}
	job := func(podLabels map[string]string, suspend bool, finished ...batchv1.JobConditionType) *batchv1.Job {
		j := &batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "restore-pg-restore",
				Namespace: "team-a",
				Labels:    labels.Managed(labels.LogicalRestoreRDBMS("restore"), "pg-restore"),
			},
			Spec: batchv1.JobSpec{
				Suspend:  &suspend,
				Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Labels: podLabels}},
			},
		}
		for _, condition := range finished {
			j.Status.Conditions = append(j.Status.Conditions, batchv1.JobCondition{
				Type: condition, Status: corev1.ConditionTrue,
			})
		}
		return j
	}

	cases := map[string]struct {
		objects []client.Object
		pods    []string
	}{
		"no pods": {},
		"pods of this cluster": {
			objects: []client.Object{
				pod("team-a", "holder-zeebe-0", StoragePodLabels("holder", "uid-1", claim)),
			},
		},
		"pods of a previous holder on the claim, sorted": {
			objects: []client.Object{
				pod("team-a", "old-zeebe-1", StoragePodLabels("old", "uid-old", claim)),
				pod("team-a", "old-zeebe-0", StoragePodLabels("old", "uid-old", claim)),
			},
			pods: []string{"team-a/old-zeebe-0", "team-a/old-zeebe-1"},
		},
		"the Optimize importer pod of a previous holder": {
			objects: []client.Object{
				pod("team-a", "old-optimize-importer-0", labels.Merge(
					StoragePodLabels("old", "uid-old", claim),
					map[string]string{labels.ComponentKey: "importer"},
				)),
			},
			pods: []string{"team-a/old-optimize-importer-0"},
		},
		"pods of a same-named earlier cluster": {
			objects: []client.Object{
				pod("team-a", "holder-zeebe-0", StoragePodLabels("holder", "uid-0", claim)),
			},
			pods: []string{"team-a/holder-zeebe-0"},
		},
		"pods on another claim": {
			objects: []client.Object{
				pod("team-a", "old-zeebe-0", StoragePodLabels("old", "uid-old", "camunda-storage-other")),
			},
		},
		// Two clusters of two namespaces meet on one Lease, so a holder
		// elsewhere leaves pods that this cluster must wait for.
		"pods of a previous holder in another namespace": {
			objects: []client.Object{
				pod("team-b", "old-zeebe-0", StoragePodLabels("old", "uid-old", claim)),
			},
			pods: []string{"team-b/old-zeebe-0"},
		},
		// A workload whose pod is gone for a moment starts it again with the
		// claim, so a scan that read the pods alone would pass too early.
		"a ReplicaSet of a previous holder that asks for a pod": {
			objects: []client.Object{
				replicaSet("team-a", "old-gateway-abc", StoragePodLabels("old", "uid-old", claim), 1),
			},
			pods: []string{"team-a/old-gateway-abc"},
		},
		"a ReplicaSet of a previous holder at zero": {
			objects: []client.Object{
				replicaSet("team-a", "old-gateway-abc", StoragePodLabels("old", "uid-old", claim), 0),
			},
		},
		"a ReplicaSet of this cluster that asks for a pod": {
			objects: []client.Object{
				replicaSet("team-a", "holder-gateway-abc", StoragePodLabels("holder", "uid-1", claim), 1),
			},
		},
		// A Deployment between two ReplicaSets starts the next one from its
		// template, so it counts like the ReplicaSet would.
		"a Deployment of a previous holder whose template carries the claim": {
			objects: []client.Object{
				deployment("team-a", "old-gateway", StoragePodLabels("old", "uid-old", claim), 1),
			},
			pods: []string{"team-a/old-gateway"},
		},
		"a Deployment of a previous holder at zero": {
			objects: []client.Object{
				deployment("team-a", "old-gateway", StoragePodLabels("old", "uid-old", claim), 0),
			},
		},
		"a StatefulSet of a previous holder whose template carries the claim": {
			objects: []client.Object{
				statefulSet("team-b", "old-zeebe", StoragePodLabels("old", "uid-old", claim), 1),
			},
			pods: []string{"team-b/old-zeebe"},
		},
		"a StatefulSet of a previous holder at zero": {
			objects: []client.Object{
				statefulSet("team-b", "old-zeebe", StoragePodLabels("old", "uid-old", claim), 0),
			},
		},
		"a StatefulSet of this cluster": {
			objects: []client.Object{
				statefulSet("team-a", "holder-zeebe", StoragePodLabels("holder", "uid-1", claim), 1),
			},
		},
		// A Job between two pod retries has no pod, and it starts the next
		// one with the claim.
		"a running Job whose template carries the claim": {
			objects: []client.Object{job(restorePod, false)},
			pods:    []string{"team-a/restore-pg-restore"},
		},
		"a Job that completed": {
			objects: []client.Object{job(restorePod, false, batchv1.JobComplete)},
		},
		"a Job that failed": {
			objects: []client.Object{job(restorePod, false, batchv1.JobFailed)},
		},
		"a suspended Job": {
			objects: []client.Object{job(restorePod, true)},
		},
		"a Job at zero parallelism": {
			objects: []client.Object{func() client.Object {
				j := job(restorePod, false)
				j.Spec.Parallelism = new(int32(0))
				return j
			}()},
		},
		"a running Job on another claim": {
			objects: []client.Object{job(
				map[string]string{labels.StorageClaimKey: "camunda-storage-other"}, false,
			)},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			reader := storageClaimPodClient(t, scheme, tc.objects...)

			pods, err := OtherPodsOnClaim(context.Background(), reader, claim, PodsOfCluster(self.UID))
			require.NoError(t, err)
			assert.Equal(t, tc.pods, pods)
		})
	}
}

// Two decisions read the claims of the pods of one cluster: whether a backend
// it left is free, and whether a takeover of the backend it holds is over.
func TestClaimsOnOwnPods(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))

	const (
		mine   = "camunda-storage-1111111111111111111111111111111111111111"
		theirs = "camunda-storage-2222222222222222222222222222222222222222"
	)
	pod := func(namespace, name string, podLabels map[string]string) *corev1.Pod {
		return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
			Name: name, Namespace: namespace, Labels: podLabels,
		}}
	}
	reader := storageClaimPodClient(
		t, scheme,
		pod("team-a", "orders-zeebe-0", StoragePodLabels("orders", "uid-1", mine)),
		pod("team-a", "other-zeebe-0", StoragePodLabels("other", "uid-other", theirs)),
		pod("team-b", "orders-zeebe-0", StoragePodLabels("orders", "uid-1", theirs)),
	)

	carried, err := ClaimsOnOwnPods(context.Background(), reader, "team-a", "uid-1", nil)

	require.NoError(t, err)
	assert.True(t, carried.Carries(mine))
	assert.False(t, carried.Carries(theirs), "the claim of another cluster, and of another namespace")
}

// storageClaimPodClient builds a fake client for the handover gate. The fake
// client refuses a "!=" field selector, which the API server serves, so the
// interceptor asserts that the phase selector reached it and then drops it. An
// envtest spec covers the filtering itself.
func storageClaimPodClient(t *testing.T, scheme *runtime.Scheme, objects ...client.Object) client.Client {
	t.Helper()

	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objects...).
		WithInterceptorFuncs(interceptor.Funcs{
			List: func(
				ctx context.Context,
				c client.WithWatch,
				list client.ObjectList,
				opts ...client.ListOption,
			) error {
				if _, ours := list.(*metav1.PartialObjectMetadataList); !ours {
					return c.List(ctx, list, opts...)
				}

				kept := make([]client.ListOption, 0, len(opts))
				var phases string
				for _, opt := range opts {
					if selector, ok := opt.(client.MatchingFieldsSelector); ok {
						phases = selector.String()

						continue
					}
					kept = append(kept, opt)
				}
				assert.Equal(t, "status.phase!=Failed,status.phase!=Succeeded", phases)

				return c.List(ctx, list, kept...)
			},
		}).
		Build()
}

// The name, the labels and the annotations of a storage claim Lease are the
// protocol between two clusters that resolve one backend. A change of any of
// them lets a second cluster start beside the holder, which is the data loss
// the claim exists to prevent.
func TestNewStorageClaimLeaseMatchesTheGolden(t *testing.T) {
	cases := map[string]struct {
		file    string
		key     string
		cluster *v1.CamundaCluster
	}{
		"storageclaimlease": {
			file: "storageclaimlease.yaml",
			key:  "elasticsearch|https://es.data.svc:9200",
			cluster: &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{
				Namespace: "apps", Name: "orders", UID: "uid-1",
			}},
		},
		"a name that the bounds cut": {
			file: "storageclaimlease-longname.yaml",
			key:  "rdbms|pg.data.svc:5432/camunda",
			cluster: &v1.CamundaCluster{ObjectMeta: metav1.ObjectMeta{
				Namespace: strings.Repeat("s", 60),
				Name:      strings.Repeat("n", 200),
				UID:       "uid-2",
			}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			lease := StorageClaimSchema().NewLease("camunda-system", tc.key, tc.cluster)

			require.NotNil(t, lease.Spec.AcquireTime)
			golden.AssertYAML(
				t,
				filepath.Join("testdata", "golden", tc.file),
				leasePreview{lease: lease},
				golden.WithScheme(leaseGoldenScheme(t)),
				golden.Update(*updateGolden),
			)
		})
	}
}

// leasePreview renders a storage claim Lease for the golden comparison. The
// acquire time is the wall clock of the render, so it is zeroed.
type leasePreview struct {
	lease *coordinationv1.Lease
}

func (p leasePreview) Preview() (client.Object, error) {
	lease := p.lease.DeepCopy()
	lease.Spec.AcquireTime = nil

	return lease, nil
}

// leaseGoldenScheme serves the Lease that the golden serializer renders.
func leaseGoldenScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, coordinationv1.AddToScheme(scheme))

	return scheme
}
