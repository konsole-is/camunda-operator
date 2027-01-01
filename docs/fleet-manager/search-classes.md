# Search classes
<!-- Screenshots: make fleet-docs-screenshots, scenarios search-classes -->

A search class says which controller runs a search server, which settings that controller reads, and which sizes a new server can take. The operator ships the class `eck`. A plugin chart can add a class of its own controller. The [SearchServerClass](../crds/searchserverclass.md) reference lists the fields.

A class comes from the chart of its controller, or from your Git repository. The fleet manager shows the classes, but it does not create, change, or delete them. Change a class where it comes from.

## The list

The page **Setup > Search classes** lists each class with its controller, its state, its number of size offers, and its number of servers.

![The list of search classes with an accepted class, a refused class, and a class without a controller.](images/search-classes-list.png)

The state is one of these:

| State | What it means | What to do |
| --- | --- | --- |
| `Accepted` | The controller serves the class. | Nothing. |
| The message of the refusal | The controller refused the class, for example for a size offer whose limit is less than its request. | Correct the class as the message says. |
| `No controller accepted the class` | No controller serves the class. Its servers show no `Ready` condition and do not start. | Install the chart of the controller. |

## The page of a class

Select a class to open its page. It has four sections:

- **Controller**: the controller, whether it accepted the class, and the message of a refusal.
- **Settings**: the object that `spec.parametersRef` names, as [Settings](#settings) describes.
- **Size offers**: the CPU and memory of each offer, as request and limit, or the instance class of a managed search service.
- **Servers**: each `SearchServer` of the class, with its namespace, its `Ready` condition, and its version.

![The page of the class eck with its controller, its settings, and its server.](images/search-class-page.png)

A change to a class and the deletion of a class show on the page as they do for a database class. [The page of a class](database-classes.md#the-page-of-a-class) describes both.

## Settings

The class `eck` names the `ECKSettings` called `default`. For this kind, the **Settings** section shows three facts:

| Fact | What it shows |
| --- | --- |
| StorageClass | The StorageClass of the data volumes. `Not set` means the default StorageClass of the Kubernetes cluster. `None: only volumes without a class` means volumes without a StorageClass. |
| Keystore Secrets | The number of Secrets that ECK loads into the keystore of each node. |
| Volumes on server delete | What happens to the data volumes when a server is deleted: `Delete, the default` or `Retain`. |

Its link **Edit the settings** opens the editor of [Edit the ECK settings](#edit-the-eck-settings).

A class can name settings of another kind. The fleet manager then shows the object as YAML, with the same texts as for a database class. [Settings](database-classes.md#settings) lists these texts and what to do for each.

## Edit the ECK settings

The editor changes an `ECKSettings` that exists. It does not create or delete settings. The operator creates the settings `default` when it starts.

1. Open the page of a class that names `ECKSettings`, such as `eck`.
2. In the **Settings** section, select **Edit the settings**.
3. Change the fields. [ECKSettings](../crds/ecksettings.md) describes each field.
4. Select **Review**, then **Save**.

![The editor of the ECK settings default, with the classes that use them and the first sections of the form.](images/eck-settings-editor.png)

The form has these sections:

| Section | Fields |
| --- | --- |
| **Storage** | The StorageClass of the data volumes, and what happens to the volumes when a server is deleted. |
| **Scheduling** | The tolerations, the node affinity, the pod affinity, the pod anti-affinity, and the topology spread constraints of the Elasticsearch nodes. |
| **Pods** | The labels and the annotations of the Elasticsearch pods. |
| **Monitoring** | The ServiceMonitor, its labels and annotations, and the image of the exporter. |
| **Environment** | `extraEnv` and `extraEnvFrom`, as YAML. |
| **Keystore** | The keystore Secrets. Each row is the name of a Secret and its entries. An entry gives a key of the Secret and the keystore entry that it becomes. One key can have more than one entry. |

The editor does not change `monitoring.exporter.resources`. Change it with kubectl or in Git.

The **Classes** section lists each class that uses the settings, with its state, and the number of servers of these classes. A change in **Scheduling**, **Pods**, **Environment**, or **Keystore** restarts the Elasticsearch nodes of each of these servers. ECK restarts one node at a time. A change in **Monitoring**, or in what happens to the volumes when a server is deleted, restarts no node. A new StorageClass reaches only a server that does not run yet. A running server keeps its StorageClass, as [Storage](../crds/ecksettings.md#storage) describes.

The editor shows an error next to a value that the operator refuses. Until you correct it, you cannot select **Review**:

| Field | The editor refuses |
| --- | --- |
| StorageClass | The mode **A StorageClass by name** with no name. |
| Keystore Secrets | A row without the name of a Secret. |
| Keystore Secrets | An entry without a key or without a keystore entry. |

If another person saved the settings after you opened the page, the save stops with `The ECKSettings default changed since you opened it.` Reload the page and make your change again.
