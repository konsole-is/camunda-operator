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

package cloudnativepg

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// invalidCluster returns the error that the webhook of CloudNativePG gives
// for a cluster with the given field errors.
func invalidCluster(errs ...*field.Error) error {
	return apierrors.NewInvalid(
		schema.GroupKind{Group: "postgresql.cnpg.io", Kind: "Cluster"}, "orders-db", field.ErrorList(errs),
	)
}

func TestRefusedParametersNamesEachParameterThatTheProviderRefused(t *testing.T) {
	t.Parallel()

	parameters := field.NewPath("spec", "postgresql", "parameters")
	err := invalidCluster(
		field.Invalid(parameters.Child("log_destination"), "stderr", "Can't set fixed configuration parameter"),
		field.Invalid(parameters.Child("pg_stat_statements.max"), "x", "invalid value"),
		field.Invalid(field.NewPath("spec", "instances"), 0, "must be at least 1"),
	)

	refused := RefusedParameters(err)

	require.Len(t, refused, 2, "a cause outside the parameters is not a refused parameter")
	assert.Contains(t, refused["log_destination"], "CloudNativePG refused it")
	assert.Contains(t, refused["log_destination"], "Can't set fixed configuration parameter")
	assert.Contains(t, refused["pg_stat_statements.max"], "invalid value")
}

func TestRefusedParametersReadsAKeyPath(t *testing.T) {
	t.Parallel()

	path := field.NewPath("spec", "postgresql", "parameters").Key("shared_buffers")
	refused := RefusedParameters(invalidCluster(field.Invalid(path, "1", "needs a unit")))

	assert.Contains(t, refused, "shared_buffers")
}

func TestRefusedParametersIsEmptyForAnyOtherError(t *testing.T) {
	t.Parallel()

	assert.Empty(t, RefusedParameters(nil))
	assert.Empty(t, RefusedParameters(errors.New("connection refused")))
	assert.Empty(t, RefusedParameters(apierrors.NewInternalError(errors.New("webhook down"))))
	assert.Empty(t, RefusedParameters(
		invalidCluster(field.Invalid(field.NewPath("spec", "instances"), 0, "must be at least 1")),
	))
}

func TestRefuseParametersMovesTheNamesOffTheCluster(t *testing.T) {
	t.Parallel()

	values := Resolved{
		Parameters:        map[string]string{"work_mem": "16MB", "log_destination": "stderr"},
		RefusedParameters: map[string]string{"PORT": invalidParameterNameCause},
	}

	values.RefuseParameters(map[string]string{"log_destination": "CloudNativePG refused it"})

	assert.Equal(t, map[string]string{"work_mem": "16MB"}, values.Parameters)
	assert.Equal(
		t, map[string]string{
			"PORT":            invalidParameterNameCause,
			"log_destination": "CloudNativePG refused it",
		}, values.RefusedParameters,
	)
}

func TestRefuseParametersOfNothingChangesNothing(t *testing.T) {
	t.Parallel()

	values := Resolved{Parameters: map[string]string{"work_mem": "16MB"}}

	values.RefuseParameters(nil)

	assert.Equal(t, map[string]string{"work_mem": "16MB"}, values.Parameters)
	assert.Empty(t, values.RefusedParameters)
}

// A value that PostgreSQL did not apply stays in the configuration file, and
// PostgreSQL refuses to start on it, so the cluster must not carry it while
// the value stays the same.
func TestHoldRejectedParametersKeepsTheSameValueOffTheCluster(t *testing.T) {
	t.Parallel()

	values := Resolved{Version: "17", Parameters: map[string]string{"work_mem": "lots", "max_connections": "300"}}

	held := values.HoldRejectedParameters(map[string]RejectedParameter{
		"work_mem": {Value: "lots", Major: "17", Cause: "setting could not be applied"},
	})

	assert.Equal(t, map[string]string{"max_connections": "300"}, values.Parameters)
	assert.Equal(
		t, map[string]RejectedParameter{
			"work_mem": {Value: "lots", Major: "17", Cause: "setting could not be applied"},
		}, held,
	)
	assert.Equal(
		t, map[string]string{
			"work_mem": `value "lots": setting could not be applied`,
		}, values.NotAppliedParameters,
	)
}

