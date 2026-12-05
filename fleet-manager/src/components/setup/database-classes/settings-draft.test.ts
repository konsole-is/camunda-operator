import { describe, expect, it } from "vitest";
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import {
  changeCount,
  draftErrors,
  draftOf,
  scheduleError,
  specOf,
  updateChange,
} from "./settings-draft";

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

describe("scheduleError", () => {
  it("says that CloudNativePG reads the first of five fields as seconds", () => {
    expect(scheduleError("0 2 * * *")).toBe(
      "The schedule has five fields. CloudNativePG reads the first field as seconds, so the backup runs at another time. Add the seconds first, as in 0 0 2 * * *.",
    );
  });

  it.each(["0 0 2 * * *", "@daily", "@every 1h30m", "", " 0 0 2 * * * "])(
    "accepts %j",
    (value) => {
      expect(scheduleError(value)).toBeUndefined();
    },
  );

  it.each(["0 2 * *", "0 0 0 2 * * *"])(
    "asks for six fields in %j",
    (value) => {
      expect(scheduleError(value)).toBe(
        "Use six fields, with the seconds first, as in 0 0 2 * * *, or a descriptor such as @daily.",
      );
    },
  );

  it("refuses an unknown descriptor", () => {
    expect(scheduleError("@sometimes")).toBe(
      "Use a descriptor such as @daily or @every 1h30m.",
    );
  });
});

describe("draftErrors", () => {
  it("has none for the settings as they are", () => {
    expect(draftErrors(draftOf(full()))).toEqual([]);
  });

  it("reports the schedule, the interval, each refused row, and the map", () => {
    const draft = draftOf(full());
    draft.baseBackupSchedule = "0 2 * * *";
    draft.podMonitorInterval = "30 seconds";
    draft.parameters = [
      { name: "wal_level", value: "minimal" },
      { name: "work_mem", value: "16MB" },
      { name: "work_mem", value: "32MB" },
    ];
    expect(draftErrors(draft).map((e) => e.path)).toEqual([
      "spec.archive.baseBackupSchedule",
      "spec.monitoring.podMonitor.interval",
      "spec.parameters.0",
      "spec.parameters",
    ]);
  });
});

describe("updateChange", () => {
  it("carries the resourceVersion of the settings as its precondition", () => {
    const change = updateChange(full(), draftOf(full()));
    expect(change.preconditions).toEqual({
      "CloudNativePGSettings//default": "42",
    });
    expect(change.force).toBeUndefined();
  });

  it("writes the spec unchanged when nothing is edited", () => {
    const base = full();
    const change = updateChange(base, draftOf(base));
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
    expect(updateChange(base, draftOf(base)).apply[0].spec).toMatchObject({
      future: { on: true },
    });
  });

  it("writes an added parameter and leaves out the parameters when no row is left", () => {
    const base = full();
    const draft = draftOf(base);
    draft.parameters.push({ name: "shared_buffers", value: "1GB" });
    expect(updateChange(base, draft).apply[0].spec).toMatchObject({
      parameters: {
        work_mem: "16MB",
        max_connections: "200",
        shared_buffers: "1GB",
      },
    });
    draft.parameters = [];
    expect(updateChange(base, draft).apply[0].spec).not.toHaveProperty(
      "parameters",
    );
  });

  it("leaves out the blocks that have nothing set", () => {
    const base = full();
    delete base.spec.monitoring!.podMonitor!.enabled;
    const draft = draftOf(base);
    draft.tolerations = [];
    draft.nodeAffinity = undefined;
    draft.podMonitorLabels = undefined;
    draft.baseBackupSchedule = "";
    const spec = updateChange(base, draft).apply[0].spec as object;
    expect(spec).not.toHaveProperty("scheduling");
    expect(spec).not.toHaveProperty("monitoring");
    expect(spec).not.toHaveProperty("archive");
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
    const spec = specOf(base.spec, draftOf(base));
    expect(changeCount(base.spec, spec)).toBe(0);
    expect(updateChange(base, draftOf(base)).apply[0].spec).toEqual(base.spec);
  });

  it("keeps each untouched field in its form when another field changes", () => {
    const base = raw();
    const draft = draftOf(base);
    draft.parameters = [{ name: "work_mem", value: "16MB" }];
    const spec = specOf(base.spec, draft);
    expect(changeCount(base.spec, spec)).toBe(1);
    expect(spec).toEqual({ ...base.spec, parameters: { work_mem: "16MB" } });
  });

  it("counts no change when the PodMonitor is turned on and off again", () => {
    const base = raw();
    const draft = draftOf(base);
    draft.podMonitorEnabled = true;
    expect(changeCount(base.spec, specOf(base.spec, draft))).toBe(1);
    draft.podMonitorEnabled = false;
    expect(changeCount(base.spec, specOf(base.spec, draft))).toBe(0);
    expect(specOf(base.spec, draft)).toEqual(base.spec);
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
    const draft = draftOf(withClass(value));
    expect(draft.storageClassMode).toBe(mode);
    expect(draft.storageClassName).toBe(name);
  });

  it("goes from no StorageClass back to the default StorageClass", () => {
    const base = withClass("");
    const draft = draftOf(base);
    draft.storageClassMode = "default";
    expect(specOf(base.spec, draft)).not.toHaveProperty("storageClassName");
  });

  it.each([
    ["none", "", ""],
    ["named", "fast", "fast"],
  ] as const)("writes the mode %s as %j", (mode, name, written) => {
    const base = withClass();
    const draft = draftOf(base);
    draft.storageClassMode = mode;
    draft.storageClassName = name;
    expect(specOf(base.spec, draft).storageClassName).toBe(written);
  });

  it("asks for the name of a named StorageClass", () => {
    const draft = draftOf(withClass());
    draft.storageClassMode = "named";
    expect(draftErrors(draft)).toEqual([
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
    "is %j without its outer spaces, as scheduleError checks it",
    (typed, sent) => {
      const base = full();
      const draft = draftOf(base);
      draft.baseBackupSchedule = typed;
      expect(scheduleError(typed)).toBeUndefined();
      expect(specOf(base.spec, draft).archive).toEqual({
        baseBackupSchedule: sent,
      });
    },
  );
});

describe("changeCount", () => {
  it("counts each top-level field that the draft changes", () => {
    const base = full();
    const draft = draftOf(base);
    draft.baseBackupSchedule = "@daily";
    draft.parameters = [{ name: "work_mem", value: "32MB" }];
    expect(changeCount(base.spec, specOf(base.spec, draft))).toBe(2);
    expect(changeCount(base.spec, specOf(base.spec, draftOf(base)))).toBe(0);
  });
});
