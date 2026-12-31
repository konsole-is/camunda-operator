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
	"flag"
	"strings"
	"testing"

	"github.com/sourcehawk/operator-component-framework/pkg/testing/golden"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8slabels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/camundacluster"
	"github.com/konsole-is/camunda-operator/pkg/labels"
	"github.com/konsole-is/camunda-operator/pkg/scheduling"
)

// updateGolden refreshes the golden manifests with the rendered output:
// go test ./pkg/restore/ -run Golden -update-golden
var updateGolden = flag.Bool("update-golden", false, "update golden files")

// jobPreview adapts the built Job to the golden previewer.
type jobPreview struct{ input JobInput }

func (p jobPreview) Preview() (client.Object, error) { return BuildJob(p.input) }

// The fixture restore that every case renders from: its name, the name its
// Jobs derive, and the argument that the restore application takes.
const (
	restoreName = "my-cluster-pitr"
	restoreJob0 = "my-cluster-pitr-pitr-0"
	restoreArg  = "--to=2026-07-30T14:30:00Z"
)

func pointInTimeRestore() *v1.PointInTimeRestore {
	return &v1.PointInTimeRestore{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-cluster-pitr",
			Namespace: "ns",
			UID:       "1c7d4e6f-2a3b-4c5d-8e9f-0a1b2c3d4e5f",
		},
		Spec: v1.PointInTimeRestoreSpec{ClusterRef: v1.ClusterRef{Name: "my-cluster"}},
	}
}

// richTarget is the fixture target with everything a real broker pod carries:
// extra volumes and mounts, resources, a security context, scheduling, and an
// image pull secret. The Job must mirror all of it.
func richTarget() *Target {
	target := targetFixture()
	pod := &target.StatefulSet.Spec.Template.Spec

	target.StatefulSet.Status.UpdateRevision = "my-cluster-zeebe-5d7f"
	target.StatefulSet.Spec.Template.Annotations = map[string]string{
		"camunda.io/config-hash": "abc123",
	}
	pod.ImagePullSecrets = []corev1.LocalObjectReference{{Name: "registry"}}
	pod.SecurityContext = &corev1.PodSecurityContext{
		RunAsUser:    new(int64(1001)),
		RunAsGroup:   new(int64(1001)),
		FSGroup:      new(int64(1001)),
		RunAsNonRoot: new(true),
	}
	pod.NodeSelector = map[string]string{"workload": "camunda"}
	pod.Tolerations = []corev1.Toleration{{Key: "camunda", Operator: corev1.TolerationOpExists}}
	pod.TopologySpreadConstraints = []corev1.TopologySpreadConstraint{{
		MaxSkew:           1,
		TopologyKey:       "topology.kubernetes.io/zone",
		WhenUnsatisfiable: corev1.DoNotSchedule,
		LabelSelector: &metav1.LabelSelector{
			MatchLabels: map[string]string{"camunda.io/component": "zeebe"},
		},
	}}
	pod.Affinity = &corev1.Affinity{
		PodAntiAffinity: scheduling.PreferSeparateNodes(target.StatefulSet.Spec.Template.Labels),
	}
	pod.Volumes = []corev1.Volume{{
		Name: "es-ca",
		VolumeSource: corev1.VolumeSource{
			Secret: &corev1.SecretVolumeSource{SecretName: "es-ca"},
		},
	}}

	broker := &pod.Containers[0]
	broker.Env = append(
		broker.Env, corev1.EnvVar{
			Name: "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_URL", Value: "https://es:9200",
		}, corev1.EnvVar{
			Name: "SPRING_PROFILES_ACTIVE", Value: "broker,consolidated-auth",
		},
	)
	broker.Env = append(broker.Env, corev1.EnvVar{
		Name: "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_PASSWORD",
		ValueFrom: &corev1.EnvVarSource{
			SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: "es-credentials"},
				Key:                  "password",
			},
		},
	})
	broker.EnvFrom = []corev1.EnvFromSource{{
		ConfigMapRef: &corev1.ConfigMapEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{Name: "broker-extra"},
		},
	}}
	broker.VolumeMounts = append(broker.VolumeMounts, corev1.VolumeMount{
		Name:             "es-ca",
		MountPath:        "/etc/camunda/es-ca",
		MountPropagation: new(corev1.MountPropagationNone),
	})
	broker.Resources = corev1.ResourceRequirements{
		Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("1")},
		Limits:   corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("4Gi")},
	}
	broker.SecurityContext = &corev1.SecurityContext{RunAsNonRoot: new(true)}
	target.Broker = broker

	return target
}

// restoreInput is the input that every case starts from.
func restoreInput() JobInput {
	return JobInput{
		Target:     richTarget(),
		Owner:      pointInTimeRestore(),
		OwnerLabel: labels.PointInTimeRestore(restoreName),
		Ordinal:    0,
		Args:       []string{restoreArg},
	}
}

// esPasswordEnv is the fixture variable that reads from a Secret. A test
// mutates its reference to reach pointer depth.
const esPasswordEnv = "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_PASSWORD"

