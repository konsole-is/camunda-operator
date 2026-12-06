# Database classes
<!-- Screenshots: make fleet-docs-screenshots, scenarios database-classes -->

A database class says which controller runs a PostgreSQL server, which settings that controller reads, and which sizes a new server can take. The operator ships the class `cloudnative-pg`. A plugin chart can add a class of its own controller. The [DatabaseServerClass](../crds/databaseserverclass.md) reference lists the fields.

A class comes from the chart of its controller, or from your Git repository. The fleet manager shows the classes, but it does not create, change, or delete them. Change a class where it comes from.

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

After a change to a class, a note shows until the controller checks the change. When you delete a class with kubectl or in Git, the class stays until no server uses it. Until then, its page says that it is being deleted. A class that no controller ever served goes at once, because only its controller keeps it. A class whose controller you removed stays in deletion: install the controller again, and it finishes the deletion.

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

The class `cloudnative-pg` names the `CloudNativePGSettings` called `default`. For this kind, the **Settings** section shows the image repository, the base backup schedule, and the number of PostgreSQL parameters. Its link **Edit the settings** opens the editor of [Edit the CloudNativePG settings](#edit-the-cloudnativepg-settings).

For a settings object of another kind, the fleet manager reads the object when the page opens, and **Show YAML** shows it. To see a change to the object, reload the page. When the fleet manager cannot read the object, the **Settings** section says why:

| Text | What to do |
| --- | --- |
| `The kind ManagedPostgresSettings of example.com is not installed.` | Install the chart of the controller. |
| `The ManagedPostgresSettings production does not exist.` | Create the object, or correct `spec.parametersRef` of the class. |
| `The fleet manager has no right to read ManagedPostgresSettings.` | Ask the author of the plugin chart to add the ClusterRole of [Let the fleet manager read your settings](../guides/writing-a-class-controller.md#let-the-fleet-manager-read-your-settings). |
| `The reference names a namespaced kind.` | Correct `spec.parametersRef` of the class. The settings of a class are cluster-scoped. |
| `The fleet manager does not read a Secret or a kind of the Kubernetes core API group (apiVersion: v1).` | Correct `spec.parametersRef` of the class. |
| `Could not read the ManagedPostgresSettings production: <message>` | Read the message. Then reload the page to read the object again. |
| `The page did not read this object when it opened. Reload the page to read it.` | Reload the page. |

## Edit the CloudNativePG settings

The editor changes a `CloudNativePGSettings` that exists. It does not create or delete settings. The operator creates the settings `default` when it starts.

1. Open the page of a class that names `CloudNativePGSettings`, such as `cloudnative-pg`.
2. In the **Settings** section, select **Edit the settings**.
3. Change the fields. [CloudNativePGSettings](../crds/cloudnativepgsettings.md) describes each field.
4. Select **Review**, then **Save**.

![The editor of the CloudNativePG settings default, with the classes that use them and the first sections of the form.](images/cloudnativepg-settings-editor.png)

The **Classes** section lists each class that uses the settings, with its state. A change reaches each server of these classes. A change of some PostgreSQL parameters, such as `shared_buffers`, restarts the PostgreSQL instances of these servers. The section gives the number of these servers.

The editor shows an error next to a value that the operator refuses. Until you correct it, you cannot select **Review**:

| Field | The editor refuses |
| --- | --- |
| Base backup schedule | A schedule with five fields. CloudNativePG reads the first field as seconds, so add the seconds first, as in `0 0 2 * * *`. |
| PostgreSQL parameters | A name that the operator or CloudNativePG sets, such as `wal_level` or `port`, and a name that starts with `cnpg.`. |
| PostgreSQL parameters | A name with capital letters or a space, a value with a line break or a backslash, and the same name twice. |
| PostgreSQL parameters | More than 64 parameters. |

The operator checks the ranges of the schedule after the save. For a range such as `FRI-MON`, each class in the **Classes** section shows `Accepted: False` with the reason `InvalidParameters`, and the message names the range. Write each range from its first value to its last, such as `MON-FRI`, and save again.

The operator set the image repository and the schedule of the settings `default` when it created them. In direct mode, your first change of one of these fields shows the box **Fields that another tool set** in the review. Tick **Take over these fields** to save. In Git mode, the review offers no take-over. [Fields that another tool set](settings.md#fields-that-another-tool-set) says what the take-over means.

If another person saved the settings after you opened the page, the save stops with `The CloudNativePGSettings default changed since you opened it.` Reload the page and make your change again.
