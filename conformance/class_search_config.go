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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// SearchClassConfig is the input of a run of the search class checks.
// RunSearchClass refuses a config that is not valid, and names each problem.
type SearchClassConfig struct {
	// Class is the name of the SearchServerClass under test. It must exist
	// when the run starts.
	Class string
	// Namespace is the namespace of the servers of the run. The run creates
	// it when it is missing, and then deletes it at the end.
	Namespace string
	// Server is the template of the one server of the run that starts a
	// search engine. Version and Engine are required, Class and SearchConfig
	// stay empty, and Suspend stays false. BackupStorage names an
	// ObjectStorageConfig that the caller created in Namespace. Without it,
	// SEARCH-CLASS-SNAPSHOT-REPOSITORY skips itself.
	Server v1.SearchServerSpec
	// SizeForm is the form of size that the class reads, and Server must set
	// it. Empty means that the class reads either form, and then
	// SEARCH-CLASS-SIZE-FORM skips itself.
	SizeForm SizeForm
	// Timeouts are the longest waits of the run. A search run does not use
	// Recovery, because the search class checks have no recovery check.
	Timeouts ClassTimeouts
	// Skip names the checks that the run does not run. Only a skippable
	// check can be skipped, and each skip needs a reason.
	Skip []Skip
	// RESTConfig is the connection to the cluster of the run. Nil resolves as
	// Config.RESTConfig does.
	RESTConfig *rest.Config
}

var _ serverClassConfig[
	SearchClassConfig,
	*v1.SearchServer,
	*v1.SearchServerClass,
	*v1.SearchConfig,
] = SearchClassConfig{}

func (c SearchClassConfig) validate() error {
	var errs []error

	if c.Class == "" {
		errs = append(errs, errors.New("class is empty"))
	}

	if c.Namespace == "" {
		errs = append(errs, errors.New("namespace is empty"))
	}

	if c.Server.Class != "" || c.Server.SearchConfig != "" {
		errs = append(errs, errors.New("the run sets server.class and server.searchConfig, so leave them empty"))
	}

	if c.Server.Suspend {
		errs = append(errs, errors.New("set server.suspend to false: the run suspends the server itself"))
	}

	if c.Server.Version == "" {
		errs = append(errs, errors.New("server.version is empty, and SEARCH-CLASS-SERVER-READY needs the version"))
	}

	if c.Server.Engine == "" {
		errs = append(errs, errors.New("server.engine is empty, and the API server refuses a SearchServer without it"))
	}

	errs = append(errs, sizeFormProblem(c.SizeForm, c.Server.Size), c.Timeouts.validate())

	return errors.Join(errs...)
}

func (c SearchClassConfig) settings() runSettings {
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

func (c SearchClassConfig) withTimeoutDefaults() SearchClassConfig {
	c.Timeouts = c.Timeouts.withDefaults()
	return c
}

func (c SearchClassConfig) templateServer(
	meta metav1.ObjectMeta,
	class, contract string,
	size *v1.ServerSize,
) *v1.SearchServer {
	spec := *c.Server.DeepCopy()
	spec.Class = class
	spec.SearchConfig = contract
	spec.Size = size

	return &v1.SearchServer{ObjectMeta: meta, Spec: spec}
}

func (SearchClassConfig) kind() serverClassKind[*v1.SearchServer, *v1.SearchServerClass, *v1.SearchConfig] {
	return searchKind{}
}
