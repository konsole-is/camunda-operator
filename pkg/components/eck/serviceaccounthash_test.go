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

package eck

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/accounthash"
)

// nodePodTemplate returns the pod template of the node set that the
// elasticsearch component renders for f and storage.
func nodePodTemplate(t *testing.T, f goldenFixture, storage *SnapshotStorage) corev1.PodTemplateSpec {
	t.Helper()

	_, es := renderElasticsearch(t, f, RequestedStorage{}, storage)

	return es.Spec.NodeSets[0].PodTemplate
}

// annotated returns the minimal fixture with an identity that carries
// annotations.
func annotated(annotations map[string]string) goldenFixture {
	f := goldenMinimal()
	f.server.Spec.Identity = &v1.ServerIdentity{ServiceAccountAnnotations: annotations}

	return f
}

// identityBucket returns a snapshot bucket whose workload identity is role.
func identityBucket(role string) *SnapshotStorage {
	return &SnapshotStorage{Config: snapshotBucket(v1.S3StorageAuth{
		Type:             v1.ObjectStorageAuthTypeWorkloadIdentity,
		WorkloadIdentity: &v1.S3WorkloadIdentity{RoleARN: role},
	})}
}

// Workload identity reads the annotations of the account when a pod starts,
// so a pod that started before a change keeps the old identity.
func TestAccountAnnotationChangeRollsTheNodes(t *testing.T) {
	t.Parallel()

	before := nodePodTemplate(
		t, annotated(map[string]string{v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/old"}), nil,
	)
	after := nodePodTemplate(
		t, annotated(map[string]string{v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/new"}), nil,
	)

	require.NotEmpty(t, before.Annotations[accounthash.Annotation])
	assert.NotEqual(t, before.Annotations[accounthash.Annotation], after.Annotations[accounthash.Annotation])
}

// A bucket that changes the identity it derives changes the account as much
// as a spec edit does.
func TestBucketIdentityChangeRollsTheNodes(t *testing.T) {
	t.Parallel()

	f := goldenMinimal().withBucket()
	before := nodePodTemplate(t, f, identityBucket("arn:aws:iam::123456789012:role/old"))
	after := nodePodTemplate(t, f, identityBucket("arn:aws:iam::123456789012:role/moved"))

	require.NotEmpty(t, before.Annotations[accounthash.Annotation])
	assert.NotEqual(t, before.Annotations[accounthash.Annotation], after.Annotations[accounthash.Annotation])
}

// An annotation of the identity wins over the bucket identity on the same
// key, so a bucket change under it leaves the account as it is.
func TestBucketIdentityChangeUnderAnIdentityAnnotationKeepsTheNodes(t *testing.T) {
	t.Parallel()

	f := annotated(map[string]string{v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/spec"}).withBucket()
	before := nodePodTemplate(t, f, identityBucket("arn:aws:iam::123456789012:role/old"))
	after := nodePodTemplate(t, f, identityBucket("arn:aws:iam::123456789012:role/moved"))

	require.NotEmpty(t, before.Annotations[accounthash.Annotation])
	assert.Equal(t, before, after)
}

// Only a change of the account annotations moves the hash. An edit outside
// the pod template keeps the whole template, and an edit of the pod metadata
// keeps the hash.
func TestUnrelatedEditKeepsTheServiceAccountHash(t *testing.T) {
	t.Parallel()

	annotations := map[string]string{v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/es"}
	before := nodePodTemplate(t, annotated(annotations), nil)

	outside := annotated(annotations)
	outside.server.Spec.Instances = new(int32(5))
	outside.server.Spec.Storage.Size = new(resource.MustParse("256Gi"))
	assert.Equal(t, before, nodePodTemplate(t, outside, nil))

	metadata := annotated(annotations)
	metadata.settings.PodLabels = map[string]string{"team": "platform"}
	metadata.settings.PodAnnotations = map[string]string{"example.com/note": "unrelated"}
	after := nodePodTemplate(t, metadata, nil)
	assert.Equal(t, before.Annotations[accounthash.Annotation], after.Annotations[accounthash.Annotation])
}

// Without an annotation on the account the template carries no hash, so the
// pods do not roll for an account that has nothing to read.
func TestNoServiceAccountHashWithoutAnnotations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		identity *v1.ServerIdentity
		storage  *SnapshotStorage
	}{
		{name: "no identity"},
		{name: "an identity with a name only", identity: &v1.ServerIdentity{ServiceAccountName: "es-prod"}},
		{name: "an annotation-less workload identity", storage: identityBucket("")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := goldenMinimal()
			f.server.Spec.Identity = tt.identity
			template := nodePodTemplate(t, f, tt.storage)

			assert.NotContains(t, template.Annotations, accounthash.Annotation)
		})
	}
}

// A pod annotation of the settings does not pin the hash. A pinned hash
// stays when the account loses its last annotation, and the pods do not roll.
func TestPodAnnotationCannotSetTheServiceAccountHash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		annotations map[string]string
		want        string
	}{
		{
			name:        "an account with annotations",
			annotations: map[string]string{"example.com/team": "platform"},
			want:        accounthash.Of(map[string]string{"example.com/team": "platform"}),
		},
		{name: "an account without annotations"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := annotated(tt.annotations)
			f.settings.PodAnnotations = map[string]string{
				accounthash.Annotation: "pinned",
				"example.com/note":     "kept",
			}
			template := nodePodTemplate(t, f, nil)

			assert.Equal(t, tt.want, template.Annotations[accounthash.Annotation])
			assert.Equal(t, "kept", template.Annotations["example.com/note"])
		})
	}
}
