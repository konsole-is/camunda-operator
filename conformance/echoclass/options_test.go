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
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewAcceptsEachDefectOfItsKind(t *testing.T) {
	register := map[Kind]func(context.Context, string) error{
		KindSearch: func(context.Context, string) error { return nil },
	}

	for _, kind := range []Kind{KindDatabase, KindSearch} {
		for _, defect := range slices.Concat(sharedDefects, kindDefects[kind]) {
			_, err := New(Options{
				Controller:         "conformance.camunda.io/echo",
				Kind:               kind,
				Defect:             defect,
				RegisterRepository: register[kind],
			})

			assert.NoError(t, err, "kind %q, defect %q", kind, defect)
		}
	}
}

func TestNewRefusesADefectOfTheOtherKind(t *testing.T) {
	_, err := New(Options{Controller: "c", Defect: DefectUnregisteredRepository})

	assert.ErrorContains(t, err, `option Defect "UnregisteredRepository" does not apply to a database class`)

	_, err = New(Options{
		Controller:         "c",
		Kind:               KindSearch,
		Defect:             DefectReplacesContract,
		RegisterRepository: func(context.Context, string) error { return nil },
	})

	assert.ErrorContains(t, err, `option Defect "ReplacesContract" does not apply to a search class`)
}

func TestNewRefusesASearchClassWithoutRegisterRepositoryAndWithRestoreLag(t *testing.T) {
	_, err := New(Options{Controller: "c", Kind: KindSearch, RestoreLag: time.Minute})

	assert.ErrorContains(
		t,
		err,
		"option RegisterRepository is nil, and a search class registers its snapshot repository",
	)
	assert.ErrorContains(t, err, "option RestoreLag applies only to a database class")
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

func TestNewRefusesADatabaseClassWithRegisterRepository(t *testing.T) {
	_, err := New(Options{Controller: "c", RegisterRepository: func(context.Context, string) error { return nil }})

	assert.ErrorContains(t, err, "option RegisterRepository applies only to a search class")
}
