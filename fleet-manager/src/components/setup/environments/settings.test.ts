import { describe, expect, it } from "vitest";
import type { Environment } from "@/generated/crds/environment";
import type { PluginRegistration } from "@/generated/crds/pluginregistration";
import type { PluginSection } from "@/generated/crds/pluginsection";
import { BUILTIN_CONTROLLER } from "@/lib/labels";
import {
  allowedErrors,
  choiceMessage,
  optionSettings,
  settingErrors,
  unknownOptions,
  withoutOption,
  withParameterPolicy,
} from "./settings";

const registration = (
  name: string,
  sections: string[],
  extra: Partial<PluginRegistration["spec"]> = {},
): PluginRegistration =>
  ({
    apiVersion: "plugins.camunda.io/v1alpha1",
    kind: "PluginRegistration",
    metadata: { name },
    spec: {
      label: `Label of ${name}`,
      sections,
      mode: "Optional",
      deletionPolicies: ["Delete"],
      serviceAccount: { name: "sa", namespace: "ns" },
      ...extra,
    },
  }) as PluginRegistration;

const role = registration("aws-connectors-role", ["connectors-permissions"], {
  parameters: {
    type: "object",
    properties: {
      replicas: { type: "integer", minimum: 1, maximum: 9, title: "Replicas" },
      tier: { type: "string", enum: ["gold", "silver"] },
      inlinePolicy: { type: "object", "x-fleet-template": true },
    },
  },
  parameterValues: { replicas: 3 },
  limits: [{ label: "Permissions boundary", value: "arn:aws:iam::1:policy/b" }],
});

const allowing = (
  sections: Record<string, string[]>,
  parameters?: Environment["spec"]["parameters"],
): Environment["spec"] => ({
  sections: Object.fromEntries(
    Object.entries(sections).map(([name, allowed]) => [name, { allowed }]),
  ),
  ...(parameters && { parameters }),
});

