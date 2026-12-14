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

package camundacluster

import (
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilrand "k8s.io/apimachinery/pkg/util/rand"

	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// updateSpec applies mutate to the latest revision of obj and returns the
// admission error of the update. The controller writes status concurrently,
// so a stale revision would conflict.
func updateSpec(obj *v1.CamundaCluster, mutate func(*v1.CamundaCluster)) error {
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		var latest v1.CamundaCluster
		if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), &latest); err != nil {
			return err
		}
		mutate(&latest)
		return k8sClient.Update(ctx, &latest)
	})
}

// applyZeebeEnv applies one spec.zeebe.extraEnv entry to obj under the given
// field manager, the way an extension controller attaches to a cluster it does
// not own.
func applyZeebeEnv(obj *v1.CamundaCluster, manager string, env corev1.EnvVar) error {
	patch := &v1.CamundaCluster{
		TypeMeta: metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "CamundaCluster"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      obj.Name,
			Namespace: obj.Namespace,
		},
		Spec: v1.CamundaClusterSpec{
			Zeebe: &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{env}}},
		},
	}

	// No ForceOwnership: with a map list the two managers own different
	// entries and never conflict. A conflict here means the list went atomic
	// again, and the test must see that error rather than swallow it.
	//nolint:staticcheck // the repository applies through the deprecated client.Apply patch
	return k8sClient.Patch(ctx, patch, client.Apply, client.FieldOwner(manager))
}

// minimalCamundaCluster returns the minimal example of the CRD doc with a
// unique name in the schema test namespace.
func minimalCamundaCluster() *v1.CamundaCluster {
	return &v1.CamundaCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "cc-" + utilrand.String(8),
			Namespace: schemaTestNamespace,
		},
		Spec: v1.CamundaClusterSpec{
			PlatformConfigRef: "my-platform-config",
			Version:           "8.9.0",
			Storage:           &v1.ClusterStorage{Search: "my-search-config"},
		},
	}
}

// realisticCamundaCluster returns the realistic example of the CRD doc, with
// the zeebe storage fields set so the transition rules have a value to hold
// on to, with a unique name in the schema test namespace.
func realisticCamundaCluster() *v1.CamundaCluster {
	cluster := minimalCamundaCluster()
	cluster.Spec = v1.CamundaClusterSpec{
		PlatformConfigRef: "my-platform-config",
		PresetRef:         "medium",
		Version:           "8.9.1",
		ExternalURL:       "https://my-cluster.camunda.example.com",
		ServiceAccount: &v1.ServiceAccountSpec{
			Annotations: map[string]string{
				"eks.amazonaws.com/role-arn": "arn:aws:iam::123456789012:role/my-cluster-role",
			},
		},
		Zeebe: &v1.ZeebeSpec{
			WorkloadSpec: v1.WorkloadSpec{
				Replicas: new(int32(5)),
				Resources: &corev1.ResourceRequirements{
					Requests: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("8Gi")},
				},
				ExtraEnv: []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Xmx6g"}},
			},
			Partitions:        new(int32(3)),
			ReplicationFactor: new(int32(3)),
			StorageClassName:  new("ssd"),
			StorageSize:       new(resource.MustParse("32Gi")),
		},
		Connectors:       &v1.ConnectorsSpec{Enabled: new(true), Version: "8.9.7"},
		Storage:          &v1.ClusterStorage{Search: "my-search-config"},
		BackupStorageRef: "my-backup-config",
		Monitoring: &v1.ClusterMonitoringSpec{
			ServiceMonitor: &v1.ServiceMonitorSpec{
				Enabled: true,
				Labels:  map[string]string{"prometheus": "platform"},
			},
		},
	}
	return cluster
}

// minimalPreset returns the minimal example of the preset doc with a unique
// name.
func minimalPreset() *v1.CamundaClusterPreset {
	return &v1.CamundaClusterPreset{
		ObjectMeta: metav1.ObjectMeta{Name: "ccp-" + utilrand.String(8)},
		Spec: v1.CamundaClusterPresetSpec{Cluster: v1.CamundaClusterSpec{
			Zeebe: &v1.ZeebeSpec{
				WorkloadSpec:      v1.WorkloadSpec{Replicas: new(int32(1))},
				Partitions:        new(int32(1)),
				ReplicationFactor: new(int32(1)),
				StorageSize:       new(resource.MustParse("10Gi")),
			},
		}},
	}
}

