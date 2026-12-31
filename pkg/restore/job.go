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

package restore

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/konsole-is/camunda-operator/pkg/camundaconfig"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/labels"
)

const (
	// RestoreEntrypoint is the standalone restore application of the Camunda
	// distribution (Camunda 8.9 restore guides). It ships in the broker image,
	// so a restore runs the version of the brokers.
	RestoreEntrypoint = "/usr/local/camunda/bin/restore"
	// noRetries is the backoff limit of the per-broker Jobs. The restore
	// application refuses a non-empty data directory, so a second pod finds
	// what the first one wrote and fails for the wrong reason.
	noRetries = int32(0)
)

// JobInput is everything the restore Job of one broker renders from.
type JobInput struct {
	// Target holds the live broker StatefulSet that the Job mirrors.
	Target *Target
	// Owner is the restore resource. Its namespace gives the Job its
	// namespace. BuildJob sets no owner reference: set the controller
	// reference before you create the Job, or deleting the restore leaves the
	// Jobs behind.
	Owner client.Object
	// OwnerLabel is the owner label of the restore kind, from pkg/labels, for
	// example labels.PointInTimeRestore.
	OwnerLabel labels.Owner
	// Ordinal is the broker this Job restores. It becomes the node id and
	// selects the data volume.
	Ordinal int32
	// Args are the arguments of the restore application: --backupId on the
	// Elasticsearch path, --to on the point-in-time path, and none on the
	// relational path.
	Args []string
}

// BuildJob renders the Job that runs the restore application for one broker.
// The pod reuses the broker container, volumes and trust store of the live
// StatefulSet, so the restore application reads the configuration and the
// credentials that the brokers use. The Job never retries its pod.
//
// BuildJob returns an error for an incomplete target, an ordinal outside the
// broker count, a nil owner, an OwnerLabel of no restore kind or with no
// name, and an owner that OwnerLabel does not name.
//
// Create the Job once, then read it by JobName. The pod template of a Job is
// immutable, so a second apply after the StatefulSet changed fails validation.
func BuildJob(in JobInput) (*batchv1.Job, error) {
	if err := in.Target.complete(); err != nil {
		return nil, fmt.Errorf("building the restore Job of broker %d: %w", in.Ordinal, err)
	}
	if in.Ordinal < 0 || in.Ordinal >= in.Target.Brokers {
		return nil, fmt.Errorf(
			"building the restore Job of broker %d: the cluster runs %d brokers",
			in.Ordinal, in.Target.Brokers,
		)
	}

	name := JobName(in.OwnerLabel, in.Ordinal)
	if isNil(in.Owner) || name == "" {
		return nil, fmt.Errorf(
			"building the restore Job of broker %d: the input names no restore owner", in.Ordinal,
		)
	}
	// Two different resources here put the Job under the name of one restore
	// in the namespace of the other, where no controller looks for it. The
	// label carries the bounded name, so the object name is bounded too.
	if labels.BoundedName(in.Owner.GetName(), validation.LabelValueMaxLength) != in.OwnerLabel.Name {
		return nil, fmt.Errorf(
			"building the restore Job of broker %d: the owner is %q but the owner label names %q",
			in.Ordinal, in.Owner.GetName(), in.OwnerLabel.Name,
		)
	}

	managed := JobLabels(in.OwnerLabel, in.Target.ClusterName)

	// The pod keeps the other labels of its broker, so a placement rule that
	// selects the brokers by one of those counts this pod too.
	podLabels := labels.Merge(brokerPodLabels(in.Target.StatefulSet, in.Ordinal), managed)

	pod := *in.Target.StatefulSet.Spec.Template.Spec.DeepCopy()
	pod.RestartPolicy = corev1.RestartPolicyNever
	pod.Containers = []corev1.Container{restoreContainer(in)}
	// The trust store container stays: it fills a volume that the restore
	// container mounts, and without it the restore cannot reach the backup
	// store over TLS.
	pod.InitContainers = keepTrustStore(pod.InitContainers)
	// A rule can select some of the brokers only.
	for ordinal := range in.Target.Brokers {
		broker := brokerPodLabels(in.Target.StatefulSet, ordinal)
		placeLikeBrokers(&pod, broker, labels.Merge(broker, managed, jobPodLabels))
	}
	pod.Volumes = append(
		slices.Clone(pod.Volumes),
		corev1.Volume{
			Name: components.DataVolumeName,
			VolumeSource: corev1.VolumeSource{
				PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
					ClaimName: in.Target.claimName(in.Ordinal),
				},
			},
		},
	)

	return &batchv1.Job{
		TypeMeta: metav1.TypeMeta{APIVersion: "batch/v1", Kind: "Job"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: in.Owner.GetNamespace(),
			Labels:    managed,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: new(noRetries),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      podLabels,
					Annotations: maps.Clone(in.Target.StatefulSet.Spec.Template.Annotations),
				},
				Spec: pod,
			},
		},
	}, nil
}

