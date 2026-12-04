# Database classes
<!-- Screenshots: make fleet-docs-screenshots, scenarios database-classes -->

A database class says which controller runs a PostgreSQL server, which settings that controller reads, and which sizes a new server can take. The operator ships the class `cloudnative-pg`. A plugin chart can add a class of its own controller. The [DatabaseServerClass](../crds/databaseserverclass.md) reference lists the fields.

A class comes from the chart of its controller, or from your Git repository. The fleet manager shows the classes, but it does not create, change, or delete them. Change a class where it comes from. The one exception is the `CloudNativePGSettings` of the class `cloudnative-pg`, which the fleet manager can edit.

## The list

The page **Setup > Database classes** lists each class with its controller, its state, its number of size offers, and its number of servers.

![The list of database classes with an accepted class, a refused class, and a class without a controller.](images/database-classes-list.png)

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
- **Size offers**: the CPU and memory of each offer, as request and limit, or the instance class of a managed database, such as `db.t4g.medium`.
- **Servers**: each `DatabaseServer` of the class, with its namespace, its `Ready` condition, and its PostgreSQL version.

![The page of the class cloudnative-pg with its controller, its settings, its size offers, and its server.](images/database-class-page.png)

A refused class does not stop its servers. With the reason `InvalidParameters`, each server of the class shows `Ready: False` with the reason `ClassNotAccepted`. The [DatabaseServerClass](../crds/databaseserverclass.md) reference lists the reasons.

After a change to a class, a note shows until the controller checks the change. When you delete a class with kubectl or in Git, the class stays until no server uses it. Until then, its page says that it is being deleted.

## Settings

The settings of a class are a cluster-scoped object that `spec.parametersRef` of the class names:

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServerClass
metadata:
  name: managed-postgres
spec:
  controller: example.com/managed-postgres
  parametersRef:
    group: example.com
    kind: ManagedPostgresSettings
    name: production
  # ... the rest of your class
```

The class `cloudnative-pg` names the `CloudNativePGSettings` called `default`. For this kind, the **Settings** section shows the image repository and the base backup schedule. **Edit the settings** in the section opens the editor of the object.

The fleet manager does not edit a settings object of another kind. It reads the object when the page opens, and **Show YAML** shows it. To see a change to the object, reload the page. When the fleet manager cannot read the object, the **Settings** section says why:

| Text | What to do |
| --- | --- |
| `The kind ManagedPostgresSettings of example.com is not installed.` | Install the chart of the controller. |
| `The ManagedPostgresSettings production does not exist.` | Create the object, or correct `spec.parametersRef` of the class. |
| `The fleet manager has no right to read ManagedPostgresSettings.` | Ask the author of the plugin chart to add the ClusterRole of [Let the fleet manager read your settings](../guides/writing-a-class-controller.md#let-the-fleet-manager-read-your-settings). |
| `The reference names a namespaced kind.` | Correct `spec.parametersRef` of the class. The settings of a class are cluster-scoped. |

The fleet manager never reads a Secret, or another kind of the Kubernetes core API such as a ConfigMap, as settings.
