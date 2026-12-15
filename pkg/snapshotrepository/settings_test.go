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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/esadmin"
)

func s3Bucket(auth v1.S3StorageAuth) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeS3,
			S3:   &v1.S3Storage{BucketName: "camunda-backups", BasePath: "clusters", Region: "eu-west-1", Auth: auth},
		},
	}
}

func gcsBucket(auth v1.GCSStorageAuth) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeGCS,
			GCS:  &v1.GCSStorage{BucketName: "camunda-backups", BasePath: "clusters", Auth: auth},
		},
	}
}

func azureBucket(auth v1.AzureBlobStorageAuth, endpoint string) *v1.ObjectStorageConfig {
	return &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
		Spec: v1.ObjectStorageConfigSpec{
			Type: v1.ObjectStorageTypeAzureBlob,
			AzureBlob: &v1.AzureBlobStorage{
				AccountName: "camundabackups",
				Container:   "backups",
				BasePath:    "clusters",
				Endpoint:    endpoint,
				Auth:        auth,
			},
		},
	}
}

func TestRepositoryConfigOfEachStorageType(t *testing.T) {
	t.Parallel()

	server := &metav1.ObjectMeta{Name: "my-cluster", Namespace: "my-ns"}

	s3 := RepositoryConfig(server, s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}))
	assert.Equal(
		t, esadmin.RepositoryConfig{
			Type:     esadmin.RepositoryTypeS3,
			Bucket:   "camunda-backups",
			BasePath: "clusters/my-ns/my-cluster",
			Region:   "eu-west-1",
		}, s3,
	)

	gcs := RepositoryConfig(server, gcsBucket(v1.GCSStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}))
	assert.Equal(
		t, esadmin.RepositoryConfig{
			Type:     esadmin.RepositoryTypeGCS,
			Bucket:   "camunda-backups",
			BasePath: "clusters/my-ns/my-cluster",
		}, gcs,
	)

	// The blob container, never the storage account, is what an azure
	// repository addresses.
	azure := RepositoryConfig(
		server, azureBucket(v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}, ""),
	)
	assert.Equal(
		t, esadmin.RepositoryConfig{
			Type:     esadmin.RepositoryTypeAzure,
			Bucket:   "backups",
			BasePath: "clusters/my-ns/my-cluster",
		}, azure,
	)
}

// A restore registers the repository over the prefix of the source server,
// so the prefix is the one the caller gives, not one of the bucket.
func TestAtTakesThePrefixOfTheCaller(t *testing.T) {
	t.Parallel()

	repo, err := Resolve(s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}))
	require.NoError(t, err)

	config := repo.At("clusters/source-ns/source")
	assert.Equal(t, "clusters/source-ns/source", config.BasePath)
	assert.Equal(t, "camunda-backups", config.Bucket)
}

// A bucket that the contract addresses by endpoint and gives no region of
// its own is registered with the placeholder region, which is what the
// broker and the CLI send for the same bucket. The server signs each request
// for the region of the repository, so a repository that resolved a
// different one would be rejected by a store that enforces the region.
func TestRepositoryConfigOfAnEndpointWithoutARegion(t *testing.T) {
	t.Parallel()

	server := &metav1.ObjectMeta{Name: "my-cluster", Namespace: "my-ns"}

	bucket := s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity})
	bucket.Spec.S3.Region = ""
	bucket.Spec.S3.Endpoint = "http://minio.minio.svc:9000"

	config := RepositoryConfig(server, bucket)
	assert.Equal(t, v1.PlaceholderS3Region, config.Region)
	assert.Equal(t, "http://minio.minio.svc:9000", config.Endpoint)
}

// A contract whose declared type and block disagree names no bucket at all.
func TestAMismatchedBlockResolvesToNothing(t *testing.T) {
	t.Parallel()

	server := &metav1.ObjectMeta{Name: "my-cluster", Namespace: "my-ns"}
	config := &v1.ObjectStorageConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "bucket"},
		Spec:       v1.ObjectStorageConfigSpec{Type: v1.ObjectStorageTypeGCS},
	}

	_, err := Resolve(config)
	require.Error(t, err)
	assert.Equal(t, esadmin.RepositoryConfig{}, RepositoryConfig(server, config))
}