// jobKindInfixes are the CRD short names. Two restores of different kinds and
// the same name can live in one namespace, so the kind is part of a Job name.
var jobKindInfixes = map[string]string{
	labels.LogicalRestoreSearchKey: "lrsearch",
	labels.LogicalRestoreRDBMSKey:  "lrrdbms",
	labels.PointInTimeRestoreKey:   "pitr",
}

// JobName returns the name of the restore Job of one broker:
// <restore>-<kind>-<ordinal>, where kind is the short name of the restore
// CRD, for example pitr. The name depends on the owner and the ordinal alone.
//
// Build the owner with the constructor of its kind in pkg/labels. A long
// restore name is bounded to a DNS label, and two long names still get two
// Job names.
//
// JobName returns the empty string for an owner of another kind, an owner
// without a name, and a negative ordinal.
func JobName(owner labels.Owner, ordinal int32) string {
	kind, known := jobKindInfixes[owner.Key]
	if !known || owner.Name == "" || ordinal < 0 {
		return ""
	}

	suffix := "-" + kind + "-" + strconv.FormatInt(int64(ordinal), 10)

	return labels.BoundedName(owner.Name, validation.DNS1123LabelMaxLength-len(suffix)) + suffix
}

// isNil also catches a typed nil pointer, which is not equal to nil inside an
// interface.
func isNil(obj client.Object) bool {
	if obj == nil {
		return true
	}

	value := reflect.ValueOf(obj)

	return value.Kind() == reflect.Pointer && value.IsNil()
}

// JobLabels returns the operator labels of a restore Job and its pods: the
// owner, the restore component, the operator as manager, and the cluster.
//
// Do not build these labels by hand. A restore name or a cluster name longer
// than 63 characters is bounded in the label value.
func JobLabels(owner labels.Owner, cluster string) map[string]string {
	managed := labels.Managed(owner, ComponentRestore)
	managed[labels.ClusterKey] = labels.OwnerName(cluster)

	return managed
}

// restoreContainer drops the node-id shell wrapper of the broker: a Job pod
// has a random host name, so the ordinal cannot come from the host name. The
// restore application is a one-shot process, so it carries no probe.
func restoreContainer(in JobInput) corev1.Container {
	// Target.Broker points into the StatefulSet of the target. A shallow
	// clone shares the pointers inside a mount or an environment source.
	broker := in.Target.Broker.DeepCopy()

	env := overrideEnv(
		broker.Env,
		corev1.EnvVar{
			Name:  camundaconfig.KeyClusterNodeID.Env(),
			Value: strconv.FormatInt(int64(in.Ordinal), 10),
		},
		corev1.EnvVar{
			Name:  camundaconfig.EnvSpringProfilesActive,
			Value: camundaconfig.ProfileRestore,
		},
	)

	return corev1.Container{
		Name:            ComponentRestore,
		Image:           broker.Image,
		Command:         []string{RestoreEntrypoint},
		Args:            slices.Clone(in.Args),
		Env:             env,
		EnvFrom:         broker.EnvFrom,
		Resources:       broker.Resources,
		VolumeMounts:    broker.VolumeMounts,
		SecurityContext: broker.SecurityContext,
	}
}