// envSecretRef returns the secret reference that the named variable reads
// from, so a test can read or mutate it at pointer depth.
func envSecretRef(t *testing.T, env []corev1.EnvVar, name string) *corev1.SecretKeySelector {
	t.Helper()

	for i := range env {
		if env[i].Name == name && env[i].ValueFrom != nil {
			return env[i].ValueFrom.SecretKeyRef
		}
	}

	require.Fail(t, "no secret reference named "+name)

	return nil
}

func envValue(env []corev1.EnvVar, name string) string {
	for _, e := range env {
		if e.Name == name {
			return e.Value
		}
	}

	return ""
}

func dataClaimName(job *batchv1.Job) string {
	for _, volume := range job.Spec.Template.Spec.Volumes {
		if volume.Name == "data" && volume.PersistentVolumeClaim != nil {
			return volume.PersistentVolumeClaim.ClaimName
		}
	}

	return ""
}

// The restore application must run with the configuration the brokers run
// with, on the volume of its own broker.
func TestBuildJobMirrorsTheBrokerAndPinsTheNodeID(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.Ordinal = 2
	target := in.Target

	job, err := BuildJob(in)
	require.NoError(t, err)

	container := job.Spec.Template.Spec.Containers[0]
	assert.Equal(t, target.Broker.Image, container.Image)
	assert.Equal(t, []string{RestoreEntrypoint}, container.Command)
	assert.Equal(t, []string{restoreArg}, container.Args)
	assert.Equal(t, target.Broker.Resources, container.Resources)
	assert.Equal(t, target.Broker.SecurityContext, container.SecurityContext)
	assert.Equal(t, "2", envValue(container.Env, "CAMUNDA_CLUSTER_NODEID"))
	assert.Equal(t, "3", envValue(container.Env, "CAMUNDA_CLUSTER_SIZE"))
	assert.Equal(t, "6", envValue(container.Env, "CAMUNDA_CLUSTER_PARTITIONCOUNT"))
	assert.Equal(
		t,
		"https://es:9200",
		envValue(container.Env, "CAMUNDA_DATA_SECONDARYSTORAGE_ELASTICSEARCH_URL"),
	)
	assert.Equal(t, target.Broker.VolumeMounts, container.VolumeMounts)

	assert.Equal(t, "data-my-cluster-zeebe-2", dataClaimName(job))
	assert.Equal(
		t,
		target.StatefulSet.Spec.Template.Spec.ServiceAccountName,
		job.Spec.Template.Spec.ServiceAccountName,
	)
	assert.Equal(t, "restore", job.Labels["camunda.io/component"])
	assert.Equal(t, restoreName, job.Labels["camunda.io/point-in-time-restore"])
	assert.Equal(t, "my-cluster", job.Labels["camunda.io/cluster"])
	assert.Equal(t, corev1.RestartPolicyNever, job.Spec.Template.Spec.RestartPolicy)
}

