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

package eck

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
	"github.com/konsole-is/camunda-operator/pkg/refindex"
	"github.com/konsole-is/camunda-operator/pkg/serverclass"
)

const (
	// ControllerName is the class controller identifier of the ECK
	// controller: the value of spec.controller of each class that it serves.
	ControllerName = "camunda.io/eck"
	// ShippedClass is the name of the class that the operator creates at its
	// start when it does not exist.
	ShippedClass = "eck"
	// ShippedSettings is the name of the ECKSettings that the shipped class
	// points to. The operator creates it with the class.
	ShippedSettings = "default"
	// SettingsKind is the kind that the parametersRef of an ECK class names,
	// in the group of providersv1.
	SettingsKind = "ECKSettings"
)

// servedEngine is the one search engine that ECK runs. The ECK packages are
// the place that can name an engine, so CheckEngine compares with it.
const servedEngine = v1.SearchEngineElasticsearch

// Controller is the class controller of ECK: it serves SearchServerClasses
// whose spec.controller is ControllerName, with ECKSettings, and their
// SearchServers.
var Controller = serverclass.Controller{
	Name:     ControllerName,
	Settings: schema.GroupKind{Group: providersv1.GroupVersion.Group, Kind: SettingsKind},
	Classes: serverclass.Classes{
		New:  func() client.Object { return &v1.SearchServerClass{} },
		List: func() client.ObjectList { return &v1.SearchServerClassList{} },
		Of: func(o client.Object) (serverclass.Class, bool) {
			class, ok := o.(*v1.SearchServerClass)
			if !ok {
				return serverclass.Class{}, false
			}
			return ClassOf(class), true
		},
	},
	Servers: serverclass.Servers{
		New:     func() client.Object { return &v1.SearchServer{} },
		List:    func() client.ObjectList { return &v1.SearchServerList{} },
		Field:   refindex.SearchServerClassField,
		ClassOf: refindex.SearchServerClass,
	},
}

// AcceptClass returns the settings of a class of the ECK controller when the
// controller accepts the class. A class that it does not accept returns a
// *conditions.PreCheckFailure: the failures of ResolveSettings, or reason
// v1.ReasonInvalidSizes when a size offer fails serversize.Check. Any other
// error is a failed read. A server reads only the settings, so it resolves
// them with ResolveSettings and does not depend on the offers.
func AcceptClass(
	ctx context.Context,
	r client.Reader,
	class serverclass.Class,
) (*providersv1.ECKSettingsSpec, error) {
	settings, err := ResolveSettings(ctx, r, class)
	if err != nil {
		return nil, err
	}

	if failure := class.CheckSizes(); failure != nil {
		return nil, failure
	}

	return settings, nil
}

// ClassOf returns what a class controller reads of class.
func ClassOf(class *v1.SearchServerClass) serverclass.Class {
	return serverclass.Class{
		Controller:    class.Spec.Controller,
		ParametersRef: class.Spec.ParametersRef,
		Sizes:         class.Spec.Sizes,
	}
}

// ResolveSettings returns the settings that class points to. A class with no
// parametersRef has none. A reference to another group or kind, or a
// settings object that does not exist, returns a *conditions.PreCheckFailure
// with reason v1.ReasonInvalidParameters. Any other error is a failed read.
func ResolveSettings(
	ctx context.Context,
	r client.Reader,
	class serverclass.Class,
) (*providersv1.ECKSettingsSpec, error) {
	var settings providersv1.ECKSettings
	found, err := Controller.ReadSettings(ctx, r, class, &settings)
	if err != nil || !found {
		return nil, err
	}

	return &settings.Spec, nil
}

// CheckEngine returns a failure with reason v1.ReasonEngineNotServed when the
// class of spec cannot run the engine of spec, or nil when it can. Every class
// of the ECK controller runs only elasticsearch.
func CheckEngine(spec v1.SearchServerSpec) *conditions.PreCheckFailure {
	if spec.Engine == servedEngine {
		return nil
	}

	return &conditions.PreCheckFailure{
		Reason: v1.ReasonEngineNotServed,
		Message: "the class " + spec.Class + " serves the engine " + string(servedEngine) +
			", and the server asks for " + string(spec.Engine),
	}
}
