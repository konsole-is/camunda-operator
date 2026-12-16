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

package utils

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilrand "k8s.io/apimachinery/pkg/util/rand"
)

// CurlImage is the pinned curl image of the in-cluster helper pods.
// renovate: datasource=docker depName=curlimages/curl
const CurlImage = "curlimages/curl:8.23.0"

// fileNamePattern is what a file of CamundaRequest.Files can be called: a
// plain file name that is safe inside the shell script of the helper pod.
var fileNamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// CamundaAuth is how one call authenticates. BasicAuth and ClientCredentials
// implement it. Each contributes the variables the helper pod reads its
// credentials from, and the shell that defines the function every call goes
// through.
//
// The methods are unexported on purpose, so this package holds every
// authentication mode. A caller outside it selects a mode, and cannot add
// one.
type CamundaAuth interface {
	// env returns the variables of the helper pod.
	env() []corev1.EnvVar
	// script returns shell that defines the function camunda_curl, which
	// takes curl arguments and adds the authentication of this mode.
	script() string
}

// BasicAuth sends a user and a password with curl -u. The password, and the
// user unless Username names one, come from a Secret that the pod reads
// through secretKeyRef, so the password never appears in the pod spec.
type BasicAuth struct {
	// Username is the user to sign in as. Set it for a Secret that holds the
	// password alone. It wins over UsernameKey.
	Username string
	// Secret is the Secret in the namespace of the helper pod that holds the
	// user under UsernameKey and PasswordKey.
	Secret      string
	UsernameKey string
	PasswordKey string
}

func (a BasicAuth) env() []corev1.EnvVar {
	user := SecretEnv("CAMUNDA_USER", a.Secret, a.UsernameKey)
	if a.Username != "" {
		user = corev1.EnvVar{Name: "CAMUNDA_USER", Value: a.Username}
	}

	return []corev1.EnvVar{user, SecretEnv("CAMUNDA_PASSWORD", a.Secret, a.PasswordKey)}
}

func (a BasicAuth) script() string {
	return `camunda_curl() { curl -sS -L -u "$CAMUNDA_USER:$CAMUNDA_PASSWORD" "$@"; }`
}

// ClientCredentials reads an access token with the OAuth client-credentials
// grant, then sends it as a bearer token. Both requests happen inside the one
// helper pod, so the token never reaches the output of the suite.
type ClientCredentials struct {
	// TokenURL is the token endpoint of the identity provider.
	TokenURL string
	// ClientID and Audience are sent as form fields.
	ClientID string
	Audience string
	// Secret is the Secret in the namespace of the helper pod that holds the
	// client secret under SecretKey.
	Secret    string
	SecretKey string
}

func (a ClientCredentials) env() []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "CAMUNDA_TOKEN_URL", Value: a.TokenURL},
		{Name: "CAMUNDA_CLIENT_ID", Value: a.ClientID},
		{Name: "CAMUNDA_AUDIENCE", Value: a.Audience},
		SecretEnv("CAMUNDA_CLIENT_SECRET", a.Secret, a.SecretKey),
	}
}

// The token endpoint answers JSON, and the curl image carries no jq, so the
// token is cut out with sed. An empty result fails the pod, because a call
// without a token would otherwise look like an authorization problem of the
// cluster under test.
func (a ClientCredentials) script() string {
	return `CAMUNDA_TOKEN=$(curl -sS -X POST ` +
		`-d grant_type=client_credentials ` +
		`--data-urlencode "client_id=$CAMUNDA_CLIENT_ID" ` +
		`--data-urlencode "client_secret=$CAMUNDA_CLIENT_SECRET" ` +
		`--data-urlencode "audience=$CAMUNDA_AUDIENCE" ` +
		`"$CAMUNDA_TOKEN_URL" | ` +
		`sed -n 's/.*"access_token"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')
if [ -z "$CAMUNDA_TOKEN" ]; then echo "no access_token from $CAMUNDA_TOKEN_URL" >&2; exit 1; fi
camunda_curl() { curl -sS -L -H "Authorization: Bearer $CAMUNDA_TOKEN" "$@"; }`
}

// anonymousScript is the mode of a nil CamundaAuth: no credentials at all,
// which is how the suite proves that an endpoint refuses an anonymous call.
const anonymousScript = `camunda_curl() { curl -sS -L "$@"; }`

// CamundaRequest is one call from a helper pod against the Orchestration
// Cluster REST API of a CamundaCluster.
type CamundaRequest struct {
	// Namespace is where the helper pod runs. Name distinguishes the pod;
	// a random suffix makes every pod unique.
	Namespace string
	Name      string
	// Method and URL are the HTTP method and the full URL of the call.
	Method string
	URL    string
	// Auth is how the call authenticates. A nil Auth sends no credentials.
	Auth CamundaAuth
	// Files are written into /tmp of the pod before the call, by file name,
	// so a form part can upload them (-F resources=@/tmp/<name>). A name is
	// letters, digits, dots, dashes, and underscores only.
	Files map[string]string
	// Args are extra curl arguments: headers, a JSON body, form parts.
	Args []string
	// Timeout bounds the helper pod.
	Timeout time.Duration
}

// CamundaResponse is the result of one call, after curl followed every
// redirect.
type CamundaResponse struct {
	// Status is the status code of the final response.
	Status int
	// URL is the URL the call ended at. It differs from the URL of the
	// request when the server redirected, which is what proves an OIDC login
	// redirect.
	URL string
	// Body is the body of the final response.
	Body string
}

// undeliveredDetail is the detail of the problem that the Camunda gateway
// answers when it finds no partition to deliver a request to.
const undeliveredDetail = "Expected to handle request, but request could not be delivered"

