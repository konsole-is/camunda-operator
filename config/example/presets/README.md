# Shared presets

One `CamundaClusterPreset`, written once and shared by every inventory here.
A preset holds the shape of an orchestration cluster: the sizing, the
topology, and the resources. A platform team writes it. Each cluster then
names it and sets only what belongs to that one cluster.

A `DatabaseServer` sets its own size and names a `DatabaseServerClass`, which
the operator creates as `cloudnative-pg`. A `SearchServer` sets its own size
and names a `SearchServerClass`, which the operator creates as `eck`. See
[DatabaseServerClass](https://konsole-is.github.io/camunda-operator/dev/crds/databaseserverclass/)
and
[SearchServerClass](https://konsole-is.github.io/camunda-operator/dev/crds/searchserverclass/).

What runs on that shape is in [`config/example/releases`](../releases), which
holds one `CamundaRelease`.

| File | Kind | Name | Inherited through |
| --- | --- | --- | --- |
| `camunda-cluster-preset.yaml` | `CamundaClusterPreset` | `small` | `CamundaCluster.spec.presetRef` |

`CamundaClusterPreset` is cluster scoped and passive. No controller reconciles
it, it creates nothing, and it reports no status. The file carries no number,
because nothing here depends on anything else.

## Apply

```sh
kubectl apply -k config/example/presets
```

Apply this once per Kubernetes cluster. Every inventory that uses a preset
also lists this directory in its `kustomization.yaml`, so
`kubectl apply -k <inventory>` applies it too. Because it comes from this one
directory, a second inventory reuses it instead of writing a second copy.

## What a preset does not hold

- **The instance-bound fields.** `CamundaClusterPreset` rejects the fields
  that belong to one cluster: `platformConfigRef`, `presetRef`, `releaseRef`,
  `externalUrl`, `serviceAccount`, `storage`, `backupStorageRef`,
  `documentStorageRef`, `monitoring`, `suspend`, and `pause`.
- **A version.** `CamundaClusterPreset` rejects `version` and
  `connectors.version`. Every version belongs to a `CamundaRelease`, which
  [`config/example/releases`](../releases) holds.

## Change the fleet

Edit a preset, and every resource that references it reads the new baseline on
its next reconcile. To roll out in steps, create a second preset, for example
`small-v2`, and move resources to it one at a time.

## Related

- [Presets](https://konsole-is.github.io/camunda-operator/dev/guides/presets/)
- [Shared release](../releases): the versions the resources of these inventories run.
- [CamundaClusterPreset](https://konsole-is.github.io/camunda-operator/dev/crds/camundaclusterpreset/)
