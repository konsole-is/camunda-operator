/*
Copyright 2027.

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

package v1

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPostgresCA checks that a rotation can include two roots but no other payload.
func TestPostgresCA(t *testing.T) {
	t.Parallel()

	public, private, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	certificate := func(serial int64, ca bool, offset time.Duration, usage ...x509.ExtKeyUsage) []byte {
		template := &x509.Certificate{
			SerialNumber: big.NewInt(serial), BasicConstraintsValid: true, IsCA: ca, ExtKeyUsage: usage,
			NotBefore: time.Now().Add(offset - time.Hour), NotAfter: time.Now().Add(offset + time.Hour),
		}
		der, err := x509.CreateCertificate(rand.Reader, template, template, public, private)
		require.NoError(t, err)

		return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	}

	first, second := certificate(1, true, 0), certificate(2, true, 0)
	roots, err := ParsePostgresCA(bytes.Join([][]byte{first, second}, []byte("\n")))
	require.NoError(t, err)
	require.Len(t, roots, 2)
	assert.Equal(t, int64(1), roots[0].SerialNumber.Int64())
	assert.Equal(t, int64(2), roots[1].SerialNumber.Int64())

	expired, future := certificate(4, true, -2*time.Hour), certificate(5, true, 2*time.Hour)
	roots, err = ParsePostgresCA(bytes.Join([][]byte{expired, first, future}, nil))
	require.NoError(t, err)
	assert.Len(t, roots, 3)

	clientOnly := certificate(6, true, 0, x509.ExtKeyUsageClientAuth)
	for _, usage := range []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageAny} {
		server := certificate(7, true, 0, usage)
		roots, err = ParsePostgresCA(bytes.Join([][]byte{server, clientOnly}, nil))
		require.NoError(t, err)
		assert.Len(t, roots, 2)
	}

	for name, input := range map[string][]byte{
		"client authentication only":              clientOnly,
		"expired server CA and current client CA": bytes.Join([][]byte{expired, clientOnly}, nil),
		"expired":           expired,
		"not yet valid":     future,
		"gap between roots": bytes.Join([][]byte{expired, future}, nil),
		"empty":             nil,
		"whitespace":        []byte(" \n"),
		"leaf":              certificate(3, false, 0),
		"trailing text":     append(first, []byte("private")...),
		"leading text":      append([]byte("private\n"), first...),
		"private key":       append(first, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: private})...),
		"bad DER":           []byte("-----BEGIN CERTIFICATE-----\nYmFk\n-----END CERTIFICATE-----"),
		"skipped PEM":       append([]byte("-----BEGIN CERTIFICATE-----\nprivate\n"), first...),
		"headers":           bytes.Replace(first, []byte("-----\n"), []byte("-----\nNote: private\n\n"), 1),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ParsePostgresCA(input)
			require.Error(t, err)
			assert.NotContains(t, err.Error(), "private")
			assert.Empty(t, got)
		})
	}
}

// TestPostgresCACriticalExtension requires a usable CA in a rotation bundle.
func TestPostgresCACriticalExtension(t *testing.T) {
	t.Parallel()

	public, private, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	certificate := func(critical bool) []byte {
		template := &x509.Certificate{
			SerialNumber: big.NewInt(1), BasicConstraintsValid: true, IsCA: true,
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
			ExtraExtensions: []pkix.Extension{{
				Id: asn1.ObjectIdentifier{1, 2, 3, 4}, Critical: critical, Value: asn1.NullBytes,
			}},
		}
		der, err := x509.CreateCertificate(rand.Reader, template, template, public, private)
		require.NoError(t, err)
		return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	}

	critical := certificate(true)
	_, err = ParsePostgresCA(critical)
	require.Error(t, err)
	roots, err := ParsePostgresCA(append(critical, certificate(false)...))
	require.NoError(t, err)
	assert.Len(t, roots, 2)
}

// TestPostgresCAKeyAlgorithms covers certificates with unsupported signing keys.
func TestPostgresCAKeyAlgorithms(t *testing.T) {
	t.Parallel()

	for _, algorithm := range []x509.PublicKeyAlgorithm{x509.UnknownPublicKeyAlgorithm, x509.DSA} {
		assert.False(t, permitsServerAuth(&x509.Certificate{PublicKeyAlgorithm: algorithm}), "algorithm %v", algorithm)
	}
}
