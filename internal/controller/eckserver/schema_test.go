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
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// schemaTestClass is the class of the servers of the schema specs. No class
// of that name exists, so no controller writes to these servers while a spec
// updates them.
const schemaTestClass = "schema-test"

// validSearchServer returns a minimal server with a unique name. The caller
// chooses the namespace.
func validSearchServer() *v1.SearchServer {
	return &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "ss-" + utilrand.String(8)},
		Spec: v1.SearchServerSpec{
			Class:        schemaTestClass,
			Engine:       v1.SearchEngineElasticsearch,
			ReleaseRef:   "camunda-8-10-0",
			Storage:      &v1.ServerStorage{Size: new(resource.MustParse("20Gi"))},
			SearchConfig: "my-search",
		},
	}
}

// realisticSearchServer returns a server that sets every field, with a
// unique name. The caller chooses the namespace.
func realisticSearchServer() *v1.SearchServer {
	return &v1.SearchServer{
		ObjectMeta: metav1.ObjectMeta{Name: "ss-" + utilrand.String(8)},
		Spec: v1.SearchServerSpec{
			Class:   schemaTestClass,
			Engine:  v1.SearchEngineElasticsearch,
			Version: "9.4.1",
			Size: &v1.ServerSize{
				Resources: &v1.ServerResources{
					Requests: &v1.CPUAndMemory{
						CPU:    new(resource.MustParse("2")),
						Memory: new(resource.MustParse("4Gi")),
					},
					Limits: &v1.CPUAndMemory{Memory: new(resource.MustParse("4Gi"))},
				},
				InstanceClass: "search.m5.large",
			},
			Instances: new(int32(3)),
			Storage: &v1.ServerStorage{
				Size:       new(resource.MustParse("128Gi")),
				ClassName:  new("ssd"),
				Encryption: &v1.ServerStorageEncryption{KeyRef: "arn:aws:kms:eu-west-1:123456789012:key/search"},
			},
			BackupStorage: &v1.ServerBackupStorage{ObjectStorageRef: "my-backup-config"},
			Identity: &v1.ServerIdentity{
				ServiceAccountName: "search-es",
				ServiceAccountAnnotations: map[string]string{
					"eks.amazonaws.com/role-arn": "arn:aws:iam::123456789012:role/search",
				},
			},
			SearchConfig: "my-search",
		},
	}
}

// createdSearchServer creates the realistic server in the schema test
// namespace and returns it.
func createdSearchServer() *v1.SearchServer {
	GinkgoHelper()

	obj := realisticSearchServer()
	obj.Namespace = schemaTestNamespace
	Expect(k8sClient.Create(ctx, obj)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

	return obj
}

// createdMinimalServer creates the minimal server without storage in the
// schema test namespace and returns it.
func createdMinimalServer() *v1.SearchServer {
	GinkgoHelper()

	obj := validSearchServer()
	obj.Namespace = schemaTestNamespace
	obj.Spec.Storage = nil
	Expect(k8sClient.Create(ctx, obj)).To(Succeed())
	DeferCleanup(func() { _ = k8sClient.Delete(ctx, obj) })

	return obj
}

// update applies mutate to the latest revision of obj and returns what
// admission answered. A conflict is retried, so that the update fails on the
// rule under test and not on a stale revision.
func update(obj *v1.SearchServer, mutate func(*v1.SearchServer)) error {
	GinkgoHelper()

	var err error
	Eventually(func() bool {
		var latest v1.SearchServer
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), &latest)).To(Succeed())
		mutate(&latest)
		err = k8sClient.Update(ctx, &latest)

		return !apierrors.IsConflict(err)
	}, timeout, interval).Should(BeTrue(), "the update never got past a conflict")

	return err
}

// updateStatus applies mutate to the status of the latest revision of obj and
// returns what admission answered.
func updateStatus(obj *v1.SearchServer, mutate func(*v1.SearchServerStatus)) error {
	GinkgoHelper()

	var err error
	Eventually(func() bool {
		var latest v1.SearchServer
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), &latest)).To(Succeed())
		mutate(&latest.Status)
		err = k8sClient.Status().Update(ctx, &latest)

		return !apierrors.IsConflict(err)
	}, timeout, interval).Should(BeTrue(), "the status update never got past a conflict")

	return err
}

// rawServer returns the minimal server as an unstructured object, so a spec
// can leave out a key that a typed client always sends.
func rawServer() *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "core.camunda.io/v1",
		"kind":       "SearchServer",
		"metadata": map[string]any{
			"name":      "ss-" + utilrand.String(8),
			"namespace": schemaTestNamespace,
		},
		"spec": map[string]any{
			"class":        schemaTestClass,
			"engine":       "elasticsearch",
			"version":      "9.4.1",
			"searchConfig": "my-search",
		},
	}}
}