func TestHoldRejectedParametersDropsARecordOfAChangedOrRemovedValue(t *testing.T) {
	t.Parallel()

	values := Resolved{Version: "17", Parameters: map[string]string{"work_mem": "16MB"}}

	held := values.HoldRejectedParameters(map[string]RejectedParameter{
		"work_mem":        {Value: "lots", Major: "17", Cause: "setting could not be applied"},
		"max_connections": {Value: "many", Major: "17", Cause: "setting could not be applied"},
	})

	assert.Empty(t, held)
	assert.Equal(t, map[string]string{"work_mem": "16MB"}, values.Parameters, "the new value reaches the cluster")
	assert.Empty(t, values.NotAppliedParameters)
}

// io_method does not exist before PostgreSQL 18. A rejection on 17 must not
// keep it off a server that runs 18 now.
func TestHoldRejectedParametersDropsARecordOfAnotherMajor(t *testing.T) {
	t.Parallel()

	values := Resolved{Version: "18", Parameters: map[string]string{"io_method": "worker"}}

	held := values.HoldRejectedParameters(map[string]RejectedParameter{
		"io_method": {Value: "worker", Major: "17", Cause: "unrecognized configuration parameter"},
	})

	assert.Empty(t, held)
	assert.Equal(t, map[string]string{"io_method": "worker"}, values.Parameters)
	assert.Empty(t, values.NotAppliedParameters)
}

func TestRejectParametersRecordsTheValueThatPostgreSQLDidNotApply(t *testing.T) {
	t.Parallel()

	values := Resolved{Version: "17", Parameters: map[string]string{"work_mem": "lots", "max_connections": "300"}}
	rejected := map[string]RejectedParameter{"shared_buffers": {Value: "x", Major: "17", Cause: "c"}}

	rejected = values.RejectParameters(rejected, map[string]string{"work_mem": "setting could not be applied"})

	assert.Equal(
		t, map[string]RejectedParameter{
			"shared_buffers": {Value: "x", Major: "17", Cause: "c"},
			"work_mem":       {Value: "lots", Major: "17", Cause: "setting could not be applied"},
		}, rejected,
	)
	assert.Equal(
		t, map[string]string{
			"work_mem": `value "lots": setting could not be applied`,
		}, values.NotAppliedParameters,
	)
	assert.Equal(t, "lots", values.Parameters["work_mem"], "the cluster carries it until the next pass")
}

func TestParametersConditionIsHealthyWhenPostgreSQLRunsEachParameter(t *testing.T) {
	t.Parallel()

	condition := ParametersCondition(Resolved{Parameters: map[string]string{"work_mem": "16MB"}}, nil, "")

	assert.Equal(t, v1.ConditionParametersReady, condition.Type)
	assert.Equal(t, metav1.ConditionTrue, condition.Status)
	assert.Equal(t, v1.ReasonHealthy, condition.Reason)
}

// Healthy says that PostgreSQL runs each parameter, which is not known
// before the server asked it.
func TestParametersConditionIsUnknownWhenTheServerCouldNotAsk(t *testing.T) {
	t.Parallel()

	condition := ParametersCondition(
		Resolved{Parameters: map[string]string{"work_mem": "16MB"}}, nil, "The instances are suspended.",
	)

	assert.Equal(t, metav1.ConditionUnknown, condition.Status)
	assert.Equal(t, v1.ReasonParametersNotChecked, condition.Reason)
	assert.Equal(t, "The instances are suspended.", condition.Message)
}

