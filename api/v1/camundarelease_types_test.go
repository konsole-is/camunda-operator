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

	"github.com/stretchr/testify/assert"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

func TestCamundaReleaseSearchServerVersion(t *testing.T) {
	t.Parallel()

	withVersions := func(versions ...v1.ReleaseSearchServerVersion) *v1.CamundaRelease {
		return &v1.CamundaRelease{
			Spec: v1.CamundaReleaseSpec{
				Version:      "8.10.0",
				SearchServer: &v1.ReleaseSearchServerSpec{Versions: versions},
			},
		}
	}

	cases := map[string]struct {
		release *v1.CamundaRelease
		want    string
	}{
		"a nil release has no version": {release: nil, want: ""},
		"a release without a search server block has no version": {
			release: &v1.CamundaRelease{Spec: v1.CamundaReleaseSpec{Version: "8.10.0"}},
			want:    "",
		},
		"a search server block without entries has no version": {
			release: withVersions(),
			want:    "",
		},
		"an engine without an entry has no version": {
			release: withVersions(v1.ReleaseSearchServerVersion{Engine: "opensearch", Version: "3.1.0"}),
			want:    "",
		},
		"the entry of the engine gives its version": {
			release: withVersions(
				v1.ReleaseSearchServerVersion{Engine: "opensearch", Version: "3.1.0"},
				v1.ReleaseSearchServerVersion{Engine: v1.SearchEngineElasticsearch, Version: "9.4.1"},
			),
			want: "9.4.1",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.release.SearchServerVersion(v1.SearchEngineElasticsearch))
		})
	}
}
