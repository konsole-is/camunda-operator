import { describe, expect, it } from "vitest";
import type { CamundaCluster } from "@/generated/crds/camundacluster";
import type { CamundaClusterClaim } from "@/generated/crds/camundaclusterclaim";
import type { CamundaManagementCluster } from "@/generated/crds/camundamanagementcluster";
import type { CamundaManagementClusterClaim } from "@/generated/crds/camundamanagementclusterclaim";
import type { CamundaOptimize } from "@/generated/crds/camundaoptimize";
import type { Database } from "@/generated/crds/database";
import type { DatabaseBackup } from "@/generated/crds/databasebackup";
import type { DatabaseConfig } from "@/generated/crds/databaseconfig";
import type { DatabaseRestore } from "@/generated/crds/databaserestore";
import type { DatabaseServer } from "@/generated/crds/databaseserver";
import type { ElasticsearchCluster } from "@/generated/crds/elasticsearchcluster";
import type { ElasticsearchClusterPreset } from "@/generated/crds/elasticsearchclusterpreset";
import type { Environment } from "@/generated/crds/environment";
import type { LogicalBackupElasticsearch } from "@/generated/crds/logicalbackupelasticsearch";
import type { LogicalBackupRDBMS } from "@/generated/crds/logicalbackuprdbms";
import type { ObjectStorageConfig } from "@/generated/crds/objectstorageconfig";
import type { PluginRequest } from "@/generated/crds/pluginrequest";
import type { PluginSection } from "@/generated/crds/pluginsection";
import type { PointInTimeRestore } from "@/generated/crds/pointintimerestore";
import type { SearchConfig } from "@/generated/crds/searchconfig";
import type { SearchServer } from "@/generated/crds/searchserver";
import {
  ENVIRONMENT_LABEL,
  MANAGEMENT_CLUSTER_LABEL,
  MANAGEMENT_CLUSTER_NAMESPACE_LABEL,
  REGISTRATION_LABEL,
  REQUEST_LABEL,
  REQUEST_NAMESPACE_LABEL,
} from "@/lib/labels";
import { ownerName } from "@/lib/labels/owner-name";
import {
  type ContractRef,
  type ContractUserSources,
  type ContractWriter,
  contractKey,
  contractUsage,
  waitingDeleteText,
  waitingRequests,
  contractWriter,
  unreadUserKinds,
  writerEditable,
  writerLabel,
} from "./contracts";

function labelled(labels: Record<string, string>, namespace?: string) {
  return { metadata: { ...(namespace && { namespace }), labels } };
}

function owned(owner: { kind: string; name: string; controller?: boolean }) {
  return { metadata: { namespace: "team-a", ownerReferences: [owner] } };
}

function request(namespace: string, name: string) {
  return { metadata: { namespace, name } };
}

describe("contractWriter", () => {
  it("names the registration of a contract with the plugin labels and a live request", () => {
    expect(
      contractWriter(
        labelled(
          { [REGISTRATION_LABEL]: "aws-s3", [REQUEST_LABEL]: "orders-backup" },
          "team-a",
        ),
        [request("team-a", "orders-backup")],
      ),
    ).toEqual({ by: "registration", registration: "aws-s3" });
  });

  it("shows Kept from when the request that the label names is gone", () => {
    expect(
      contractWriter(
        labelled(
          { [REGISTRATION_LABEL]: "aws-s3", [REQUEST_LABEL]: "orders-backup" },
          "team-a",
        ),
        [request("team-b", "orders-backup")],
      ),
    ).toEqual({ by: "kept", registration: "aws-s3" });
  });

  it("looks for the request of a cluster-scoped contract in the namespace of its label", () => {
    const contract = labelled({
      [REGISTRATION_LABEL]: "r",
      [REQUEST_LABEL]: "q",
      [REQUEST_NAMESPACE_LABEL]: "team-b",
    });
    expect(contractWriter(contract, [request("team-b", "q")]).by).toBe(
      "registration",
    );
    expect(contractWriter(contract, [request("team-a", "q")]).by).toBe("kept");
  });

  it("keeps the registration while the request list is not known", () => {
    expect(
      contractWriter(
        labelled(
          { [REGISTRATION_LABEL]: "aws-s3", [REQUEST_LABEL]: "gone" },
          "team-a",
        ),
        undefined,
      ),
    ).toEqual({ by: "registration", registration: "aws-s3" });
  });

  it("keeps the registration of a contract without a request label", () => {
    expect(
      contractWriter(
        labelled({ [REGISTRATION_LABEL]: "aws-s3" }, "team-a"),
        [],
      ),
    ).toEqual({ by: "registration", registration: "aws-s3" });
  });

  it("names the plane of a contract with the management labels", () => {
    expect(
      contractWriter(
        labelled({
          [MANAGEMENT_CLUSTER_LABEL]: "plane-a",
          [MANAGEMENT_CLUSTER_NAMESPACE_LABEL]: "platform",
        }),
        [],
      ),
    ).toEqual({ by: "plane", namespace: "platform", name: "plane-a" });
  });

  it("takes the namespace of a namespaced contract when the plane namespace label is missing", () => {
    expect(
      contractWriter(
        labelled({ [MANAGEMENT_CLUSTER_LABEL]: "plane-a" }, "platform"),
        [],
      ),
    ).toEqual({ by: "plane", namespace: "platform", name: "plane-a" });
  });

  it("names a plane with a long name by its own name when the plane is known", () => {
    const name = `plane-${"a".repeat(70)}`;
    expect(
      contractWriter(
        labelled({
          [MANAGEMENT_CLUSTER_LABEL]: ownerName(name),
          [MANAGEMENT_CLUSTER_NAMESPACE_LABEL]: "platform",
        }),
        [],
        [
          { metadata: { namespace: "other", name } },
          { metadata: { namespace: "platform", name } },
        ],
      ),
    ).toEqual({ by: "plane", namespace: "platform", name });
  });

  it("shows the label value of a plane that is not known", () => {
    const name = `plane-${"a".repeat(70)}`;
    expect(
      contractWriter(
        labelled({
          [MANAGEMENT_CLUSTER_LABEL]: ownerName(name),
          [MANAGEMENT_CLUSTER_NAMESPACE_LABEL]: "platform",
        }),
        [],
        [{ metadata: { namespace: "other", name } }],
      ),
    ).toEqual({ by: "plane", namespace: "platform", name: ownerName(name) });
  });

  it("names the controller owner of a contract", () => {
    expect(
      contractWriter(
        owned({
          kind: "ElasticsearchCluster",
          name: "orders-es",
          controller: true,
        }),
        [],
      ),
    ).toEqual({ by: "owner", kind: "ElasticsearchCluster", name: "orders-es" });
  });

  it("ignores an owner reference that is not the controller", () => {
    expect(contractWriter(owned({ kind: "ConfigMap", name: "x" }), [])).toEqual(
      { by: "hand" },
    );
  });

  it("says Created by hand without labels and owner", () => {
    expect(contractWriter({ metadata: { namespace: "team-a" } }, [])).toEqual({
      by: "hand",
    });
  });

  it("ignores empty writer labels", () => {
    expect(
      contractWriter(
        labelled(
          { [REGISTRATION_LABEL]: "", [MANAGEMENT_CLUSTER_LABEL]: "" },
          "team-a",
        ),
        [],
      ),
    ).toEqual({ by: "hand" });
  });

  it("puts the plugin labels before an owner reference", () => {
    expect(
      contractWriter(
        {
          metadata: {
            namespace: "team-a",
            labels: {
              [REGISTRATION_LABEL]: "elasticsearch",
              [REQUEST_LABEL]: "orders-es",
            },
            ownerReferences: [
              { kind: "PluginRequest", name: "orders-es", controller: true },
            ],
          },
        },
        [request("team-a", "orders-es")],
      ).by,
    ).toBe("registration");
  });

  it("puts the management labels before an owner reference", () => {
    expect(
      contractWriter(
        {
          metadata: {
            namespace: "platform",
            labels: { [MANAGEMENT_CLUSTER_LABEL]: "plane-a" },
            ownerReferences: [
              {
                kind: "CamundaManagementCluster",
                name: "plane-a",
                controller: true,
              },
            ],
          },
        },
        [],
      ).by,
    ).toBe("plane");
  });

  it("puts the plugin labels before the management labels", () => {
    expect(
      contractWriter(
        labelled(
          { [REGISTRATION_LABEL]: "r", [MANAGEMENT_CLUSTER_LABEL]: "plane-a" },
          "platform",
        ),
        [],
      ).by,
    ).toBe("registration");
  });
});

