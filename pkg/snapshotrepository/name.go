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
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
)

// repositorySeparator joins the namespace and the name of a server into the
// name of its snapshot repository. A Kubernetes namespace is a DNS-1123 label
// and holds no dot, so the first dot of a repository name splits it back into
// the two parts that give the base path.
const repositorySeparator = "."

// RepositoryName returns the name of the snapshot repository that the operator
// registers for server: "<namespace>.<name>". Consumers read it from the
// snapshotRepository field of the published SearchConfig rather than
// deriving it.
//
// A snapshot repository is a name on one search server, and two objects of
// one name in two namespaces can reach that server, so the name carries the
// namespace. RepositoryBasePath reads it back: a registration under this name
// therefore carries one base path, whichever controller writes it.
func RepositoryName(server metav1.Object) string {
	return server.GetNamespace() + repositorySeparator + server.GetName()
}

// RepositoryBasePath returns the base path that the snapshot repository named
// repository holds in the bucket whose base path is bucketPath. It reports
// true only when repository can be a name that RepositoryName produced: a
// namespace and a server name that Kubernetes itself accepts. Any other name
// holds a prefix that only its own registration knows, so a caller must read
// that registration instead of writing one of its own.
func RepositoryBasePath(bucketPath, repository string) (string, bool) {
	namespace, name, found := strings.Cut(repository, repositorySeparator)
	if !found ||
		len(validation.IsDNS1123Label(namespace)) > 0 ||
		len(validation.IsDNS1123Subdomain(name)) > 0 {
		return "", false
	}

	return logicalbackup.ClusterPrefix(bucketPath, namespace, name), true
}