// A restore pod creates the volume of a broker, so it must land where the
// placement rules allow that broker. A rule that counts the brokers counts the
// restore pods too, and the rest of each rule stays as the user wrote it.
func TestBuildJobPlacesTheRestorePodsLikeTheBrokers(t *testing.T) {
	t.Parallel()

	const (
		cluster   = "camunda.io/cluster"
		component = "camunda.io/component"
	)
	expression := func(key string, op metav1.LabelSelectorOperator, values ...string) metav1.LabelSelector {
		return metav1.LabelSelector{
			MatchExpressions: []metav1.LabelSelectorRequirement{{Key: key, Operator: op, Values: values}},
		}
	}

	// Not empty, because an empty selector counts no pod in a topology spread
	// constraint.
	everyPod := expression("camunda.io/on-no-pod", metav1.LabelSelectorOpDoesNotExist)

	for name, tc := range map[string]struct {
		broker  metav1.LabelSelector
		restore metav1.LabelSelector
	}{
		"the brokers": {
			metav1.LabelSelector{MatchLabels: map[string]string{cluster: "my-cluster", component: "zeebe"}},
			metav1.LabelSelector{
				MatchLabels: map[string]string{cluster: "my-cluster"},
				MatchExpressions: []metav1.LabelSelectorRequirement{
					{Key: component, Operator: metav1.LabelSelectorOpIn, Values: []string{"zeebe", "restore"}},
				},
			},
		},
		"the brokers and other pods": {
			expression(component, metav1.LabelSelectorOpIn, "zeebe", "elasticsearch"),
			expression(component, metav1.LabelSelectorOpIn, "zeebe", "elasticsearch", "restore"),
		},
		"all pods but some, and but the restore pods": {
			expression(component, metav1.LabelSelectorOpNotIn, "connectors", "restore"),
			expression(component, metav1.LabelSelectorOpNotIn, "connectors"),
		},
		"all pods but the restore pods": {
			expression(component, metav1.LabelSelectorOpNotIn, "restore"),
			everyPod,
		},
		"all pods without the label of a restore": {
			expression("camunda.io/point-in-time-restore", metav1.LabelSelectorOpDoesNotExist),
			everyPod,
		},
		"all pods but the pods of a Job": {
			expression("batch.kubernetes.io/job-name", metav1.LabelSelectorOpDoesNotExist),
			everyPod,
		},
		"the pods of a Job": {
			expression("batch.kubernetes.io/job-name", metav1.LabelSelectorOpExists),
			metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{
				{Key: "batch.kubernetes.io/job-name", Operator: metav1.LabelSelectorOpExists},
				{Key: component, Operator: metav1.LabelSelectorOpNotIn, Values: []string{"restore"}},
			}},
		},
		"the brokers and the restore pods already": {
			metav1.LabelSelector{MatchLabels: map[string]string{cluster: "my-cluster"}},
			metav1.LabelSelector{MatchLabels: map[string]string{cluster: "my-cluster"}},
		},
		"all pods but the brokers": {
			expression(component, metav1.LabelSelectorOpNotIn, "zeebe"),
			metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{
				{Key: component, Operator: metav1.LabelSelectorOpNotIn, Values: []string{"zeebe"}},
				{Key: component, Operator: metav1.LabelSelectorOpNotIn, Values: []string{"restore"}},
			}},
		},
		"other pods": {
			metav1.LabelSelector{MatchLabels: map[string]string{component: "elasticsearch"}},
			metav1.LabelSelector{MatchLabels: map[string]string{component: "elasticsearch"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rules := func(selector metav1.LabelSelector) corev1.PodSpec {
				term := corev1.PodAffinityTerm{
					TopologyKey:       corev1.LabelHostname,
					LabelSelector:     &selector,
					Namespaces:        []string{"ns"},
					NamespaceSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"team": "platform"}},
					MatchLabelKeys:    []string{"team"},
					MismatchLabelKeys: []string{"stage"},
				}

				return corev1.PodSpec{
					Affinity: &corev1.Affinity{
						NodeAffinity: &corev1.NodeAffinity{},
						PodAffinity: &corev1.PodAffinity{
							RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{term},
							PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{
								{Weight: 30, PodAffinityTerm: term},
							},
						},
						PodAntiAffinity: &corev1.PodAntiAffinity{
							RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{term},
							PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{
								{Weight: 40, PodAffinityTerm: term},
							},
						},
					},
					TopologySpreadConstraints: []corev1.TopologySpreadConstraint{{
						MaxSkew:           1,
						TopologyKey:       corev1.LabelTopologyZone,
						WhenUnsatisfiable: corev1.DoNotSchedule,
						LabelSelector:     &selector,
						MatchLabelKeys:    []string{"team"},
					}},
				}
			}
			in := restoreInput()
			pod := &in.Target.StatefulSet.Spec.Template.Spec
			brokers := rules(tc.broker)
			pod.Affinity = brokers.Affinity.DeepCopy()
			pod.TopologySpreadConstraints = brokers.DeepCopy().TopologySpreadConstraints

			job, err := BuildJob(in)
			require.NoError(t, err)

			want := rules(tc.restore)
			assert.Equal(t, want.Affinity, job.Spec.Template.Spec.Affinity)
			assert.Equal(t, want.TopologySpreadConstraints, job.Spec.Template.Spec.TopologySpreadConstraints)

			assert.Equal(t, brokers.Affinity, pod.Affinity, "the live StatefulSet stays as it is")
			assert.Equal(t, brokers.TopologySpreadConstraints, pod.TopologySpreadConstraints)

			before, err := metav1.LabelSelectorAsSelector(&tc.broker)
			require.NoError(t, err)
			after, err := metav1.LabelSelectorAsSelector(
				job.Spec.Template.Spec.TopologySpreadConstraints[0].LabelSelector,
			)
			require.NoError(t, err)
			for _, other := range []k8slabels.Set{
				{"app": "nginx"},
				{component: "elasticsearch"},
				{cluster: "my-cluster", component: "gateway"},
				in.Target.StatefulSet.Spec.Template.Labels,
			} {
				if before.Matches(other) {
					assert.True(t, after.Matches(other), "the restore must still count %v", other)
				}
			}
		})
	}
}

