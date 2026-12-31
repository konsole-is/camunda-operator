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

package cloudnativepgserver

import (
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// schemaTestClass is the class of the servers of the schema specs. No class
// of that name exists, so no controller writes to these servers while a spec
// updates them.
const schemaTestClass = "schema-test"

// validDatabaseServer returns the minimal example of the CRD doc with a
// unique name. The caller chooses the namespace.
func validDatabaseServer() *v1.DatabaseServer {
	return &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "dbs-" + utilrand.String(8)},
		Spec: v1.DatabaseServerSpec{
			Class:                schemaTestClass,
			ReleaseRef:           "camunda-8-9-4",
			Storage:              &v1.ServerStorage{Size: new(resource.MustParse("20Gi"))},
			DatabaseServerConfig: "my-database-server",
		},
	}
}

// realisticDatabaseServer returns the realistic example of the CRD doc with a
// unique name. The caller chooses the namespace.
func realisticDatabaseServer() *v1.DatabaseServer {
	return &v1.DatabaseServer{
		ObjectMeta: metav1.ObjectMeta{Name: "dbs-" + utilrand.String(8)},
		Spec: v1.DatabaseServerSpec{
			Class:   schemaTestClass,
			Version: "17",
			Size: &v1.ServerSize{
				Resources: &v1.ServerResources{
					Requests: &v1.CPUAndMemory{
						CPU:    new(resource.MustParse("2")),
						Memory: new(resource.MustParse("4Gi")),
					},
					Limits: &v1.CPUAndMemory{Memory: new(resource.MustParse("4Gi"))},
				},
				InstanceClass: "db.t4g.medium",
			},
			Instances: new(int32(2)),
			Storage: &v1.ServerStorage{
				Size:       new(resource.MustParse("128Gi")),
				ClassName:  new("ssd"),
				Encryption: &v1.ServerStorageEncryption{KeyRef: "arn:aws:kms:eu-west-1:123456789012:key/orders"},
			},
			PITR:          &v1.DatabaseServerPITR{RetentionDays: 30},
			BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: "my-backup-config"},
			Identity: &v1.ServerIdentity{
				ServiceAccountName: "orders-pg",
				ServiceAccountAnnotations: map[string]string{
					"eks.amazonaws.com/role-arn": "arn:aws:iam::123456789012:role/my-archive-role",
				},
			},
			DatabaseServerConfig: "my-database-server",
		},
	}
}

// parameters returns n PostgreSQL parameters that no rule denies.
func parameters(n int) map[string]string {
	set := make(map[string]string, n)
	for i := range n {
		set["custom.setting_"+strconv.Itoa(i)] = "on"
	}

	return set
}

// createdDatabaseServer creates the realistic example in the schema test
// namespace and returns it.
func createdDatabaseServer() *v1.DatabaseServer {
	GinkgoHelper()

	obj := realisticDatabaseServer()
	obj.Namespace = schemaTestNamespace

	Expect(k8sClient.Create(ctx, obj)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

	return obj
}

// update applies mutate to the latest revision of obj and returns what
// admission answered. A conflict is retried, so that the update fails on the
// rule under test and not on a stale revision.
func update(obj *v1.DatabaseServer, mutate func(*v1.DatabaseServer)) error {
	GinkgoHelper()

	var err error
	Eventually(func() bool {
		var latest v1.DatabaseServer
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), &latest)).To(Succeed())
		mutate(&latest)
		err = k8sClient.Update(ctx, &latest)

		return !apierrors.IsConflict(err)
	}, timeout, interval).Should(BeTrue(), "the update never got past a conflict")

	return err
}

