# CloudNativePGSettings

`CloudNativePGSettings` is a cluster-scoped kind in the group `providers.camunda.io/v1`. It holds the settings that the operator applies to each [DatabaseServer](databaseserver.md) that runs on CloudNativePG. A [DatabaseServerClass](databaseserverclass.md) of the controller `camunda.io/cloudnative-pg` points to it with `parametersRef`. The settings apply to every server of each class that points to them.

The operator creates the settings `default` when it starts and no object of that name exists. The class `cloudnative-pg` points to `default`. The operator never changes an existing object, so your edits stay. If you delete `default`, the operator creates it again at its next start.

The smallest settings set nothing. The API server fills in the defaults, so `kubectl get cloudnativepgsettings default -o yaml` shows:

```yaml
apiVersion: providers.camunda.io/v1
kind: CloudNativePGSettings
metadata:
  name: default
spec:
  imageRepository: ghcr.io/cloudnative-pg/postgresql
  archive:
    baseBackupSchedule: "0 0 2 * * *"
```

```mermaid
graph LR
    DBS[DatabaseServer] -.->|class| CLS[DatabaseServerClass]
    CLS -.->|parametersRef| SET[CloudNativePGSettings]
```

## A change reaches every server

A change of the settings reaches each server of each class that points to them. You do not edit the servers. A field that the server sets itself wins over the settings: `storage.className` of a server wins over `storageClassName`. A parameter in `spec.parameters` of a server wins over the parameter of the same name in `parameters`.

