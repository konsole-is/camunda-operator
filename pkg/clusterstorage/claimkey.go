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

package clusterstorage

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/types"

	"github.com/konsole-is/camunda-operator/pkg/hostfold"
)

// ClaimKey returns the backend that s addresses, as the key of its storage
// claim. Two contracts that name one address give one key, and a contract
// that is edited to another address gives another key.
//
// A search key is "elasticsearch|", then the scheme and the host of the
// endpoint, and its port as a number (80 for http, 443 for https when the URL
// names none). The path of the endpoint is left out: Optimize connects to the
// host and the port, so two endpoints that differ in the path reach one
// Elasticsearch for at least one writer. A database key is "rdbms|", then the
// host, the port, and the database name. Every host goes through
// hostfold.FoldHost, and a bare Service name takes the namespace of the
// contract.
//
// A value that names no address, or an endpoint that is no URL, returns a
// CauseNoAddress failure that names the contract.
func (s *Storage) ClaimKey() (string, *Failure) {
	key, err := s.claimKey()
	if err != nil {
		return "", &Failure{
			Cause:   CauseNoAddress,
			Object:  contractKind,
			Key:     s.Key,
			Message: fmt.Sprintf("%s %q: %s", contractKind, s.Key.Namespace+"/"+s.Key.Name, err),
		}
	}

	return key, nil
}

func (s *Storage) claimKey() (string, error) {
	switch s.Kind {
	case KindSearch:
		if s.Search == nil {
			return "", errors.New("the search contract has no elasticsearch block")
		}
		endpoint, err := normalizeEndpoint(s.Search.Endpoint, s.Key.Namespace)
		if err != nil {
			return "", err
		}

		return camundaTypeElasticsearch + "|" + endpoint, nil
	case KindDatabase:
		if s.Database == nil {
			return "", errors.New("the database contract has no rdbms block")
		}

		return DatabaseClaimKey(s.Key.Namespace, s.Database.Host, s.Database.Port, s.Database.DatabaseName), nil
	default:
		return "", fmt.Errorf("unknown storage kind %q", s.Kind)
	}
}

// DatabaseClaimKey returns the claim key of a database from its parts, the
// key that ClaimKey gives for a value with these parts. namespace is the
// namespace of the contract, which a bare host takes.
func DatabaseClaimKey(namespace, host string, port int32, databaseName string) string {
	// The host of a DatabaseServerConfig is written by hand, so an IPv6
	// literal arrives with or without the brackets of a URL authority. Both
	// name one server, and JoinHostPort writes the one spelling that a reader
	// of the key can take apart again.
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	host = qualifyHost(hostfold.FoldHost(host), namespace)
	address := net.JoinHostPort(host, strconv.Itoa(int(port)))

	return camundaTypeRDBMS + "|" + address + "/" + databaseName
}

// normalizeEndpoint renders the address of an Elasticsearch endpoint the way
// ClaimKey documents it: the scheme, the host, and the port, and nothing of
// the path.
func normalizeEndpoint(endpoint, namespace string) (string, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parsing the Elasticsearch endpoint %q: %w", endpoint, err)
	}
	if parsed.Scheme == "" || parsed.Hostname() == "" {
		return "", fmt.Errorf("the Elasticsearch endpoint %q names no scheme or no host", endpoint)
	}

	scheme := strings.ToLower(parsed.Scheme)
	port := 80
	if scheme == "https" {
		port = 443
	}
	// The number renders one spelling for ":09200" and ":9200", so one address
	// gives one key.
	if written := parsed.Port(); written != "" {
		port, err = strconv.Atoi(written)
		if err != nil {
			return "", fmt.Errorf("the Elasticsearch endpoint %q has no numeric port: %w", endpoint, err)
		}
	}

	// Hostname strips the brackets of an IPv6 literal, and JoinHostPort puts
	// them back. Without them the address reads as another host and another
	// port.
	host := qualifyHost(hostfold.FoldHost(parsed.Hostname()), namespace)

	return scheme + "://" + net.JoinHostPort(host, strconv.Itoa(port)), nil
}

// qualifyHost returns a folded host with the Service namespace a bare name
// resolves in. A name with no dot is a Service of the namespace the pods run
// in, which is the namespace of the contract, so "es" in two namespaces is two
// backends and "es" beside "es.<namespace>.svc" is one. A qualified name, an
// IP literal, and a host with no namespace to take stay as they are.
func qualifyHost(host, namespace string) string {
	if namespace == "" || strings.Contains(host, ".") || net.ParseIP(strings.Trim(host, "[]")) != nil {
		return host
	}

	return host + "." + namespace + ".svc"
}

// Contract returns the contract that holds the address of the backend of s,
// or the empty string when the value names none. A search contract is the
// contract that the cluster names, and a database contract is the
// DatabaseServerConfig and the database name. Each stays one value when the
// address moves. See storagewriter.Writer.Contract.
func (s *Storage) Contract() string {
	switch {
	case s.Kind == KindSearch && s.Key.Name != "":
		return camundaTypeElasticsearch + "|" + s.Key.Namespace + "/" + s.Key.Name
	case s.Kind == KindDatabase && s.Database != nil && s.Database.Server.Name != "":
		return DatabaseContract(s.Database.Server, s.Database.DatabaseName)
	default:
		return ""
	}
}

// DatabaseContract returns the contract string of a database from its
// parts, the string that Contract gives for a value with these parts.
func DatabaseContract(server types.NamespacedName, databaseName string) string {
	return camundaTypeRDBMS + "|" + server.Namespace + "/" + server.Name + "/" + databaseName
}

// CamundaType returns the Camunda name of the kind of s, see Kind.CamundaType.
func (s *Storage) CamundaType() string {
	return s.Kind.CamundaType()
}
