import path from "node:path";
import { fileURLToPath } from "node:url";
import { ESLint } from "eslint";
import { describe, expect, it } from "vitest";

const appDir = fileURLToPath(new URL("..", import.meta.url));
const importsServerOnly = `import { readSecretValues } from "@/lib/secrets/values";\n\nexport const value = readSecretValues;\n`;

async function ruleIds(code: string, file: string): Promise<(string | null)[]> {
  const eslint = new ESLint({ cwd: appDir });
  const [result] = await eslint.lintText(code, {
    filePath: path.join(appDir, file),
  });
  return result.messages.map((message) => message.ruleId);
}

describe("eslint.config.mjs", { timeout: 60_000 }, () => {
  it("refuses a client component that imports a server-only module of src/lib", async () => {
    const code = `"use client";\n\n${importsServerOnly}`;
    expect(await ruleIds(code, "src/components/probe.tsx")).toContain(
      "fleet/no-server-only-in-client",
    );
  });

  it("lets a server component import the same module", async () => {
    expect(
      await ruleIds(importsServerOnly, "src/components/probe.tsx"),
    ).not.toContain("fleet/no-server-only-in-client");
  });

  it.each([
    `export const runtime = "edge";\n`,
    `export const runtime = "edge" as const;\n`,
    `export const runtime = "edge" satisfies string;\n`,
  ])("refuses the Edge runtime on a route: %s", async (code) => {
    expect(await ruleIds(code, "src/app/probe/route.ts")).toContain(
      "no-restricted-syntax",
    );
  });
});