var _ = Describe("DatabaseServer schema", func() {
	It("refuses both release kinds together", func() {
		obj := validDatabaseServer()
		obj.Namespace = schemaTestNamespace
		obj.Spec.ReleaseRef = "shared"
		obj.Spec.ManagementReleaseRef = "shared"
		Expect(
			k8sClient.Create(ctx, obj),
		).To(MatchError(ContainSubstring("set only one of releaseRef or managementReleaseRef")))
	})
	DescribeTable(
		"admission",
		func(build func() *v1.DatabaseServer, mutate func(*v1.DatabaseServer), wantErr string) {
			obj := build()
			obj.Namespace = schemaTestNamespace
			mutate(obj)
			err := k8sClient.Create(ctx, obj)
			if wantErr == "" {
				Expect(err).NotTo(HaveOccurred())
				DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })
			} else {
				Expect(err).To(MatchError(ContainSubstring(wantErr)))
			}
		},
		Entry(
			"accepts the minimal doc example",
			validDatabaseServer, func(*v1.DatabaseServer) {}, "",
		),
		Entry(
			"accepts the realistic doc example",
			realisticDatabaseServer, func(*v1.DatabaseServer) {}, "",
		),
		Entry(
			"rejects a server with no class",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Class = ""
			}, "spec.class",
		),
		Entry(
			"rejects a class that is not a DNS-1123 subdomain",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Class = notAResourceName
			}, "spec.class",
		),
		Entry(
			"rejects a missing databaseServerConfig",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.DatabaseServerConfig = ""
			}, "databaseServerConfig",
		),
		Entry(
			"rejects a non-DNS-1123 databaseServerConfig",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.DatabaseServerConfig = notAResourceName
			}, "databaseServerConfig",
		),
		Entry(
			"rejects a dotted version",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Version = "17.2"
			}, "version",
		),
		Entry(
			"rejects a v-prefixed version",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Version = "v17"
			}, "version",
		),
		Entry(
			"rejects zero instances",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Instances = new(int32(0))
			}, "instances",
		),
		Entry(
			"rejects a size with no form",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Size = &v1.ServerSize{}
			}, "size needs resources, instanceClass, or both",
		),
		Entry(
			"accepts a size with only an instance class",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Size = &v1.ServerSize{InstanceClass: "db.t4g.medium"}
			}, "",
		),
		Entry(
			"accepts a PostgreSQL parameter",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Parameters = map[string]string{"work_mem": "16MB"}
			}, "",
		),
		Entry(
			"refuses a parameter that the contract depends on, and names it",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Parameters = map[string]string{"work_mem": "16MB", "port": "5433"}
			}, "parameter port belongs to the operator or the provider and cannot be set",
		),
		Entry(
			"accepts an extension parameter",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Parameters = map[string]string{"pg_stat_statements.max": "10000"}
			}, "",
		),
		Entry(
			"refuses a name of CloudNativePG, and names it",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Parameters = map[string]string{"cnpg.config_sha256": "x"}
			}, "parameter cnpg.config_sha256 belongs to the operator or the provider and cannot be set",
		),
		Entry(
			"accepts 64 parameters",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Parameters = parameters(64)
			}, "",
		),
		Entry(
			"refuses 65 parameters",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Parameters = parameters(65)
			}, "spec.parameters",
		),
		Entry(
			"rejects a CPU limit that is less than its request",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Size.Resources.Limits.CPU = new(resource.MustParse("1"))
			}, "size.resources.limits.cpu must not be less than size.resources.requests.cpu",
		),
		Entry(
			"rejects a memory limit that is less than its request",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Size.Resources.Limits.Memory = new(resource.MustParse("2Gi"))
			}, "size.resources.limits.memory must not be less than size.resources.requests.memory",
		),
		Entry(
			"rejects a negative CPU request",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Size.Resources.Requests.CPU = new(resource.MustParse("-1"))
			}, "size.resources amounts must not be negative",
		),
		Entry(
			"rejects a negative memory limit",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Size.Resources.Limits.Memory = new(resource.MustParse("-1Gi"))
			}, "size.resources amounts must not be negative",
		),
		Entry(
			"accepts a request of zero",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Size.Resources.Requests.CPU = new(resource.MustParse("0"))
			}, "",
		),
		Entry(
			"accepts a limit equal to its request",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Size.Resources.Limits.CPU = new(resource.MustParse("2000m"))
			}, "",
		),
		Entry(
			"rejects a retention of zero days",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.PITR.RetentionDays = 0
			}, "retentionDays",
		),
		// The operator counts the reachable window in nanoseconds, which holds
		// 106751 days. A longer period overflows that count and puts the
		// oldest reachable point in the future, so every rollback request
		// reads as unreachable.
		Entry(
			"accepts a retention of a hundred years",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.PITR.RetentionDays = 36500
			}, "",
		),
		Entry(
			"rejects a retention above a hundred years",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.PITR.RetentionDays = 36501
			}, "retentionDays",
		),
		Entry(
			"rejects backup storage without an objectStorageRef",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.BackupStorage.ObjectStorageRef = ""
			}, "objectStorageRef",
		),
		Entry(
			"accepts a server without storage",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Storage = nil
			}, "",
		),
		Entry(
			"accepts storage without a size",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Storage = &v1.ServerStorage{ClassName: new("ssd")}
			}, "",
		),
		Entry(
			"rejects an encryption without a keyRef",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Storage.Encryption.KeyRef = ""
			}, "keyRef",
		),
		Entry(
			"rejects a service account name that is not a DNS-1123 subdomain",
			realisticDatabaseServer, func(o *v1.DatabaseServer) {
				o.Spec.Identity.ServiceAccountName = notAResourceName
			}, "serviceAccountName",
		),
		// A class names its resources after the server, and CloudNativePG
		// takes a DNS-1035 label of at most 50 characters. The "-r99" of a
		// rollback leaves 46 for the name itself.
		Entry(
			"rejects a dot in the name",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Name = "my.db"
			}, "metadata.name",
		),
		Entry(
			"rejects a name that starts with a digit",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Name = "1db"
			}, "metadata.name",
		),
		Entry(
			"rejects a name of 47 characters",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Name = strings.Repeat("a", 47)
			}, "metadata.name",
		),
		Entry(
			"accepts a name of 46 characters",
			validDatabaseServer, func(o *v1.DatabaseServer) {
				o.Name = strings.Repeat("a", 46)
			}, "",
		),
	)

	// The name rule runs on create only. A name never changes on update, so an
	// edit of any other field has to pass whatever the name is.
	// The class defaults and the server each hold up to 64 parameters, and
	// the server reports both. A status write must never fail for a legal
	// spec, or the server stops reporting anything.
	It("takes status.parameters of the class defaults and the server together", func() {
		obj := createdDatabaseServer()

		Eventually(func(g Gomega) {
			var latest v1.DatabaseServer
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), &latest)).To(Succeed())
			latest.Status.Parameters = parameters(2 * v1.MaxPostgresParameters)
			g.Expect(k8sClient.Status().Update(ctx, &latest)).To(Succeed())
		}, timeout, interval).Should(Succeed())
	})

	It("checks the name on create and leaves an update alone", func() {
		obj := createdDatabaseServer()

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Labels = map[string]string{"team": "platform"}
		})).To(Succeed())
	})

	It("rejects a change of the class", func() {
		obj := createdDatabaseServer()

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Class = "other"
		})).To(MatchError(ContainSubstring("class is immutable")))
	})

	It("rejects a smaller storage size and accepts growth", func() {
		obj := createdDatabaseServer()

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.Size = new(resource.MustParse("64Gi"))
		})).To(MatchError(ContainSubstring("storage.size cannot decrease")))

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.Size = new(resource.MustParse("256Gi"))
		})).To(Succeed())
	})

	// storage.size serializes as int-or-string, so the rule must handle the
	// integer form that a raw manifest can submit.
	It("accepts an integer-form storage size and still rejects a smaller one", func() {
		obj := &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "core.camunda.io/v1",
			"kind":       "DatabaseServer",
			"metadata": map[string]any{
				"name":      "dbs-" + utilrand.String(8),
				"namespace": schemaTestNamespace,
			},
			"spec": map[string]any{
				"class":                schemaTestClass,
				"version":              "17",
				"storage":              map[string]any{"size": int64(1073741824)},
				"databaseServerConfig": "my-database-server",
			},
		}}

		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(unstructured.SetNestedField(obj.Object, int64(2147483648), "spec", "storage", "size")).To(Succeed())
		Expect(k8sClient.Update(ctx, obj)).To(Succeed(), "integer-form growth")

		Expect(unstructured.SetNestedField(obj.Object, "3Gi", "spec", "storage", "size")).To(Succeed())
		Expect(k8sClient.Update(ctx, obj)).To(Succeed(), "integer-to-string growth")

		Expect(unstructured.SetNestedField(obj.Object, int64(536870912), "spec", "storage", "size")).To(Succeed())
		Expect(k8sClient.Update(ctx, obj)).
			To(MatchError(ContainSubstring("storage.size cannot decrease")), "integer-form shrink")
	})

	// A removed size hides a shrink.
	It("rejects the removal of the storage size and of the storage", func() {
		obj := createdDatabaseServer()

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.Size = nil
		})).To(MatchError(ContainSubstring("storage.size cannot decrease or be removed")))

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage = nil
		})).To(MatchError(ContainSubstring("storage cannot be removed once set")))
	})

	It("accepts a storage size on a server that had none, and then refuses a smaller one", func() {
		obj := validDatabaseServer()
		obj.Namespace = schemaTestNamespace
		obj.Spec.Storage = nil
		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage = &v1.ServerStorage{ClassName: new("ssd")}
		})).To(Succeed(), "storage without a size on a server that had no storage")

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.Size = new(resource.MustParse("20Gi"))
		})).To(Succeed(), "a size on storage that had none")

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.Size = new(resource.MustParse("10Gi"))
		})).To(MatchError(ContainSubstring("storage.size cannot decrease")))
	})

	It("keeps the storage class and the encryption fixed once set on a server that had no storage", func() {
		obj := validDatabaseServer()
		obj.Namespace = schemaTestNamespace
		obj.Spec.Storage = nil
		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage = &v1.ServerStorage{
				ClassName:  new("ssd"),
				Encryption: &v1.ServerStorageEncryption{KeyRef: "orders-key"},
			}
		})).To(Succeed())

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.ClassName = new("hdd")
		})).To(MatchError(ContainSubstring("storage.className cannot change once set")))

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.Encryption = &v1.ServerStorageEncryption{KeyRef: "another-key"}
		})).To(MatchError(ContainSubstring("storage.encryption cannot change once set")))
	})

	// A server that omits version takes it from its release. An empty string
	// is not the same thing, and the bare-major pattern of the field refuses
	// it. A typed client drops the empty string, so the spec sends it raw.
	It("rejects an empty-string version by the pattern", func() {
		obj := &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "core.camunda.io/v1",
			"kind":       "DatabaseServer",
			"metadata": map[string]any{
				"name":      "dbs-" + utilrand.String(8),
				"namespace": schemaTestNamespace,
			},
			"spec": map[string]any{
				"class":                schemaTestClass,
				"version":              "",
				"databaseServerConfig": "my-database-server",
			},
		}}

		Expect(k8sClient.Create(ctx, obj)).To(MatchError(SatisfyAll(
			ContainSubstring("spec.version"),
			ContainSubstring("should match"),
		)))
	})

	It("rejects a change of the storage class once set", func() {
		obj := createdDatabaseServer()

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.ClassName = new("hdd")
		})).To(MatchError(ContainSubstring("storage.className cannot change once set")))

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.ClassName = nil
		})).To(MatchError(ContainSubstring("storage.className cannot change once set")))
	})

	It("accepts a storage class on a server that had none", func() {
		obj := validDatabaseServer()
		obj.Namespace = schemaTestNamespace
		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.ClassName = new("ssd")
		})).To(Succeed())
	})

	It("rejects a change of the encryption once set", func() {
		obj := createdDatabaseServer()

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.Encryption = &v1.ServerStorageEncryption{KeyRef: "another-key"}
		})).To(MatchError(ContainSubstring("storage.encryption cannot change once set")))

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Storage.Encryption = nil
		})).To(MatchError(ContainSubstring("storage.encryption cannot change once set")))
	})

	It("rejects a change of the service account name once set", func() {
		obj := createdDatabaseServer()

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Identity.ServiceAccountName = "another-account"
		})).To(MatchError(ContainSubstring("identity.serviceAccountName is immutable")))

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Identity = nil
		})).To(MatchError(ContainSubstring("identity.serviceAccountName is immutable")))
	})

	// A running pod cannot move to another ServiceAccount, so a name added
	// later renames the account of running pods.
	It("rejects a service account name on a server that had none", func() {
		obj := validDatabaseServer()
		obj.Namespace = schemaTestNamespace
		Expect(k8sClient.Create(ctx, obj)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Identity = &v1.ServerIdentity{ServiceAccountName: "orders-pg"}
		})).To(MatchError(ContainSubstring("identity.serviceAccountName is immutable")))

		Expect(update(obj, func(o *v1.DatabaseServer) {
			o.Spec.Identity = &v1.ServerIdentity{
				ServiceAccountAnnotations: map[string]string{"iam.gke.io/gcp-service-account": "orders@p.iam"},
			}
		})).To(Succeed(), "annotations without a name")
	})
})