describe("optionSettings", () => {
  it("returns one entry for each registration that a section allows, by name, with its label and limits", () => {
    const settings = optionSettings(
      [
        role,
        registration("rustfs", ["backup-storage"]),
        registration("s3", ["backup-storage"]),
      ],
      allowing({
        "connectors-permissions": ["aws-connectors-role"],
        "backup-storage": ["s3", "gone"],
      }),
      [],
    );
    expect(settings.map((s) => [s.registration, s.label])).toEqual([
      ["aws-connectors-role", "Label of aws-connectors-role"],
      ["s3", "Label of s3"],
    ]);
    expect(settings[0].limits).toEqual([
      { label: "Permissions boundary", value: "arn:aws:iam::1:policy/b" },
    ]);
  });

  it("lists the parameters of each allowed registration in schema order, then the keys of the policy", () => {
    const [settings] = optionSettings(
      [role],
      allowing(
        { "connectors-permissions": ["aws-connectors-role"] },
        { "aws-connectors-role": { zone: { value: "a" }, extra: {} } },
      ),
      [],
    );
    expect(settings.parameters.map((p) => p.name)).toEqual([
      "replicas",
      "tier",
      "inlinePolicy",
      "extra",
      "zone",
    ]);
  });

  it("takes the label, the type, the range, and the enum from the schema", () => {
    const [settings] = optionSettings(
      [role],
      allowing({ "connectors-permissions": ["aws-connectors-role"] }),
      [],
    );
    expect(settings.parameters[0]).toMatchObject({
      label: "Replicas",
      schema: { type: "integer", minimum: 1, maximum: 9, title: "Replicas" },
    });
    expect(settings.parameters[1]).toMatchObject({
      label: "tier",
      schema: { type: "string", enum: ["gold", "silver"] },
    });
  });

  it("gives the summary of the registration value and the policy of the environment", () => {
    const [settings] = optionSettings(
      [role],
      allowing(
        { "connectors-permissions": ["aws-connectors-role"] },
        {
          "aws-connectors-role": {
            tier: {
              value: "gold",
              claimEditable: true,
              allowed: [{ name: "g", label: "Gold", value: "gold" }],
            },
          },
        },
      ),
      [],
    );
    expect(settings.parameters[0]).toMatchObject({
      registrationSummary: "3",
      registrationSet: true,
      claimEditable: false,
      allowed: [],
    });
    expect(settings.parameters[0].value).toBeUndefined();
    expect(settings.parameters[1]).toMatchObject({
      registrationSummary: "Not set",
      registrationSet: false,
      value: "gold",
      claimEditable: true,
      allowed: [{ name: "g", label: "Gold", value: "gold" }],
    });
  });

  it("hides the parameters that the built-in table hides", () => {
    const search = registration("search-server", ["secondary-storage"], {
      controller: { name: BUILTIN_CONTROLLER },
      parameters: {
        type: "object",
        properties: {
          class: { type: "string" },
          releaseRef: { type: "string" },
        },
      },
    } as Partial<PluginRegistration["spec"]>);
    const [settings] = optionSettings(
      [search],
      allowing({ "secondary-storage": ["search-server"] }),
      [],
    );
    expect(settings.parameters.map((p) => p.name)).toEqual(["class"]);
  });

  it("names the kind of the parameter that names a class", () => {
    const database = registration("database-server", ["secondary-storage"], {
      controller: { name: BUILTIN_CONTROLLER },
      parameters: {
        type: "object",
        properties: { class: { type: "string" } },
      },
    } as Partial<PluginRegistration["spec"]>);
    const [settings] = optionSettings(
      [database],
      allowing({ "secondary-storage": ["database-server"] }),
      [],
    );
    expect(settings.parameters[0].choiceKind).toBe("DatabaseServerClass");
  });

  it("the class of search-server gets choiceKind SearchServerClass", () => {
    const search = registration("search-server", ["secondary-storage"], {
      controller: { name: BUILTIN_CONTROLLER },
      parameters: {
        type: "object",
        properties: { class: { type: "string" } },
      },
    } as Partial<PluginRegistration["spec"]>);
    const [settings] = optionSettings(
      [search],
      allowing({ "secondary-storage": ["search-server"] }),
      [],
    );
    expect(settings.parameters[0].choiceKind).toBe("SearchServerClass");
  });

  it("marks the access patterns and the template parameters", () => {
    const gateway = registration("gateway-public", ["access"], {
      parameters: {
        type: "object",
        properties: {
          hostnamePattern: { type: "string" },
          other: { type: "string" },
        },
      },
    });
    const settings = optionSettings(
      [role, gateway],
      allowing({
        access: ["gateway-public"],
        "connectors-permissions": ["aws-connectors-role"],
      }),
      [],
    );
    const flags = settings.flatMap((s) =>
      s.parameters.map((p) => [p.name, p.hostPattern, p.template]),
    );
    expect(flags).toEqual([
      ["replicas", false, false],
      ["tier", false, false],
      ["inlinePolicy", false, true],
      ["hostnamePattern", true, false],
      ["other", false, false],
    ]);
  });

  const store = registration("store", ["backup-storage"], {
    parameters: {
      type: "object",
      required: ["bucket", "endpoint"],
      properties: {
        bucket: { type: "string", title: "Bucket" },
        region: { type: "string" },
      },
      additionalProperties: { type: "string" },
    },
    parameterValues: { region: null },
  });

  it("marks a required parameter that no claim can get a value for", () => {
    const [settings] = optionSettings(
      [store],
      allowing({ "backup-storage": ["store"] }),
      [],
    );
    expect(
      settings.parameters.find((p) => p.name === "bucket")?.needsValue,
    ).toBe(true);
    expect(
      settings.parameters.find((p) => p.name === "region")?.needsValue,
    ).toBe(false);
  });

  it("does not mark a required parameter that the environment gives a value or a claim can change", () => {
    const [settings] = optionSettings(
      [store],
      allowing(
        { "backup-storage": ["store"] },
        {
          store: {
            bucket: { value: "b" },
            endpoint: { claimEditable: true },
          },
        },
      ),
      [],
    );
    expect(settings.parameters.map((p) => [p.name, p.needsValue])).toEqual([
      ["bucket", false],
      ["region", false],
      ["endpoint", false],
    ]);
  });

  it("lists a required parameter that is not a property and needs a value", () => {
    const [settings] = optionSettings(
      [store],
      allowing({ "backup-storage": ["store"] }),
      [],
    );
    expect(settings.parameters.map((p) => p.name)).toEqual([
      "bucket",
      "region",
      "endpoint",
    ]);
    expect(settings.parameters[2]).toMatchObject({
      label: "endpoint",
      schema: { type: "string" },
      needsValue: true,
    });
  });

  it("counts a null value of the registration as not set", () => {
    const [settings] = optionSettings(
      [store],
      allowing({ "backup-storage": ["store"] }),
      [],
    );
    expect(settings.parameters[1]).toMatchObject({
      registrationSet: false,
      registrationSummary: "Not set",
    });
  });

  it("names the picks without a value when other picks of the option get one", () => {
    const database = registration("database-tool", ["clusters", "planes"], {
      parameters: {
        type: "object",
        required: ["databases"],
        properties: { databases: { type: "array" } },
      },
    });
    const kinds = [
      { name: "clusters", appliesTo: ["CamundaClusterClaim"] },
      { name: "planes", appliesTo: ["CamundaManagementClusterClaim"] },
    ].map(
      ({ name, appliesTo }) =>
        ({
          metadata: { name },
          spec: {
            label: name,
            appliesTo,
            selection: "One",
            slot: name === "planes" ? "managementDatabases" : undefined,
          },
        }) as PluginSection,
    );
    const [both] = optionSettings(
      [database],
      allowing({ clusters: ["database-tool"], planes: ["database-tool"] }),
      kinds,
    );
    expect(both.parameters[0]).toMatchObject({
      needsValue: true,
      needsValueFor: [{ section: "clusters", kind: "CamundaClusterClaim" }],
    });
    const [clusters] = optionSettings(
      [database],
      allowing({ clusters: ["database-tool"] }),
      kinds,
    );
    expect(clusters.parameters[0].needsValue).toBe(true);
    expect(clusters.parameters[0].needsValueFor).toBeUndefined();
  });
});

