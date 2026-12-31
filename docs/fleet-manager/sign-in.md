# Sign-in and roles

By default, the fleet manager has no login and no public address. Turn login on to open it at a public HTTPS address. People then sign in through the OpenID Connect (OIDC) provider of your organization, such as Keycloak or Microsoft Entra ID.

## Roles

Each person who signs in gets one of two roles from their groups at the provider:

| What a person can do | Cluster manager | Admin |
| --- | --- | --- |
| See every cluster and management plane, with logs and metrics | yes | yes |
| Create them | yes | yes |
| Create a namespace with them, when the environment [allows it](environments.md#namespace-creation) | yes | yes |
| Change, suspend, delete, back up, and restore them, except those that show **Not managed** | yes | yes |
| Use the **Setup** pages: environments, presets, releases, classes, connections, plugins, and settings | no | yes |

A person in both groups is an admin. A person in neither group gets no access. You cannot limit a cluster manager to one team or one environment. Only the release namespace is closed to them.

!!! warning "Give the role cluster manager only to people that you trust with the Secrets of your namespaces"
    A cluster manager can create a cluster in any namespace, other than the release namespace, and can load the Secrets of that namespace into it. The logs of the cluster can then show them. The two roles protect the fleet manager itself. They do not protect the Secrets of other namespaces.

## Before you start

You need:

- A host name for the fleet manager, such as `fleet.example.com`, that leads to your Ingress controller or Gateway. No cluster can ever get the same host name. For example, if your clusters get `<name>.example.com`, a cluster called `fleet` takes this one. Then choose a host name that does not fit the pattern, such as `fleet.admin.example.com`.
- A TLS certificate for that host name.
- An OIDC provider with an `https://` address. The browsers and the pod of the fleet manager must reach it at the same address.
- A group at the provider for the admins, and one for the cluster managers.

## Register the fleet manager at your provider

Create a client for the fleet manager at the provider:

- The client is a web application with a client secret, and it uses the authorization code flow.
- The redirect address is `https://fleet.example.com/auth/callback`, with your host name.
- The provider sends the groups of a person in one claim (a named field of the sign-in token). The claim is at the top level, and it is a string or a list of strings.

### Keycloak

Do these steps in the admin console, in the realm of your people:

1. Open **Clients** and select **Create client**. Keep the type **OpenID Connect**, enter the client ID `fleet-manager`, and select **Next**.
2. Turn on **Client authentication**. Keep **Standard flow** selected, and select **Next**.
3. Enter `https://fleet.example.com/auth/callback` in **Valid redirect URIs**, and select **Save**.
4. Open the tab **Client scopes** of the client, and select `fleet-manager-dedicated`.
5. Select **Configure a new mapper**, then **Group Membership**.
6. Enter `groups` as the **Name** and as the **Token Claim Name**. Keep **Full group path** on, and select **Save**.
7. Copy the **Client Secret** from the tab **Credentials** of the client.

The issuer address is `https://<your Keycloak>/realms/<realm>`.

With **Full group path**, Keycloak sends each group with a slash at the start and with its parent groups, such as `/platform-admins` or `/it/platform-admins`. Without it, a group with the same name under another parent also counts as your admin group. Write the groups in the same form in the values file of [Turn login on](#turn-login-on).

The Keycloak of a management plane works too. The issuer address is `spec.issuerUrl` of the [ManagementAuthConfig](../crds/managementauthconfig.md) of the plane. If you suspend or delete that plane, nobody can sign in to the fleet manager. [Turn login off](#turn-login-off) first, or use another provider.

!!! warning "Do not give out the role cluster manager when the login uses the Keycloak of a plane"
    The administrator password of that Keycloak is in a Secret in the namespace of the plane. A cluster manager can load it into a cluster, and then make themselves an admin. The same is true for each provider whose administrator credentials are in a Secret outside the release namespace.

### Microsoft Entra ID

Use app roles, not groups. Entra ID leaves the groups out of the token of a person who is in many groups.

1. Open **Entra ID > App registrations** in the Microsoft Entra admin center, and select **New registration**. Enter a name, select the option for a single tenant, and select **Register**.
2. Write down the **Application (client) ID** and the **Directory (tenant) ID** from the **Overview** page.
3. Open **Authentication** and add a redirect URI of the platform **Web**: `https://fleet.example.com/auth/callback`.
4. Open **Certificates & secrets** and select **New client secret**. Copy the **Value** at once, because Entra ID shows it only one time. The secret expires, so [replace it](#replace-the-client-secret) before that date.
5. Open **App roles** and create two roles for **Users/Groups**, with the values `fleet-admin` and `fleet-cluster-manager`.
6. Open **Entra ID > Enterprise apps**, select the application, and open **Users and groups**. Assign each person or group to one of the two roles. Group assignment needs a P1 or P2 license.

The issuer address is `https://login.microsoftonline.com/<tenant ID>/v2.0`. [Add app roles to your application](https://learn.microsoft.com/en-us/entra/identity-platform/howto-add-app-roles-in-apps) shows the last two steps in detail. In the values file of the [next section](#turn-login-on), use the values of the app roles as the groups, and set the claim:

```yaml
fleetManager:
  auth:
    adminGroup: fleet-admin
    clusterManagerGroup: fleet-cluster-manager
    groupsClaim: roles
```

## Turn login on

1. Save the client secret in a file that only you can read. Create a Secret from it in the release namespace, with the key `client-secret`, and then delete the file:

    ```bash
    kubectl -n camunda-operator-system create secret generic fleet-manager-oidc \
      --from-file=client-secret=<path to the file>
    ```

2. Create a Secret with the TLS certificate of the host name in the same namespace:

    ```bash
    kubectl -n camunda-operator-system create secret tls fleet-manager-tls \
      --cert=<path to the certificate> --key=<path to the key>
    ```

    You do not need this Secret in three cases:

    - The Ingress controller has a certificate for the host name already. Then also remove `tlsSecretName` from the values.
    - cert-manager creates the Secret. Then keep `tlsSecretName`, and add the annotation of cert-manager to `ingress.annotations`.
    - You [use a Gateway](#use-a-gateway). Its listener holds the certificate.

3. Write the values into a file `fleet-manager-values.yaml`. For `className`, use a name that `kubectl get ingressclass` shows:

    ```yaml
    fleetManager:
      enabled: true
      externalUrl: https://fleet.example.com
      auth:
        issuerUrl: https://login.example.com/realms/my-company
        clientId: fleet-manager
        clientSecretRef: fleet-manager-oidc
        adminGroup: /platform-admins
        clusterManagerGroup: /camunda-operators
      ingress:
        enabled: true
        className: nginx
        annotations: {}
        tlsSecretName: fleet-manager-tls
    ```

4. Upgrade the release. `helm list -n camunda-operator-system` shows the version that you run now. Add the other values files and `--set` options of your release. Helm sets each value that you leave out back to its default. `helm get values camunda-operator -n camunda-operator-system` lists the values that your release has now:

    ```bash
    helm upgrade camunda-operator \
      oci://ghcr.io/konsole-is/charts/camunda-operator \
      --version <version> \
      --namespace camunda-operator-system \
      --values fleet-manager-values.yaml
    kubectl -n camunda-operator-system rollout status deployment/camunda-operator-fleet-manager
    ```

5. Open `https://fleet.example.com`. The provider asks you to sign in. The button with your initials, at the right of the top bar, shows your name and your role.

| Value under `fleetManager` | Required for login | What it does |
| --- | --- | --- |
| `externalUrl` | yes | The address that people open. It starts with `https://` and has no path. |
| `auth.issuerUrl` | yes | The issuer address, exactly as the provider writes it. |
| `auth.clientId` | yes | The client ID at the provider. |
| `auth.clientSecretRef` | yes | The Secret in the release namespace with the key `client-secret`. |
| `auth.adminGroup` | yes | The group of the admins. The name must match exactly. |
| `auth.clusterManagerGroup` | no | The group of the cluster managers. Without it, only admins get in. |
| `auth.groupsClaim` | no | The claim that holds the groups. The default is `groups`. |
| `auth.scopes` | no | The scopes of the sign-in. The default is `openid profile email`. |
| `ingress.*` | no | An Ingress for the host of `externalUrl`. With `ingress.enabled` and no login, `helm upgrade` fails. |

If you set only some of the required values, or an address is not valid, `helm upgrade` fails and names the problem. Helm cannot see if a group, a client ID, or a secret is correct. [When a sign-in does not work](#when-a-sign-in-does-not-work) helps with those.

!!! warning "Keep the values of the login in each later upgrade"
    An upgrade that leaves out all of these values turns login off. Then the public address no longer leads to the fleet manager, until you upgrade with the values again.

If your provider has a certificate of a private CA, follow [Trust a private CA](install.md#trust-a-private-ca) too.

With login on, each source can connect to port 3000 of the fleet manager, over HTTP. The fleet manager refuses each request without a session. The Ingress controller or the Gateway ends TLS.

The pod of the fleet manager itself connects to these addresses. Allow them if your NetworkPolicies limit outgoing traffic:

- The Kubernetes API and the DNS of the Kubernetes cluster.
- The addresses of your OIDC provider. Its `/.well-known/openid-configuration` document lists them.
- The pods of the Zeebe brokers, on their management port. The cluster page shows the health of the partitions from there.
- Prometheus and the Git server, if you use them, as the [settings](settings.md) name them. With a GitHub App, also the API of GitHub, such as `https://api.github.com`.

## Use a Gateway

For a Gateway, leave `ingress` out of the values. After the upgrade with the login values, create an HTTPRoute with `kubectl apply`. The listener of the Gateway must end TLS for the host name, and it must accept routes from the release namespace. The Service `camunda-operator-fleet-manager-public` leads only to a pod with login. Use it also for an Ingress that you write yourself:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: fleet-manager
  namespace: camunda-operator-system
spec:
  parentRefs:
    - name: my-gateway
      namespace: my-gateway-ns
      sectionName: https
  hostnames:
    - fleet.example.com
  rules:
    - backendRefs:
        - name: camunda-operator-fleet-manager-public
          port: 3000
```

## Sessions

A session lasts 8 hours, and you cannot change this. Then the person signs in again, and unsaved changes on an open page stay. The fleet manager asks the provider only at the sign-in. So a person who loses a group or their account keeps their access until the session ends. You cannot end the session of one person. An upgrade that changes the fleet manager also ends every session. To end them at once, restart the fleet manager:

```bash
kubectl -n camunda-operator-system rollout restart deployment/camunda-operator-fleet-manager
```

**Sign out** ends the session of the fleet manager only. The person stays signed in at the provider.

## See who changed what

The fleet manager writes JSON lines to its log about sign-ins and changes:

```bash
kubectl -n camunda-operator-system logs deployment/camunda-operator-fleet-manager
```

```json
{"person":{"id":"7f1c","name":"Carl Manager","email":"carl@example.com"},"intent":"Change orders","objects":[{"key":"CamundaClusterClaim/team-a/orders","action":"apply"}],"mode":"direct","result":"ok","time":"2026-12-31T09:00:00.000Z","event":"write"}
```

| `event` | Meaning |
| --- | --- |
| `signed-in` | A person signed in. The line shows the role. |
| `sign-in-refused` | A person is in neither group. The line shows the groups that the provider sent. |
| `sign-in-failed` | A sign-in did not finish. The line shows the reason. |
| `access-refused` | A cluster manager asked for a part that is only for admins. |
| `write` | A person saved, deleted, backed up, or restored something. `result` is `ok` or a list of error codes. |

A `write` line names the changed objects, but not the fields. Changes that a person makes with `kubectl` are not in this log. The log goes away with the pod, also when you restart the fleet manager, and Kubernetes can remove old lines before that. To keep the lines, collect them with the log tool of your Kubernetes cluster.

In [Git mode](settings.md#git-mode), each commit message also names the person, in a last line such as `Changed-by: Carl Manager <carl@example.com>`.

## When a sign-in does not work

| What the person sees | What to do |
| --- | --- |
| An error page of the provider about the redirect address. Keycloak shows "Invalid parameter: redirect_uri". | Register `https://<host name>/auth/callback` at the provider. Write the host name in small letters, and leave the port `443` out. |
| "is in no group that can use the fleet manager" | Read `groups` in the `sign-in-refused` line of the log, then use the steps below. |
| "The login provider … does not answer." | Read the reason in the `sign-in-failed` line. Make sure that `auth.issuerUrl` is correct, that the pod can reach it, and that the pod trusts its certificate. |
| "The sign-in did not finish." | Try again. If it fails again, read the reason in the `sign-in-failed` line. A wrong client secret is a common cause. |

For a person who is in no group, `groups` in the log line tells you what to do. Then the person signs in again:

- **The list holds other groups only.** Add the person to one of the two groups at the provider.
- **The list holds the correct group in another form**, such as `/platform-admins` with a slash. Correct the client at the provider, or the group values, and upgrade the release.
- **The list is empty.** The person has no group, or the provider does not send the claim `auth.groupsClaim`. Correct the mapper or the app role at the provider.

If the pod shows `CreateContainerConfigError` and does not start, the Secret of `auth.clientSecretRef` or its key `client-secret` does not exist. The old pod then stays until you correct this. If it has no login, the public address does not lead to it.

## Replace the client secret

The fleet manager reads the client secret when its pod starts. Save the new value in a file, as in [Turn login on](#turn-login-on). Write it into the Secret, then restart the fleet manager. The restart ends every session:

```bash
kubectl -n camunda-operator-system create secret generic fleet-manager-oidc \
  --from-file=client-secret=<path to the file> \
  --dry-run=client -o yaml | kubectl apply -f -
kubectl -n camunda-operator-system rollout restart deployment/camunda-operator-fleet-manager
```

## Turn login off

If the provider is down or the values are wrong, you can still reach the fleet manager with Helm and `kubectl`:

1. Make a copy of the values file. Remove `externalUrl`, `auth`, and `ingress` from the copy, and upgrade the release with it. The public address then no longer leads to the fleet manager. An HTTPRoute that you created can stay.
2. Open the fleet manager with `kubectl port-forward`, as [Open it](install.md#open-it) shows.

Everyone who can open that port then has the rights of an admin. [Who can reach it](install.md#who-can-reach-it) says who that is. To turn login on again, upgrade the release with the original file.
