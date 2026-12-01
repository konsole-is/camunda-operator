# DatabaseServerClass

`DatabaseServerClass` is a cluster-scoped kind that names who provides a kind of database server. It names a controller, the settings of that controller, and the sizes that it offers. A [DatabaseServer](databaseserver.md) names a class in `spec.class`, and the controller of that class provides the server.

The operator creates the class `cloudnative-pg` when it starts and no class of that name exists. It never changes an existing class, so your edits stay. The class runs each server as a CloudNativePG cluster, with the [CloudNativePGSettings](cloudnativepgsettings.md) `default`:

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServerClass
metadata:
  name: cloudnative-pg
spec:
  controller: camunda.io/cloudnative-pg
  parametersRef:
    group: providers.camunda.io
    kind: CloudNativePGSettings
    name: default
```

```mermaid
graph LR
    DBS[DatabaseServer] -.->|class| CLS[DatabaseServerClass]
    CLS -.->|parametersRef| SET[CloudNativePGSettings]
```

## Controller

`spec.controller` names the controller that serves the servers of the class, as a name with a domain prefix. The operator serves `camunda.io/cloudnative-pg`. A plugin can serve a controller of its own name, for example for a managed database of a cloud. [Write a class controller](../guides/writing-a-class-controller.md) describes what such a controller does. `spec.controller` cannot change after you create the class.

Only the controller that the class names writes the status of the class and of its servers. A class whose controller never ran has no status, and its servers have none either. When the controller stops later, the class and its servers keep their last status, and nothing updates it.

```
$ kubectl get databaseserverclass
NAME             ACCEPTED   REASON     CONTROLLER                  AGE
cloudnative-pg   True       Accepted   camunda.io/cloudnative-pg   5d
```

## Settings

`spec.parametersRef` names a cluster-scoped object that holds the settings of the controller for this class. Its kind depends on the controller. The controller `camunda.io/cloudnative-pg` reads a [CloudNativePGSettings](cloudnativepgsettings.md) of the group `providers.camunda.io`. A class of this controller without `parametersRef` uses the default of each setting.

Each class points to one settings object, and many classes can point to the same one. For servers with other settings, create a second class with settings of its own. A class for servers on fast volumes:

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServerClass
metadata:
  name: cloudnative-pg-ssd
spec:
  controller: camunda.io/cloudnative-pg
  parametersRef:
    group: providers.camunda.io
    kind: CloudNativePGSettings
    name: ssd
```

If the settings object does not exist, or is of a kind that the controller does not read, `Accepted` is `False` with reason `InvalidParameters`. Each server of the class then reports `Ready` `False` with reason `ClassNotAccepted`. The instances that run do not change.

## Sizes

`spec.sizes` lists the sizes that the class offers, at most 32. Each offer has a name, a description, and a size in the form of `spec.size` of a server. An offer is a suggestion for a person or a tool that creates a server. The values of the chosen offer are copied into `spec.size` of the server. A class without sizes offers free input.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServerClass
metadata:
  name: cloudnative-pg
spec:
  sizes:
    - name: small
      description: For development.
      size:
        resources:
          requests:
            cpu: 500m
            memory: 1Gi
          limits:
            memory: 1Gi
    - name: large
      description: For production.
      size:
        resources:
          requests:
            cpu: "2"
            memory: 8Gi
          limits:
            memory: 8Gi
  # ... the rest of your class
```

A server does not keep the name of the offer. A change to an offer therefore changes no server. To resize a server, edit `spec.size` of the server.

An amount of an offer must not be negative, and a limit must not be less than its request. When an offer breaks one of these rules, `Accepted` is `False` with reason `InvalidSizes`. The message names the offer, the resource, and the amount. The servers of the class do not read the offers, so they keep running.

## Deletion

A class of the controller `camunda.io/cloudnative-pg` stays while a `DatabaseServer` names it. Its deletion completes when the last server of the class is gone. The settings that the class points to stay.

If no class `cloudnative-pg` exists when the operator starts, the operator creates it again.

## Status

A class reports one condition, `Accepted`. It has no `Ready` condition.

```yaml
status:
  observedGeneration: 1
  conditions:
    - type: Accepted
      status: "True"
      reason: Accepted
      message: The controller camunda.io/cloudnative-pg serves the class
```

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Accepted` | `Accepted` | The controller serves the class. | Nothing. |
| `Accepted` | `InvalidParameters` | The settings object of `parametersRef` does not exist, or the controller does not read its kind. Or it holds a value that the controller cannot use. The message names it, for example `CloudNativePGSettings "default" not found`. | Create the settings object, or fix `parametersRef` or the value. |
| `Accepted` | `InvalidSizes` | An offer of `spec.sizes` has a negative amount, or a limit below its request. The message names it, for example `Size offer "small": the memory limit 1Gi is less than the memory request 2Gi.` | Fix the offer. |

`status.observedGeneration` is the last generation that the controller of the class processed.

## Fields

The [API reference](api-reference.md#databaseserverclass) lists every field of `DatabaseServerClass`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `controller` is a name with a domain prefix, such as `camunda.io/cloudnative-pg`.
- `controller` cannot change: `controller is immutable`.
- `parametersRef` needs `group`, `kind`, and `name`.
- `sizes` holds at most 32 offers, each with a different `name`. A `name` is a lowercase DNS label of at most 63 characters. A `description` has at most 256 characters.
- The `size` of an offer needs `resources`, `instanceClass`, or both: `size needs resources, instanceClass, or both`.

## A production-shaped example

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServerClass
metadata:
  name: cloudnative-pg-ssd
spec:
  controller: camunda.io/cloudnative-pg
  parametersRef:
    group: providers.camunda.io
    kind: CloudNativePGSettings
    name: ssd
  sizes:
    - name: small
      description: For development.
      size:
        resources:
          requests:
            cpu: 500m
            memory: 1Gi
          limits:
            memory: 1Gi
    - name: large
      description: For production.
      size:
        resources:
          requests:
            cpu: "2"
            memory: 8Gi
          limits:
            memory: 8Gi
```

## Related

- [DatabaseServer](databaseserver.md): names the class in `spec.class`.
- [CloudNativePGSettings](cloudnativepgsettings.md): the settings of the controller `camunda.io/cloudnative-pg`.
- [Environment](environment.md): lists the classes that a claim can use in `spec.databaseServerClasses`.
- [Write a class controller](../guides/writing-a-class-controller.md): serve a class with a controller of your own.
