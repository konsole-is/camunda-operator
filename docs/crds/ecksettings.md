# ECKSettings

`ECKSettings` is a cluster-scoped kind in the group `providers.camunda.io`, version `v1`. It holds the settings that the operator applies to each [SearchServer](searchserver.md) that runs on ECK. A [SearchServerClass](searchserverclass.md) of the controller `camunda.io/eck` points to it with `parametersRef`. The settings apply to every server of each class that points to them.

The operator creates the settings `default` when it starts and no object of that name exists. The class `eck` points to `default`. The operator never changes an existing object, so your edits stay. If you delete `default`, the operator creates it again at its next start.

The smallest settings set nothing, and `default` starts that way:

```yaml
apiVersion: providers.camunda.io/v1
kind: ECKSettings
metadata:
  name: default
spec: {}
```

```mermaid
graph LR
    SS[SearchServer] -.->|class| CLS[SearchServerClass]
    CLS -.->|parametersRef| SET[ECKSettings]
```

## A change reaches every server

A change of the settings reaches each server of each class that points to them. You do not edit the servers. A field that the server sets itself wins over the settings: `storage.className` of a server wins over `storageClassName`.

To give some servers other settings, create a second settings object and a class that points to it. The servers then name that class. See [Settings](searchserverclass.md#settings).

## Storage

`storageClassName` is the StorageClass of the data volumes of a server that names none in `storage.className`. When both are unset, the volumes use the default StorageClass of the Kubernetes cluster.

```yaml
apiVersion: providers.camunda.io/v1
kind: ECKSettings
metadata:
  name: ssd
spec:
  storageClassName: ssd
  # ... the rest of your settings
```

The StorageClass of a server cannot change once the server runs. If you change `storageClassName` later, a running server keeps its StorageClass and records a Warning event with reason `StorageClassChangeIgnored`. A new server takes the new StorageClass. A suspended server takes it when it resumes, and the volumes that the suspension kept keep their old StorageClass.

## Data volumes on deletion

`persistentVolumeClaimRetentionPolicy.whenDeleted` says what happens to the data volumes when you delete a server. With `Delete`, the default, the volumes go with the server. With `Retain`, they stay, and a later server of the same name in the same namespace attaches them again. Suspension always keeps the volumes, whatever this field says.

```yaml
apiVersion: providers.camunda.io/v1
kind: ECKSettings
metadata:
  name: default
spec:
  persistentVolumeClaimRetentionPolicy:
    whenDeleted: Retain
  # ... the rest of your settings
```

A retained volume that is larger than `storage.size` of the new server keeps its size. The server then records a Warning event with reason `StorageShrinkIgnored`. To start with empty volumes, delete the kept volumes before you create the server again.

## Scheduling and pod metadata

`scheduling` decides which nodes the Elasticsearch pods run on. It holds the node affinity, the pod affinity, the pod anti-affinity, the topology spread constraints, and the tolerations. `podLabels` and `podAnnotations` are extra labels and annotations on these pods. A label of `podLabels` never replaces a [discovery label](../architecture.md#discovery-labels).

The annotation `camunda.io/service-account-hash` belongs to the operator. A value for it in `podAnnotations` does not reach the pods.

```yaml
apiVersion: providers.camunda.io/v1
kind: ECKSettings
metadata:
  name: default
spec:
  scheduling:
    tolerations:
      - key: dedicated
        operator: Equal
        value: elasticsearch
        effect: NoSchedule
  podLabels:
    team: platform
  # ... the rest of your settings
```

The Elasticsearch pods of a server prefer separate nodes. `podAntiAffinity` replaces this preference, and `podAntiAffinity: {}` turns it off. In `podAntiAffinity` and `topologySpreadConstraints`, a rule without a `labelSelector` selects the pods of the same server. So one rule fits every server that uses the settings. See [Spread the pods over nodes and zones](../guides/operations.md#spread-the-pods-over-nodes-and-zones) for an example of both fields.

## Extra environment and keystore entries

`extraEnv` and `extraEnvFrom` add environment variables to every Elasticsearch node. `secureSettings` names Secrets that ECK loads into the keystore of every node. An empty `entries` list loads every key of the Secret under its own name. With `entries`, each key becomes the keystore entry that its `path` names.

```yaml
apiVersion: providers.camunda.io/v1
kind: ECKSettings
metadata:
  name: default
spec:
  extraEnvFrom:
    - configMapRef:
        name: es-extra-env
  secureSettings:
    - secretName: es-gcs-credentials
      entries:
        - key: credentials.json
          path: gcs.client.default.credentials_file
  # ... the rest of your settings
```

The settings are cluster-scoped, and the objects that they name are not. A server reads each Secret and ConfigMap from its own namespace. So each one must exist in the namespace of every server of each class that points to the settings. A server whose namespace lacks one is not ready. A missing Secret, or a missing key of a Secret, gives `Ready` `False` with reason `MissingSecret`. A missing ConfigMap, or a missing key of a ConfigMap, gives `InvalidReference`. See [Settings references](searchserver.md#settings-references).

A reference in `extraEnv` or `extraEnvFrom` with `optional: true` can be missing. The server does not check it.

The operator adds the credentials of the bucket of a server to the keystore itself. Use `secureSettings` for all other keystore entries.

## Monitoring

Elasticsearch serves no Prometheus endpoint itself. Set `monitoring.serviceMonitor.enabled` to run the Prometheus `elasticsearch_exporter` for each server, in the Deployment `<name>-es-exporter`. Each server also gets the ServiceMonitor `<name>-es-metrics` when the Kubernetes cluster serves that kind. For the server `my-cluster-es`, these are `my-cluster-es-es-exporter` and `my-cluster-es-es-metrics`. When you turn monitoring off, the servers remove the exporter and the ServiceMonitor.

```yaml
apiVersion: providers.camunda.io/v1
kind: ECKSettings
metadata:
  name: default
spec:
  monitoring:
    serviceMonitor:
      enabled: true
      labels:
        release: prometheus
    exporter:
      resources:
        requests:
          cpu: 50m
          memory: 64Mi
  # ... the rest of your settings
```

`monitoring.exporter.image` replaces the exporter image, `quay.io/prometheuscommunity/elasticsearch-exporter:v1.9.0` by default. `monitoring.exporter.resources` sets the CPU and memory of the exporter.

`MetricsReady` on each server reports the exporter, and it never affects `Ready`. If the Kubernetes cluster does not serve the ServiceMonitor kind, the exporter still runs, and the servers create no ServiceMonitor.

## Deletion

The operator does not keep settings that a class points to. When they are gone, each class that points to them reports `Accepted` `False` with reason `InvalidParameters`. Its servers report `Ready` `False` with reason `ClassNotAccepted`, and the servers keep running. Create the settings again to clear both.

## Status

`ECKSettings` has no status. `kubectl get ecksettings` shows the name and the age. A missing settings object shows on the `Accepted` condition of each class that points to it. See [SearchServerClass](searchserverclass.md#status). A Secret or ConfigMap that a server cannot find shows on `Ready` of that server.

## Fields

The [API reference](api-reference.md#ecksettings) lists every field of `ECKSettings`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `secureSettings[].secretName` must not be empty. Each entry needs a `key` and a `path`.
- `persistentVolumeClaimRetentionPolicy.whenDeleted` must be `Retain` or `Delete`.

## A production-shaped example

```yaml
apiVersion: providers.camunda.io/v1
kind: ECKSettings
metadata:
  name: ssd
spec:
  storageClassName: ssd
  scheduling:
    tolerations:
      - key: dedicated
        operator: Equal
        value: elasticsearch
        effect: NoSchedule
  podLabels:
    team: platform
  monitoring:
    serviceMonitor:
      enabled: true
      labels:
        release: prometheus
  persistentVolumeClaimRetentionPolicy:
    whenDeleted: Retain
```

## Related

- [SearchServerClass](searchserverclass.md): points to the settings with `parametersRef`.
- [SearchServer](searchserver.md): the servers that the settings apply to.
- [Installation](../installation.md#requirements): ECK.