// Kubernetes takes the values of matchLabelKeys and mismatchLabelKeys from the
// pod that it places, and it sets labels of its own on the pods of a StatefulSet
// and of a Job. A rule must select the pods for a restore pod that it selects
// for the broker, and another restore pod if and only if it selects that broker.
func TestBuildJobPlacesARestorePodLikeItsBroker(t *testing.T) {
	t.Parallel()

	const (
		cluster   = "camunda.io/cluster"
		component = "camunda.io/component"
		restore   = "camunda.io/point-in-time-restore"
		podName   = "statefulset.kubernetes.io/pod-name"
		podIndex  = "apps.kubernetes.io/pod-index"
		revision  = "controller-revision-hash"
	)
	brokers := metav1.LabelSelectorRequirement{
		Key: component, Operator: metav1.LabelSelectorOpIn, Values: []string{"zeebe"},
	}

	for name, tc := range map[string]struct {
		match, mismatch []string
		selects         []metav1.LabelSelectorRequirement
	}{
		"no keys":                      {},
		"the component":                {match: []string{component}},
		"another component":            {mismatch: []string{component}},
		"the cluster":                  {match: []string{cluster}},
		"another cluster":              {mismatch: []string{cluster}},
		"the component, other cluster": {match: []string{component}, mismatch: []string{cluster}},
		"a label of a restore":         {match: []string{restore}},
		"another restore":              {mismatch: []string{restore}},
		"the labels of a Job": {match: []string{
			"batch.kubernetes.io/job-name", "batch.kubernetes.io/controller-uid", "job-name", "controller-uid",
		}},
		"another Job":              {mismatch: []string{"batch.kubernetes.io/job-name"}},
		"a label that neither has": {match: []string{"track"}, mismatch: []string{"stage"}},
		"the revision":             {match: []string{revision}},
		"another revision":         {mismatch: []string{revision}},
		"the same pod name":        {match: []string{podName}},
		"another pod index":        {mismatch: []string{podIndex}},
		"the pods of a StatefulSet": {selects: []metav1.LabelSelectorRequirement{
			{Key: podName, Operator: metav1.LabelSelectorOpExists},
		}},
		"no pod of a StatefulSet": {selects: []metav1.LabelSelectorRequirement{
			{Key: podName, Operator: metav1.LabelSelectorOpDoesNotExist},
		}},
		"the first broker": {selects: []metav1.LabelSelectorRequirement{
			brokers, {Key: podIndex, Operator: metav1.LabelSelectorOpIn, Values: []string{"0"}},
		}},
		"all brokers but the first": {selects: []metav1.LabelSelectorRequirement{
			brokers, {Key: podIndex, Operator: metav1.LabelSelectorOpNotIn, Values: []string{"0"}},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			in := restoreInput()
			set := in.Target.StatefulSet
			set.Status.UpdateRevision = "my-cluster-zeebe-5d7f"
			set.Spec.Template.Labels["team"] = "platform"
			pod := &set.Spec.Template.Spec
			term := corev1.PodAffinityTerm{
				TopologyKey: corev1.LabelHostname,
				LabelSelector: &metav1.LabelSelector{
					MatchLabels:      map[string]string{"team": "platform"},
					MatchExpressions: tc.selects,
				},
				MatchLabelKeys:    tc.match,
				MismatchLabelKeys: tc.mismatch,
			}
			pod.Affinity = &corev1.Affinity{PodAntiAffinity: &corev1.PodAntiAffinity{
				RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{term},
				PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{
					{Weight: 40, PodAffinityTerm: term},
				},
			}}
			pod.TopologySpreadConstraints = []corev1.TopologySpreadConstraint{{
				MaxSkew:           1,
				TopologyKey:       corev1.LabelTopologyZone,
				WhenUnsatisfiable: corev1.DoNotSchedule,
				LabelSelector:     term.LabelSelector,
				MatchLabelKeys:    tc.match,
			}}
			before := pod.DeepCopy()

			broker := func(ordinal string) map[string]string {
				return labels.Merge(set.Spec.Template.Labels, map[string]string{
					podName: set.Name + "-" + ordinal, podIndex: ordinal, revision: set.Status.UpdateRevision,
				})
			}
			restorePod := func(job *batchv1.Job) map[string]string {
				return labels.Merge(job.Spec.Template.Labels, map[string]string{
					"batch.kubernetes.io/job-name": job.Name, "batch.kubernetes.io/controller-uid": job.Name,
					"job-name": job.Name, "controller-uid": job.Name,
				})
			}
			first, err := BuildJob(in)
			require.NoError(t, err)
			in.Ordinal = 1
			second, err := BuildJob(in)
			require.NoError(t, err)
			assert.Equal(t, before, pod, "the live StatefulSet stays as it is")

			for _, placing := range []struct {
				job, other            *batchv1.Job
				ordinal, otherOrdinal string
			}{
				{first, second, "0", "1"},
				{second, first, "1", "0"},
			} {
				placed := placing.job.Spec.Template.Spec
				rules := placed.Affinity.PodAntiAffinity
				spread := placed.TopologySpreadConstraints[0]
				for _, rule := range []struct {
					name           string
					before, placed corev1.PodAffinityTerm
				}{
					{"required", term, rules.RequiredDuringSchedulingIgnoredDuringExecution[0]},
					{"preferred", term, rules.PreferredDuringSchedulingIgnoredDuringExecution[0].PodAffinityTerm},
					{
						"spread",
						corev1.PodAffinityTerm{LabelSelector: term.LabelSelector, MatchLabelKeys: tc.match},
						corev1.PodAffinityTerm{LabelSelector: spread.LabelSelector, MatchLabelKeys: spread.MatchLabelKeys},
					},
				} {
					for _, other := range []map[string]string{
						{"team": "platform", cluster: "other", component: "zeebe", podName: "other-zeebe-0", podIndex: "0"},
						{"team": "platform", cluster: "my-cluster", component: "gateway"},
						{"team": "platform", "app": "nginx"},
						{"team": "payments", cluster: "other", component: "zeebe"},
					} {
						assert.Equal(
							t,
							termSelects(t, rule.before, broker(placing.ordinal), other),
							termSelects(t, rule.placed, restorePod(placing.job), other),
							"the %s rule of broker %s on the pod %v", rule.name, placing.ordinal, other,
						)
					}
					assert.Equal(
						t,
						termSelects(t, rule.before, broker(placing.ordinal), broker(placing.otherOrdinal)),
						termSelects(t, rule.placed, restorePod(placing.job), restorePod(placing.other)),
						"the %s rule of broker %s on the other restore pod", rule.name, placing.ordinal,
					)
				}
			}
		})
	}
}