// Undelivered reports whether r is the answer of a Camunda gateway that found
// no partition to deliver the request to. No broker saw such a request.
// Another 503 UNAVAILABLE, such as a connect timeout, is false.
func (r CamundaResponse) Undelivered() bool {
	if r.Status != http.StatusServiceUnavailable {
		return false
	}

	var problem struct {
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal([]byte(r.Body), &problem); err != nil {
		return false
	}

	return problem.Title == "UNAVAILABLE" && problem.Detail == undeliveredDetail
}

// CamundaREST performs req with curl, follows redirects, and returns the
// final status code, the final URL, and the body. A curl failure (for example
// a connection refused) is an error, and so is a token that the identity
// provider does not give out.
func CamundaREST(req CamundaRequest) (CamundaResponse, error) {
	var env []corev1.EnvVar
	auth := anonymousScript
	if req.Auth != nil {
		env = append(env, req.Auth.env()...)
		auth = req.Auth.script()
	}

	var script strings.Builder
	for i, name := range slices.Sorted(maps.Keys(req.Files)) {
		if !fileNamePattern.MatchString(name) {
			return CamundaResponse{}, fmt.Errorf("file name %q is not a plain file name", name)
		}
		envName := "CAMUNDA_FILE_" + strconv.Itoa(i)
		env = append(env, corev1.EnvVar{Name: envName, Value: req.Files[name]})
		fmt.Fprintf(&script, "printf '%%s' \"$%s\" > '/tmp/%s'\n", envName, name)
	}

	script.WriteString(auth)
	// $0 is "curl", the remaining arguments are the curl arguments. The
	// status code comes first, the final URL second, the body after them.
	script.WriteString(
		"\ncamunda_curl -o /tmp/response -w '%{http_code}\\n%{url_effective}\\n' \"$@\"\n" +
			"cat /tmp/response",
	)

	args := append([]string{"-ec", script.String(), "curl", "-X", req.Method}, req.Args...)
	args = append(args, req.URL)

	out, err := RunPod(&corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "curl-" + req.Name + "-" + utilrand.String(5),
			Namespace: req.Namespace,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{
				Name:    "curl",
				Image:   CurlImage,
				Command: []string{"sh"},
				Args:    args,
				Env:     env,
			}},
		},
	}, req.Timeout)
	if err != nil {
		return CamundaResponse{Body: out}, err
	}

	code, rest, _ := strings.Cut(out, "\n")
	url, body, _ := strings.Cut(rest, "\n")
	status, err := strconv.Atoi(strings.TrimSpace(code))
	if err != nil {
		return CamundaResponse{Body: out}, fmt.Errorf(
			"parsing the status code of %s %s: %w", req.Method, req.URL, err,
		)
	}

	return CamundaResponse{Status: status, URL: strings.TrimSpace(url), Body: body}, nil
}

// SecretEnv returns an environment variable that reads key of the Secret
// name in the namespace of the pod.
func SecretEnv(envName, name, key string) corev1.EnvVar {
	return corev1.EnvVar{
		Name: envName,
		ValueFrom: &corev1.EnvVarSource{
			SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: name},
				Key:                  key,
			},
		},
	}
}

// BackupPositions returns the checkpoint position of the newest
// primary-storage backup of each partition, by partition id, from a body of
// the backup runtime state endpoint of a broker.
//
// A partition that holds no backup is absent from the map.
func BackupPositions(body []byte) (map[int]int64, error) {
	var state struct {
		BackupStates []struct {
			PartitionID int `json:"partitionId"`
			// Not checkpointTimestamp: Camunda 8.9.23 writes the time that
			// the backup was confirmed there, not created as its docs say,
			// and that time can come after the exporter passed the checkpoint.
			Position int64 `json:"checkpointPosition"`
		} `json:"backupStates"`
	}
	if err := json.Unmarshal(body, &state); err != nil {
		return nil, fmt.Errorf("decoding the backup runtime state: %w", err)
	}

	positions := map[int]int64{}
	for _, backup := range state.BackupStates {
		positions[backup.PartitionID] = max(positions[backup.PartitionID], backup.Position)
	}

	return positions, nil
}

// ExporterPositions returns the exported position of each partition, by
// partition id, from the unaligned psql output of
// "SELECT partition_id, last_exported_position FROM exporter_position". Empty
// output gives an empty map.
func ExporterPositions(out string) (map[int]int64, error) {
	positions := map[int]int64{}
	for line := range strings.Lines(strings.TrimSpace(out)) {
		partition, position, ok := strings.Cut(strings.TrimSpace(line), "|")
		if !ok {
			return nil, fmt.Errorf("reading the exporter position row %q", line)
		}

		id, err := strconv.Atoi(partition)
		if err != nil {
			return nil, fmt.Errorf("reading the partition of the exporter position row %q: %w", line, err)
		}

		exported, err := strconv.ParseInt(position, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("reading the position of the exporter position row %q: %w", line, err)
		}

		positions[id] = exported
	}

	return positions, nil
}

// UncoveredPartitions returns, in ascending order, each partition of exported
// that no backup in backups covers. A backup covers an exported position when
// its checkpoint position is at or past it. The restore application refuses
// a partition that no backup covers. A partition without a backup is
// uncovered.
func UncoveredPartitions(exported, backups map[int]int64) []int {
	var uncovered []int
	for _, partition := range slices.Sorted(maps.Keys(exported)) {
		if position, ok := backups[partition]; !ok || position < exported[partition] {
			uncovered = append(uncovered, partition)
		}
	}

	return uncovered
}