describe("withParameterPolicy", () => {
  it("sets the policy of one parameter and keeps the others", () => {
    expect(
      withParameterPolicy(
        { parameters: { a: { x: { value: 1 } } } },
        "a",
        "y",
        { value: 2, claimEditable: true },
      ),
    ).toEqual({
      parameters: {
        a: { x: { value: 1 }, y: { value: 2, claimEditable: true } },
      },
    });
  });

  it("drops allowed when claimEditable turns off", () => {
    expect(
      withParameterPolicy({}, "a", "x", {
        value: 1,
        claimEditable: false,
        allowed: [{ name: "n", label: "N", value: 1 }],
      }),
    ).toEqual({ parameters: { a: { x: { value: 1 } } } });
  });

  it("keeps an empty allowed list out of the policy", () => {
    expect(
      withParameterPolicy({}, "a", "x", { claimEditable: true, allowed: [] }),
    ).toEqual({ parameters: { a: { x: { claimEditable: true } } } });
  });

  it("removes the entry of an empty policy and the registration without entries", () => {
    expect(
      withParameterPolicy(
        { displayName: "Staging", parameters: { a: { x: { value: 1 } } } },
        "a",
        "x",
        {},
      ),
    ).toEqual({ displayName: "Staging" });
    expect(
      withParameterPolicy(
        { parameters: { a: { x: { value: 1 } }, b: { y: { value: 2 } } } },
        "a",
        "x",
        { claimEditable: false },
      ),
    ).toEqual({ parameters: { b: { y: { value: 2 } } } });
  });

  it("does not change spec", () => {
    const spec: Environment["spec"] = {
      parameters: { a: { x: { value: 1 } } },
    };
    withParameterPolicy(spec, "a", "x", {});
    expect(spec).toEqual({ parameters: { a: { x: { value: 1 } } } });
  });
});

