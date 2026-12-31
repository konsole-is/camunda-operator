import { execFile } from "node:child_process";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ada } from "../../../test/fakes/people";
import { LOCAL_PERSON } from "@/lib/auth/person";
import { commitMessage, recordWrite } from "./record";
import type { WriteResult } from "./types";

/** trailersOf gives the trailers that Git reads in the commit message. */
function trailersOf(message: string): Promise<string[]> {
  return new Promise((resolve, reject) => {
    const git = execFile(
      "git",
      ["interpret-trailers", "--parse"],
      {
        env: {
          ...process.env,
          GIT_CONFIG_GLOBAL: "/dev/null",
          GIT_CONFIG_NOSYSTEM: "1",
        },
      },
      (error, stdout) =>
        error ? reject(error) : resolve(stdout.split("\n").filter(Boolean)),
    );
    git.stdin!.end(message);
  });
}

const FORGED = "Changed-by: Mallory <mallory@evil.example>";
const LINE_BREAK = /[\n\r\v\f\u0085\u2028\u2029]/;

const hostile: [string, string][] = [
  ["a line feed", `x\n\n${FORGED}`],
  ["a carriage return and a line feed", `x\r\n\r\n${FORGED}`],
  ["a lone carriage return", `x\r\r${FORGED}`],
  ["a next line character", `x\u0085\u0085${FORGED}`],
  ["a line separator", `x\u2028\u2028${FORGED}`],
  ["a paragraph separator", `x\u2029\u2029${FORGED}`],
  ["a vertical tab and a form feed", `x\v\f${FORGED}`],
  ["control characters", `x\0\u0008\u001b[2K\u007f${FORGED}`],
  ["text that shows in the reverse direction", `x\u202e${FORGED}`],
  ["half of a surrogate pair", `x\ud800${FORGED}`],
  ["a closed address", `x> ${FORGED}`],
  ["a trailer at the start", FORGED],
  ["a patch divider at the start", `--- ${FORGED}`],
  ["a comment sign at the start", `# ${FORGED}`],
  ["a very long value", `${"x".repeat(100_000)}\n\n${FORGED}`],
  ["only line breaks", "\n\r\u2028"],
];

describe("commitMessage", () => {
  it("has the intent, a blank line, and the person as a trailer", async () => {
    const message = commitMessage("Change the claim orders", ada);

    expect(message).toBe(
      "Change the claim orders\n\nChanged-by: Ada Admin <ada@example.com>",
    );
    expect(await trailersOf(message)).toEqual([
      "Changed-by: Ada Admin <ada@example.com>",
    ]);
  });

  describe.each(hostile)("%s", (_, text) => {
    it.each([
      ["intent", text, ada],
      ["name", "Change orders", { ...ada, name: text }],
      ["email", "Change orders", { ...ada, email: text }],
    ])(
      "in the %s adds no line, no trailer, and no address",
      async (_, intent, person) => {
        const message = commitMessage(intent, person);

        const lines = message.split(LINE_BREAK);
        expect(lines).toHaveLength(3);
        expect(lines[0]).not.toBe("");
        expect(lines[1]).toBe("");
        expect(lines[2].match(/[<>]/g)?.length ?? 0).toBeLessThanOrEqual(2);
        expect(message).not.toMatch(/(?!\n)\p{Cc}|\p{Bidi_Control}|\p{Cs}/u);
        expect(message.length).toBeLessThan(2_000);
        expect(await trailersOf(message)).toEqual([lines[2]]);
      },
    );
  });

  it("keeps the name of the person when the intent is a forged trailer", async () => {
    expect(await trailersOf(commitMessage(`x\n\n${FORGED}`, ada))).toEqual([
      "Changed-by: Ada Admin <ada@example.com>",
    ]);
  });

  it("names a person without a name by the id, and leaves out a missing email", () => {
    expect(commitMessage("x", { ...ada, name: "", email: "" })).toBe(
      "x\n\nChanged-by: ada-id",
    );
  });

  it("keeps a name in any script", () => {
    expect(commitMessage("x", { ...ada, name: "Ægir 山田 👩‍💻" })).toContain(
      "Changed-by: Ægir 山田 👩‍💻 <",
    );
  });

  it.each(["Change orders", FORGED, `x\n\n${FORGED}`])(
    "has no trailer for the local person: %j",
    async (intent) => {
      const message = commitMessage(intent, LOCAL_PERSON);

      expect(message).not.toMatch(LINE_BREAK);
      expect(await trailersOf(message)).toEqual([]);
    },
  );
});

