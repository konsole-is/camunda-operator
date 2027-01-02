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

package cloudnativepg

import (
	"crypto/x509"
	"errors"
	"fmt"
	"time"

	"github.com/sourcehawk/operator-component-framework/pkg/component"
	"github.com/sourcehawk/operator-component-framework/pkg/feature"
	"github.com/sourcehawk/operator-component-framework/pkg/primitives/secret"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/cert"
	"k8s.io/utils/ptr"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/ownedchild"
	"github.com/konsole-is/camunda-operator/pkg/secretref"
	"github.com/konsole-is/camunda-operator/pkg/wrappers/databaseserverconfig"
)

// CAKey holds only public CA certificates in both the source and the published Secret.
const CAKey = "ca.crt"

// ContractState holds the live inputs to publication for one reconciliation.
type ContractState struct {
	// CA names the verified public copy, or nil while it is unavailable.
	CA *v1.LocalSecretKeyRef
	// Held limits archive updates to this live contract while a CA or credential is unavailable.
	Held *v1.DatabaseServerConfig
	// Withdrawn names a cluster collision that requires removal of the owned contract.
	Withdrawn string
	// Taken blocks writes to a contract held by another owner or by an administrator.
	Taken string
	// ArchiveTaken disables recovery while another owner holds the archive.
	ArchiveTaken string
}

// PublicCASecret returns an immutable public CA bundle and the expiry of a verified server chain.
// It rejects a malformed bundle or a server certificate that fails verification for the read-write Service.
func PublicCASecret(server *Server, bundle, chain []byte) (*corev1.Secret, time.Time, error) {
	roots, err := v1.ParsePostgresCA(bundle)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("invalid CA bundle: %w", err)
	}

	certs, err := cert.ParseCertsPEM(chain)
	if err != nil {
		return nil, time.Time{}, errors.New("invalid server certificate")
	}

	options := x509.VerifyOptions{
		DNSName: ReadWriteHost(server), Roots: x509.NewCertPool(), Intermediates: x509.NewCertPool(),
	}
	for _, root := range roots {
		options.Roots.AddCert(root)
	}
	for _, intermediate := range certs[1:] {
		options.Intermediates.AddCert(intermediate)
	}

	chains, err := certs[0].Verify(options)
	if err != nil {
		return nil, time.Time{}, errors.New("the server certificate does not verify for this host and CA bundle")
	}

	expires := certs[0].NotAfter
	for _, certificate := range chains[0] {
		if certificate.NotAfter.Before(expires) {
			expires = certificate.NotAfter
		}
	}

	public, err := cert.EncodeCertificates(roots...)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("encoding public CA certificates: %w", err)
	}

	copySecret := &corev1.Secret{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{
			Namespace: server.Namespace,
			Labels:    managedLabels(server),
			OwnerReferences: []metav1.OwnerReference{
				*metav1.NewControllerRef(server, v1.GroupVersion.WithKind(server.GetKind())),
			},
		},
		Immutable: new(true),
		Data:      map[string][]byte{CAKey: public},
	}
	copySecret.Name = ClusterName(server) + "-public-ca-" + secretref.DataDigest(copySecret)

	return copySecret, expires, nil
}

// ContractComponent publishes the endpoint, credentials and verified CA together.
// It waits for the superuser Secret. It leaves the request and outcome of a recovery to their own writers.
// With that Secret present, a missing CA or credential key still permits recovery updates on the same endpoint.
func ContractComponent(server *Server, values Resolved, state ContractState) (*component.Component, error) {
	superuser, err := secret.NewBuilder(superuserSecretRef(server)).Build()
	if err != nil {
		return nil, err
	}

	desired := &v1.DatabaseServerConfig{
		ObjectMeta: metav1.ObjectMeta{
			Name:      values.DatabaseServerConfig,
			Namespace: server.Namespace,
			Labels:    managedLabels(server),
		},
		Spec: v1.DatabaseServerConfigSpec{
			Engine: v1.DatabaseEnginePostgres,
			Host:   ReadWriteHost(server),
			Port:   PostgresPort,
			AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        SuperuserSecretName(server),
				UsernameKey: SuperuserUsernameKey,
				PasswordKey: SuperuserPasswordKey,
			},
			CASecretRef: state.CA,
			PITR:        pitrCapability(values, state.ArchiveTaken),
		},
	}

	block := state.Taken
	if block == "" && (state.Held != nil || state.CA == nil) {
		held := state.Held
		if held == nil || !ptr.Equal(held.Spec.CASecretRef, state.CA) || !metav1.IsControlledBy(held, server) ||
			held.Name != desired.Name || held.Namespace != desired.Namespace ||
			held.Spec.Host != desired.Spec.Host || held.Spec.Port != desired.Spec.Port ||
			held.Spec.AdminCredentialsSecretRef != desired.Spec.AdminCredentialsSecretRef {
			block = "Waiting for the server CA certificate and superuser credentials"
		}
	}

	contract, err := databaseserverconfig.NewBuilder(desired).
		WithGuard(ownedchild.TakenGuard[v1.DatabaseServerConfig](block)).Build()
	if err != nil {
		return nil, err
	}

	builder := component.NewComponentBuilder().
		WithName("contract").
		WithConditionType(v1.ConditionContractReady).
		WithFeatureGate(feature.NewBooleanGate(state.Withdrawn == "" || state.Taken != ""))

	return builder.
		WithResource(superuser, component.ReadOnly(), component.BlockOnAbsence(), component.Auxiliary()).
		WithResource(contract, component.BlockOnForeignController(), component.DeleteOnlyIfOwned()).
		Build()
}

// pitrCapability renders the point-in-time-recovery capability the server
// publishes. A server with an archive declares the retention its bucket
// enforces, and that the operator rolls it back on request. A server without
// one declares that no restore can reach it, and that nobody rolls it back.
//
// A server whose ObjectStore another owner holds declares the same as a server
// without an archive. It archives nothing while the name is held, and a
// rollback reads the archive of that ObjectStore, so a capability here sends a
// restore to the archive of another server.
func pitrCapability(values Resolved, archiveTaken string) *v1.PITRCapability {
	if values.Archive == nil || archiveTaken != "" {
		return &v1.PITRCapability{Enabled: false, Recovery: v1.RecoveryModeExternal}
	}

	return &v1.PITRCapability{
		Enabled:             true,
		RetentionPeriodDays: new(values.Archive.RetentionPeriodDays),
		Recovery:            v1.RecoveryModeOperator,
	}
}

// ContractTakenMessage says that a DatabaseServerConfig of the name that the
// resolved values ask for exists and is not this server's, and what to do
// about it.
// holder is the owner that controls it, and it is nil when nothing controls
// it. The guard of the contract and the ContractReady condition of the server
// both read it, so the reason a user acts on is written once.
//
// A contract with no controller is refused rather than adopted. It is the
// bring-your-own-server API: a person writes one for a PostgreSQL server the
// operator does not run, and the apply would rewrite the endpoint and the
// credentials that every consumer of it reads.
func ContractTakenMessage(name string, holder *metav1.OwnerReference) string {
	controller := "no owner controls it"
	if holder != nil {
		controller = fmt.Sprintf("%s %q controls it", holder.Kind, holder.Name)
	}

	return fmt.Sprintf(
		"DatabaseServerConfig %q already exists and %s. This server publishes nothing on it, so "+
			"the endpoint and the credentials its consumers read stay what they are. Give this "+
			"server a name of its own in spec.databaseServerConfig, or remove that contract.",
		name, controller,
	)
}