describe("writerLabel", () => {
  it.each<[ContractWriter, string]>([
    [{ by: "registration", registration: "aws-s3" }, "Registration aws-s3"],
    [{ by: "kept", registration: "aws-s3" }, "Kept from aws-s3"],
    [
      { by: "plane", namespace: "platform", name: "plane-a" },
      "Management plane platform/plane-a",
    ],
    [
      { by: "owner", kind: "ElasticsearchCluster", name: "orders-es" },
      "ElasticsearchCluster orders-es",
    ],
    [{ by: "hand" }, "Created by hand"],
  ])("names %j as %j", (writer, label) => {
    expect(writerLabel(writer)).toBe(label);
  });
});

describe("writerEditable", () => {
  it.each<[ContractWriter, boolean]>([
    [{ by: "hand" }, true],
    [{ by: "kept", registration: "aws-s3" }, true],
    [{ by: "registration", registration: "aws-s3" }, false],
    [{ by: "plane", namespace: "platform", name: "plane-a" }, false],
    [{ by: "owner", kind: "ElasticsearchCluster", name: "orders-es" }, false],
  ])("is %j for %j", (writer, editable) => {
    expect(writerEditable(writer)).toBe(editable);
  });
});

// object builds a user of kind in namespace. The cast stands in for the
// required spec fields that a test of the references does not read.
function object<T>(
  kind: string,
  namespace: string,
  name: string,
  spec: object,
  status?: object,
): T {
  return {
    kind,
    metadata: { namespace, name },
    spec,
    ...(status && { status }),
  } as T;
}

function sourcesWith(
  partial: Partial<ContractUserSources>,
): ContractUserSources {
  return {
    namespaces: [],
    environments: [],
    clusters: [],
    clusterClaims: [],
    elasticsearchClusters: [],
    elasticsearchPresets: [],
    searchServers: [],
    databaseServers: [],
    databases: [],
    databaseConfigs: [],
    searchConfigs: [],
    objectStorageConfigs: [],
    optimizes: [],
    planes: [],
    elasticsearchBackups: [],
    rdbmsBackups: [],
    databaseBackups: [],
    databaseRestores: [],
    pointInTimeRestores: [],
    planeClaims: [],
    registrations: [],
    sections: [],
    requests: [],
    ...partial,
  };
}

function usersOf(sources: ContractUserSources, ref: ContractRef) {
  return contractUsage(sources).get(contractKey(ref)) ?? [];
}

const objectStorage = (namespace: string, name: string): ContractRef => ({
  kind: "ObjectStorageConfig",
  namespace,
  name,
});

describe("contractKey", () => {
  it("keeps a namespaced and a cluster-scoped contract of one name apart", () => {
    expect(contractKey(objectStorage("team-a", "b"))).toBe(
      "ObjectStorageConfig/team-a/b",
    );
    expect(contractKey({ kind: "ManagementAuthConfig", name: "b" })).toBe(
      "ManagementAuthConfig//b",
    );
  });
});

