import { describe, expect, it } from "vitest";
import { parameterRowError, parametersError } from "./parameters";

const NAME_RULE =
  "A parameter name holds only lower-case letters, digits, and _, with at most one dot, and starts with a letter or _, also after the dot.";
const VALUE_RULE =
  "A parameter value must not hold a control character, such as a line break, or a backslash.";

describe("parameterRowError", () => {
  it.each([
    ["work_mem", "16MB"],
    ["pg_stat_statements.max", "10000"],
    ["_private", ""],
    ["log_line_prefix", "'%m [%p] '"],
  ])("accepts %s = %s", (name, value) => {
    expect(parameterRowError({ name, value })).toBeUndefined();
  });

  it.each(["PORT", "port ", "a.b.c", "1x", "work-mem", "a."])(
    "refuses the name %j with the rule of the operator",
    (name) => {
      expect(parameterRowError({ name, value: "1" })).toBe(NAME_RULE);
    },
  );

  it.each(["wal_level", "port", "archive_command", "cnpg.x"])(
    "refuses %s, which the operator or the provider sets",
    (name) => {
      expect(parameterRowError({ name, value: "1" })).toBe(
        `Parameter ${name} belongs to the operator or the provider and cannot be set.`,
      );
    },
  );

  it.each([
    "16MB\narchive_command = 'x'",
    "C:\\data",
    "x\t",
    "x\u007f",
    "\u0000",
  ])("refuses the value %j", (value) => {
    expect(parameterRowError({ name: "work_mem", value })).toBe(VALUE_RULE);
  });

  it("asks for a name in a row without one", () => {
    expect(parameterRowError({ name: "", value: "16MB" })).toBe(
      "Enter a parameter name.",
    );
  });

  it("names the problem of the name and of the value together", () => {
    expect(parameterRowError({ name: "PORT", value: "a\nb" })).toBe(
      `${NAME_RULE} ${VALUE_RULE}`,
    );
  });
});

describe("parametersError", () => {
  const rows = (count: number) =>
    Array.from({ length: count }, (_, i) => ({ name: `p${i}`, value: "1" }));

  it("accepts no rows and 64 rows", () => {
    expect(parametersError([])).toBeUndefined();
    expect(parametersError(rows(64))).toBeUndefined();
  });

  it("refuses 65 rows", () => {
    expect(parametersError(rows(65))).toBe(
      "A map holds at most 64 parameters. Remove 1.",
    );
  });

  it("refuses a name in two rows", () => {
    expect(
      parametersError([
        { name: "work_mem", value: "16MB" },
        { name: "shared_buffers", value: "1GB" },
        { name: "work_mem", value: "32MB" },
      ]),
    ).toBe("The parameter work_mem is set twice.");
  });

  it("leaves two rows without a name to parameterRowError", () => {
    expect(
      parametersError([
        { name: "", value: "1" },
        { name: "", value: "2" },
      ]),
    ).toBeUndefined();
  });
});