func TestParametersConditionNamesEachRefusedParameter(t *testing.T) {
	t.Parallel()

	condition := ParametersCondition(Resolved{
		RefusedParameters: map[string]string{
			"log_destination": "CloudNativePG refused it: fixed", "PORT": invalidParameterNameCause,
		},
		NotAppliedParameters: map[string]string{"work_mem": `value "lots": setting could not be applied`},
	}, nil, "The instances are suspended.")

	assert.Equal(t, metav1.ConditionFalse, condition.Status, "a refusal is known without asking PostgreSQL")
	assert.Equal(t, v1.ReasonParameterRefused, condition.Reason, "a refusal goes first")
	assert.Contains(t, condition.Message, "PORT: "+invalidParameterNameCause)
	assert.Contains(t, condition.Message, "log_destination: CloudNativePG refused it: fixed")
	assert.Contains(t, condition.Message, "work_mem", "the message keeps what PostgreSQL rejected too")
	assert.Less(
		t, strings.Index(condition.Message, "PORT"), strings.Index(condition.Message, "log_destination"),
		"the names are sorted, so the message is the same on each pass",
	)
}

func TestParametersConditionReportsAValueThatPostgreSQLRejected(t *testing.T) {
	t.Parallel()

	condition := ParametersCondition(Resolved{
		NotAppliedParameters: map[string]string{"work_mem": `value "lots": setting could not be applied`},
	}, nil, "The instances are suspended.")

	assert.Equal(t, metav1.ConditionFalse, condition.Status)
	assert.Equal(t, v1.ReasonParameterNotApplied, condition.Reason)
	assert.Contains(t, condition.Message, `work_mem: value "lots": setting could not be applied`)
	assert.Contains(t, condition.Message, "runs without these parameters")
}

// ClusterReady can be True before CloudNativePG restarts PostgreSQL, so
// Healthy there would claim a value that PostgreSQL does not run yet.
func TestParametersConditionWaitsForARestart(t *testing.T) {
	t.Parallel()

	values := Resolved{
		Parameters:        map[string]string{"max_connections": "300", "work_mem": "16MB"},
		RestartParameters: map[string]string{"max_connections": "300"},
	}

	condition := ParametersCondition(values, nil, "")

	assert.Equal(t, metav1.ConditionUnknown, condition.Status)
	assert.Equal(t, v1.ReasonParameterPendingRestart, condition.Reason)
	assert.Contains(t, condition.Message, `max_connections: "300"`)

	values.NotAppliedParameters = map[string]string{"work_mem": "bad"}
	condition = ParametersCondition(values, nil, "")
	assert.Equal(t, v1.ReasonParameterNotApplied, condition.Reason, "a value to correct wins")
	assert.Contains(t, condition.Message, `max_connections: "300"`)
}

func TestWaitingForRestart(t *testing.T) {
	t.Parallel()

	applied := map[string]string{"max_connections": "300", "shared_buffers": "1GB", "work_mem": "lots", "port": "1"}
	waiting := WaitingForRestart(applied, map[string]FileSetting{
		"max_connections": {Value: "300", Error: "setting could not be applied", RestartOnly: true},
		"shared_buffers":  {Value: "1GB", RestartOnly: true},
		"work_mem":        {Value: "lots", Error: "setting could not be applied"},
		"port":            {Value: "2", Error: "setting could not be applied", RestartOnly: true},
	})

	assert.Equal(
		t, map[string]string{"max_connections": "300"}, waiting,
		"a value that runs, a wrong value of a reloadable parameter, and an old value do not wait",
	)
}

// PostgreSQL applies nothing of a file with a line that it cannot read.
func TestParametersConditionReportsAConfigurationFileThatPostgreSQLCannotRead(t *testing.T) {
	t.Parallel()

	condition := ParametersCondition(
		Resolved{Parameters: map[string]string{"work_mem": "16MB"}},
		[]string{"/var/lib/postgresql/data/custom.conf line 3: syntax error"}, "",
	)

	assert.Equal(t, metav1.ConditionFalse, condition.Status)
	assert.Equal(t, v1.ReasonParameterNotApplied, condition.Reason)
	assert.Contains(t, condition.Message, "custom.conf line 3: syntax error")
}

