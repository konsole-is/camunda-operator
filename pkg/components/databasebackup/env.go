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

package databasebackup

import (
	"fmt"
	"slices"
	"strings"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The environment contract of the upload subcommand. The Job renders these
// variables and internal/cli/upload reads them. They are the only interface
// between the two.
const (
	// EnvUploadFile is the path of the file to upload.
	EnvUploadFile = "UPLOAD_FILE"
	// EnvUploadKey is the object key the file is uploaded to.
	EnvUploadKey = "UPLOAD_KEY"
	// EnvUploadStorageName is the name of the ObjectStorageConfig. The
	// subcommand uses it in error messages.
	EnvUploadStorageName = "UPLOAD_STORAGE_NAME"
	// EnvUploadStorageSpec is the ObjectStorageConfigSpec as JSON. The spec
	// of the contract is the wire format, so the Job and the subcommand can
	// never disagree on a field.
	EnvUploadStorageSpec = "UPLOAD_STORAGE_SPEC"
	// EnvUploadCredentialKeys names the Secret keys of the contract's static
	// credentials, comma-separated in the contract's own order. Each listed
	// key arrives as its own EnvUploadCredentialPrefix<index> variable. The
	// subcommand rebuilds the Secret data from the pair, so the one mapping
	// in objectstore.CredentialsFrom serves the upload too. It is unset for
	// workload identity.
	EnvUploadCredentialKeys = "UPLOAD_CREDENTIAL_KEYS"
	// EnvUploadCredentialPrefix prefixes the indexed credential values.
	EnvUploadCredentialPrefix = "UPLOAD_CREDENTIAL_"
)

// reservedEnvPrefixes start the environment variables that a dump block must
// not supply: everything that libpq reads (PG*) and the whole upload contract
// (UPLOAD_*). The rule is prefix-based and case-sensitive like libpq, because
// a finite list cannot cover libpq. PGHOSTADDR redirects the connection even
// when PGHOST is set. PGSERVICE and PGPASSFILE swap the identity. PGOPTIONS
// injects server options.
var reservedEnvPrefixes = []string{"PG", "UPLOAD_"}

// ReservedEnv returns the names in the extraEnv of env that the Job reserves
// for itself, each name once, in the order of its first entry. A reserved
// name is any name under a reserved prefix. It returns nothing for a nil or
// clean block.
func ReservedEnv(env *v1.DumpEnvSpec) []string {
	if env == nil {
		return nil
	}
	var reserved []string
	for _, variable := range env.ExtraEnv {
		if isReservedEnv(variable.Name) && !slices.Contains(reserved, variable.Name) {
			reserved = append(reserved, variable.Name)
		}
	}

	return reserved
}

func isReservedEnv(name string) bool {
	for _, prefix := range reservedEnvPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}

// UnsafeEnvFrom returns the extraEnvFrom sources of env whose prefix does not
// neutralize the keys of the referenced Secret or ConfigMap, each as
// "source <i>". The writer of the referenced object chooses the keys. Without
// a safe prefix, a source can supply PGHOSTADDR, which libpq prefers over the
// PGHOST of the Job, and redirect the dump with the credentials of the Job.
func UnsafeEnvFrom(env *v1.DumpEnvSpec) []string {
	if env == nil {
		return nil
	}
	var unsafe []string
	for i, source := range env.ExtraEnvFrom {
		if !SafeEnvFromPrefix(source.Prefix) {
			unsafe = append(unsafe, fmt.Sprintf("source %d (prefix %q)", i, source.Prefix))
		}
	}

	return unsafe
}

// SafeEnvFromPrefix reports whether prefix guarantees that no key of an
// envFrom source can land on a reserved name. A safe prefix is non-empty,
// starts with no reserved prefix, and is no head of one. For example, the
// prefix "P" plus the key "GHOST" spells PGHOST.
func SafeEnvFromPrefix(prefix string) bool {
	if prefix == "" {
		return false
	}
	for _, reserved := range reservedEnvPrefixes {
		if strings.HasPrefix(prefix, reserved) || strings.HasPrefix(reserved, prefix) {
			return false
		}
	}

	return true
}
