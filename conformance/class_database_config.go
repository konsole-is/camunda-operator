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

package conformance

import (
	"errors"
	"fmt"
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// ClassConfig is the input of a run of the class checks. RunClass refuses a
// config that is not valid, and names each problem.
type ClassConfig struct {
	// Class is the name of the DatabaseServerClass under test. It must exist
	// when the run starts.
	Class string
	// Namespace is the namespace of the servers of the run. The run creates
	// it when it is missing, and then deletes it at the end.
	Namespace string
	// Server is the template of the one server of the run that starts a
	// database. Version is required, Class and DatabaseServerConfig stay
	// empty, and Suspend stays false. A run that does not skip
	// CLASS-RESTORE-SPAN or CLASS-RECOVERY needs PITR. BackupStorage names an
	// ObjectStorageConfig that the caller created in Namespace.
	Server v1.DatabaseServerSpec
	// SizeForm is the form of size that the class reads, and Server must set
	// it. Empty means that the class reads either form, and then
	// CLASS-SIZE-FORM skips itself.
	SizeForm SizeForm
	// Timeouts are the longest waits of the run.
	Timeouts ClassTimeouts
	// Skip names the checks that the run does not run. Only a skippable
	// check can be skipped, and each skip needs a reason.
	Skip []Skip
	// RESTConfig is the connection to the cluster of the run. Nil resolves as
	// Config.RESTConfig does.
	RESTConfig *rest.Config
}

var _ serverClassConfig[
	ClassConfig,
	*v1.DatabaseServer,
	*v1.DatabaseServerClass,
	*v1.DatabaseServerConfig,
] = ClassConfig{}

func (c ClassConfig) validate() error {
	var errs []error

	if c.Class == "" {
		errs = append(errs, errors.New("class is empty"))
	}

	if c.Namespace == "" {
		errs = append(errs, errors.New("namespace is empty"))
	}

	if c.Server.Class != "" || c.Server.DatabaseServerConfig != "" {
		errs = append(errs, errors.New(
			"the run sets server.class and server.databaseServerConfig, so leave them empty",
		))
	}

	if c.Server.Suspend {
		errs = append(errs, errors.New("set server.suspend to false: the run suspends the server itself"))
	}

	if c.Server.Version == "" {
		errs = append(errs, errors.New("server.version is empty, and CLASS-SERVER-READY needs the major version"))
	}

	errs = append(errs, sizeFormProblem(c.SizeForm, c.Server.Size))

	if c.Server.PITR == nil {
		for _, id := range []CheckID{ClassRestoreSpan, ClassRecovery} {
			if !c.skips(id) {
				errs = append(errs, fmt.Errorf("server.pitr is unset, and %s needs it: set it or skip the check", id))
			}
		}
	}

	errs = append(errs, c.Timeouts.validate())

	return errors.Join(errs...)
}

// skips says whether the config skips the check id. It does not say whether
// the skip is valid.
func (c ClassConfig) skips(id CheckID) bool {
	return slices.ContainsFunc(c.Skip, func(s Skip) bool { return s.ID == id })
}

func (c ClassConfig) settings() runSettings {
	return runSettings{
		Class:         c.Class,
		Namespace:     c.Namespace,
		Version:       c.Server.Version,
		SizeForm:      c.SizeForm,
		Size:          c.Server.Size,
		BackupStorage: c.Server.BackupStorage,
		Timeouts:      c.Timeouts,
		Skip:          c.Skip,
		RESTConfig:    c.RESTConfig,
	}
}

func (c ClassConfig) withTimeoutDefaults() ClassConfig {
	c.Timeouts = c.Timeouts.withDefaults()
	return c
}

func (c ClassConfig) templateServer(
	meta metav1.ObjectMeta,
	class, contract string,
	size *v1.ServerSize,
) *v1.DatabaseServer {
	spec := *c.Server.DeepCopy()
	spec.Class = class
	spec.DatabaseServerConfig = contract
	spec.Size = size.DeepCopy()

	return &v1.DatabaseServer{ObjectMeta: meta, Spec: spec}
}

func (ClassConfig) kind() serverClassKind[*v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig] {
	return databaseKind{}
}
