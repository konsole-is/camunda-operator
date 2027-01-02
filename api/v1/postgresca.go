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
	"crypto/x509"
	"encoding/pem"
	"errors"
	"slices"
	"time"
)

// ParsePostgresCA requires a PEM bundle with a current CA that permits server authentication.
// It returns all CA certificates and rejects PEM headers and other data except whitespace.
// Retry at Cert.NotBefore on x509.CertificateInvalidError.
// The caller must verify the server certificate against these CAs.
func ParsePostgresCA(data []byte) ([]*x509.Certificate, error) {
	var roots []*x509.Certificate
	for data = bytes.TrimSpace(data); len(data) != 0; {
		block, rest := pem.Decode(data)
		// Decode skips malformed blocks and leading text. Neither belongs in a public Secret.
		consumed := data[:len(data)-len(rest)]
		if block == nil || !bytes.HasPrefix(data, []byte("-----BEGIN CERTIFICATE-----")) ||
			bytes.Count(
				consumed,
				[]byte("-----BEGIN "),
			) != 1 || block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
			return nil, errors.New("expected only PEM certificates")
		}

		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil || !cert.IsCA || (cert.KeyUsage != 0 && cert.KeyUsage&x509.KeyUsageCertSign == 0) {
			return nil, errors.New("expected a CA certificate")
		}

		roots = append(roots, cert)
		data = bytes.TrimSpace(rest)
	}

	if len(roots) == 0 {
		return nil, errors.New("the CA bundle is empty")
	}

	now := time.Now()
	var next *x509.Certificate
	for _, root := range roots {
		if !permitsServerAuth(root) || now.After(root.NotAfter) || root.NotAfter.Before(root.NotBefore) {
			continue
		}
		if !now.Before(root.NotBefore) {
			return roots, nil
		}
		if next == nil || root.NotBefore.Before(next.NotBefore) {
			next = root
		}
	}
	if next != nil {
		return nil, x509.CertificateInvalidError{
			Cert:   next,
			Reason: x509.Expired,
			Detail: "the next CA becomes valid at " + next.NotBefore.Format(time.RFC3339),
		}
	}
	return nil, errors.New("no CA certificate is currently valid for server authentication")
}

// Go checks extended key usage on the whole chain, including the root.
func permitsServerAuth(root *x509.Certificate) bool {
	if len(root.UnhandledCriticalExtensions) != 0 ||
		root.PublicKeyAlgorithm == x509.UnknownPublicKeyAlgorithm || root.PublicKeyAlgorithm == x509.DSA {
		return false
	}
	if len(root.ExtKeyUsage) == 0 && len(root.UnknownExtKeyUsage) == 0 {
		return true
	}
	return slices.Contains(root.ExtKeyUsage, x509.ExtKeyUsageServerAuth) ||
		slices.Contains(root.ExtKeyUsage, x509.ExtKeyUsageAny)
}
