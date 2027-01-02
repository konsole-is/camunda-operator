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

package echoclass

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

//go:embed postgres-ca.crt
var publicCA []byte

// The vocabulary of the database kind.
const (
	recoveryFieldManager = "echoclass-recovery"
	contractPort         = 5432
	caKey                = "ca.crt"
)

// databaseKind holds the duties of KindDatabase.
type databaseKind struct{}

var _ serverKind[*v1.DatabaseServer, *v1.DatabaseServerClass, *v1.DatabaseServerConfig] = databaseKind{}

func (databaseKind) prefix() string { return "echoclass" }

func (databaseKind) newServer() *v1.DatabaseServer { return &v1.DatabaseServer{} }

func (databaseKind) newClass() *v1.DatabaseServerClass { return &v1.DatabaseServerClass{} }

func (databaseKind) newContract() *v1.DatabaseServerConfig { return &v1.DatabaseServerConfig{} }

func (databaseKind) listServers(
	ctx context.Context,
	r client.Reader,
	opts ...client.ListOption,
) ([]*v1.DatabaseServer, error) {
	var list v1.DatabaseServerList
	if err := r.List(ctx, &list, opts...); err != nil {
		return nil, err
	}

	return pointers(list.Items), nil
}

func (databaseKind) listContracts(
	ctx context.Context,
	r client.Reader,
	namespace string,
) ([]*v1.DatabaseServerConfig, error) {
	var list v1.DatabaseServerConfigList
	if err := r.List(ctx, &list, client.InNamespace(namespace)); err != nil {
		return nil, err
	}

	return pointers(list.Items), nil
}

func (databaseKind) classController(class *v1.DatabaseServerClass) string {
	return class.Spec.Controller
}

func (databaseKind) classParametersRef(class *v1.DatabaseServerClass) *v1.ClassParametersRef {
	return class.Spec.ParametersRef
}

func (databaseKind) classStatus(class *v1.DatabaseServerClass) (*int64, *[]metav1.Condition) {
	return &class.Status.ObservedGeneration, &class.Status.Conditions
}

func (databaseKind) serverSpec(server *v1.DatabaseServer) serverSpec {
	return serverSpec{
		Class:         server.Spec.Class,
		Contract:      server.Spec.DatabaseServerConfig,
		Version:       server.Spec.Version,
		Size:          server.Spec.Size,
		BackupStorage: server.Spec.BackupStorage,
		Suspend:       server.Spec.Suspend,
	}
}

func (databaseKind) serverStatus(server *v1.DatabaseServer) statusFields {
	return statusFields{
		InitialVersion:         &server.Status.InitialVersion,
		InitialVersionExplicit: &server.Status.InitialVersionExplicit,
		ObservedGeneration:     &server.Status.ObservedGeneration,
		Version:                &server.Status.Version,
		IgnoredFields:          &server.Status.IgnoredFields,
		Provider:               &server.Status.Provider,
		Conditions:             &server.Status.Conditions,
	}
}

// keepsContract keeps the contract that answered a recovery: a
// PointInTimeRestore reads the answer there.
func (databaseKind) keepsContract(server *v1.DatabaseServer, name string) bool {
	return server.Status.Recovery != nil && server.Status.Recovery.Contract == name
}

func (databaseKind) secretData(server *v1.DatabaseServer) map[string][]byte {
	return map[string][]byte{
		"username": []byte("postgres"),
		"password": []byte("echo-" + string(server.UID)),
	}
}

func (databaseKind) contract(
	server *v1.DatabaseServer,
	owner metav1.OwnerReference,
	secret string,
) *v1.DatabaseServerConfig {
	contract := &v1.DatabaseServerConfig{
		TypeMeta: metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "DatabaseServerConfig"},
		ObjectMeta: metav1.ObjectMeta{
			Namespace:       server.Namespace,
			Name:            server.Spec.DatabaseServerConfig,
			OwnerReferences: []metav1.OwnerReference{owner},
		},
		Spec: v1.DatabaseServerConfigSpec{
			Engine:      v1.DatabaseEnginePostgres,
			Host:        server.Name + ".invalid",
			Port:        contractPort,
			CASecretRef: &v1.LocalSecretKeyRef{Name: caName(server), Key: caKey},
			AdminCredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        secret,
				UsernameKey: "username",
				PasswordKey: "password",
			},
			PITR: &v1.PITRCapability{Recovery: v1.RecoveryModeExternal},
		},
	}

	if pitr := server.Spec.PITR; pitr != nil {
		contract.Spec.PITR = &v1.PITRCapability{
			Enabled:             true,
			RetentionPeriodDays: new(pitr.RetentionDays),
			Recovery:            v1.RecoveryModeOperator,
		}
	}

	return contract
}