describe("contractUsage", () => {
  it("lists a cluster under each contract it names, by field", () => {
    const sources = sourcesWith({
      clusters: [
        object<CamundaCluster>("CamundaCluster", "team-a", "orders", {
          storage: { search: "es" },
          backupStorageRef: "b",
          documentStorageRef: "b",
        }),
        object<CamundaCluster>("CamundaCluster", "team-a", "billing", {
          storage: { database: "billing-db" },
        }),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "b"))).toEqual([
      {
        kind: "CamundaCluster",
        namespace: "team-a",
        name: "orders",
        fields: ["spec.backupStorageRef", "spec.documentStorageRef"],
      },
    ]);
    expect(
      usersOf(sources, {
        kind: "SearchConfig",
        namespace: "team-a",
        name: "es",
      }),
    ).toEqual([
      {
        kind: "CamundaCluster",
        namespace: "team-a",
        name: "orders",
        fields: ["spec.storage.search"],
      },
    ]);
    expect(
      usersOf(sources, {
        kind: "DatabaseConfig",
        namespace: "team-a",
        name: "billing-db",
      }),
    ).toEqual([
      {
        kind: "CamundaCluster",
        namespace: "team-a",
        name: "billing",
        fields: ["spec.storage.database"],
      },
    ]);
  });

  it("resolves a namespaced reference in the namespace of the user", () => {
    const sources = sourcesWith({
      clusters: [
        object<CamundaCluster>("CamundaCluster", "team-a", "orders", {
          backupStorageRef: "backups",
        }),
      ],
    });
    expect(usersOf(sources, objectStorage("team-b", "backups"))).toEqual([]);
    expect(usersOf(sources, objectStorage("team-a", "backups"))).toHaveLength(
      1,
    );
  });

  it("lists users of a Management Identity contract from every namespace", () => {
    const sources = sourcesWith({
      optimizes: [
        object<CamundaOptimize>("CamundaOptimize", "team-a", "optimize", {
          managementAuthRef: "plane-a-optimize",
        }),
      ],
      clusterClaims: [
        object<CamundaClusterClaim>("CamundaClusterClaim", "team-b", "orders", {
          attachments: {
            optimize: { managementAuthConfigRef: "plane-a-optimize" },
          },
        }),
      ],
    });
    expect(
      usersOf(sources, {
        kind: "ManagementAuthConfig",
        name: "plane-a-optimize",
      }),
    ).toEqual([
      {
        kind: "CamundaClusterClaim",
        namespace: "team-b",
        name: "orders",
        fields: ["spec.attachments.optimize.managementAuthConfigRef"],
      },
      {
        kind: "CamundaOptimize",
        namespace: "team-a",
        name: "optimize",
        fields: ["spec.managementAuthRef"],
      },
    ]);
  });

  it("takes the snapshot reference that a preset sets", () => {
    const sources = sourcesWith({
      elasticsearchPresets: [
        {
          kind: "ElasticsearchClusterPreset",
          metadata: { name: "es-small" },
          spec: { cluster: { snapshotStorageRef: "snapshots" } },
        } as ElasticsearchClusterPreset,
      ],
      elasticsearchClusters: [
        object<ElasticsearchCluster>(
          "ElasticsearchCluster",
          "team-a",
          "orders-es",
          {
            presetRef: "es-small",
          },
        ),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "snapshots"))).toEqual([
      {
        kind: "ElasticsearchCluster",
        namespace: "team-a",
        name: "orders-es",
        fields: ["spec.snapshotStorageRef"],
        preset: "es-small",
      },
    ]);
  });

  it("counts the bucket of spec.backupStorage of a database server", () => {
    const sources = sourcesWith({
      databaseServers: [
        object<DatabaseServer>("DatabaseServer", "team-a", "pg", {
          backupStorage: { objectStorageRef: "wal" },
        }),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "wal"))).toEqual([
      {
        kind: "DatabaseServer",
        namespace: "team-a",
        name: "pg",
        fields: ["spec.backupStorage.objectStorageRef"],
      },
    ]);
  });

  it("a SearchServer uses the ObjectStorageConfig of spec.backupStorage.objectStorageRef", () => {
    const sources = sourcesWith({
      searchServers: [
        object<SearchServer>("SearchServer", "team-a", "orders-search", {
          class: "eck",
          backupStorage: { objectStorageRef: "snapshots" },
        }),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "snapshots"))).toEqual([
      {
        kind: "SearchServer",
        namespace: "team-a",
        name: "orders-search",
        fields: ["spec.backupStorage.objectStorageRef"],
      },
    ]);
  });

  it("counts no bucket for a SearchServer without spec.backupStorage", () => {
    const sources = sourcesWith({
      searchServers: [
        object<SearchServer>("SearchServer", "team-a", "orders-search", {
          class: "eck",
        }),
      ],
    });
    expect(contractUsage(sources).size).toBe(0);
  });

  it("names no preset when the user sets the reference itself", () => {
    const sources = sourcesWith({
      elasticsearchPresets: [
        {
          kind: "ElasticsearchClusterPreset",
          metadata: { name: "es-small" },
          spec: { cluster: { snapshotStorageRef: "snapshots" } },
        } as ElasticsearchClusterPreset,
      ],
      elasticsearchClusters: [
        object<ElasticsearchCluster>(
          "ElasticsearchCluster",
          "team-a",
          "orders-es",
          {
            presetRef: "es-small",
            snapshotStorageRef: "own",
          },
        ),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "snapshots"))).toEqual([]);
    expect(usersOf(sources, objectStorage("team-a", "own"))[0].preset).toBe(
      undefined,
    );
  });

  it("merges a missing preset as no preset", () => {
    const sources = sourcesWith({
      elasticsearchClusters: [
        object<ElasticsearchCluster>(
          "ElasticsearchCluster",
          "team-a",
          "orders-es",
          {
            presetRef: "gone",
            snapshotStorageRef: "own",
          },
        ),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "own"))).toEqual([
      {
        kind: "ElasticsearchCluster",
        namespace: "team-a",
        name: "orders-es",
        fields: ["spec.snapshotStorageRef"],
      },
    ]);
  });

  it("counts each bucket in status.objectStorageRefs as in use by the server", () => {
    const sources = sourcesWith({
      databaseServers: [
        object<DatabaseServer>(
          "DatabaseServer",
          "team-a",
          "pg",
          {},
          { objectStorageRefs: ["moved", "old"] },
        ),
      ],
    });
    for (const bucket of ["moved", "old"])
      expect(usersOf(sources, objectStorage("team-a", bucket))).toEqual([
        {
          kind: "DatabaseServer",
          namespace: "team-a",
          name: "pg",
          fields: ["status.objectStorageRefs"],
        },
      ]);
  });

  it("reads no key of status.provider", () => {
    const sources = sourcesWith({
      databaseServers: [
        object<DatabaseServer>(
          "DatabaseServer",
          "team-a",
          "pg",
          {},
          {
            provider: {
              archive: { history: [{ objectStorageRef: "old" }] },
            },
          },
        ),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "old"))).toEqual([]);
  });

  it("counts the bucket of each backup", () => {
    const sources = sourcesWith({
      elasticsearchBackups: [
        object<LogicalBackupElasticsearch>(
          "LogicalBackupElasticsearch",
          "team-a",
          "es-backup",
          {},
          { storage: { bucketRef: "b", bucketLocation: "l", endpoint: "e" } },
        ),
      ],
      rdbmsBackups: [
        object<LogicalBackupRDBMS>(
          "LogicalBackupRDBMS",
          "team-a",
          "db-backup",
          {},
          {
            bucketRef: "b",
          },
        ),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "b"))).toEqual([
      {
        kind: "LogicalBackupElasticsearch",
        namespace: "team-a",
        name: "es-backup",
        fields: ["status.storage.bucketRef"],
      },
      {
        kind: "LogicalBackupRDBMS",
        namespace: "team-a",
        name: "db-backup",
        fields: ["status.bucketRef"],
      },
    ]);
  });

  it("a DatabaseBackup uses its bucket and its DatabaseConfig", () => {
    const sources = sourcesWith({
      databaseBackups: [
        object<DatabaseBackup>(
          "DatabaseBackup",
          "team-a",
          "keycloak-backup",
          { databaseConfigRef: "keycloak", storageRef: "b" },
          { phase: "Completed" },
        ),
      ],
    });
    const user = {
      kind: "DatabaseBackup",
      namespace: "team-a",
      name: "keycloak-backup",
    };
    expect(usersOf(sources, objectStorage("team-a", "b"))).toEqual([
      { ...user, fields: ["spec.storageRef"] },
    ]);
    expect(
      usersOf(sources, {
        kind: "DatabaseConfig",
        namespace: "team-a",
        name: "keycloak",
      }),
    ).toEqual([{ ...user, fields: ["spec.databaseConfigRef"] }]);
  });

  it("a running DatabaseRestore uses its DatabaseConfig and a finished one does not", () => {
    const restore = (name: string, phase: string) =>
      object<DatabaseRestore>(
        "DatabaseRestore",
        "team-a",
        name,
        {
          databaseConfigRef: "keycloak",
          source: { object: { storageRef: "b", key: "k" } },
        },
        { phase, bucketRef: "b" },
      );
    const sources = sourcesWith({
      databaseRestores: [
        restore("running", "Restoring"),
        restore("completed", "Completed"),
        restore("failed", "Failed"),
      ],
    });
    expect(
      usersOf(sources, {
        kind: "DatabaseConfig",
        namespace: "team-a",
        name: "keycloak",
      }),
    ).toEqual([
      {
        kind: "DatabaseRestore",
        namespace: "team-a",
        name: "running",
        fields: ["spec.databaseConfigRef"],
      },
    ]);
    expect(usersOf(sources, objectStorage("team-a", "b"))).toEqual([
      {
        kind: "DatabaseRestore",
        namespace: "team-a",
        name: "running",
        fields: ["spec.source.object.storageRef", "status.bucketRef"],
      },
    ]);
  });

  it("counts the contract of a rollback that the server has not answered", () => {
    const server = (name: string, completedAt?: string) =>
      object<DatabaseServer>(
        "DatabaseServer",
        "team-a",
        name,
        {},
        {
          recovery: {
            requestID: "r1",
            contract: "postgres",
            requestedBy: "team-a/restore",
            targetTime: "2026-11-15T10:00:00Z",
            ...(completedAt && { completedAt }),
          },
        },
      );
    const sources = sourcesWith({
      databaseServers: [
        server("running"),
        server("answered", "2026-11-15T11:00:00Z"),
      ],
    });
    expect(
      usersOf(sources, {
        kind: "DatabaseServerConfig",
        namespace: "team-a",
        name: "postgres",
      }),
    ).toEqual([
      {
        kind: "DatabaseServer",
        namespace: "team-a",
        name: "running",
        fields: ["status.recovery.contract"],
      },
    ]);
  });

  it("counts the storage contract that an Elasticsearch backup pinned", () => {
    const sources = sourcesWith({
      elasticsearchBackups: [
        object<LogicalBackupElasticsearch>(
          "LogicalBackupElasticsearch",
          "team-a",
          "es-backup",
          {},
          {
            storage: {
              searchConfig: "old-es",
              bucketRef: "b",
              bucketLocation: "l",
              endpoint: "e",
            },
          },
        ),
      ],
    });
    expect(
      usersOf(sources, {
        kind: "SearchConfig",
        namespace: "team-a",
        name: "old-es",
      }),
    ).toEqual([
      {
        kind: "LogicalBackupElasticsearch",
        namespace: "team-a",
        name: "es-backup",
        fields: ["status.storage.searchConfig"],
      },
    ]);
  });

  it("counts only the database server that a running point-in-time restore pinned", () => {
    const restore = (
      name: string,
      phase: NonNullable<PointInTimeRestore["status"]>["phase"],
    ) =>
      object<PointInTimeRestore>(
        "PointInTimeRestore",
        "team-a",
        name,
        {},
        {
          phase,
          storage: {
            databaseConfig: "orders-db",
            databaseServerConfig: "postgres",
            databaseName: "orders",
            endpoint: "e",
          },
        },
      );
    const sources = sourcesWith({
      pointInTimeRestores: [
        restore("running", "RestoringDatabase"),
        restore("completed", "Completed"),
        restore("failed", "Failed"),
      ],
    });
    const fieldsOf = (ref: ContractRef) =>
      usersOf(sources, ref).map((u) => [u.kind, u.name, u.fields]);
    expect(
      fieldsOf({
        kind: "DatabaseServerConfig",
        namespace: "team-a",
        name: "postgres",
      }),
    ).toEqual([
      [
        "PointInTimeRestore",
        "running",
        ["status.storage.databaseServerConfig"],
      ],
    ]);
    expect(
      fieldsOf({
        kind: "DatabaseConfig",
        namespace: "team-a",
        name: "orders-db",
      }),
    ).toEqual([]);
  });

  it("counts the document storage that a claim sets before its cluster exists", () => {
    const sources = sourcesWith({
      clusterClaims: [
        object<CamundaClusterClaim>("CamundaClusterClaim", "team-a", "orders", {
          cluster: { documentStorageRef: "docs" },
        }),
      ],
    });
    expect(usersOf(sources, objectStorage("team-a", "docs"))).toEqual([
      {
        kind: "CamundaClusterClaim",
        namespace: "team-a",
        name: "orders",
        fields: ["spec.cluster.documentStorageRef"],
      },
    ]);
  });

  describe("a claim that selects a contract through a registration", () => {
    const claim = (
      namespace: string,
      registration: string,
      parameters?: object,
      resolved?: object,
    ) =>
      object<CamundaClusterClaim>(
        "CamundaClusterClaim",
        namespace,
        "orders",
        {
          plugins: [
            {
              section: "backup-storage",
              registration,
              ...(parameters && { parameters }),
            },
          ],
        },
        resolved && { resolvedPolicy: { parameters: resolved } },
      );

    it("counts a cluster claim whose selection names the contract", () => {
      const sources = sourcesWith({
        clusterClaims: [
          claim("team-a", "existing-object-storage", { name: "backups" }),
        ],
      });
      expect(usersOf(sources, objectStorage("team-a", "backups"))).toEqual([
        {
          kind: "CamundaClusterClaim",
          namespace: "team-a",
          name: "orders",
          fields: ["spec.plugins.existing-object-storage.parameters.name"],
        },
      ]);
    });

    it("counts the contract that the claim policy gives the selection", () => {
      const sources = sourcesWith({
        clusterClaims: [
          claim("team-a", "existing-object-storage", undefined, {
            "existing-object-storage": { name: { value: "backups" } },
          }),
        ],
      });
      expect(
        usersOf(sources, objectStorage("team-a", "backups")).map((u) => u.name),
      ).toEqual(["orders"]);
    });

    it("counts the contract of a named choice, not a contract with the name of the choice", () => {
      const sources = sourcesWith({
        clusterClaims: [
          claim(
            "team-a",
            "existing-object-storage",
            { name: "production" },
            {
              "existing-object-storage": {
                name: {
                  claimEditable: true,
                  allowed: [{ name: "production", value: "backups" }],
                },
              },
            },
          ),
        ],
      });
      expect(
        usersOf(sources, objectStorage("team-a", "backups")).map((u) => u.name),
      ).toEqual(["orders"]);
      expect(usersOf(sources, objectStorage("team-a", "production"))).toEqual(
        [],
      );
    });

    it("counts the contract that the policy gives one selection while another selection does not resolve", () => {
      const orders = claim("team-a", "existing-object-storage", undefined, {
        "existing-object-storage": { name: { value: "backups" } },
      });
      orders.spec.plugins = [
        ...(orders.spec.plugins ?? []),
        {
          section: "secondary-storage",
          registration: "existing-search",
          parameters: "not an object" as unknown as object,
        },
      ];
      const sources = sourcesWith({ clusterClaims: [orders] });
      expect(
        usersOf(sources, objectStorage("team-a", "backups")).map((u) => u.name),
      ).toEqual(["orders"]);
    });

    it("counts the contract that the policy gives a selection whose parameters are not a JSON object", () => {
      const sources = sourcesWith({
        clusterClaims: [
          claim("team-a", "existing-object-storage", "x" as unknown as object, {
            "existing-object-storage": { name: { value: "backups" } },
          }),
        ],
      });
      expect(
        usersOf(sources, objectStorage("team-a", "backups")).map((u) => u.name),
      ).toEqual(["orders"]);
    });

    it("resolves the selection in the namespace of the claim", () => {
      const sources = sourcesWith({
        clusterClaims: [
          claim("team-b", "existing-object-storage", { name: "backups" }),
        ],
      });
      expect(usersOf(sources, objectStorage("team-a", "backups"))).toEqual([]);
    });

    it("counts a claim that selects an existing search engine or an existing database", () => {
      const sources = sourcesWith({
        clusterClaims: [
          claim("team-a", "existing-search", { name: "shared-es" }),
          claim("team-b", "existing-database", { name: "shared-db" }),
        ],
      });
      expect(
        usersOf(sources, {
          kind: "SearchConfig",
          namespace: "team-a",
          name: "shared-es",
        }).map((u) => u.fields),
      ).toEqual([["spec.plugins.existing-search.parameters.name"]]);
      expect(
        usersOf(sources, {
          kind: "DatabaseConfig",
          namespace: "team-b",
          name: "shared-db",
        }).map((u) => u.fields),
      ).toEqual([["spec.plugins.existing-database.parameters.name"]]);
    });

    it("counts a plane claim under each database config that it selects", () => {
      const sources = sourcesWith({
        planeClaims: [
          object<CamundaManagementClusterClaim>(
            "CamundaManagementClusterClaim",
            "platform",
            "plane-a",
            {
              plugins: [
                {
                  section: "management-database",
                  registration: "existing-database-configs",
                  parameters: { keycloak: "kc-db", identity: "id-db" },
                },
              ],
            },
          ),
        ],
      });
      const dbConfig = (name: string): ContractRef => ({
        kind: "DatabaseConfig",
        namespace: "platform",
        name,
      });
      expect(usersOf(sources, dbConfig("kc-db"))).toEqual([
        {
          kind: "CamundaManagementClusterClaim",
          namespace: "platform",
          name: "plane-a",
          fields: [
            "spec.plugins.existing-database-configs.parameters.keycloak",
          ],
        },
      ]);
      expect(usersOf(sources, dbConfig("id-db")).map((u) => u.fields)).toEqual([
        ["spec.plugins.existing-database-configs.parameters.identity"],
      ]);
    });

    it("counts a request of a registration that publishes the contract", () => {
      const sources = sourcesWith({
        requests: [
          {
            metadata: { namespace: "team-a", name: "orders-backup-storage" },
            spec: {
              registration: "existing-object-storage",
              parameters: { name: "backups" },
            },
          } as unknown as PluginRequest,
        ],
      });
      expect(usersOf(sources, objectStorage("team-a", "backups"))).toEqual([
        {
          kind: "PluginRequest",
          namespace: "team-a",
          name: "orders-backup-storage",
          fields: ["spec.parameters.name"],
        },
      ]);
    });

    describe("a request of a custom registration", () => {
      const section = (name: string, slot?: string) =>
        ({
          metadata: { name },
          spec: { selection: "One", ...(slot && { slot }) },
        }) as unknown as PluginSection;
      const request = (
        sectionName: string,
        outputs: Record<string, string>,
        name = "orders-backups",
      ) =>
        ({
          metadata: { namespace: "team-a", name },
          spec: {
            section: sectionName,
            registration: "acme-s3",
            parameters: {},
          },
          status: { outputs },
        }) as unknown as PluginRequest;

      it("counts a request whose output names the contract through the slot of its section", () => {
        const sources = sourcesWith({
          sections: [section("backups", "backupStorage")],
          requests: [request("backups", { objectStorageConfig: "backups" })],
        });
        expect(usersOf(sources, objectStorage("team-a", "backups"))).toEqual([
          {
            kind: "PluginRequest",
            namespace: "team-a",
            name: "orders-backups",
            fields: ["status.outputs.objectStorageConfig"],
          },
        ]);
      });

      it("counts each database config that an output of a managementDatabases section names", () => {
        const sources = sourcesWith({
          sections: [section("management-database", "managementDatabases")],
          requests: [
            request("management-database", {
              identityDatabaseConfig: "identity-db",
              webModelerDatabaseConfig: "modeler-db",
            }),
          ],
        });
        const databaseConfig = (name: string): ContractRef => ({
          kind: "DatabaseConfig",
          namespace: "team-a",
          name,
        });
        expect(
          usersOf(sources, databaseConfig("identity-db")).map((u) => u.fields),
        ).toEqual([["status.outputs.identityDatabaseConfig"]]);
        expect(
          usersOf(sources, databaseConfig("modeler-db")).map((u) => u.fields),
        ).toEqual([["status.outputs.webModelerDatabaseConfig"]]);
      });

      it("counts the contract that the storage output names by its key", () => {
        const sources = sourcesWith({
          sections: [section("storage", "secondaryStorage")],
          requests: [
            request("storage", { storage: '{"search":"orders-es"}' }),
            request("storage", { storage: '{"database":"orders-db"}' }, "db"),
          ],
        });
        expect(
          usersOf(sources, {
            kind: "SearchConfig",
            namespace: "team-a",
            name: "orders-es",
          }).map((u) => [u.name, u.fields]),
        ).toEqual([["orders-backups", ["status.outputs.storage"]]]);
        expect(
          usersOf(sources, {
            kind: "DatabaseConfig",
            namespace: "team-a",
            name: "orders-db",
          }).map((u) => [u.name, u.fields]),
        ).toEqual([["db", ["status.outputs.storage"]]]);
      });

      it("ignores a storage output that names no contract", () => {
        const sources = sourcesWith({
          sections: [section("storage", "secondaryStorage")],
          requests: [
            request("storage", { storage: "orders-es" }, "plain"),
            request("storage", { storage: '{"other":"x"}' }, "other"),
            request("storage", { storage: '{"search":7}' }, "number"),
          ],
        });
        expect(contractUsage(sources).size).toBe(0);
      });

      it("does not count a request as a user of the search engine that it wrote", () => {
        const sources = sourcesWith({
          sections: [section("storage", "secondaryStorage")],
          requests: [request("storage", { storage: '{"search":"orders-es"}' })],
          searchConfigs: [
            {
              kind: "SearchConfig",
              metadata: {
                namespace: "team-a",
                name: "orders-es",
                labels: {
                  "plugins.camunda.io/registration": "acme-s3",
                  "plugins.camunda.io/request": "orders-backups",
                },
              },
              spec: {},
            } as unknown as SearchConfig,
          ],
        });
        expect(contractUsage(sources).size).toBe(0);
      });

      it("does not count a request as a user of the contract that it wrote", () => {
        const sources = sourcesWith({
          sections: [section("backups", "backupStorage")],
          requests: [request("backups", { objectStorageConfig: "orders-s3" })],
          objectStorageConfigs: [
            {
              kind: "ObjectStorageConfig",
              metadata: {
                namespace: "team-a",
                name: "orders-s3",
                labels: {
                  "plugins.camunda.io/registration": "acme-s3",
                  "plugins.camunda.io/request": "orders-backups",
                },
              },
              spec: {},
            } as unknown as ObjectStorageConfig,
          ],
        });
        expect(usersOf(sources, objectStorage("team-a", "orders-s3"))).toEqual(
          [],
        );
      });

      it("counts a request whose output names a contract that has its request label but no registration label", () => {
        const sources = sourcesWith({
          sections: [section("backups", "backupStorage")],
          requests: [request("backups", { objectStorageConfig: "orders-s3" })],
          objectStorageConfigs: [
            {
              kind: "ObjectStorageConfig",
              metadata: {
                namespace: "team-a",
                name: "orders-s3",
                labels: { "plugins.camunda.io/request": "orders-backups" },
              },
              spec: {},
            } as unknown as ObjectStorageConfig,
          ],
        });
        expect(
          usersOf(sources, objectStorage("team-a", "orders-s3")).map(
            (u) => u.name,
          ),
        ).toEqual(["orders-backups"]);
      });

      it("ignores an output that is not a contract of the slot, and a section without a slot", () => {
        const sources = sourcesWith({
          sections: [section("backups", "backupStorage"), section("extras")],
          requests: [
            request("backups", { bucket: "backups" }),
            request("extras", { objectStorageConfig: "backups" }, "extras"),
          ],
        });
        expect(contractUsage(sources).size).toBe(0);
      });
    });

    it("ignores a parameter that names no contract", () => {
      const sources = sourcesWith({
        clusterClaims: [
          claim("team-a", "elasticsearch", { preset: "backups" }),
        ],
      });
      expect(contractUsage(sources).size).toBe(0);
    });
  });

  it("lists the database configs and databases of a database server config", () => {
    const sources = sourcesWith({
      databaseConfigs: [
        object<DatabaseConfig>("DatabaseConfig", "team-a", "orders-db", {
          serverRef: "postgres",
        }),
      ],
      databases: [
        object<Database>("Database", "team-a", "orders", {
          serverRef: "postgres",
        }),
      ],
    });
    expect(
      usersOf(sources, {
        kind: "DatabaseServerConfig",
        namespace: "team-a",
        name: "postgres",
      }).map((u) => [u.kind, u.name, u.fields]),
    ).toEqual([
      ["Database", "orders", ["spec.serverRef"]],
      ["DatabaseConfig", "orders-db", ["spec.serverRef"]],
    ]);
  });

  it.each([
    [
      { identityProvider: { keycloak: { databaseConfigRef: "db" } } },
      "spec.identityProvider.keycloak.databaseConfigRef",
    ],
    [
      { identity: { databaseConfigRef: "db" } },
      "spec.identity.databaseConfigRef",
    ],
    [
      { webModeler: { databaseConfigRef: "db" } },
      "spec.webModeler.databaseConfigRef",
    ],
    [{ hub: { databaseConfigRef: "db" } }, "spec.hub.databaseConfigRef"],
  ])("lists a plane whose spec %j names a database config", (spec, field) => {
    const sources = sourcesWith({
      planes: [
        object<CamundaManagementCluster>(
          "CamundaManagementCluster",
          "platform",
          "plane-a",
          spec,
        ),
      ],
    });
    expect(
      usersOf(sources, {
        kind: "DatabaseConfig",
        namespace: "platform",
        name: "db",
      }),
    ).toEqual([
      {
        kind: "CamundaManagementCluster",
        namespace: "platform",
        name: "plane-a",
        fields: [field],
      },
    ]);
  });

  it("gives each user its Ready and its environment", () => {
    const sources = sourcesWith({
      environments: [
        {
          kind: "Environment",
          metadata: { name: "production" },
          spec: {},
        } as Environment,
      ],
      namespaces: [
        {
          metadata: {
            name: "team-a",
            labels: { [ENVIRONMENT_LABEL]: "production" },
          },
        },
      ],
      clusters: [
        object<CamundaCluster>(
          "CamundaCluster",
          "team-a",
          "billing",
          { storage: { search: "shared-es" } },
          {
            conditions: [
              {
                type: "Ready",
                status: "False",
                reason: "StorageAlreadyAttached",
                message: "the backend is attached to team-b/other",
                lastTransitionTime: "2026-01-01T00:00:00Z",
              },
            ],
          },
        ),
      ],
    });
    expect(
      usersOf(sources, {
        kind: "SearchConfig",
        namespace: "team-a",
        name: "shared-es",
      }),
    ).toEqual([
      {
        kind: "CamundaCluster",
        namespace: "team-a",
        name: "billing",
        fields: ["spec.storage.search"],
        ready: {
          status: "False",
          reason: "StorageAlreadyAttached",
          message: "the backend is attached to team-b/other",
        },
        environment: "production",
      },
    ]);
  });

  it("ignores an empty reference", () => {
    const sources = sourcesWith({
      clusters: [
        object<CamundaCluster>("CamundaCluster", "team-a", "orders", {
          storage: { search: "" },
          backupStorageRef: "",
        }),
      ],
    });
    expect(contractUsage(sources).size).toBe(0);
  });

  it("sorts users by kind, namespace, and name", () => {
    const cluster = (namespace: string, name: string) =>
      object<CamundaCluster>("CamundaCluster", namespace, name, {
        backupStorageRef: "b",
      });
    const sources = sourcesWith({
      clusters: [cluster("team-a", "z"), cluster("team-a", "a")],
      elasticsearchClusters: [
        object<ElasticsearchCluster>("ElasticsearchCluster", "team-a", "es", {
          snapshotStorageRef: "b",
        }),
      ],
      rdbmsBackups: [
        object<LogicalBackupRDBMS>(
          "LogicalBackupRDBMS",
          "team-a",
          "bk",
          {},
          {
            bucketRef: "b",
          },
        ),
      ],
    });
    expect(
      usersOf(sources, objectStorage("team-a", "b")).map(
        (u) => `${u.kind} ${u.name}`,
      ),
    ).toEqual([
      "CamundaCluster a",
      "CamundaCluster z",
      "ElasticsearchCluster es",
      "LogicalBackupRDBMS bk",
    ]);
  });
});