// termSelects reports if Kubernetes counts other for term when it places a pod
// with the labels incoming.
func termSelects(t *testing.T, term corev1.PodAffinityTerm, incoming, other map[string]string) bool {
	t.Helper()

	selector := term.LabelSelector.DeepCopy()
	merge := func(keys []string, operator metav1.LabelSelectorOperator) {
		for _, key := range keys {
			for _, expression := range selector.MatchExpressions {
				require.NotEqual(t, key, expression.Key, "Kubernetes refuses a key in both places")
			}
			require.NotContains(t, selector.MatchLabels, key, "Kubernetes refuses a key in both places")
		}
		for _, key := range keys {
			if value, found := incoming[key]; found {
				selector.MatchExpressions = append(selector.MatchExpressions, metav1.LabelSelectorRequirement{
					Key: key, Operator: operator, Values: []string{value},
				})
			}
		}
	}
	merge(term.MatchLabelKeys, metav1.LabelSelectorOpIn)
	merge(term.MismatchLabelKeys, metav1.LabelSelectorOpNotIn)

	parsed, err := metav1.LabelSelectorAsSelector(selector)
	require.NoError(t, err)

	return parsed.Matches(k8slabels.Set(other))
}

// Kubernetes selects no pod for a rule without a selector.
func TestBuildJobKeepsARuleWithoutASelector(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	pod := &in.Target.StatefulSet.Spec.Template.Spec
	pod.Affinity = nil
	pod.TopologySpreadConstraints[0].LabelSelector = nil

	job, err := BuildJob(in)
	require.NoError(t, err)

	assert.Nil(t, job.Spec.Template.Spec.Affinity)
	assert.Equal(t, pod.TopologySpreadConstraints, job.Spec.Template.Spec.TopologySpreadConstraints)
}

func TestBuildJobReplacesTheBrokerCommand(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.Target.Broker.Command = []string{
		"bash", "-c", "export CAMUNDA_CLUSTER_NODEID=${HOSTNAME##*-}; exec /usr/local/camunda/bin/camunda",
	}

	job, err := BuildJob(in)
	require.NoError(t, err)

	container := job.Spec.Template.Spec.Containers[0]
	assert.Equal(t, []string{"/usr/local/camunda/bin/restore"}, container.Command)
	assert.Equal(t, "0", envValue(container.Env, "CAMUNDA_CLUSTER_NODEID"))
}

func TestBuildJobDropsTheBrokerInitContainers(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.Target.StatefulSet.Spec.Template.Spec.InitContainers = []corev1.Container{{
		Name: "wait-for-gateway", Image: "busybox",
	}}

	job, err := BuildJob(in)
	require.NoError(t, err)

	assert.Empty(t, job.Spec.Template.Spec.InitContainers)
	require.Len(t, job.Spec.Template.Spec.Containers, 1)
	assert.Equal(t, ComponentRestore, job.Spec.Template.Spec.Containers[0].Name)
}

func TestBuildJobKeepsTheTrustStoreInitContainer(t *testing.T) {
	t.Parallel()

	trustStore := corev1.Container{Name: components.InitContainerTrustStore, Image: "camunda/camunda:8.9.9"}
	in := restoreInput()
	in.Target.StatefulSet.Spec.Template.Spec.InitContainers = []corev1.Container{
		{Name: "wait-for-gateway", Image: "busybox"},
		trustStore,
	}

	job, err := BuildJob(in)
	require.NoError(t, err)

	assert.Equal(t, []corev1.Container{trustStore}, job.Spec.Template.Spec.InitContainers)
}

