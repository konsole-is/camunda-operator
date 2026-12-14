import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import type { Resource } from "@/lib/k8s/kinds";
import { BuiltinStorage } from "./builtin-storage";
import { fixtureCondition, requestNow } from "./request-fixtures";

const meta = {
  title: "cluster/BuiltinStorage",
  component: BuiltinStorage,
  args: { unread: [], now: requestNow },
} satisfies Meta<typeof BuiltinStorage>;
export default meta;
type Story = StoryObj<typeof meta>;

export const ElasticsearchCluster: Story = {
  name: "ElasticsearchCluster",
  args: {
    storage: {
      kind: "ElasticsearchCluster",
      name: "orders-es",
      object: {
        apiVersion: "providers.camunda.io/v1",
        kind: "ElasticsearchCluster",
        metadata: { namespace: "team-a", name: "orders-es" },
        status: {
          version: "8.19.2",
          snapshotRepository: "camunda",
          volumes: [
            { name: "data-orders-es-0", capacity: "32Gi" },
            { name: "data-orders-es-1", capacity: "32Gi" },
          ],
          conditions: [fixtureCondition("Ready", "True", "Healthy")],
        },
      } as unknown as Resource<"ElasticsearchCluster">,
    },
  },
};

const serverClass = (accepted: boolean) =>
  ({
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name: "cloudnative-pg" },
    spec: { controller: "camunda.io/cloudnative-pg" },
    ...(accepted && {
      status: {
        conditions: [fixtureCondition("Accepted", "True", "Accepted")],
      },
    }),
  }) as unknown as Resource<"DatabaseServerClass">;

export const DatabaseServerWithArchive: Story = {
  name: "DatabaseServer with an archive",
  args: {
    storage: {
      kind: "DatabaseServer",
      name: "orders-db",
      serverClass: serverClass(true),
      object: {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServer",
        metadata: { namespace: "team-a", name: "orders-db" },
        spec: { class: "cloudnative-pg", databaseServerConfig: "orders-db" },
        status: {
          version: "17.5",
          reachableFrom: "2026-11-10T09:58:00Z",
          ignoredFields: ["size.instanceClass"],
          recovery: {
            requestID: "3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e",
            targetTime: "2026-11-15T07:30:00Z",
            startedAt: "2026-11-15T07:31:00Z",
            contract: "orders-db",
            requestedBy: "orders",
          },
          conditions: [
            fixtureCondition(
              "Ready",
              "False",
              "ArchiveFailing",
              "The plugin could not upload the write-ahead log for 6 minutes",
            ),
          ],
        },
      } as unknown as Resource<"DatabaseServer">,
    },
  },
};

export const DatabaseServerWithParameters: Story = {
  name: "DatabaseServer with PostgreSQL parameters",
  args: {
    storage: {
      kind: "DatabaseServer",
      name: "orders-db",
      serverClass: serverClass(true),
      object: {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServer",
        metadata: { namespace: "team-a", name: "orders-db" },
        spec: {
          class: "cloudnative-pg",
          databaseServerConfig: "orders-db",
          parameters: { max_connections: "300", log_destination: "stderr" },
        },
        status: {
          version: "17",
          parameters: {
            max_connections: "300",
            work_mem: "8MB",
            log_min_duration_statement: "1s",
          },
          conditions: [
            fixtureCondition("Ready", "True", "Healthy"),
            fixtureCondition(
              "ParametersReady",
              "False",
              "ParameterRefused",
              "The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.",
            ),
          ],
        },
      } as unknown as Resource<"DatabaseServer">,
    },
  },
};

export const DatabaseServerOfAClassThatNoControllerServes: Story = {
  name: "DatabaseServer of a class that no controller serves",
  args: {
    storage: {
      kind: "DatabaseServer",
      name: "orders-db",
      serverClass: serverClass(false),
      object: {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServer",
        metadata: { namespace: "team-a", name: "orders-db" },
        spec: { class: "cloudnative-pg", databaseServerConfig: "orders-db" },
      } as unknown as Resource<"DatabaseServer">,
    },
  },
};

const searchServerClass = (accepted: "True" | "False") =>
  ({
    apiVersion: "core.camunda.io/v1",
    kind: "SearchServerClass",
    metadata: { name: "eck" },
    spec: { controller: "camunda.io/eck" },
    status: {
      conditions: [
        fixtureCondition(
          "Accepted",
          accepted,
          accepted === "True" ? "Accepted" : "ECKNotInstalled",
        ),
      ],
    },
  }) as unknown as Resource<"SearchServerClass">;

const searchServer = (status?: object) =>
  ({
    apiVersion: "core.camunda.io/v1",
    kind: "SearchServer",
    metadata: { namespace: "team-a", name: "orders-search" },
    spec: { class: "eck", engine: "elasticsearch" },
    ...(status && { status }),
  }) as unknown as Resource<"SearchServer">;

export const SearchServerReady: Story = {
  name: "SearchServer ready",
  args: {
    storage: {
      kind: "SearchServer",
      name: "orders-search",
      serverClass: searchServerClass("True"),
      object: searchServer({
        version: "9.4.1",
        snapshotRepository: "orders-search",
        ignoredFields: ["size.instanceClass"],
        volumes: [
          {
            name: "elasticsearch-data-orders-search-es-default-0",
            capacity: "50Gi",
          },
        ],
        conditions: [fixtureCondition("Ready", "True", "Healthy")],
      }),
    },
  },
};

export const SearchServerClassNotAccepted: Story = {
  name: "SearchServer of a class that no controller accepted",
  args: {
    storage: {
      kind: "SearchServer",
      name: "orders-search",
      serverClass: searchServerClass("False"),
      object: searchServer(),
    },
  },
};

export const SearchServerClassUnread: Story = {
  name: "SearchServer while its classes are not read",
  args: {
    storage: {
      kind: "SearchServer",
      name: "orders-search",
      object: searchServer(),
    },
    unread: ["SearchServerClass"],
  },
};

export const NotReadYet: Story = {
  name: "ElasticsearchCluster not read",
  args: {
    storage: { kind: "ElasticsearchCluster", name: "orders-es" },
    unread: ["ElasticsearchCluster"],
  },
};
