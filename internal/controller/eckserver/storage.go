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

package eckserver

import (
	"context"
	"fmt"

	esv1 "github.com/elastic/cloud-on-k8s/v3/pkg/apis/elasticsearch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/components/eck"
)

const (
	// eventReasonStorageShrinkIgnored is the Warning event for a storage.size
	// below the size of a data volume that is already there. The volume keeps
	// its size, because Elasticsearch data volumes cannot be reduced in place.
	eventReasonStorageShrinkIgnored = "StorageShrinkIgnored"
	// eventReasonStorageClassChangeIgnored is the Warning event for a
	// StorageClass that the data volume claim of the applied ECK resource does
	// not take.
	eventReasonStorageClassChangeIgnored = "StorageClassChangeIgnored"
)

const (
	// eventActionResize is the action of the events about the size of the
	// data volumes.
	eventActionResize = "Resize"
	// eventActionApply is the action of the events about the class of the
	// data volumes.
	eventActionApply = "Apply"
)

// dataVolumes are the data volumes that the server has: one entry per data
// PersistentVolumeClaim that reports a capacity, sorted by name, and the spec
// of the data claim and the requested storage annotations of the applied ECK
// resource when that resource exists. requestedClass is nil when the resource
// has no requested class annotation. foreign is true for a resource that
// another owner controls.
type dataVolumes struct {
	volumes        []v1.VolumeStatus
	applied        *corev1.PersistentVolumeClaimSpec
	requested      string
	requestedClass *string
	foreign        bool
}

// largest returns the largest of the claim capacities and the applied claim
// size, or nil when neither exists. It is the size that a rendered claim must
// not go below.
func (d dataVolumes) largest() *resource.Quantity {
	var largest *resource.Quantity
	if d.applied != nil {
		if size, ok := d.applied.Resources.Requests[corev1.ResourceStorage]; ok {
			largest = &size
		}
	}
	for i := range d.volumes {
		if largest == nil || d.volumes[i].Capacity.Cmp(*largest) > 0 {
			largest = &d.volumes[i].Capacity
		}
	}

	return largest
}

// requestedSize returns the requested storage size that the applied ECK
// resource carries, or nil when there is no resource or it carries none.
func (d dataVolumes) requestedSize() *resource.Quantity {
	requested, err := resource.ParseQuantity(d.requested)
	if err != nil {
		return nil
	}

	return &requested
}

// requestApplied reports whether the applied ECK resource already carries
// size as its requested storage size.
func (d dataVolumes) requestApplied(size resource.Quantity) bool {
	requested := d.requestedSize()
	return requested != nil && requested.Cmp(size) == 0
}

func (d dataVolumes) classRequestApplied(class *string) bool {
	return ptr.Equal(d.requestedClass, class)
}

// dataVolumes lists the data volumes of server. ECK labels the claims with the
// name of the ECK resource.
func (r *Reconciler) dataVolumes(ctx context.Context, server *v1.SearchServer) (dataVolumes, error) {
	var claims corev1.PersistentVolumeClaimList
	if err := r.List(
		ctx, &claims,
		client.InNamespace(server.Namespace),
		client.MatchingLabels{eck.ECKClusterNameLabel: eck.ElasticsearchName(server)},
	); err != nil {
		return dataVolumes{}, fmt.Errorf("listing data volume claims of %q: %w", server.Name, err)
	}

	volumes := dataVolumes{volumes: eck.DataVolumes(claims.Items)}

	// Read live: a cache that missed the last apply holds an old request, and
	// the clamp reports the same shrink again.
	var es esv1.Elasticsearch
	key := client.ObjectKey{Namespace: server.Namespace, Name: eck.ElasticsearchName(server)}
	if err := r.APIReader.Get(ctx, key, &es); err != nil {
		// The claims count on their own during suspension, when the ECK
		// resource is deleted and the volumes stay.
		if apierrors.IsNotFound(err) {
			return volumes, nil
		}

		return dataVolumes{}, fmt.Errorf("reading applied Elasticsearch %q: %w", key.Name, err)
	}
	volumes.applied = eck.AppliedDataClaim(&es)
	volumes.requested = es.Annotations[eck.RequestedStorageSizeAnnotation]
	if class, ok := es.Annotations[eck.RequestedStorageClassAnnotation]; ok {
		volumes.requestedClass = &class
	}
	volumes.foreign = metav1.GetControllerOf(&es) != nil && !metav1.IsControlledBy(&es, server)

	return volumes, nil
}