// A caller that edits one Job must not edit the Target or a sibling Job.
func TestBuildJobSharesNothingWithTheTargetOrASibling(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	target := in.Target

	first, err := BuildJob(in)
	require.NoError(t, err)

	second := in
	second.Ordinal = 1
	other, err := BuildJob(second)
	require.NoError(t, err)

	edited := first.Spec.Template.Spec.Containers[0]
	edited.SecurityContext.RunAsNonRoot = nil
	edited.VolumeMounts[0].MountPath = "/mutated"
	edited.EnvFrom = append(edited.EnvFrom, corev1.EnvFromSource{})
	edited.Resources.Requests[corev1.ResourceCPU] = resource.MustParse("99")
	first.Spec.Template.Annotations["mutated"] = "yes"

	// A shallow clone of a slice copies the elements but not what they point
	// at, so these three reach through the copy into the target.
	*edited.VolumeMounts[1].MountPropagation = corev1.MountPropagationBidirectional
	edited.EnvFrom[0].ConfigMapRef.Name = "mutated"
	envSecretRef(t, edited.Env, esPasswordEnv).Name = "mutated"

	untouched := other.Spec.Template.Spec.Containers[0]
	assert.Equal(t, new(true), untouched.SecurityContext.RunAsNonRoot)
	assert.Equal(t, "/usr/local/camunda/data", untouched.VolumeMounts[0].MountPath)
	assert.Equal(t, resource.MustParse("1"), untouched.Resources.Requests[corev1.ResourceCPU])
	assert.NotContains(t, other.Spec.Template.Annotations, "mutated")
	assert.Equal(t, corev1.MountPropagationNone, *untouched.VolumeMounts[1].MountPropagation)
	assert.Equal(t, "broker-extra", untouched.EnvFrom[0].ConfigMapRef.Name)
	assert.Equal(t, "es-credentials", envSecretRef(t, untouched.Env, esPasswordEnv).Name)

	assert.Equal(t, new(true), target.Broker.SecurityContext.RunAsNonRoot)
	assert.Equal(t, "/usr/local/camunda/data", target.Broker.VolumeMounts[0].MountPath)
	assert.Equal(t, resource.MustParse("1"), target.Broker.Resources.Requests[corev1.ResourceCPU])
	assert.NotContains(t, target.StatefulSet.Spec.Template.Annotations, "mutated")
	assert.Equal(t, corev1.MountPropagationNone, *target.Broker.VolumeMounts[1].MountPropagation)
	assert.Equal(t, "broker-extra", target.Broker.EnvFrom[0].ConfigMapRef.Name)
	assert.Equal(t, "es-credentials", envSecretRef(t, target.Broker.Env, esPasswordEnv).Name)
}

// The restore application runs under its own Spring profile. The broker
// profile of the copied environment would start a broker instead.
func TestBuildJobRunsUnderTheRestoreProfile(t *testing.T) {
	t.Parallel()

	job, err := BuildJob(restoreInput())
	require.NoError(t, err)

	env := job.Spec.Template.Spec.Containers[0].Env
	assert.Equal(t, "restore", envValue(env, "SPRING_PROFILES_ACTIVE"))

	count := 0
	for _, e := range env {
		if e.Name == "SPRING_PROFILES_ACTIVE" {
			count++
		}
	}
	assert.Equal(t, 1, count, "the copied broker value must be replaced, not repeated")
}

func TestBuildJobNeverRetriesAPod(t *testing.T) {
	t.Parallel()

	job, err := BuildJob(restoreInput())
	require.NoError(t, err)

	require.NotNil(t, job.Spec.BackoffLimit)
	assert.Equal(t, int32(0), *job.Spec.BackoffLimit)
	assert.Equal(t, corev1.RestartPolicyNever, job.Spec.Template.Spec.RestartPolicy)

	container := job.Spec.Template.Spec.Containers[0]
	assert.Nil(t, container.ReadinessProbe)
	assert.Nil(t, container.LivenessProbe)
	assert.Nil(t, container.StartupProbe)
}

func TestBuildJobLabelsThePodsLikeBrokersUnderTheRestoreOwner(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.Target.StatefulSet.Spec.Template.Labels["camunda.io/component"] = "zeebe"

	job, err := BuildJob(in)
	require.NoError(t, err)

	pod := job.Spec.Template.Labels
	assert.Equal(t, "restore", pod["camunda.io/component"])
	assert.Equal(t, "my-cluster", pod["camunda.io/cluster"])
	assert.Equal(t, restoreName, pod["camunda.io/point-in-time-restore"])
	assert.Equal(t, "camunda-operator", pod["app.kubernetes.io/managed-by"])
}

func TestBuildJobSetsNoOwnerReference(t *testing.T) {
	t.Parallel()

	job, err := BuildJob(restoreInput())
	require.NoError(t, err)

	assert.Empty(t, job.OwnerReferences)
	assert.Empty(t, job.Spec.Template.OwnerReferences)
	assert.Equal(t, "ns", job.Namespace)
	assert.Equal(t, restoreJob0, job.Name)
}

func TestJobNameCarriesTheRestoreKind(t *testing.T) {
	t.Parallel()

	pitr := labels.PointInTimeRestore("my-cluster-recovery")

	assert.Equal(t, "my-cluster-recovery-pitr-0", JobName(pitr, 0))
	for key, infix := range jobKindInfixes {
		assert.Contains(t, JobName(labels.Owner{Key: key, Name: "r"}, 0), "-"+infix+"-")
	}
}

func TestJobNameRefusesAnythingButARestoreOwner(t *testing.T) {
	t.Parallel()

	assert.Empty(t, JobName(labels.Cluster("my-cluster"), 0))
	assert.Empty(t, JobName(labels.Owner{}, 0))
	assert.Empty(t, JobName(labels.PointInTimeRestore(""), 0))
	assert.Empty(t, JobName(labels.PointInTimeRestore("r"), -1))
}

