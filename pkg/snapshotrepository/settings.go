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

package snapshotrepository

import (
	"fmt"
	"net/url"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
	"github.com/konsole-is/camunda-operator/pkg/logicalbackup"
)

// defaultAzureEndpointSuffix is the endpoint suffix that an azure client
// assumes when it is given none.
const defaultAzureEndpointSuffix = "core.windows.net"

// Repository is an ObjectStorageConfig reduced to what a snapshot repository
// in it needs.
type Repository struct {
	settings            esadmin.RepositoryConfig
	azureEndpointSuffix string
}

// Type returns the type of the repository.
func (r Repository) Type() esadmin.RepositoryType {
	return r.settings.Type
}

// AzureEndpointSuffix returns the endpoint suffix that the azure client of the
// server must be given. It is empty for the public Azure endpoint, which the
// client assumes, and for every other storage type.
func (r Repository) AzureEndpointSuffix() string {
	return r.azureEndpointSuffix
}

// At returns the settings of the repository over the prefix basePath of the
// bucket.
func (r Repository) At(basePath string) esadmin.RepositoryConfig {
	settings := r.settings
	settings.BasePath = basePath

	return settings
}

// RepositoryConfig returns the settings of the snapshot repository that the
// operator registers for server. Every server writes under its own namespace
// and name prefix of the shared bucket.
//
// A bucket that does not resolve yields the zero value, which esadmin
// rejects before it reaches the server.
func RepositoryConfig(server metav1.Object, bucket *v1.ObjectStorageConfig) esadmin.RepositoryConfig {
	repo, err := Resolve(bucket)
	if err != nil {
		return esadmin.RepositoryConfig{}
	}

	return repo.At(logicalbackup.ClusterPrefix(bucket.BasePath(), server.GetNamespace(), server.GetName()))
}

// Fingerprint returns a key of the registration of the repository of server
// with the settings config. Two registrations in one Elasticsearch get the
// same key only when it holds the same repository after both. The key changes
// when server is created again under its name, because the new server can sit
// on a new Elasticsearch that holds no repository.
func Fingerprint(server metav1.Object, config esadmin.RepositoryConfig) string {
	return fmt.Sprintf("%s|%s|%+v", server.GetUID(), RepositoryName(server), config)
}

// Resolve reduces bucket, which must not be nil, to the repository that a
// server registers in it. The error says why the bucket cannot back a
// repository: its declared type and block disagree, or it is an azure
// container whose endpoint the server cannot address.
func Resolve(bucket *v1.ObjectStorageConfig) (Repository, error) {
	spec := bucket.Spec

	switch spec.Type {
	case v1.ObjectStorageTypeS3:
		if spec.S3 == nil {
			break
		}

		return Repository{settings: esadmin.RepositoryConfig{
			Type:            esadmin.RepositoryTypeS3,
			Bucket:          spec.S3.BucketName,
			Endpoint:        spec.S3.Endpoint,
			Region:          spec.S3.SigningRegion(),
			PathStyleAccess: spec.S3.ForcePathStyle,
		}}, nil

	case v1.ObjectStorageTypeGCS:
		if spec.GCS == nil {
			break
		}

		return Repository{settings: esadmin.RepositoryConfig{
			Type:   esadmin.RepositoryTypeGCS,
			Bucket: spec.GCS.BucketName,
		}}, nil

	case v1.ObjectStorageTypeAzureBlob:
		if spec.AzureBlob == nil {
			break
		}

		suffix, ok := azureEndpointSuffix(spec.AzureBlob)
		if !ok {
			// The endpoint itself is never echoed back. This message reaches
			// a status condition, which every reader of the object can see,
			// and an endpoint carries a shared access signature or a password
			// often enough that none of it may go there. Naming the contract
			// is enough to find the field.
			return Repository{}, fmt.Errorf(
				"the endpoint of ObjectStorageConfig %q is one that Elasticsearch cannot address: "+
					"an azure repository takes an endpoint suffix of the form "+
					"https://<account>.blob.<suffix>, with no port, path, query, fragment, "+
					"or credentials",
				bucket.Name,
			)
		}

		resolved := Repository{settings: esadmin.RepositoryConfig{
			Type:   esadmin.RepositoryTypeAzure,
			Bucket: spec.AzureBlob.Container,
		}}
		if suffix != defaultAzureEndpointSuffix {
			resolved.azureEndpointSuffix = suffix
		}

		return resolved, nil
	}

	return Repository{}, fmt.Errorf(
		"ObjectStorageConfig %q declares type %s without the matching block",
		bucket.Name, spec.Type,
	)
}

// azureEndpointSuffix reduces the service endpoint of an azure container to
// the endpoint suffix that the server takes, and reports whether it could.
//
// The server addresses an account as https://<account>.blob.<suffix> and
// configures only the suffix, so it serves the public Azure endpoint and the
// sovereign clouds, and nothing else. An emulator that addresses the account
// through a path, such as Azurite, has no suffix to give: it is rejected here
// rather than silently registered against the public endpoint of the account,
// which is a different store than the contract names.
func azureEndpointSuffix(storage *v1.AzureBlobStorage) (string, bool) {
	if storage.Endpoint == "" {
		return defaultAzureEndpointSuffix, true
	}

	// Only the scheme and the host survive into the suffix, so an endpoint
	// that carries anything else says something the suffix cannot. Dropping a
	// port, a path, a query, a fragment, or credentials silently would leave
	// the repository addressing a store the contract did not name.
	endpoint, err := url.Parse(storage.ServiceEndpoint())
	if err != nil ||
		endpoint.Scheme != "https" ||
		endpoint.Path != "" ||
		endpoint.Port() != "" ||
		endpoint.RawQuery != "" ||
		endpoint.Fragment != "" ||
		endpoint.User != nil {
		return "", false
	}

	suffix, found := strings.CutPrefix(endpoint.Host, storage.AccountName+".blob.")
	if !found || suffix == "" {
		return "", false
	}

	return suffix, true
}
