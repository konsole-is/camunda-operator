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

package camundaoptimize

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// Optimize reads the contract that its cluster names once and nothing behind
// it, on a search engine and on a database alike.
func TestPreCheckReadsTheNamedContractOnce(t *testing.T) {
	for name, onDatabase := range map[string]bool{"a search engine": false, "a database": true} {
		t.Run(name, func(t *testing.T) {
			scheme, _, objects := storageClaimGateFixture(t)
			for _, obj := range objects {
				if contract, ok := obj.(*v1.SecondaryStorageConfig); ok && onDatabase {
					contract.Spec = v1.SecondaryStorageConfigSpec{
						Type:  v1.SecondaryStorageTypeRDBMS,
						RDBMS: &v1.RDBMSStorage{DatabaseConfigRef: "missing-db"},
					}
				}
			}
			c := storageClaimPodClient(t, scheme, objects...)
			reader := &countingReader{Reader: c}
			r := &Reconciler{Client: c, APIReader: reader, Scheme: scheme, ClaimNamespace: "camunda-system"}

			var optimize v1.CamundaOptimize
			require.NoError(t, c.Get(
				context.Background(), client.ObjectKey{Namespace: gateNamespace, Name: "my-optimize"}, &optimize,
			))

			_, _ = r.preCheck(context.Background(), &optimize)

			assert.Equal(t, map[string]int{"SecondaryStorageConfig": 1}, reader.gets)
		})
	}
}

// countingReader counts the Gets of the storage kinds that pass through it,
// by the Go type name of the object, which is its kind.
type countingReader struct {
	client.Reader
	gets map[string]int
}

func (r *countingReader) Get(
	ctx context.Context,
	key client.ObjectKey,
	obj client.Object,
	opts ...client.GetOption,
) error {
	switch obj.(type) {
	case *v1.SecondaryStorageConfig, *v1.DatabaseConfig, *v1.DatabaseServerConfig:
		if r.gets == nil {
			r.gets = map[string]int{}
		}
		r.gets[reflect.TypeOf(obj).Elem().Name()]++
	}

	return r.Reader.Get(ctx, key, obj, opts...)
}