// realisticPreset returns the realistic example of the preset doc with a
// unique name.
func realisticPreset() *v1.CamundaClusterPreset {
	preset := minimalPreset()
	preset.Spec.Cluster = v1.CamundaClusterSpec{
		PodLabels:      map[string]string{"company.com/team": "automation-ops"},
		PodAnnotations: map[string]string{"company.com/cluster-preset": "medium"},
		Zeebe: &v1.ZeebeSpec{
			WorkloadSpec: v1.WorkloadSpec{
				Replicas: new(int32(3)),
				Resources: &corev1.ResourceRequirements{
					Requests: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("1"),
						corev1.ResourceMemory: resource.MustParse("2Gi"),
					},
					Limits: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("2"),
						corev1.ResourceMemory: resource.MustParse("4Gi"),
					},
				},
				ExtraEnv: []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Xmx4g"}},
			},
			Partitions:        new(int32(3)),
			ReplicationFactor: new(int32(3)),
			StorageClassName:  new("ssd"),
			StorageSize:       new(resource.MustParse("32Gi")),
		},
		Gateway: &v1.GatewaySpec{
			Mode: v1.ComponentModeStandalone,
			WorkloadSpec: v1.WorkloadSpec{
				Replicas: new(int32(2)),
				Resources: &corev1.ResourceRequirements{
					Requests: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("500m"),
						corev1.ResourceMemory: resource.MustParse("1Gi"),
					},
				},
			},
		},
		Operate:  &v1.WebAppSpec{Mode: v1.ComponentModeEmbedded},
		Tasklist: &v1.WebAppSpec{Mode: v1.ComponentModeEmbedded},
		Admin:    &v1.WebAppSpec{Mode: v1.ComponentModeEmbedded},
		Connectors: &v1.ConnectorsSpec{
			Enabled: new(true),
			WorkloadSpec: v1.WorkloadSpec{
				Replicas: new(int32(1)),
				Resources: &corev1.ResourceRequirements{
					Requests: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("250m"),
						corev1.ResourceMemory: resource.MustParse("512Mi"),
					},
				},
			},
		},
	}
	return preset
}

// fileSecrets returns a file secret store that reads one Secret.
func fileSecrets() *v1.SecretsSpec {
	return &v1.SecretsSpec{Store: v1.SecretStoreSpec{File: &v1.FileSecretStoreSpec{
		SecretRefs: []v1.LocalSecretRef{{Name: "process-secrets"}},
	}}}
}

func nineEnvFromSources() v1.DumpPodSpec {
	var spec v1.DumpPodSpec
	for i := range 9 {
		spec.ExtraEnvFrom = append(spec.ExtraEnvFrom, corev1.EnvFromSource{
			ConfigMapRef: &corev1.ConfigMapEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{Name: fmt.Sprintf("extras-%d", i)},
			},
		})
	}
	return spec
}