// keepAppliedStorageSize keeps in values the size of the largest data volume
// in volumes when values.StorageSize is below it, because Elasticsearch data
// volumes cannot be reduced in place. Admission refuses a lower storage.size,
// so this covers a volume that grew outside the spec, and a new server of the
// same name on retained volumes that are larger than its storage.size. It
// records a Warning
// event while the applied ECK resource does not carry the request, except
// while the server is suspended or the resource has another owner. It returns
// the size for the requested size annotation.
func (r *Reconciler) keepAppliedStorageSize(
	server *v1.SearchServer,
	values *eck.Resolved,
	volumes dataVolumes,
) *resource.Quantity {
	requested := values.StorageSize.DeepCopy()
	largest := volumes.largest()
	if largest == nil || requested.Cmp(*largest) >= 0 {
		return &requested
	}
	values.StorageSize = largest.DeepCopy()

	// A resource that another owner controls never takes the request.
	if volumes.foreign || volumes.requestApplied(requested) {
		return &requested
	}

	// A suspension can be cancelled before it deletes the resource. The
	// resource then keeps its old request, so the next reconcile records the
	// event.
	if values.Suspend {
		return volumes.requestedSize()
	}

	r.EventRecorder.Eventf(
		server,
		nil,
		corev1.EventTypeWarning,
		eventReasonStorageShrinkIgnored,
		eventActionResize,
		"storage.size %s is below the size %s of the existing data volume. The volume keeps %s, "+
			"because an Elasticsearch data volume cannot become smaller",
		&requested,
		largest,
		largest,
	)

	return &requested
}

// keepAppliedStorageClass keeps in values the class of the data volume claim
// of the applied ECK resource. storage.className can be set once while it is
// unset and cannot change after that, but the storageClassName of the
// settings can change at any time. It records a Warning event while that
// resource does not carry the request, except while the server is suspended
// or the resource has another owner. It returns the class for the requested
// class annotation.
func (r *Reconciler) keepAppliedStorageClass(
	server *v1.SearchServer,
	values *eck.Resolved,
	volumes dataVolumes,
) *string {
	requested := values.StorageClassName
	if volumes.applied == nil || ptr.Equal(volumes.applied.StorageClassName, requested) {
		return requested
	}
	// The ECK validation webhook refuses every change of a claim except its
	// storage request.
	values.StorageClassName = volumes.applied.StorageClassName

	// A resource that another owner controls never takes the request.
	if volumes.foreign || volumes.classRequestApplied(requested) {
		return requested
	}

	// A suspension can be cancelled before it deletes the resource. The
	// resource then keeps its old request, so the next reconcile records the
	// event.
	if values.Suspend {
		return volumes.requestedClass
	}

	r.EventRecorder.Eventf(
		server,
		nil,
		corev1.EventTypeWarning,
		eventReasonStorageClassChangeIgnored,
		eventActionApply,
		"%s %s",
		classNotApplied(requested),
		classKept(volumes.applied.StorageClassName),
	)

	return requested
}

// classNotApplied says that the data volumes do not get the StorageClass
// requested, where nil requests the default StorageClass.
func classNotApplied(requested *string) string {
	if requested == nil {
		return "The change to the default StorageClass is not applied."
	}

	return fmt.Sprintf("The StorageClass %q is not applied.", *requested)
}

// classKept says which StorageClass the data volumes keep, from the class
// applied on the claim of the ECK resource, where nil names no class.
func classKept(applied *string) string {
	if applied == nil {
		return "The data volumes keep the default StorageClass that they got when they were created, " +
			"because ECK cannot change it"
	}

	return fmt.Sprintf(
		"The data volume claim of the Elasticsearch resource keeps the StorageClass %q, because ECK cannot change it",
		*applied,
	)
}