// serveKind answers a recovery request on contract, and sets the restore
// span and status.objectStorageRefs of server. DefectUnlistedBucket leaves
// the bucket out.
func (databaseKind) serveKind(
	ctx context.Context,
	c client.Client,
	opts Options,
	server *v1.DatabaseServer,
	contract *v1.DatabaseServerConfig,
) error {
	if err := answerRecovery(ctx, c, opts, server, contract); err != nil {
		return err
	}

	status := &server.Status
	status.ReachableFrom = new(server.CreationTimestamp)
	status.ReachableUntil = reachableUntil(server, opts.RestoreLag)
	status.ObjectStorageRefs = nil
	if bucket := server.Spec.BackupStorage; bucket != nil && opts.Defect != DefectUnlistedBucket {
		status.ObjectStorageRefs = []string{bucket.ObjectStorageRef}
	}

	return nil
}

// reachableUntil is the end of the restore span of server: lag before now,
// but not before the creation of the server. It is nil when lag is zero.
func reachableUntil(server *v1.DatabaseServer, lag time.Duration) *metav1.Time {
	if lag == 0 {
		return nil
	}

	until := time.Now().Add(-lag)
	if until.Before(server.CreationTimestamp.Time) {
		until = server.CreationTimestamp.Time
	}

	return new(metav1.NewTime(until.Truncate(time.Second)))
}

// answerRecovery answers the recovery request on contract, as applied, and
// records the answer in the status of server. It answers Completed at once,
// or Failed while the server is suspended. An answer that is already on the
// contract is recorded in status only.
func answerRecovery(
	ctx context.Context,
	c client.Client,
	opts Options,
	server *v1.DatabaseServer,
	contract *v1.DatabaseServerConfig,
) error {
	req := contract.Spec.Recovery
	if req == nil || !contract.OperatorRecovers() {
		return nil
	}

	status := &server.Status
	if answer := contract.Spec.PITR.LastRecovery; req.AnsweredBy(answer) {
		if recorded := status.Recovery; recorded == nil || recorded.RequestID != req.RequestID {
			status.Recovery = recoveryStatus(contract.Name, *answer)
		}
		return nil
	}

	answer := v1.RecoveryOutcome{
		RequestID:   req.RequestID,
		RequestedBy: req.RequestedBy,
		TargetTime:  req.TargetTime,
		CompletedAt: metav1.Now(),
		Result:      v1.RecoveryResultCompleted,
	}
	target, err := time.Parse(time.RFC3339, req.TargetTime)
	if err != nil {
		return fmt.Errorf("reading the targetTime of the recovery request: %w", err)
	}

	until := reachableUntil(server, opts.RestoreLag)
	switch {
	case server.Spec.Suspend:
		answer.Result = v1.RecoveryResultFailed
		answer.Message = "The server is suspended, so it cannot roll back"
	case until != nil && !target.Before(until.Time):
		answer.Result = v1.RecoveryResultUnavailable
		answer.Message = "The server can restore only up to " + until.UTC().Format(time.RFC3339)
	}

	if err := publishAnswer(ctx, c, opts, contract, answer); err != nil {
		return err
	}
	status.Recovery = recoveryStatus(contract.Name, answer)

	return nil
}

// recoveryStatus is status.recovery for answer on the contract called
// contract.
func recoveryStatus(contract string, answer v1.RecoveryOutcome) *v1.DatabaseServerRecoveryStatus {
	return &v1.DatabaseServerRecoveryStatus{
		RequestID:   answer.RequestID,
		Contract:    contract,
		RequestedBy: answer.RequestedBy,
		TargetTime:  answer.TargetTime,
		StartedAt:   new(answer.CompletedAt),
		Result:      answer.Result,
		Message:     answer.Message,
		CompletedAt: new(answer.CompletedAt),
	}
}

// publishAnswer writes answer in spec.pitr.lastRecovery of contract with
// server-side apply under a field manager of its own.
// DefectReplacesContract updates the whole contract instead, without
// spec.recovery.
func publishAnswer(
	ctx context.Context,
	c client.Client,
	opts Options,
	contract *v1.DatabaseServerConfig,
	answer v1.RecoveryOutcome,
) error {
	if opts.Defect == DefectReplacesContract {
		replaced := contract.DeepCopy()
		replaced.Spec.Recovery = nil
		replaced.Spec.PITR.LastRecovery = &answer
		if err := c.Update(ctx, replaced); err != nil {
			return fmt.Errorf("updating the DatabaseServerConfig %s: %w", contract.Name, err)
		}
		return nil
	}

	fields, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&answer)
	if err != nil {
		return fmt.Errorf("converting the answer to a recovery request: %w", err)
	}

	apply := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": v1.GroupVersion.String(),
		"kind":       "DatabaseServerConfig",
		"metadata":   map[string]any{"namespace": contract.Namespace, "name": contract.Name},
		"spec":       map[string]any{"pitr": map[string]any{"lastRecovery": fields}},
	}}

	//nolint:staticcheck // the repository applies through the deprecated client.Apply patch
	err = c.Patch(ctx, apply, client.Apply, client.FieldOwner(recoveryFieldManager), client.ForceOwnership)
	if err != nil {
		return fmt.Errorf("applying the answer on the DatabaseServerConfig %s: %w", contract.Name, err)
	}

	return nil
}
