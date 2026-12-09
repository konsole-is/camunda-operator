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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestSearchConfigSpecIndexReplicas(t *testing.T) {
	cases := map[string]struct {
		nodeCount *int32
		requested *int32
		want      *int32
	}{
		"one node places no replica":      {nodeCount: new(int32(1)), want: new(int32(0))},
		"two nodes place one replica":     {nodeCount: new(int32(2)), want: new(int32(1))},
		"more nodes still default to one": {nodeCount: new(int32(5)), want: new(int32(1))},
		"the consumer setting wins": {
			nodeCount: new(int32(1)),
			requested: new(int32(2)),
			want:      new(int32(2)),
		},
		"zero is a setting of its own": {
			nodeCount: new(int32(3)),
			requested: new(int32(0)),
			want:      new(int32(0)),
		},
		"without a node count, no setting":        {},
		"without a node count, the setting stays": {requested: new(int32(1)), want: new(int32(1))},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			storage := v1.SearchConfigSpec{NodeCount: tc.nodeCount}

			assert.Equal(t, tc.want, storage.IndexReplicas(tc.requested))
		})
	}
}

func TestSearchConfigSpecIndexReplicasSharesNoMemory(t *testing.T) {
	requested := new(int32(2))
	storage := v1.SearchConfigSpec{}

	*storage.IndexReplicas(requested) = 7

	assert.Equal(t, int32(2), *requested)
}

func TestSearchConfigSpecReplicasExceedNodes(t *testing.T) {
	cases := map[string]struct {
		nodeCount *int32
		replicas  int32
		want      bool
	}{
		"one replica on one node":             {nodeCount: new(int32(1)), replicas: 1, want: true},
		"no replica on one node":              {nodeCount: new(int32(1)), replicas: 0},
		"one replica on two nodes":            {nodeCount: new(int32(2)), replicas: 1},
		"two replicas on two nodes":           {nodeCount: new(int32(2)), replicas: 2, want: true},
		"an unknown node count never exceeds": {replicas: 4},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			storage := v1.SearchConfigSpec{NodeCount: tc.nodeCount}

			assert.Equal(t, tc.want, storage.ReplicasExceedNodes(tc.replicas))
		})
	}
}

func TestSearchConfigProbedForCurrentSpec(t *testing.T) {
	t.Parallel()

	probed := func(mutate func(*v1.SearchConfig)) *v1.SearchConfig {
		cfg := &v1.SearchConfig{
			Spec: v1.SearchConfigSpec{
				Engine:   v1.SearchEngineElasticsearch,
				Endpoint: "https://orders-es-http.orders.svc:9200",
				CredentialsSecretRef: v1.LocalCredentialsSecretRef{
					Name: "orders-es-user", UsernameKey: "username", PasswordKey: "password",
				},
			},
			Status: v1.SearchConfigStatus{
				ServerVersion:  "9.4.10",
				ProbedAt:       &metav1.Time{Time: time.Unix(0, 0)},
				ProbedEndpoint: "https://orders-es-http.orders.svc:9200",
			},
		}
		if mutate != nil {
			mutate(cfg)
		}

		return cfg
	}

	tests := []struct {
		name string
		cfg  *v1.SearchConfig
		want bool
	}{
		{
			name: "the record describes the endpoint of the spec",
			cfg:  probed(nil),
			want: true,
		},
		{
			name: "no probe has run",
			cfg:  probed(func(cfg *v1.SearchConfig) { cfg.Status = v1.SearchConfigStatus{} }),
			want: false,
		},
		{
			name: "the spec moved to another endpoint",
			cfg: probed(func(cfg *v1.SearchConfig) {
				cfg.Spec.Endpoint = "https://other-es-http.orders.svc:9200"
			}),
			want: false,
		},
		{
			name: "other credentials reach the same server",
			cfg: probed(func(cfg *v1.SearchConfig) {
				cfg.Spec.CredentialsSecretRef.Name = "orders-es-admin"
			}),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.cfg.ProbedForCurrentSpec())
		})
	}
}
