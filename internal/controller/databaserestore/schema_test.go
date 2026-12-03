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

package databaserestore

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

var _ = Describe("DatabaseRestore schema", func() {
	// A restore names no existing contract, so the controller holds it in
	// Pending and the specs change only its spec.
	newRestore := func(namespace string) *v1.DatabaseRestore {
		return &v1.DatabaseRestore{
			ObjectMeta: metav1.ObjectMeta{Name: "schema-" + utilrand.String(6), Namespace: namespace},
			Spec: v1.DatabaseRestoreSpec{
				DatabaseConfigRef: "db",
				Source:            v1.DatabaseRestoreSource{BackupRef: &v1.LogicalBackupRef{Name: "backup"}},
			},
		}
	}

	DescribeTable(
		"refuses an update of any spec field with spec is immutable",
		func(mutate func(*v1.DatabaseRestoreSpec)) {
			restore := newRestore(newNamespace())
			Expect(k8sClient.Create(ctx, restore)).To(Succeed())
			DeferCleanup(func() { _ = k8sClient.Delete(ctx, restore) })

			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(restore), restore)).To(Succeed())
				mutate(&restore.Spec)
				err := k8sClient.Update(ctx, restore)
				g.Expect(err).To(HaveOccurred())
				g.Expect(err.Error()).To(ContainSubstring("spec is immutable"))
			}, timeout, interval).Should(Succeed())
		},
		Entry("databaseConfigRef", func(s *v1.DatabaseRestoreSpec) { s.DatabaseConfigRef = "other" }),
		Entry("source", func(s *v1.DatabaseRestoreSpec) { s.Source.BackupRef.Name = "other" }),
		Entry("serviceAccountName", func(s *v1.DatabaseRestoreSpec) { s.ServiceAccountName = "other" }),
		Entry("postgresImage", func(s *v1.DatabaseRestoreSpec) { s.PostgresImage = "other" }),
		Entry("pod", func(s *v1.DatabaseRestoreSpec) {
			s.Pod = &v1.DumpPodSpec{PodLabels: map[string]string{"a": "b"}}
		}),
	)

	DescribeTable(
		"refuses a source without exactly one of backupRef and object",
		func(source v1.DatabaseRestoreSource) {
			restore := newRestore(newNamespace())
			restore.Spec.Source = source

			err := k8sClient.Create(ctx, restore)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("set exactly one of backupRef and object"))
		},
		Entry("neither", v1.DatabaseRestoreSource{}),
		Entry("both", v1.DatabaseRestoreSource{
			BackupRef: &v1.LogicalBackupRef{Name: "backup"},
			Object:    &v1.DatabaseDumpObject{StorageRef: "bucket", Key: "a/b/database.dump"},
		}),
	)
})