func TestBuildJobRejectsAnOwnerThatDisagreesWithItsLabel(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.OwnerLabel = labels.PointInTimeRestore("another-restore")

	job, err := BuildJob(in)
	require.Error(t, err)
	assert.Nil(t, job)
	assert.Contains(t, err.Error(), "another-restore")
	assert.Contains(t, err.Error(), in.Owner.GetName())
}

// The infix of a Job name is the short name of its CRD, so a user who reads
// a Job name can reach the restore with its kubectl alias. The shortName
// markers in api/v1 are the source of the infixes:
//
//	api/v1/logicalrestoresearch_types.go: +kubebuilder:resource:path=logicalrestoresearches,shortName=lrsearch
//	api/v1/logicalrestorerdbms_types.go: +kubebuilder:resource:path=logicalrestorerdbmses,shortName=lrrdbms
//	api/v1/pointintimerestore_types.go: +kubebuilder:resource:path=pointintimerestores,shortName=pitr
//
// Change the infix together with its marker. Every restore kind needs an entry.
func TestJobNameInfixesMatchTheCRDShortNames(t *testing.T) {
	t.Parallel()

	assert.Equal(
		t, map[string]string{
			labels.LogicalRestoreSearchKey: "lrsearch",
			labels.LogicalRestoreRDBMSKey:  "lrrdbms",
			labels.PointInTimeRestoreKey:   "pitr",
		}, jobKindInfixes,
	)
}

func TestJobSelectorRoundTripsALongRestoreName(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("a", 200)
	owner := labels.PointInTimeRestore(long)

	in := restoreInput()
	in.Owner.SetName(long)
	in.OwnerLabel = owner

	job, err := BuildJob(in)
	require.NoError(t, err)

	selector := JobSelector(owner)
	require.Len(t, selector, 2)
	for key, value := range selector {
		assert.LessOrEqual(t, len(value), validation.LabelValueMaxLength, key)
		assert.Equal(t, value, job.Labels[key], key)
		assert.Equal(t, value, job.Spec.Template.Labels[key], key)
	}

	// The naive selector that a consumer would write by hand does not match.
	naive := map[string]string{
		labels.PointInTimeRestoreKey: long,
		labels.ComponentKey:          ComponentRestore,
	}
	assert.NotEqual(
		t, naive[labels.PointInTimeRestoreKey], job.Labels[labels.PointInTimeRestoreKey],
	)

	full := JobLabels(owner, "my-cluster")
	assert.Equal(t, full, job.Labels)
	assert.Equal(t, "my-cluster", full[labels.ClusterKey])
	assert.Subset(t, full, selector)
}

// A cluster name can pass what a label value admits, and the API server
// rejects a Job whose label value is too long.
func TestJobLabelsBoundsALongClusterName(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("c", 100)
	labelled := JobLabels(labels.PointInTimeRestore("restore"), long)

	assert.Equal(t, labels.OwnerName(long), labelled[labels.ClusterKey])
	assert.LessOrEqual(t, len(labelled[labels.ClusterKey]), validation.LabelValueMaxLength)
	assert.Empty(t, validation.IsValidLabelValue(labelled[labels.ClusterKey]))

	other := JobLabels(labels.PointInTimeRestore("restore"), long+"x")
	assert.NotEqual(t, labelled[labels.ClusterKey], other[labels.ClusterKey])
}

func TestBuildJobRejectsAnIncompleteTarget(t *testing.T) {
	t.Parallel()

	for name, tc := range incompleteTargets() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := restoreInput()
			in.Target = tc.target

			job, err := BuildJob(in)
			require.Error(t, err)
			assert.Nil(t, job)
			assert.Contains(t, err.Error(), tc.text)
			assert.Contains(t, err.Error(), "restore Job")
		})
	}
}

// BuildJob runs inside a reconcile, where a panic takes the whole manager
// down.
func TestBuildJobRejectsAnInputItCannotRender(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mutate func(*JobInput)
		text   string
	}{
		"no owner": {
			mutate: func(in *JobInput) { in.Owner = nil },
			text:   "owner",
		},
		"a typed nil owner": {
			mutate: func(in *JobInput) { in.Owner = (*v1.PointInTimeRestore)(nil) },
			text:   "owner",
		},
		"no owner label": {
			mutate: func(in *JobInput) { in.OwnerLabel = labels.Owner{} },
			text:   "owner",
		},
		"an owner label without a name": {
			mutate: func(in *JobInput) {
				in.OwnerLabel = labels.Owner{Key: labels.PointInTimeRestoreKey}
			},
			text: "owner",
		},
		"an owner label of another kind": {
			mutate: func(in *JobInput) { in.OwnerLabel = labels.Cluster("my-cluster") },
			text:   "owner",
		},
		"an ordinal beyond the broker count": {
			mutate: func(in *JobInput) { in.Ordinal = 3 },
			text:   "3 brokers",
		},
		"a negative ordinal": {
			mutate: func(in *JobInput) { in.Ordinal = -1 },
			text:   "3 brokers",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := restoreInput()
			tc.mutate(&in)

			job, err := BuildJob(in)
			require.Error(t, err)
			assert.Nil(t, job)
			assert.Contains(t, err.Error(), tc.text)
		})
	}
}