var _ = Describe("CamundaCluster schema", func() {
	DescribeTable(
		"admission",
		func(build func() *v1.CamundaCluster, mutate func(*v1.CamundaCluster), wantErr string) {
			obj := build()
			mutate(obj)
			err := k8sClient.Create(ctx, obj)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry("accepts the minimal doc example", minimalCamundaCluster, func(*v1.CamundaCluster) {}, ""),
		Entry("accepts the realistic doc example", realisticCamundaCluster, func(*v1.CamundaCluster) {}, ""),
		Entry(
			"accepts a PG* name in the cluster's own backup dump extraEnv",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Backup = &v1.ClusterBackupSpec{Dump: &v1.BackupDumpSpec{DumpPodSpec: v1.DumpPodSpec{
					ExtraEnv: []corev1.EnvVar{{Name: "PGOPTIONS", Value: "-c statement_timeout=0"}},
				}}}
			},
			"",
		),
		Entry(
			"rejects a missing storage",
			minimalCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.Storage = nil },
			"spec.storage is required",
		),
		Entry(
			"rejects a storage that names no contract",
			minimalCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.Storage = &v1.ClusterStorage{} },
			"spec.storage must name exactly one of database and search",
		),
		Entry(
			"rejects a storage that names a database and a search engine",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Storage = &v1.ClusterStorage{Database: "my-database-config", Search: "my-search-config"}
			},
			"spec.storage must name exactly one of database and search",
		),
		Entry(
			"accepts a storage that names a database",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Storage = &v1.ClusterStorage{Database: "my-database-config"}
			},
			"",
		),
		Entry(
			"rejects a storage name that is no DNS-1123 name",
			minimalCamundaCluster,
			func(o *v1.CamundaCluster) { o.Spec.Storage = &v1.ClusterStorage{Search: "My_Search"} },
			"spec.storage.search",
		),
		Entry(
			"rejects a missing platformConfigRef",
			minimalCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.PlatformConfigRef = "" },
			"spec.platformConfigRef is required",
		),
		Entry(
			"rejects a non-DNS-1123 platformConfigRef",
			minimalCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.PlatformConfigRef = notAResourceName },
			"platformConfigRef",
		),
		Entry(
			"rejects a two-segment version",
			minimalCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.Version = "8.9" },
			"version",
		),
		Entry(
			"rejects a replicationFactor above replicas",
			realisticCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.Zeebe.ReplicationFactor = new(int32(6)) },
			"zeebe.replicationFactor must not exceed zeebe.replicas",
		),
		Entry(
			"rejects zero partitions",
			realisticCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.Zeebe.Partitions = new(int32(0)) },
			"partitions",
		),
		Entry(
			"rejects a connectors version that is not x.y.z",
			realisticCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.Connectors.Version = "8.9" },
			"version",
		),
		Entry(
			"rejects a connectors ServiceAccount with the name of the cluster ServiceAccount",
			realisticCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.ServiceAccount = &v1.ServiceAccountSpec{Name: "platform-sa"}
				o.Spec.Connectors.ServiceAccount = &v1.ServiceAccountSpec{Name: "platform-sa"}
			},
			"connectors.serviceAccount.name must differ from serviceAccount.name",
		),
		Entry(
			"accepts a connectors ServiceAccount with a name of its own",
			realisticCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.ServiceAccount = &v1.ServiceAccountSpec{Name: "platform-sa"}
				o.Spec.Connectors.ServiceAccount = &v1.ServiceAccountSpec{Name: "platform-connectors"}
			},
			"",
		),
		// An owned account goes with the cluster, and the default account of
		// the namespace serves other pods too.
		Entry(
			"rejects an owned connectors ServiceAccount named default",
			realisticCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Connectors.ServiceAccount = &v1.ServiceAccountSpec{Name: "default"}
			},
			"connectors.serviceAccount.name default requires create: false",
		),
		Entry(
			"accepts the default ServiceAccount for the connectors with create false",
			realisticCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Connectors.ServiceAccount = &v1.ServiceAccountSpec{Name: "default", Create: new(false)}
			},
			"",
		),
		Entry(
			"rejects an unknown component mode",
			realisticCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Gateway = &v1.GatewaySpec{Mode: "Sideways"}
			},
			"mode",
		),
		Entry(
			"accepts an admin block with all three member kinds",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Auth = &v1.ClusterAuthSpec{Admin: &v1.ClusterAdminSpec{
					Users:   []string{"ada@example.com"},
					Clients: []string{"my-cluster-client"},
					MappingRules: []v1.AdminMappingRule{
						{ID: "platform-admins", ClaimName: "groups", ClaimValue: "camunda-admins"},
					},
				}}
			},
			"",
		),
		Entry(
			"accepts a client id with a client secret",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Auth = &v1.ClusterAuthSpec{
					ClientID:        "my-cluster-client",
					ClientSecretRef: &v1.LocalSecretKeyRef{Name: "my-cluster-oidc", Key: "client-secret"},
				}
			},
			"",
		),
		Entry(
			"rejects a client id without a client secret",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Auth = &v1.ClusterAuthSpec{ClientID: "my-cluster-client"}
			},
			"clientSecretRef is required when clientId is set",
		),
		Entry(
			"rejects an empty admin user",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Auth = &v1.ClusterAuthSpec{Admin: &v1.ClusterAdminSpec{Users: []string{""}}}
			},
			"users",
		),
		Entry(
			"rejects an empty admin client",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Auth = &v1.ClusterAuthSpec{Admin: &v1.ClusterAdminSpec{Clients: []string{""}}}
			},
			"clients",
		),
		Entry(
			"rejects a mapping rule without a claim value",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Auth = &v1.ClusterAuthSpec{Admin: &v1.ClusterAdminSpec{
					MappingRules: []v1.AdminMappingRule{{ID: "platform-admins", ClaimName: "groups"}},
				}}
			},
			"claimValue",
		),
		Entry(
			"rejects two zeebe extraEnv entries with the same name",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Zeebe = &v1.ZeebeSpec{WorkloadSpec: v1.WorkloadSpec{ExtraEnv: []corev1.EnvVar{
					{Name: "JAVA_TOOL_OPTIONS", Value: "-Xmx4g"},
					{Name: "JAVA_TOOL_OPTIONS", Value: "-Xmx8g"},
				}}}
			},
			"Duplicate value",
		),
		Entry(
			"rejects two top-level extraEnv entries with the same name",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.ExtraEnv = []corev1.EnvVar{
					{Name: "LOG_LEVEL", Value: "info"},
					{Name: "LOG_LEVEL", Value: "debug"},
				}
			},
			"Duplicate value",
		),
		Entry(
			"rejects an extraEnv entry that sets both value and valueFrom",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.ExtraEnv = []corev1.EnvVar{{
					Name:  "LOG_LEVEL",
					Value: "info",
					ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "logging"}, Key: "level",
					}},
				}}
			},
			"value or valueFrom",
		),
		Entry(
			"rejects an unknown retention policy",
			realisticCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Zeebe.PersistentVolumeClaimRetentionPolicy = &v1.PersistentVolumeClaimRetentionPolicy{
					WhenDeleted: "Keep",
				}
			},
			"whenDeleted",
		),
		Entry(
			"accepts more than 8 backup.dump extraEnvFrom sources",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Backup = &v1.ClusterBackupSpec{Dump: &v1.BackupDumpSpec{DumpPodSpec: nineEnvFromSources()}}
			},
			"",
		),
		Entry(
			"accepts a file secret store with one Secret and a ttl of 20m",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = fileSecrets()
				o.Spec.Secrets.Cache = &v1.SecretCacheSpec{TTL: &metav1.Duration{Duration: 20 * time.Minute}}
			},
			"",
		),
		Entry(
			"rejects a secret store that names no store",
			minimalCamundaCluster, func(o *v1.CamundaCluster) { o.Spec.Secrets = &v1.SecretsSpec{} },
			"set exactly one of file, aws, gcp",
		),
		Entry(
			"rejects a secret store that names two stores",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = fileSecrets()
				o.Spec.Secrets.Store.AWS = &v1.AWSSecretStoreSpec{Region: "eu-west-1"}
			},
			"set exactly one of file, aws, gcp",
		),
		Entry(
			"rejects a file store without a Secret",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{File: &v1.FileSecretStoreSpec{}}}
			},
			"spec.secrets.store.file.secretRefs",
		),
		Entry(
			"rejects a batch size of 21",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{
					Region: "eu-west-1",
					Batch:  &v1.SecretStoreBatchSpec{Enabled: new(true), Size: new(int32(21))},
				}}}
			},
			"spec.secrets.store.aws.batch.size",
		),
		Entry(
			"rejects batch reads together with a container secret",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{
					Region:            "eu-west-1",
					ContainerSecretID: "camunda/app-config",
					Batch:             &v1.SecretStoreBatchSpec{Enabled: new(true)},
				}}}
			},
			"batch.enabled and containerSecretId cannot be set together",
		),
		Entry(
			"accepts a container secret with batch reads turned off",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{
					Region:            "eu-west-1",
					ContainerSecretID: "arn:aws:secretsmanager:eu-west-1:123456789012:secret:app-config",
					Batch:             &v1.SecretStoreBatchSpec{Enabled: new(false)},
				}}}
			},
			"",
		),
		Entry(
			"accepts an AWS store that leaves the region to Camunda",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{}}}
			},
			"",
		),
		Entry(
			"accepts a GCP store that leaves the project to Camunda",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{}}}
			},
			"",
		),
		Entry(
			"rejects a GCP path prefix with a slash",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{
					ProjectID:  "my-project",
					PathPrefix: "camunda/",
				}}}
			},
			"spec.secrets.store.gcp.pathPrefix",
		),
		Entry(
			"rejects a GCP container secret ID longer than 255 characters",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{
					ProjectID:         "my-project",
					ContainerSecretID: strings.Repeat("a", 256),
				}}}
			},
			"spec.secrets.store.gcp.containerSecretId",
		),
		Entry(
			"rejects a GCP path prefix longer than 255 characters without a container secret ID",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{
					PathPrefix: strings.Repeat("a", 256),
				}}}
			},
			"spec.secrets.store.gcp.pathPrefix",
		),
		Entry(
			"rejects a GCP path prefix and container secret ID longer than 255 characters together",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{
					PathPrefix:        strings.Repeat("a", 200),
					ContainerSecretID: strings.Repeat("b", 56),
				}}}
			},
			"pathPrefix and containerSecretId together must be at most 255 characters",
		),
		Entry(
			"accepts a GCP path prefix and container secret ID of 255 characters together",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{
					PathPrefix:        strings.Repeat("a", 200),
					ContainerSecretID: strings.Repeat("b", 55),
				}}}
			},
			"",
		),
		Entry(
			"rejects an AWS container secret ID of only spaces",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{AWS: &v1.AWSSecretStoreSpec{
					ContainerSecretID: "   ",
				}}}
			},
			"spec.secrets.store.aws.containerSecretId",
		),
		Entry(
			"rejects a GCP project ID of only spaces",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{GCP: &v1.GCPSecretStoreSpec{ProjectID: " "}}}
			},
			"spec.secrets.store.gcp.projectId",
		),
		Entry(
			"rejects a GCP endpoint of only spaces",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = &v1.SecretsSpec{Store: v1.SecretStoreSpec{
					GCP: &v1.GCPSecretStoreSpec{Endpoint: "\t "},
				}}
			},
			"spec.secrets.store.gcp.endpoint",
		),
		Entry(
			"rejects a cache maxSize of 0",
			minimalCamundaCluster, func(o *v1.CamundaCluster) {
				o.Spec.Secrets = fileSecrets()
				o.Spec.Secrets.Cache = &v1.SecretCacheSpec{MaxSize: new(int32(0))}
			},
			"spec.secrets.cache.maxSize",
		),
	)

	// The ttl goes in as the text a user writes, so the rule sees "90s" and
	// "0m" and not the form that metav1.Duration encodes.
	DescribeTable(
		"admission of the secret cache ttl",
		func(ttl string, wantErr string) {
			obj := minimalCamundaCluster()
			obj.Spec.Secrets = fileSecrets()
			raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
			Expect(err).NotTo(HaveOccurred())
			u := &unstructured.Unstructured{Object: raw}
			u.SetGroupVersionKind(v1.GroupVersion.WithKind("CamundaCluster"))
			Expect(unstructured.SetNestedField(u.Object, ttl, "spec", "secrets", "cache", "ttl")).To(Succeed())

			err = k8sClient.Create(ctx, u)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, u) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry("accepts 20m", "20m", ""),
		Entry("accepts 1m", "1m", ""),
		Entry("accepts 2h", "2h", ""),
		Entry("accepts 60s", "60s", ""),
		Entry("accepts 1h30m", "1h30m", ""),
		Entry("rejects 60.0001s", "60.0001s", "ttl must be whole minutes, at least 1m"),
		Entry("rejects 1m0.0005s", "1m0.0005s", "ttl must be whole minutes, at least 1m"),
		Entry("rejects 90s", "90s", "ttl must be whole minutes, at least 1m"),
		Entry("rejects 0m", "0m", "ttl must be whole minutes, at least 1m"),
		Entry("rejects 30s", "30s", "ttl must be whole minutes, at least 1m"),
	)

	It("keeps the zeebe extraEnv entries of two field managers side by side", func() {
		obj := minimalCamundaCluster()

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(applyZeebeEnv(obj, "camunda-operator/first", corev1.EnvVar{Name: "FIRST", Value: "1"})).To(Succeed())
		Expect(applyZeebeEnv(obj, "camunda-operator/second", corev1.EnvVar{Name: "SECOND", Value: "2"})).To(Succeed())

		var latest v1.CamundaCluster
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), &latest)).To(Succeed())
		Expect(latest.Spec.Zeebe.ExtraEnv).To(ConsistOf(
			corev1.EnvVar{Name: "FIRST", Value: "1"},
			corev1.EnvVar{Name: "SECOND", Value: "2"},
		))
	})

	// Two managers that apply the same name merge field by field inside the
	// entry, so one can own value while the other owns valueFrom. A container
	// rejects an entry that carries both, so the schema rule must catch the
	// combination at the CamundaCluster rather than at the rendered pod.
	It("rejects a second field manager that adds valueFrom to an entry that already has a value", func() {
		obj := minimalCamundaCluster()

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(applyZeebeEnv(obj, "e2e-user", corev1.EnvVar{Name: "SHARED", Value: "plain"})).To(Succeed())

		err := applyZeebeEnv(obj, "camunda-operator/extension", corev1.EnvVar{
			Name: "SHARED",
			ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: "creds"}, Key: "password",
			}},
		})
		Expect(err).To(MatchError(ContainSubstring("value or valueFrom")))
	})

	It("rejects a partitions decrease on update and accepts an increase", func() {
		obj := realisticCamundaCluster()

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(
			updateSpec(obj, func(c *v1.CamundaCluster) { c.Spec.Zeebe.Partitions = new(int32(2)) }),
		).To(MatchError(ContainSubstring("zeebe.partitions cannot be decreased or removed once set")))

		Expect(updateSpec(obj, func(c *v1.CamundaCluster) { c.Spec.Zeebe.Partitions = new(int32(4)) })).To(Succeed())
	})

	It("rejects removing partitions once set", func() {
		obj := realisticCamundaCluster()

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(
			updateSpec(obj, func(c *v1.CamundaCluster) { c.Spec.Zeebe.Partitions = nil }),
		).To(MatchError(ContainSubstring("zeebe.partitions cannot be decreased or removed once set")))
	})

	It("rejects a storageClassName change on update", func() {
		obj := realisticCamundaCluster()

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(
			updateSpec(obj, func(c *v1.CamundaCluster) { c.Spec.Zeebe.StorageClassName = new("hdd") }),
		).To(MatchError(ContainSubstring("zeebe.storageClassName is immutable")))

		Expect(
			updateSpec(obj, func(c *v1.CamundaCluster) { c.Spec.Zeebe.StorageClassName = nil }),
		).To(MatchError(ContainSubstring("zeebe.storageClassName is immutable")))
	})

	It("accepts a move of the storage from a search engine to a database", func() {
		obj := minimalCamundaCluster()

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(updateSpec(obj, func(c *v1.CamundaCluster) {
			c.Spec.Storage = &v1.ClusterStorage{Database: "my-database-config"}
		})).To(Succeed())
	})

	It("rejects a storageSize shrink on update and accepts growth", func() {
		obj := realisticCamundaCluster()

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(
			updateSpec(obj, func(c *v1.CamundaCluster) { c.Spec.Zeebe.StorageSize = new(resource.MustParse("16Gi")) }),
		).To(MatchError(ContainSubstring("zeebe.storageSize cannot be shrunk")))

		Expect(
			updateSpec(obj, func(c *v1.CamundaCluster) { c.Spec.Zeebe.StorageSize = new(resource.MustParse("64Gi")) }),
		).To(Succeed())
	})
})

