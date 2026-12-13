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

package conformance

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cloudNativePGPackages are the packages of the root module that may import
// a type of CloudNativePG: the server and class controllers of CloudNativePG,
// their pure package, the CloudNativePG wrappers, the scheme of
// the manager, and the e2e suites with their helpers.
var cloudNativePGPackages = []string{
	"internal/controller/cloudnativepgserver",
	"internal/controller/cloudnativepgclass",
	"pkg/components/cloudnativepg",
	"pkg/wrappers/cnpgcluster",
	"pkg/wrappers/barmanobjectstore",
	"pkg/wrappers/cnpgscheduledbackup",
	"internal/manager",
	"test/e2e",
	"test/utils",
}

// cloudNativePGImports are the import paths, or their prefixes, that name a
// type of CloudNativePG.
var cloudNativePGImports = []string{
	"github.com/cloudnative-pg/",
	"github.com/konsole-is/camunda-operator/pkg/wrappers/cnpgcluster",
	"github.com/konsole-is/camunda-operator/pkg/wrappers/barmanobjectstore",
	"github.com/konsole-is/camunda-operator/pkg/wrappers/cnpgscheduledbackup",
	"github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg",
}

// The core of the operator serves a DatabaseServer of any class, so no package
// outside the CloudNativePG packages may depend on a CloudNativePG type. A
// test file may, because it ships in no binary.
func TestOnlyTheCloudNativePGPackagesImportItsTypes(t *testing.T) {
	t.Parallel()

	offenders := importOffenders(t, cloudNativePGPackages, func(imported string) bool {
		return slices.ContainsFunc(cloudNativePGImports, func(p string) bool { return strings.HasPrefix(imported, p) })
	})

	assert.Empty(t, offenders)
}

// eckPackages are the packages of the root module that may import a type of
// ECK: the server and class controllers of ECK, their pure package, the ECK
// wrapper, the scheme of the manager, and the e2e suites with their helpers.
var eckPackages = []string{
	"pkg/components/eck",
	"pkg/wrappers/eckelasticsearch",
	"internal/controller/eckserver",
	"internal/controller/eckclass",
	"internal/manager",
	"test/e2e",
	"test/utils",
}

// eckPackagesOfTheOldKind import an ECK type until the ElasticsearchCluster
// kind is removed. They are removed with the old kind.
var eckPackagesOfTheOldKind = []string{
	"pkg/components/elasticsearchcluster",
	"internal/controller/elasticsearchcluster",
	"internal/controller/plugins/builtin/elasticsearch",
}

// eckPackagesOfTheClaims import an ECK type until the claims move to the
// SearchServer kind.
var eckPackagesOfTheClaims = []string{
	"pkg/components/camundaclusterclaim",
}

// eckImportPrefixes are the import path prefixes that name a type of ECK.
var eckImportPrefixes = []string{
	"github.com/elastic/cloud-on-k8s/",
	"github.com/konsole-is/camunda-operator/pkg/wrappers/eckelasticsearch",
	"github.com/konsole-is/camunda-operator/pkg/components/elasticsearchcluster",
}

// eckComponentsImport is the pure package of ECK. It is matched exactly,
// because other packages share its prefix.
const eckComponentsImport = "github.com/konsole-is/camunda-operator/pkg/components/eck"

// The core of the operator serves a SearchServer of any class, so no package
// outside the ECK packages may depend on an ECK type. A test file may,
// because it ships in no binary.
func TestOnlyTheECKPackagesImportItsTypes(t *testing.T) {
	t.Parallel()

	allowed := slices.Concat(eckPackages, eckPackagesOfTheOldKind, eckPackagesOfTheClaims)
	offenders := importOffenders(t, allowed, func(imported string) bool {
		return imported == eckComponentsImport ||
			slices.ContainsFunc(eckImportPrefixes, func(p string) bool { return strings.HasPrefix(imported, p) })
	})

	assert.Empty(t, offenders)
}

// importOffenders returns each import that guarded matches in a file of the
// root module outside the allowed packages, as "<file> imports <path>". Test
// files are not read. An allowed package that does not exist is no error.
func importOffenders(t *testing.T, allowed []string, guarded func(imported string) bool) []string {
	t.Helper()

	root := filepath.Join("..", "..", "..")
	var offenders []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		if d.IsDir() {
			if skippedDirectory(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") || allowedFile(allowed, rel) {
			return nil
		}

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if guarded(imported) {
				offenders = append(offenders, rel+" imports "+imported)
			}
		}

		return nil
	})
	require.NoError(t, err)

	return offenders
}

// skippedDirectory reports whether the walk skips dir: another Go module, a
// directory of tools or of the fleet manager, or a hidden directory.
func skippedDirectory(dir string) bool {
	if dir == "." {
		return false
	}

	return strings.HasPrefix(filepath.Base(dir), ".") ||
		slices.Contains([]string{"api", "conformance", "bin", "fleet-manager", "dist", "docs"}, dir)
}

// allowedFile reports whether file is in one of the packages of allowed.
func allowedFile(allowed []string, file string) bool {
	return slices.ContainsFunc(allowed, func(pkg string) bool {
		return strings.HasPrefix(file, pkg+"/")
	})
}

// databaseLayerPackages back up and restore a database with no cluster.
var databaseLayerPackages = []string{
	"internal/controller/databasebackup",
	"internal/controller/databaserestore",
	"pkg/components/databasebackup",
	"pkg/components/databaserestore",
}

// clusterImports are the import paths, or their prefixes, of the code of a
// cluster and of the logical backup and restore kinds of a cluster.
var clusterImports = []string{
	"github.com/konsole-is/camunda-operator/pkg/components/camundacluster",
	"github.com/konsole-is/camunda-operator/pkg/restore",
	"github.com/konsole-is/camunda-operator/pkg/clusterclaim",
	"github.com/konsole-is/camunda-operator/pkg/mirror",
	"github.com/konsole-is/camunda-operator/pkg/management",
	"github.com/konsole-is/camunda-operator/pkg/camundaadmin",
	"github.com/konsole-is/camunda-operator/internal/controller/logical",
}

// A DatabaseBackup and a DatabaseRestore read contracts only, and the
// logical backup and restore kinds build on them. Code of a cluster in the
// database layer makes the layers depend on each other both ways. The test
// reads the direct imports only, not the imports of the imported packages.
func TestTheDatabaseLayerImportsNoClusterCode(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..", "..")
	var offenders []string
	for _, pkg := range databaseLayerPackages {
		files, err := filepath.Glob(filepath.Join(root, pkg, "*.go"))
		require.NoError(t, err)
		require.NotEmpty(t, files, pkg)

		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			require.NoError(t, err)
			for _, spec := range file.Imports {
				imported, err := strconv.Unquote(spec.Path.Value)
				require.NoError(t, err)
				if slices.ContainsFunc(clusterImports, func(p string) bool { return strings.HasPrefix(imported, p) }) {
					offenders = append(offenders, pkg+"/"+filepath.Base(path)+" imports "+imported)
				}
			}
		}
	}

	assert.Empty(t, offenders)
}
