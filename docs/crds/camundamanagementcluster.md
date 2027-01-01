# CamundaManagementCluster

A `CamundaManagementCluster` is one Camunda management plane: Management Identity, the identity provider behind it, and optionally the web applications of the plane. On Camunda 8.9 these are Console and Web Modeler. On Camunda 8.10 Hub replaces both. Management Identity controls who signs in to Console, Web Modeler, Hub, and Optimize. It is a separate identity system from the one inside an orchestration cluster, which Camunda describes in [Management Identity](https://docs.camunda.io/docs/self-managed/components/management-identity/overview/).

You create one management plane per platform. It serves the orchestration clusters that `spec.clusterSelector` matches, in every namespace that `spec.namespaceSelector` admits. Creating this resource is a platform-administrator action, because the selector reaches [CamundaClusters](camundacluster.md) in other namespaces and the operator annotates the ones it matches.

The smallest management plane names a platform configuration, an identity provider, and Management Identity:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  platformConfigRef: "my-platform-config"
  identityProvider:
    keycloak:
      version: "26.6.4"
      externalUrl: "https://camunda.example.com/auth"
      databaseConfigRef: "my-keycloak-db"
  identity:
    version: "8.9.0"
    externalUrl: "https://identity.camunda.example.com"
    databaseConfigRef: "my-identity-db"
    admin:
      username: "admin"
      email: "admin@example.com"
```

```mermaid
graph LR
    MC[CamundaManagementCluster] -.->|platformConfigRef| PFC[CamundaPlatformConfig]
    MC -.->|databaseConfigRef| DBC["DatabaseConfig (one per component)"]
    MC -->|creates| KC["Keycloak (run by the Keycloak Operator)"]
    MC -->|creates| WL["Deployments and Services"]
    MC -->|creates| MAC[ManagementAuthConfig]
    MC -.->|clusterSelector| CC[CamundaCluster]
    OPT[CamundaOptimize] -.->|managementAuthRef| MAC
```

## Share versions

Set `spec.releaseRef` to a [CamundaManagementRelease](camundamanagementrelease.md) and omit the versions to follow it. Keep an inline version to override that app. The examples below also work without a release. Every enabled app needs a version from one of these sources.

Check `status.versions` for the last set applied to every workload. Check `Ready` separately. A missing release or version gives `InvalidReference`. A lower version gives `VersionDowngradeRefused` until you [confirm the downgrade](camundamanagementrelease.md#confirm-a-downgrade). A refused update leaves the running workloads in place.

## What you get

The operator creates these Deployments in the namespace of the resource, and one Service of the same name in front of each:

| Deployment and Service | Service port | What it does | Deployed when |
| --- | --- | --- | --- |
| `my-management-identity` | 80 | Management Identity. Console, Web Modeler, Hub, and Optimize authenticate through it. | Always. |
| `my-management-console` | 80 | Console. | `spec.console` is set. |
| `my-management-web-modeler-restapi` | 80 | The Web Modeler application and its API. | `spec.webModeler` is set. |
| `my-management-web-modeler-websockets` | 80 | The Web Modeler process that pushes live updates to a browser. | `spec.webModeler` is set. |
| `my-management-hub-restapi` | 80 | The Hub application and its API. | `spec.hub` is set. |
| `my-management-hub-websockets` | 80 | The Hub process that pushes live updates to a browser. | `spec.hub` is set. |

In the `keycloak` mode the operator also creates a `Keycloak` resource named `my-management-keycloak`. The Keycloak Operator runs it behind the Service `my-management-keycloak-service`, on port 8080.

The pods of one Deployment prefer separate nodes. `scheduling` in the block of the component, such as `spec.identity.scheduling`, changes that. See [Spread the pods over nodes and zones](../guides/operations.md#spread-the-pods-over-nodes-and-zones).

Each Deployment with two or more replicas, and a Keycloak with two or more, gets a PodDisruptionBudget of the same name. By default, the budget lets a node drain stop one pod of the workload at a time. `podDisruptionBudget` in the block of the component changes the limit or removes the budget:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  identity:
    replicas: 3
    podDisruptionBudget:
      maxUnavailable: 2
  # ... the rest of your management cluster
```

For Keycloak, the block is `spec.identityProvider.keycloak.podDisruptionBudget`. See [Drain a node](../guides/operations.md#drain-a-node).

A component runs while its block is set. Remove `spec.console`, `spec.webModeler`, or `spec.hub` to remove its workloads.

The minor of `spec.identity.version` decides which web applications the plane can run:

| Management Identity | Web applications |
| --- | --- |
| 8.9 | `spec.console` and `spec.webModeler`, each on 8.9. |
| 8.10 | `spec.hub`, on 8.10. |

The API server refuses `spec.hub` next to `spec.console` or `spec.webModeler`. Check `Ready` for `InvalidReference` if an enabled app has no version on the plane or the release. Once each app has a version, an incompatible mix reports `UnsupportedVersion`.

The operator creates no Ingress. Route traffic to each Service yourself. The `externalUrl` fields tell each component the address that a browser uses. `status.endpoints` lists the Service, the port, and the path of each route. See [Routes](#routes).

A long resource name is shortened in the derived names. Read the names back:

```bash
kubectl get deploy,svc -n my-management-ns -l camunda.io/management-cluster=my-management
```

## Identity provider

`spec.identityProvider` selects where people authenticate. Set exactly one of the three blocks. The choice decides who creates the clients of the management plane, and where the first administrator comes from.

### The operator runs Keycloak

`identityProvider.keycloak` runs Keycloak through the [Keycloak Operator](https://www.keycloak.org/operator/installation). Install the Keycloak Operator first (see [Installation](../installation.md#requirements)). Management Identity creates the realm `camunda-platform`, the client of every component, and the first user in it.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  identityProvider:
    keycloak:
      version: "26.6.4"
      externalUrl: "https://camunda.example.com/auth"
      databaseConfigRef: "my-keycloak-db"
      replicas: 2
  # ... the rest of your management cluster
```

`externalUrl` is the address that a browser reaches Keycloak at. Its path must be exactly `/auth`, because the Camunda build of Keycloak serves under that path. Every token of the realm names this URL as its issuer, so the Identity pods must reach it too.

`version` is the Keycloak version. The operator accepts `26.0.0` and later, below `27.0.0`. Camunda 8.9 supports Keycloak 26 only, as its [supported environments](https://docs.camunda.io/docs/reference/supported-environments/) page states.

> **Caution:** With Management Identity 8.9 or 8.10, use a Keycloak version below `26.7.0`. From 26.7.0, Keycloak refuses every change to its `realm-management` client (the fix of [CVE-2026-9796](https://github.com/keycloak/keycloak/pull/49624)). Management Identity 8.9 changes that client when it creates the realm. It then stops with `HTTP 403 Forbidden`, and `IdentityReady` stays at `Creating`. No test shows that Management Identity 8.10 starts against Keycloak 26.7.0 or later.

Install the Keycloak Operator of the same release as `version`. The [Keycloak Operator](https://www.keycloak.org/operator/customizing-keycloak) supports the Keycloak that it was released with.

Keycloak needs a PostgreSQL database of its own. `databaseConfigRef` names a [DatabaseConfig](databaseconfig.md) in the namespace of this resource.

The Keycloak Operator prefers separate nodes for the Keycloak pods. The field of `identityProvider.keycloak.scheduling` that changes this preference depends on `version`:

- From `26.4.0`, the preference also covers the zones. `topologySpreadConstraints` replaces it. `podAntiAffinity` only adds a rule, so `podAntiAffinity: {}` has no effect.
- Before `26.4.0`, `podAntiAffinity` replaces the preference, and `podAntiAffinity: {}` turns it off. `topologySpreadConstraints` only adds a rule.

In both fields, a rule without a `labelSelector` selects the Keycloak pods.

The Keycloak Operator writes the first Keycloak administrator into the Secret `my-management-keycloak-initial-admin`.

### You run Keycloak

`identityProvider.externalKeycloak` connects Management Identity to a Keycloak that you run. Management Identity still creates the realm, the clients, and the first user in it. Run Keycloak 26, below 26.7.0, for the reason in [The operator runs Keycloak](#the-operator-runs-keycloak).

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  identityProvider:
    externalKeycloak:
      url: "https://keycloak.example.com/auth"
      realm: "camunda-platform"
      adminCredentialsSecretRef:
        name: "my-keycloak-admin"
        usernameKey: "username"
        passwordKey: "password"
  # ... the rest of your management cluster
```

`url` serves browsers and containers alike, so it must also resolve from inside the Kubernetes cluster. If your Keycloak serves under the `/auth` path, include that path. The URL carries no query, no fragment, no user, and no password. The operator does not support a Keycloak behind a proxy that needs basic authentication.

`realm` defaults to `camunda-platform`. `adminCredentialsSecretRef` names a Secret in the namespace of this resource, with a Keycloak administrator. Management Identity uses it to create the realm.

#### One realm answers to one management plane

The first `CamundaManagementCluster` that claims a realm holds it. The realm of a Keycloak that the operator runs is held the same way. Give every management plane a realm of its own.

A second plane that names the same `url` and `realm`, from any namespace, waits. The operator starts nothing new for it and writes nothing in that realm. Workloads that it already ran keep running. `Ready` names the holder:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: RealmClaimedElsewhere
      message: 'CamundaManagementCluster my-management-ns/my-management holds realm "camunda-platform" of Keycloak "https://keycloak.example.com/auth". One realm answers to one management plane, so this one waits and starts nothing new until that claim is released. Give it a realm of its own, or delete the holder'
```

Give the waiting plane a realm of its own, or delete the holder. The waiting plane then continues without a further step. A holder also releases a realm that its spec no longer names, after the login callbacks of Optimize left that realm. See [Change the identity provider](#change-the-identity-provider).

If the message names a Lease instead of a `CamundaManagementCluster`, delete that Lease when nothing else uses it.

#### Trust of an https Keycloak

The operator signs in to Keycloak itself, to register the login callback of every Optimize of this management plane. It trusts the public certificate authorities. A Keycloak with a certificate from your own authority fails the handshake, and `OptimizeCallbacksReady` reads `ConnectionFailed`.

`caBundleSecretRef` names the key of a Secret that holds your authority, in PEM form:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  identityProvider:
    externalKeycloak:
      url: "https://keycloak.example.com/auth"
      adminCredentialsSecretRef:
        name: "my-keycloak-admin"
      caBundleSecretRef:
        name: "my-keycloak-ca"
        key: "ca.crt"
  # ... the rest of your management cluster
```

The Secret is in the namespace of this resource. A key with no PEM certificate reports `InvalidCABundle`. A Secret that does not exist reports `MissingSecret`. A rotated authority needs no restart.

The field requires an `https` url. It changes what the operator trusts. It does not change what Management Identity, Console, or Web Modeler trust. The `keycloak` mode has no such field, because the operator reaches that Keycloak over `http` inside the Kubernetes cluster.

### Your own OIDC provider

`identityProvider.oidc` connects Management Identity to the identity provider of the referenced [CamundaPlatformConfig](camundaplatformconfig.md). The operator creates no client and no user. You register one application per component at your provider, and the platform config names them.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  platformConfigRef: "my-platform-config"
  identityProvider:
    oidc: {}
  identity:
    version: "8.9.0"
    externalUrl: "https://identity.camunda.example.com"
    databaseConfigRef: "my-identity-db"
    admin:
      claimName: "oid"
      claimValue: "8f1c...e2"
  # ... the rest of your management cluster
```

The platform config must set `spec.auth.method: oidc`. It must also set `authUrl`, `tokenUrl`, and `jwksUrl` under `spec.auth.oidc`. An orchestration cluster reads these three from the discovery document of your provider, but the management plane does not. Copy them from the discovery document. [The clients of the management plane](camundaplatformconfig.md#the-clients-of-the-management-plane) lists the clients to declare.

Register the redirect URI of each component at your provider before the component starts. Camunda lists them in [component-specific configuration](https://docs.camunda.io/docs/self-managed/components/management-identity/configuration/connect-to-an-oidc-provider/#component-specific-configuration).

### The generated Secrets

In the two Keycloak modes the operator generates two Secrets in the namespace of this resource:

| Secret | Key | What it holds |
| --- | --- | --- |
| `my-management-optimize-client` | `client-secret` | The client secret of Optimize. The `ManagementAuthConfig` points at this Secret. |
| `my-management-identity-admin` | `password` | The password of the first Keycloak user. Absent while `spec.identity.admin.passwordSecretRef` names a Secret of your own. |

To rotate the Optimize client secret, delete `my-management-optimize-client`. The operator generates a new value and rolls the pods that read it.

> **Caution:** Do not delete `my-management-identity-admin`. Management Identity sets that password on the Keycloak user once, on its first start. A deleted Secret comes back with a new password that the Keycloak user does not hold. Only a password reset in Keycloak recovers the account. To rotate the password, change it in Keycloak.

The `oidc` mode generates no Secret. Your provider issues every client secret, and the platform config names it.

## Management Identity

Management Identity is always deployed. `spec.identity` sets its version, the address a browser reaches it at, its database, and its first administrator.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  identity:
    version: "8.9.0"
    externalUrl: "https://identity.camunda.example.com"
    databaseConfigRef: "my-identity-db"
    admin:
      username: "admin"
      email: "admin@example.com"
    replicas: 2
    resources:
      requests:
        cpu: "250m"
        memory: 512Mi
  # ... the rest of your management cluster
```

The operator supports `version` `8.9.0` and later.

Management Identity needs a PostgreSQL database of its own. Management Identity, Keycloak, Web Modeler, and Hub must each name a different [DatabaseConfig](databaseconfig.md). Two components that name one report `InvalidReference`.

### One host for the management plane

Management Identity serves under the path of `externalUrl`. Console and Web Modeler also serve under the paths of their URLs. As a result, the whole management plane can share one host:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  identity:
    version: "8.9.0"
    externalUrl: "https://camunda.example.com/identity"
    databaseConfigRef: "my-identity-db"
    admin:
      username: "admin"
      email: "admin@example.com"
  console:
    version: "8.9.0"
    externalUrl: "https://camunda.example.com/console"
  # ... the rest of your management cluster
```

Route `/identity` to the Service `my-management-identity` on port 80, and `/console` to `my-management-console` on port 80. Keep the path in each request, because Identity and Console expect every request under their paths. Camunda shows the same layout in the [combined Ingress setup](https://docs.camunda.io/docs/self-managed/deployment/helm/configure/ingress/ingress-setup/#configuration).

`status.endpoints` lists these routes with the paths of your URLs. See [Routes](#routes).

An Identity URL with a path other than `/` must use `https`. Camunda requires https for Identity under a path, as [Identity `contextPath`](https://docs.camunda.io/docs/self-managed/operational-guides/troubleshooting/#identity-contextpath) says. The API server refuses an `http` Identity URL with such a path. It accepts `http://identity.example.com/`, because `/` is the root of the host.

### The first administrator

`spec.identity.admin` names the person who signs in first and grants access to the rest. Management Identity reads it on its first start only and stores the result in its database.

In the two Keycloak modes, set `username`. Management Identity creates that Keycloak user. If you also set `spec.webModeler`, `email` is required, because Web Modeler needs an address for every person who signs in. `passwordSecretRef` names a password of your own. Without it, the operator generates one into `my-management-identity-admin`. A later change to `username` does not rename the first user. Management Identity creates a second user, and the first one keeps its access.

In the `oidc` mode, set `claimName` and `claimValue` instead. They name the token claim that identifies the administrator, for example `oid` or `sub`. `claimName` holds no equals sign. After Management Identity started, a change to this pair has no effect. The operator reports it on `Ready`, and the message names the recorded value and the value you asked for. `IdentityReady` keeps the state of the Management Identity pods:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: ImmutableAfterStart
      message: 'Management Identity started with the administrator claim "oid=8f1c...e2" and stores it in its database; spec.identity.admin now asks for "oid=41ab...77", which only a change in the database can do'
```

The operator records the claim that Management Identity started with in the annotation `camunda.io/identity-initial-claim`, as `<claimName>=<claimValue>`. The Management Identity pods keep the recorded claim, so a change to `spec.identity.admin` does not restart them. Read the recorded claim with this command:

```bash
kubectl get camundamanagementcluster my-management -n my-management-ns \
  -o jsonpath='{.metadata.annotations.camunda\.io/identity-initial-claim}'
```

The operator cannot correct this for you. You have three ways out:

- If the recorded claim belongs to a real person, put the recorded value back on `spec.identity.admin`. Sign in as that person, and grant access to the rest in Management Identity.
- If nobody holds the recorded claim, change the administrator in the database of Management Identity. Camunda gives no steps for this change. It says only that the database holds the claim, in [OIDC configuration](https://docs.camunda.io/docs/self-managed/components/management-identity/miscellaneous/configuration-variables/#oidc-configuration), and that the claim becomes the mapping rule `Default`, in [Mapping rules](https://docs.camunda.io/docs/self-managed/components/management-identity/mapping-rules/). Then set the annotation `camunda.io/identity-initial-claim` to the pair that `spec.identity.admin` names, and `Ready` no longer reports `ImmutableAfterStart`. The Management Identity pods restart one time with the new value. This restart does not change the database:

    ```bash
    kubectl annotate --overwrite camundamanagementcluster my-management -n my-management-ns \
      camunda.io/identity-initial-claim=oid=41ab...77
    ```

- First set the annotation to the pair that `spec.identity.admin` names, with the command above. Then point `spec.identity.databaseConfigRef` at an empty database. Management Identity starts again from nothing with the claim that the annotation names. It loses the roles and the tenants it held. Your identity provider keeps every user and client.

## Console

Console shows every orchestration cluster of the platform in one place, as Camunda describes in [Console on Self-Managed](https://docs.camunda.io/docs/self-managed/components/console/overview/). Set `spec.console` to deploy it.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  console:
    version: "8.9.0"
    externalUrl: "https://console.camunda.example.com"
  # ... the rest of your management cluster
```

Console starts after Management Identity is ready. Until then, `ConsoleReady` reads `False` with the reason `PrerequisiteNotMet`.

A cluster appears in Console after it reports to Console. The operator adds four entries to `spec.extraEnv` of every attached cluster, so you add nothing to a cluster yourself:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
spec:
  extraEnv:
    - name: CAMUNDA_CONSOLE_PING_ENABLED
      value: "true"
    - name: CAMUNDA_CONSOLE_PING_ENDPOINT
      value: http://my-management-console.my-management-ns.svc:80
    - name: CAMUNDA_CONSOLE_PING_CLUSTERNAME
      value: my-cluster
    - name: CAMUNDA_CONSOLE_PING_PINGPERIOD
      value: 1m
  # ... the rest of your cluster
```

A cluster reports once a minute. After Console restarts, a cluster is missing from its list of clusters for up to one minute.

The endpoint is the Console Service inside the Kubernetes cluster, so a cluster reports to Console without an Ingress. Camunda documents the entries in [Console ping configuration](https://docs.camunda.io/docs/self-managed/components/orchestration-cluster/zeebe/configuration/broker-config/#console-ping-configuration).

The operator owns these four names and replaces what you set under them. If an entry sets `valueFrom` under one of the names, the operator removes it and records the Warning event `ConsolePingEntryRemoved`. The event names the field manager that set the entry. The operator removes the four entries when the cluster leaves the selectors, when you remove `spec.console`, and when you delete this resource. The cluster then rolls its pods once. See [Management plane](camundacluster.md#management-plane) on the cluster page.

Console runs on 8.9 planes only, and such a plane serves no cluster of 8.10. A plane that runs Hub writes no ping entries. Hub lists the attached clusters by itself. See [Hub](#hub).

Camunda marks cluster discovery in Console as experimental in 8.9, under [experimental features](https://docs.camunda.io/docs/self-managed/components/console/configuration/#experimental-features).

## Web Modeler

Web Modeler runs as two processes: the application with its API, and a process that pushes live updates to a browser. Set `spec.webModeler` to deploy both.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  webModeler:
    version: "8.9.0"
    externalUrl: "https://modeler.camunda.example.com"
    websocketsExternalUrl: "https://modeler.camunda.example.com/ws"
    databaseConfigRef: "my-web-modeler-db"
    mail:
      smtpHost: "smtp.example.com"
      smtpPort: 587
      fromAddress: "noreply@example.com"
      fromName: "Camunda"
      credentialsSecretRef:
        name: "my-smtp-credentials"
        usernameKey: "username"
        passwordKey: "password"
  # ... the rest of your management cluster
```

Route `externalUrl` to `my-management-web-modeler-restapi` and `websocketsExternalUrl` to `my-management-web-modeler-websockets`. A browser opens both.

Web Modeler needs an SMTP server, as Camunda states in [Web Modeler configuration](https://docs.camunda.io/docs/self-managed/components/modeler/web-modeler/configuration/). Leave `credentialsSecretRef` unset for a server that needs no credentials. Web Modeler also needs a PostgreSQL database of its own, named by `databaseConfigRef`.

The two processes authenticate to each other with credentials in the generated Secret `my-management-web-modeler-pusher`. Delete that Secret to rotate them. Both processes then roll together.

### Deploy to a cluster

The deploy dialog of Web Modeler, and of Hub, lists every attached orchestration cluster. You name no cluster on this resource. Web Modeler and Hub authenticate against a cluster by the method of that cluster:

- An OIDC cluster takes the token of the person who is signed in.
- A basic-auth cluster asks the person for a user name and a password in the deploy dialog.

For every attached basic-auth cluster, the operator creates the user `web-modeler` on that cluster. The user can deploy a process, start an instance, and read both. If a `web-modeler` user already exists there, it gets the password of the operator. Do not create a `web-modeler` user of your own on those clusters.

The operator publishes the password in the Secret `my-management-web-modeler-cluster-<uid>` of the management namespace. `<uid>` is the first eight characters of the UID of the `CamundaCluster`. Select the Secret of one cluster by its labels:

```bash
kubectl get secret -n my-management-ns \
  -l camunda.io/component=web-modeler-cluster-user,camunda.io/cluster=my-cluster,camunda.io/cluster-namespace=my-cluster-ns \
  -o custom-columns='SECRET:.metadata.name,PASSWORD:.data.password'
```

Remove the two cluster labels from the selector to list the Secrets of all clusters. The values are base64 encoded. The key `applied` means that the cluster holds the user under that password. A Secret without `applied` holds a password that never reached the cluster.

If the cluster refuses the user, its row in `status.clusters` reads `BasicAuthUserFailed`. The management plane still serves the cluster, and Web Modeler or Hub still lists it.

The operator reads every cluster again at most every 10 minutes. It creates the user again if somebody removed it, and it grants a permission again if somebody revoked it. It does not repair these:

- A password that somebody changed on the cluster. Delete the Secret to publish a new password and set it on the cluster.
- The name and the email address of the user.

A cluster that leaves the management plane loses the user, and the Secret goes too. The cluster leaves when it leaves the selectors, when the plane runs neither `spec.webModeler` nor `spec.hub`, or when you delete the cluster. A plane that replaces `spec.webModeler` with `spec.hub` keeps the user and its password. Some clusters keep the user: a cluster that stopped using basic authentication, and a cluster whose `spec.platformConfigRef` names no `CamundaPlatformConfig`. The operator then deletes the Secret and records the event `WebModelerUserLeftBehind` on this resource. Remove that user yourself if you do not want it.

A cluster that refuses the removal keeps the user, and the Secret keeps its password. This management plane keeps its claim on that cluster until the removal succeeds, and tries again. The operator records the Warning event `WebModelerUserRemovalFailed` on this resource, with the answer of the cluster. Correct what the event names, for example a missing administrator Secret or a cluster that does not answer.

## Hub

Hub replaces Console and Web Modeler in Camunda 8.10, as Camunda describes in the [Hub property reference](https://docs.camunda.io/docs/self-managed/components/hub/configuration/properties/). Hub runs as two processes: the application with its API, and a process that pushes live updates to a browser. Set `spec.hub` to deploy both. Hub needs Management Identity 8.10:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  identity:
    version: "8.10.7"
    # ... the rest of your Identity block
  hub:
    version: "8.10.9"
    externalUrl: "https://hub.camunda.example.com"
    websocketsExternalUrl: "https://hub.camunda.example.com/ws"
    databaseConfigRef: "my-hub-db"
    mail:
      smtpHost: "smtp.example.com"
      smtpPort: 587
      fromAddress: "noreply@example.com"
      credentialsSecretRef:
        name: "my-smtp-credentials"
        usernameKey: "username"
        passwordKey: "password"
  # ... the rest of your management cluster
```

On Management Identity 8.9, or with a Hub version of 8.9, `Ready` is `False` with reason `UnsupportedVersion`:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: UnsupportedVersion
      message: spec.identity.version is 8.9.16; Hub needs Management Identity 8.10 or later
```

Route `externalUrl` to `my-management-hub-restapi` and `websocketsExternalUrl` to `my-management-hub-websockets`. The images are `camunda/hub` and `camunda/hub-websockets`, which `hubRestapi` and `hubWebsockets` in `spec.images` of the [CamundaPlatformConfig](camundaplatformconfig.md#images) rename. A browser opens both. The `hub` and `hub-websockets` entries of `status.endpoints` name the two routes. See [Routes](#routes).

Hub needs a PostgreSQL database of its own, named by `databaseConfigRef`, and an SMTP server. Hub does not start without `mail.fromAddress`. `mail` takes the same fields as for Web Modeler, `fromName` included. Leave `credentialsSecretRef` unset for a server that needs no credentials. In the two Keycloak modes, `spec.identity.admin.email` is required.

Hub signs people in with the clients of Web Modeler. In the two Keycloak modes, Management Identity creates the `web-modeler` client with the root URL of Hub. There the first administrator gets the roles `Hub` and `Hub Admin` when Management Identity first starts. In the `oidc` mode, the platform config names the `webModeler` and `webModelerApi` clients, as for Web Modeler. Hub needs no Console client.

The two processes authenticate to each other with credentials in the generated Secret `my-management-hub-pusher`. Delete that Secret to rotate them. Both processes then roll together.

Hub lists every attached orchestration cluster, of 8.9 and of 8.10, with the links to its web applications. A web application gets a link only when the cluster sets `spec.externalUrl`. Hub also links the [CamundaOptimize](camundaoptimize.md) that runs for a cluster, when both its `spec.managementAuthRef` and its `status.managementAuthRef` name this plane. For the connectors version and for Optimize, Hub shows what runs, not what a spec asks for. The connectors version comes from `status.connectorsVersion` of the cluster. The Optimize link and version come from `status.externalUrl` and `status.version` of the `CamundaOptimize`. Hub reads this list when it starts, so its pods restart when a cluster joins or leaves. One Hub pod keeps serving during the restart.

Hub deploys to a cluster as Web Modeler does, with the same `web-modeler` user on a basic-auth cluster. See [Deploy to a cluster](#deploy-to-a-cluster).

`HubReady` reports the two Hub workloads. See [Status](#status).

### Move from Web Modeler to Hub

Hub can take over the projects of Web Modeler 8.9. Each project becomes a workspace in Hub, with the same key. Point `hub.databaseConfigRef` at the `DatabaseConfig` of Web Modeler. A Hub on another database starts without these projects.

Hub migrates each database before it serves on it. One Hub pod runs the migration, and nobody can sign in to Hub until it is complete. The migration cannot be undone. Camunda requires that no Web Modeler runs during the migration, and recommends a backup first. See [Rolling upgrades](https://docs.camunda.io/docs/self-managed/upgrade/components/890-to-8100/#camunda-hub). On a plane that ran Web Modeler, the plane stops Web Modeler. Then it waits until you confirm a backup of each database that Hub did not migrate yet. A plane that never ran Web Modeler migrates without a confirmation. `status.hub.migratedDatabases` lists each migrated database.

1. Back up the database of Management Identity. Camunda does not support a move from 8.10 back to 8.9, so you need this backup to go back. See [Upgrade Camunda 8.9 to 8.10 using Helm](https://docs.camunda.io/docs/self-managed/upgrade/helm/890-to-8100/#prerequisites). For a database that a `DatabaseConfig` names, use a [DatabaseBackup](databasebackup.md), as in [Back up and restore the plane databases](../guides/management-plane.md#back-up-and-restore-the-plane-databases). Otherwise, use the tools of your database server.
2. In one change, set `identity.version` to 8.10, remove `console` and `webModeler`, and add `hub` with the database of Web Modeler:

    ```yaml
    apiVersion: core.camunda.io/v1
    kind: CamundaManagementCluster
    metadata:
      name: my-management
      namespace: my-management-ns
    spec:
      identity:
        version: "8.10.7"
        # ... the rest of your Identity block
      hub:
        version: "8.10.9"
        externalUrl: "https://hub.camunda.example.com"
        websocketsExternalUrl: "https://hub.camunda.example.com/ws"
        databaseConfigRef: "my-web-modeler-db"
        mail:
          smtpHost: "smtp.example.com"
          fromAddress: "noreply@example.com"
      # ... the rest of your management cluster
    ```

3. Wait until `HubReady` reads `AwaitingBackup` and `status.hub.migration` reads `Quiesced`. Web Modeler is then gone, and no Hub pod runs. While Web Modeler stops, `HubReady` reads `PrerequisiteNotMet`, and the message names what is left. Do not back up the database before `AwaitingBackup`, because Web Modeler can still write to it.

    ```yaml
    status:
      hub:
        ranWebModeler: true
        migration: Quiesced
        migrationDatabaseAddress: postgres.my-management-ns.svc:5432/web-modeler
      conditions:
        - type: HubReady
          status: "False"
          reason: AwaitingBackup
          message: 'Back up the database at postgres.my-management-ns.svc:5432/web-modeler, then set the annotation camunda.io/hub-migration-backup-taken: "true" on this CamundaManagementCluster. Hub then migrates that database, and the migration cannot be undone'
    ```

4. Back up the database that the message names, in the same way as in step 1. Camunda describes the backup in [Backup and restore Hub data](https://docs.camunda.io/docs/self-managed/operational-guides/backup-restore/modeler-backup-and-restore/#restore).
5. Confirm the backup with the annotation below. `HubReady` then moves to `Migrating`. Set the annotation only after the backup of step 4. An annotation that you set earlier also counts, and the migration then starts as soon as Web Modeler is gone.

    ```shell
    kubectl annotate camundamanagementcluster my-management -n my-management-ns \
      camunda.io/hub-migration-backup-taken=true
    ```

6. Wait until `HubReady` reads `Healthy`. While the migration runs, `HubReady` and `status.hub.migration` read `Migrating`. To follow the migration, read the log of the migration pod:

    ```shell
    kubectl logs -n my-management-ns deployment/my-management-hub-restapi
    ```

When the migration is complete, `status.hub.migration` reads `Completed`, and the operator removes the annotation.

If you point Hub at another database during the migration, the migration stops, and the plane asks for a backup of the new database. To change the database, use a new reference. The operator does not see a changed value behind the same reference. Keep the backup of the first database, because it is now partly migrated. If you point Hub back at it, the plane asks for the annotation again and continues that migration.

If you suspend the plane during the move, the migration stops, and `HubReady` reads `Suspended`. The move continues when you resume the plane.

When the migration fails, `HubReady` keeps the reason `Migrating`, and its message carries the error. The operator does not roll back. If a field of `spec.hub` caused the error, correct it. The migration then starts again on the database as it is. To start again from your backup, remove `spec.hub`, and wait until no Hub pod is left. Then restore the database, and add `spec.hub` again. `HubReady` then reads `AwaitingBackup` again, as in step 3.

To go back to Web Modeler, set `spec.suspend: true`, and wait until no pod of the plane is left. Restore the database of Management Identity from your backup. Camunda does not support a move from 8.10 back to 8.9. See [Run the database migration](https://docs.camunda.io/docs/self-managed/upgrade/helm/890-to-8100/#run-the-database-migration). Restore the database of Web Modeler too, because Web Modeler 8.9 does not work on a database that Hub migrated. If you never set the annotation `camunda.io/hub-migration-backup-taken`, no migration started, and this restore is not necessary. Then remove `hub`, restore the 8.9 layout and select the 8.9 versions in one change. [Confirm the downgrade](camundamanagementrelease.md#confirm-a-downgrade) and set `spec.suspend` to `false`. Verify `status.versions` and `Ready` before reopening access.

## Clusters

`spec.clusterSelector` selects the orchestration clusters that Console and Hub list and that Web Modeler and Hub deploy to. It follows the Kubernetes label selector convention:

- Unset selects no cluster.
- `{}` selects every `CamundaCluster` of the Kubernetes cluster, in every namespace.
- A selector with terms selects the clusters whose labels match.

`spec.namespaceSelector` selects on the labels of the `Namespace` objects, so label the namespaces, not the clusters. Unset or `{}` puts no limit on the namespace.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  clusterSelector:
    matchLabels:
      environment: production
  namespaceSelector:
    matchLabels:
      team: payments
  # ... the rest of your management cluster
```

`status.clusters` lists one row per selected cluster and says whether the management plane serves it:

```yaml
status:
  clusters:
    - name: my-cluster
      namespace: my-cluster-ns
      attached: true
    - name: my-other-cluster
      namespace: my-other-ns
      attached: false
      reason: NotReady
      message: The cluster publishes no gateway endpoints yet
```

| Reason | Meaning | What to do |
| --- | --- | --- |
| (empty, `attached: true`) | Console or Hub lists the cluster, and Web Modeler or Hub deploys to it. | Nothing. |
| `NotReady` | The cluster publishes no `status.gateway` yet, for example because it is suspended. Or the cluster changed while the operator claimed it. | Wait. The row clears when the cluster runs. |
| `ClaimedElsewhere` | Another management plane already serves this cluster. The message names it. | One cluster answers to one management plane. Remove the cluster from one of the two selectors. |
| `InvalidReference` | The `platformConfigRef` of the cluster does not resolve, or the cluster uses OIDC with another issuer than the management plane. The message says which. | Correct the reference on the cluster, or point the cluster at the issuer of the management plane. See [An OIDC cluster must name the same issuer](#an-oidc-cluster-must-name-the-same-issuer). |
| `WriteFailed` | The operator failed to write the Console settings on the cluster. | Read the message. The operator tries again. |
| `UnsupportedVersion` | The cluster runs a newer Camunda minor than the Management Identity of this plane. The message names both versions. The plane does not claim the cluster, so a plane of that minor can serve it. | Select the cluster with a plane of its minor. A plane of 8.10 runs Hub. See [Hub](#hub). |
| `BasicAuthUserFailed` | The operator failed to create the `web-modeler` user on this basic-auth cluster. `attached` stays true. | Read the message. It usually names a missing administrator Secret or a cluster that does not answer. |

A problem of one cluster shows only in its row. It never holds `Ready` back.

A selected cluster carries the annotation `camunda.io/management-cluster: my-management-ns/my-management`. The operator removes it when the cluster leaves the selectors and when you delete this resource. It also removes it when the cluster moves to a newer minor than the plane.

### An OIDC cluster must name the same issuer

Console and Web Modeler call an OIDC cluster with the token of the person who is signed in. The identity provider of the management plane issues that token. So a selected OIDC cluster is attached only while its platform config names the issuer of this management plane in `spec.auth.oidc.issuerUrl`:

| `spec.identityProvider` | The issuer of the management plane |
| --- | --- |
| `keycloak` | `<keycloak.externalUrl>/realms/camunda-platform`. The in-cluster address `http://my-management-keycloak-service.my-management-ns.svc:8080/auth/realms/camunda-platform` is accepted too. |
| `externalKeycloak` | `<externalKeycloak.url>/realms/<externalKeycloak.realm>` |
| `oidc` | `spec.auth.oidc.issuerUrl` of the platform config that **this** resource names |

The comparison ignores the case of the scheme and the host, and a trailing slash. A different port or path is a different issuer.

A cluster on another issuer gets `attached: false` with the reason `InvalidReference`, and the message names both issuers. The cluster keeps running, but Console does not list it and Web Modeler does not deploy to it. A basic-auth cluster has no such rule.

## Optimize

This resource deploys no Optimize. [CamundaOptimize](camundaoptimize.md) is a separate resource, and one management plane serves as many of them as you run.

In the two Keycloak modes, give each `CamundaOptimize` the address that a browser reaches it at. The management plane registers `<externalUrl>/api/authentication/callback` on the `optimize` client of the realm, so a person who signs in there comes back there:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaOptimize
metadata:
  name: my-cluster-optimize
  namespace: my-cluster-ns
spec:
  managementAuthRef: "my-management"
  externalUrl: "https://optimize.camunda.example.com"
  # ... the rest of your Optimize
```

An Optimize without `spec.externalUrl` gets no callback, and Keycloak refuses the return of a sign-in.

`status.optimize` lists the Optimize instances that the management plane found and will register. `OptimizeCallbacksReady` reports whether the realm carries them:

```yaml
status:
  optimize:
    - namespace: my-cluster-ns
      name: my-cluster-optimize
      externalUrl: "https://optimize.camunda.example.com"
  conditions:
    - type: OptimizeCallbacksReady
      status: "True"
      reason: Healthy
      message: Client "optimize" of realm "camunda-platform" carries every login callback of this management plane (1)
```

The management plane owns every redirect URI of the `optimize` client that ends in `/api/authentication/callback`. It removes such a URI when no Optimize names it, also one that you add by hand. Other redirect URIs stay. So an Optimize that this operator does not run cannot sign in through this management plane. Give that Optimize a realm of its own, or run it as a `CamundaOptimize`.

Management Identity restarts when the first Optimize with an address arrives and when the last one goes. Other additions and removals do not restart it.

The first Optimize also brings the `Optimize` role into the realm. The management plane gives that role to the user that `spec.identity.admin.username` names, and gives it back if somebody takes it away. A role held through a group counts as held. The management plane touches no other role and no other user. Camunda documents the roles in [Manage roles](https://docs.camunda.io/docs/self-managed/components/management-identity/application-user-group-role-management/manage-roles/).

In the `oidc` mode the management plane registers nothing, and `OptimizeCallbacksReady` reads `Disabled`. One application at your provider serves every Optimize of the management plane. Add the callback of each Optimize to that application yourself.

## Change the identity provider

You can change `spec.identityProvider` on a running management plane. The first administrator does not move: Management Identity keeps the one in its database. The login callbacks of Optimize move from the old realm to the new one. This section applies when the old mode is `externalKeycloak`.

`status.callbackRealm` names the realm of a Keycloak that you run, where the callbacks are registered:

```yaml
status:
  callbackRealm:
    url: "https://keycloak.example.com/auth"
    realm: "camunda-platform"
    adminCredentialsSecretRef:
      name: "my-keycloak-admin"
      usernameKey: "username"
      passwordKey: "password"
```

After a change, the field keeps naming the old realm until the operator removed the callbacks from it and no Management Identity points at it. The move is complete when the field names the new realm or disappears. Keep the old administrator Secret, and the old `caBundleSecretRef` Secret if there is one, until then.

A move to another Keycloak waits while the plane serves an Optimize. The workloads stay on the old Keycloak until the old realm is empty, and everybody keeps signing in there. A move to the `oidc` mode, and a plane that serves no Optimize, move at once.

A move away from the `keycloak` mode deletes the Keycloak that the operator runs. Its database keeps the realm.

If the old Keycloak does not answer, `OptimizeCallbacksReady` names the old realm and the reason (`ConnectionFailed`, `WriteFailed`, `MissingSecret`, or `InvalidCABundle`). On a move to another Keycloak, `Ready` reads the same reason. The operator keeps trying:

```yaml
status:
  conditions:
    - type: OptimizeCallbacksReady
      status: "False"
      reason: ConnectionFailed
      message: 'Realm "camunda-platform" of Keycloak "https://old-keycloak.example.com/auth" still carries the login callbacks of this management plane, and this operator could not remove them: signing in at Keycloak: Post "https://old-keycloak.example.com/auth/realms/master/protocol/openid-connect/token": dial tcp: connection refused. If that Keycloak is gone for good, set the annotation camunda.io/forget-callback-realm="https://old-keycloak.example.com/auth/realms/camunda-platform" on this resource to leave them there'
```

If the old Keycloak is gone for good, set the annotation that the message names. Use the exact value that the message prints. This also applies to a `url` with a typo that never answered.

```bash
kubectl annotate camundamanagementcluster my-management -n my-management-ns \
  camunda.io/forget-callback-realm="https://old-keycloak.example.com/auth/realms/camunda-platform"
```

The management plane then lets go of the old realm, records the Warning event `OptimizeCallbacksLeftBehind`, and removes the annotation. The move continues. The callbacks stay in the old realm, so remove them from its `optimize` client yourself if that Keycloak comes back. An annotation that names another realm than `status.callbackRealm` has no effect. The operator removes it and records the Warning event `ForgetCallbackRealmIgnored`.

A suspended management plane leaves every realm as it is. The move continues when the plane resumes.

## The contract that Optimize reads

The operator writes one cluster-scoped [ManagementAuthConfig](managementauthconfig.md) for Optimize. It holds the endpoints and the token claims of the identity provider, the address of Management Identity, and the Optimize client. A `CamundaOptimize` reads it through `managementAuthRef`.

In the two Keycloak modes, the contract names `client_id` as the client ID claim and no username claim. Optimize then identifies a person by the `sub` claim, as on 8.9. In the `oidc` mode, the claims are `usernameClaim` and `clientIdClaim` of the [CamundaPlatformConfig](camundaplatformconfig.md#claims).

A plane that runs Hub also names the audience of the Hub API in `additionalAudiences` of the contract. Hub calls Optimize with the token of the person who is signed in to Hub, and Optimize 8.10 then accepts that token. In the two Keycloak modes, the audience is `web-modeler-api`. In the `oidc` mode, it is the audience of the `webModelerApi` client of the [CamundaPlatformConfig](camundaplatformconfig.md#the-clients-of-the-management-plane).

The contract has the name of this resource, unless `spec.managementAuthConfigName` names another. `status.managementAuthConfig` reports the name in use:

```yaml
status:
  managementAuthConfig: my-management
```

The contract is cluster-scoped, so two management planes in two namespaces can ask for the same name. The first one keeps it, and the second reports `Ready=False` with reason `Conflict`.

If you change `spec.managementAuthConfigName`, the operator writes the contract under the new name and removes the old one. Change the `managementAuthRef` of every `CamundaOptimize` at the same time.

## Images

A matching [release pin](camundamanagementrelease.md#pin-images-and-set-the-environment) wins. Otherwise each image comes from the default Camunda repository, unless `spec.images` of the referenced [CamundaPlatformConfig](camundaplatformconfig.md#images) renames it. The tag is the `version` of the component. The Keycloak tag is `quay-optimized-<version>`, which is the tag of the Camunda build of Keycloak.

## ServiceAccounts

Every workload of the management plane runs under the ServiceAccount `my-management-management`, or under `spec.serviceAccount.name`. The operator creates and owns this account. To give the pods access to cloud resources, put the workload-identity annotations on it:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  serviceAccount:
    annotations:
      eks.amazonaws.com/role-arn: "arn:aws:iam::111122223333:role/my-management"
  # ... the rest of your management plane
```

`status.serviceAccountName` shows the account. Every [PluginRequest](pluginrequest.md#target) of the plane targets it, so the access that a plugin grants goes to these pods. For an identity without an annotation, bind the principal `system:serviceaccount:my-management-ns:my-management-management` on the cloud side.

The cloud reads the annotations of the account when a pod starts. So when `spec.serviceAccount.annotations` change, every pod that runs under the account restarts. On Azure, a pod needs the label `azure.workload.identity/use: "true"` as well as the annotation `azure.workload.identity/client-id` on its account. When the annotations carry the client ID, the operator adds the label to the pods that run under the account.

### An account for one component

The blocks `spec.identityProvider.keycloak`, `spec.identity`, `spec.console`, `spec.webModeler`, and `spec.hub` each take a `serviceAccount` block. A component with this block runs under an account of its own, for example to reach a database of its own with IAM authentication:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  webModeler:
    serviceAccount:
      annotations:
        eks.amazonaws.com/role-arn: "arn:aws:iam::111122223333:role/my-web-modeler"
    # ... the rest of your Web Modeler block
  # ... the rest of your management plane
```

Both Web Modeler processes then run under `my-management-web-modeler`, or under `spec.webModeler.serviceAccount.name`. The other derived names are `my-management-keycloak`, `my-management-identity`, `my-management-console`, and `my-management-hub`. A component with an account of its own does not get the access that a plugin grants to the account of the plane. A change of the annotations of the block restarts the pods of that component only.

When you remove the block, or the component itself, the pods of the component go back to the account of the plane. The operator then deletes the account with the derived name, for example `my-management-web-modeler`, when it created that account. An account that the operator created under a name of your own stays. The operator deletes it with the management plane.

### An account that you manage

Set `create: false` to name a ServiceAccount that already exists, in `spec.serviceAccount` or in the block of a component:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  serviceAccount:
    name: "my-platform-account"
    create: false
  # ... the rest of your management plane
```

The operator then does not create, change, or own the account. `Ready` is `False` with reason `InvalidReference` while the account does not exist. When you create the account, the operator finds it by itself, without an edit to the management plane. A change to the annotations of that account restarts no pod, so restart the pods yourself. When you switch `create` to `false`, the operator removes its owner reference from the account that it created. The account then stays when you delete the management plane.

The name `default` requires `create: false`. No two accounts of one management plane can have the same name, given or derived. Two components cannot share one account, and a component cannot name the account of the plane. Such a spec reports `InvalidReference`.

## Suspension

`spec.suspend: true` scales every workload of the management plane to zero, Keycloak included. The databases keep everything, so a resume brings back the same realm, users, and projects.

The `ManagementAuthConfig`, the annotations on the orchestration clusters, the claim on the Keycloak realm, and the Console settings stay. `Ready` reads `True` with reason `Suspended`.

`status.endpoints` stays, and so do the Services and the ServiceAccounts. A route answers again when the management plane resumes. See [Routes](#routes).

Nobody can sign in to Console, Web Modeler, Hub, or Optimize while the management plane is suspended, because they authenticate through Management Identity. The orchestration clusters continue to run.

In the `keycloak` mode, an orchestration cluster that uses OIDC signs in at the Keycloak of the management plane. See [An OIDC cluster must name the same issuer](#an-oidc-cluster-must-name-the-same-issuer). Its users and API clients cannot sign in or get tokens until the management plane resumes.

## Deletion

Deleting the `CamundaManagementCluster` removes:

- Every Deployment, PodDisruptionBudget, Service, and generated Secret.
- Every ServiceAccount that the operator created. An account with `create: false` stays.
- The `Keycloak` resource in the `keycloak` mode, and its pods.
- The `ManagementAuthConfig`. A `CamundaOptimize` that reads it then reports `InvalidReference`.
- The Console settings and the `camunda.io/management-cluster` annotation on every orchestration cluster it served. Those clusters roll their pods once.
- The `web-modeler` user on every basic-auth cluster. If a cluster is gone or does not answer, the operator records the Warning event `WebModelerUserRemovalFailed` and continues. Remove that user yourself.
- The login callbacks in the realm of a Keycloak that you run. If that Keycloak does not answer, the callbacks stay and the deletion continues. Remove them from the `optimize` client yourself.
- The claim on the Keycloak realm. A management plane that waits for that realm then continues.

Deletion keeps:

- The PostgreSQL databases of Management Identity, Keycloak, Web Modeler, and Hub, and all their data. They belong to the [DatabaseConfig](databaseconfig.md) resources.
- Every user, group, and client in Keycloak.
- The Secrets that you referenced.
- The orchestration clusters.

In the `keycloak` mode, an orchestration cluster that uses OIDC signs in at the Keycloak of the management plane. After the deletion, its users and API clients cannot sign in or get tokens. Set `spec.auth.oidc.issuerUrl` of its platform config to another issuer.

The resource stays in `Terminating` while the Kubernetes API refuses a call, or while a Deployment named `my-management-identity` of another owner exists in this namespace. The operator log names the cause. Delete or rename that Deployment.

## Status

`kubectl get camundamanagementcluster` shows `Ready`, its reason, and the age.

A condition reads `True` under the reasons `Healthy`, `Disabled`, `Suspended`, and `NoCallbacks`, and `False` under every other reason in the table. A condition that reads `Disabled` does not hold `Ready` back.

A failed check of the spec reports on `Ready`, and the other conditions keep the value they last had. Read `Ready` first.

`Ready` reads `StepFailed` when the operator failed to do work outside the workloads, almost always because the Kubernetes API refused a call. The message names the action:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: StepFailed
      message: 'Could not find the orchestration clusters: listing the CamundaClusters: etcdserver: request timed out'
```

`OptimizeCallbacksReady` holds `Ready` back only while `status.optimize` has a row.

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `MirroredSecretsReady` | `Healthy` / `Disabled` | The copies of the Secrets that the [CamundaPlatformConfig](camundaplatformconfig.md) names are in place, or there is no such Secret. | Nothing. |
| `SecretsReady` | `Healthy` / `Disabled` | The generated Secrets are in place, or the mode generates none (`oidc`). | Nothing. |
| `ServiceAccountsReady` | `Healthy` | The ServiceAccounts that the operator creates are in place. | Nothing. |
| `DisruptionBudgetsReady` | `Healthy` | Every PodDisruptionBudget that the plane needs is applied, or it needs none. | Nothing. |
| `DisruptionBudgetsReady` | `Error` | The operator failed to apply or delete a PodDisruptionBudget, for example because an admission policy refused it. The workloads run without waiting for it. | Read the message. The operator tries again. See [Drain a node](../guides/operations.md#drain-a-node). |
| `KeycloakReady` | `Healthy` | The Keycloak Operator reports the Keycloak ready. | Nothing. |
| `KeycloakReady` | absent | The Kubernetes cluster does not serve the `Keycloak` kind. | In the `keycloak` mode, install the Keycloak Operator. Otherwise, nothing. |
| `KeycloakReady` | `Creating` / `Updating` | The Keycloak Operator rolls the Keycloak pods. | Wait. |
| `KeycloakReady` | `Failing` | Keycloak reports errors, or it does not become ready. The message carries what Keycloak said. | Read the pods and events of `my-management-keycloak`. |
| `KeycloakReady` | `Down` | Keycloak is still not ready, or it reports errors, at the end of the [grace period](../architecture.md#status-conventions), 30 minutes by default. The message carries what Keycloak said. | Read the pods and events of `my-management-keycloak`. |
| `KeycloakReady` | `Disabled` | The mode is `externalKeycloak` or `oidc`. | Nothing. |
| `KeycloakReady` | `PendingSuspension` | `spec.suspend` is `true` and the `Keycloak` resource does not ask for zero instances yet. | Wait. |
| `IdentityReady` | `Healthy` | Every Management Identity replica is ready. | Nothing. |
| `IdentityReady` | `PrerequisiteNotMet` | In the `keycloak` mode, Management Identity waits for Keycloak. | Read the `KeycloakReady` row. |
| `ConsoleReady` | `PrerequisiteNotMet` | Console waits for Management Identity. | Read the `IdentityReady` rows. |
| `ConsoleReady`, `WebModelerReady`, `HubReady` | `Healthy` / `Disabled` | Every replica is ready, or the block is unset. | Nothing. |
| `IdentityReady`, `ConsoleReady`, `WebModelerReady`, `HubReady` | `Creating` / `Updating` / `Scaling` | The workload rolls out or scales. | Wait. If the reason does not change, read the pods of the Deployment. |
| `IdentityReady`, `ConsoleReady`, `WebModelerReady`, `HubReady` | `Degraded` / `Down` | The workload is still not ready at the end of the [grace period](../architecture.md#status-conventions), 30 minutes by default. `Degraded` means that every Deployment of the condition has a ready replica, but not all replicas are ready or a rollout is not finished. `Down` means that a Deployment of the condition has no ready replica. | Read the pods and events of the Deployment that the message names. |
| `HubReady` | `AwaitingBackup` | The plane ran Web Modeler, and the database of Hub has no completed migration. Hub waits for a backup of it, and no Hub pod runs. | Back up the database, then set the annotation that the message names. See [Move from Web Modeler to Hub](#move-from-web-modeler-to-hub). |
| `HubReady` | `Migrating` | One Hub pod migrates the database of Hub, or starts to. The message carries the error of a failed pod. | Wait. If the message carries an error, see [Move from Web Modeler to Hub](#move-from-web-modeler-to-hub). |
| `HubReady` | `PrerequisiteNotMet` | Hub waits until Web Modeler, a Hub pod of an earlier start, or a stopping migration pod is gone. The message names what is left. | Wait. Do not back up the database yet. If a pod stays on a lost node, first stop the node or cut it off from the database. Then force-delete the pod. A force-delete does not stop the processes of the pod. |
| `WebModelerReady` | `PrerequisiteNotMet` | Web Modeler waits until Hub is gone. The message names what is left of Hub. | Wait. |
| `KeycloakReady`, `IdentityReady`, `ConsoleReady`, `WebModelerReady`, `HubReady` | `Suspending` / `Suspended` | `spec.suspend` is `true`. The workload goes to zero, or is at zero. | Nothing. |
| `ManagementAuthReady` | `Healthy` | The `ManagementAuthConfig` is up to date. | Nothing. |
| `ManagementAuthReady` | `WriteFailed` | The operator failed to write the `ManagementAuthConfig`. The message carries the answer of the API server. | Read the message. The operator tries again. |
| `OptimizeCallbacksReady` | `Healthy` | The `optimize` client carries the callback of every row of `status.optimize`, and the first administrator holds the `Optimize` role. | Nothing. |
| `OptimizeCallbacksReady` | `NoCallbacks` | No Optimize of this management plane names an address. | Nothing. If you run an Optimize, set its `spec.externalUrl`. |
| `OptimizeCallbacksReady` | `Disabled` | The mode is `oidc`. Your provider holds the callback URLs. | Nothing. |
| `OptimizeCallbacksReady` | `Suspended` | `spec.suspend` is `true`. The realm is left as it is. | Nothing. |
| `OptimizeCallbacksReady` | `PrerequisiteNotMet` | The operator waits before it changes a realm. It waits for Management Identity to start, for the `ManagementAuthConfig`, or, on a move, for the old Management Identity to stop. The message says which. | Wait, or read the row that the message names. On a move to a Keycloak that is gone for good, see [Change the identity provider](#change-the-identity-provider). |
| `OptimizeCallbacksReady` | `OptimizeClientMissing` | The realm holds no `optimize` client, and Management Identity finished starting. | Restart Management Identity. It creates the client when it starts. |
| `OptimizeCallbacksReady` | `ConnectionFailed` | Keycloak did not answer, or it refused the administrator. The message carries what Keycloak said. | Make sure that Keycloak answers and that the administrator Secret is correct. If the message names a certificate, set `caBundleSecretRef`. If the message names an old realm, see [Change the identity provider](#change-the-identity-provider). |
| `OptimizeCallbacksReady` | `InvalidCABundle` | The key of `caBundleSecretRef` holds no PEM certificate. | Put the certificate authority of Keycloak in that key, in PEM form. |
| `OptimizeCallbacksReady` | `MissingSecret` | A Keycloak administrator Secret or the `caBundleSecretRef` Secret does not exist, or lacks a key. The message names both. | Create the Secret, or wait for the Keycloak Operator to write `my-management-keycloak-initial-admin`. |
| `OptimizeCallbacksReady` | `WriteFailed` | Keycloak refused the change to the `optimize` client. | Make sure that the administrator can change the clients of the realm. |
| `OptimizeCallbacksReady` | `AdminRoleGrantFailed` | The first administrator did not get the `Optimize` role. The realm holds no such user or no such role, or Keycloak refused the grant. The message says which. | Put back the user or the role that somebody removed, or correct `spec.identity.admin.username`. |
| `OptimizeCallbacksReady` | `InvalidReference` | The operator has no Keycloak administrator to sign in with. | Report an issue. |
| `OptimizeCallbacksReady` | `RealmClaimedElsewhere` | Another management plane holds the realm. | Read the `Ready` row. |
| `Ready` | `Healthy` | Every workload is ready, the contract is written, and the callbacks are registered. | Nothing. |
| `Ready` | `Suspended` | `spec.suspend` is `true` and every workload is at zero. `Ready` is `True`. | Nothing. Set `suspend: false` to bring the management plane back. |
| `Ready` | `Creating` / `Updating` / `Scaling` / `Failing` / `Degraded` / `Down` / `Suspending` / `PendingSuspension` / `PrerequisiteNotMet` / `AwaitingBackup` / `Migrating` | The reason of the condition that holds `Ready` back. The message names it. | Read the row of that condition. |
| `Ready` | `ImmutableAfterStart` | `spec.identity.admin` asks for an administrator claim that Management Identity did not start with. The message names both claims. | See [The first administrator](#the-first-administrator). |
| `Ready` | `OptimizeClientMissing` / `ConnectionFailed` / `AdminRoleGrantFailed` / `InvalidCABundle` | The realm is not in the state the management plane needs. | Read the `OptimizeCallbacksReady` row. |
| `Ready` | `KeycloakOperatorNotInstalled` | `spec.identityProvider.keycloak` is set and the Kubernetes cluster does not serve the `Keycloak` kind. | Install the Keycloak Operator and restart the operator, or select another mode. See [Installation](../installation.md#requirements). |
| `Ready` | `UnsupportedVersion` | A version field is outside the supported range, or the web applications do not match the minor of Management Identity. The message names the field and the limit. | Set a supported version. On 8.10, replace `console` and `webModeler` with `hub`. |
| `Ready` | `InvalidReference` | A referenced resource does not exist, two components name one `DatabaseConfig`, or the platform config cannot serve the `oidc` mode. Two ServiceAccounts have one name, or a ServiceAccount with `create: false` does not exist. The message names the field. | Create the missing resource, or correct the field. |
| `Ready` | `MissingSecret` | A referenced Secret does not exist or lacks a key. The message names both. | Create the Secret with the named key. |
| `Ready` | `Conflict` | A `ManagementAuthConfig` of that name belongs to another owner. The message names it. | Set `spec.managementAuthConfigName` to a free name, or remove the object. |
| `Ready` | `RealmClaimedElsewhere` | Another management plane, or a Lease that the operator did not write, holds the Keycloak realm. The message names it. | Give this plane a realm of its own, or delete the holder. See [One realm answers to one management plane](#one-realm-answers-to-one-management-plane). |
| `Ready` | `WriteFailed` | The operator failed to write the `ManagementAuthConfig`, or Keycloak refused the change to the `optimize` client. | Read the `ManagementAuthReady` and `OptimizeCallbacksReady` rows. |
| `Ready` | `StepFailed` | The operator failed to complete an action, usually because the Kubernetes API refused a call. The message names the action. | Read the message. The operator tries again. |

`status.observedGeneration` is the generation of the spec that the status describes.

`status.serviceAccountName` is the ServiceAccount that the workloads run under, except a component with an account of its own. See [ServiceAccounts](#serviceaccounts).

```yaml
status:
  serviceAccountName: my-management-management
```

A missing account of your own reports:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: InvalidReference
      message: ServiceAccount my-management-ns/my-platform-account not found, and spec.serviceAccount.create is false
```

A message of the `oidc` mode names the field to correct:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: InvalidReference
      message: CamundaPlatformConfig "my-platform-config" declares no spec.auth.oidc.management.clients.console; register an application for that component at your identity provider and name it there
```

### Routes

`status.endpoints` lists the routes of the management plane, sorted by name. Each entry is a path on an external URL, with the Service and the port that serve it. Read this list to route traffic to the management plane. The example below is a plane in the `keycloak` mode that runs every app on the host `camunda.example.com`. Keycloak is at `https://camunda.example.com/auth`. Identity is at `/identity`, Console at `/console`, and Web Modeler at `/modeler` and `/modeler-ws`. This plane publishes:

```yaml
status:
  endpoints:
  - name: console
    # Only while spec.console is set.
    pathPrefix: /console
    port: 80
    protocol: HTTP
    service: my-management-console
  - name: identity
    pathPrefix: /identity
    port: 80
    protocol: HTTP
    service: my-management-identity
  - name: keycloak
    # Only in the keycloak mode. Keycloak always serves under /auth.
    pathPrefix: /auth
    port: 8080
    protocol: HTTP
    service: my-management-keycloak-service
  - name: web-modeler
    # Only while spec.webModeler is set, like web-modeler-websockets.
    pathPrefix: /modeler
    port: 80
    protocol: HTTP
    service: my-management-web-modeler-restapi
  - name: web-modeler-websockets
    pathPrefix: /modeler-ws
    port: 80
    protocol: HTTP
    service: my-management-web-modeler-websockets
```

`identity` is always present. `keycloak` is present only in the `keycloak` mode. The `externalKeycloak` and `oidc` modes run no Keycloak, so they have no `keycloak` entry. `console` is present while `spec.console` is set, and the two Web Modeler entries while `spec.webModeler` is set. A plane that runs Hub has the entries `hub` and `hub-websockets` in place of `console` and the two Web Modeler entries. They name `my-management-hub-restapi` and `my-management-hub-websockets` on port 80.

The `pathPrefix` of an entry is the path of the URL of its app: `spec.identity.externalUrl`, `spec.console.externalUrl`, `spec.webModeler.externalUrl`, `spec.webModeler.websocketsExternalUrl`, `spec.hub.externalUrl`, or `spec.hub.websocketsExternalUrl`. A trailing slash is dropped, so `https://camunda.example.com/console/` gives `/console`. The `pathPrefix` is `/` for a URL without a path. Each app serves under that path, so keep the path in each request.

An entry has no host. It belongs to the host of the URL of its app, and the `keycloak` entry belongs to the host of `spec.identityProvider.keycloak.externalUrl`. When the apps have hosts of their own, route each host to its entry. When they share a host, match the longest `pathPrefix` first. `protocol` is the protocol between the router and the Service. The Services serve plain HTTP, also for an `https` URL.

The entries stay while the management plane is suspended, and while a check of the spec fails. The Services stay too, so a route answers again when the plane resumes.

## Fields

The [API reference](api-reference.md#camundamanagementcluster) lists every field of `CamundaManagementCluster`, with its type, whether it is required, its default, and its validation.

## Validation rules

The API server refuses an apply that breaks one of these:

- `spec.identityProvider` sets exactly one of `keycloak`, `externalKeycloak`, and `oidc`.
- `spec.identity.admin` sets `claimName` and `claimValue` together, or `username`, never both.
- `spec.identity.admin.claimName` is required in the `oidc` mode. `spec.identity.admin.username` is required in the two Keycloak modes.
- `spec.identity.admin.passwordSecretRef` is forbidden in the `oidc` mode.
- `spec.identity.admin.email` is required when `spec.webModeler` or `spec.hub` is set in one of the two Keycloak modes.
- `spec.hub` is forbidden next to `spec.console` and `spec.webModeler`.
- `spec.hub.mail.fromAddress` is required.
- `spec.identity.admin.claimName` holds no equals sign.
- Every `externalUrl`, `websocketsExternalUrl`, and `url` is an `http` or `https` URL with a host.
- The path of `spec.identityProvider.keycloak.externalUrl` is exactly `/auth`.
- `spec.identity.externalUrl` uses `https` when it has a path other than `/`.
- The `externalUrl` of Identity, Console, Web Modeler, and Hub, and the two `websocketsExternalUrl` fields, carry no percent-encoded character and no backslash. Their paths have no `.` or `..` segment.
- `spec.identityProvider.keycloak.externalUrl` and `spec.identityProvider.externalKeycloak.url` carry no query and no fragment.
- `spec.identityProvider.externalKeycloak.url` carries no user and no password.
- `spec.identityProvider.externalKeycloak.caBundleSecretRef` requires an `https` url.
- `spec.identityProvider.externalKeycloak.realm` holds letters, digits, dots, hyphens, and underscores. It starts and ends with a letter or a digit.
- Every `version` is three numbers separated by dots, for example `8.9.0`.
- An `extraEnv` entry sets `value` or `valueFrom`, never both.
- `spec.identity.extraEnv` sets no `KEYCLOAK_URL` and no `KEYCLOAK_REALM`. Both follow from `spec.identityProvider`.
- A `serviceAccount.name` of `default` requires `create: false`, in `spec.serviceAccount` and in each component block.

The operator checks these after you apply the resource and reports them on `Ready`:

- `spec.identity.version`, `spec.console.version`, `spec.webModeler.version`, and `spec.hub.version` are on a minor that the operator supports: 8.9 or 8.10. `spec.identityProvider.keycloak.version` is `26.0.0` or later and below `27.0.0`. A version outside its range reports `UnsupportedVersion`.
- Console and Web Modeler run on 8.9, next to Management Identity 8.9. Hub runs on 8.10, next to Management Identity 8.10. Any other mix reports `UnsupportedVersion`.
- Management Identity, Keycloak, Web Modeler, and Hub each name a different `DatabaseConfig` resource. Otherwise the resource reports `InvalidReference`.
- No two ServiceAccounts of the management plane have the same name. Otherwise the resource reports `InvalidReference`.
- Every referenced resource and Secret exists, and every ServiceAccount with `create: false`. A missing one reports `InvalidReference` or `MissingSecret`.

No field is immutable. A change to `spec.identity.admin` has no effect after the first start of Management Identity. See [The first administrator](#the-first-administrator).

## A production-shaped example

A management plane on a Keycloak that the operator runs, which serves every cluster labeled `environment: production`:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  platformConfigRef: "my-platform-config"
  managementAuthConfigName: "my-management"
  clusterSelector:
    matchLabels:
      environment: "production"
  identityProvider:
    keycloak:
      version: "26.6.4"
      externalUrl: "https://camunda.example.com/auth"
      databaseConfigRef: "my-keycloak-db"
      replicas: 2
      resources:
        requests:
          cpu: "500m"
          memory: 1Gi
  identity:
    version: "8.10.7"
    externalUrl: "https://identity.camunda.example.com"
    databaseConfigRef: "my-identity-db"
    admin:
      username: "admin"
      email: "admin@example.com"
    replicas: 2
    resources:
      requests:
        cpu: "250m"
        memory: 512Mi
  hub:
    version: "8.10.9"
    externalUrl: "https://hub.camunda.example.com"
    websocketsExternalUrl: "https://hub.camunda.example.com/ws"
    databaseConfigRef: "my-hub-db"
    mail:
      smtpHost: "smtp.example.com"
      fromAddress: "noreply@example.com"
      fromName: "Camunda"
      credentialsSecretRef:
        name: "my-smtp-credentials"
        usernameKey: "username"
        passwordKey: "password"
```

## Related

- [Management plane guide](../guides/management-plane.md): the order to create things in, one section per identity provider mode.
- [CamundaPlatformConfig](camundaplatformconfig.md): referenced through `platformConfigRef`. In the `oidc` mode it declares every client of the management plane.
- [DatabaseConfig](databaseconfig.md): referenced once per component that needs a PostgreSQL database.
- [ManagementAuthConfig](managementauthconfig.md): written by this resource, read by `CamundaOptimize`.
- [CamundaCluster](camundacluster.md): selected through `clusterSelector`. It never references this resource.
- [CamundaOptimize](camundaoptimize.md): reads the `ManagementAuthConfig` through `managementAuthRef`.
- [Installation](../installation.md#requirements): the Keycloak Operator as a prerequisite of the `keycloak` mode.
