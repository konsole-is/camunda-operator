import { describe, expect, it } from "vitest";
import type { DatabaseConfig } from "@/generated/crds/databaseconfig";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import type { ElasticsearchClusterPreset } from "@/generated/crds/elasticsearchclusterpreset";
import type { Environment } from "@/generated/crds/environment";
import type {
  PluginRegistration,
  PluginRegistrationSpec,
} from "@/generated/crds/pluginregistration";
import type { PluginSection } from "@/generated/crds/pluginsection";
import type { SearchConfig } from "@/generated/crds/searchconfig";
import type { SearchServerClass } from "@/generated/crds/searchserverclass";
import {
  BUILTIN_OPTIONS,
  type BuiltinContext,
  builtinEntry,
  builtinOption,
  bucketNote,
} from "./builtins";
import { sectionOptions } from "./options";

const PRESET_SCHEMA = {
  type: "object",
  required: ["preset", "releaseRef"],
  properties: {
    preset: { type: "string", title: "Preset" },
    releaseRef: { type: "string", title: "Release" },
    overrides: { type: "object", title: "Overrides" },
  },
};

function builtin(
  name: string,
  spec: Partial<PluginRegistrationSpec> = {},
): PluginRegistration {
  return {
    apiVersion: "plugins.camunda.io/v1alpha1",
    kind: "PluginRegistration",
    metadata: { name },
    spec: {
      sections: ["secondary-storage"],
      mode: "Optional",
      label: name,
      deletionPolicies: ["Delete", "Orphan"],
      serviceAccount: { name: "operator", namespace: "system" },
      controller: { name: "camunda-operator", version: "0.0.0" },
      parameters: PRESET_SCHEMA,
      inputs: [
        {
          name: "objectStorageConfig",
          from: "backup-storage/objectStorageConfig",
        },
      ],
      ...spec,
    },
    status: {
      conditions: ["Accepted", "Ready"].map((type) => ({
        type,
        status: "True" as const,
        reason: "Test",
        message: "",
        lastTransitionTime: "2026-11-10T00:00:00Z",
      })),
    },
  };
}

function section(name: string, label: string): PluginSection {
  return {
    apiVersion: "plugins.camunda.io/v1alpha1",
    kind: "PluginSection",
    metadata: { name },
    spec: { appliesTo: ["CamundaClusterClaim"], label, selection: "One" },
  };
}

function esPreset(
  name: string,
  cluster: ElasticsearchClusterPreset["spec"]["cluster"],
): ElasticsearchClusterPreset {
  return {
    apiVersion: "providers.camunda.io/v1",
    kind: "ElasticsearchClusterPreset",
    metadata: { name },
    spec: { cluster },
  };
}

const SERVER_SCHEMA = {
  type: "object",
  required: ["class", "releaseRef"],
  properties: {
    class: { type: "string", title: "Class" },
    releaseRef: { type: "string", title: "Release" },
    overrides: {
      type: "object",
      title: "Overrides",
      properties: {
        size: { type: "object" },
        instances: { type: "integer" },
        storageSize: { type: "string" },
        retentionDays: { type: "integer" },
      },
    },
  },
};

function dbClass(
  name: string,
  spec: Partial<DatabaseServerClass["spec"]> = {},
  accepted?: "True" | "False",
): DatabaseServerClass {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name },
    spec: { controller: "camunda.io/cloudnative-pg", ...spec },
    ...(accepted && {
      status: {
        conditions: [
          {
            type: "Accepted",
            status: accepted,
            reason: accepted === "True" ? "Accepted" : "InvalidParameters",
            message: accepted === "True" ? "" : "The settings are missing",
            lastTransitionTime: "2026-11-10T00:00:00Z",
          },
        ],
      },
    }),
  };
}

