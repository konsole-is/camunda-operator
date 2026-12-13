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

package searchengine

import (
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// engineKey matches the Go name of a Camunda key that belongs to one engine.
var engineKey = regexp.MustCompile(`^Key((Exporter)?Elasticsearch\w*|BackupRepositoryName)$`)

// engineEnvName is a part of each Optimize environment variable that belongs
// to one engine.
const engineEnvName = "OPTIMIZE_ELASTICSEARCH"

// mayNameAnEngine lists the directories, relative to the module root, whose
// code can name an engine: this package, the key catalog, and the ECK
// packages.
var mayNameAnEngine = []string{
	"pkg/searchengine/",
	"pkg/camundaconfig/",
	"pkg/components/elasticsearchcluster/",
	"pkg/components/eck/",
	"pkg/wrappers/eckelasticsearch/",
	"internal/controller/elasticsearchcluster/",
	"internal/controller/eckserver/",
	"internal/controller/eckclass/",
}

// A reader of a SearchConfig reads the keys from an Engine. A reader that
// names the keys of one engine breaks when a second engine arrives.
func TestNoReaderNamesAnEngine(t *testing.T) {
	root := filepath.Join("..", "..")

	var (
		hits       []string
		sawCatalog bool
		scanned    int
	)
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
			if rel != "." && outsideRootModule(path, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		sawCatalog = sawCatalog || rel == "pkg/camundaconfig/keys.go"
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") || mayName(rel) {
			return nil
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		scanned++
		for _, name := range engineNames(src) {
			hits = append(hits, rel+":"+name)
		}
		return nil
	})
	require.NoError(t, err)
	require.True(t, sawCatalog, "the walk from %s did not reach the key catalog", root)
	require.Positive(t, scanned, "the walk from %s scanned no Go file", root)

	assert.Empty(
		t,
		hits,
		"These readers name an engine. Read the field of searchengine.Engine instead:\n%s",
		strings.Join(hits, "\n"),
	)
}

func TestEngineNames(t *testing.T) {
	cases := map[string]struct {
		src  string
		want []string
	}{
		"a key of the orchestration cluster": {
			src:  "package p\nvar k = camundaconfig.KeyElasticsearchURL\n",
			want: []string{"2: KeyElasticsearchURL"},
		},
		"a key of the exporter": {
			src:  "package p\nvar k = camundaconfig.KeyExporterElasticsearchURL\n",
			want: []string{"2: KeyExporterElasticsearchURL"},
		},
		"the backup repository key": {
			src:  "package p\nvar k = camundaconfig.KeyBackupRepositoryName\n",
			want: []string{"2: KeyBackupRepositoryName"},
		},
		"an Optimize environment variable": {
			src:  "package p\nconst e = \"OPTIMIZE_ELASTICSEARCH_HTTP_PORT\"\n",
			want: []string{`2: "OPTIMIZE_ELASTICSEARCH_HTTP_PORT"`},
		},
		"a comment that names a key": {
			src: "package p\n// KeyElasticsearchURL and OPTIMIZE_ELASTICSEARCH are words here.\n",
		},
		"a kind name": {
			src: "package p\nvar c v1.ElasticsearchCluster\n",
		},
		"a key of no engine": {
			src: "package p\nvar k = camundaconfig.KeyClusterName\n",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, engineNames([]byte(tc.src)))
		})
	}
}

// outsideRootModule reports whether go test ./... skips the directory: a
// nested module, or a name that the go command ignores.
func outsideRootModule(path, name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "vendor" {
		return true
	}

	_, err := os.Stat(filepath.Join(path, "go.mod"))
	return err == nil
}

func mayName(rel string) bool {
	for _, dir := range mayNameAnEngine {
		if strings.HasPrefix(rel, dir) {
			return true
		}
	}
	return false
}

// engineNames returns each identifier and string literal of src that names
// an engine, as "<line>: <token>". The scanner drops comments, so a comment
// never matches.
func engineNames(src []byte) []string {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))

	var s scanner.Scanner
	s.Init(file, src, nil, 0)

	var names []string
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return names
		}

		if (tok == token.IDENT && engineKey.MatchString(lit)) ||
			(tok == token.STRING && strings.Contains(lit, engineEnvName)) {
			names = append(names, fmt.Sprintf("%d: %s", file.Line(pos), lit))
		}
	}
}
