import { child } from "@/lib/merge";
import type { ClaimKind, Slot } from "@/lib/policy/types";

/** SlotKind is a kind of resource whose fields a slot fills. */
export type SlotKind =
  "CamundaCluster" | "CamundaOptimize" | "CamundaManagementCluster";

/**
 * SlotField is one field that a slot fills for one claim kind. path is the
 * field from the root of the object, in the merge FieldPath grammar, and
 * names are the JSON field names of that path. output
 * is the output key of the section that gives the value. A host output
 * becomes prefix + host + suffix. object marks an output that holds a JSON
 * object as text.
 */
export type SlotField = {
  claimKind: ClaimKind;
  slot: Slot;
  kind: SlotKind;
  path: string;
  names: readonly string[];
  output: string;
  prefix?: string;
  suffix?: string;
  object?: boolean;
};

const cluster = "CamundaClusterClaim";
const plane = "CamundaManagementClusterClaim";

/** SLOT_FIELDS is the slot table of the contract. It is slotTable of pkg/claimpolicy. */
export const SLOT_FIELDS: readonly SlotField[] = (
  [
    {
      claimKind: cluster,
      slot: "workloadIdentity",
      kind: "CamundaCluster",
      names: ["spec", "serviceAccount", "annotations"],
      output: "serviceAccountAnnotations",
      object: true,
    },
    {
      claimKind: cluster,
      slot: "connectorsIdentity",
      kind: "CamundaCluster",
      names: ["spec", "connectors", "serviceAccount", "annotations"],
      output: "serviceAccountAnnotations",
      object: true,
    },
    {
      claimKind: cluster,
      slot: "volumeEncryption",
      kind: "CamundaCluster",
      names: ["spec", "zeebe", "storageClassName"],
      output: "storageClassName",
    },
    {
      claimKind: cluster,
      slot: "backupStorage",
      kind: "CamundaCluster",
      names: ["spec", "backupStorageRef"],
      output: "objectStorageConfig",
    },
    {
      claimKind: cluster,
      slot: "secondaryStorage",
      kind: "CamundaCluster",
      names: ["spec", "storage"],
      output: "storage",
      object: true,
    },
    {
      claimKind: cluster,
      slot: "externalAccess",
      kind: "CamundaCluster",
      names: ["spec", "externalUrl"],
      output: "externalUrl",
    },
    {
      claimKind: cluster,
      slot: "externalAccess",
      kind: "CamundaOptimize",
      names: ["spec", "externalUrl"],
      output: "optimizeUrl",
    },
    ...(
      [
        [["spec", "identityProvider", "keycloak", "externalUrl"], "/auth"],
        [["spec", "identity", "externalUrl"], "/identity"],
        [["spec", "console", "externalUrl"], "/console"],
        [["spec", "webModeler", "externalUrl"], "/modeler"],
        [["spec", "webModeler", "websocketsExternalUrl"], "/modeler-ws"],
        [["spec", "hub", "externalUrl"], "/hub"],
        [["spec", "hub", "websocketsExternalUrl"], "/hub-ws"],
      ] as const
    ).map(([names, suffix]): Row => ({
      claimKind: plane,
      slot: "externalAccess",
      kind: "CamundaManagementCluster",
      names,
      output: "managementHost",
      prefix: "https://",
      suffix,
    })),
    ...(
      [
        [
          ["spec", "identityProvider", "keycloak", "databaseConfigRef"],
          "keycloakDatabaseConfig",
        ],
        [["spec", "identity", "databaseConfigRef"], "identityDatabaseConfig"],
        [
          ["spec", "webModeler", "databaseConfigRef"],
          "webModelerDatabaseConfig",
        ],
        // Hub uses the database of Web Modeler.
        [["spec", "hub", "databaseConfigRef"], "webModelerDatabaseConfig"],
      ] as const
    ).map(([names, output]): Row => ({
      claimKind: plane,
      slot: "managementDatabases",
      kind: "CamundaManagementCluster",
      names,
      output,
    })),
  ] satisfies Row[]
).map((row) => ({ ...row, path: row.names.reduce(child, "") }));

type Row = Omit<SlotField, "path">;

/**
 * PLANE_URL_FIELDS are the externalAccess rows of SLOT_FIELDS for the plane
 * claim, in their order, without the rows of Hub.
 */
// TODO(#830): show the URLs of Hub.
export const PLANE_URL_FIELDS: readonly SlotField[] = SLOT_FIELDS.filter(
  (row) =>
    row.claimKind === plane &&
    row.slot === "externalAccess" &&
    row.names[1] !== "hub",
);