const SMALL_SIZE = {
  name: "small",
  description: "For development.",
  size: { resources: { requests: { cpu: "1", memory: "2Gi" } } },
};
const CLASSES = [
  dbClass("cloudnative-pg", { sizes: [SMALL_SIZE] }, "True"),
  dbClass("broken", {}, "False"),
  dbClass("unserved", { controller: "example.com/nobody" }),
];

const pgEnvironment = (classes?: string[]) =>
  environment({
    sections: { "secondary-storage": { allowed: ["database-server"] } },
    parameters: {
      "database-server": {
        class: { claimEditable: true },
        overrides: { claimEditable: true },
      },
    },
    ...(classes && { databaseServerClasses: classes }),
  });

const SEARCH_SERVER_SCHEMA = {
  type: "object",
  required: ["class", "releaseRef"],
  properties: {
    class: { type: "string", title: "Class" },
    releaseRef: { type: "string", title: "Release" },
    size: { type: "object" },
    instances: { type: "integer" },
    storageSize: { type: "string" },
    overrides: {
      type: "object",
      title: "Overrides",
      properties: {
        size: { type: "object" },
        instances: { type: "integer" },
        storageSize: { type: "string" },
      },
    },
  },
};

const LARGE_SIZE = {
  name: "large",
  size: { resources: { requests: { cpu: "4", memory: "16Gi" } } },
};
const OTHER_SIZE = {
  name: "other",
  size: { resources: { requests: { cpu: "8" } } },
};

function searchClass(
  name: string,
  sizes?: NonNullable<SearchServerClass["spec"]["sizes"]>,
): SearchServerClass {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "SearchServerClass",
    metadata: { name },
    spec: { controller: "camunda.io/eck", ...(sizes && { sizes }) },
    status: {
      conditions: [
        {
          type: "Accepted",
          status: "True",
          reason: "Accepted",
          message: "",
          lastTransitionTime: "2026-11-10T00:00:00Z",
        },
      ],
    },
  };
}

const searchEnvironment = (classes: string[]) =>
  environment({
    sections: { "secondary-storage": { allowed: ["search-server"] } },
    parameters: {
      "search-server": {
        class: { claimEditable: true },
        overrides: { claimEditable: true },
      },
    },
    searchServerClasses: classes,
  });

function storageConfig(name: string, namespace: string): SearchConfig {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "SearchConfig",
    metadata: { name, namespace },
    spec: {
      engine: "elasticsearch",
      endpoint: "https://es:9200",
      credentialsSecretRef: { name: "es-user" },
    },
  };
}

function environment(spec: Partial<Environment["spec"]>): Environment {
  return {
    apiVersion: "fleet.camunda.io/v1alpha1",
    kind: "Environment",
    metadata: { name: "prod" },
    spec,
  };
}

const small = esPreset("small", {
  replicas: 1,
  resources: { requests: { cpu: "1", memory: "2Gi" } },
  storageSize: "20Gi",
});
const large = esPreset("large", { replicas: 3 });
const shared = storageConfig("shared", "team-a");
const other = storageConfig("other", "team-b");

const SECONDARY = section("secondary-storage", "Secondary storage");
const SECTIONS = [SECONDARY, section("backup-storage", "Backup storage")];

function optionOf(
  registration: PluginRegistration,
  env: Environment | undefined,
) {
  const [option] = sectionOptions(
    SECONDARY,
    [registration],
    env,
    "CamundaClusterClaim",
  ).options;
  return option;
}

function ctx(env: Environment | undefined, namespace?: string): BuiltinContext {
  return {
    environment: env,
    ...(namespace && { namespace }),
    objects: {
      ElasticsearchClusterPreset: [small, large],
      SearchConfig: [shared, other],
      DatabaseConfig: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "DatabaseConfig",
          metadata: { name: "orders-db", namespace: "team-a" },
        } as DatabaseConfig,
      ],
    },
  };
}

