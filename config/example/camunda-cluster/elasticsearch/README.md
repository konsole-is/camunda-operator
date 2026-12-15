# Camunda cluster on Elasticsearch

A complete orchestration cluster that keeps its secondary storage in
Elasticsearch. The cluster is `my-cluster` in the namespace `my-cluster-ns`.

The manifests use the names of
[Getting started](https://konsole-is.github.io/camunda-operator/dev/getting-started/).
The sizes suit one small test cluster, such as kind.

This inventory sets every field inline and names neither a preset nor a
release. It is the one example of the explicit shape. The other two with a
`CamundaCluster` inherit its sizing from
[`config/example/presets`](../../presets) and take its version from
[`config/example/releases`](../../releases). Compare its `CamundaCluster` with
the one in [`camunda-cluster/rdbms`](../rdbms) to see the difference.

## Before you start

- Install the ECK operator and the Camunda operator. See
  [Installation](https://konsole-is.github.io/camunda-operator/dev/installation/).
  The Camunda operator creates the `SearchServerClass` `eck` when it starts,
  and the search server names that class.
- Give the cluster about 4 GB of free memory.
- Give the cluster a default StorageClass that can bind two volumes of
  16Gi each, 32Gi in total.
- On kind, raise the map count that Elasticsearch needs:
  `sudo sysctl -w vm.max_map_count=262144`.

## Apply

One command applies the whole inventory:

```sh
kubectl apply -k config/example/camunda-cluster/elasticsearch
```

To see each resource become ready, apply the files in their number order:

1. `01-namespace.yaml` creates the namespace `my-cluster-ns`.
2. `02-search-server.yaml` creates the `SearchServer` `my-cluster-es` of the
   class `eck`. Wait for it:

    ```sh
    kubectl wait searchserver/my-cluster-es -n my-cluster-ns \
      --for=condition=Ready --timeout=15m
    ```

3. `03-platform-config.yaml` creates the cluster-scoped
   `CamundaPlatformConfig` `my-platform-config`.
4. `04-camunda-cluster.yaml` creates the `CamundaCluster` `my-cluster`.
   Wait for it:

    ```sh
    kubectl wait camundacluster/my-cluster -n my-cluster-ns \
      --for=condition=Ready --timeout=15m
    ```

## What you get

- `my-cluster-es` publishes the `SearchConfig` `my-storage-config`.
  The inventory holds no such file, because the operator writes it.
- The contract names one node, so the cluster creates its indices with no
  replica. `my-cluster-es` stays `Ready` while the cluster writes to it.
- `my-cluster-gateway` is the Service of the cluster, on port 8080.
- `my-cluster-camunda-admin` is the Secret with the first administrator. Read
  the keys `username` and `password` from it to log in.

## Remove

Delete in the reverse order, so that the cluster stops before its storage:

```sh
kubectl delete camundacluster/my-cluster -n my-cluster-ns
kubectl delete searchserver/my-cluster-es -n my-cluster-ns
kubectl delete camundaplatformconfig/my-platform-config
kubectl delete namespace my-cluster-ns
```

## Related

- [Getting started](https://konsole-is.github.io/camunda-operator/dev/getting-started/)
- [Secondary storage](https://konsole-is.github.io/camunda-operator/dev/guides/secondary-storage/#elasticsearch)
- [CamundaCluster](https://konsole-is.github.io/camunda-operator/dev/crds/camundacluster/)
- [SearchServer](https://konsole-is.github.io/camunda-operator/dev/crds/searchserver/)
