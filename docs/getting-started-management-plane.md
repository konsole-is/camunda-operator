# Getting started with the management plane

This guide takes you from an empty [kind](https://kind.sigs.k8s.io/) cluster to a sign-in to Hub on Camunda 8.10. Hub then lists one orchestration cluster.
The management plane is a `CamundaManagementCluster`. It runs Management Identity, Hub, and a Keycloak that the operator creates for you. Management Identity is the identity system that Hub and Optimize sign in through. Camunda explains it in [Management Identity](https://docs.camunda.io/docs/self-managed/components/management-identity/overview/).

The guide follows one path. CloudNativePG runs the PostgreSQL server for the databases. You reach each component through a port forward, not an Ingress. The sizes fit a local kind cluster. They are not production sizes.

The [Management plane](guides/management-plane.md) guide covers the other identity providers, Console and Web Modeler on Camunda 8.9, and the routing for a real domain.

The [fleet manager](fleet-manager/management-planes.md) creates a management plane from a form, as a claim.

## The ready-made manifests

The manifests on this page come from [`config/example/camunda-management-cluster/keycloak`](https://github.com/konsole-is/camunda-operator/tree/main/config/example/camunda-management-cluster/keycloak). The link shows the `main` branch. Select the tag of your release on GitHub to get the manifests of that version.

That directory is written for a real domain, so this page changes some values. The changes are:

| File | On this page |
| --- | --- |
| `02-secrets.yaml` | Not used. The page sets no license key, and its SMTP server needs no credentials, so the page needs neither Secret. |
| `05-platform-config.yaml` | No `licenseSecretRef`. |
| `06-management-cluster.yaml` | The Keycloak `externalUrl` is the address of the Keycloak Service inside the cluster, `http://my-management-keycloak-service.my-management-ns.svc:8080/auth`. The `externalUrl` of Management Identity and the two URLs of Hub are `localhost` addresses of port forwards. Hub sends mail through the SMTP server of step 6, without credentials or STARTTLS. |
| `08-camunda-cluster.yaml` | `externalUrl` is `http://localhost:8088`. |
| `09-optimize.yaml` | An optional last step. `externalUrl` is `http://localhost:8090`. |

To apply the directory in one command instead, clone the repository at your release tag. Replace the placeholders in `02-secrets.yaml`, and route each `camunda.example.com` URL to its Service. The [README of the directory](https://github.com/konsole-is/camunda-operator/tree/main/config/example/camunda-management-cluster/keycloak) lists these steps. Then run this command after step 3 of this page:

```bash
kubectl apply -k config/example/camunda-management-cluster/keycloak
```

## Before you start

You need:

- `kubectl`, `helm` 3.8 or later, and `kind`
- a Bash shell. The commands on this page use Bash syntax. On Windows, use WSL or Git Bash.
- Docker or Podman, which runs the kind node
- about 10 GB of free memory and 4 CPUs for the kind node. This is an estimate from the requests of the pods, not a measured value.
- about 40Gi of free disk for the volumes: 16Gi for the Zeebe broker, 16Gi for Elasticsearch, and 8Gi for PostgreSQL
- a node that can pull images from Docker Hub, `docker.elastic.co`, `ghcr.io`, and `quay.io`

Create the kind cluster. Its default StorageClass `standard` binds the volumes of this guide.

```bash
kind create cluster --name camunda
kubectl version
```

The server version must be 1.34 or later. See the [requirements](installation.md#requirements). If it is earlier, delete the cluster and create it again with a newer node image:

```bash
kind delete cluster --name camunda
kind create cluster --name camunda --image kindest/node:v1.34.0
```

Elasticsearch needs `vm.max_map_count` of at least 262144 in the kernel that runs the kind node. If Docker or Podman runs directly on a Linux host, set it on the host:

```bash
sudo sysctl -w vm.max_map_count=262144
```

If your container runtime runs in a virtual machine, set the value in the kind node instead. Docker Desktop does so on every system, and so does a Podman machine. Set the value again after the virtual machine restarts:

```bash
docker exec camunda-control-plane sysctl -w vm.max_map_count=262144
```

With Podman, use `podman exec`.

Each step shows a manifest. Save it to a file and apply it with `kubectl apply -f <file>`.

The [fleet manager](fleet-manager/management-planes.md#planes-without-a-claim) shows the management plane of this guide, but does not change it, because no claim made it. You can change the preset, the release, and the platform config of this guide on the [Presets and releases](fleet-manager/presets-and-releases.md) and [Platform config](fleet-manager/platform-and-connections.md#platform-config) pages.

## 1. Create the namespaces

The management plane runs in `my-management-ns`. The orchestration cluster runs in `my-cluster-ns`.

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: my-management-ns
---
apiVersion: v1
kind: Namespace
metadata:
  name: my-cluster-ns
```

Create them first, because the Keycloak Operator in step 2 runs in `my-management-ns`.

## 2. Install the operators that this guide needs

The operator runs Elasticsearch through ECK, PostgreSQL through CloudNativePG, and Keycloak through the Keycloak Operator. Install all three before the operator. The operator looks for their CRDs when it starts. If you install one of them later, restart the operator.

The versions below are the ones that the end-to-end suite of each release runs.

Install [ECK](https://www.elastic.co/guide/en/cloud-on-k8s/current/index.html) 3.5.0:

```bash
kubectl apply --server-side -f https://download.elastic.co/downloads/eck/3.5.0/crds.yaml
kubectl apply --server-side -f https://download.elastic.co/downloads/eck/3.5.0/operator.yaml
```

Install [CloudNativePG](https://cloudnative-pg.io/documentation/current/installation_upgrade/) 1.30.1:

```bash
kubectl apply --server-side -f https://raw.githubusercontent.com/cloudnative-pg/cloudnative-pg/release-1.30/releases/cnpg-1.30.1.yaml
kubectl rollout status deployment/cnpg-controller-manager -n cnpg-system
```

This guide needs no Barman Cloud plugin and no cert-manager. They are only for a PostgreSQL server that archives to a bucket.

Install the [Keycloak Operator](https://www.keycloak.org/operator/installation) 26.6.4. Its CRDs are cluster-wide. The Keycloak Operator itself runs Keycloak only in its own namespace, so install it into `my-management-ns`:

```bash
KC=https://raw.githubusercontent.com/keycloak/keycloak-k8s-resources/26.6.4/kubernetes
kubectl apply --server-side -f $KC/keycloaks.k8s.keycloak.org-v1.yml
kubectl apply --server-side -f $KC/keycloakrealmimports.k8s.keycloak.org-v1.yml
kubectl apply --server-side -n my-management-ns -f $KC/kubernetes.yml
kubectl rollout status deployment/keycloak-operator -n my-management-ns
```

The Keycloak Operator release must match the Keycloak `version` of step 4. With Camunda 8.9 or 8.10, keep that version below 26.7.0. [The operator runs Keycloak](crds/camundamanagementcluster.md#the-operator-runs-keycloak) gives the reason.

Use `--server-side` for each file above. Some of these files carry a CRD that is larger than the annotation that client-side apply writes. Server-side apply works for every file.

## 3. Install the operator

```bash
helm install camunda-operator \
  oci://ghcr.io/konsole-is/charts/camunda-operator \
  --version <version> \
  --namespace camunda-operator-system \
  --create-namespace
```

Replace `<version>` with a released version, without the `v`. Make sure that the manager is running:

```bash
kubectl get pods -n camunda-operator-system
```

## 4. Create the preset and the release

A preset holds the sizes of a cluster. The `CamundaRelease` gives the orchestration cluster and its search server their versions. The [CamundaManagementRelease](crds/camundamanagementrelease.md) gives the plane and its PostgreSQL server their own versions. Create both releases once per Kubernetes cluster.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaClusterPreset
metadata:
  name: small
spec:
  cluster:
    zeebe:
      replicas: 1
      partitions: 1
      replicationFactor: 1
      storageSize: 16Gi
      resources:
        requests:
          cpu: "1"
          memory: 1.5Gi
    gateway:
      resources:
        requests:
          cpu: 500m
          memory: 512Mi
---
apiVersion: core.camunda.io/v1
kind: CamundaRelease
metadata:
  name: camunda-8-10
spec:
  version: "8.10.13"
  connectors:
    version: "8.10.11"
  searchServer:
    versions:
      - engine: elasticsearch
        version: "9.4.10"
  databaseServer:
    version: "17"
```

Create the management release as well. If you use a claim, check the [allowed management releases](crds/camundamanagementclusterclaim.md#versions) of the claim namespace first.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementRelease
metadata:
  name: plane-8-10
spec:
  identity:
    version: "8.10.7"
  keycloak:
    version: "26.6.4"
  hub:
    version: "8.10.9"
  databaseServer:
    version: "17"
```

The same manifests are in [`config/example/presets`](https://github.com/konsole-is/camunda-operator/tree/main/config/example/presets) and [`config/example/releases`](https://github.com/konsole-is/camunda-operator/tree/main/config/example/releases).

## 5. Create the databases

Keycloak, Management Identity, and Hub each need a PostgreSQL database of their own. A `DatabaseServer` runs the PostgreSQL server. It names the class `cloudnative-pg`, which the operator creates when it starts. The field `databaseServerConfig` names the contract that the server publishes, here `my-db-server`.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServer
metadata:
  name: my-db
  namespace: my-management-ns
spec:
  class: cloudnative-pg
  managementReleaseRef: plane-8-10
  size:
    resources:
      requests:
        cpu: 250m
        memory: 512Mi
  instances: 1
  storage:
    size: 8Gi
  databaseServerConfig: my-db-server
```

Wait until it is ready. The first start pulls the PostgreSQL image.

```bash
kubectl wait databaseserver/my-db -n my-management-ns \
  --for=condition=Ready --timeout=10m
```

Then create one `Database` per component. Each one creates a `DatabaseConfig` of the same name, which the management plane names in step 6.

```yaml
apiVersion: core.camunda.io/v1
kind: Database
metadata:
  name: my-keycloak-db
  namespace: my-management-ns
spec:
  serverRef: my-db-server
  databaseName: keycloak
---
apiVersion: core.camunda.io/v1
kind: Database
metadata:
  name: my-identity-db
  namespace: my-management-ns
spec:
  serverRef: my-db-server
  databaseName: identity
---
apiVersion: core.camunda.io/v1
kind: Database
metadata:
  name: my-hub-db
  namespace: my-management-ns
spec:
  serverRef: my-db-server
  databaseName: hub
```

## 6. Create the management plane

A `CamundaPlatformConfig` holds the settings that all clusters share. This one selects basic authentication for the orchestration cluster. That choice is separate from the sign-in to Hub, which goes through Keycloak.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaPlatformConfig
metadata:
  name: my-platform-config
spec:
  auth:
    method: basic
```

This configuration sets no license key, because it has no `licenseSecretRef`. `CamundaPlatformConfig` is cluster-scoped. It has no namespace.

Hub sends notification mail, and it needs an SMTP server. On this local cluster, run [Mailpit](https://mailpit.axllent.org/), which accepts every message and delivers none:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: smtp
  namespace: my-management-ns
spec:
  replicas: 1
  selector:
    matchLabels:
      app: smtp
  template:
    metadata:
      labels:
        app: smtp
    spec:
      containers:
        - name: mailpit
          image: axllent/mailpit:v1.31.6
          ports:
            - containerPort: 1025
              name: smtp
---
apiVersion: v1
kind: Service
metadata:
  name: smtp
  namespace: my-management-ns
spec:
  selector:
    app: smtp
  ports:
    - name: smtp
      port: 1025
      targetPort: smtp
```

Then create the management plane:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementCluster
metadata:
  name: my-management
  namespace: my-management-ns
spec:
  releaseRef: plane-8-10
  platformConfigRef: my-platform-config
  clusterSelector:
    matchLabels:
      environment: production
  identityProvider:
    keycloak:
      externalUrl: "http://my-management-keycloak-service.my-management-ns.svc:8080/auth"
      databaseConfigRef: my-keycloak-db
  identity:
    externalUrl: "http://localhost:8084"
    databaseConfigRef: my-identity-db
    admin:
      username: admin
      email: admin@example.com
  hub:
    externalUrl: "http://localhost:8087"
    websocketsExternalUrl: "http://localhost:8089"
    databaseConfigRef: my-hub-db
    mail:
      smtpHost: smtp.my-management-ns.svc
      smtpPort: 1025
      fromAddress: hub@example.com
      tls: false
```

Each `externalUrl` is the address that your browser opens. Step 8 forwards each of these ports to its Service.

The Keycloak `externalUrl` is different. The pods of the management plane reach Keycloak at this address too, so it is the address of the Keycloak Service inside the cluster. Its path must be exactly `/auth`. Step 8 makes your browser reach the same address.

`clusterSelector` selects the orchestration clusters that Hub lists. This one selects every `CamundaCluster` with the label `environment: production`.

Wait until it is ready. The first start pulls the images of Keycloak, Management Identity, and Hub, and can take a few minutes. On its new database, Hub first runs one pod that migrates the database, and then starts in full.

```bash
kubectl wait camundamanagementcluster/my-management -n my-management-ns \
  --for=condition=Ready --timeout=15m
kubectl get camundamanagementcluster -n my-management-ns
```

```
NAME            READY   REASON    AGE
my-management   True    Healthy   9m
```

If `Ready` stays `False`, the reason names the problem. [Status](crds/camundamanagementcluster.md#status) says what to do for each reason. For example, `KeycloakOperatorNotInstalled` means that the operator started before the Keycloak CRDs existed. Restart the operator.

## 7. Create the orchestration cluster

The orchestration cluster stores its data in Elasticsearch. Create the [SearchServer](crds/searchserver.md) first. It names the class `eck`, which the operator creates when it starts, and takes its version from the release. It publishes the `SearchConfig` `my-storage-config`, which the cluster names in `spec.storage.search`.

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServer
metadata:
  name: my-cluster-es
  namespace: my-cluster-ns
spec:
  class: eck
  engine: elasticsearch
  releaseRef: camunda-8-10
  instances: 1
  size:
    resources:
      requests:
        cpu: 500m
        memory: 1Gi
  storage:
    size: 16Gi
  searchConfig: my-storage-config
```

Then the cluster. The label `environment: production` is what the `clusterSelector` of step 6 matches.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
  labels:
    environment: production
spec:
  presetRef: small
  releaseRef: camunda-8-10
  platformConfigRef: my-platform-config
  storage:
    search: my-storage-config
  externalUrl: "http://localhost:8088"
```

Wait until it is ready. The cluster waits for Elasticsearch, and the first start pulls both images.

```bash
kubectl wait camundacluster/my-cluster -n my-cluster-ns \
  --for=condition=Ready --timeout=15m
```

Then wait until the management plane serves the cluster. It attaches the cluster a short time after the cluster is ready:

```bash
kubectl wait camundamanagementcluster/my-management -n my-management-ns \
  --for=jsonpath='{.status.clusters[?(@.name=="my-cluster")].attached}'=true --timeout=5m
kubectl get camundamanagementcluster my-management -n my-management-ns \
  -o jsonpath='{range .status.clusters[*]}{.name}{"\t"}{.attached}{"\t"}{.reason}{"\n"}{end}'
```

```
my-cluster	true
```

If the wait ends without success, the line shows `false` and a reason. [Clusters](crds/camundamanagementcluster.md#clusters) lists the other reasons.

## 8. Sign in to Hub

The operator creates the first administrator, `admin`. The Secret `my-management-identity-admin` holds the password:

```bash
kubectl get secret my-management-identity-admin -n my-management-ns \
  -o go-template='{{.data.password | base64decode}}'
```

Your browser must reach Keycloak at its `externalUrl` from step 6. Add this line to the hosts file of your computer. The file is `/etc/hosts` on Linux and macOS, and `C:\Windows\System32\drivers\etc\hosts` on Windows. Edit it as an administrator.

```
127.0.0.1 my-management-keycloak-service.my-management-ns.svc
```

Forward the ports of Keycloak, Management Identity, and the two Hub processes. Each command runs until you stop it, so run each one in a terminal of its own:

```bash
kubectl port-forward svc/my-management-keycloak-service -n my-management-ns 8080:8080
kubectl port-forward svc/my-management-identity -n my-management-ns 8084:80
kubectl port-forward svc/my-management-hub-restapi -n my-management-ns 8087:80
kubectl port-forward svc/my-management-hub-websockets -n my-management-ns 8089:80
```

The local ports are the ports in the URLs of step 6. If you change the local port of Management Identity or Hub, change its URL too. Keep Keycloak on local port 8080, because its `externalUrl` names that port.

Open <http://localhost:8087>. Hub sends you to the Keycloak sign-in page. Sign in as `admin` with the password above. Hub lists `my-cluster`. Hub restarts its pods when a cluster joins. If a port forward of Hub stops, start it again. If the list is empty, wait one minute and reload the page.

Management Identity is at <http://localhost:8084>. Sign in there with the same user.

To open Operate on the cluster, forward the gateway port in another terminal. Local port 8080 is in use by Keycloak, so this guide uses 8088, the port of the cluster `externalUrl` in step 7:

```bash
kubectl port-forward svc/my-cluster-gateway -n my-cluster-ns 8088:8080
```

Open <http://localhost:8088/operate/>.

Operate uses the basic authentication of the cluster, not Keycloak. Its user and password are not the ones of Management Identity. The username is `admin`, and the Secret `my-cluster-camunda-admin` holds the password:

```bash
kubectl get secret my-cluster-camunda-admin -n my-cluster-ns \
  -o go-template='{{.data.password | base64decode}}'
```

## 9. Optional: add Optimize

Optimize reads the data of one orchestration cluster and signs in through the management plane. It needs more memory on top of the sizes in [Before you start](#before-you-start).

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaOptimize
metadata:
  name: my-cluster-optimize
  namespace: my-cluster-ns
spec:
  version: "8.10.13"
  managementAuthRef: my-management
  externalUrl: "http://localhost:8090"
  clusterRef:
    name: my-cluster
```

`managementAuthRef` names the contract that `my-management` publishes. Wait until it is ready:

```bash
kubectl wait camundaoptimize/my-cluster-optimize -n my-cluster-ns \
  --for=condition=Ready --timeout=15m
```

The management plane also registers the sign-in address of Optimize in Keycloak and gives `admin` the Optimize role. Until it has done so, the sign-in to Optimize fails. The condition `OptimizeCallbacksReady` reads `True` with the reason `NoCallbacks` before any Optimize exists, so wait for the reason `Healthy`:

```bash
kubectl wait camundamanagementcluster/my-management -n my-management-ns \
  --for=jsonpath='{.status.conditions[?(@.type=="OptimizeCallbacksReady")].reason}'=Healthy \
  --timeout=5m
```

Then forward the port of Optimize. The command runs until you stop it, so run it in a terminal of its own:

```bash
kubectl port-forward svc/my-cluster-optimize-webapp -n my-cluster-ns 8090:8090
```

Open <http://localhost:8090> and sign in as `admin`. The Keycloak port forward and the hosts file line of step 8 must stay in place. See [CamundaOptimize](crds/camundaoptimize.md) for the rest.

This local setup has one limit for Optimize. The Optimize pod calls Management Identity at its `externalUrl`, `http://localhost:8084`, and that address does not answer inside the cluster. The parts of Optimize that read users or tenants from Management Identity can fail. The limit goes away when the `externalUrl` of Management Identity also answers inside the cluster, as a real domain usually does.

## 10. Clean up

```bash
kubectl delete camundaoptimize my-cluster-optimize -n my-cluster-ns --ignore-not-found
kubectl delete camundacluster my-cluster -n my-cluster-ns
kubectl delete searchserver my-cluster-es -n my-cluster-ns
kubectl delete camundamanagementcluster my-management -n my-management-ns
kubectl delete database --all -n my-management-ns
kubectl delete databaseserver my-db -n my-management-ns
kubectl delete camundaplatformconfig my-platform-config
kubectl delete namespace my-management-ns my-cluster-ns
```

Deleting the namespace `my-management-ns` also removes the Keycloak Operator. The preset and the release stay. Delete them when nothing else uses them:

```bash
kubectl delete camundaclusterpreset small
kubectl delete camundarelease camunda-8-10
kubectl delete camundamanagementrelease plane-8-10
```

To remove the whole Kubernetes cluster at once, delete the kind cluster instead:

```bash
kind delete cluster --name camunda
```

Neither way removes the line that you added to the hosts file in step 8. Remove the line with `my-management-keycloak-service.my-management-ns.svc` yourself. The file is `/etc/hosts` on Linux and macOS, and `C:\Windows\System32\drivers\etc\hosts` on Windows.

## Next steps

- [Management plane](guides/management-plane.md): run the management plane on your own domain or with your own identity provider. It also covers Camunda 8.9.
- [CamundaManagementCluster reference](crds/camundamanagementcluster.md): every condition and generated Secret, with a link to every field.
- [Presets](guides/presets.md): write the sizes once and create each cluster in a few lines.
- [Getting started](getting-started.md): an orchestration cluster alone, without a management plane.
