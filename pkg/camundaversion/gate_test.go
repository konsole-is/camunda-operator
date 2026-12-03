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

package camundaversion

import (
	"fmt"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGate(t *testing.T) {
	on, err := Gate("8.10.4", ">= 8.10.0-0").Enabled()
	require.NoError(t, err)
	assert.True(t, on)

	off, err := Gate("8.9.23", ">= 8.10.0-0").Enabled()
	require.NoError(t, err)
	assert.False(t, off)
}

func TestGateIsOnForAPrereleaseOfTheMinor(t *testing.T) {
	on, err := Gate("8.10.0-alpha1", ">= 8.10.0-0").Enabled()
	require.NoError(t, err)
	assert.True(t, on)
}

// Gate reads a version as MinorOf does.
func TestGateFailsOnAVersionThatMinorOfRefuses(t *testing.T) {
	for _, version := range []string{"latest", "8.10", "v8.10.4", ""} {
		_, err := Gate(version, ">= 8.10.0-0").Enabled()
		assert.Error(t, err, version)
	}
}

func TestGatePanicsOnAMalformedConstraint(t *testing.T) {
	assert.Panics(t, func() { Gate("8.10.4", ">= eight") })
}

// A setting that differs per minor is an ocf mutation behind a Gate. The
// baseline stays the same for every minor.
func ExampleGate() {
	env := map[string]string{}
	mutation := feature.Mutation[map[string]string]{
		Name:    "example-setting",
		Feature: Gate("8.10.13", ">= 8.10.0-0"),
		Mutate: func(env map[string]string) error {
			env["EXAMPLE_SETTING"] = "true"
			return nil
		},
	}

	if err := mutation.ApplyIntent(env); err != nil {
		fmt.Println(err)
	}

	fmt.Println(env)
	// Output: map[EXAMPLE_SETTING:true]
}