// A map key and a value have no length limit, and a condition message must
// stay under the limit of the CRD, or every status write fails.
func TestParametersConditionShortensLongNamesAndValues(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x", 40000)
	condition := ParametersCondition(Resolved{
		RefusedParameters:    map[string]string{long: invalidParameterNameCause},
		NotAppliedParameters: map[string]string{"work_mem": rejectedCause(RejectedParameter{Value: long, Cause: "c"})},
	}, []string{long}, "")

	assert.Less(t, len(condition.Message), 2000)
	assert.Contains(t, condition.Message, strings.Repeat("x", maxShownName)+"...")
}

func TestCheckFileSettingsReportsAValueThatPostgreSQLDidNotApply(t *testing.T) {
	t.Parallel()

	rejected, written := CheckFileSettings(
		map[string]string{"work_mem": "lots", "max_connections": "300", "shared_buffers": "1GB"},
		map[string]FileSetting{
			"work_mem":        {Value: "lots", Error: "setting could not be applied"},
			"max_connections": {Value: "300", Error: "setting could not be applied", RestartOnly: true},
			"shared_buffers":  {Value: "1GB"},
		},
	)

	assert.True(t, written)
	assert.Equal(
		t, map[string]string{"work_mem": "setting could not be applied"}, rejected,
		"a value that waits for a restart is not rejected",
	)
}

// CloudNativePG writes the files after the apply. Until then an error in them
// is about the values before the change, and must not count against the new
// ones.
func TestCheckFileSettingsWaitsForTheFilesOfTheCurrentValues(t *testing.T) {
	t.Parallel()

	tests := map[string]map[string]FileSetting{
		"an old value":     {"work_mem": {Value: "lots", Error: "setting could not be applied"}},
		"no entry yet":     {},
		"an old list item": {"extension_control_path": {Value: "$system:/old", Error: "bad"}},
	}
	applied := map[string]string{"work_mem": "16MB", "extension_control_path": "/new"}

	for name, files := range tests {
		rejected, written := CheckFileSettings(applied, files)

		assert.False(t, written, name)
		assert.Empty(t, rejected, name)
	}
}

// CloudNativePG merges extension_control_path with directories of its own,
// so the file holds the value of the server as one item of a list.
// CloudNativePG writes extension_control_path and dynamic_library_path as
// $system or $libdir, then the paths of the extension images, then the paths
// of the server without the empty ones.
func TestCheckFileSettingsFindsThePathsOfTheServerAtTheEndOfAMergedList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, applied, inFile string
		written               bool
	}{
		{"one path", "/new", "HEAD:/extensions/x/share:/new", true},
		{"two paths in order", "/one:/two", "HEAD:/extensions/x/share:/one:/two", true},
		{"empty entries that CloudNativePG drops", "/one::/two:", "HEAD:/one:/two", true},
		{"the paths alone, without extension images", "/one:/two", "HEAD:/one:/two", true},
		{"the images of a major upgrade", "/one", "HEAD:/new-extensions/x/share:/one", true},
		{"the paths in another order", "/one:/two", "HEAD:/extensions/x/share:/two:/one", false},
		{"more paths after them, from before a change", "/one:/two", "HEAD:/one:/two:/three", false},
		{"one path of the two", "/one:/two", "HEAD:/extensions/x/share:/two", false},
		{"a path before them, from before a change", "/one:/two", "HEAD:/extensions/x/share:/zero:/one:/two", false},
		{"another first entry", "/one", "/extensions/x/share:/one", false},
	}

	for _, tt := range tests {
		for parameter, head := range map[string]string{
			"extension_control_path": "$system", "dynamic_library_path": "$libdir",
		} {
			rejected, written := CheckFileSettings(
				map[string]string{parameter: tt.applied},
				map[string]FileSetting{parameter: {Value: strings.Replace(tt.inFile, "HEAD", head, 1), Error: "bad"}},
			)

			assert.Equal(t, tt.written, written, "%s: %s", parameter, tt.name)
			if tt.written {
				assert.Equal(t, map[string]string{parameter: "bad"}, rejected, "%s: %s", parameter, tt.name)
			} else {
				assert.Empty(t, rejected, "%s: %s", parameter, tt.name)
			}
		}
	}

	_, written := CheckFileSettings(
		map[string]string{"work_mem": "16MB"},
		map[string]FileSetting{"work_mem": {Value: "8MB:16MB"}},
	)
	assert.False(t, written, "only a path list of CloudNativePG is merged")
}