func TestJobNameStaysADNSLabel(t *testing.T) {
	t.Parallel()

	owner := labels.PointInTimeRestore(restoreName)
	assert.Equal(t, restoreJob0, JobName(owner, 0))
	assert.Equal(t, "my-cluster-pitr-pitr-12", JobName(owner, 12))

	name := JobName(labels.PointInTimeRestore(strings.Repeat("a", 200)), 0)
	assert.LessOrEqual(t, len(name), validation.DNS1123LabelMaxLength)
	assert.True(t, strings.HasSuffix(name, "-pitr-0"))
	assert.Empty(t, validation.IsDNS1123Label(name))

	other := JobName(labels.PointInTimeRestore(strings.Repeat("a", 199)+"b"), 0)
	assert.NotEqual(t, name, other)
	assert.LessOrEqual(t, len(other), validation.DNS1123LabelMaxLength)

	// A two-digit ordinal is the tighter bound on the name.
	twelve := JobName(labels.PointInTimeRestore(strings.Repeat("a", 200)), 12)
	assert.LessOrEqual(t, len(twelve), validation.DNS1123LabelMaxLength)
	assert.True(t, strings.HasSuffix(twelve, "-pitr-12"))
	assert.Empty(t, validation.IsDNS1123Label(twelve))
}

// The whole rendered Job of the first broker: the broker container mirrored
// into the restore container, the recreated data volume, and the labels.
func TestJobGoldenBroker0(t *testing.T) {
	t.Parallel()

	golden.AssertYAML(
		t, "testdata/golden/pitr-broker-0.yaml", jobPreview{restoreInput()},
		golden.WithScheme(testScheme(t)), golden.Update(*updateGolden),
	)
}

// The node id, the Job name, and the claim all follow the ordinal.
func TestJobGoldenBroker2(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.Ordinal = 2

	golden.AssertYAML(
		t, "testdata/golden/pitr-broker-2.yaml", jobPreview{in},
		golden.WithScheme(testScheme(t)), golden.Update(*updateGolden),
	)
}

// A restore of another kind carries its own owner label, its own Job name,
// and its own argument. Everything the Job copies off the broker stays the
// same.
func TestJobGoldenLogicalRestoreSearch(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.Owner = &v1.LogicalRestoreSearch{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-cluster-lrsearch",
			Namespace: "ns",
			UID:       "2d8e5f70-3b4c-5d6e-9f0a-1b2c3d4e5f60",
		},
		Spec: v1.LogicalRestoreSearchSpec{
			BackupRef:        v1.LogicalBackupRef{Name: "my-cluster-backup"},
			TargetClusterRef: v1.ClusterRef{Name: "my-cluster"},
		},
	}
	in.OwnerLabel = labels.LogicalRestoreSearch("my-cluster-lrsearch")
	in.Args = []string{"--backupId=1772001869309"}

	golden.AssertYAML(
		t, "testdata/golden/lrsearch-broker-0.yaml", jobPreview{in},
		golden.WithScheme(testScheme(t)), golden.Update(*updateGolden),
	)
}

// A restore that passes no argument renders no args key at all. The relational
// logical restore takes that shape: its restore application reads the exporter
// position from the restored database itself.
func TestJobGoldenNoArgs(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.Args = nil

	golden.AssertYAML(
		t, "testdata/golden/pitr-no-args.yaml", jobPreview{in},
		golden.WithScheme(testScheme(t)), golden.Update(*updateGolden),
	)
}

// The whole rendered Job of a LogicalRestoreRDBMS: the owner label of that
// kind, the lrrdbms infix in the Job name, and no arguments.
func TestJobGoldenLogicalRestoreRDBMSBroker0(t *testing.T) {
	t.Parallel()

	const name = "my-cluster-lrrdbms"

	in := restoreInput()
	in.Owner = &v1.LogicalRestoreRDBMS{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "ns",
			UID:       "9d4c1f77-2b3e-4a58-8c0d-7e5f6a1b2c34",
		},
		Spec: v1.LogicalRestoreRDBMSSpec{
			BackupRef:        v1.LogicalBackupRef{Name: "my-cluster-backup"},
			TargetClusterRef: v1.ClusterRef{Name: "my-cluster"},
		},
	}
	in.OwnerLabel = labels.LogicalRestoreRDBMS(name)
	in.Args = nil

	golden.AssertYAML(
		t, "testdata/golden/lrrdbms-broker-0.yaml", jobPreview{in},
		golden.WithScheme(testScheme(t)), golden.Update(*updateGolden),
	)
}

// The pod cache of the manager is scoped by labels.ManagedSelector. A pod
// outside it is not visible to podstate.Stuck, and a container that cannot
// start then reads as progress.
func TestBuildJobPodsMatchTheManagedSelector(t *testing.T) {
	t.Parallel()

	in := restoreInput()
	in.Target.StatefulSet.Spec.Template.Labels[labels.ManagedByKey] = "helm"

	job, err := BuildJob(in)
	require.NoError(t, err)

	assert.True(t, labels.ManagedSelector().Matches(k8slabels.Set(job.Spec.Template.Labels)))
}