// Every storage type resolves whole.
func TestResolveAcceptsEveryStorageType(t *testing.T) {
	t.Parallel()

	for name, bucket := range map[string]*v1.ObjectStorageConfig{
		"s3":    s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}),
		"gcs":   gcsBucket(v1.GCSStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}),
		"azure": azureBucket(v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}, ""),
	} {
		_, err := Resolve(bucket)
		assert.NoError(t, err, name)
	}
}

// The server addresses an azure account as https://<account>.blob.<suffix>
// and takes only the suffix, so an endpoint that does not reduce to one
// cannot be served. Rejecting it is better than registering a repository
// against the public Azure endpoint of the account, which is a different
// store than the contract names.
func TestResolveOnAzureEndpoints(t *testing.T) {
	t.Parallel()

	auth := v1.AzureBlobStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}

	for name, tc := range map[string]struct {
		endpoint string
		suffix   string
	}{
		"the public endpoint of the account": {endpoint: "", suffix: ""},
		"a sovereign cloud": {
			endpoint: "https://camundabackups.blob.core.chinacloudapi.cn",
			suffix:   "core.chinacloudapi.cn",
		},
		"a trailing slash": {endpoint: "https://camundabackups.blob.core.windows.net/", suffix: ""},
	} {
		t.Run("accepts "+name, func(t *testing.T) {
			resolved, err := Resolve(azureBucket(auth, tc.endpoint))
			require.NoError(t, err)
			assert.Equal(t, tc.suffix, resolved.AzureEndpointSuffix())
		})
	}

	for name, endpoint := range map[string]string{
		"a path-addressed emulator": "http://azurite.azurite.svc:10000/devstoreaccount1",
		"a plain host":              "https://blob.example.com",
		"another account":           "https://other.blob.core.windows.net",
		"an explicit port":          "https://camundabackups.blob.core.windows.net:8443",
		"a query string":            "https://camundabackups.blob.core.windows.net?sv=2021-08-06&sig=abc",
		"a fragment":                "https://camundabackups.blob.core.windows.net#frag",
		"credentials in the URL":    "https://user:pass@camundabackups.blob.core.windows.net",
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			_, err := Resolve(azureBucket(auth, endpoint))
			require.Error(t, err)
			// The message reaches a status condition, which every reader of
			// the object can see. An endpoint carries a shared access
			// signature or a password often enough that none of it may be
			// echoed back. The message names the contract.
			assert.NotContains(t, err.Error(), endpoint)
			assert.Contains(t, err.Error(), "bucket")
		})
	}
}

// A fingerprint stays the same while the server and its settings stay the
// same, and changes with each input that makes Elasticsearch hold a different
// registration.
func TestFingerprintChangesWithEachInputOfTheRegistration(t *testing.T) {
	t.Parallel()

	server := &metav1.ObjectMeta{Name: "search", Namespace: "first", UID: "uid-1"}
	config := RepositoryConfig(server, s3Bucket(v1.S3StorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}))
	fingerprint := Fingerprint(server, config)

	assert.Equal(t, fingerprint, Fingerprint(server.DeepCopy(), config), "same server, same settings")

	recreated := server.DeepCopy()
	recreated.UID = "uid-2"
	assert.NotEqual(t, fingerprint, Fingerprint(recreated, config), "a server created again under the same name")

	moved := server.DeepCopy()
	moved.Namespace = "second"
	assert.NotEqual(t, fingerprint, Fingerprint(moved, config), "a server of the same name in another namespace")

	changed := RepositoryConfig(server, gcsBucket(v1.GCSStorageAuth{Type: v1.ObjectStorageAuthTypeWorkloadIdentity}))
	assert.NotEqual(t, fingerprint, Fingerprint(server, changed), "other settings")
}