// minimalRelease returns the minimal example of the release doc with a
// unique name.
func minimalRelease(version string) *v1.CamundaRelease {
	return &v1.CamundaRelease{
		ObjectMeta: metav1.ObjectMeta{Name: "cr-" + utilrand.String(8)},
		Spec:       v1.CamundaReleaseSpec{Version: version},
	}
}

var _ = Describe("CamundaRelease schema", func() {
	DescribeTable(
		"admission",
		func(mutate func(*v1.CamundaRelease), wantErr string) {
			obj := minimalRelease("8.9.4")
			mutate(obj)
			err := k8sClient.Create(ctx, obj)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry("accepts the minimal doc example", func(*v1.CamundaRelease) {}, ""),
		Entry(
			"accepts pinned images, per-component env, and a connectors version",
			func(o *v1.CamundaRelease) {
				o.Spec.Connectors = &v1.ReleaseConnectorsSpec{Version: "8.9.7"}
				o.Spec.Images = &v1.ReleaseImagesSpec{
					Camunda: "mirror.example.com/camunda/camunda@sha256:" +
						"7d865e959b2466918c9863afca942d0fb89d7c9ac0c99bafc3749504ded97730",
				}
				o.Spec.Zeebe = &v1.ReleaseEnvSpec{
					ExtraEnv: []corev1.EnvVar{{Name: "JAVA_OPTS", Value: "-Xmx8g"}},
				}
			},
			"",
		),
		Entry(
			"rejects a missing version",
			func(o *v1.CamundaRelease) { o.Spec.Version = "" },
			"spec.version",
		),
		Entry(
			"rejects a version that is not x.y.z",
			func(o *v1.CamundaRelease) { o.Spec.Version = "8" },
			"spec.version",
		),
		Entry(
			"rejects a connectors version that is not x.y.z",
			func(o *v1.CamundaRelease) {
				o.Spec.Connectors = &v1.ReleaseConnectorsSpec{Version: "latest"}
			},
			"spec.connectors.version",
		),
		Entry(
			"accepts the storage versions",
			func(o *v1.CamundaRelease) {
				o.Spec.Elasticsearch = &v1.ReleaseElasticsearchSpec{Version: "9.2.8"}
				o.Spec.DatabaseServer = &v1.ReleaseDatabaseServerSpec{Version: "17"}
			},
			"",
		),
		Entry(
			"rejects an elasticsearch version that is not x.y.z",
			func(o *v1.CamundaRelease) {
				o.Spec.Elasticsearch = &v1.ReleaseElasticsearchSpec{Version: "9.2"}
			},
			"spec.elasticsearch.version",
		),
		Entry(
			"rejects a databaseServer version that is not a bare major",
			func(o *v1.CamundaRelease) {
				o.Spec.DatabaseServer = &v1.ReleaseDatabaseServerSpec{Version: "17.2"}
			},
			"spec.databaseServer.version",
		),
		Entry(
			"accepts a search server version for each engine",
			func(o *v1.CamundaRelease) {
				o.Spec.SearchServer = &v1.ReleaseSearchServerSpec{
					Versions: []v1.ReleaseSearchServerVersion{
						{Engine: v1.SearchEngineElasticsearch, Version: "9.4.1"},
					},
				}
			},
			"",
		),
		Entry(
			"rejects two search server versions for one engine",
			func(o *v1.CamundaRelease) {
				o.Spec.SearchServer = &v1.ReleaseSearchServerSpec{
					Versions: []v1.ReleaseSearchServerVersion{
						{Engine: v1.SearchEngineElasticsearch, Version: "9.4.1"},
						{Engine: v1.SearchEngineElasticsearch, Version: "9.4.2"},
					},
				}
			},
			"Duplicate value",
		),
		Entry(
			"rejects a search server entry with an empty version",
			func(o *v1.CamundaRelease) {
				o.Spec.SearchServer = &v1.ReleaseSearchServerSpec{
					Versions: []v1.ReleaseSearchServerVersion{{Engine: v1.SearchEngineElasticsearch, Version: ""}},
				}
			},
			"spec.searchServer.versions[0].version in body should match",
		),
		Entry(
			"rejects a search server version that is not x.y.z",
			func(o *v1.CamundaRelease) {
				o.Spec.SearchServer = &v1.ReleaseSearchServerSpec{
					Versions: []v1.ReleaseSearchServerVersion{
						{Engine: v1.SearchEngineElasticsearch, Version: "9.4"},
					},
				}
			},
			"spec.searchServer.versions[0].version",
		),
		Entry(
			"rejects a search server engine outside the enum",
			func(o *v1.CamundaRelease) {
				o.Spec.SearchServer = &v1.ReleaseSearchServerSpec{
					Versions: []v1.ReleaseSearchServerVersion{{Engine: "opensearch", Version: "3.1.0"}},
				}
			},
			"spec.searchServer.versions[0].engine",
		),
		Entry(
			"accepts empty storage blocks",
			func(o *v1.CamundaRelease) {
				o.Spec.Elasticsearch = &v1.ReleaseElasticsearchSpec{}
				o.Spec.DatabaseServer = &v1.ReleaseDatabaseServerSpec{}
				o.Spec.SearchServer = &v1.ReleaseSearchServerSpec{}
			},
			"",
		),
		Entry(
			"rejects an extraEnv entry with value and valueFrom",
			func(o *v1.CamundaRelease) {
				o.Spec.ExtraEnv = []corev1.EnvVar{{
					Name:      "BOTH",
					Value:     "x",
					ValueFrom: &corev1.EnvVarSource{},
				}}
			},
			"value or valueFrom",
		),
	)

	// A typed client always sends the version key, so this spec sends the
	// object raw.
	It("rejects a searchServer.versions entry without the version key", func() {
		obj := &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": v1.GroupVersion.String(),
			"kind":       "CamundaRelease",
			"metadata":   map[string]any{"name": "cr-" + utilrand.String(8)},
			"spec": map[string]any{
				"version": "8.9.4",
				"searchServer": map[string]any{
					"versions": []any{map[string]any{"engine": "elasticsearch"}},
				},
			},
		}}

		Expect(k8sClient.Create(ctx, obj)).To(MatchError(SatisfyAll(
			ContainSubstring("spec.searchServer.versions[0].version"),
			ContainSubstring("Required value"),
		)))
	})
})