To give some servers other settings, create a second settings object and a class that points to it. The servers then name that class. See [Settings](databaseserverclass.md#settings).

## Image

The image of a server is `imageRepository` with the PostgreSQL major of the server as the tag, for example `ghcr.io/cloudnative-pg/postgresql:17`. For an air-gapped cluster, point `imageRepository` at a mirror before you create a server:

```yaml
apiVersion: providers.camunda.io/v1
kind: CloudNativePGSettings
metadata:
  name: default
spec:
  imageRepository: mirror.example.com/postgresql
  # ... the rest of your settings
```

The tag is the major version, so the mirror must publish the same tags. A pull Secret goes on the ServiceAccount of each server. See [Images](databaseserver.md#images).

## Storage

`storageClassName` is the StorageClass of the data volumes of a server that names none in `storage.className`. When both are unset, the volumes use the default StorageClass of the Kubernetes cluster.

`walStorageSize` puts the write-ahead log of each instance on a separate volume of that size. Without it, the log stays on the data volume.

```yaml
apiVersion: providers.camunda.io/v1
kind: CloudNativePGSettings
metadata:
  name: ssd
spec:
  storageClassName: ssd
  walStorageSize: 32Gi
  # ... the rest of your settings
```

A raised `walStorageSize` grows the volumes in place when the StorageClass allows volume expansion. A volume cannot shrink. A server whose volume is larger than a lowered value keeps its volume and records a Warning event with reason `StorageShrinkIgnored`. You can add `walStorageSize` later, but a server never gives up the volume. If you remove the field, each server that has the volume keeps it and records a Warning event with reason `WALStorageKept`.

## Scheduling and pod metadata

`scheduling` decides which nodes the instance pods run on. It holds the node affinity, the pod affinity, the pod anti-affinity, the topology spread constraints, and the tolerations. `podLabels` and `podAnnotations` are extra labels and annotations on the instance pods. A label of `podLabels` never replaces a [discovery label](../architecture.md#discovery-labels).

```yaml
apiVersion: providers.camunda.io/v1
kind: CloudNativePGSettings
metadata:
  name: default
spec:
  scheduling:
    tolerations:
      - key: dedicated
        operator: Equal
        value: databases
        effect: NoSchedule
  podLabels:
    team: platform
  # ... the rest of your settings
```

The instance pods of a server prefer separate nodes. `podAntiAffinity` replaces this preference, and `podAntiAffinity: {}` turns it off. In `podAntiAffinity` and `topologySpreadConstraints`, a rule without a `labelSelector` selects the pods of the same server. So one rule fits every server that uses the settings. See [Spread the pods over nodes and zones](../guides/operations.md#spread-the-pods-over-nodes-and-zones) for an example of both fields.

## PostgreSQL parameters

`parameters` gives each server default PostgreSQL parameters, by name:

```yaml
apiVersion: providers.camunda.io/v1
kind: CloudNativePGSettings
metadata:
  name: default
spec:
  parameters:
    work_mem: 8MB
    log_min_duration_statement: 1s
  # ... the rest of your settings
```

A server that sets a parameter of the same name in `spec.parameters` uses its own value. The other defaults still apply to it. `status.parameters` of each server shows the result. See [PostgreSQL parameters](databaseserver.md#postgresql-parameters).

The API server refuses the same names as on a `DatabaseServer`, with the same message. The servers also refuse the same names and values as their own, and CloudNativePG can refuse more. See [Refused parameters](databaseserver.md#refused-parameters). A refused parameter does not stop the servers: `ParametersReady` on each server names it, and the other parameters still apply.

PostgreSQL reads some parameters only at its start, such as `max_connections`. A change of such a parameter restarts the instances of every server of the classes that point to the settings. To try a value on one server first, set it in `spec.parameters` of that server. When it works, move it to the settings and remove it from the server.

## Monitoring

CloudNativePG serves Prometheus metrics on every instance pod. Set `monitoring.podMonitor.enabled` to give each server a `PodMonitor` over its instance pods. The `PodMonitor` of the server `my-db` is `my-db-metrics`.

```yaml
apiVersion: providers.camunda.io/v1
kind: CloudNativePGSettings
metadata:
  name: default
spec:
  monitoring:
    podMonitor:
      enabled: true
      interval: "30s"
      labels:
        release: prometheus
  # ... the rest of your settings
```

`MonitoringReady` on each server reports the `PodMonitor`. If the Kubernetes cluster does not serve the `PodMonitor` kind, the operator creates nothing, and the servers stay ready.

## Base backups

`archive.baseBackupSchedule` is when a server with `spec.pitr` takes a base backup. It is a six-field cron in UTC, with seconds first: seconds, minutes, hours, day of month, month, day of week. The default `0 0 2 * * *` runs daily at 02:00. The descriptors `@yearly`, `@annually`, `@monthly`, `@weekly`, `@daily`, `@midnight`, `@hourly`, and `@every <duration>` are also accepted. CloudNativePG reads the schedule in the [robfig/cron format](https://pkg.go.dev/github.com/robfig/cron#hdr-CRON_Expression_Format).

```yaml
apiVersion: providers.camunda.io/v1
kind: CloudNativePGSettings
metadata:
  name: default
spec:
  archive:
    baseBackupSchedule: "0 30 1 * * *"
  # ... the rest of your settings
```

The first base backup runs on the primary as soon as the primary is healthy and Barman is ready. It does not wait for the next scheduled time. Later backups follow the target policy of the CloudNativePG cluster. See [Readiness of the archive](databaseserver.md#readiness-of-the-archive).

The API server refuses these values:

- A five-field cron. CloudNativePG reads its first field as seconds, so `0 2 * * *` runs every hour, not daily.
- A value outside the range of its field, for example hour `24`.
- A step of more than three digits, or an `@every` number of more than six digits on each side of the point.

A range that reads downward, such as `FRI-MON`, passes the API server. Each class that points to the settings then reports `Accepted` `False` with reason `InvalidParameters`, and the message names the schedule. Each server of those classes reports `Ready` `False` with reason `ClassNotAccepted`.

## Deletion

The operator does not keep settings that a class points to. When they are gone, each class that points to them reports `Accepted` `False` with reason `InvalidParameters`. Its servers report `Ready` `False` with reason `ClassNotAccepted`, and their instances keep running. Create the settings again to clear both.

## Status

`CloudNativePGSettings` has no status. `kubectl get cloudnativepgsettings` shows the name and the age. A problem with the settings shows on the `Accepted` condition of each class that points to them. See [DatabaseServerClass](databaseserverclass.md#status).

## Fields

The [API reference](api-reference.md#cloudnativepgsettings) lists every field of `CloudNativePGSettings`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `imageRepository` is a lowercase repository name, with no tag and no digest. A registry host can carry a port, as in `registry:5000/postgresql`.
- `archive.baseBackupSchedule` must be a six-field cron or a descriptor. See [Base backups](#base-backups).
- `monitoring.podMonitor.interval` is a Prometheus duration, such as `30s`.
- `parameters` holds at most 64 names, and none of the names that a `DatabaseServer` refuses. A server adds up to 64 names of its own, so it can run up to 128. See the [validation rules of DatabaseServer](databaseserver.md#validation-rules).

## A production-shaped example

```yaml
apiVersion: providers.camunda.io/v1
kind: CloudNativePGSettings
metadata:
  name: ssd
spec:
  imageRepository: mirror.example.com/postgresql
  storageClassName: ssd
  walStorageSize: 32Gi
  scheduling:
    tolerations:
      - key: dedicated
        operator: Equal
        value: databases
        effect: NoSchedule
  monitoring:
    podMonitor:
      enabled: true
      labels:
        release: prometheus
  archive:
    baseBackupSchedule: "0 0 2 * * *"
```

## Related

- [DatabaseServerClass](databaseserverclass.md): points to the settings with `parametersRef`.
- [DatabaseServer](databaseserver.md): the servers that the settings apply to.
- [Installation](../installation.md#requirements): CloudNativePG and the Barman Cloud plugin.