// With extension images, an empty path list leaves only the entries of
// CloudNativePG in the file. Their error is not the server's, and a file with
// other entries is from before the change.
func TestCheckFileSettingsConfirmsAnEmptyMergedPathList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, applied, inFile string
		written               bool
	}{
		{"an empty list with extension images", "", "$system:/extensions/x/share", true},
		{"a list of empty entries with extension images", ":", "$system:/extensions/x/share", true},
		{"an empty list without extension images", "", "", true},
		{"a list of empty entries without extension images", ":", ":", true},
		{"a path from before the change", "", "$system:/extensions/x/share:/old", false},
		{"no entry yet", "", "-", false},
	}

	for _, tt := range tests {
		files := map[string]FileSetting{"extension_control_path": {Value: tt.inFile, Error: "bad"}}
		if tt.inFile == "-" {
			files = nil
		}

		rejected, written := CheckFileSettings(map[string]string{"extension_control_path": tt.applied}, files)

		assert.Equal(t, tt.written, written, tt.name)
		assert.Empty(t, rejected, tt.name)
	}
}

// CloudNativePG replaces temp_tablespaces and the standby slot lists whole
// with its own value when the cluster uses the matching feature. Without the
// feature, the file holds the value of the server as it is.
func TestCheckFileSettingsJudgesAReplacedListOnlyWhenTheFileHoldsTheServerValue(t *testing.T) {
	t.Parallel()

	for _, parameter := range []string{
		"temp_tablespaces", "synchronized_standby_slots", "pg_failover_slots.standby_slot_names",
	} {
		applied := map[string]string{parameter: "a, 'b'"}

		rejected, written := CheckFileSettings(
			applied,
			map[string]FileSetting{parameter: {Value: "a, 'b'", Error: "bad"}},
		)
		assert.True(t, written, parameter)
		assert.Equal(t, map[string]string{parameter: "bad"}, rejected, parameter)

		rejected, written = CheckFileSettings(applied, map[string]FileSetting{parameter: {Value: "cnpg", Error: "bad"}})
		assert.True(t, written, "%s: CloudNativePG replaced the value", parameter)
		assert.Empty(t, rejected, "%s: the error is about the value of CloudNativePG", parameter)

		_, written = CheckFileSettings(applied, map[string]FileSetting{})
		assert.False(t, written, "%s: the files do not set it yet", parameter)
	}
}

// One parameter whose files are not written yet must not hide what
// PostgreSQL did not apply of another one.
func TestCheckFileSettingsJudgesEachParameterOnItsOwn(t *testing.T) {
	t.Parallel()

	rejected, written := CheckFileSettings(
		map[string]string{"work_mem": "lots", "dynamic_library_path": "/one:/two"},
		map[string]FileSetting{
			"work_mem":             {Value: "lots", Error: "setting could not be applied"},
			"dynamic_library_path": {Value: "$libdir:/old"},
		},
	)

	assert.False(t, written)
	assert.Equal(t, map[string]string{"work_mem": "setting could not be applied"}, rejected)
}

func TestParametersNotCheckedConditionIsUnknown(t *testing.T) {
	t.Parallel()

	condition := ParametersNotCheckedCondition()

	assert.Equal(t, v1.ConditionParametersReady, condition.Type)
	assert.Equal(t, metav1.ConditionUnknown, condition.Status)
	assert.Equal(t, v1.ReasonParametersNotChecked, condition.Reason)
}