const editablePreset = (
  extra: Partial<Environment["spec"]> = {},
  preset: NonNullable<Environment["spec"]["parameters"]>[string][string] = {
    claimEditable: true,
  },
) =>
  environment({
    sections: { "secondary-storage": { allowed: ["elasticsearch"] } },
    parameters: { elasticsearch: { preset } },
    ...extra,
  });

describe("builtinEntry", () => {
  it("gives the entry of a built-in registration", () => {
    expect(builtinEntry(builtin("elasticsearch"))).toBe(
      BUILTIN_OPTIONS.elasticsearch,
    );
  });

  it("gives nothing for a registration that another controller serves", () => {
    expect(
      builtinEntry(
        builtin("elasticsearch", {
          controller: { name: "someone-else", version: "1.0.0" },
        }),
      ),
    ).toBeUndefined();
  });

  it("gives nothing for a built-in name that the table does not have", () => {
    expect(builtinEntry(builtin("constructor"))).toBeUndefined();
  });
});

describe("builtinOption", () => {
  it("hides releaseRef of the built-in Elasticsearch", () => {
    const es = builtin("elasticsearch");

    const option = builtinOption(optionOf(es, undefined), [es], ctx(undefined));

    expect(option.parameters.map((r) => r.name)).toEqual([
      "preset",
      "overrides",
    ]);
  });

  it("lists the presets that the Environment allows as cards, in its order, with their facts", () => {
    const es = builtin("elasticsearch");
    const env = editablePreset({
      presets: { elasticsearchCluster: ["large", "gone", "small"] },
    });

    const option = builtinOption(optionOf(es, env), [es], ctx(env));

    expect(option.choices).toEqual({
      parameter: "preset",
      items: [
        { name: "large", specs: [{ label: "Nodes", value: "3" }] },
        {
          name: "small",
          specs: [
            { label: "Nodes", value: "1" },
            { label: "CPU", value: "1" },
            { label: "Memory", value: "2Gi" },
            { label: "Storage", value: "20Gi" },
          ],
        },
      ],
    });
    expect(option.disabledReason).toBeUndefined();
  });

  it("lists every preset by name without an Environment", () => {
    const es = builtin("elasticsearch", { claimEditable: ["preset"] });

    const option = builtinOption(optionOf(es, undefined), [es], ctx(undefined));

    expect(option.choices?.items.map((i) => i.name)).toEqual([
      "large",
      "small",
    ]);
  });

  describe("of a built-in database server", () => {
    const pg = builtin("database-server", {
      parameters: SERVER_SCHEMA,
      claimEditable: ["class", "overrides"],
    });
    const optionIn = (env: Environment | undefined) =>
      builtinOption(optionOf(pg, env), [pg], {
        environment: env,
        objects: { DatabaseServerClass: CLASSES },
      });

    it("offers the classes that the Environment lists, in its order, each with its controller and its state", () => {
      expect(
        optionIn(
          pgEnvironment(["unserved", "gone", "cloudnative-pg", "broken"]),
        ).choices,
      ).toEqual({
        parameter: "class",
        items: [
          {
            name: "unserved",
            specs: [
              { label: "Controller", value: "example.com/nobody" },
              { label: "State", value: "No controller accepted the class" },
            ],
          },
          {
            name: "cloudnative-pg",
            specs: [
              { label: "Controller", value: "camunda.io/cloudnative-pg" },
              { label: "State", value: "Accepted" },
            ],
          },
          {
            name: "broken",
            specs: [
              { label: "Controller", value: "camunda.io/cloudnative-pg" },
              { label: "State", value: "The settings are missing" },
            ],
          },
        ],
      });
    });

    it("offers every class by name without an Environment", () => {
      expect(optionIn(undefined).choices?.items.map((i) => i.name)).toEqual([
        "broken",
        "cloudnative-pg",
        "unserved",
      ]);
    });

    it.each([
      ["lists no class", []],
      ["has no class list", undefined],
      ["names only unknown classes", ["x"]],
    ])("disables the option when the Environment %s", (_, classes) => {
      expect(optionIn(pgEnvironment(classes)).disabledReason).toBe(
        "No DatabaseServerClass is offered",
      );
    });

    it("gives the overrides the size offers of each class, and retention", () => {
      expect(optionIn(undefined).serverSize).toEqual({
        parameter: "overrides",
        classParameter: "class",
        retention: true,
        environment: {},
        covers: [],
        offers: { "cloudnative-pg": [SMALL_SIZE], broken: [], unserved: [] },
      });
    });

    it("gives the size values of the policy, the parameters that they cover, and a class that the policy fixes", () => {
      const sized = builtin("database-server", {
        parameters: {
          ...SERVER_SCHEMA,
          properties: {
            ...SERVER_SCHEMA.properties,
            size: { type: "object" },
            instances: { type: "integer" },
            storageSize: { type: "string" },
          },
        },
        parameterValues: {
          size: { resources: { requests: { cpu: "1" } } },
          storageSize: "10Gi",
        },
      });
      const env = environment({
        sections: { "secondary-storage": { allowed: ["database-server"] } },
        databaseServerClasses: ["cloudnative-pg"],
        parameters: {
          "database-server": {
            class: { value: "cloudnative-pg" },
            overrides: { claimEditable: true },
            storageSize: { value: "20Gi" },
          },
        },
      });
      const option = builtinOption(optionOf(sized, env), [sized], {
        environment: env,
        objects: { DatabaseServerClass: CLASSES },
      });
      expect(option.serverSize).toMatchObject({
        lockedClass: "cloudnative-pg",
        environment: {
          size: { resources: { requests: { cpu: "1" } } },
          storageSize: "20Gi",
        },
        covers: ["size", "instances", "storageSize"],
      });
    });

    it("keys the size offers by the choice names of an allowed class list", () => {
      const env = environment({
        sections: { "secondary-storage": { allowed: ["database-server"] } },
        databaseServerClasses: ["cloudnative-pg"],
        parameters: {
          "database-server": {
            class: {
              claimEditable: true,
              allowed: [
                { name: "fast", label: "Fast", value: "cloudnative-pg" },
              ],
            },
            overrides: { claimEditable: true },
          },
        },
      });
      expect(optionIn(env).serverSize?.offers).toEqual({
        fast: [SMALL_SIZE],
      });
    });

    it("gives no retention to an overrides schema without retentionDays", () => {
      const plane = builtin("management-database-server", {
        parameters: {
          type: "object",
          properties: {
            class: { type: "string" },
            overrides: {
              type: "object",
              properties: { storageSize: { type: "string" } },
            },
          },
        },
        claimEditable: ["class", "overrides"],
      });
      const option = builtinOption(optionOf(plane, undefined), [plane], {
        environment: undefined,
        objects: { DatabaseServerClass: CLASSES },
      });
      expect(option.serverSize?.retention).toBe(false);
    });

    it("gives no size values while the overrides are locked", () => {
      const locked = builtin("database-server", {
        parameters: SERVER_SCHEMA,
        claimEditable: ["class"],
      });
      expect(
        builtinOption(optionOf(locked, undefined), [locked], {
          environment: undefined,
          objects: { DatabaseServerClass: CLASSES },
        }).serverSize,
      ).toBeUndefined();
    });
  });

  describe("of a built-in search server", () => {
    const search = builtin("search-server", {
      parameters: SEARCH_SERVER_SCHEMA,
      claimEditable: ["class", "overrides"],
    });
    const optionIn = (
      env: Environment | undefined,
      objects: BuiltinContext["objects"],
    ) =>
      builtinOption(optionOf(search, env), [search], {
        environment: env,
        objects,
      });
    const ECK_FACTS = [
      { label: "Controller", value: "camunda.io/eck" },
      { label: "State", value: "Accepted" },
    ];

    it("search-server offers the loaded classes of spec.searchServerClasses in list order", () => {
      const option = optionIn(searchEnvironment(["large", "eck"]), {
        SearchServerClass: [searchClass("eck"), searchClass("large")],
      });

      expect(option.choices).toEqual({
        parameter: "class",
        items: [
          { name: "large", specs: ECK_FACTS },
          { name: "eck", specs: ECK_FACTS },
        ],
      });
      expect(option.disabledReason).toBeUndefined();
    });

    it("search-server leaves out a listed class with no loaded object", () => {
      const option = optionIn(searchEnvironment(["eck", "gone"]), {
        SearchServerClass: [searchClass("eck")],
      });

      expect(option.choices?.items.map((i) => i.name)).toEqual(["eck"]);
    });

    it("search-server without an Environment offers every loaded class by name", () => {
      const option = optionIn(undefined, {
        SearchServerClass: [searchClass("large"), searchClass("eck")],
      });

      expect(option.choices?.items.map((i) => i.name)).toEqual([
        "eck",
        "large",
      ]);
    });

    it("search-server is disabled when no listed class is loaded", () => {
      const option = optionIn(searchEnvironment(["gone"]), {
        SearchServerClass: [searchClass("eck")],
      });

      expect(option.disabledReason).toBe("No SearchServerClass is offered");
    });

    it("search-server keys the size offers by the choice names of an allowed class list", () => {
      const env = environment({
        sections: { "secondary-storage": { allowed: ["search-server"] } },
        searchServerClasses: ["eck"],
        parameters: {
          "search-server": {
            class: {
              claimEditable: true,
              allowed: [{ name: "fast", label: "Fast", value: "eck" }],
            },
            overrides: { claimEditable: true },
          },
        },
      });
      const option = optionIn(env, {
        SearchServerClass: [searchClass("eck", [SMALL_SIZE])],
      });

      expect(option.serverSize?.offers).toEqual({ fast: [SMALL_SIZE] });
    });

    it("search-server gets the size offers of SearchServerClass", () => {
      const option = optionIn(undefined, {
        SearchServerClass: [searchClass("eck", [SMALL_SIZE, LARGE_SIZE])],
        DatabaseServerClass: [dbClass("eck", { sizes: [OTHER_SIZE] })],
      });

      expect(option.serverSize).toEqual({
        parameter: "overrides",
        classParameter: "class",
        retention: false,
        environment: {},
        covers: ["size", "instances", "storageSize"],
        offers: { eck: [SMALL_SIZE, LARGE_SIZE] },
      });
    });
  });

  it("database-server reads no size offer of a SearchServerClass", () => {
    const pg = builtin("database-server", {
      parameters: SERVER_SCHEMA,
      claimEditable: ["class", "overrides"],
    });

    const option = builtinOption(optionOf(pg, undefined), [pg], {
      environment: undefined,
      objects: {
        DatabaseServerClass: [dbClass("eck", { sizes: [SMALL_SIZE] })],
        SearchServerClass: [searchClass("eck", [LARGE_SIZE])],
      },
    });

    expect(option.serverSize?.offers).toEqual({ eck: [SMALL_SIZE] });
  });

  it("keeps a locked preset as it is", () => {
    const es = builtin("elasticsearch");
    const option = optionOf(es, undefined);

    const decorated = builtinOption(option, [es], ctx(undefined));

    expect(decorated.choices).toBeUndefined();
    expect(decorated.parameters.find((r) => r.name === "preset")).toEqual(
      option.parameters.find((r) => r.name === "preset"),
    );
  });

  it("keeps the allowed list that the Environment gives a preset", () => {
    const es = builtin("elasticsearch");
    const env = editablePreset(
      { presets: { elasticsearchCluster: ["small"] } },
      {
        claimEditable: true,
        allowed: [{ name: "tiny", label: "Tiny", value: "small" }],
      },
    );
    const option = optionOf(es, env);

    const decorated = builtinOption(option, [es], ctx(env));

    expect(decorated.choices).toBeUndefined();
    expect(decorated.parameters.find((r) => r.name === "preset")).toEqual(
      option.parameters.find((r) => r.name === "preset"),
    );
  });

  it.each([
    ["lists no preset", { presets: { elasticsearchCluster: [] } }],
    ["has no preset list", {}],
    [
      "names only unknown presets",
      { presets: { elasticsearchCluster: ["x"] } },
    ],
  ])(
    "disables the option when the Environment %s",
    (_, extra: Partial<Environment["spec"]>) => {
      const es = builtin("elasticsearch");
      const env = editablePreset(extra);

      const option = builtinOption(optionOf(es, env), [es], ctx(env));

      expect(option.disabledReason).toBe(
        "No ElasticsearchClusterPreset is offered",
      );
    },
  );

  it("lists the config objects of the namespace for a claim-editable name", () => {
    const existing = builtin("existing-search", {
      claimEditable: ["name"],
      parameters: {
        type: "object",
        properties: { name: { type: "string", title: "Name" } },
      },
    });

    const option = builtinOption(
      optionOf(existing, undefined),
      [existing],
      ctx(undefined, "team-a"),
    );

    expect(option.parameters).toEqual([
      expect.objectContaining({
        name: "name",
        claimEditable: true,
        allowed: [{ name: "shared", label: "shared" }],
      }),
    ]);
    expect(option.disabledReason).toBeUndefined();
  });

  it("disables the option when the namespace has no object of the kind", () => {
    const existing = builtin("existing-search", {
      claimEditable: ["name"],
    });

    const option = builtinOption(
      optionOf(existing, undefined),
      [existing],
      ctx(undefined, "team-c"),
    );

    expect(option.disabledReason).toBe("No SearchConfig in team-c");
  });

  it("lists the DatabaseConfig objects of the namespace for the name of an existing database", () => {
    const existing = builtin("existing-database", {
      claimEditable: ["name"],
      parameters: {
        type: "object",
        properties: { name: { type: "string", title: "Name" } },
      },
    });

    const option = builtinOption(
      optionOf(existing, undefined),
      [existing],
      ctx(undefined, "team-a"),
    );

    expect(option.parameters).toEqual([
      expect.objectContaining({
        name: "name",
        allowed: [{ name: "orders-db", label: "orders-db" }],
      }),
    ]);
    expect(
      builtinOption(
        optionOf(existing, undefined),
        [existing],
        ctx(undefined, "team-b"),
      ).disabledReason,
    ).toBe("No DatabaseConfig in team-b");
  });

  it("gives a config parameter no list without a namespace", () => {
    const existing = builtin("existing-search", {
      claimEditable: ["name"],
    });
    const option = optionOf(existing, undefined);

    const decorated = builtinOption(option, [existing], ctx(undefined));

    expect(decorated).toEqual(option);
  });

  it("keeps the reason of an option that is disabled already", () => {
    const existing = builtin("existing-search", {
      claimEditable: ["name"],
    });
    const option = {
      ...optionOf(existing, undefined),
      disabledReason: "Unavailable right now",
    };

    expect(
      builtinOption(option, [existing], ctx(undefined, "team-c"))
        .disabledReason,
    ).toBe("Unavailable right now");
  });

  it("changes no option of a registration that another controller serves", () => {
    const foreign = builtin("elasticsearch", {
      controller: { name: "someone-else", version: "1.0.0" },
      claimEditable: ["preset"],
    });
    const option = optionOf(foreign, undefined);

    expect(builtinOption(option, [foreign], ctx(undefined))).toBe(option);
  });

  it("hides databases of the built-in management database server", () => {
    const server = builtin("management-database-server", {
      parameters: {
        type: "object",
        properties: {
          class: { type: "string" },
          version: { type: "string" },
          databases: { type: "array" },
        },
      },
    });

    const option = builtinOption(
      optionOf(server, undefined),
      [server],
      ctx(undefined),
    );

    expect(option.parameters.map((r) => r.name)).toEqual(["class", "version"]);
  });
});

