import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { parse } from "yaml";
import type { ECKSettings } from "@/generated/crds/ecksettings";
import { validate } from "@/lib/schema";
import { refKey } from "@/lib/write/refs";
import {
  EXTRA_ENV_SCHEMA,
  eckDraftErrors,
  eckDraftOf,
  eckRestartNote,
  eckSpecOf,
  eckUpdateChange,
} from "./eck-settings-draft";
import { fullECKSettingsSpec } from "./fixtures";

const base: ECKSettings["spec"] = structuredClone(fullECKSettingsSpec);
const settings = (spec: ECKSettings["spec"]) => ({ spec }) as ECKSettings;

describe("eckSpecOf", () => {
  it("gives base back for a draft without an edit", () => {
    expect(eckSpecOf(base, eckDraftOf(settings(base)))).toEqual(base);
    expect(eckSpecOf({}, eckDraftOf(settings({})))).toEqual({});
  });

  it("keeps the exporter resources, which no control edits", () => {
    const draft = {
      ...eckDraftOf(settings(base)),
      exporterImage: "mirror.example.com/exporter:v2",
    };
    expect(eckSpecOf(base, draft).monitoring?.exporter).toEqual({
      image: "mirror.example.com/exporter:v2",
      resources: { requests: { cpu: "50m", memory: "64Mi" } },
    });
  });

  it("writes Retain and removes the policy for Not set", () => {
    expect(
      eckSpecOf({}, { ...eckDraftOf(undefined), whenDeleted: "Retain" })
        .persistentVolumeClaimRetentionPolicy,
    ).toEqual({ whenDeleted: "Retain" });
    expect(
      eckSpecOf(base, { ...eckDraftOf(settings(base)), whenDeleted: "" }),
    ).not.toHaveProperty("persistentVolumeClaimRetentionPolicy");
  });

  it("writes the rules that spread the pods, and an empty rule that turns the default off", () => {
    const zones = [
      {
        maxSkew: 1,
        topologyKey: "topology.kubernetes.io/zone",
        whenUnsatisfiable: "DoNotSchedule",
      },
    ];
    const on = eckSpecOf(
      {},
      {
        ...eckDraftOf(undefined),
        podAntiAffinity: {},
        topologySpreadConstraints: zones,
      },
    );
    expect(on.scheduling).toEqual({
      podAntiAffinity: {},
      topologySpreadConstraints: zones,
    });

    const draft = eckDraftOf({ spec: on } as ECKSettings);
    expect(draft).toMatchObject({
      podAntiAffinity: {},
      topologySpreadConstraints: zones,
    });
    draft.podAntiAffinity = undefined;
    draft.topologySpreadConstraints = [];
    expect(eckSpecOf(on, draft).scheduling).toEqual({});
  });

  it("writes a keystore Secret with its entries as a list", () => {
    expect(
      eckSpecOf(
        {},
        {
          ...eckDraftOf(undefined),
          secureSettings: [
            {
              secretName: "s3",
              entries: [
                { key: "access-key", path: "s3.client.default.access_key" },
              ],
            },
          ],
        },
      ).secureSettings,
    ).toEqual([
      {
        secretName: "s3",
        entries: [{ key: "access-key", path: "s3.client.default.access_key" }],
      },
    ]);
  });

  it("writes a keystore Secret without entries, which loads every key", () => {
    expect(
      eckSpecOf(
        {},
        {
          ...eckDraftOf(undefined),
          secureSettings: [{ secretName: "gcs", entries: [] }],
        },
      ).secureSettings,
    ).toEqual([{ secretName: "gcs" }]);
  });

  it("keeps a key that names two keystore entries when another Secret is added", () => {
    const twice: ECKSettings["spec"] = {
      secureSettings: [
        {
          secretName: "s3",
          entries: [
            { key: "access-key", path: "s3.client.default.access_key" },
            { key: "access-key", path: "s3.client.backup.access_key" },
          ],
        },
      ],
    };
    const draft = eckDraftOf(settings(twice));
    draft.secureSettings.push({ secretName: "gcs", entries: [] });

    expect(eckSpecOf(twice, draft).secureSettings).toEqual([
      ...twice.secureSettings!,
      { secretName: "gcs" },
    ]);
  });

  it("removes the keystore Secrets when no row is left", () => {
    expect(
      eckSpecOf(base, { ...eckDraftOf(settings(base)), secureSettings: [] }),
    ).not.toHaveProperty("secureSettings");
  });

  it("writes a named StorageClass, an empty one, and none", () => {
    const start = eckDraftOf(settings({}));
    expect(
      eckSpecOf(
        {},
        {
          ...start,
          storageClassMode: "named",
          storageClassName: "fast",
        },
      ).storageClassName,
    ).toBe("fast");
    expect(
      eckSpecOf({}, { ...start, storageClassMode: "none" }).storageClassName,
    ).toBe("");
    expect(
      eckSpecOf(base, {
        ...eckDraftOf(settings(base)),
        storageClassMode: "default",
      }),
    ).not.toHaveProperty("storageClassName");
  });

  it("turns the ServiceMonitor off and keeps its labels", () => {
    const spec = eckSpecOf(base, {
      ...eckDraftOf(settings(base)),
      serviceMonitorEnabled: false,
    });
    expect(spec.monitoring?.serviceMonitor).toEqual({
      enabled: false,
      labels: { release: "prometheus" },
    });
  });

  it("writes the environment as the draft holds it, and leaves out an empty list", () => {
    const spec = eckSpecOf(base, {
      ...eckDraftOf(settings(base)),
      extraEnv: [{ name: "A", value: "1" }],
      extraEnvFrom: [],
    });
    expect(spec.extraEnv).toEqual([{ name: "A", value: "1" }]);
    expect(spec).not.toHaveProperty("extraEnvFrom");
  });
});

