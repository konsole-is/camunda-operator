//go:build e2e
// +build e2e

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

package e2e

import (
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/conformance"
	"github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
	"github.com/konsole-is/camunda-operator/test/utils"
)

// classRunNamespace is the namespace of the servers of the class run. The
// bucket contract of the template must be there before the run starts.
const classRunNamespace = "class-conformance"

var _ = Describe("Class conformance", Ordered, Label(utils.LabelClassConformance), func() {
	AfterEach(func() {
		dumpDiagnostics(classRunNamespace)
	})

	It(
		"passes every class check with the class cloudnative-pg",
		SpecTimeout(60*time.Minute),
		func(ctx SpecContext) {
			prepareRunNamespace(classRunNamespace)
			createBackupStorage(classRunNamespace)
			cfg := conformance.ClassConfig{
				Class:     cloudnativepg.ShippedClass,
				Namespace: classRunNamespace,
				Server: v1.DatabaseServerSpec{
					Version: os.Getenv(envPostgresVersion),
					Size: &v1.DatabaseServerSize{Resources: &v1.DatabaseServerResources{
						Requests: &v1.CPUAndMemory{
							CPU:    new(resource.MustParse("100m")),
							Memory: new(resource.MustParse("256Mi")),
						},
					}},
					Instances:     new(int32(1)),
					Storage:       &v1.DatabaseServerStorage{Size: new(resource.MustParse("1Gi"))},
					PITR:          &v1.DatabaseServerPITR{RetentionDays: 1},
					BackupStorage: &v1.DatabaseServerBackupStorage{ObjectStorageRef: backupStorage},
				},
				SizeForm: conformance.SizeFormResources,
				Timeouts: conformance.ClassTimeouts{
					Ready:    dsReadyTimeout,
					Recovery: databaseRecoveryTimeout,
					Suspend:  dsReadyTimeout,
					Deletion: 5 * time.Minute,
				},
			}

			results, err := conformance.ExecuteClass(ctx, cfg)
			reportResults(cfg.Class, results)
			Expect(err).NotTo(HaveOccurred())
			expectConformant(results, conformance.ClassChecks())
		},
	)
})
