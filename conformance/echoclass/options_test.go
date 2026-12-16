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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewAcceptsEachDefect(t *testing.T) {
	for _, defect := range defects {
		_, err := New(Options{Controller: "conformance.camunda.io/echo", Defect: defect})

		assert.NoError(t, err, "defect %q", defect)
	}
}

func TestNewNamesEachOptionThatIsWrong(t *testing.T) {
	_, err := New(Options{Defect: "Unknown", ForeignDelay: -time.Second})

	assert.ErrorContains(t, err, "option Controller is empty")
	assert.ErrorContains(t, err, "option ForeignDelay is negative")
	assert.ErrorContains(t, err, `option Defect "Unknown" is not a defect of this package`)
}

func TestNewRefusesAnUnknownKind(t *testing.T) {
	_, err := New(Options{Controller: "c", Kind: "Queue"})

	assert.ErrorContains(t, err, `option Kind "Queue" is not a kind of this package`)
}

func TestNewServesADatabaseClassWithoutAKind(t *testing.T) {
	_, err := New(Options{Controller: "c"})

	assert.NoError(t, err)
}
