# Environment

An `Environment` sets the policy for the claims in its namespaces. A claim is a request for a Camunda cluster or a management plane, in one namespace. The [fleet manager](../fleet-manager/install.md) is the web app that creates claims. A namespace belongs to the `Environment` that its label `fleet.camunda.io/environment` names. An `Environment` is cluster-scoped.

The policy names the releases, the presets, the database server classes, and the search server classes that a claim can use. It also names the plugin options of each `PluginSection` of the create flow, for example "Backup storage". Each option is a `PluginRegistration`. The policy sets the parameter values of each option and the deletion default.

!!! note
    `fleet.camunda.io/v1alpha1` is an alpha API. Its fields can change in a later release. The operator creates the cluster of a [CamundaClusterClaim](camundaclusterclaim.md) and the plane of a [CamundaManagementClusterClaim](camundamanagementclusterclaim.md).

The smallest manifest:

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: Environment
metadata:
  name: production
spec:
  releases:
    allowed:
      - camunda-8-9-0
    default: camunda-8-9-0
```

```mermaid
graph LR
    NS[Namespace] -.->|"label fleet.camunda.io/environment"| ENV[Environment]
    ENV -.->|releases| CR[CamundaRelease]
    ENV -.->|presets| CCP[CamundaClusterPreset]
    ENV -.->|databaseServerClasses| DBSC[DatabaseServerClass]
    ENV -.->|searchServerClasses| SSC[SearchServerClass]
    ENV -.->|platformConfigRef| PFC[CamundaPlatformConfig]
    ENV -.->|sections| PS[PluginSection]
    ENV -.->|"sections, parameters"| PR[PluginRegistration]
```

## Namespaces

To put a namespace in an environment, give the namespace the label `fleet.camunda.io/environment` with the name of the environment:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: my-cluster-ns
  labels:
    fleet.camunda.io/environment: production
```

`status.namespaces` is the number of namespaces that carry the label with the name of the environment. It is `0` when no namespace carries it. To move a namespace to another environment, change the value of the label. A namespace without the label belongs to no environment.

## References

The spec names cluster-scoped objects by their names:

| Field | Kind |
| --- | --- |
| `spec.platformConfigRef` | `CamundaPlatformConfig` |
| `spec.presets.camundaCluster` | `CamundaClusterPreset` |
| `spec.databaseServerClasses` | `DatabaseServerClass` |
| `spec.searchServerClasses` | `SearchServerClass` |
| `spec.releases.allowed`, `spec.releases.default` | `CamundaRelease` |
| the keys of `spec.sections` | `PluginSection` |
| `spec.sections.<section>.allowed`, `spec.sections.<section>.default`, the keys of `spec.parameters` | `PluginRegistration` |

When one of these objects does not exist, `Ready` is `False` with reason `InvalidReference`. The message names the kind and the name of each missing object:

```yaml
status:
  observedGeneration: 2
  namespaces: 3
  conditions:
    - type: Ready
      status: "False"
      reason: InvalidReference
      message: "The spec names objects that do not exist: CamundaRelease camunda-8-10-0, PluginSection backup-storage"
      observedGeneration: 2
      lastTransitionTime: "2026-10-15T09:12:44Z"
```

To correct it, create each missing object, or remove its name from the spec. You do not need to edit the environment after you create an object. `Ready` changes to `True` when the last missing object exists. When you delete an object that the spec names, `Ready` changes to `False` again.

### Management releases

`spec.managementReleases` controls the [management releases](camundamanagementrelease.md) of plane claims in the namespaces of this environment. A cluster release with the same name cannot supply a plane. The default must be in `allowed`.

```yaml
spec:
  managementReleases:
    allowed: [plane-8-10, plane-canary]
    default: plane-8-10
```

A claim without `spec.releaseRef` follows a change of the default. An empty list allows no new selection. A claim can keep the release of its own plane after the name leaves the list. A new selection outside the list gives `NotAllowed`. A missing release gives `InvalidReference`.

## Policy

`spec.sections` holds the policy of each `PluginSection`, by section name. A claim can select only a registration in `allowed`. The create flow of the fleet manager preselects `default`. The empty option selects no registration of the section. `required: true` makes a claim select a registration, and the fleet manager then hides the empty option. A section that is not in `spec.sections` offers only the empty option:

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: Environment
metadata:
  name: production
