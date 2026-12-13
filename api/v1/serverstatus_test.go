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

package v1_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// A class controller keeps its own state in status.provider, so a JSON object
// there must survive both the wire and the copy that a controller makes.
func TestServerStatusRoundTripsProvider(t *testing.T) {
	t.Parallel()

	provider := `{"cluster":"orders-r1","archive":{"history":[{"serverName":"orders"}]}}`
	cases := map[string]struct {
		server  func(*apiextensionsv1.JSON) any
		decoded func() any
		read    func(any) *apiextensionsv1.JSON
		copy    func(any) any
	}{
		"DatabaseServer": {
			server: func(p *apiextensionsv1.JSON) any {
				return &v1.DatabaseServer{Status: v1.DatabaseServerStatus{Provider: p}}
			},
			decoded: func() any { return &v1.DatabaseServer{} },
			read:    func(o any) *apiextensionsv1.JSON { return o.(*v1.DatabaseServer).Status.Provider },
			copy:    func(o any) any { return o.(*v1.DatabaseServer).DeepCopy() },
		},
		"SearchServer": {
			server: func(p *apiextensionsv1.JSON) any {
				return &v1.SearchServer{Status: v1.SearchServerStatus{Provider: p}}
			},
			decoded: func() any { return &v1.SearchServer{} },
			read:    func(o any) *apiextensionsv1.JSON { return o.(*v1.SearchServer).Status.Provider },
			copy:    func(o any) any { return o.(*v1.SearchServer).DeepCopy() },
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := c.server(&apiextensionsv1.JSON{Raw: []byte(provider)})

			data, err := json.Marshal(server)
			require.NoError(t, err)

			decoded := c.decoded()
			require.NoError(t, json.Unmarshal(data, decoded))
			require.NotNil(t, c.read(decoded))
			assert.JSONEq(t, provider, string(c.read(decoded).Raw))

			copied := c.read(c.copy(server))
			require.NotNil(t, copied)
			assert.JSONEq(t, provider, string(copied.Raw))

			copied.Raw[0] = ' '
			assert.JSONEq(t, provider, string(c.read(server).Raw), "the copy shares no memory with the original")
		})
	}
}
