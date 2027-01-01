import { parse } from "yaml";
import { describe, expect, it } from "vitest";
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import { renderObject } from "@/lib/write/git-files";
import { changeCount } from "../server-classes/settings-draft";
import {
  cloudNativePGDraftErrors,
  cloudNativePGDraftOf,
  type CloudNativePGSettingsDraft,
  cloudNativePGScheduleError,
  cloudNativePGSpecOf,
  cloudNativePGUpdateChange,
} from "./cloudnativepg-settings-draft";

const full = (): CloudNativePGSettings => ({
  apiVersion: "providers.camunda.io/v1",
  kind: "CloudNativePGSettings",
  metadata: {
    name: "default",
    resourceVersion: "42",
    labels: { team: "data" },
    annotations: {
      note: "kept",
      "kubectl.kubernetes.io/last-applied-configuration": "{}",
    },
  },
  spec: {
    imageRepository: "mirror.example.com/postgresql",
    storageClassName: "fast",
    walStorageSize: "5Gi",
    scheduling: {
      tolerations: [{ key: "db", operator: "Exists", effect: "NoSchedule" }],
      nodeAffinity: {
        requiredDuringSchedulingIgnoredDuringExecution: {
          nodeSelectorTerms: [
            {
              matchExpressions: [
                { key: "pool", operator: "In", values: ["db"] },
              ],
            },
          ],
        },
      },
    },
    podLabels: { team: "data" },
    podAnnotations: { "example.com/note": "x" },
    monitoring: {
      podMonitor: { enabled: false, labels: { release: "prom" } },
    },
    archive: { baseBackupSchedule: "0 0 3 * * *" },
    parameters: { work_mem: "16MB", max_connections: "200" },
  },
});

describe("cloudNativePGScheduleError", () => {
  it("says that CloudNativePG reads the first of five fields as seconds", () => {
    expect(cloudNativePGScheduleError("0 2 * * *")).toBe(
      "The schedule has five fields. CloudNativePG reads the first field as seconds, so the backup runs at another time. Add the seconds first, as in 0 0 2 * * *.",
    );
  });

  it.each(["0 0 2 * * *", "@daily", "@every 1h30m", "", " 0 0 2 * * * "])(
    "accepts %j",
    (value) => {
      expect(cloudNativePGScheduleError(value)).toBeUndefined();
    },
  );

  it.each(["0 2 * *", "0 0 0 2 * * *"])(
    "asks for six fields in %j",
    (value) => {
      expect(cloudNativePGScheduleError(value)).toBe(
        "Use six fields, with the seconds first, as in 0 0 2 * * *, or a descriptor such as @daily.",
      );
    },
  );

  it("refuses an unknown descriptor", () => {
    expect(cloudNativePGScheduleError("@sometimes")).toBe(
      "Use a descriptor such as @daily or @every 1h30m.",
    );
  });
});

describe("cloudNativePGDraftErrors", () => {
  it("has none for the settings as they are", () => {
    expect(cloudNativePGDraftErrors(cloudNativePGDraftOf(full()))).toEqual([]);
  });

  it("reports the schedule, the interval, each refused row, and the map", () => {
    const draft = cloudNativePGDraftOf(full());
    draft.baseBackupSchedule = "0 2 * * *";
    draft.podMonitorInterval = "30 seconds";
    draft.parameters = [
      { name: "wal_level", value: "minimal" },
      { name: "work_mem", value: "16MB" },
      { name: "work_mem", value: "32MB" },
    ];
    expect(cloudNativePGDraftErrors(draft).map((e) => e.path)).toEqual([
      "spec.archive.baseBackupSchedule",
      "spec.monitoring.podMonitor.interval",
      "spec.parameters.0",
      "spec.parameters",
    ]);
  });
});

