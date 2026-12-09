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

// Bucket is an ObjectStorageConfig reduced to what a snapshot repository in it
// needs.
type Bucket struct {
	// Settings are the repository settings, with no base path.
	Settings esadmin.RepositoryConfig
	// AzureEndpointSuffix is the endpoint suffix that the azure client of the
	// server must be given. It is empty for the public Azure endpoint, which
	// the client assumes, and for every other storage type.
	AzureEndpointSuffix string
}

// RepositoryConfig returns the settings of the snapshot repository that the
// operator registers for server. Every server writes under its own namespace
// and name prefix of the shared bucket.
//
// A bucket that does not resolve yields the zero value, which esadmin
// rejects before it reaches the server.
func RepositoryConfig(server metav1.Object, bucket *v1.ObjectStorageConfig) esadmin.RepositoryConfig {
	return RepositoryConfigAt(
		bucket,
		logicalbackup.ClusterPrefix(bucket.BasePath(), server.GetNamespace(), server.GetName()),
	)
}

// RepositoryConfigAt is RepositoryConfig with the prefix given by the caller.
// A restore registers a repository over the prefix that the backup wrote
// under, which is the prefix of the source server and not of the server the
// repository is registered on.
//
// A bucket that does not resolve yields the zero value, which esadmin rejects
// before it reaches the server.
func RepositoryConfigAt(bucket *v1.ObjectStorageConfig, basePath string) esadmin.RepositoryConfig {
	resolved, err := Resolve(bucket)
	if err != nil {
		return esadmin.RepositoryConfig{}
	}

	settings := resolved.Settings
	settings.BasePath = basePath

	return settings
}

// Resolve reduces bucket, which must not be nil, to the repository that a
// server registers in it. The error says why the bucket cannot back a
// repository: its declared type and block disagree, or it is an azure
// container whose endpoint the server cannot address.
func Resolve(bucket *v1.ObjectStorageConfig) (Bucket, error) {
	spec := bucket.Spec

	switch spec.Type {
	case v1.ObjectStorageTypeS3:
		if spec.S3 == nil {
			break
		}

		return Bucket{Settings: esadmin.RepositoryConfig{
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

		return Bucket{Settings: esadmin.RepositoryConfig{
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
			return Bucket{}, fmt.Errorf(
				"the endpoint of ObjectStorageConfig %q is one that Elasticsearch cannot address: "+
					"an azure repository takes an endpoint suffix of the form "+
					"https://<account>.blob.<suffix>, with no port, path, query, fragment, "+
					"or credentials",
				bucket.Name,
			)
		}

		resolved := Bucket{Settings: esadmin.RepositoryConfig{
			Type:   esadmin.RepositoryTypeAzure,
			Bucket: spec.AzureBlob.Container,
		}}
		if suffix != defaultAzureEndpointSuffix {
			resolved.AzureEndpointSuffix = suffix
		}

		return resolved, nil
	}

	return Bucket{}, fmt.Errorf(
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
