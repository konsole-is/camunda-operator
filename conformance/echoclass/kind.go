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

package echoclass

import (
	"context"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// Kind names the server kind whose classes a controller serves.
type Kind string

const (
	// KindDatabase serves DatabaseServerClasses, and is the zero value. For
	// a DatabaseServer, the controller publishes a DatabaseServerConfig and
	// answers a recovery request at once. It starts the restore span at the
	// creation of the server, and lists the bucket of spec.backupStorage in
	// status.objectStorageRefs.
	KindDatabase Kind = ""
	// KindSearch serves SearchServerClasses. For a SearchServer, the
	// controller publishes a SearchConfig. For a server with
	// spec.backupStorage, it registers the snapshot repository
	// <namespace>.<name> through Options.RegisterRepository, then publishes
	// the name in status.snapshotRepository and in the contract.
	KindSearch Kind = "Search"
)

// object is a server, a class, or a contract of a server kind.
type object interface {
	client.Object
	// comparable lets the shared code compare an object with the zero value
	// of its type.
	comparable
	GetKind() string
}

// serverSpec holds the fields of the spec of a server that the shared
// reconciler reads.
type serverSpec struct {
	Class, Contract, Version string
	Size                     *v1.ServerSize
	BackupStorage            *v1.ServerBackupStorage
	Suspend                  bool
}

// statusFields points into the status of a server, so the shared reconciler
// writes it.
type statusFields struct {
	InitialVersion         *string
	InitialVersionExplicit *bool
	ObservedGeneration     *int64
	Version                *string
	IgnoredFields          *[]string
	Provider               **apiextensionsv1.JSON
	Conditions             *[]metav1.Condition
}

// serverKind reads and writes the servers S, the classes C, and the contracts
// K of one server kind, and holds the duties that only that kind has.
type serverKind[S, C, K object] interface {
	// prefix starts the names of the two controllers of the kind.
	prefix() string
	newServer() S
	newClass() C
	newContract() K
	listServers(ctx context.Context, r client.Reader, opts ...client.ListOption) ([]S, error)
	// listContracts returns the contracts in the namespace called namespace.
	listContracts(ctx context.Context, r client.Reader, namespace string) ([]K, error)
	classController(class C) string
	classParametersRef(class C) *v1.ClassParametersRef
	classStatus(class C) (observedGeneration *int64, conditions *[]metav1.Condition)
	serverSpec(server S) serverSpec
	serverStatus(server S) statusFields
	// keepsContract says whether the contract called name of server must
	// stay after a rename.
	keepsContract(server S, name string) bool
	// secretData is the data of the credentials Secret of server.
	secretData(server S) map[string][]byte
	// contract returns the contract to apply for server, with the owner
	// reference owner and the Secret called secret, at a host that does not
	// exist.
	contract(server S, owner metav1.OwnerReference, secret string) K
	// serveKind does the duties of the kind for server after the apply of
	// contract, and writes their result in the status of server.
	serveKind(ctx context.Context, c client.Client, opts Options, server S, contract K) error
}

// pointers returns a pointer to each item of items.
func pointers[T any](items []T) []*T {
	out := make([]*T, 0, len(items))
	for i := range items {
		out = append(out, &items[i])
	}

	return out
}