describe("waitingRequests", () => {
  const section = (name: string, slot?: string) =>
    ({
      metadata: { name },
      spec: { selection: "One", ...(slot && { slot }) },
    }) as unknown as PluginSection;
  // request is a request of acme-s3 in team-a at generation 2. ready gives
  // its OutputsReady condition: its status and its observedGeneration.
  const request = (
    name: string,
    opts: {
      section?: string;
      registration?: string;
      outputs?: Record<string, string>;
      ready?: ["True" | "False", number];
      deleting?: boolean;
      namespace?: string;
    } = {},
  ) =>
    ({
      metadata: {
        namespace: opts.namespace ?? "team-a",
        name,
        generation: 2,
        ...(opts.deleting && { deletionTimestamp: "2026-11-18T10:00:00Z" }),
      },
      spec: {
        section: opts.section ?? "backups",
        registration: opts.registration ?? "acme-s3",
        parameters: { bucket: "archive" },
      },
      status: {
        ...(opts.outputs && { outputs: opts.outputs }),
        ...(opts.ready && {
          conditions: [
            {
              type: "OutputsReady",
              status: opts.ready[0],
              observedGeneration: opts.ready[1],
            },
          ],
        }),
      },
    }) as unknown as PluginRequest;
  const archive = objectStorage("team-a", "archive");
  const backups = [section("backups", "backupStorage")];
  const waitingOf = (...requests: PluginRequest[]) =>
    waitingRequests(archive, sourcesWith({ sections: backups, requests }), []);

  it("names a request of a custom registration that has no outputs yet", () => {
    expect(waitingOf(request("orders-backups"))).toEqual([
      { request: "PluginRequest team-a/orders-backups" },
    ]);
  });

  it.each([
    ["ready at an older generation", ["True", 1]],
    ["not ready", ["False", 2]],
  ] as const)(
    "names a request whose outputs are %s, also when an output names a contract",
    (_, ready) => {
      expect(
        waitingOf(
          request("orders-backups", {
            outputs: { objectStorageConfig: "old" },
            ready: [...ready],
          }),
        ),
      ).toEqual([{ request: "PluginRequest team-a/orders-backups" }]);
    },
  );

  it("names no request whose outputs are ready for its generation, also with no value for the kind", () => {
    expect(
      waitingOf(request("orders-backups", { outputs: {}, ready: ["True", 2] })),
    ).toEqual([]);
  });

  it("names no request whose outputs are ready for its generation and that has no outputs map", () => {
    expect(
      waitingOf(request("orders-backups", { ready: ["True", 2] })),
    ).toEqual([]);
  });

  it("names a request whose section does not exist, with the section", () => {
    expect(
      waitingOf(
        request("orders-backups", { section: "gone", ready: ["True", 2] }),
      ),
    ).toEqual([
      { request: "PluginRequest team-a/orders-backups", section: "gone" },
    ]);
  });

  it("names no request that is being deleted, is built in, is in another namespace, or has a slot for another kind", () => {
    const sources = sourcesWith({
      sections: [...backups, section("storage", "secondaryStorage")],
      requests: [
        request("deleting", { deleting: true }),
        request("built-in", { registration: "existing-object-storage" }),
        request("elsewhere", { namespace: "team-b" }),
        request("secondary", { section: "storage", registration: "acme-es" }),
      ],
    });
    expect(waitingRequests(archive, sources, [])).toEqual([]);
  });

  it.each(["SearchConfig", "DatabaseConfig"] as const)(
    "names a request of a secondaryStorage section that has no outputs yet for a %s",
    (kind) => {
      const sources = sourcesWith({
        sections: [section("storage", "secondaryStorage")],
        requests: [request("orders-storage", { section: "storage" })],
      });
      expect(
        waitingRequests({ kind, namespace: "team-a", name: "x" }, sources, []),
      ).toEqual([{ request: "PluginRequest team-a/orders-storage" }]);
    },
  );

  it.each(["PluginSection", "PluginRequest"])(
    "names no request while %s is not read, also when a section is missing",
    (kind) => {
      const sources = sourcesWith({
        sections: [],
        requests: [request("orders-backups")],
      });
      expect(waitingRequests(archive, sources, [kind])).toEqual([]);
    },
  );

  it("names a request while a kind that the rule does not read is not read", () => {
    const sources = sourcesWith({
      sections: backups,
      requests: [request("orders-backups")],
    });
    expect(waitingRequests(archive, sources, ["CamundaCluster"])).toEqual([
      { request: "PluginRequest team-a/orders-backups" },
    ]);
  });

  it("counts the contract that a stale output names as used", () => {
    const sources = sourcesWith({
      sections: backups,
      requests: [
        request("orders-backups", {
          outputs: { objectStorageConfig: "old" },
          ready: ["True", 1],
        }),
      ],
    });
    expect(
      usersOf(sources, objectStorage("team-a", "old")).map((u) => u.name),
    ).toEqual(["orders-backups"]);
  });
});

