import { describe, expect, it } from "vitest";
import type { Environment } from "@/generated/crds/environment";
import type {
  PluginRegistration,
  PluginRegistrationSpec,
} from "@/generated/crds/pluginregistration";
import type { PluginSection } from "@/generated/crds/pluginsection";
import type { SearchConfig } from "@/generated/crds/searchconfig";
import type { SearchServerClass } from "@/generated/crds/searchserverclass";
import type { ClusterDraft } from "./draft";
import {
  type StorageData,
  clusterDeletion,
  draftAccessPatterns,
  storageErrors,
  storageSummary,
  storageViews,
} from "./storage";

function section(
  name: string,
  label: string,
  spec: Partial<PluginSection["spec"]> = {},
): PluginSection {
  return {
    apiVersion: "plugins.camunda.io/v1alpha1",
    kind: "PluginSection",
    metadata: { name },
    spec: {
      appliesTo: ["CamundaClusterClaim"],
      label,
      selection: "One",
      ...spec,
    },
  };
}

function registration(
  name: string,
  spec: Partial<PluginRegistrationSpec> = {},
): PluginRegistration {
  return {
    apiVersion: "plugins.camunda.io/v1alpha1",
    kind: "PluginRegistration",
    metadata: { name },
    spec: {
      sections: ["access"],
      mode: "Optional",
      label: name,
      deletionPolicies: ["Delete"],
      serviceAccount: { name, namespace: "plugins" },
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

const SECTIONS = [
  section("volume-encryption", "Volume encryption", {
    order: 30,
    emptyOptionLabel: "Unencrypted volumes",
  }),
  section("encryption-key", "Encryption key", {
    order: 20,
    emptyOptionLabel: "No key",
  }),
  section("access", "Access", { order: 60, emptyOptionLabel: "No access" }),
  section("secondary-storage", "Secondary storage", { order: 50 }),
  section("backup-storage", "Backup storage", { order: 50 }),
  section("management-database", "Databases", {
    order: 10,
    appliesTo: ["CamundaManagementClusterClaim"],
  }),
];

const REGISTRATIONS = [
  registration("kms", { sections: ["encryption-key"] }),
  registration("ebs", {
    sections: ["volume-encryption"],
    inputs: [{ name: "keyRef", from: "encryption-key/keyRef", required: true }],
  }),
  registration("gateway", {
    mode: "Default",
    parameterValues: { hostnamePattern: "{name}.{namespace}.example.com" },
  }),
  registration("internal", {
    parameterValues: {
      hostnamePattern: "{name}.{namespace}.internal.example.com",
    },
  }),
  registration("existing-search", {
    sections: ["secondary-storage"],
    controller: { name: "camunda-operator", version: "0.0.0" },
    claimEditable: ["name"],
    parameters: {
      type: "object",
      properties: { name: { type: "string", title: "Name" } },
    },
  }),
];

function config(name: string, namespace: string): SearchConfig {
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

const DATA: StorageData = {
  environment: undefined,
  sections: SECTIONS,
  registrations: REGISTRATIONS,
  objects: {
    SearchConfig: [config("shared", "team-a"), config("x", "b")],
  },
};

function draftWith(storage?: ClusterDraft["storage"]): ClusterDraft {
  return {
    namespace: { kind: "existing", name: "team-a" },
    claim: { metadata: { name: "c1" }, spec: { presetRef: "small" } },
    ...(storage && { storage }),
  };
}

const viewNamed = (draft: ClusterDraft, name: string, data = DATA) =>
  storageViews(draft, data).find((v) => v.name === name)!;

describe("storageViews", () => {
  it("shows the sections of a cluster claim by order, then name", () => {
    expect(storageViews(draftWith(), DATA).map((v) => v.name)).toEqual([
      "encryption-key",
      "volume-encryption",
      "backup-storage",
      "secondary-storage",
      "access",
    ]);
  });

  it("disables an option whose input section has no selection in the draft", () => {
    expect(
      viewNamed(draftWith(), "volume-encryption").options[0].disabledReason,
    ).toBe("Needs an encryption key");
    expect(
      viewNamed(
        draftWith({
          "encryption-key": [
            { section: "encryption-key", registration: "kms" },
          ],
        }),
        "volume-encryption",
      ).options[0].disabledReason,
    ).toBeUndefined();
  });

  it("enables a default whose input section has an enabled default that the step has not reported yet", () => {
    const defaults = {
      ...DATA,
      environment: {
        apiVersion: "fleet.camunda.io/v1alpha1",
        kind: "Environment",
        metadata: { name: "prod" },
        spec: {
          sections: {
            "encryption-key": { allowed: ["kms"], default: "kms" },
            "volume-encryption": { allowed: ["ebs"], default: "ebs" },
          },
        },
      } satisfies Environment,
    };

    expect(
      viewNamed(draftWith(), "volume-encryption", defaults).options[0]
        .disabledReason,
    ).toBeUndefined();
    expect(
      viewNamed(
        draftWith({ "encryption-key": [] }),
        "volume-encryption",
        defaults,
      ).options[0].disabledReason,
    ).toBe("Needs an encryption key");
  });

  it("decorates a built-in option in the namespace of the draft", () => {
    const [option] = viewNamed(draftWith(), "secondary-storage").options;

    expect(option.parameters[0]).toMatchObject({
      name: "name",
      allowed: [{ name: "shared", label: "shared" }],
    });
  });

  it("shows a registration that is not ready as disabled", () => {
    const data = {
      ...DATA,
      registrations: [
        ...REGISTRATIONS.filter((r) => r.metadata.name !== "internal"),
        {
          ...registration("internal"),
          status: {
            conditions: [
              {
                type: "Accepted",
                status: "True" as const,
                reason: "Test",
                message: "",
                lastTransitionTime: "2026-11-10T00:00:00Z",
              },
            ],
          },
        },
      ],
    };

    expect(
      viewNamed(draftWith(), "access", data).options.map((o) => [
        o.registration,
        o.disabledReason,
      ]),
    ).toEqual([
      ["gateway", undefined],
      ["internal", "Unavailable right now"],
    ]);
  });
});

describe("storageErrors", () => {
  const required: Environment = {
    apiVersion: "fleet.camunda.io/v1alpha1",
    kind: "Environment",
    metadata: { name: "prod" },
    spec: {
      sections: {
        "secondary-storage": {
          allowed: ["existing-search"],
          required: true,
        },
        "volume-encryption": { allowed: ["ebs"] },
      },
    },
  };
  const data = { ...DATA, environment: required };
  const errorsOf = (
    draft: ClusterDraft,
    cardErrors: Parameters<typeof storageErrors>[2] = {},
    conflicts: string[] = [],
  ) => storageErrors(draft, data, cardErrors, conflicts);

  it("asks for an option in a required section", () => {
    expect(errorsOf(draftWith({ "secondary-storage": [] }))).toEqual([
      "Choose an option for Secondary storage.",
    ]);
  });

  it("asks for an option in a required section that the step has not reported yet", () => {
    expect(errorsOf(draftWith())).toEqual([
      "Choose an option for Secondary storage.",
    ]);
  });

  const withDefault = {
    ...data,
    environment: {
      ...required,
      spec: {
        sections: {
          "secondary-storage": {
            allowed: ["existing-search"],
            default: "existing-search",
            required: true,
          },
        },
      },
    },
  };

  it("counts the default of a required section before the step showed any section", () => {
    expect(storageErrors(draftWith(), withDefault, {}, [])).toEqual([]);
  });

  it("refuses a required section with a default that appeared after the step, because the claim carries no pick of it", () => {
    const draft = draftWith({ "volume-encryption": [] });

    expect(storageErrors(draft, withDefault, {}, [])).toEqual([
      'section "secondary-storage" is required, and the claim selects nothing in it',
    ]);
  });

  it("asks for another option when the picked one is disabled now", () => {
    const draft = draftWith({
      "secondary-storage": [
        {
          section: "secondary-storage",
          registration: "existing-search",
        },
      ],
      "volume-encryption": [
        { section: "volume-encryption", registration: "ebs" },
      ],
    });

    expect(errorsOf(draft)).toEqual([
      "Choose another option for Volume encryption.",
    ]);
  });

  it("asks for another option when the picked one is gone", () => {
    const draft = draftWith({
      "secondary-storage": [
        { section: "secondary-storage", registration: "removed" },
      ],
    });

    expect(errorsOf(draft)).toEqual([
      "Choose another option for Secondary storage.",
    ]);
  });

  it("asks to fix the settings of a section whose card reports a field error", () => {
    const draft = draftWith({
      "secondary-storage": [
        {
          section: "secondary-storage",
          registration: "existing-search",
        },
      ],
    });

    expect(
      errorsOf(draft, {
        "secondary-storage": [
          { path: "existing-search/name", message: "is required" },
          { path: "existing-search/name", message: "too long" },
        ],
      }),
    ).toEqual(["Fix the Secondary storage settings."]);
  });

  it("does not repeat the required error that the card also reports", () => {
    expect(
      errorsOf(draftWith({ "secondary-storage": [] }), {
        "secondary-storage": [
          { path: "secondary-storage", message: "Choose an option" },
        ],
      }),
    ).toEqual(["Choose an option for Secondary storage."]);
  });

  it("asks for another option for a pick of a section that step 2 no longer shows", () => {
    expect(
      errorsOf(
        draftWith({
          "secondary-storage": [],
          gone: [{ section: "gone", registration: "x" }],
          "also-gone": [],
        }),
      ),
    ).toEqual([
      "Choose an option for Secondary storage.",
      "Choose another option for gone.",
    ]);
  });

  it("appends the host conflicts", () => {
    expect(
      errorsOf(draftWith({ "secondary-storage": [] }), {}, [
        "The host is taken",
      ]),
    ).toEqual(["Choose an option for Secondary storage.", "The host is taken"]);
  });

  it("storageErrors refuses a long claim name with search-server", () => {
    const searchServer = registration("search-server", {
      sections: ["secondary-storage"],
      controller: { name: "camunda-operator", version: "0.0.0" },
    });
    const draft: ClusterDraft = {
      ...draftWith({
        "secondary-storage": [
          { section: "secondary-storage", registration: "search-server" },
        ],
      }),
      claim: { metadata: { name: "a".repeat(30) }, spec: {} },
    };

    expect(
      storageErrors(
        draft,
        { ...DATA, registrations: [...REGISTRATIONS, searchServer] },
        {},
        [],
      ),
    ).toEqual([
      `The claim name "${"a".repeat(30)}" has 30 characters, and search-server allows at most 29, because the SearchServer "${"a".repeat(30)}-search" has a limit of 36 characters.`,
    ]);
  });

  it("gives no error for a complete draft", () => {
    expect(
      errorsOf(
        draftWith({
          "secondary-storage": [
            {
              section: "secondary-storage",
              registration: "existing-search",
            },
          ],
        }),
      ),
    ).toEqual([]);
  });
});

describe("storageErrors and a live list that changed after the pick", () => {
  const builtin = { name: "camunda-operator", version: "0.0.0" };
  const searchServer = registration("search-server", {
    sections: ["secondary-storage"],
    label: "New search server",
    controller: builtin,
    parameters: {
      type: "object",
      required: ["class", "releaseRef"],
      properties: {
        class: { type: "string", minLength: 1, title: "Class" },
        releaseRef: { type: "string", minLength: 1, title: "Release" },
        overrides: {
          type: "object",
          properties: { instances: { type: "integer", minimum: 1 } },
        },
      },
    },
  });
  const existing = registration("existing-search", {
    sections: ["secondary-storage"],
    label: "Existing search engine",
    controller: builtin,
    parameters: {
      type: "object",
      required: ["name"],
      properties: { name: { type: "string", minLength: 1, title: "Name" } },
    },
  });
  const environment = (spec: Partial<Environment["spec"]>): Environment => ({
    apiVersion: "fleet.camunda.io/v1alpha1",
    kind: "Environment",
    metadata: { name: "prod" },
    spec: {
      releases: { allowed: ["r1"], default: "r1" },
      sections: {
        "secondary-storage": {
          allowed: ["search-server", "existing-search"],
        },
      },
      ...spec,
    },
  });
  const searchClass = (name: string) =>
    ({
      metadata: { name },
      spec: { controller: "camunda.io/eck" },
    }) as SearchServerClass;
  const dataOf = (
    spec: Partial<Environment["spec"]>,
    objects: StorageData["objects"],
  ): StorageData => ({
    environment: environment(spec),
    sections: [section("secondary-storage", "Secondary storage")],
    registrations: [searchServer, existing],
    objects,
  });
  const picking = (registration: string, parameters: Record<string, unknown>) =>
    draftWith({
      "secondary-storage": [
        { section: "secondary-storage", registration, parameters },
      ],
    });
  const named = {
    parameters: {
      "existing-search": { name: { claimEditable: true } },
    },
  };

  it("refuses a picked SearchConfig that is gone while another one is left, and names it", () => {
    const draft = picking("existing-search", { name: "orders" });

    expect(
      storageErrors(
        draft,
        dataOf(named, {
          SearchConfig: [config("orders", "team-a")],
        }),
        {},
        [],
      ),
    ).toEqual([]);
    expect(
      storageErrors(
        draft,
        dataOf(named, {
          SearchConfig: [config("other", "team-a")],
        }),
        {},
        [],
      ),
    ).toEqual([
      "orders is not available for Name of Existing search engine. Choose another.",
    ]);
  });

  it("refuses a picked SearchConfig that is gone with the last one, and names it", () => {
    expect(
      storageErrors(
        picking("existing-search", { name: "orders" }),
        dataOf(named, { SearchConfig: [] }),
        {},
        [],
      ),
    ).toEqual([
      "Choose another option for Secondary storage.",
      "orders is not available for Name of Existing search engine. Choose another.",
    ]);
  });

  it("refuses a SearchConfig that an allowed name of the Environment gives once it is gone", () => {
    const alias = {
      parameters: {
        "existing-search": {
          name: {
            claimEditable: true,
            allowed: [{ name: "fast", label: "Fast", value: "orders" }],
          },
        },
      },
    };
    const draft = picking("existing-search", { name: "fast" });

    expect(
      storageErrors(
        draft,
        dataOf(alias, { SearchConfig: [config("orders", "team-a")] }),
        {},
        [],
      ),
    ).toEqual([]);
    expect(
      storageErrors(
        draft,
        dataOf(alias, { SearchConfig: [config("other", "team-a")] }),
        {},
        [],
      ),
    ).toEqual(["Pick another SearchConfig for Name. orders is not in team-a."]);
  });

  it("refuses a class that an allowed name of the Environment gives once the Environment no longer lists it", () => {
    const withClasses = (listed: string[]) =>
      dataOf(
        {
          searchServerClasses: listed,
          parameters: {
            "search-server": {
              class: {
                claimEditable: true,
                allowed: [
                  { name: "small-option", label: "Small", value: "small" },
                ],
              },
            },
          },
        },
        { SearchServerClass: [searchClass("small"), searchClass("large")] },
      );
    const draft = picking("search-server", { class: "small-option" });

    expect(
      storageErrors(draft, withClasses(["small", "large"]), {}, []),
    ).toEqual([]);
    expect(storageErrors(draft, withClasses(["large"]), {}, [])).toEqual([
      'SearchServerClass "small" is not in spec.searchServerClasses of Environment "prod"',
    ]);
  });

  it("refuses a class that an allowed name of the Environment gives once the class is deleted", () => {
    const data = (classes: SearchServerClass[]) =>
      dataOf(
        {
          searchServerClasses: ["small", "large"],
          parameters: {
            "search-server": {
              class: {
                claimEditable: true,
                allowed: [
                  { name: "small-option", label: "Small", value: "small" },
                ],
              },
            },
          },
        },
        { SearchServerClass: classes },
      );
    const draft = picking("search-server", { class: "small-option" });

    expect(
      storageErrors(
        draft,
        data([searchClass("small"), searchClass("large")]),
        {},
        [],
      ),
    ).toEqual([]);
    expect(storageErrors(draft, data([searchClass("large")]), {}, [])).toEqual([
      "Pick another SearchServerClass for Class. small does not exist.",
    ]);
  });

  it("leaves the release to a later step while no release is known, and still checks each editable value", () => {
    const schema = searchServer.spec.parameters as {
      properties: Record<string, unknown>;
    };
    const constrained = {
      ...searchServer,
      spec: {
        ...searchServer.spec,
        parameters: {
          ...schema,
          properties: {
            ...schema.properties,
            releaseRef: { type: "string", enum: ["camunda-8-9"] },
          },
        },
      },
    } as PluginRegistration;
    const dataWith = (releases: Environment["spec"]["releases"]) => ({
      ...dataOf(
        {
          releases,
          searchServerClasses: ["small"],
          parameters: {
            "search-server": {
              class: { claimEditable: true },
              overrides: { claimEditable: true },
            },
          },
        },
        { SearchServerClass: [searchClass("small")] },
      ),
      registrations: [constrained, existing],
    });
    const unknown = dataWith({ allowed: ["camunda-8-9"] });
    const known = dataWith({
      allowed: ["camunda-8-9"],
      default: "camunda-8-9",
    });
    const withInstances = (instances: number) =>
      picking("search-server", { class: "small", overrides: { instances } });

    expect(storageErrors(withInstances(1), unknown, {}, [])).toEqual([]);
    for (const data of [unknown, known]) {
      expect(storageErrors(withInstances(0), data, {}, [])).toEqual([
        "Fix the overrides of New search server.",
      ]);
    }
  });

  it("refuses a locked policy value that the schema of its registration refuses", () => {
    const locked = (instances: number) =>
      dataOf(
        {
          searchServerClasses: ["small"],
          parameters: {
            "search-server": {
              class: { value: "small" },
              overrides: { value: { instances } },
            },
          },
        },
        { SearchServerClass: [searchClass("small")] },
      );
    const draft = picking("search-server", {});

    expect(storageErrors(draft, locked(1), {}, [])).toEqual([]);
    expect(storageErrors(draft, locked(0), {}, [])).toEqual([
      expect.stringMatching(
        /^The policy gives New search server a value that its schema refuses: .+\. Pick another option, or ask your admin to change the policy of the Environment\.$/,
      ),
    ]);
  });
});

describe("draftAccessPatterns", () => {
  it("takes the default option before step 2 showed the access section", () => {
    expect(draftAccessPatterns(draftWith(), DATA)).toEqual({
      hostnamePattern: "{name}.{namespace}.example.com",
    });
  });

  it("takes the picked option after", () => {
    expect(
      draftAccessPatterns(
        draftWith({
          access: [{ section: "access", registration: "internal" }],
        }),
        DATA,
      ),
    ).toEqual({ hostnamePattern: "{name}.{namespace}.internal.example.com" });
  });

  it("gives none for the picked empty option", () => {
    expect(
      draftAccessPatterns(draftWith({ access: [] }), DATA),
    ).toBeUndefined();
  });

  it("gives none for a picked option whose registration is gone", () => {
    expect(
      draftAccessPatterns(
        draftWith({ access: [{ section: "access", registration: "removed" }] }),
        DATA,
      ),
    ).toBeUndefined();
  });
});

describe("clusterDeletion", () => {
  const keeping = (name: string, sections: string[]) =>
    registration(name, { sections, deletionPolicies: ["Delete", "Orphan"] });
  const data: StorageData = {
    environment: undefined,
    sections: SECTIONS,
    registrations: [
      keeping("s3", ["backup-storage"]),
      registration("ephemeral", {
        sections: ["backup-storage"],
        label: "Ephemeral bucket",
      }),
      keeping("internal", ["access"]),
    ],
    objects: {},
  };
  const withEnvironment = (
    deletionPolicy?: "Delete" | "Orphan",
    backupDefault?: string,
  ): StorageData => ({
    ...data,
    environment: {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "Environment",
      metadata: { name: "prod" },
      spec: {
        sections: {
          "backup-storage": {
            allowed: ["s3", "ephemeral"],
            ...(backupDefault && { default: backupDefault }),
          },
          access: { allowed: ["internal"] },
        },
        ...(deletionPolicy && { deletionPolicy }),
      },
    } satisfies Environment,
  });
  const picking = (
    backup: string,
    policy?: "Delete" | "Orphan",
  ): ClusterDraft => ({
    ...draftWith({
      "backup-storage": [{ section: "backup-storage", registration: backup }],
      access: [{ section: "access", registration: "internal" }],
    }),
    ...(policy && {
      claim: {
        metadata: { name: "c1" },
        spec: { presetRef: "small", deletionPolicy: policy },
      },
    }),
  });

  it("does not offer Keep when checkDeletionPolicy refuses Orphan", () => {
    const choice = clusterDeletion(picking("ephemeral"), data);

    expect(choice.keepAllowed).toBe(false);
    expect(choice.alwaysDeleted).toEqual([
      { section: "backup-storage", label: "Ephemeral bucket (Backup storage)" },
    ]);
  });

  it("offers Keep when every registration supports Orphan", () => {
    const choice = clusterDeletion(picking("s3"), data);

    expect(choice.keepAllowed).toBe(true);
    expect(choice.alwaysDeleted).toEqual([]);
  });

  it("does not offer Keep for a default that the step has not reported yet", () => {
    expect(
      clusterDeletion(draftWith(), withEnvironment(undefined, "ephemeral"))
        .keepAllowed,
    ).toBe(false);
  });

  it("offers Keep for the picked empty option", () => {
    expect(
      clusterDeletion(draftWith({ "backup-storage": [], access: [] }), data)
        .keepAllowed,
    ).toBe(true);
  });

  it("takes Delete as the default without an Environment", () => {
    expect(clusterDeletion(picking("s3"), data)).toMatchObject({
      defaultPolicy: "Delete",
      policy: "Delete",
    });
  });

  it("takes Delete as the default of an Environment that sets none", () => {
    expect(
      clusterDeletion(picking("s3"), withEnvironment()).defaultPolicy,
    ).toBe("Delete");
  });

  it("takes the deletion default of the Environment", () => {
    expect(
      clusterDeletion(picking("s3"), withEnvironment("Orphan")),
    ).toMatchObject({ defaultPolicy: "Orphan", policy: "Orphan" });
  });

  it("takes the pick of the draft over the default", () => {
    expect(
      clusterDeletion(picking("s3", "Delete"), withEnvironment("Orphan"))
        .policy,
    ).toBe("Delete");
  });

  it("falls back to Delete when the default keeps and a pick cannot", () => {
    expect(
      clusterDeletion(picking("ephemeral"), withEnvironment("Orphan")),
    ).toMatchObject({ defaultPolicy: "Orphan", policy: "Delete" });
  });

  it("falls back to Delete when the draft keeps and a pick cannot", () => {
    expect(clusterDeletion(picking("ephemeral", "Orphan"), data).policy).toBe(
      "Delete",
    );
  });
});

describe("storageSummary", () => {
  const builtin = { name: "camunda-operator", version: "0.0.0" };
  const data: StorageData = {
    environment: {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "Environment",
      metadata: { name: "prod" },
      spec: {
        sections: {
          "backup-storage": { allowed: ["s3"] },
          "secondary-storage": {
            allowed: [
              "search-server",
              "database-server",
              "existing-search",
              "existing-database",
              "plugin-store",
            ],
          },
          access: { allowed: ["gateway", "internal"] },
          "connectors-permissions": { allowed: ["aws-connectors-role"] },
        },
        parameters: {
          "existing-search": { name: { claimEditable: true } },
          "existing-database": { name: { claimEditable: true } },
          "aws-connectors-role": {
            managedPolicyArns: {
              value: ["arn:aws:iam::aws:policy/AmazonEC2ReadOnlyAccess"],
            },
            extraPolicyArns: {
              claimEditable: true,
              allowed: [
                {
                  name: "sqs",
                  label: "SQS access",
                  value: "arn:aws:iam::aws:policy/AmazonSQSFullAccess",
                },
                {
                  name: "s3",
                  label: "S3 read",
                  value: "arn:aws:iam::aws:policy/AmazonS3ReadOnlyAccess",
                },
              ],
            },
            roleArn: { claimEditable: true },
          },
        },
      },
    },
    sections: [
      section("backup-storage", "Backup storage", {
        order: 40,
        slot: "backupStorage",
        emptyOptionLabel: "No backups",
      }),
      section("secondary-storage", "Secondary storage", {
        order: 50,
        slot: "secondaryStorage",
        emptyOptionLabel: "None",
      }),
      section("access", "Access", {
        order: 60,
        slot: "externalAccess",
        emptyOptionLabel: "No access",
      }),
      section("connectors-permissions", "Connectors permissions", {
        order: 70,
        slot: "connectorsIdentity",
        emptyOptionLabel: "None",
      }),
    ],
    registrations: [
      registration("s3", { sections: ["backup-storage"] }),
      registration("search-server", {
        sections: ["secondary-storage"],
        controller: builtin,
      }),
      registration("database-server", {
        sections: ["secondary-storage"],
        controller: builtin,
      }),
      registration("existing-search", {
        sections: ["secondary-storage"],
        controller: builtin,
        parameterValues: { name: "shared" },
        parameters: {
          type: "object",
          properties: { name: { type: "string", title: "Name" } },
        },
      }),
      registration("existing-database", {
        sections: ["secondary-storage"],
        controller: builtin,
        parameters: {
          type: "object",
          properties: { name: { type: "string", title: "Name" } },
        },
      }),
      registration("plugin-store", { sections: ["secondary-storage"] }),
      registration("gateway", {
        outputs: [{ key: "externalUrl" }, { key: "optimizeUrl" }],
      }),
      registration("internal", { outputs: [{ key: "externalUrl" }] }),
      registration("aws-connectors-role", {
        sections: ["connectors-permissions"],
        label: "Role for each cluster",
      }),
    ],
    objects: {
      SearchConfig: [
        config("shared", "team-a"),
        config("other", "team-a"),
        config("shared", "team-b"),
      ],
    },
  };
  const pick = (
    section: string,
    registration: string,
    parameters?: Record<string, unknown>,
  ) => ({ section, registration, ...(parameters && { parameters }) });
  const summaryOf = (storage: ClusterDraft["storage"]) =>
    storageSummary(
      draftWith({
        "backup-storage": [],
        "secondary-storage": [],
        access: [],
        "connectors-permissions": [],
        ...storage,
      }),
      data,
    );

  it("names the backup storage selection by the slot of its section", () => {
    expect(
      summaryOf({ "backup-storage": [pick("backup-storage", "s3")] })
        .backupStorage,
    ).toEqual(pick("backup-storage", "s3"));
    expect(summaryOf({}).backupStorage).toBeUndefined();
  });

  it("knows the type of the built-in search server and PostgreSQL", () => {
    expect(
      summaryOf({
        "secondary-storage": [pick("secondary-storage", "search-server")],
      }).secondaryStorageType,
    ).toBe("search");
    expect(
      summaryOf({
        "secondary-storage": [pick("secondary-storage", "database-server")],
      }).secondaryStorageType,
    ).toBe("rdbms");
  });

  it("knows the type of the two existing options from the option alone", () => {
    expect(
      summaryOf({
        "secondary-storage": [
          pick("secondary-storage", "existing-search", { name: "other" }),
        ],
      }).secondaryStorageType,
    ).toBe("search");
    expect(
      summaryOf({
        "secondary-storage": [
          pick("secondary-storage", "existing-database", { name: "orders" }),
        ],
      }).secondaryStorageType,
    ).toBe("rdbms");
  });

  it("knows the type of an existing option whose name the policy gives", () => {
    expect(
      summaryOf({
        "secondary-storage": [pick("secondary-storage", "existing-search")],
      }).secondaryStorageType,
    ).toBe("search");
  });

  it("knows the type of an existing option that names a SearchConfig that is not there", () => {
    expect(
      summaryOf({
        "secondary-storage": [
          pick("secondary-storage", "existing-search", { name: "missing" }),
        ],
      }).secondaryStorageType,
    ).toBe("search");
  });

  it("does not know the type of another registration", () => {
    expect(
      summaryOf({
        "secondary-storage": [pick("secondary-storage", "plugin-store")],
      }).secondaryStorageType,
    ).toBeUndefined();
  });

  it("says that an access option gives the Optimize URL when it lists that output", () => {
    expect(summaryOf({ access: [pick("access", "gateway")] }).optimizeUrl).toBe(
      true,
    );
    expect(
      summaryOf({ access: [pick("access", "internal")] }).optimizeUrl,
    ).toBe(false);
    expect(summaryOf({}).optimizeUrl).toBe(false);
  });

  it("lists the slots that the selections fill, in section order", () => {
    expect(
      summaryOf({
        access: [pick("access", "gateway")],
        "backup-storage": [pick("backup-storage", "s3")],
      }).slots,
    ).toEqual(["backupStorage", "externalAccess"]);
  });

  it("lists the picked labels of an allowed list and no ARN", () => {
    const summary = summaryOf({
      "connectors-permissions": [
        pick("connectors-permissions", "aws-connectors-role", {
          extraPolicyArns: ["sqs", "s3"],
        }),
      ],
    });

    expect(summary.picks).toContainEqual({
      section: "connectors-permissions",
      sectionLabel: "Connectors permissions",
      registration: "aws-connectors-role",
      optionLabel: "Role for each cluster",
      values: [{ label: "extraPolicyArns", value: "SQS access, S3 read" }],
    });
    expect(JSON.stringify(summary)).not.toMatch(/arn:aws/);
  });

  it("lists the policy value of an editable parameter that the selection leaves out", () => {
    const withDefault: StorageData = {
      ...data,
      environment: {
        ...data.environment!,
        spec: {
          ...data.environment!.spec,
          parameters: {
            "aws-connectors-role": {
              extraPolicyArns: {
                claimEditable: true,
                value: ["arn:aws:iam::aws:policy/AmazonSQSFullAccess"],
                allowed: [
                  {
                    name: "sqs",
                    label: "SQS access",
                    value: "arn:aws:iam::aws:policy/AmazonSQSFullAccess",
                  },
                ],
              },
            },
          },
        },
      },
    };
    const summary = storageSummary(
      draftWith({
        "connectors-permissions": [
          pick("connectors-permissions", "aws-connectors-role"),
        ],
      }),
      withDefault,
    );

    expect(summary.picks.at(-1)?.values).toEqual([
      { label: "extraPolicyArns", value: "SQS access" },
    ]);
    expect(JSON.stringify(summary)).not.toMatch(/arn:aws/);
  });

  it("shows a policy value that is no name of the allowed list as Set by your admin", () => {
    const outside: StorageData = {
      ...data,
      environment: {
        ...data.environment!,
        spec: {
          ...data.environment!.spec,
          parameters: {
            "aws-connectors-role": {
              extraPolicyArns: {
                claimEditable: true,
                value: "arn:aws:iam::aws:policy/AdministratorAccess",
                allowed: [
                  {
                    name: "sqs",
                    label: "SQS access",
                    value: "arn:aws:iam::aws:policy/AmazonSQSFullAccess",
                  },
                ],
              },
            },
          },
        },
      },
    };
    const summary = storageSummary(
      draftWith({
        "connectors-permissions": [
          pick("connectors-permissions", "aws-connectors-role"),
        ],
      }),
      outside,
    );

    expect(summary.picks.at(-1)?.values).toEqual([
      { label: "extraPolicyArns", value: "Set by your admin" },
    ]);
  });

  describe("an inherited default of a parameter with choices", () => {
    const SQS = "arn:aws:iam::aws:policy/AmazonSQSFullAccess";
    const S3 = "arn:aws:iam::aws:policy/AmazonS3ReadOnlyAccess";
    const shownDefault = (value: unknown) => {
      const withDefault: StorageData = {
        ...data,
        environment: {
          ...data.environment!,
          spec: {
            ...data.environment!.spec,
            parameters: {
              "aws-connectors-role": {
                extraPolicyArns: {
                  claimEditable: true,
                  value,
                  allowed: [
                    { name: "sqs", label: "SQS access", value: SQS },
                    { name: "s3", label: "S3 read", value: S3 },
                  ],
                },
              },
            },
          },
        },
      };
      const summary = storageSummary(
        draftWith({
          "connectors-permissions": [
            pick("connectors-permissions", "aws-connectors-role"),
          ],
        }),
        withDefault,
      );
      return summary.picks.at(-1)?.values;
    };

    it("shows no choice label for a default that equals only the name of a choice", () => {
      expect(shownDefault("sqs")).toEqual([
        { label: "extraPolicyArns", value: "sqs" },
      ]);
    });

    it("shows the choice label for a default that equals the value of a choice", () => {
      expect(shownDefault(SQS)).toEqual([
        { label: "extraPolicyArns", value: "SQS access" },
      ]);
    });

    it("shows each item of a list default that holds no choice value as it is", () => {
      expect(shownDefault(["sqs", "s3"])).toEqual([
        { label: "extraPolicyArns", value: "sqs, s3" },
      ]);
    });

    it("shows the choice labels of a list default and counts the items that match no choice value", () => {
      const values = shownDefault([SQS, "s3", "sqs"]);
      expect(values).toEqual([
        { label: "extraPolicyArns", value: "SQS access, 2 other items" },
      ]);
      expect(JSON.stringify(values)).not.toMatch(/arn:aws/);
    });
  });

  it("shows an ARN that the user entered as An ARN that you entered", () => {
    const summary = summaryOf({
      "connectors-permissions": [
        pick("connectors-permissions", "aws-connectors-role", {
          roleArn: "arn:aws:iam::123456789012:role/x",
        }),
      ],
    });

    expect(summary.picks[0].values).toEqual([
      { label: "roleArn", value: "An ARN that you entered" },
    ]);
  });

  it("shows an ARN of the policy as Set by your admin", () => {
    const withRole: StorageData = {
      ...data,
      environment: {
        ...data.environment!,
        spec: {
          ...data.environment!.spec,
          parameters: {
            "aws-connectors-role": {
              roleArn: {
                claimEditable: true,
                value: "arn:aws:iam::123456789012:role/admin",
              },
            },
          },
        },
      },
    };
    const summary = storageSummary(
      draftWith({
        "connectors-permissions": [
          pick("connectors-permissions", "aws-connectors-role"),
        ],
      }),
      withRole,
    );

    expect(summary.picks.at(-1)?.values).toEqual([
      { label: "roleArn", value: "Set by your admin" },
    ]);
  });

  it("shows an empty map as {}", () => {
    const summary = summaryOf({
      "connectors-permissions": [
        pick("connectors-permissions", "aws-connectors-role", {
          tags: {},
        }),
      ],
    });

    expect(summary.picks[0].values).toEqual([{ label: "tags", value: "{}" }]);
  });

  it("shows another typed value as written", () => {
    const summary = summaryOf({
      "connectors-permissions": [
        pick("connectors-permissions", "aws-connectors-role", {
          roleArn: "connectors",
        }),
      ],
    });

    expect(summary.picks[0].values).toEqual([
      { label: "roleArn", value: "connectors" },
    ]);
  });

  it("gives one pick for each selection, in section order, with the label of the parameter", () => {
    const summary = summaryOf({
      access: [pick("access", "gateway")],
      "secondary-storage": [
        pick("secondary-storage", "existing-search", {
          name: "other",
        }),
      ],
    });

    expect(summary.picks).toEqual([
      {
        section: "secondary-storage",
        sectionLabel: "Secondary storage",
        registration: "existing-search",
        optionLabel: "existing-search",
        values: [{ label: "Name", value: "other" }],
      },
      {
        section: "access",
        sectionLabel: "Access",
        registration: "gateway",
        optionLabel: "gateway",
        values: [],
      },
    ]);
  });
});
