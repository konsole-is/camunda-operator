# SearchServerClass

`SearchServerClass` is a cluster-scoped kind that names who provides a kind of search server. It names a controller, the settings of that controller, and the sizes that it offers. A [SearchServer](searchserver.md) names a class in `spec.class`, and the controller of that class provides the server.

The operator creates the class `eck` and the [ECKSettings](ecksettings.md) `default` when it starts and no object of that name exists. It never changes an existing class, so your edits stay. The class runs each server as an ECK `Elasticsearch`, with the settings `default`:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServerClass
metadata:
  name: eck
spec:
  controller: camunda.io/eck
  parametersRef:
    group: providers.camunda.io
    kind: ECKSettings
    name: default
```

```mermaid
graph LR
    SS[SearchServer] -.->|class| CLS[SearchServerClass]
    CLS -.->|parametersRef| SET[ECKSettings]
```

## Controller

`spec.controller` names the controller that serves the servers of the class, as a name with a domain prefix. The operator serves `camunda.io/eck`. A plugin can serve a controller of its own name, for example for a managed search service of a cloud. [Write a search class controller](../guides/writing-a-search-class-controller.md) describes what such a controller does. `spec.controller` cannot change after you create the class.

Only the controller that the class names writes the status of the class and of its servers. A class that no controller serves has no status, and its servers have none either. When the controller stops later, the class and its servers keep their last status, and nothing updates it.

```
$ kubectl get searchserverclass
NAME   ACCEPTED   REASON     CONTROLLER       AGE
eck    True       Accepted   camunda.io/eck   5d
```

## Settings

`spec.parametersRef` names a cluster-scoped object that holds the settings of the controller for this class. Its kind depends on the controller. The controller `camunda.io/eck` reads an [ECKSettings](ecksettings.md) of the group `providers.camunda.io`. A class of this controller without `parametersRef` uses no settings.

Each class points to one settings object, and many classes can point to the same one. For servers with other settings, create a second class with settings of its own. A class for servers on fast volumes:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServerClass
metadata:
  name: eck-ssd
spec:
  controller: camunda.io/eck
  parametersRef:
    group: providers.camunda.io
    kind: ECKSettings
    name: ssd
```

If the settings object does not exist, or is of a kind that the controller does not read, `Accepted` is `False` with reason `InvalidParameters`. Each server of the class then reports `Ready` `False` with reason `ClassNotAccepted`. The servers keep running.

## Sizes

`spec.sizes` lists the sizes that the class offers, at most 32. Each offer has a name, a description, and a size in the form of `spec.size` of a server. An offer is a suggestion for a person or a tool that creates a server, such as the fleet manager. The values of the chosen offer are copied into `spec.size` of the server. A class without sizes offers free input.

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServerClass
metadata:
  name: eck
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

## Environments

An [Environment](environment.md#policy) lists the classes that the claims in its namespaces can use, in `spec.searchServerClasses`.

## Deletion

A class of the controller `camunda.io/eck` stays while a `SearchServer` names it. Its deletion completes when the last server of the class is gone. The settings that the class points to stay.

If no class `eck` exists when the operator starts, the operator creates it again.

## Status

A class reports one condition, `Accepted`. It has no `Ready` condition.

```yaml
status:
  observedGeneration: 1
  conditions:
    - type: Accepted
      status: "True"
      reason: Accepted
      message: The controller camunda.io/eck serves the class
```

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Accepted` | `Accepted` | The controller serves the class. | Nothing. |
| `Accepted` | `InvalidParameters` | The settings object of `parametersRef` does not exist, or the controller does not read its kind. The message names it, for example `ECKSettings "default" not found`. | Create the settings object, or fix `parametersRef`. |
| `Accepted` | `InvalidSizes` | An offer of `spec.sizes` has a negative amount, or a limit below its request. The message names it, for example `Size offer "small": the memory limit 1Gi is less than the memory request 2Gi.` | Fix the offer. |

`status.observedGeneration` is the last generation that the controller of the class processed.

## Fields

The [API reference](api-reference.md#searchserverclass) lists every field of `SearchServerClass`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `controller` is a name with a domain prefix, such as `camunda.io/eck`.
- `controller` cannot change: `controller is immutable`.
- `parametersRef` needs `group`, `kind`, and `name`.
- `sizes` holds at most 32 offers, each with a different `name`. A `name` is a lowercase DNS label of at most 63 characters. A `description` has at most 256 characters.
- The `size` of an offer needs `resources`, `instanceClass`, or both: `size needs resources, instanceClass, or both`.

## A production-shaped example

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServerClass
metadata:
  name: eck-ssd
spec:
  controller: camunda.io/eck
  parametersRef:
    group: providers.camunda.io
    kind: ECKSettings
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

- [SearchServer](searchserver.md): names the class in `spec.class`.
- [ECKSettings](ecksettings.md): the settings of the controller `camunda.io/eck`.
- [Environment](environment.md#policy): lists the classes that a claim can use in `spec.searchServerClasses`.
- [DatabaseServerClass](databaseserverclass.md): the class kind of a database server.
- [Write a search class controller](../guides/writing-a-search-class-controller.md): serve a class with a controller of your own.