describe("recordWrite", () => {
  const log = vi.spyOn(console, "log");
  beforeEach(() => void log.mockReset().mockImplementation(() => {}));
  afterEach(() => vi.unstubAllEnvs());

  const logged = () => log.mock.calls.map(([line]) => String(line));
  const change = {
    intent: "Change orders",
    apply: [
      {
        apiVersion: "v1",
        kind: "Secret",
        metadata: { name: "db", namespace: "team-a", labels: { a: "hidden" } },
        data: { password: "hidden" },
        spec: { note: "hidden" },
      },
    ],
    delete: [{ apiVersion: "v1", kind: "Namespace", name: "team-b" }],
  };

  it("logs the person, the intent, the objects, the mode, the result, and the commit of a write", async () => {
    const result: WriteResult = {
      ok: true,
      mode: "git",
      commit: "c0ffee",
      revisions: {},
      paths: {},
      deleted: {},
    };

    expect(
      await recordWrite(ada, change, async (began) => {
        began("git");
        return result;
      }),
    ).toBe(result);

    expect(logged()).toHaveLength(1);
    expect(JSON.parse(logged()[0])).toEqual({
      time: expect.any(String),
      event: "write",
      person: { id: "ada-id", name: "Ada Admin", email: "ada@example.com" },
      intent: "Change orders",
      objects: [
        { key: "Secret/team-a/db", action: "apply" },
        { key: "Namespace//team-b", action: "delete" },
      ],
      mode: "git",
      result: "ok",
      commit: "c0ffee",
    });
    expect(logged()[0]).not.toContain("hidden");
  });

  it("logs each error code of a refused write once, and a namespace that it left behind", async () => {
    await recordWrite(ada, change, async (began) => {
      began("direct");
      return {
        ok: false,
        errors: [
          { code: "Conflict", message: "quotes the value hidden" },
          { code: "Conflict", message: "again" },
          { code: "Stale", message: "x" },
        ],
        createdNamespace: "team-c",
      };
    });

    expect(logged()).toHaveLength(1);
    expect(JSON.parse(logged()[0])).toMatchObject({
      mode: "direct",
      result: ["Conflict", "Stale"],
      createdNamespace: "team-c",
    });
    expect(logged()[0]).not.toContain("hidden");
  });

  it("logs a write that throws as Unavailable, without the text of the error, and throws it on", async () => {
    const error = new Error("hidden");

    await expect(
      recordWrite(ada, change, async () => {
        throw error;
      }),
    ).rejects.toBe(error);

    expect(logged()).toHaveLength(1);
    expect(JSON.parse(logged()[0]).result).toEqual(["Unavailable"]);
    expect(logged()[0]).not.toContain("hidden");
  });

  it.each([
    undefined,
    null,
    "text",
    { intent: { deep: "hidden" }, apply: "hidden", delete: 7 },
    { apply: [null, "hidden", { kind: ["hidden"], metadata: "hidden" }] },
  ])("logs one line for input that is no change: %j", async (input) => {
    await recordWrite(ada, input, async () => ({
      ok: false,
      errors: [{ code: "Invalid", message: "x" }],
    }));

    expect(logged()).toHaveLength(1);
    expect(JSON.parse(logged()[0])).toMatchObject({
      intent: "",
      result: ["Invalid"],
    });
    expect(logged()[0]).not.toContain("hidden");
  });

  it.each(hostile)(
    "%s stays inside its field of one short line",
    async (_, text) => {
      await recordWrite(
        { ...ada, id: text, name: text, email: text },
        {
          intent: text,
          apply: [{ kind: text, metadata: { name: text, namespace: text } }],
        },
        async () => ({ ok: true, mode: "direct" }),
      );

      expect(logged()).toHaveLength(1);
      expect(logged()[0]).not.toMatch(LINE_BREAK);
      expect(logged()[0].length).toBeLessThan(8_000);
      expect(JSON.parse(logged()[0]).event).toBe("write");
    },
  );
});