describe("allowedErrors", () => {
  it("refuses a duplicate name", () =>
    expect(
      allowedErrors([
        { name: "sqs", label: "SQS", value: 1 },
        { name: "sqs", label: "Other", value: 2 },
      ]),
    ).toEqual([{ path: "1.name", message: "Each name is used once." }]));

  it("refuses a duplicate label", () =>
    expect(
      allowedErrors([
        { name: "a", label: "SQS", value: 1 },
        { name: "b", label: "SQS", value: 2 },
      ]),
    ).toEqual([{ path: "1.label", message: "Each label is used once." }]));

  it("refuses an empty name or label", () =>
    expect(allowedErrors([{ name: "", label: " ", value: 1 }])).toEqual([
      { path: "0.name", message: "Give the choice a name." },
      { path: "0.label", message: "Give the choice a label." },
    ]));

  it("accepts distinct names and labels", () =>
    expect(
      allowedErrors([
        { name: "a", label: "A", value: 1 },
        { name: "b", label: "B", value: 1 },
      ]),
    ).toEqual([]));
});

describe("settingErrors", () => {
  it("names a value and an allowed value that their schema refuses", () => {
    const settings = optionSettings(
      [role],
      allowing(
        { "connectors-permissions": ["aws-connectors-role"] },
        {
          "aws-connectors-role": {
            replicas: {
              value: 12,
              claimEditable: true,
              allowed: [{ name: "a", label: "A", value: 0 }],
            },
          },
        },
      ),
      [],
    );
    expect(settingErrors(settings, {}).map((e) => e.path)).toEqual([
      "spec.parameters.aws-connectors-role.replicas.value",
      "spec.parameters.aws-connectors-role.replicas.allowed.0.value",
    ]);
  });

  it("checks each allowed value of an array parameter against its items schema", () => {
    const list = registration("lists", ["s"], {
      parameters: {
        type: "object",
        properties: {
          arns: { type: "array", items: { type: "string", pattern: "^arn:" } },
        },
      },
    });
    const settings = optionSettings(
      [list],
      allowing(
        { s: ["lists"] },
        {
          lists: {
            arns: {
              claimEditable: true,
              allowed: [
                { name: "a", label: "A", value: "arn:x" },
                { name: "b", label: "B", value: "nope" },
              ],
            },
          },
        },
      ),
      [],
    );
    expect(settingErrors(settings, {}).map((e) => e.path)).toEqual([
      "spec.parameters.lists.arns.allowed.1.value",
    ]);
  });
});

describe("settingErrors of a template parameter", () => {
  it("names a stored template that is not a valid template parameter, also in a choice", () => {
    const settings = optionSettings(
      [role],
      allowing(
        { "connectors-permissions": ["aws-connectors-role"] },
        {
          "aws-connectors-role": {
            inlinePolicy: {
              value: { Resource: "{{ .outputs.bucket }}" },
              claimEditable: true,
              allowed: [
                {
                  name: "a",
                  label: "A",
                  value: { Resource: "{{ .namespace }}" },
                },
                { name: "b", label: "B", value: { Resource: "{{ .nope }}" } },
              ],
            },
          },
        },
      ),
      [],
    );
    expect(settingErrors(settings, {})).toEqual([
      {
        path: "spec.parameters.aws-connectors-role.inlinePolicy.value",
        message:
          "Resource: the placeholder .outputs.bucket is not allowed: a template parameter cannot read the outputs",
      },
      {
        path: "spec.parameters.aws-connectors-role.inlinePolicy.allowed.1.value",
        message: "Resource: unknown placeholder .nope",
      },
    ]);
  });
});

