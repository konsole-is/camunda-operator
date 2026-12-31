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

// Command helmfleet adds the fleet manager to the generated Helm chart. It
// copies the .yaml and .tpl files of the templates directory into
// templates/fleet-manager/ of the chart, and it appends the fleetManager
// values to values.yaml with the image of -image. It is a step of
// `make helm-generate`, after helmcli and before helmschema, not a hand edit.
// It fails when values.yaml already has fleetManager, because then the helm
// plugin did not write values.yaml again before it.
//
// Usage: helmfleet -image <repository>:<tag> [-templates dir] [chart-dir]
//
// -templates defaults to fleet-manager/deploy/chart and chart-dir to
// dist/chart.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/konsole-is/camunda-operator/hack/internal/imageref"
)

// valuesKey is the top-level key of the values that helmfleet appends.
const valuesKey = "fleetManager:"

// valuesBlock is the text that helmfleet appends to values.yaml. The two
// verbs are the quoted repository and tag. Quoted, so that YAML reads a tag
// such as 8 as a string and the values schema types it as one.
const valuesBlock = `
## Fleet manager: a web app for the Camunda clusters of this Kubernetes
## cluster. Without the values of auth it has no login. Then reach it with
## kubectl port-forward.
##
fleetManager:
  ## Set to true to install the fleet manager
  ##
  enabled: false

  image:
    repository: %s
    tag: %s
    pullPolicy: IfNotPresent

  ## The https:// address that people open, without a path. Login needs it.
  ## Register <externalUrl>/auth/callback as the redirect address at the
  ## OIDC provider.
  ##
  externalUrl: ""

  ## Login through an OIDC provider. Login is on when issuerUrl is set. Then
  ## externalUrl, clientId, clientSecretRef, and adminGroup are required. The
  ## chart does not render when one of them is missing.
  ##
  auth:
    ## The https:// address of the provider, exactly as the provider names itself
    ##
    issuerUrl: ""
    ## The client ID of the fleet manager at the provider
    ##
    clientId: ""
    ## Name of the Secret in the release namespace that holds the client secret
    ## in the key client-secret
    ##
    clientSecretRef: ""
    ## The group whose members manage the clusters and the fleet manager
    ##
    adminGroup: ""
    ## The group whose members manage the clusters only. Empty means that only
    ## the members of adminGroup get in.
    ##
    clusterManagerGroup: ""
    ## The claim that holds the groups of a person
    ##
    groupsClaim: groups
    ## The scopes of the sign-in, separated by spaces. They must hold openid.
    ##
    scopes: openid profile email

  ## An Ingress for the host of externalUrl. It needs login.
  ##
  ingress:
    enabled: false
    ## The IngressClass. Empty means the default class of the cluster.
    ##
    className: ""
    annotations: {}
    ## Name of the TLS Secret in the release namespace. Empty adds no TLS to
    ## the Ingress.
    ##
    tlsSecretName: ""

  ## Resource requests and limits. The memory grows with the number of
  ## resources in the cluster.
  ##
  resources:
    limits:
      memory: 512Mi
    requests:
      cpu: 50m
      memory: 256Mi

  ## A CA bundle that the fleet manager trusts in addition to the CAs of
  ## Node.js, for an OIDC provider, or a Git or Prometheus server, with a
  ## private CA. The ConfigMap must be in the release namespace. An empty
  ## configMapName adds no CA.
  ##
  extraCACerts:
    ## Name of the ConfigMap with the CA bundle
    ##
    configMapName: ""
    ## Key of the PEM CA bundle in the ConfigMap
    ##
    key: ca.crt

  ## The settings of the fleet manager. It reads them at its first read
  ## only. Later changes go in the ConfigMap fleet-manager-settings.
  ##
  settings:
    kubernetesClusterName: ""
    git:
      repository: ""
      branch: ""
      path: ""
      credentialsSecretRef: ""
    secretStore:
      kind: ""
      name: ""
    prometheus:
      url: ""
      credentialsSecretRef: ""
`

func main() {
	image := flag.String("image", "", "the fleet manager image, <repository>:<tag>")
	templates := flag.String(
		"templates",
		"fleet-manager/deploy/chart",
		"the directory of the chart templates of the app",
	)
	flag.Parse()

	dir := "dist/chart"
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	if err := run(dir, *templates, *image); err != nil {
		fmt.Fprintln(os.Stderr, "helmfleet:", err)
		os.Exit(1)
	}
}

func run(chartDir, templatesDir, image string) error {
	repository, tag, err := imageref.Split(image)
	if err != nil {
		return fmt.Errorf("-image: %w", err)
	}

	valuesPath := filepath.Join(chartDir, "values.yaml")
	values, err := os.ReadFile(valuesPath)
	if err != nil {
		return err
	}
	newValues, err := appendValues(string(values), repository, tag)
	if err != nil {
		return fmt.Errorf("%s: %w", valuesPath, err)
	}

	copied, err := copyTemplates(templatesDir, filepath.Join(chartDir, "templates", "fleet-manager"))
	if err != nil {
		return err
	}

	if err := os.WriteFile(valuesPath, []byte(newValues), 0o600); err != nil {
		return err
	}
	fmt.Printf("helmfleet: copied %d templates and exposed %s as fleetManager.image\n", copied, image)

	return nil
}

// appendValues returns values with the fleetManager block at the end. It
// fails when values already has a top-level fleetManager key.
func appendValues(values, repository, tag string) (string, error) {
	for line := range strings.SplitSeq(values, "\n") {
		if line == valuesKey {
			return "", errors.New(
				"values.yaml already has fleetManager, so the helm plugin did not run before helmfleet",
			)
		}
	}
	block := fmt.Sprintf(valuesBlock, strconv.Quote(repository), strconv.Quote(tag))

	return strings.TrimRight(values, "\n") + "\n" + block, nil
}

// copyTemplates replaces target with the .yaml and .tpl files of source and
// returns how many it copied. It fails when source has none.
func copyTemplates(source, target string) (int, error) {
	entries, err := os.ReadDir(source)
	if err != nil {
		return 0, err
	}
	var names []string
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if !e.IsDir() && (ext == ".yaml" || ext == ".tpl") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return 0, fmt.Errorf("no .yaml or .tpl file in %s", source)
	}

	// A template deleted from source must not stay in the chart.
	if err := os.RemoveAll(target); err != nil {
		return 0, err
	}
	if err := os.MkdirAll(target, 0o750); err != nil {
		return 0, err
	}
	for _, name := range names {
		content, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			return 0, err
		}
		if err := os.WriteFile(filepath.Join(target, name), content, 0o600); err != nil {
			return 0, err
		}
	}

	return len(names), nil
}
