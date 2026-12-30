import { describe, expect, it } from "vitest";
import {
  KEYCLOAK_REALM_WARNING,
  KEYCLOAK_RESTART_WARNING,
  type Running,
  versionChangeWarnings,
  versionError,
  versionErrors,
  versionMatrixWarning,
  versionWarnings,
} from "./versions";

const all: Running = {
  keycloak: true,
  console: true,
  webModeler: true,
  hub: false,
};
const none: Running = {
  keycloak: false,
  console: false,
  webModeler: false,
  hub: false,
};

describe("versionErrors", () => {
  const valid = {
    identity: "8.9.10",
    console: "8.9.122",
    webModeler: "8.9.11",
    keycloak: "26.6.4",
  };

  it.each([
    ["identity", "8.8.9", "Management Identity needs version 8.9.0 or later."],
    ["console", "8.8.0", "Console needs version 8.9.0 or later."],
    ["webModeler", "7.0.0", "Web Modeler needs version 8.9.0 or later."],
    [
      "keycloak",
      "25.0.6",
      "Keycloak needs a version from 26.0.0 up to, but not including, 27.0.0.",
    ],
    [
      "keycloak",
      "27.0.0",
      "Keycloak needs a version from 26.0.0 up to, but not including, 27.0.0.",
    ],
    [
      "identity",
      "8.9",
      "Enter the Management Identity version as major.minor.patch, for example 8.9.12.",
    ],
    [
      "keycloak",
      "26.6",
      "Enter the Keycloak version as major.minor.patch, for example 26.6.4.",
    ],
    ["console", "", "The management release needs a Console version."],
  ])("refuses %s %s", (field, value, message) => {
    expect(versionErrors({ ...valid, [field]: value }, all)).toEqual([message]);
  });

  it("asks for a version that is missing", () => {
    expect(versionErrors({ identity: "8.9.10" }, all)).toEqual([
      "The management release needs a Console version.",
      "The management release needs a Web Modeler version.",
      "The management release needs a Keycloak version.",
    ]);
  });

  it("passes 8.9.0, 8.10.2, 26.0.0, and 26.99.0", () => {
    expect(
      versionErrors(
        {
          identity: "8.9.0",
          console: "8.10.2",
          webModeler: "8.9.0",
          keycloak: "26.0.0",
        },
        all,
      ),
    ).toEqual([]);
    expect(versionErrors({ ...valid, keycloak: "26.99.0" }, all)).toEqual([]);
  });

  it("checks no version of an app that does not run", () => {
    expect(
      versionErrors(
        { identity: "8.9.10", console: "1.0.0", keycloak: "1.0.0" },
        none,
      ),
    ).toEqual([]);
  });
});

describe("versionError", () => {
  it("gives the error of versionErrors for one field", () => {
    expect(versionError("keycloak", "25.0.1")).toBe(
      "Keycloak needs a version from 26.0.0 up to, but not including, 27.0.0.",
    );
    expect(versionError("console", "")).toBe(
      "The management release needs a Console version.",
    );
    expect(versionError("console", undefined)).toBe(
      "The management release needs a Console version.",
    );
    expect(versionError("identity", "8.9.14")).toBeUndefined();
  });
});