var _ = Describe("CamundaClusterPreset schema", func() {
	const instanceBound = "instance-bound fields"

	DescribeTable(
		"admission",
		func(build func() *v1.CamundaClusterPreset, mutate func(*v1.CamundaClusterPreset), wantErr string) {
			obj := build()
			mutate(obj)
			err := k8sClient.Create(ctx, obj)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry("accepts the minimal doc example", minimalPreset, func(*v1.CamundaClusterPreset) {}, ""),
		Entry("accepts the realistic doc example", realisticPreset, func(*v1.CamundaClusterPreset) {}, ""),
		Entry(
			"rejects a storage",
			minimalPreset, func(o *v1.CamundaClusterPreset) {
				o.Spec.Cluster.Storage = &v1.ClusterStorage{Search: "my-search-config"}
			},
			instanceBound,
		),
		Entry(
			"rejects a platformConfigRef",
			minimalPreset, func(o *v1.CamundaClusterPreset) { o.Spec.Cluster.PlatformConfigRef = "my-platform-config" },
			instanceBound,
		),
		Entry(
			"rejects a presetRef",
			minimalPreset, func(o *v1.CamundaClusterPreset) { o.Spec.Cluster.PresetRef = "small" },
			instanceBound,
		),
		Entry(
			"rejects suspend: true",
			minimalPreset, func(o *v1.CamundaClusterPreset) { o.Spec.Cluster.Suspend = true },
			instanceBound,
		),
		Entry(
			"rejects pause: true",
			minimalPreset, func(o *v1.CamundaClusterPreset) { o.Spec.Cluster.Pause = true },
			instanceBound,
		),
		Entry(
			"rejects a monitoring block",
			minimalPreset, func(o *v1.CamundaClusterPreset) {
				o.Spec.Cluster.Monitoring = &v1.ClusterMonitoringSpec{}
			},
			instanceBound,
		),
		Entry(
			"rejects a serviceAccount block",
			minimalPreset, func(o *v1.CamundaClusterPreset) {
				o.Spec.Cluster.ServiceAccount = &v1.ServiceAccountSpec{}
			},
			instanceBound,
		),
		Entry(
			"rejects a secrets block",
			minimalPreset, func(o *v1.CamundaClusterPreset) { o.Spec.Cluster.Secrets = fileSecrets() },
			instanceBound,
		),
		Entry(
			"rejects an externalUrl",
			minimalPreset, func(o *v1.CamundaClusterPreset) { o.Spec.Cluster.ExternalURL = "https://example.com" },
			instanceBound,
		),
		Entry(
			"rejects a releaseRef",
			minimalPreset, func(o *v1.CamundaClusterPreset) { o.Spec.Cluster.ReleaseRef = "camunda-8-9-4" },
			instanceBound,
		),
		Entry(
			"rejects a client id without a client secret",
			minimalPreset, func(o *v1.CamundaClusterPreset) {
				o.Spec.Cluster.Auth = &v1.ClusterAuthSpec{ClientID: "medium-clusters"}
			},
			"clientSecretRef is required when clientId is set",
		),
		Entry(
			"rejects a version",
			minimalPreset, func(o *v1.CamundaClusterPreset) { o.Spec.Cluster.Version = "8.9.0" },
			"belong to a CamundaRelease",
		),
		Entry(
			"rejects a connectors.version",
			minimalPreset, func(o *v1.CamundaClusterPreset) {
				o.Spec.Cluster.Connectors = &v1.ConnectorsSpec{Version: "8.9.7"}
			},
			"belong to a CamundaRelease",
		),
		Entry(
			"accepts a connectors.serviceAccount block",
			minimalPreset, func(o *v1.CamundaClusterPreset) {
				o.Spec.Cluster.Connectors = &v1.ConnectorsSpec{
					ServiceAccount: &v1.ServiceAccountSpec{
						Create: new(true),
						Annotations: map[string]string{
							v1.IRSARoleARNAnnotation: "arn:aws:iam::123456789012:role/connectors",
						},
					},
				}
			},
			"",
		),
		// One name for every cluster of a preset would make two clusters in
		// one namespace claim one ServiceAccount.
		Entry(
			"rejects a connectors.serviceAccount.name",
			minimalPreset, func(o *v1.CamundaClusterPreset) {
				o.Spec.Cluster.Connectors = &v1.ConnectorsSpec{
					ServiceAccount: &v1.ServiceAccountSpec{Name: "shared-connectors"},
				}
			},
			instanceBound,
		),
		Entry(
			"accepts more than 8 backup.dump extraEnvFrom sources",
			minimalPreset, func(o *v1.CamundaClusterPreset) {
				o.Spec.Cluster.Backup = &v1.ClusterBackupSpec{
					Dump: &v1.BackupDumpSpec{DumpPodSpec: nineEnvFromSources()},
				}
			},
			"",
		),
	)

	It("accepts a connectors block without a version", func() {
		obj := minimalPreset()
		obj.Spec.Cluster.Connectors = &v1.ConnectorsSpec{Enabled: new(true)}
		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
	})

	It("does not bind the transition rules of the cluster to a preset", func() {
		obj := realisticPreset()

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		obj.Spec.Cluster.Zeebe.Partitions = new(int32(2))
		obj.Spec.Cluster.Zeebe.StorageClassName = new("hdd")
		obj.Spec.Cluster.Zeebe.StorageSize = new(resource.MustParse("16Gi"))
		Expect(k8sClient.Update(ctx, obj)).To(Succeed())
	})
})