describe("cloudNativePGUpdateChange", () => {
  it("carries the resourceVersion of the settings as its precondition", () => {
    const change = cloudNativePGUpdateChange(
      full(),
      cloudNativePGDraftOf(full()),
    );
    expect(change.preconditions).toEqual({
      "CloudNativePGSettings//default": "42",
    });
    expect(change.force).toBeUndefined();
  });

  it("writes the spec unchanged when nothing is edited", () => {
    const base = full();
    const change = cloudNativePGUpdateChange(base, cloudNativePGDraftOf(base));
    expect(change.apply[0].spec).toEqual(base.spec);
    expect(change.apply[0].metadata).toEqual({
      name: "default",
      labels: { team: "data" },
      annotations: { note: "kept" },
    });
  });

  it("keeps a field of the settings that the draft does not hold", () => {
    const base = full();
    (base.spec as Record<string, unknown>).future = { on: true };
    expect(
      cloudNativePGUpdateChange(base, cloudNativePGDraftOf(base)).apply[0].spec,
    ).toMatchObject({
      future: { on: true },
    });
  });

  it("writes an added parameter and leaves out the parameters when no row is left", () => {
    const base = full();
    const draft = cloudNativePGDraftOf(base);
    draft.parameters.push({ name: "shared_buffers", value: "1GB" });
    expect(cloudNativePGUpdateChange(base, draft).apply[0].spec).toMatchObject({
      parameters: {
        work_mem: "16MB",
        max_connections: "200",
        shared_buffers: "1GB",
      },
    });
    draft.parameters = [];
    expect(
      cloudNativePGUpdateChange(base, draft).apply[0].spec,
    ).not.toHaveProperty("parameters");
  });

  it("writes an empty pod anti-affinity, which turns the default rule off", () => {
    const base = full();
    const draft = cloudNativePGDraftOf(base);
    draft.podAntiAffinity = {};
    const spec = cloudNativePGSpecOf(base.spec, draft);
    expect(spec.scheduling?.podAntiAffinity).toEqual({});
    expect(cloudNativePGDraftOf({ ...base, spec }).podAntiAffinity).toEqual({});
  });

  it("adds no block for a field that the user added and removed again", () => {
    const base = full();
    delete base.spec.scheduling;
    const draft = cloudNativePGDraftOf(base);
    draft.tolerations = [];
    draft.topologySpreadConstraints = [];
    expect(
      cloudNativePGUpdateChange(base, draft).apply[0].spec,
    ).not.toHaveProperty("scheduling");
  });

  it("leaves out each field that the user cleared and keeps its block", () => {
    const base = full();
    const draft = cloudNativePGDraftOf(base);
    draft.tolerations = [];
    draft.nodeAffinity = undefined;
    draft.podMonitorLabels = undefined;
    draft.baseBackupSchedule = "";
    draft.podAffinity = undefined;
    const spec = cloudNativePGUpdateChange(base, draft).apply[0]
      .spec as CloudNativePGSettings["spec"];
    expect(spec.scheduling).toEqual({});
    expect(spec.monitoring).toEqual({ podMonitor: { enabled: false } });
    expect(spec.archive).toEqual({});
  });
});

describe("a field that the draft leaves as it was", () => {
  // Settings as kubectl apply can leave them: empty maps, an empty string,
  // and a size as an integer.
  const raw = (): CloudNativePGSettings => ({
    apiVersion: "providers.camunda.io/v1",
    kind: "CloudNativePGSettings",
    metadata: { name: "default", resourceVersion: "3" },
    spec: {
      storageClassName: "",
      walStorageSize: 10,
      scheduling: {},
      podLabels: {},
      monitoring: { podMonitor: {} },
      archive: { baseBackupSchedule: "0 0 2 * * *" },
      parameters: {},
    },
  });

  it("counts no change and writes the spec as it is", () => {
    const base = raw();
    const spec = cloudNativePGSpecOf(base.spec, cloudNativePGDraftOf(base));
    expect(changeCount(base.spec, spec)).toBe(0);
    expect(
      cloudNativePGUpdateChange(base, cloudNativePGDraftOf(base)).apply[0].spec,
    ).toEqual(base.spec);
  });

  it("keeps each untouched field in its form when another field changes", () => {
    const base = raw();
    const draft = cloudNativePGDraftOf(base);
    draft.parameters = [{ name: "work_mem", value: "16MB" }];
    const spec = cloudNativePGSpecOf(base.spec, draft);
    expect(changeCount(base.spec, spec)).toBe(1);
    expect(spec).toEqual({ ...base.spec, parameters: { work_mem: "16MB" } });
  });

  it("counts no change when the PodMonitor is turned on and off again", () => {
    const base = raw();
    const draft = cloudNativePGDraftOf(base);
    draft.podMonitorEnabled = true;
    expect(changeCount(base.spec, cloudNativePGSpecOf(base.spec, draft))).toBe(
      1,
    );
    draft.podMonitorEnabled = false;
    expect(changeCount(base.spec, cloudNativePGSpecOf(base.spec, draft))).toBe(
      0,
    );
    expect(cloudNativePGSpecOf(base.spec, draft)).toEqual(base.spec);
  });
});