describe("versionChangeWarnings", () => {
  it("warns when a Camunda app moves down", () => {
    expect(
      versionChangeWarnings(
        { identity: "8.9.14" },
        { identity: "8.9.10" },
        all,
      ),
    ).toEqual([
      "Management Identity moves down from 8.9.14 to 8.9.10. Camunda documents no downgrade.",
    ]);
  });

  it("warns when a Camunda app skips a minor", () => {
    expect(
      versionChangeWarnings({ console: "8.9.133" }, { console: "8.11.2" }, all),
    ).toEqual([
      "Console skips 8.10: 8.9.133 to 8.11.2. Move one minor at a time.",
    ]);
  });

  it("counts a move to a higher major as a skipped minor", () => {
    expect(
      versionChangeWarnings(
        { webModeler: "8.9.15" },
        { webModeler: "9.0.0" },
        all,
      ),
    ).toEqual([
      "Web Modeler skips 8.10: 8.9.15 to 9.0.0. Move one minor at a time.",
    ]);
  });

  it("gives no warning for a move of one minor up", () => {
    expect(
      versionChangeWarnings(
        { identity: "8.9.14" },
        { identity: "8.10.0" },
        all,
      ),
    ).toEqual([]);
  });

  it("warns that sign-in stops when the Keycloak version changes", () => {
    expect(
      versionChangeWarnings(
        { keycloak: "26.6.4" },
        { keycloak: "26.6.5" },
        all,
      ),
    ).toEqual([KEYCLOAK_RESTART_WARNING]);
  });

  it("gives no downgrade or skip warning for Keycloak", () => {
    expect(
      versionChangeWarnings(
        { keycloak: "26.6.4" },
        { keycloak: "26.0.1" },
        all,
      ),
    ).toEqual([KEYCLOAK_RESTART_WARNING]);
  });

  it("gives no warning for an app that does not run, or with no old version", () => {
    expect(
      versionChangeWarnings(
        { keycloak: "26.6.4" },
        { keycloak: "26.6.5" },
        none,
      ),
    ).toEqual([]);
    expect(versionChangeWarnings({}, { console: "8.9.133" }, all)).toEqual([]);
  });

  it("gives no warning for a patch upgrade or a malformed version", () => {
    expect(
      versionChangeWarnings(
        { identity: "8.9.10" },
        { identity: "8.9.14" },
        all,
      ),
    ).toEqual([]);
    expect(
      versionChangeWarnings({ identity: "8.9.10" }, { identity: "8.9" }, all),
    ).toEqual([]);
  });
});

describe("versionMatrixWarning", () => {
  const camunda: Running = {
    keycloak: false,
    console: true,
    webModeler: true,
    hub: false,
  };

  it("passes the versions of one row of the images table", () => {
    expect(
      versionMatrixWarning(
        { identity: "8.9.14", console: "8.9.133", webModeler: "8.9.15" },
        camunda,
      ),
    ).toBeUndefined();
  });

  it("warns when the running Camunda apps are on different minors", () => {
    expect(
      versionMatrixWarning(
        { identity: "8.10.1", console: "8.9.133", webModeler: "8.9.15" },
        camunda,
      ),
    ).toBe(
      "Management Identity, Console, and Web Modeler run on different minors: 8.10, 8.9. Camunda supports them together on one minor only.",
    );
  });

  it("names two apps with 'and'", () => {
    expect(
      versionMatrixWarning(
        { identity: "8.10.1", console: "8.9.133" },
        { ...all, webModeler: false },
      ),
    ).toBe(
      "Management Identity and Console run on different minors: 8.10, 8.9. Camunda supports them together on one minor only.",
    );
  });

  it("leaves out an app that does not run", () => {
    expect(
      versionMatrixWarning({ identity: "8.10.1", console: "8.9.133" }, none),
    ).toBeUndefined();
  });

  it("leaves out an app whose version does not parse", () => {
    expect(
      versionMatrixWarning(
        { identity: "8.10.1", console: "8.9", webModeler: "" },
        camunda,
      ),
    ).toBeUndefined();
  });
});

describe("versionWarnings", () => {
  it.each([
    ["8.9.10", "26.7.0", [KEYCLOAK_REALM_WARNING]],
    ["8.9.10", "26.8.1", [KEYCLOAK_REALM_WARNING]],
    ["8.9.10", "26.6.4", []],
    ["8.10.1", "26.7.0", []],
  ])("Identity %s with Keycloak %s", (identity, keycloak, warnings) => {
    expect(versionWarnings({ identity, keycloak }, all)).toEqual(warnings);
  });

  it("warns about nothing outside Keycloak mode", () => {
    expect(
      versionWarnings({ identity: "8.9.10", keycloak: "26.7.0" }, none),
    ).toEqual([]);
  });
});