spec:
  sections:
    backup-storage:
      required: true
      default: s3-backups
      allowed:
        - s3-backups
  # ... the rest of your environment
```

`spec.parameters` holds the policy of the parameters of each `PluginRegistration`, by registration name and then by parameter name. `value` replaces the value that the registration gives. `claimEditable: true` lets a claim change the parameter. `allowed` limits a claim to a list of choices, and a claim cannot pick a name outside the list. Each choice has a `name` that the claim stores, a `label` that the fleet manager shows, and a `value` that the plugin gets. A parameter without a policy keeps the value of its registration, and a claim cannot change it. In the example below, `aws-connectors` is the name of a registration, and `policies` is the name of one of its parameters:

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: Environment
metadata:
  name: production
spec:
  parameters:
    aws-connectors:
      policies:
        claimEditable: true
        allowed:
          - name: sqs
            label: SQS access
            value: arn:aws:iam::aws:policy/AmazonSQSFullAccess
  # ... the rest of your environment
```

The fleet manager shows a parameter that a claim cannot change as "Set by your admin", with a summary in place of a field. The summary of a string, a number, or a boolean is its text. The summary of a list is the count of its items, for example "3 items". The summary of an object is the count of its fields, for example "2 fields". A parameter without a value shows "Not set". The fleet manager shows a choice of `allowed` by its `label`, and never shows its `value`.

`spec.deletionPolicy` is the deletion policy of a claim that sets none itself. `Delete` deletes the resources that the plugins created for the claim when you delete the claim. `Orphan` keeps them. The default is `Delete`. When a claim gets `Orphan` from its own field or from this default, each registration that it selects must list `Orphan` in `spec.deletionPolicies`. Otherwise the claim is refused with `NotAllowed`.

`spec.namespaceCreation` lets the create flow of the fleet manager create a namespace in the environment. `allowed: true` turns it on. `labels` are fixed labels of each new namespace. `requiredLabelKeys` are label keys that the create flow asks a value for. The create flow always sets the label `fleet.camunda.io/environment` on the new namespace:

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: Environment
metadata:
  name: production
spec:
  namespaceCreation:
    allowed: true
    labels:
      owner: platform
    requiredLabelKeys:
      - team
  # ... the rest of your environment
```

`spec.presets` lists the presets that a claim can use. `spec.databaseServerClasses` lists the database server classes. `spec.searchServerClasses` lists the search server classes:

- `presets.camundaCluster` holds the presets that `spec.presetRef` of a cluster claim can name.
- `databaseServerClasses` holds the [DatabaseServerClasses](databaseserverclass.md) of the built-in PostgreSQL, the registrations `database-server` and `management-database-server`.
- `searchServerClasses` holds the [SearchServerClasses](searchserverclass.md) of the built-in search server, the registration `search-server`.

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: Environment
metadata:
  name: production
spec:
  presets:
    camundaCluster:
      - small
      - large
  databaseServerClasses:
    - cloudnative-pg
  searchServerClasses:
    - eck
  parameters:
    database-server:
      class:
        value: cloudnative-pg
      size:
        value:
          resources:
            requests:
              cpu: "1"
              memory: 2Gi
      storageSize:
        value: 20Gi
    search-server:
      class:
        value: eck
        claimEditable: true
      size:
        value:
          resources:
            requests:
              cpu: "1"
              memory: 4Gi
      storageSize:
        value: 50Gi
  # ... the rest of your environment
```

A server of the class `cloudnative-pg` or `eck` needs the parameters `size`, with `resources`, and `storageSize`.

A claim that uses a preset or a class outside its list is refused with `NotAllowed`. A list that is empty or not set allows no preset of its kind, and no class. So an `Environment` that allows `database-server` or `management-database-server` needs `databaseServerClasses`. An `Environment` that allows `search-server` needs `searchServerClasses`.

The class of a built-in PostgreSQL or of the built-in search server is its parameter `class`. In the example above, `database-server` gets `cloudnative-pg`. `search-server` gets `eck`, or the class that the claim sets. The claim sets the value when `spec.parameters` makes the parameter claim-editable. Otherwise the `value` of the parameter policy sets it. The list check applies to the claim value and to the policy value. A `value` outside the list refuses each new claim that selects the option, so keep the `value` in the list. A refused claim shows the value and the list. When the `value` of the policy sets it, the message also names `spec.parameters.<registration>.<parameter>`:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: NotAllowed
      message: 'SearchServerClass "large" is not in spec.searchServerClasses of Environment "production"'