describe("the StorageClass of the data volumes", () => {
  const withClass = (storageClassName?: string): CloudNativePGSettings => ({
    apiVersion: "providers.camunda.io/v1",
    kind: "CloudNativePGSettings",
    metadata: { name: "default" },
    spec: storageClassName === undefined ? {} : { storageClassName },
  });

  it.each([
    [undefined, "default", ""],
    ["", "none", ""],
    ["fast", "named", "fast"],
  ] as const)("reads %j as %s", (value, mode, name) => {
    const draft = cloudNativePGDraftOf(withClass(value));
    expect(draft.storageClassMode).toBe(mode);
    expect(draft.storageClassName).toBe(name);
  });

  it("goes from no StorageClass back to the default StorageClass", () => {
    const base = withClass("");
    const draft = cloudNativePGDraftOf(base);
    draft.storageClassMode = "default";
    expect(cloudNativePGSpecOf(base.spec, draft)).not.toHaveProperty(
      "storageClassName",
    );
  });

  it.each([
    ["none", "", ""],
    ["named", "fast", "fast"],
  ] as const)("writes the mode %s as %j", (mode, name, written) => {
    const base = withClass();
    const draft = cloudNativePGDraftOf(base);
    draft.storageClassMode = mode;
    draft.storageClassName = name;
    expect(cloudNativePGSpecOf(base.spec, draft).storageClassName).toBe(
      written,
    );
  });

  it("asks for the name of a named StorageClass", () => {
    const draft = cloudNativePGDraftOf(withClass());
    draft.storageClassMode = "named";
    expect(cloudNativePGDraftErrors(draft)).toEqual([
      {
        path: "spec.storageClassName",
        message: "Enter the name of the StorageClass.",
      },
    ]);
  });
});

describe("the base backup schedule that a save writes", () => {
  it.each([
    [" @daily ", "@daily"],
    ["  0 0 3 * * *", "0 0 3 * * *"],
  ])(
    "is %j without its outer spaces, as cloudNativePGScheduleError checks it",
    (typed, sent) => {
      const base = full();
      const draft = cloudNativePGDraftOf(base);
      draft.baseBackupSchedule = typed;
      expect(cloudNativePGScheduleError(typed)).toBeUndefined();
      expect(cloudNativePGSpecOf(base.spec, draft).archive).toEqual({
        baseBackupSchedule: sent,
      });
    },
  );
});

// leaves returns each value of object by its path, with an empty map or
// list, a list, and a scalar as one value.
function leaves(object: unknown, path = ""): Map<string, string> {
  const out = new Map<string, string>();
  if (
    typeof object === "object" &&
    object !== null &&
    !Array.isArray(object) &&
    Object.keys(object).length > 0
  ) {
    for (const [key, value] of Object.entries(object))
      for (const [p, v] of leaves(value, path ? `${path}.${key}` : key))
        out.set(p, v);
  } else out.set(path, JSON.stringify(object));
  return out;
}

