# Use the API types from Go

The CRD types of this operator are a Go module of their own:
`github.com/konsole-is/camunda-operator/api`. A program that creates or reads a
`CamundaCluster`, a contract CR, or a backup CR imports this module. It does not
import the operator.

The module depends on `k8s.io/api` and `k8s.io/apimachinery` only. It does not
depend on controller-runtime, on the operator component framework, or on the
operator packages under `pkg/`. Your program gets at least the versions of
`k8s.io/api` and `k8s.io/apimachinery` that the `go.mod` of the api module
requires.

## Get the module

```bash
go get github.com/konsole-is/camunda-operator/api@v<version>
```

Replace `<version>` with the version of an operator release, for example
`0.1.0` for the release `v0.1.0`. The api module and the operator share one
version number: the release `v0.1.0` of the operator publishes the Go tag
`api/v0.1.0`.

## Import the types

```go
import (
    "k8s.io/apimachinery/pkg/runtime"

    providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
    camundav1 "github.com/konsole-is/camunda-operator/api/v1"
)

func newScheme() (*runtime.Scheme, error) {
    scheme := runtime.NewScheme()
    if err := camundav1.AddToScheme(scheme); err != nil {
        return nil, err
    }
    if err := providersv1.AddToScheme(scheme); err != nil {
        return nil, err
    }

    return scheme, nil
}
```

`camundav1.AddToScheme` registers every kind of the `core.camunda.io/v1` group.
`providersv1.AddToScheme` registers `ECKSettings` and `CloudNativePGSettings`,
the kinds of the `providers.camunda.io/v1` group. After that, a
controller-runtime client or a typed client can read and write the resources.
A program that does not read these kinds needs only `camundav1`.

## The operator module

The root module `github.com/konsole-is/camunda-operator` holds the controllers
and the shared packages under `pkg/`. The release tag `v<version>` is also
its Go tag, and the root module requires the api module and the conformance
module at the same version. A program that needs a package from `pkg/`
imports the root module at a release tag. That program gets every dependency
of the operator.

Between two releases, the root `go.mod` can require a commit of the api and
conformance modules instead of a release. A program that pins the root module
at a commit on `main` must also require the api and conformance modules at the
same commit.

Plugin authors import the conformance module to test a plugin. See
[Run the conformance suite](guides/writing-a-plugin.md#run-the-conformance-suite).
The authors of a class controller call `conformance.RunClass` from the same
module. See
[Run the conformance checks](guides/writing-a-class-controller.md#run-the-conformance-checks).
The authors of a search class controller call `conformance.RunSearchClass`. See
[Run the conformance checks](guides/writing-a-search-class-controller.md#run-the-conformance-checks)
in the guide for search class controllers.
