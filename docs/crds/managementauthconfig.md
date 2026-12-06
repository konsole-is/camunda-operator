# ManagementAuthConfig

`ManagementAuthConfig` is a cluster-scoped contract that tells Optimize how to sign in through Management Identity. It holds the endpoints of the identity provider, the address of Management Identity, and the client that Optimize uses. A [CamundaManagementCluster](camundamanagementcluster.md) writes it for you. If you run Management Identity another way, you write it by hand.

A [CamundaOptimize](camundaoptimize.md) reads the contract through `managementAuthRef`. The operator checks the contract and creates nothing from it.

The smallest contract names the endpoints, the client, the audience, and the client secret:

```yaml
apiVersion: core.camunda.io/v1
kind: ManagementAuthConfig
metadata:
  name: my-management-auth
spec:
  baseUrl: "https://identity.camunda.example.com"
  issuerUrl: "https://camunda.example.com/auth/realms/camunda-platform"
  authUrl: "https://camunda.example.com/auth/realms/camunda-platform/protocol/openid-connect/auth"
  tokenUrl: "https://camunda.example.com/auth/realms/camunda-platform/protocol/openid-connect/token"
  jwksUrl: "https://camunda.example.com/auth/realms/camunda-platform/protocol/openid-connect/certs"
  clientId: optimize
  audience: optimize-api
  clientSecretRef:
    name: my-optimize-client
    namespace: my-management-ns
    key: client-secret
```

```mermaid
graph LR
    MC[CamundaManagementCluster] -->|writes| MAC[ManagementAuthConfig]
    EXT["Management Identity (run elsewhere)"] -.->|"you write it by hand"| MAC
    MAC -.->|clientSecretRef| SEC[Secret]
    OPT[CamundaOptimize] -.->|managementAuthRef| MAC
```

## Token claims

`usernameClaim` and `clientIdClaim` name the claims of a token that hold the username of a person and the client ID of a machine client. Optimize 8.10 and later reads them. An older Optimize ignores them. A management plane writes the claims of its identity provider. If you write the contract by hand, set the client ID claim of your provider:

```yaml
apiVersion: core.camunda.io/v1
kind: ManagementAuthConfig
metadata:
  name: my-management-auth
spec:
  clientIdClaim: client_id
  # ... the rest of your contract
```

Without `usernameClaim`, Optimize identifies a person by the `sub` claim, as Optimize 8.9 does. Optimize keeps the reports, dashboards, and collections of a person under that value. A change of `usernameClaim` on an existing Optimize separates each person from that data. Without `clientIdClaim`, Optimize treats each token as the token of a person, and the Optimize API answers `401` to each machine client. [CamundaOptimize](camundaoptimize.md#token-claims) describes what Optimize does with the claims.

## Additional audiences

`additionalAudiences` names the audiences of other applications that call Optimize with the token of a person. Hub is such an application. Optimize 8.10 and later accepts a token that carries `audience` or one of these audiences. An older Optimize ignores them. Camunda describes the audiences of Optimize in [Configure OIDC for Optimize](https://docs.camunda.io/docs/self-managed/concepts/authentication/authentication-to-optimize/#configure-oidc-for-optimize).

A management plane that runs Hub writes the audience of the Hub API here. If you write the contract by hand and run Hub, add the audience of the Hub API:

```yaml
apiVersion: core.camunda.io/v1
kind: ManagementAuthConfig
metadata:
  name: my-management-auth
spec:
  audience: optimize-api
  additionalAudiences:
    - web-modeler-api
  # ... the rest of your contract
```

Without that audience, Optimize answers `401` to each call of Hub.

## Who wrote this contract

A contract that a [CamundaManagementCluster](camundamanagementcluster.md) wrote carries two labels that name its owner:

| Label | Value |
| --- | --- |
| `camunda.io/management-cluster` | the name of the `CamundaManagementCluster`, shortened when it is long |
| `camunda.io/management-cluster-namespace` | its namespace |

Read them with `kubectl get managementauthconfig my-management-auth --show-labels`. A contract without them is one that you or another tool wrote.

The management plane keeps every field of its contract up to date. If you edit such a contract, the field goes back to the value of the management plane.

This kind is cluster-scoped, so two management planes in two namespaces can ask for one name. The first one keeps it. The second one reports `Ready=False` with reason `Conflict`, and its message names the holder:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: Conflict
      message: ManagementAuthConfig "my-management-auth" exists and belongs to CamundaManagementCluster my-management-ns/my-management; set spec.managementAuthConfigName to a free name, or remove the object
```

A management plane that asks for the name of a contract that you wrote reports `Conflict` against "another writer" and does not change the contract.

## Client secret

The operator makes sure that the Secret in `clientSecretRef` exists and holds the configured `key`. If the Secret or the key is missing, `Ready` is `False` with reason `MissingSecret`, and the message names both. The operator checks again when you edit the contract or the Secret.

> **Note:** `clientSecretRef` can name a Secret in any namespace, and the status message says whether that Secret exists. Give write access to this kind only to platform administrators.

## Status

`kubectl get managementauthconfig` shows `Ready`, its reason, and the age.

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Healthy` | The Secret exists and holds the configured key. | Nothing. |
| `Ready` | `MissingSecret` | The Secret named by `clientSecretRef` is missing, or it lacks the configured key. | Create the Secret, or add the key. The message names the Secret and the key. |

`status.observedGeneration` is the last generation of the contract that the operator checked.

## Fields

The [API reference](api-reference.md#managementauthconfig) lists every field of `ManagementAuthConfig`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `spec.baseUrl`, `spec.issuerUrl`, `spec.issuerBackendUrl`, `spec.authUrl`, `spec.tokenUrl`, and `spec.jwksUrl` must be valid `http` or `https` URLs.
- `spec.clientId`, `spec.audience`, and every field of `spec.clientSecretRef` must not be empty.
- No field is immutable.

## A production-shaped example

A contract with a separate issuer URL for traffic inside the Kubernetes cluster:

```yaml
apiVersion: core.camunda.io/v1
kind: ManagementAuthConfig
metadata:
  name: my-management-auth
spec:
  baseUrl: "https://identity.camunda.example.com"
  issuerUrl: "https://camunda.example.com/auth/realms/camunda-platform"
  issuerBackendUrl: "http://my-management-keycloak-service.my-management-ns.svc:8080/auth/realms/camunda-platform"
  authUrl: "https://camunda.example.com/auth/realms/camunda-platform/protocol/openid-connect/auth"
  tokenUrl: "http://my-management-keycloak-service.my-management-ns.svc:8080/auth/realms/camunda-platform/protocol/openid-connect/token"
  jwksUrl: "http://my-management-keycloak-service.my-management-ns.svc:8080/auth/realms/camunda-platform/protocol/openid-connect/certs"
  clientId: optimize
  audience: optimize-api
  clientSecretRef:
    name: my-optimize-client
    namespace: my-management-ns
    key: client-secret
```

## Related

- [CamundaManagementCluster](camundamanagementcluster.md): writes this contract and keeps it up to date.
- [CamundaOptimize](camundaoptimize.md): reads this contract through `managementAuthRef`.
- [Management plane guide](../guides/management-plane.md): where this contract fits in the order of creation.
- [CamundaPlatformConfig](camundaplatformconfig.md): the contract that carries the identity configuration of an orchestration cluster.