```

If you remove `cloudnative-pg` from `databaseServerClasses` in the example above, a new claim that selects `database-server` shows `DatabaseServerClass "cloudnative-pg" of spec.parameters.database-server.class is not in spec.databaseServerClasses of Environment "production"`. If you remove `eck` from `searchServerClasses`, a new claim that selects `search-server` shows `SearchServerClass "eck" of spec.parameters.search-server.class is not in spec.searchServerClasses of Environment "production"`.

A change of `sections`, `parameters`, or `deletionPolicy` applies to new claims only. An existing claim keeps the policy that it recorded at creation. The releases, the presets, and the classes are different. A new claim, and a change of an existing claim to another release, preset, or class, are checked against the current lists. A release, a preset, or a class that an existing claim already uses stays allowed when you remove it from its list.

## Status

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Healthy` | Every object that the spec names exists. | Nothing. |
| `Ready` | `InvalidReference` | The spec names an object that does not exist. The message names the kind and the name of each one. | Create the object, or remove its name from the spec. |

`status.namespaces` is the number of namespaces with the label of the environment. `status.observedGeneration` is the last generation of the spec that the status describes.

`kubectl get environments` shows `Ready`, the reason, the number of namespaces, and the age. `kubectl get environments -o wide` adds the display name.

## Fields

The [API reference](api-reference.md#environment) lists every field of `Environment`, with its type, whether it is required, its default, and its validation.

## Validation rules

The API server refuses an environment when:

- The name is longer than 63 characters: `metadata.name must be at most 63 characters, because it is used as a label value`.
- `sections` has an empty key: `sections cannot have an empty section name`.
- `parameters` has an empty key: `parameters cannot have an empty registration name`.
- A name in `presets`, in `databaseServerClasses`, in `searchServerClasses`, or in `releases.allowed` is empty.
- `databaseServerClasses` or `searchServerClasses` names one class twice.
- `releases.default` is set and is not in `releases.allowed`: `releases.default must be one of releases.allowed`.
- The `default` of a section policy is set and is not in its `allowed`: `default must be one of allowed`.
- A section policy has `required: true` and an empty `allowed`: `required needs at least one registration in allowed`.
- A parameter policy has `allowed` without `claimEditable: true`: `allowed needs claimEditable: true`.
- `namespaceCreation.labels` or `namespaceCreation.requiredLabelKeys` holds `fleet.camunda.io/environment`: `the environment label is set by the app`.
- A key of `namespaceCreation.labels` or of `namespaceCreation.requiredLabelKeys` is not a valid label key, or a label value is not a valid label value.
- Two choices of a parameter policy have the same `name`.

The API reference gives the bounds of each field, for example the length of `displayName` and the number of entries in `sections`.

## A production-shaped example

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: Environment
metadata:
  name: production
spec:
  displayName: Production
  color: "#2E7D32"
  platformConfigRef: my-platform-config
  presets:
    camundaCluster:
      - small
      - large
  releases:
    allowed:
      - camunda-8-9-0
    default: camunda-8-9-0
  sections:
    backup-storage:
      required: true
      default: s3-backups
      allowed:
        - s3-backups
  parameters:
    aws-connectors:
      policies:
        claimEditable: true
        allowed:
          - name: sqs
            label: SQS access
            value: arn:aws:iam::aws:policy/AmazonSQSFullAccess
  deletionPolicy: Delete
  namespaceCreation:
    allowed: true
    labels:
      owner: platform
    requiredLabelKeys:
      - team
```

## Related

- [CamundaRelease](camundarelease.md): named in `spec.releases`.
- [CamundaClusterPreset](camundaclusterpreset.md): named in `spec.presets`.
- [DatabaseServerClass](databaseserverclass.md): named in `spec.databaseServerClasses`.
- [SearchServerClass](searchserverclass.md): named in `spec.searchServerClasses`.
- [CamundaPlatformConfig](camundaplatformconfig.md): named in `spec.platformConfigRef`.
- [PluginSection](pluginsection.md): named by the keys of `spec.sections`.
- [PluginRegistration](pluginregistration.md): named by the keys of `spec.parameters`, and in the `allowed` and `default` of each section.
- [API reference](api-reference.md#environment): every type and field of `fleet.camunda.io/v1alpha1`.