// overrideEnv replaces a broker variable of the same name, so the restore
// cannot read the broker value by accident.
func overrideEnv(broker []corev1.EnvVar, overrides ...corev1.EnvVar) []corev1.EnvVar {
	env := make([]corev1.EnvVar, 0, len(broker)+len(overrides))
	env = append(env, broker...)

	for _, override := range overrides {
		at := slices.IndexFunc(env, func(e corev1.EnvVar) bool { return e.Name == override.Name })
		if at < 0 {
			env = append(env, override)

			continue
		}
		env[at] = override
	}

	return env
}

// brokerPodLabels returns the labels of the broker pod with the given ordinal,
// with the labels that Kubernetes sets on a pod of a StatefulSet.
func brokerPodLabels(brokers *appsv1.StatefulSet, ordinal int32) map[string]string {
	index := strconv.Itoa(int(ordinal))

	return labels.Merge(brokers.Spec.Template.Labels, map[string]string{
		appsv1.StatefulSetPodNameLabel:  brokers.Name + "-" + index,
		appsv1.PodIndexLabel:            index,
		appsv1.StatefulSetRevisionLabel: brokers.Status.UpdateRevision,
	})
}

func keepTrustStore(containers []corev1.Container) []corev1.Container {
	for _, c := range containers {
		if c.Name == components.InitContainerTrustStore {
			return []corev1.Container{*c.DeepCopy()}
		}
	}

	return nil
}

// jobPodLabels holds the labels that Kubernetes sets on the pod of a Job. Their
// values are empty here, because Kubernetes sets another value for each Job.
var jobPodLabels = map[string]string{
	batchv1.JobNameLabel:       "",
	batchv1.ControllerUidLabel: "",
	"job-name":                 "",
	"controller-uid":           "",
}

// placeLikeBrokers makes each placement rule of pod count the restore pods if
// and only if it counts the brokers. Without it, the recreated volumes can land
// where the brokers cannot start: with a WaitForFirstConsumer storage class, a
// volume binds where its restore pod runs.
//
// The scheduler does not count a pod that completed, so the rules hold only
// between restore pods that run at the same time. pod must share no rule with
// the StatefulSet.
func placeLikeBrokers(pod *corev1.PodSpec, brokerLabels, restoreLabels map[string]string) {
	for i := range pod.TopologySpreadConstraints {
		constraint := &pod.TopologySpreadConstraints[i]
		constraint.MatchLabelKeys = resolveMatchKeys(
			constraint.LabelSelector, constraint.MatchLabelKeys, metav1.LabelSelectorOpIn, brokerLabels, restoreLabels,
		)
		constraint.LabelSelector = selectRestorePodsAsBrokers(constraint.LabelSelector, brokerLabels, restoreLabels)
	}

	placeTerm := func(term *corev1.PodAffinityTerm) {
		term.MatchLabelKeys = resolveMatchKeys(
			term.LabelSelector, term.MatchLabelKeys, metav1.LabelSelectorOpIn, brokerLabels, restoreLabels,
		)
		term.MismatchLabelKeys = resolveMatchKeys(
			term.LabelSelector, term.MismatchLabelKeys, metav1.LabelSelectorOpNotIn, brokerLabels, restoreLabels,
		)
		term.LabelSelector = selectRestorePodsAsBrokers(term.LabelSelector, brokerLabels, restoreLabels)
	}
	placeTerms := func(required []corev1.PodAffinityTerm, preferred []corev1.WeightedPodAffinityTerm) {
		for i := range required {
			placeTerm(&required[i])
		}
		for i := range preferred {
			placeTerm(&preferred[i].PodAffinityTerm)
		}
	}
	if pod.Affinity == nil {
		return
	}
	if rules := pod.Affinity.PodAffinity; rules != nil {
		placeTerms(
			rules.RequiredDuringSchedulingIgnoredDuringExecution,
			rules.PreferredDuringSchedulingIgnoredDuringExecution,
		)
	}
	if rules := pod.Affinity.PodAntiAffinity; rules != nil {
		placeTerms(
			rules.RequiredDuringSchedulingIgnoredDuringExecution,
			rules.PreferredDuringSchedulingIgnoredDuringExecution,
		)
	}
}