// differences returns the paths where the leaves of a and b differ.
function differences(a: unknown, b: unknown): string[] {
  const la = leaves(a);
  const lb = leaves(b);
  return [...new Set([...la.keys(), ...lb.keys()])]
    .filter((p) => la.get(p) !== lb.get(p))
    .sort();
}

// odd holds every field in a form that a cleanup can drop: an empty string,
// an empty map, an empty list, an integer quantity, and false.
const odd = (): CloudNativePGSettings => ({
  apiVersion: "providers.camunda.io/v1",
  kind: "CloudNativePGSettings",
  metadata: { name: "default", resourceVersion: "1" },
  spec: {
    imageRepository: "",
    storageClassName: "",
    walStorageSize: 10,
    scheduling: { tolerations: [], nodeAffinity: {}, podAffinity: {} },
    podLabels: {},
    podAnnotations: {},
    monitoring: {
      podMonitor: { enabled: false, labels: {}, annotations: {}, interval: "" },
    },
    archive: { baseBackupSchedule: "" },
    parameters: {},
  },
});

// Each control of the editor, with an edit of it and the paths that the
// edit may change.
const CONTROL_EDITS: readonly [
  string,
  (draft: CloudNativePGSettingsDraft) => void,
  string[],
][] = [
  [
    "image repository",
    (d) => {
      d.imageRepository = "mirror.example.com/postgresql";
    },
    ["imageRepository"],
  ],
  [
    "StorageClass",
    (d) => {
      d.storageClassMode = "named";
      d.storageClassName = "fast";
    },
    ["storageClassName"],
  ],
  [
    "volume of the write-ahead log",
    (d) => {
      d.walStorageSize = "20Gi";
    },
    ["walStorageSize"],
  ],
  [
    "tolerations",
    (d) => {
      d.tolerations = [{ key: "db", operator: "Exists" }];
    },
    ["scheduling.tolerations"],
  ],
  [
    "node affinity",
    (d) => {
      d.nodeAffinity = {
        requiredDuringSchedulingIgnoredDuringExecution: {
          nodeSelectorTerms: [{ matchExpressions: [] }],
        },
      };
    },
    ["scheduling.nodeAffinity"],
  ],
  [
    "pod affinity",
    (d) => {
      d.podAffinity = {
        requiredDuringSchedulingIgnoredDuringExecution: [
          { topologyKey: "zone" },
        ],
      };
    },
    ["scheduling.podAffinity"],
  ],
  [
    "pod anti-affinity",
    (d) => {
      d.podAntiAffinity = {
        requiredDuringSchedulingIgnoredDuringExecution: [
          { topologyKey: "kubernetes.io/hostname" },
        ],
      };
    },
    ["scheduling.podAntiAffinity"],
  ],
  [
    "topology spread constraints",
    (d) => {
      d.topologySpreadConstraints = [
        {
          maxSkew: 1,
          topologyKey: "topology.kubernetes.io/zone",
          whenUnsatisfiable: "DoNotSchedule",
        },
      ];
    },
    ["scheduling.topologySpreadConstraints"],
  ],
  [
    "pod labels",
    (d) => {
      d.podLabels = { team: "data" };
    },
    ["podLabels"],
  ],
  [
    "pod annotations",
    (d) => {
      d.podAnnotations = { "example.com/note": "x" };
    },
    ["podAnnotations"],
  ],
  [
    "PodMonitor",
    (d) => {
      d.podMonitorEnabled = true;
    },
    ["monitoring.podMonitor.enabled"],
  ],
  [
    "PodMonitor labels",
    (d) => {
      d.podMonitorLabels = { release: "prometheus" };
    },
    ["monitoring.podMonitor.labels"],
  ],
  [
    "PodMonitor annotations",
    (d) => {
      d.podMonitorAnnotations = { note: "x" };
    },
    ["monitoring.podMonitor.annotations"],
  ],
  [
    "scrape interval",
    (d) => {
      d.podMonitorInterval = "30s";
    },
    ["monitoring.podMonitor.interval"],
  ],
  [
    "base backup schedule",
    (d) => {
      d.baseBackupSchedule = "0 0 3 * * *";
    },
    ["archive.baseBackupSchedule"],
  ],
  [
    "parameters",
    (d) => {
      d.parameters = [{ name: "work_mem", value: "16MB" }];
    },
    ["parameters"],
  ],
];

