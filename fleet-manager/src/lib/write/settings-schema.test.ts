import { describe, expect, it, vi } from "vitest";

vi.mock("./writer", () => ({}));

const { settingsChangeSchema } = await import("./settings-schema");

const settings = (kind: string) => ({
  apiVersion: "providers.camunda.io/v1",
  kind,
  metadata: { name: "default" },
  spec: {},
});

const update = (kind: string) => ({
  intent: `Change the settings default`,
  apply: [settings(kind)],
  preconditions: { [`${kind}//default`]: "7" },
});

describe("settingsChangeSchema", () => {
  it("accepts an update of its kind with its precondition", () => {
    expect(
      settingsChangeSchema("ECKSettings").safeParse(update("ECKSettings"))
        .success,
    ).toBe(true);
  });

  it("refuses a change that writes another settings kind", () => {
    expect(
      settingsChangeSchema("ECKSettings").safeParse(
        update("CloudNativePGSettings"),
      ).success,
    ).toBe(false);
  });

  it("refuses a create, with a message that names its kind", () => {
    const result = settingsChangeSchema("ECKSettings").safeParse({
      intent: "Create the settings default",
      apply: [settings("ECKSettings")],
      create: ["ECKSettings//default"],
    });
    expect(result.success).toBe(false);
    expect(result.error?.issues.map((i) => i.message)).toContain(
      "The change must only update ECKSettings.",
    );
  });
});
