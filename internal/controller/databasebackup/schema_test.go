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

package databasebackup

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

var _ = Describe("DatabaseBackup schema", func() {
	// A backup names no existing contract, so the controller holds it in
	// Pending and the specs change only its spec.
	newBackup := func(namespace string) *v1.DatabaseBackup {
		return &v1.DatabaseBackup{
			ObjectMeta: metav1.ObjectMeta{Name: "schema-" + utilrand.String(6), Namespace: namespace},
			Spec:       v1.DatabaseBackupSpec{DatabaseConfigRef: "db", StorageRef: "bucket"},
		}
	}

	DescribeTable(
		"refuses an update of any spec field with spec is immutable",
		func(mutate func(*v1.DatabaseBackupSpec)) {
			backup := newBackup(newNamespace())
			Expect(k8sClient.Create(ctx, backup)).To(Succeed())
			DeferCleanup(func() { _ = k8sClient.Delete(ctx, backup) })

			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(backup), backup)).To(Succeed())
				mutate(&backup.Spec)
				err := k8sClient.Update(ctx, backup)
				g.Expect(err).To(HaveOccurred())
				g.Expect(err.Error()).To(ContainSubstring("spec is immutable"))
			}, timeout, interval).Should(Succeed())
		},
		Entry("databaseConfigRef", func(s *v1.DatabaseBackupSpec) { s.DatabaseConfigRef = "other" }),
		Entry("storageRef", func(s *v1.DatabaseBackupSpec) { s.StorageRef = "other" }),
		Entry("serviceAccountName", func(s *v1.DatabaseBackupSpec) { s.ServiceAccountName = "other" }),
		Entry("postgresImage", func(s *v1.DatabaseBackupSpec) { s.PostgresImage = "other" }),
		Entry("pod", func(s *v1.DatabaseBackupSpec) {
			s.Pod = &v1.DumpPodSpec{PodLabels: map[string]string{"a": "b"}}
		}),
		Entry("dumpEnv", func(s *v1.DatabaseBackupSpec) {
			s.DumpEnv = &v1.DumpEnvSpec{ExtraEnv: []corev1.EnvVar{{Name: "TZ", Value: "UTC"}}}
		}),
	)

	DescribeTable(
		"refuses a reserved name in dumpEnv.extraEnv",
		func(name string) {
			backup := newBackup(newNamespace())
			backup.Spec.DumpEnv = &v1.DumpEnvSpec{ExtraEnv: []corev1.EnvVar{{Name: name, Value: "x"}}}

			err := k8sClient.Create(ctx, backup)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("cannot name a PG* or UPLOAD_* variable"))
		},
		Entry("PGHOST", "PGHOST"),
		Entry("UPLOAD_KEY", "UPLOAD_KEY"),
	)

	It("accepts any name in pod.extraEnv", func() {
		backup := newBackup(newNamespace())
		backup.Spec.Pod = &v1.DumpPodSpec{ExtraEnv: []corev1.EnvVar{{Name: "PGSSLMODE", Value: "require"}}}

		Expect(k8sClient.Create(ctx, backup)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, backup) })
	})

	It("refuses an empty databaseConfigRef and storageRef", func() {
		backup := newBackup(newNamespace())
		backup.Spec = v1.DatabaseBackupSpec{}

		Expect(k8sClient.Create(ctx, backup)).NotTo(Succeed())
	})
})