describe("bucketNote", () => {
  const BUCKET = [{ section: "backup-storage", registration: "s3" }];
  const objects = {
    ElasticsearchClusterPreset: [
      esPreset("with-snapshots", { snapshotStorageRef: "preset-bucket" }),
      esPreset("no-snapshots", { replicas: 1 }),
    ],
  };
  const locked = (registration: string, preset: string): BuiltinContext => ({
    environment: environment({
      parameters: { [registration]: { preset: { value: preset } } },
    }),
    objects,
  });
  const es = builtin("elasticsearch");
  const pg = builtin("database-server");

  it.each([
    ["with-snapshots", BUCKET, "Snapshots: From Backup storage"],
    ["no-snapshots", BUCKET, "Snapshots: From Backup storage"],
    ["with-snapshots", [], "Snapshots: From the preset"],
    ["no-snapshots", [], "Snapshots: No snapshots"],
  ])(
    "says the snapshot bucket of Elasticsearch with preset %s and backup storage %j",
    (preset, selections, note) => {
      expect(
        bucketNote(es, selections, SECTIONS, locked("elasticsearch", preset)),
      ).toBe(note);
    },
  );

  it.each([
    [BUCKET, "Archive: From Backup storage"],
    [[], "Archive: No archive"],
  ])(
    "says the archive bucket of PostgreSQL with backup storage %j",
    (selections, note) => {
      expect(
        bucketNote(pg, selections, SECTIONS, {
          environment: undefined,
          objects,
        }),
      ).toBe(note);
    },
  );

  it("says From Backup storage for Elasticsearch whose preset is not known", () => {
    expect(
      bucketNote(es, BUCKET, SECTIONS, { environment: undefined, objects }),
    ).toBe("Snapshots: From Backup storage");
  });

  it("gives no line for Elasticsearch without backup storage while the preset is not known", () => {
    expect(
      bucketNote(es, [], SECTIONS, { environment: undefined, objects }),
    ).toBeUndefined();
  });

  it("gives no line for a preset that does not exist", () => {
    expect(
      bucketNote(es, [], SECTIONS, locked("elasticsearch", "gone")),
    ).toBeUndefined();
  });

  it("reads the preset that the claim picks when the preset is claim-editable", () => {
    const context = {
      environment: environment({
        parameters: {
          elasticsearch: {
            preset: { claimEditable: true, value: "no-snapshots" },
          },
        },
      }),
      objects,
    };
    const picked = {
      section: "secondary-storage",
      registration: "elasticsearch",
      parameters: { preset: "with-snapshots" },
    };

    expect(bucketNote(es, [picked], SECTIONS, context)).toBe(
      "Snapshots: From the preset",
    );
  });

  it("ignores the pick of a locked preset", () => {
    const picked = {
      section: "secondary-storage",
      registration: "elasticsearch",
      parameters: { preset: "with-snapshots" },
    };

    expect(
      bucketNote(
        es,
        [picked],
        SECTIONS,
        locked("elasticsearch", "no-snapshots"),
      ),
    ).toBe("Snapshots: No snapshots");
  });

  it("gives nothing for a registration without a bucket entry", () => {
    expect(
      bucketNote(builtin("existing-search"), [], SECTIONS, {
        environment: undefined,
        objects,
      }),
    ).toBeUndefined();
  });

  it("gives nothing for a registration that another controller serves", () => {
    expect(
      bucketNote(
        builtin("elasticsearch", {
          controller: { name: "someone-else", version: "1.0.0" },
        }),
        BUCKET,
        SECTIONS,
        locked("elasticsearch", "with-snapshots"),
      ),
    ).toBeUndefined();
  });
});
