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

package storagewriter

import (
	"context"
	"slices"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// ReaderComponent is the component label value of a reader Lease.
const ReaderComponent = "storage-reader"

var readerRole = role{component: ReaderComponent, prefix: "camunda-reader-"}

// RegisterReader creates the reader registration of w on the backend key,
// with the shape of a writer registration and the component ReaderComponent.
// A reader is a resource that must not read the backend while a writer
// rewrites it, such as a backup. A writer that starts waits for the readers
// that Readers returns. Live and LiveExcept leave a reader out, so a
// CamundaCluster starts beside it and a reader never waits for another one.
func RegisterReader(
	ctx context.Context,
	c client.Client,
	reader client.Reader,
	namespace, key, claim string,
	w Writer,
) error {
	return register(ctx, c, reader, newLease(namespace, key, claim, w, readerRole), key, w)
}

// Readers returns the readers of the backend key, and the readers that name
// contract on any key, as sorted, distinct "Kind namespace/name" entries.
// claim is the name of the storage claim Lease of key. An empty contract
// matches on the key alone. The reader must read the API server directly.
func Readers(ctx context.Context, reader client.Reader, namespace, key, claim, contract string) ([]string, error) {
	leases, err := registrations(ctx, reader, namespace, key, claim, contract, readerRole)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(leases))
	for _, lease := range leases {
		names = append(names, lease.Annotations[HolderAnnotation])
	}
	slices.Sort(names)

	return slices.Compact(names), nil
}

// ReleaseAllReaders removes every reader registration of the resource with
// UID uid in namespace, whatever backend each one names. Its writer
// registrations stay. The reader must read the API server directly.
func ReleaseAllReaders(
	ctx context.Context,
	c client.Client,
	reader client.Reader,
	namespace string,
	uid types.UID,
) error {
	return releaseAll(ctx, c, reader, namespace, uid, readerRole)
}