describe("optionSettings of the values of a registration", () => {
  it("lists a parameter that only the registration value names", () => {
    const free = registration("free", ["s"], {
      parameters: { type: "object", additionalProperties: { type: "string" } },
      parameterValues: { region: "eu-west-1", zone: "a" },
    });
    const [settings] = optionSettings(
      [free],
      allowing({ s: ["free"] }, { free: { zone: { claimEditable: true } } }),
      [],
    );
    expect(
      settings.parameters.map((p) => [p.name, p.registrationSummary, p.schema]),
    ).toEqual([
      ["region", "eu-west-1", { type: "string" }],
      ["zone", "a", { type: "string" }],
    ]);
  });
});

describe("settingErrors of a class parameter", () => {
  it("names a class value and a choice that the classes of the environment do not list", () => {
    const database = registration("database-server", ["secondary-storage"], {
      controller: { name: BUILTIN_CONTROLLER },
      parameters: {
        type: "object",
        properties: { class: { type: "string" } },
      },
    } as Partial<PluginRegistration["spec"]>);
    const spec: Environment["spec"] = {
      ...allowing(
        { "secondary-storage": ["database-server"] },
        {
          "database-server": {
            class: {
              value: "pg-gone",
              claimEditable: true,
              allowed: [
                { name: "a", label: "A", value: "pg-small" },
                { name: "b", label: "B", value: "pg-gone" },
              ],
            },
          },
        },
      ),
      databaseServerClasses: ["pg-small"],
    };
    expect(settingErrors(optionSettings([database], spec, []), spec)).toEqual([
      {
        path: "spec.parameters.database-server.class.value",
        message:
          "The environment does not allow the class pg-gone. Check it under Database server classes, or pick another.",
      },
      {
        path: "spec.parameters.database-server.class.allowed.1.value",
        message:
          "The environment does not allow the class pg-gone. Check it under Database server classes, or pick another.",
      },
    ]);
  });

  it("names a class that the environment does not list also for a parameter without a schema", () => {
    const database = registration("database-server", ["secondary-storage"], {
      controller: { name: BUILTIN_CONTROLLER },
      parameters: { type: "object" },
    } as Partial<PluginRegistration["spec"]>);
    const spec: Environment["spec"] = {
      ...allowing(
        { "secondary-storage": ["database-server"] },
        { "database-server": { class: { value: "pg-gone" } } },
      ),
      databaseServerClasses: ["pg-small"],
    };
    expect(
      settingErrors(optionSettings([database], spec, []), spec).map(
        (e) => e.path,
      ),
    ).toEqual(["spec.parameters.database-server.class.value"]);
  });

  it("choiceMessage of a SearchServerClass names Search server classes", () => {
    expect(choiceMessage("SearchServerClass", "eck-gone")).toBe(
      "The environment does not allow the class eck-gone. Check it under Search server classes, or pick another.",
    );
  });
});

describe("optionSettings of an option that no section allows", () => {
  it("returns an entry for a registration with a policy in spec.parameters and marks it", () => {
    const settings = optionSettings(
      [role],
      allowing({}, { "aws-connectors-role": { tier: { value: "gold" } } }),
      [],
    );
    expect(settings.map((s) => [s.registration, s.allowedBySection])).toEqual([
      ["aws-connectors-role", false],
    ]);
  });

  it("marks an option that a section allows", () => {
    expect(
      optionSettings(
        [role],
        allowing({ "connectors-permissions": ["aws-connectors-role"] }),
        [],
      )[0].allowedBySection,
    ).toBe(true);
  });
});

describe("unknownOptions", () => {
  it("names each registration of spec.parameters that does not exist, sorted", () => {
    expect(
      unknownOptions([role], {
        parameters: { zeta: {}, "aws-connectors-role": {}, alpha: {} },
      }),
    ).toEqual(["alpha", "zeta"]);
  });
});

describe("withoutOption", () => {
  it("removes the parameters of one registration and keeps the rest of spec", () => {
    expect(
      withoutOption(
        {
          displayName: "Staging",
          parameters: { a: { x: { value: 1 } }, b: {} },
        },
        "a",
      ),
    ).toEqual({ displayName: "Staging", parameters: { b: {} } });
  });

  it("removes spec.parameters without registrations", () => {
    expect(withoutOption({ parameters: { a: {} } }, "a")).toEqual({});
  });
});
