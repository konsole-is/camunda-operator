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
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// searchPort is the port of the endpoint of a search contract.
const searchPort = 9200

// searchKind serves SearchServerClasses. For a server with
// spec.backupStorage, it registers the snapshot repository through
// Options.RegisterRepository and publishes its name.
type searchKind struct{}

var _ serverKind[*v1.SearchServer, *v1.SearchServerClass, *v1.SearchConfig] = searchKind{}

func (searchKind) prefix() string { return "echoclass-search" }

func (searchKind) newServer() *v1.SearchServer { return &v1.SearchServer{} }

func (searchKind) newClass() *v1.SearchServerClass { return &v1.SearchServerClass{} }

func (searchKind) newContract() *v1.SearchConfig { return &v1.SearchConfig{} }

func (searchKind) listServers(
	ctx context.Context,
	r client.Reader,
	opts ...client.ListOption,
) ([]*v1.SearchServer, error) {
	var list v1.SearchServerList
	if err := r.List(ctx, &list, opts...); err != nil {
		return nil, err
	}

	return pointers(list.Items), nil
}

func (searchKind) listContracts(ctx context.Context, r client.Reader, namespace string) ([]*v1.SearchConfig, error) {
	var list v1.SearchConfigList
	if err := r.List(ctx, &list, client.InNamespace(namespace)); err != nil {
		return nil, err
	}

	return pointers(list.Items), nil
}

func (searchKind) classController(class *v1.SearchServerClass) string { return class.Spec.Controller }

func (searchKind) classParametersRef(class *v1.SearchServerClass) *v1.ClassParametersRef {
	return class.Spec.ParametersRef
}

func (searchKind) classStatus(class *v1.SearchServerClass) (*int64, *[]metav1.Condition) {
	return &class.Status.ObservedGeneration, &class.Status.Conditions
}

func (searchKind) serverSpec(server *v1.SearchServer) serverSpec {
	return serverSpec{
		Class:         server.Spec.Class,
		Contract:      server.Spec.SearchConfig,
		Version:       server.Spec.Version,
		Size:          server.Spec.Size,
		BackupStorage: server.Spec.BackupStorage,
		Suspend:       server.Spec.Suspend,
	}
}

func (searchKind) serverStatus(server *v1.SearchServer) statusFields {
	return statusFields{
		ObservedGeneration: &server.Status.ObservedGeneration,
		Version:            &server.Status.Version,
		IgnoredFields:      &server.Status.IgnoredFields,
		Provider:           &server.Status.Provider,
		Conditions:         &server.Status.Conditions,
	}
}

func (searchKind) keepsContract(*v1.SearchServer, string) bool { return false }

func (searchKind) secretData(server *v1.SearchServer) map[string][]byte {
	return map[string][]byte{
		"username": []byte("echo"),
		"password": []byte("echo-" + string(server.UID)),
	}
}

// contract names the snapshot repository that the status of server
// publishes, so the name reaches the contract only after the registration.
func (searchKind) contract(server *v1.SearchServer, owner metav1.OwnerReference, secret string) *v1.SearchConfig {
	return &v1.SearchConfig{
		TypeMeta: metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "SearchConfig"},
		ObjectMeta: metav1.ObjectMeta{
			Namespace:       server.Namespace,
			Name:            server.Spec.SearchConfig,
			OwnerReferences: []metav1.OwnerReference{owner},
		},
		Spec: v1.SearchConfigSpec{
			Engine:   server.Spec.Engine,
			Endpoint: fmt.Sprintf("http://%s.invalid:%d", server.Name, searchPort),
			CredentialsSecretRef: v1.LocalCredentialsSecretRef{
				Name:        secret,
				UsernameKey: "username",
				PasswordKey: "password",
			},
			SnapshotRepository: server.Status.SnapshotRepository,
		},
	}
}

// serveKind registers the snapshot repository <namespace>.<name> of a server
// with spec.backupStorage and sets status.snapshotRepository to its name. It
// clears the field for a server without spec.backupStorage.
// DefectUnregisteredRepository publishes the name without the registration,
// and DefectRepositoryWithoutNamespace uses the name of the server alone.
func (searchKind) serveKind(
	ctx context.Context,
	_ client.Client,
	opts Options,
	server *v1.SearchServer,
	_ *v1.SearchConfig,
) error {
	if server.Spec.BackupStorage == nil {
		server.Status.SnapshotRepository = ""
		return nil
	}

	name := server.Namespace + "." + server.Name
	if opts.Defect == DefectRepositoryWithoutNamespace {
		name = server.Name
	}

	if opts.Defect != DefectUnregisteredRepository {
		if err := opts.RegisterRepository(ctx, name); err != nil {
			return fmt.Errorf("registering the snapshot repository %s: %w", name, err)
		}
	}
	server.Status.SnapshotRepository = name

	return nil
}