// resolveMatchKeys returns the keys of a broker rule that mean the same on a
// restore pod. Kubernetes takes the value of such a key from the pod that it
// places, and it ignores a key that the pod does not have. A key with another
// value on the brokers goes into selector, with that value and operator.
func resolveMatchKeys(
	selector *metav1.LabelSelector,
	keys []string,
	operator metav1.LabelSelectorOperator,
	brokerLabels, restoreLabels map[string]string,
) []string {
	// Kubernetes refuses these keys on a rule without a selector.
	if selector == nil {
		return keys
	}

	var same []string
	for _, key := range keys {
		value, onBroker := brokerLabels[key]
		restoreValue, onRestore := restoreLabels[key]
		switch {
		case onBroker && value != restoreValue:
			selector.MatchExpressions = append(selector.MatchExpressions, metav1.LabelSelectorRequirement{
				Key: key, Operator: operator, Values: []string{value},
			})
		case onBroker || !onRestore:
			same = append(same, key)
		}
	}

	return same
}

// selectRestorePodsAsBrokers returns a selector for the pods of selector that
// has the pods with the labels restoreLabels if and only if it has the brokers.
// restoreLabels must hold each key of brokerLabels.
func selectRestorePodsAsBrokers(
	selector *metav1.LabelSelector,
	brokerLabels, restoreLabels map[string]string,
) *metav1.LabelSelector {
	parsed, err := metav1.LabelSelectorAsSelector(selector)
	if err != nil {
		return selector
	}
	hasBrokers := parsed.Matches(k8slabels.Set(brokerLabels))
	if hasBrokers == parsed.Matches(k8slabels.Set(restoreLabels)) {
		return selector
	}
	if !hasBrokers {
		narrower := selector.DeepCopy()
		narrower.MatchExpressions = append(narrower.MatchExpressions, metav1.LabelSelectorRequirement{
			Key: labels.ComponentKey, Operator: metav1.LabelSelectorOpNotIn, Values: []string{ComponentRestore},
		})

		return narrower
	}

	wider := selector.DeepCopy()
	for _, key := range slices.Sorted(maps.Keys(selector.MatchLabels)) {
		value := selector.MatchLabels[key]
		if value == restoreLabels[key] {
			continue
		}
		delete(wider.MatchLabels, key)
		wider.MatchExpressions = append(wider.MatchExpressions, metav1.LabelSelectorRequirement{
			Key: key, Operator: metav1.LabelSelectorOpIn, Values: []string{value},
		})
	}

	var expressions []metav1.LabelSelectorRequirement
	for _, expression := range wider.MatchExpressions {
		value, found := restoreLabels[expression.Key]
		switch expression.Operator {
		case metav1.LabelSelectorOpIn:
			if !slices.Contains(expression.Values, value) {
				expression.Values = append(expression.Values, value)
			}
		case metav1.LabelSelectorOpNotIn:
			expression.Values = slices.DeleteFunc(expression.Values, func(v string) bool { return found && v == value })
			if len(expression.Values) == 0 {
				continue
			}
		case metav1.LabelSelectorOpDoesNotExist:
			if found {
				continue
			}
		}
		expressions = append(expressions, expression)
	}
	// An empty selector counts no pod in a topology spread constraint.
	if len(wider.MatchLabels) == 0 && len(expressions) == 0 {
		expressions = []metav1.LabelSelectorRequirement{
			{Key: "camunda.io/on-no-pod", Operator: metav1.LabelSelectorOpDoesNotExist},
		}
	}
	wider.MatchExpressions = expressions

	return wider
}

// JobSelector returns the labels that select the Jobs that BuildJob renders for
// one restore and their pods, for a List and for podstate.Stuck.
func JobSelector(owner labels.Owner) map[string]string {
	return labels.Discovery(owner, ComponentRestore)
}