describe("eckDraftOf", () => {
  it("reads each field of the settings into the draft", () => {
    expect(eckDraftOf(settings(base))).toMatchObject({
      storageClassMode: "named",
      storageClassName: "fast-ssd",
      whenDeleted: "Retain",
      podLabels: { team: "search" },
      serviceMonitorEnabled: true,
      exporterImage:
        "mirror.example.com/prometheuscommunity/elasticsearch-exporter:v1.9.0",
      secureSettings: [
        {
          secretName: "s3-credentials",
          entries: [
            { key: "access-key", path: "s3.client.default.access_key" },
            { key: "secret-key", path: "s3.client.default.secret_key" },
          ],
        },
      ],
    });
  });

  it("gives an empty draft without settings", () => {
    expect(eckDraftOf(undefined)).toMatchObject({
      storageClassMode: "default",
      whenDeleted: "",
      serviceMonitorEnabled: false,
      exporterImage: "",
      secureSettings: [],
    });
  });
});

describe("eckDraftErrors", () => {
  it("has none for the settings as they are", () => {
    expect(eckDraftErrors(eckDraftOf(settings(base)))).toEqual([]);
  });

  it("names each field that breaks a rule", () => {
    expect(
      eckDraftErrors({
        ...eckDraftOf(undefined),
        storageClassMode: "named",
        secureSettings: [{ secretName: "", entries: [{ key: "k", path: "" }] }],
      }),
    ).toEqual([
      {
        path: "spec.storageClassName",
        message: "Enter the name of the StorageClass.",
      },
      {
        path: "spec.secureSettings.0.secretName",
        message: "Enter the name of the Secret.",
      },
      {
        path: "spec.secureSettings.0.entries",
        message: "Enter the key and the keystore entry of each entry.",
      },
    ]);
  });

  it("names an entry without a key", () => {
    expect(
      eckDraftErrors({
        ...eckDraftOf(undefined),
        secureSettings: [
          { secretName: "s3", entries: [{ key: " ", path: "s3.a" }] },
        ],
      }),
    ).toEqual([
      {
        path: "spec.secureSettings.0.entries",
        message: "Enter the key and the keystore entry of each entry.",
      },
    ]);
  });
});

describe("eckUpdateChange", () => {
  it("updates the settings with the resourceVersion that the page read", () => {
    const change = eckUpdateChange(
      {
        apiVersion: "providers.camunda.io/v1",
        kind: "ECKSettings",
        metadata: { name: "default", resourceVersion: "7" },
        spec: {},
      },
      { ...eckDraftOf(undefined), whenDeleted: "Retain" },
    );
    expect(change.intent).toBe("Change the ECK settings default");
    expect(change.apply).toEqual([
      {
        apiVersion: "providers.camunda.io/v1",
        kind: "ECKSettings",
        metadata: { name: "default" },
        spec: {
          persistentVolumeClaimRetentionPolicy: { whenDeleted: "Retain" },
        },
      },
    ]);
    expect(change.preconditions).toEqual({
      [refKey({ kind: "ECKSettings", name: "default" })]: "7",
    });
  });
});

describe("eckRestartNote", () => {
  it("says what restarts the nodes and what the StorageClass does not change", () => {
    const note = eckRestartNote(undefined);
    expect(note).toMatch(
      /^A change in Scheduling, Pods, Environment, or Keystore restarts the Elasticsearch nodes of each server of these classes\. ECK restarts one node at a time\. A change in Monitoring, or in what happens to the volumes when a server is deleted, restarts no node\./,
    );
    expect(note).toContain("StorageClass");
  });

  it("counts the servers that use the settings", () => {
    expect(eckRestartNote(1)).toMatch(/ 1 server uses them now\.$/);
    expect(eckRestartNote(3)).toMatch(/ 3 servers use them now\.$/);
  });
});

describe("EXTRA_ENV_SCHEMA", () => {
  const crd = parse(
    readFileSync(
      new URL(
        "../../../../../config/crd/bases/providers.camunda.io_ecksettings.yaml",
        import.meta.url,
      ),
      "utf8",
    ),
  );
  const field =
    crd.spec.versions[0].schema.openAPIV3Schema.properties.spec.properties
      .extraEnv;

  it("holds the type and the required fields of extraEnv in the CRD", () => {
    expect(EXTRA_ENV_SCHEMA.type).toBe(field.type);
    expect(EXTRA_ENV_SCHEMA.items.type).toBe(field.items.type);
    expect(EXTRA_ENV_SCHEMA.items.required).toEqual(field.items.required);
  });

  it.each([
    ["an entry with a value", [{ name: "A", value: "1" }]],
    [
      "an entry from a Secret key",
      [{ name: "A", valueFrom: { secretKeyRef: { name: "s", key: "k" } } }],
    ],
    ["an entry without a name", [{ value: "1" }]],
    ["an entry whose name is not a string", [{ name: 1 }]],
    ["a map in place of a list", { A: "1" }],
    [
      "a Secret key reference without a key",
      [{ name: "A", valueFrom: { secretKeyRef: { name: "s" } } }],
    ],
  ])("refuses %s only when the CRD refuses it", (_case, value) => {
    if (!validate(EXTRA_ENV_SCHEMA, value).ok) {
      expect(validate(field, value).ok).toBe(false);
    }
  });

  it("refuses an entry without a name, as the CRD does", () => {
    expect(validate(EXTRA_ENV_SCHEMA, [{ value: "1" }]).ok).toBe(false);
    expect(validate(field, [{ value: "1" }]).ok).toBe(false);
  });
});
