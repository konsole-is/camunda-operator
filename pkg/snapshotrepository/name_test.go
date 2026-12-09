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

package snapshotrepository

import (
	"testing"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The name of a repository and the base path of its registration are two
// views of one identity, so the name reads back as the prefix that the
// registration under it carries. That is what keeps two servers of one name
// off one registration: the name belongs to one namespace, and every
// controller that writes that name writes that one prefix.
func TestRepositoryNameReadsBackAsTheBasePathOfItsRegistration(t *testing.T) {
	t.Parallel()

	bucket := s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity})
	servers := []*metav1.ObjectMeta{
		{Name: "my-cluster", Namespace: "first"},
		{Name: "my-cluster", Namespace: "second"},
	}

	assert.NotEqual(t, RepositoryName(servers[0]), RepositoryName(servers[1]))

	for _, server := range servers {
		registered := RepositoryConfig(server, bucket)

		read, ok := RepositoryBasePath(bucket.BasePath(), RepositoryName(server))
		assert.True(t, ok, server.Namespace)
		assert.Equal(t, registered.BasePath, read)
	}
}

// A namespace is a DNS-1123 label and holds no dot, so the first dot of a
// repository name always splits it where RepositoryName joined it, even for a
// server whose own name holds one. A name whose halves are not a namespace
// and a server name is one that somebody registered by hand, and only that
// registration knows its prefix.
func TestRepositoryBasePathReadsOnlyTheNamesThisOperatorRegisters(t *testing.T) {
	t.Parallel()

	dotted := &metav1.ObjectMeta{Name: "my.cluster", Namespace: "my-ns"}

	path, ok := RepositoryBasePath("clusters", RepositoryName(dotted))
	assert.True(t, ok)
	assert.Equal(t, "clusters/my-ns/my.cluster", path)

	handChosen := []string{
		"my-cluster",
		"",
		".my-cluster",
		"my-ns.",
		"My-Ns.my-cluster",
		"my_ns.my-cluster",
		"my-ns.my_cluster",
		"-my-ns.my-cluster",
	}
	for _, name := range handChosen {
		_, ok := RepositoryBasePath("clusters", name)
		assert.False(t, ok, name)
	}
}
