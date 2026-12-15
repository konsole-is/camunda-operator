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

package adapter

import (
	"k8s.io/apimachinery/pkg/api/resource"

	pluginsv1alpha1 "github.com/konsole-is/camunda-operator/api/plugins/v1alpha1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// KeepLiveServer returns the class and the storage to apply for a server
// whose live class and storage are liveClass and liveStorage. It keeps each
// live value that the API server does not let change: the class, the storage
// class once set, and a storage size that is larger or that storage does not
// set. It returns a summary item for each value that it kept over the asked
// one. The storage is nil when storage is nil and nothing of liveStorage is
// kept.
func KeepLiveServer(
	class string,
	storage *v1.ServerStorage,
	liveClass string,
	liveStorage *v1.ServerStorage,
) (string, *v1.ServerStorage, []pluginsv1alpha1.SummaryItem) {
	var warnings []pluginsv1alpha1.SummaryItem

	class, kept := KeepLiveClass(class, liveClass)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	asked := LiveStorage(storage)
	live := LiveStorage(liveStorage)

	asked.ClassName, kept = KeepLiveStorageClass(asked.ClassName, live.ClassName)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	asked.Size, kept = KeepLiveServerStorageSize(asked.Size, live.Size)
	if kept != nil {
		warnings = append(warnings, *kept)
	}

	if storage == nil && asked.ClassName == nil && asked.Size == nil {
		return class, nil, warnings
	}

	return class, &asked, warnings
}

// LiveStorage returns the storage of a live server, or empty storage when
// storage is nil. The result shares memory with storage.
func LiveStorage(storage *v1.ServerStorage) v1.ServerStorage {
	if storage == nil {
		return v1.ServerStorage{}
	}

	return *storage
}

// KeepLiveClass returns the class to apply for a server whose live
// class is live, which cannot change. An empty live, or an asked class equal
// to it, returns asked and no item. Otherwise it returns live and the summary
// item that says why asked is not used.
func KeepLiveClass(asked, live string) (string, *pluginsv1alpha1.SummaryItem) {
	if live == "" || asked == live {
		return asked, nil
	}

	return live, &pluginsv1alpha1.SummaryItem{
		Label:    "Class",
		Value:    "class " + asked + " is not used: the server keeps the class " + live + ", which cannot change",
		Severity: pluginsv1alpha1.SeverityWarning,
	}
}

// KeepLiveStorageClass returns the storage class to apply for a server whose
// live storage class is live, which cannot change once set. A nil live, or an
// asked class equal to it, returns asked and no item. Otherwise it returns
// live and the summary item that says why asked is not used.
func KeepLiveStorageClass(asked, live *string) (*string, *pluginsv1alpha1.SummaryItem) {
	if live == nil || (asked != nil && *asked == *live) {
		return asked, nil
	}

	value := "the storage class is not removed"
	if asked != nil {
		value = "storage class " + *asked + " is not used"
	}

	return new(*live), &pluginsv1alpha1.SummaryItem{
		Label:    "Storage class",
		Value:    value + ": the server keeps the storage class " + *live + ", which cannot change once set",
		Severity: pluginsv1alpha1.SeverityWarning,
	}
}

// KeepLiveServerStorageSize returns the storage size to apply for a server
// whose live storage size is live, which cannot decrease and cannot be
// removed once set. A nil asked under a set live, or an asked smaller than
// live, returns live and the summary item that says why asked is not used.
// Otherwise it returns asked and no item.
func KeepLiveServerStorageSize(asked, live *resource.Quantity) (*resource.Quantity, *pluginsv1alpha1.SummaryItem) {
	if live == nil || (asked != nil && asked.Cmp(*live) >= 0) {
		return asked, nil
	}

	kept := live.DeepCopy()
	if asked == nil {
		return &kept, &pluginsv1alpha1.SummaryItem{
			Label: "Storage size",
			Value: "the storage size is not removed: the server keeps the storage size " + kept.String() +
				", which cannot be removed once set",
			Severity: pluginsv1alpha1.SeverityWarning,
		}
	}

	return &kept, &pluginsv1alpha1.SummaryItem{
		Label:    "Storage size",
		Value:    "Storage size " + asked.String() + " is smaller than " + kept.String() + ", kept " + kept.String(),
		Severity: pluginsv1alpha1.SeverityWarning,
	}
}