describe("cloudNativePGSpecOf writes only the field of the control that changed", () => {
  it.each(CONTROL_EDITS)(
    "an edit of the %s on settings with every other field in an odd form",
    (_control, change, paths) => {
      const base = odd();
      const draft = cloudNativePGDraftOf(base);
      change(draft);

      const changed = differences(
        base.spec,
        cloudNativePGSpecOf(base.spec, draft),
      );

      expect(changed.length).toBeGreaterThan(0);
      for (const path of changed)
        expect(
          paths.some((p) => path === p || path.startsWith(`${p}.`)),
          `${path} changed`,
        ).toBe(true);
    },
  );

  it.each(CONTROL_EDITS)(
    "a clear of the %s on settings that set every field leaves the others as they are",
    (_control, change, paths) => {
      // full sets each control, over the odd forms.
      const edited = cloudNativePGDraftOf(odd());
      for (const [, edit] of CONTROL_EDITS) edit(edited);
      const full = { ...odd(), spec: cloudNativePGSpecOf(odd().spec, edited) };
      // The fields of the draft that change edits get the value that they
      // have for settings without them.
      const start = cloudNativePGDraftOf(odd());
      const probe = cloudNativePGDraftOf(odd());
      change(probe);
      const none = cloudNativePGDraftOf({ ...full, spec: {} });
      const draft = cloudNativePGDraftOf(full);
      for (const key of Object.keys(
        start,
      ) as (keyof CloudNativePGSettingsDraft)[])
        if (JSON.stringify(probe[key]) !== JSON.stringify(start[key]))
          (draft as Record<string, unknown>)[key] = none[key];

      const changed = differences(
        full.spec,
        cloudNativePGSpecOf(full.spec, draft),
      );

      // A block that the clear leaves empty shows as a change at the block.
      expect(changed.length).toBeGreaterThan(0);
      for (const path of changed)
        expect(
          paths.some(
            (p) =>
              path === p ||
              path.startsWith(`${p}.`) ||
              p.startsWith(`${path}.`),
          ),
          `${path} changed`,
        ).toBe(true);
    },
  );
});

describe("the manifest that the Git writer commits", () => {
  it("keeps the untouched fields of a block whose other field changed", () => {
    const base = odd();
    const draft = cloudNativePGDraftOf(base);
    draft.podMonitorEnabled = true;
    draft.nodeAffinity = {
      requiredDuringSchedulingIgnoredDuringExecution: {
        nodeSelectorTerms: [{ matchExpressions: [] }],
      },
    };

    const committed = parse(
      renderObject(cloudNativePGUpdateChange(base, draft).apply[0]).text,
    ) as CloudNativePGSettings;

    expect(committed.spec.monitoring).toEqual({
      podMonitor: { enabled: true, labels: {}, annotations: {}, interval: "" },
    });
    expect(committed.spec.scheduling).toMatchObject({
      tolerations: [],
      podAffinity: {},
    });
    expect(committed.spec.walStorageSize).toBe(10);
  });
});

describe("changeCount", () => {
  it("counts each top-level field that the draft changes", () => {
    const base = full();
    const draft = cloudNativePGDraftOf(base);
    draft.baseBackupSchedule = "@daily";
    draft.parameters = [{ name: "work_mem", value: "32MB" }];
    expect(changeCount(base.spec, cloudNativePGSpecOf(base.spec, draft))).toBe(
      2,
    );
    expect(
      changeCount(
        base.spec,
        cloudNativePGSpecOf(base.spec, cloudNativePGDraftOf(base)),
      ),
    ).toBe(0);
  });
});