describe("waitingDeleteText", () => {
  it("says the cause that an admin can act on for each request", () => {
    expect(
      waitingDeleteText([
        { request: "PluginRequest team-a/a" },
        { request: "PluginRequest team-a/b", section: "gone" },
      ]),
    ).toBe(
      "Delete is possible when the fleet manager knows the users. PluginRequest team-a/a has not given its outputs for its current spec yet. The section gone of PluginRequest team-a/b does not exist.",
    );
  });
});

describe("unreadUserKinds", () => {
  it("names the unread kinds that can use a contract of the kind", () => {
    expect(
      unreadUserKinds("ObjectStorageConfig", [
        "PluginRequest",
        "ElasticsearchClusterPreset",
        "CamundaCluster",
      ]),
    ).toEqual([
      "CamundaCluster",
      "ElasticsearchClusterPreset",
      "PluginRequest",
    ]);
  });

  it("names the lists that resolve a claim selection for a kind that a claim can select", () => {
    const unread = ["Environment", "Namespace", "PluginRegistration"];
    expect(unreadUserKinds("ObjectStorageConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("SearchConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("DatabaseConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("ManagementAuthConfig", unread)).toEqual([]);
  });

  it("is empty when no unread kind can use a contract of the kind", () => {
    expect(
      unreadUserKinds("ManagementAuthConfig", ["CamundaCluster", "Namespace"]),
    ).toEqual([]);
  });

  it("names an unread section list for each kind that a slot output can name", () => {
    const unread = ["PluginSection"];
    expect(unreadUserKinds("ObjectStorageConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("SearchConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("DatabaseConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("DatabaseServerConfig", unread)).toEqual([]);
    expect(unreadUserKinds("ManagementAuthConfig", unread)).toEqual([]);
  });

  it("names an unread DatabaseBackup and DatabaseRestore for a bucket and a database contract", () => {
    expect(unreadUserKinds("ObjectStorageConfig", ["DatabaseBackup"])).toEqual([
      "DatabaseBackup",
    ]);
    const unread = ["DatabaseBackup", "DatabaseRestore"];
    expect(unreadUserKinds("ObjectStorageConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("DatabaseConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("SearchConfig", unread)).toEqual([]);
  });

  it("names an unread SearchServer only for a bucket", () => {
    const unread = ["SearchServer"];
    expect(unreadUserKinds("ObjectStorageConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("SearchConfig", unread)).toEqual([]);
    expect(unreadUserKinds("DatabaseServerConfig", unread)).toEqual([]);
  });

  it("names an unread point-in-time restore only for a database server contract", () => {
    const unread = ["PointInTimeRestore"];
    expect(unreadUserKinds("DatabaseServerConfig", unread)).toEqual(unread);
    expect(unreadUserKinds("SearchConfig", unread)).toEqual([]);
    expect(unreadUserKinds("DatabaseConfig", unread)).toEqual([]);
  });

  // A new reference of contractUsage belongs in these sources too, or this
  // test misses its kind.
  it("knows every kind that contractUsage lists as a user", () => {
    const named = { storage: { search: "s" }, backupStorageRef: "o" };
    const sources = sourcesWith({
      clusters: [
        object<CamundaCluster>("CamundaCluster", "ns", "c", {
          ...named,
          documentStorageRef: "o",
        }),
        object<CamundaCluster>("CamundaCluster", "ns", "c-db", {
          storage: { database: "dc" },
        }),
      ],
      clusterClaims: [
        object<CamundaClusterClaim>("CamundaClusterClaim", "ns", "cc", {
          cluster: { documentStorageRef: "o" },
          attachments: { optimize: { managementAuthConfigRef: "m" } },
        }),
      ],
      elasticsearchClusters: [
        object<ElasticsearchCluster>("ElasticsearchCluster", "ns", "es", {
          snapshotStorageRef: "o",
        }),
      ],
      searchServers: [
        object<SearchServer>("SearchServer", "ns", "search", {
          class: "eck",
          backupStorage: { objectStorageRef: "o" },
        }),
      ],
      databaseServers: [
        object<DatabaseServer>(
          "DatabaseServer",
          "ns",
          "db",
          { backupStorage: { objectStorageRef: "o" } },
          {
            objectStorageRefs: ["o"],
            recovery: { contract: "dsc" },
          },
        ),
      ],
      databases: [
        object<Database>("Database", "ns", "d", { serverRef: "dsc" }),
      ],
      databaseConfigs: [
        object<DatabaseConfig>("DatabaseConfig", "ns", "dc", {
          serverRef: "dsc",
        }),
      ],
      optimizes: [
        object<CamundaOptimize>("CamundaOptimize", "ns", "o", {
          managementAuthRef: "m",
        }),
      ],
      planes: [
        object<CamundaManagementCluster>(
          "CamundaManagementCluster",
          "ns",
          "p",
          {
            identity: { databaseConfigRef: "dc" },
          },
        ),
      ],
      elasticsearchBackups: [
        object<LogicalBackupElasticsearch>(
          "LogicalBackupElasticsearch",
          "ns",
          "eb",
          {},
          { storage: { searchConfig: "s", bucketRef: "o" } },
        ),
      ],
      rdbmsBackups: [
        object<LogicalBackupRDBMS>(
          "LogicalBackupRDBMS",
          "ns",
          "rb",
          {},
          { bucketRef: "o" },
        ),
      ],
      databaseBackups: [
        object<DatabaseBackup>("DatabaseBackup", "ns", "dbb", {
          databaseConfigRef: "dc",
          storageRef: "o",
        }),
      ],
      databaseRestores: [
        object<DatabaseRestore>("DatabaseRestore", "ns", "dbr", {
          databaseConfigRef: "dc",
          source: { object: { storageRef: "o", key: "k" } },
        }),
      ],
      planeClaims: [
        object<CamundaManagementClusterClaim>(
          "CamundaManagementClusterClaim",
          "ns",
          "pc",
          {
            plugins: [
              {
                section: "management-database",
                registration: "existing-database-configs",
                parameters: { identity: "dc" },
              },
            ],
          },
        ),
      ],
      sections: [
        {
          metadata: { name: "backups" },
          spec: { selection: "One", slot: "backupStorage" },
        } as unknown as PluginSection,
      ],
      requests: [
        {
          metadata: { namespace: "ns", name: "rq" },
          spec: {
            registration: "existing-search",
            parameters: { name: "s" },
          },
        } as unknown as PluginRequest,
        {
          metadata: { namespace: "ns", name: "rq-db" },
          spec: {
            registration: "existing-database",
            parameters: { name: "dc" },
          },
        } as unknown as PluginRequest,
        {
          metadata: { namespace: "ns", name: "custom" },
          spec: { section: "backups", registration: "acme-s3" },
          status: { outputs: { objectStorageConfig: "o" } },
        } as unknown as PluginRequest,
      ],
      pointInTimeRestores: [
        object<PointInTimeRestore>(
          "PointInTimeRestore",
          "ns",
          "r",
          {},
          {
            storage: {
              databaseConfig: "dc",
              databaseServerConfig: "dsc",
            },
          },
        ),
      ],
    });
    const usage = contractUsage(sources);
    expect(usage.size).toBe(5);
    for (const [key, users] of usage) {
      const kind = key.split("/")[0] as ContractRef["kind"];
      const kinds = [...new Set(users.map((u) => u.kind))];
      expect(unreadUserKinds(kind, kinds)).toEqual(kinds.sort());
    }
  });
});