// readyCondition returns a Ready condition with the given reason.
func readyCondition(reason string) metav1.Condition {
	return metav1.Condition{
		Type:               v1.ConditionReady,
		Status:             metav1.ConditionFalse,
		Reason:             reason,
		Message:            "schema",
		LastTransitionTime: metav1.Now(),
	}
}

var _ = Describe("SearchServer schema", func() {
	DescribeTable(
		"admission",
		func(build func() *v1.SearchServer, mutate func(*v1.SearchServer), wantErr string) {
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
		Entry("accepts the minimal server", validSearchServer, func(*v1.SearchServer) {}, ""),
		Entry("accepts a server that sets every field", realisticSearchServer, func(*v1.SearchServer) {}, ""),

		// A class names its resources after the server, and ECK derives the
		// names of its Services and Secrets from the name of its resource.
		Entry(
			"accepts a name of 36 characters",
			validSearchServer, func(o *v1.SearchServer) { o.Name = strings.Repeat("a", 36) }, "",
		),
		Entry(
			"rejects a name of 37 characters",
			validSearchServer, func(o *v1.SearchServer) { o.Name = strings.Repeat("a", 37) },
			"metadata.name must be a DNS-1035 label of at most 36 characters",
		),
		Entry(
			"rejects a name that starts with a digit",
			validSearchServer, func(o *v1.SearchServer) { o.Name = "1search" },
			"metadata.name must be a DNS-1035 label of at most 36 characters",
		),
		Entry(
			"rejects a dot in the name",
			validSearchServer, func(o *v1.SearchServer) { o.Name = "my.search" },
			"metadata.name must be a DNS-1035 label of at most 36 characters",
		),

		Entry(
			"rejects an empty class",
			validSearchServer, func(o *v1.SearchServer) { o.Spec.Class = "" }, "spec.class",
		),
		Entry(
			"rejects a class that is not a DNS-1123 subdomain",
			validSearchServer, func(o *v1.SearchServer) { o.Spec.Class = notAResourceName }, "spec.class",
		),
		Entry(
			"rejects the engine opensearch",
			validSearchServer, func(o *v1.SearchServer) { o.Spec.Engine = "opensearch" }, "spec.engine",
		),
		Entry(
			"rejects a version that is not x.y.z",
			realisticSearchServer, func(o *v1.SearchServer) { o.Spec.Version = "9.4" }, "spec.version",
		),
		Entry(
			"rejects a v-prefixed version",
			realisticSearchServer, func(o *v1.SearchServer) { o.Spec.Version = "v9.4.1" }, "spec.version",
		),

		Entry(
			"rejects a size with no form",
			realisticSearchServer, func(o *v1.SearchServer) { o.Spec.Size = &v1.ServerSize{} },
			"size needs resources, instanceClass, or both",
		),
		Entry(
			"accepts a size with only an instance class",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Size = &v1.ServerSize{InstanceClass: "search.m5.large"}
			}, "",
		),
		Entry(
			"rejects a negative CPU request",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Size.Resources.Requests.CPU = new(resource.MustParse("-1"))
			}, "size.resources amounts must not be negative",
		),
		Entry(
			"rejects a negative memory limit",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Size.Resources.Limits.Memory = new(resource.MustParse("-1Gi"))
			}, "size.resources amounts must not be negative",
		),
		Entry(
			"rejects a CPU limit that is less than its request",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Size.Resources.Limits.CPU = new(resource.MustParse("1"))
			}, "size.resources.limits.cpu must not be less than size.resources.requests.cpu",
		),
		Entry(
			"rejects a memory limit that is less than its request",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Size.Resources.Limits.Memory = new(resource.MustParse("2Gi"))
			}, "size.resources.limits.memory must not be less than size.resources.requests.memory",
		),

		Entry(
			"rejects zero instances",
			realisticSearchServer, func(o *v1.SearchServer) { o.Spec.Instances = new(int32(0)) }, "spec.instances",
		),
		Entry(
			"accepts one instance",
			realisticSearchServer, func(o *v1.SearchServer) { o.Spec.Instances = new(int32(1)) }, "",
		),

		Entry(
			"rejects an empty storage class",
			realisticSearchServer, func(o *v1.SearchServer) { o.Spec.Storage.ClassName = new("") },
			"spec.storage.className",
		),
		Entry(
			"rejects a storage class of 254 characters",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Storage.ClassName = new(strings.Repeat("a", 254))
			}, "spec.storage.className",
		),
		Entry(
			"accepts a storage class of 253 characters",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Storage.ClassName = new(strings.Repeat("a", 253))
			}, "",
		),
		Entry(
			"rejects an encryption without a keyRef",
			realisticSearchServer, func(o *v1.SearchServer) { o.Spec.Storage.Encryption.KeyRef = "" },
			"spec.storage.encryption.keyRef",
		),
		Entry(
			"rejects a keyRef of 2049 characters",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Storage.Encryption.KeyRef = strings.Repeat("k", 2049)
			}, "spec.storage.encryption.keyRef",
		),
		Entry(
			"accepts a keyRef of 2048 characters",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Storage.Encryption.KeyRef = strings.Repeat("k", 2048)
			}, "",
		),

		Entry(
			"rejects backup storage without an objectStorageRef",
			realisticSearchServer, func(o *v1.SearchServer) { o.Spec.BackupStorage.ObjectStorageRef = "" },
			"spec.backupStorage.objectStorageRef",
		),
		Entry(
			"rejects an objectStorageRef that is not a DNS-1123 label",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.BackupStorage.ObjectStorageRef = notAResourceName
			}, "spec.backupStorage.objectStorageRef",
		),
		Entry(
			"rejects an objectStorageRef of 254 characters",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.BackupStorage.ObjectStorageRef = strings.Repeat("a", 254)
			}, "spec.backupStorage.objectStorageRef",
		),
		Entry(
			"rejects a service account name that is not a DNS-1123 subdomain",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Identity.ServiceAccountName = notAResourceName
			}, "spec.identity.serviceAccountName",
		),
		Entry(
			"rejects a service account name of 254 characters",
			realisticSearchServer, func(o *v1.SearchServer) {
				o.Spec.Identity.ServiceAccountName = strings.Repeat("a", 254)
			}, "spec.identity.serviceAccountName",
		),
		Entry(
			"rejects an empty searchConfig",
			validSearchServer, func(o *v1.SearchServer) { o.Spec.SearchConfig = "" }, "spec.searchConfig",
		),
		Entry(
			"rejects a searchConfig that is not a DNS-1123 label",
			validSearchServer, func(o *v1.SearchServer) { o.Spec.SearchConfig = notAResourceName },
			"spec.searchConfig",
		),
		Entry(
			"rejects a searchConfig of 254 characters",
			validSearchServer, func(o *v1.SearchServer) { o.Spec.SearchConfig = strings.Repeat("a", 254) },
			"spec.searchConfig",
		),
	)

	// A typed client always sends a required key, so these specs send the
	// object raw.
	DescribeTable(
		"refuses a server without a required key",
		func(key string) {
			obj := rawServer()
			unstructured.RemoveNestedField(obj.Object, "spec", key)

			Expect(k8sClient.Create(ctx, obj)).To(MatchError(SatisfyAll(
				ContainSubstring("spec."+key),
				ContainSubstring("Required value"),
			)))
		},
		Entry("class", "class"),
		Entry("engine", "engine"),
		Entry("searchConfig", "searchConfig"),
	)

	It("refuses backup storage without the objectStorageRef key", func() {
		obj := rawServer()
		Expect(unstructured.SetNestedMap(obj.Object, map[string]any{}, "spec", "backupStorage")).To(Succeed())

		Expect(k8sClient.Create(ctx, obj)).To(MatchError(SatisfyAll(
			ContainSubstring("spec.backupStorage.objectStorageRef"),
			ContainSubstring("Required value"),
		)))
	})

	// The name rule runs on create only. A name never changes on update, so an
	// edit of any other field has to pass whatever the name is.
	It("checks the name on create and leaves an update alone", func() {
		obj := createdSearchServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Labels = map[string]string{"team": "platform"}
		})).To(Succeed())
	})

	It("rejects a change of the class", func() {
		obj := createdSearchServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Class = "other"
		})).To(MatchError(ContainSubstring("class is immutable")))
	})

	It("rejects a change of the engine", func() {
		obj := createdSearchServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Engine = "opensearch"
		})).To(MatchError(ContainSubstring("spec.engine: Unsupported value")))
	})

	// No update reaches this rule while the enum holds one engine, so the
	// spec reads the served schema.
	It("serves engine with a rule that keeps it immutable", func() {
		served := &unstructured.Unstructured{}
		served.SetGroupVersionKind(apiextensionsv1.SchemeGroupVersion.WithKind("CustomResourceDefinition"))
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: "searchservers.core.camunda.io"}, served)).To(Succeed())

		var crd apiextensionsv1.CustomResourceDefinition
		Expect(runtime.DefaultUnstructuredConverter.FromUnstructured(served.Object, &crd)).To(Succeed())

		Expect(crd.Spec.Versions).To(HaveLen(1))
		engine := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties["spec"].Properties["engine"]
		Expect(engine.XValidations).To(ContainElement(SatisfyAll(
			HaveField("Rule", "self == oldSelf"),
			HaveField("Message", "engine is immutable"),
		)))
	})

	It("rejects a smaller storage size and accepts growth", func() {
		obj := createdSearchServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.Size = new(resource.MustParse("64Gi"))
		})).To(MatchError(ContainSubstring("storage.size cannot decrease or be removed")))

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.Size = new(resource.MustParse("256Gi"))
		})).To(Succeed())
	})

	It("rejects the removal of the storage size and of the storage", func() {
		obj := createdSearchServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.Size = nil
		})).To(MatchError(ContainSubstring("storage.size cannot decrease or be removed")))

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage = nil
		})).To(MatchError(ContainSubstring("storage cannot be removed once set")))
	})

	It("accepts storage, its size, its class, and its encryption added later", func() {
		obj := createdMinimalServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage = &v1.ServerStorage{}
		})).To(Succeed(), "storage on a server that had none")

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.Size = new(resource.MustParse("20Gi"))
		})).To(Succeed(), "a size on storage that had none")

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.ClassName = new("ssd")
		})).To(Succeed(), "a class on storage that had none")

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.Encryption = &v1.ServerStorageEncryption{KeyRef: "search-key"}
		})).To(Succeed(), "an encryption on storage that had none")
	})

	It("rejects a change and a removal of the storage class once set", func() {
		obj := createdSearchServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.ClassName = new("hdd")
		})).To(MatchError(ContainSubstring("storage.className cannot change once set")))

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.ClassName = nil
		})).To(MatchError(ContainSubstring("storage.className cannot change once set")))
	})

	It("rejects a change and a removal of the encryption once set", func() {
		obj := createdSearchServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.Encryption = &v1.ServerStorageEncryption{KeyRef: "another-key"}
		})).To(MatchError(ContainSubstring("storage.encryption cannot change once set")))

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Storage.Encryption = nil
		})).To(MatchError(ContainSubstring("storage.encryption cannot change once set")))
	})

	It("rejects a change and a removal of the service account name", func() {
		obj := createdSearchServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Identity.ServiceAccountName = "another-account"
		})).To(MatchError(ContainSubstring("identity.serviceAccountName is immutable")))

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Identity = nil
		})).To(MatchError(ContainSubstring("identity.serviceAccountName is immutable")))
	})

	// A running pod cannot move to another ServiceAccount, so a name added
	// later renames the account of running pods.
	It("rejects a service account name on a server that had none", func() {
		obj := createdMinimalServer()

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Identity = &v1.ServerIdentity{ServiceAccountName: "search-es"}
		})).To(MatchError(ContainSubstring("identity.serviceAccountName is immutable")))

		Expect(update(obj, func(o *v1.SearchServer) {
			o.Spec.Identity = &v1.ServerIdentity{
				ServiceAccountAnnotations: map[string]string{"iam.gke.io/gcp-service-account": "search@p.iam"},
			}
		})).To(Succeed(), "annotations without a name")
	})

	It("keys status.conditions by type", func() {
		obj := createdSearchServer()

		Expect(updateStatus(obj, func(s *v1.SearchServerStatus) {
			s.Conditions = []metav1.Condition{readyCondition("First"), readyCondition("Second")}
		})).To(MatchError(ContainSubstring("Duplicate value")))
	})

	It("keys status.volumes by name", func() {
		obj := createdSearchServer()

		Expect(updateStatus(obj, func(s *v1.SearchServerStatus) {
			s.Volumes = []v1.VolumeStatus{
				{Name: "data-0", Capacity: resource.MustParse("1Gi")},
				{Name: "data-0", Capacity: resource.MustParse("2Gi")},
			}
		})).To(MatchError(ContainSubstring("Duplicate value")))
	})

	It("holds each entry of status.ignoredFields once", func() {
		obj := createdSearchServer()

		Expect(updateStatus(obj, func(s *v1.SearchServerStatus) {
			s.IgnoredFields = []string{"size.instanceClass", "size.instanceClass"}
		})).To(MatchError(ContainSubstring("Duplicate value")))
	})

	It("takes an object as status.provider and refuses a string", func() {
		obj := createdSearchServer()

		Expect(updateStatus(obj, func(s *v1.SearchServerStatus) {
			s.Provider = &apiextensionsv1.JSON{Raw: []byte(`"state"`)}
		})).To(MatchError(ContainSubstring("status.provider")))

		Expect(updateStatus(obj, func(s *v1.SearchServerStatus) {
			s.Provider = &apiextensionsv1.JSON{Raw: []byte(`{"state":"kept"}`)}
		})).To(Succeed())
	})
})
