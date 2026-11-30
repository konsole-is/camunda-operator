import { describe, expect, it } from "vitest";
import type { CamundaClusterSpec } from "@/generated/crds/camundacluster";
import type { Resource } from "@/lib/k8s/kinds";
import { podInputs } from "./pod-inputs";

type Inputs = { indexReplicas?: number; backup?: unknown };

const search: Resource<"SearchConfig"> = {
  apiVersion: "core.camunda.io/v1",
  kind: "SearchConfig",
  metadata: { namespace: "team-a", name: "orders-es" },
  spec: {
    engine: "elasticsearch",
    endpoint: "https://orders-es:9200",
    credentialsSecretRef: { name: "orders-es-user" },
    nodeCount: 3,
  },
};

const database: Resource<"DatabaseConfig"> = {
  apiVersion: "core.camunda.io/v1",
  kind: "DatabaseConfig",
  metadata: { namespace: "team-a", name: "orders-db" },
  spec: {
    databaseName: "orders",
    serverRef: "orders-pg",
    credentialsSecretRef: { name: "orders-db-user" },
  },
};

const inputs = (
  spec: CamundaClusterSpec,
  storage?: Resource<"SearchConfig"> | Resource<"DatabaseConfig">,
) => podInputs(spec, { ...(storage && { storage }) }, "zeebe") as Inputs;

describe("podInputs", () => {
  it("a search engine cluster takes the index replicas from the node count of its SearchConfig and has no primary storage backup", () => {
    const got = inputs(
      { storage: { search: "orders-es" }, backupStorageRef: "backups" },
      search,
    );
    expect(got.indexReplicas).toBe(1);
    expect(got.backup).toBeUndefined();
  });

  it("a search engine cluster whose SearchConfig is missing keeps its own index replicas and has no primary storage backup", () => {
    const got = inputs({
      storage: { search: "orders-es" },
      backupStorageRef: "backups",
      indexReplicas: 2,
    });
    expect(got.indexReplicas).toBe(2);
    expect(got.backup).toBeUndefined();
  });

  it("a database cluster has no index replicas and has the primary storage backup", () => {
    const got = inputs(
      {
        storage: { database: "orders-db" },
        backupStorageRef: "backups",
        indexReplicas: 2,
      },
      database,
    );
    expect(got.indexReplicas).toBeUndefined();
    expect(got.backup).toEqual([true, "PT1H", "PT15M", "P7D", "PT1H"]);
  });

  it("a database cluster whose DatabaseConfig is missing still has the primary storage backup", () => {
    const got = inputs({
      storage: { database: "orders-db" },
      backupStorageRef: "backups",
    });
    expect(got.indexReplicas).toBeUndefined();
    expect(got.backup).toEqual([true, "PT1H", "PT15M", "P7D", "PT1H"]);
  });
});
